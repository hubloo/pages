// Package config holds the configuration of Pages (docs/conventions/config.md), read from the
// environment over a default for every setting.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"

	"github.com/hubloo/pages/pkg/kit/config"
)

// ErrInvalid is a variable of the environment that Pages cannot use.
var ErrInvalid = errors.New("INVALID_CONFIGURATION")

// Config is the configuration of the server and of the commands.
type Config struct {
	// Dir is the folder of the pages, an absolute path.
	Dir string
	// Address is where the server listens.
	Address string
	// URL is where people open the pages.
	URL *url.URL
	// Title is the title of the home page.
	Title string
	Log   Log
}

// Log is how the server logs.
type Log struct {
	// Level is one of debug, info, warn and error.
	Level string
	// Pretty writes human-readable lines instead of JSON lines.
	Pretty bool
}

type environment struct {
	Dir       string `env:"PAGES_DIR"`
	Address   string `env:"PAGES_ADDRESS" envDefault:"127.0.0.1:3793"`
	URL       string `env:"PAGES_URL"`
	Title     string `env:"PAGES_TITLE" envDefault:"Pages"`
	LogLevel  string `env:"PAGES_LOG_LEVEL" envDefault:"info"`
	LogPretty bool   `env:"PAGES_LOG_PRETTY"`
}

// Load reads the configuration.
func Load() (Config, error) {
	env, err := config.Load[environment]()
	if err != nil {
		return Config{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	cfg := Config{
		Dir: env.Dir, Address: env.Address, Title: env.Title,
		Log: Log{Level: env.LogLevel, Pretty: env.LogPretty},
	}
	if cfg.Dir == "" {
		home, err := config.Home()
		if err != nil {
			return Config{}, err
		}
		cfg.Dir = filepath.Join(home, "Pages")
	}
	if !filepath.IsAbs(cfg.Dir) {
		return Config{}, fmt.Errorf("%w: PAGES_DIR: %s is not an absolute path", ErrInvalid, cfg.Dir)
	}
	if env.URL == "" {
		env.URL = "http://" + env.Address
	}
	if cfg.URL, err = url.Parse(env.URL); err != nil {
		return Config{}, fmt.Errorf("%w: PAGES_URL: %w", ErrInvalid, err)
	}
	if cfg.URL.Scheme != "http" && cfg.URL.Scheme != "https" || cfg.URL.Host == "" {
		return Config{}, fmt.Errorf("%w: PAGES_URL: %q is not the address of a web site", ErrInvalid, env.URL)
	}
	return cfg, nil
}

// ClaudeCode returns the folder of the settings of Claude Code.
func ClaudeCode() (string, error) {
	env, err := config.Load[struct {
		Dir string `env:"CLAUDE_CONFIG_DIR"`
	}]()
	if err != nil || env.Dir != "" {
		return env.Dir, err
	}
	home, err := config.Home()
	return filepath.Join(home, ".claude"), err
}
