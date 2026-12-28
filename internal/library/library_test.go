package library_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hubloo/pages/internal/library"
)

// page makes a folder whose index.html holds content, and returns its path.
func page(t *testing.T, content string, path ...string) string {
	t.Helper()
	return filepath.Dir(write(t, content, append(path, "index.html")...))
}

// read returns what a file of a page holds.
func read(t *testing.T, dir library.Dir, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(string(dir), name))
	require.NoError(t, err)
	return string(content)
}

func names(t *testing.T, dir library.Dir) []string {
	t.Helper()
	pages, err := dir.Pages()
	require.NoError(t, err)
	names := []string{}
	for _, page := range pages {
		names = append(names, page.Name)
	}
	return names
}

func TestAPageFollowsItsWork(t *testing.T) {
	t.Parallel()
	dir := library.Dir(filepath.Join(t.TempDir(), "Pages"))
	report := page(t, "v1", t.TempDir(), "report")
	require.NoError(t, dir.Publish(library.Request{Work: report, Name: "report"}))

	write(t, "v2", report, "index.html")
	write(t, "more", report, "appendix.html")

	assert.Equal(t, "v2", read(t, dir, "report/index.html"))
	assert.Equal(t, "more", read(t, dir, "report/appendix.html"))
	assert.Equal(t, []string{"report"}, names(t, dir))
	assert.True(t, dir.Has("report"))
	assert.False(t, dir.Has("other"))

	require.NoError(t, os.RemoveAll(report))
	assert.False(t, dir.Has("report"))
	assert.Empty(t, names(t, dir))
}

func TestAFolderThatDoesNotExistYetHasNoPage(t *testing.T) {
	t.Parallel()
	assert.Empty(t, names(t, library.Dir(filepath.Join(t.TempDir(), "Pages"))))

	_, err := library.Dir(write(t, "", t.TempDir(), "file")).Pages()
	require.Error(t, err)
}

func TestANameOpensOnePage(t *testing.T) {
	t.Parallel()
	dir, work := library.Dir(t.TempDir()), t.TempDir()
	first, second := page(t, "first", work, "a", "report"), page(t, "second", work, "b", "report")
	require.NoError(t, dir.Publish(library.Request{Work: first, Name: "report"}))

	require.NoError(t, dir.Publish(library.Request{Work: first, Name: "report"}), "the same page again")
	err := dir.Publish(library.Request{Work: second, Name: "report"})
	require.ErrorIs(t, err, library.ErrTaken)
	require.ErrorContains(t, err, first)
	assert.Equal(t, "first", read(t, dir, "report/index.html"))

	require.NoError(t, dir.Publish(library.Request{Work: second, Name: "report", Replace: true}))
	assert.Equal(t, "second", read(t, dir, "report/index.html"))

	require.NoError(t, os.RemoveAll(second))
	require.NoError(t, dir.Publish(library.Request{Work: first, Name: "report"}), "the name of a page that is gone is free")
	assert.Equal(t, "first", read(t, dir, "report/index.html"))
}

func TestACopyStaysWithoutItsHiddenFiles(t *testing.T) {
	t.Parallel()
	dir, work := library.Dir(t.TempDir()), page(t, "tool", t.TempDir(), "dist")
	write(t, "js", work, "assets", "app.js")
	write(t, "secret", work, ".env")
	request := library.Request{Work: work, Name: "tool", Keep: true}
	require.NoError(t, dir.Publish(request))

	write(t, "tool v2", work, "index.html")
	assert.Equal(t, "tool", read(t, dir, "tool/index.html"))
	assert.Equal(t, "js", read(t, dir, "tool/assets/app.js"))
	assert.NoFileExists(t, filepath.Join(string(dir), "tool", ".env"))
	entries, err := dir.Entries()
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.True(t, entries[0].Copy)

	require.ErrorIs(t, dir.Publish(request), library.ErrTaken, "a copy may be all that is left")
	request.Replace = true
	require.NoError(t, dir.Publish(request))
	assert.Equal(t, "tool v2", read(t, dir, "tool/index.html"))

	request.Keep = false
	require.NoError(t, dir.Publish(request))
	assert.NoDirExists(t, filepath.Join(string(dir), ".kept", "tool"), "a copy goes with its page")
	require.NoError(t, os.RemoveAll(work))
	assert.False(t, dir.Has("tool"))
}

func TestAPageBecomesACopyOfItsWork(t *testing.T) {
	t.Parallel()
	dir := library.Dir(t.TempDir())
	request := library.Request{Work: page(t, "report", t.TempDir(), "report"), Name: "report"}
	require.NoError(t, dir.Publish(request))

	request.Keep = true
	require.NoError(t, dir.Publish(request))

	require.NoError(t, os.RemoveAll(request.Work))
	assert.Equal(t, "report", read(t, dir, "report/index.html"))
}

func TestACopyThatFailsLeavesThePage(t *testing.T) {
	t.Parallel()
	dir, work := library.Dir(t.TempDir()), page(t, "tool", t.TempDir(), "dist")
	request := library.Request{Work: work, Name: "tool", Keep: true, Replace: true}
	require.NoError(t, dir.Publish(request))
	require.NoError(t, os.Symlink(filepath.Dir(work), filepath.Join(work, "loop")))

	require.ErrorContains(t, dir.Publish(request), "loop")

	assert.Equal(t, "tool", read(t, dir, "tool/index.html"))
	assert.NoDirExists(t, filepath.Join(string(dir), ".kept", ".new"))
	request.Work = filepath.Join(work, "nothing")
	require.ErrorIs(t, dir.Publish(request), os.ErrNotExist)
}

func TestWhatTheUserWroteIsNeverTouched(t *testing.T) {
	t.Parallel()
	dir := library.Dir(t.TempDir())
	note := page(t, "mine", string(dir), "note")
	work := page(t, "another", t.TempDir(), "note")

	require.ErrorIs(t, dir.Publish(library.Request{Work: work, Name: "note", Keep: true, Replace: true}), library.ErrNotLink)
	require.ErrorIs(t, dir.Remove("note"), library.ErrNotLink)
	assert.Equal(t, "mine", read(t, dir, "note/index.html"))

	entries, err := dir.Entries()
	require.NoError(t, err)
	assert.Equal(t, []library.Entry{{Name: "note", Work: note}}, entries)
}

func TestRemovingAPageLeavesItsWork(t *testing.T) {
	t.Parallel()
	dir, report := library.Dir(t.TempDir()), page(t, "report", t.TempDir(), "report")
	require.NoError(t, dir.Publish(library.Request{Work: report, Name: "report"}))
	require.NoError(t, dir.Publish(library.Request{Work: report, Name: "copy", Keep: true}))

	require.NoError(t, dir.Remove("https://pages.example.com/report/"))
	require.NoError(t, dir.Remove("copy"))

	assert.Empty(t, names(t, dir))
	assert.NoDirExists(t, filepath.Join(string(dir), ".kept", "copy"))
	assert.FileExists(t, filepath.Join(report, "index.html"))
	require.ErrorIs(t, dir.Remove("report"), library.ErrNoPage)
}

func TestTheEntriesTellThePagesThatAreGone(t *testing.T) {
	t.Parallel()
	dir, report := library.Dir(t.TempDir()), page(t, "report", t.TempDir(), "report")
	require.NoError(t, dir.Publish(library.Request{Work: report, Name: "report"}))
	write(t, "a file is not a page", string(dir), "note.html")
	require.NoError(t, os.RemoveAll(report))

	entries, err := dir.Entries()

	require.NoError(t, err)
	assert.Equal(t, []library.Entry{{Name: "report", Work: report, Gone: true}}, entries)
	assert.False(t, dir.Has("note.html"))
}

func TestAFolderThatCannotBeWrittenIsTold(t *testing.T) {
	t.Parallel()
	work := page(t, "report", t.TempDir(), "report")
	dir := library.Dir(filepath.Join(work, "index.html", "Pages"))
	require.Error(t, dir.Publish(library.Request{Work: work, Name: "report"}))
	require.Error(t, dir.Publish(library.Request{Work: work, Name: "report", Keep: true}))

	blocked := library.Dir(t.TempDir())
	write(t, "", string(blocked), ".new", "file")
	require.Error(t, blocked.Publish(library.Request{Work: work, Name: "report"}))
}

func TestAWorkOfTheFolderIsAlreadyOnline(t *testing.T) {
	t.Parallel()
	dir := library.Dir("/Users/you/Pages")

	address, online := dir.Inside("/Users/you/Pages/trip/day")
	assert.True(t, online)
	assert.Equal(t, "trip/day", address)
	_, online = dir.Inside("/Users/you/Pages-old/trip")
	assert.False(t, online)
}
