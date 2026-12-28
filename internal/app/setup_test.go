package app_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/hubloo/pages/pkg/kit/cli"
)

func TestSetupTeachesClaudeCode(t *testing.T) {
	home := online(t)
	skill := filepath.Join(home, ".claude", "skills", "pages", "SKILL.md")

	code, out, errOut := pages(t, "setup", "claude-code")
	assert.Zero(t, code, errOut)
	assert.Equal(t, skill+"\n", out)
	assert.FileExists(t, skill)

	code, _, _ = pages(t, "setup", "claude-code", "--remove")
	assert.Zero(t, code)
	assert.NoFileExists(t, skill)

	code, out, _ = pages(t, "setup")
	assert.Zero(t, code)
	assert.Contains(t, out, "claude-code")

	t.Setenv("CLAUDE_CONFIG_DIR", "/dev/null")
	code, _, _ = pages(t, "setup", "claude-code")
	assert.Equal(t, cli.ExitFailed, code)

	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("HOME", "")
	code, _, _ = pages(t, "setup", "claude-code")
	assert.Equal(t, cli.ExitFailed, code)
}
