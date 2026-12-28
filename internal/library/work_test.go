package library_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hubloo/pages/internal/library"
)

// write makes a file and its folders, and returns its path.
func write(t *testing.T, content string, path ...string) string {
	t.Helper()
	file := filepath.Join(path...)
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o750))
	require.NoError(t, os.WriteFile(file, []byte(content), 0o600))
	return file
}

func TestAFileIsToldHowToBecomeAPage(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	for name, told := range map[string]string{
		"report.html":     "move the file to " + filepath.Join(home, "report", "index.html") + ", then publish " + filepath.Join(home, "report"),
		"tool/index.html": "publish " + filepath.Join(home, "tool"),
		"picture.png":     "a folder of HTML files",
	} {
		_, err := library.Work(write(t, "", home, name), home)
		require.ErrorIs(t, err, library.ErrNotFolder)
		require.ErrorContains(t, err, told)
	}
	_, err := library.Work(write(t, "", home, "tool.html"), home)
	require.ErrorContains(t, err, filepath.Join(home, "tool")+" exists already", "nothing is written over")
	_, err = library.Work(filepath.Join(home, "nothing"), home)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestAPageIsAFolderOfHTMLFiles(t *testing.T) {
	t.Parallel()
	home := filepath.Join(t.TempDir(), "you")
	write(t, "", home, "app", "src", "app.js")
	write(t, "", home, "app", ".git", "config")
	docs := filepath.Dir(write(t, "", home, "app", "docs", "Guide.HTML"))

	work, err := library.Work(docs, home)
	require.NoError(t, err, "a folder without an index.html lists its files")
	assert.Equal(t, docs, work)

	_, err = library.Work(filepath.Join(home, "app", "src"), home)
	require.ErrorIs(t, err, library.ErrNotPage)
	for _, wide := range []string{home, filepath.Dir(home), "/", filepath.Join(home, "app")} {
		_, err := library.Work(wide, home)
		require.ErrorIs(t, err, library.ErrTooWide, wide)
	}

	write(t, "", home, "app", "index.html")
	_, err = library.Work(filepath.Join(home, "app"), home)
	require.NoError(t, err, "a repository that is a page")
}

func TestTheNameOfAPageFitsAnAddress(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ work, asked, name string }{
		{"/work/Café & Smörgåsbord", "", "cafe-smorgasbord"},
		{"/work/Cafe\u0301", "", "cafe"},
		{"/work/report", "Œuvre 2.0", "oeuvre-2-0"},
		{"/work/My tool/build/dist", "", "my-tool"},
		{"/work/My tool/dist", "public", "public"},
	} {
		name, err := library.Name(test.work, test.asked)
		require.NoError(t, err)
		assert.Equal(t, test.name, name)
	}
	for _, asked := range []string{"!", "日本"} {
		_, err := library.Name("/work/report", asked)
		require.ErrorIs(t, err, library.ErrNoName, asked)
	}
	_, err := library.Name("/dist", "")
	require.ErrorIs(t, err, library.ErrNoName)
}

func TestSomeFoldersGoWhenTheWorkEnds(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	repository := write(t, "", folder, "app", "docs", "report.html")
	require.NoError(t, os.Mkdir(filepath.Join(folder, "app", ".git"), 0o750))
	worktree := write(t, "", folder, "app", ".worktrees", "fix", "docs", "report.html")
	write(t, "gitdir: ../../.git/worktrees/fix\n", folder, "app", ".worktrees", "fix", ".git")
	submodule := write(t, "", folder, "app", "theme", "index.html")
	write(t, "gitdir: ../.git/modules/theme\n", folder, "app", "theme", ".git")
	alone := write(t, "", folder, "report.html")

	assert.True(t, library.Passing(worktree))
	assert.True(t, library.Passing(filepath.Join(folder, "app", ".worktrees", "fix")))
	for _, stays := range []string{repository, submodule, alone} {
		assert.False(t, library.Passing(stays, "/nowhere"), stays)
	}
	assert.True(t, library.Passing(alone, "/nowhere", folder))
}
