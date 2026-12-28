package config_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hubloo/pages/internal/config"
)

// clean sets a home folder of the test, and no variable of Pages.
func clean(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, name := range []string{
		"PAGES_DIR", "PAGES_ADDRESS", "PAGES_URL", "PAGES_TITLE",
		"PAGES_LOG_LEVEL", "PAGES_LOG_PRETTY", "CLAUDE_CONFIG_DIR",
	} {
		t.Setenv(name, "")
	}
	return home
}

func TestEverySettingHasADefault(t *testing.T) {
	home := clean(t)

	cfg, err := config.Load()

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, "Pages"), cfg.Dir)
	assert.Equal(t, "127.0.0.1:3793", cfg.Address)
	assert.Equal(t, "http://127.0.0.1:3793", cfg.URL.String())
	assert.Equal(t, "Pages", cfg.Title)
	assert.Equal(t, config.Log{Level: "info"}, cfg.Log)
}

func TestTheEnvironmentWins(t *testing.T) {
	clean(t)
	t.Setenv("PAGES_DIR", "/srv/pages")
	t.Setenv("PAGES_URL", "https://pages.example.com")

	cfg, err := config.Load()

	require.NoError(t, err)
	assert.Equal(t, "/srv/pages", cfg.Dir)
	assert.Equal(t, "https://pages.example.com", cfg.URL.String())
}

func TestAVariablePagesCannotUseIsNamed(t *testing.T) {
	for _, test := range []struct{ name, value, told string }{
		{"PAGES_DIR", "Pages", "PAGES_DIR"},
		{"PAGES_URL", "pages.example.com", "PAGES_URL"},
		{"PAGES_URL", "http://[", "PAGES_URL"},
		{"PAGES_LOG_PRETTY", "maybe", "LogPretty"},
	} {
		t.Run(test.name+"="+test.value, func(t *testing.T) {
			clean(t)
			t.Setenv(test.name, test.value)
			_, err := config.Load()
			require.ErrorIs(t, err, config.ErrInvalid)
			require.ErrorContains(t, err, test.told)
		})
	}
}

func TestWithoutAHomeFolderTheFolderIsAsked(t *testing.T) {
	clean(t)
	t.Setenv("HOME", "")

	_, err := config.Load()
	require.Error(t, err)

	t.Setenv("PAGES_DIR", "/srv/pages")
	_, err = config.Load()
	require.NoError(t, err)
}

func TestClaudeCodeKeepsItsSettingsInItsFolder(t *testing.T) {
	home := clean(t)
	dir, err := config.ClaudeCode()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, ".claude"), dir)

	t.Setenv("CLAUDE_CONFIG_DIR", "/Users/you/.claude-work")
	dir, err = config.ClaudeCode()
	require.NoError(t, err)
	assert.Equal(t, "/Users/you/.claude-work", dir)
}
