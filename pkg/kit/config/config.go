// Package config loads configuration structs from the environment. It is the one package allowed to
// read it: every other package receives its configuration through a struct.
package config

import (
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
)

// Load fills a new T from the environment, through the env and envDefault tags of its fields.
func Load[T any]() (T, error) {
	var cfg T
	if err := env.Parse(&cfg); err != nil {
		return cfg, fmt.Errorf("load the configuration: %w", err)
	}
	return cfg, nil
}

// Home returns the home folder of the user.
func Home() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the home folder: %w", err)
	}
	return home, nil
}

// TempDir returns the folder of the temporary files of the user.
func TempDir() string {
	return os.TempDir()
}
