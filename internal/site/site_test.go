package site_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hubloo/pages/internal/config"
	"github.com/hubloo/pages/internal/site"
)

func write(t *testing.T, content string, path ...string) string {
	t.Helper()
	file := filepath.Join(path...)
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o750))
	require.NoError(t, os.WriteFile(file, []byte(content), 0o600))
	return file
}

// serving returns the site of a folder.
func serving(dir string) *site.Site {
	return site.New(config.Config{Dir: dir, Title: "Your pages"}, zerolog.Nop())
}

func get(t *testing.T, handler http.Handler, address string, headers ...string) (*http.Response, string) {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, address, http.NoBody)
	for i := 0; i < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	response := recorder.Result()
	content, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response, string(content)
}

func TestAPageOpensAtItsAddress(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, "tool", dir, "tool", "index.html")
	write(t, "help", dir, "tool", "help.html")
	write(t, "js", dir, "tool", "assets", "app.js")
	write(t, "a file is not a page", dir, "note.html")

	for address, expected := range map[string]string{
		"/tool/":              "tool",
		"/tool/help.html":     "help",
		"/tool/assets/app.js": "js",
	} {
		response, content := get(t, serving(dir), address)
		assert.Equal(t, http.StatusOK, response.StatusCode, address)
		assert.Equal(t, expected, content)
		assert.Equal(t, "no-cache", response.Header.Get("Cache-Control"))
	}
	response, _ := get(t, serving(dir), "/tool")
	assert.Equal(t, http.StatusMovedPermanently, response.StatusCode)
	assert.Equal(t, "tool/", response.Header.Get("Location"))
	for _, missing := range []string{"/nothing/", "/tool/missing.js", "/note.html"} {
		response, _ = get(t, serving(dir), missing)
		assert.Equal(t, http.StatusNotFound, response.StatusCode, missing)
	}
}

func TestTheHomePageListsThePages(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_, content := get(t, serving(dir), "/")
	assert.Contains(t, content, "No page yet")

	old := write(t, "", dir, "report", "index.html")
	require.NoError(t, os.Chtimes(old, time.Time{}, time.Now().Add(-time.Hour)))
	write(t, "", dir, "What is <new>", "index.html")

	response, content := get(t, serving(dir), "/")
	assert.Equal(t, "text/html; charset=utf-8", response.Header.Get("Content-Type"))
	assert.Contains(t, content, "Your pages")
	assert.Contains(t, content, `href="./What%20is%20%3Cnew%3E/"`)
	assert.Contains(t, content, "What is &lt;new&gt;")
	assert.Less(t, strings.Index(content, "What%20is"), strings.Index(content, "./report/"), "the last changed first")
}

func TestAnEditShowsOnTheNextLoad(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	first, older := filepath.Dir(write(t, "v1", t.TempDir(), "index.html")), filepath.Dir(write(t, "v2", t.TempDir(), "index.html"))
	day := time.Now().Add(-24 * time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(older, "index.html"), day, day))
	require.NoError(t, os.Symlink(first, filepath.Join(dir, "page")))
	response, _ := get(t, serving(dir), "/page/")
	headers := []string{"If-None-Match", response.Header.Get("ETag"), "If-Modified-Since", response.Header.Get("Last-Modified")}

	response, _ = get(t, serving(dir), "/page/", headers...)
	assert.Equal(t, http.StatusNotModified, response.StatusCode)

	require.NoError(t, os.Remove(filepath.Join(dir, "page")))
	require.NoError(t, os.Symlink(older, filepath.Join(dir, "page")))
	response, content := get(t, serving(dir), "/page/", headers...)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, "v2", content)
}

func TestHiddenFilesAreNeverOnline(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, "a", dir, "tool", "a.html")
	write(t, "secret", dir, "tool", ".env")
	write(t, "secret", dir, "tool", ".git", "config")
	write(t, "copy", dir, ".kept", "copy", "index.html")
	write(t, "outside", filepath.Dir(dir), "outside.html")

	for _, address := range []string{"/tool/.env", "/tool/.git/config", "/.kept/copy/", "/tool/%2eenv", "/../outside.html"} {
		response, content := get(t, serving(dir), address)
		assert.Equal(t, http.StatusNotFound, response.StatusCode, address)
		assert.NotContains(t, content, "secret")
	}
	_, content := get(t, serving(dir), "/tool/")
	assert.Contains(t, content, "a.html")
	assert.NotContains(t, content, ".env")
	assert.NotContains(t, content, ".git")
}

func TestThePagesAreOnlyRead(t *testing.T) {
	t.Parallel()
	recorder := httptest.NewRecorder()
	serving(t.TempDir()).ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", http.NoBody))
	assert.Equal(t, http.StatusMethodNotAllowed, recorder.Code)
}

func TestAFolderThatCannotBeReadIsTold(t *testing.T) {
	t.Parallel()
	response, _ := get(t, serving(write(t, "", t.TempDir(), "file")), "/")
	assert.Equal(t, http.StatusInternalServerError, response.StatusCode)
}
