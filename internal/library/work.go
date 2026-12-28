package library

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	// ErrNotFolder is a file: a page is a folder, which other files can join.
	ErrNotFolder = errors.New("NOT_A_FOLDER")
	// ErrNotPage is a folder without an HTML file.
	ErrNotPage = errors.New("NOT_A_PAGE")
	// ErrTooWide is a folder that holds more than a page.
	ErrTooWide = errors.New("FOLDER_TOO_WIDE")
	// ErrNoName is a name nothing can be made of.
	ErrNoName = errors.New("NO_NAME")
)

// Work returns the absolute path of the folder that is to go online, once it is a page. home is the
// home folder of the user, which is never one.
func Work(path, home string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err //nolint:wrapcheck // no current folder
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err //nolint:wrapcheck // names the file
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%w: %w", ErrNotFolder, advice(path))
	}
	if _, above := inside(path, home); above {
		return "", fmt.Errorf("%w: %s holds your home folder, choose the folder of the page", ErrTooWide, path)
	}
	if exists(path, ".git") && !exists(path, "index.html") {
		return "", fmt.Errorf("%w: %s is a whole repository, choose the folder of the page", ErrTooWide, path)
	}
	files, err := os.ReadDir(path)
	if err != nil {
		return "", err //nolint:wrapcheck // names the folder
	}
	if !slices.ContainsFunc(files, func(file os.DirEntry) bool { return isHTML(file.Name()) }) {
		return "", fmt.Errorf("%w: %s holds no HTML file", ErrNotPage, path)
	}
	return path, nil
}

// advice says how the file at path becomes a page.
func advice(path string) error {
	folder, name := filepath.Split(path)
	switch {
	case !isHTML(name):
		return fmt.Errorf("a page is a folder of HTML files, and %s is a file", path)
	case strings.EqualFold(name, "index.html"):
		return fmt.Errorf("a page is a folder: publish %s", filepath.Clean(folder))
	}
	folder = filepath.Join(folder, strings.TrimSuffix(name, filepath.Ext(name)))
	if exists(folder, "") {
		return fmt.Errorf("a page is a folder, and %s exists already: move the file into it, under a name it does not have, "+
			"if it belongs to that page, or into a new folder", folder)
	}
	return fmt.Errorf("a page is a folder: move the file to %s, then publish %s", filepath.Join(folder, "index.html"), folder)
}

func inside(folder, path string) (string, bool) {
	relative, err := filepath.Rel(folder, path)
	return relative, err == nil && relative != ".." && !strings.HasPrefix(relative, "../")
}

func exists(folder, name string) bool {
	_, err := os.Stat(filepath.Join(folder, name))
	return err == nil
}

func isHTML(name string) bool {
	extension := strings.ToLower(filepath.Ext(name))
	return extension == ".html" || extension == ".htm"
}

// plain are the names every project gives the folder it builds: the one above tells more.
var plain = []string{"dist", "build", "out", "public"}

// Name is the entry of the page of a work: the name asked for, or the one of its folder, in what an
// address takes.
func Name(work, asked string) (string, error) {
	for asked == "" && slices.Contains(plain, slug(filepath.Base(work))) {
		work = filepath.Dir(work)
	}
	name := slug(cmp.Or(asked, filepath.Base(work)))
	if name == "" {
		return "", fmt.Errorf("%w: give one after the folder", ErrNoName)
	}
	return name, nil
}

// letters are the ones that hold two, which no accent explains.
var letters = strings.NewReplacer("œ", "oe", "æ", "ae", "ß", "ss")

// slug keeps the letters and the digits of a name, without the accents, and a dash for the rest.
func slug(name string) string {
	var out strings.Builder
	for _, letter := range norm.NFKD.String(letters.Replace(strings.ToLower(name))) {
		switch {
		case letter >= 'a' && letter <= 'z', letter >= '0' && letter <= '9':
			out.WriteRune(letter)
		case unicode.Is(unicode.Mn, letter):
		case !strings.HasSuffix(out.String(), "-"):
			out.WriteByte('-')
		}
	}
	return strings.Trim(out.String(), "-")
}

// Passing tells whether a work is in a folder that goes once the work ends: one of the temporary
// folders given, or a worktree git links to a repository.
func Passing(work string, temporary ...string) bool {
	for _, folder := range temporary {
		if _, in := inside(folder, work); in {
			return true
		}
	}
	for folder := work; ; folder = filepath.Dir(folder) {
		// The .git of a linked worktree is a file, which names its folder in the repository.
		link, err := os.ReadFile(filepath.Join(folder, ".git")) //nolint:gosec // above the work the user chose
		if err == nil {
			return strings.Contains(string(link), "/worktrees/")
		}
		if exists(folder, ".git") || folder == filepath.Dir(folder) {
			return false
		}
	}
}
