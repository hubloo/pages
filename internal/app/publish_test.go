package app_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/hubloo/pages/pkg/kit/cli"
)

// page makes a folder with an index.html, and returns its path.
func page(t *testing.T, path ...string) string {
	t.Helper()
	return filepath.Dir(write(t, "page", append(path, "index.html")...))
}

func TestPublishPrintsTheAddressOfThePage(t *testing.T) {
	home := online(t)
	for _, test := range []struct{ expected, work, name string }{
		{"https://example.com/my-report/\n", page(t, home, "docs", "My report"), ""},
		{"https://example.com/my-tool/\n", page(t, home, "tool", "dist"), "My tool"},
		{"https://example.com/A%20note/\n", page(t, home, "Pages", "A note"), ""},
	} {
		args := []string{"publish", test.work}
		if test.name != "" {
			args = append(args, test.name)
		}
		code, out, errOut := pages(t, args...)
		assert.Zero(t, code, errOut)
		assert.Equal(t, test.expected, out)
		assert.Empty(t, errOut)
	}
}

func TestPublishTellsWhatGoesWithItsFolder(t *testing.T) {
	report := page(t, online(t), "tmp", "report")

	code, _, errOut := pages(t, "publish", report)
	assert.Zero(t, code, errOut)
	assert.Contains(t, errOut, "--keep")

	code, _, errOut = pages(t, "publish", "--keep", report)
	assert.Zero(t, code)
	assert.Empty(t, errOut)
}

func TestPublishRefusesWhatIsNotAPage(t *testing.T) {
	home := online(t)
	report := page(t, home, "report")
	page(t, home, "Pages", "mine")

	for expected, args := range map[string][]string{
		"FOLDER_TOO_WIDE": {home},
		"NOT_A_FOLDER":    {write(t, "", home, "alone.html")},
		"NOT_A_PAGE":      {filepath.Dir(write(t, "", home, "src", "app.js"))},
		"NO_NAME":         {report, "!"},
		"NOT_A_LINK":      {report, "mine"},
	} {
		code, out, errOut := pages(t, append([]string{"publish"}, args...)...)
		assert.Equal(t, cli.ExitRefused, code)
		assert.Contains(t, errOut, expected)
		assert.Empty(t, out)
	}
	code, _, _ := pages(t, "publish", filepath.Join(home, "missing"))
	assert.Equal(t, cli.ExitFailed, code)
}

func TestPublishChecksThatThePageOpens(t *testing.T) {
	home := online(t)
	code, _, errOut := pages(t, "publish", page(t, home, "Pages", ".hidden"))
	assert.Equal(t, cli.ExitFailed, code)
	assert.Contains(t, errOut, "PAGE_DOES_NOT_OPEN")

	t.Setenv("PAGES_ADDRESS", "127.0.0.1:1")
	code, _, errOut = pages(t, "publish", page(t, home, "report"))
	assert.Equal(t, cli.ExitFailed, code)
	assert.Contains(t, errOut, "NO_SERVER")
	assert.Contains(t, errOut, "pages serve")
}
