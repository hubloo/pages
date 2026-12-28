package app_test

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hubloo/pages/internal/app"
	"github.com/hubloo/pages/internal/config"
	"github.com/hubloo/pages/internal/site"
	"github.com/hubloo/pages/pkg/kit/cli"
)

func write(t *testing.T, content string, path ...string) string {
	t.Helper()
	file := filepath.Join(path...)
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o750))
	require.NoError(t, os.WriteFile(file, []byte(content), 0o600))
	return file
}

// pages runs a command of pages, as from a terminal.
func pages(t *testing.T, args ...string) (code int, out, errOut string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	program := cli.Program{Name: "pages", Commands: app.Commands()}
	code = program.Execute(t.Context(), args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// online gives the test a home folder whose pages are served, and returns it.
func online(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TMPDIR", filepath.Join(home, "tmp"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("PAGES_DIR", filepath.Join(home, "Pages"))
	t.Setenv("PAGES_URL", "https://example.com")
	cfg, err := config.Load()
	require.NoError(t, err)
	server := httptest.NewServer(site.New(cfg, zerolog.Nop()))
	t.Cleanup(server.Close)
	t.Setenv("PAGES_ADDRESS", server.Listener.Addr().String())
	return home
}

func TestTheCommandsNeedAConfiguration(t *testing.T) {
	online(t)
	t.Setenv("PAGES_URL", "nowhere")
	for _, args := range [][]string{{"serve"}, {"publish", "report.html"}, {"list"}, {"remove", "report"}} {
		code, _, errOut := pages(t, args...)
		assert.NotZero(t, code, args)
		assert.Contains(t, errOut, "PAGES_URL", args)
	}
}
