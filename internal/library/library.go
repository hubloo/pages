// Package library is the folder of the pages. A page is a folder of HTML files: a folder in it, or a
// link to one elsewhere, so that nothing is copied and an edit shows at once.
package library

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// kept is the folder of the copies. Its name is hidden, so that they open through their links only.
const kept = ".kept"

var (
	// ErrTaken is a name that opens another page.
	ErrTaken = errors.New("NAME_TAKEN")
	// ErrNotLink is an entry a person wrote themselves, which no command writes over.
	ErrNotLink = errors.New("NOT_A_LINK")
	// ErrNoPage is a name without a page.
	ErrNoPage = errors.New("NO_SUCH_PAGE")
)

// Dir is the folder of the pages.
type Dir string

// Page is a page that is online.
type Page struct {
	Name    string
	Changed time.Time
}

// Entry is a page as its owner sees it.
type Entry struct {
	Name string
	// Work is where the work is.
	Work string
	// Copy tells that the work is a copy, Gone that it is not there any more.
	Copy, Gone bool
}

// Request is what to put online.
type Request struct {
	// Work is the absolute path of a folder, from Work.
	Work string
	// Name is the entry to make, from Name.
	Name string
	// Keep copies the work, for a page that stays when the original goes.
	Keep bool
	// Replace gives this page the name of another one.
	Replace bool
}

// Has tells whether a name opens a page: a link whose work is gone does not.
func (d Dir) Has(name string) bool {
	work, err := os.Stat(d.path(name))
	return err == nil && work.IsDir()
}

// Inside returns the address of a work that is already in the folder of the pages.
func (d Dir) Inside(work string) (string, bool) { return inside(string(d), work) }

// Pages lists the pages that are online.
func (d Dir) Pages() ([]Page, error) {
	pages := []Page{}
	err := d.each(func(name string, work fs.FileInfo) {
		if work == nil {
			return
		}
		if index, err := os.Stat(filepath.Join(d.path(name), "index.html")); err == nil {
			work = index
		}
		pages = append(pages, Page{Name: name, Changed: work.ModTime()})
	})
	return pages, err
}

// Entries lists the pages for their owner, the ones whose work is gone too.
func (d Dir) Entries() ([]Entry, error) {
	entries := []Entry{}
	err := d.each(func(name string, work fs.FileInfo) {
		entry := Entry{Name: name, Work: d.path(name), Gone: work == nil}
		if target, err := os.Readlink(entry.Work); err == nil {
			entry.Work, entry.Copy = target, target == d.copy(name)
		}
		entries = append(entries, entry)
	})
	return entries, err
}

// each gives the pages, with the folder they open, or nil when it is gone.
func (d Dir) each(found func(name string, work fs.FileInfo)) error {
	entries, err := os.ReadDir(string(d))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err //nolint:wrapcheck // names the folder
	}
	for _, entry := range entries {
		work, err := os.Stat(d.path(entry.Name()))
		switch {
		case strings.HasPrefix(entry.Name(), "."):
		case err != nil:
			found(entry.Name(), nil)
		case work.IsDir():
			found(entry.Name(), work)
		}
	}
	return nil
}

// Publish makes the page of a request.
func (d Dir) Publish(r Request) error {
	switch current, err := os.Readlink(d.path(r.Name)); {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("%w: %s is a page by itself, choose another name", ErrNotLink, d.path(r.Name))
	case current == r.Work && !r.Keep:
		return nil
	case current != r.Work && d.Has(r.Name) && !r.Replace:
		return fmt.Errorf("%w: %s opens %s, choose another name or add --replace", ErrTaken, r.Name, current)
	}

	if err := os.MkdirAll(filepath.Join(string(d), kept), 0o750); err != nil {
		return err //nolint:wrapcheck // names the folder
	}
	if !r.Keep {
		if err := d.link(r.Work, r.Name); err != nil {
			return err
		}
		return os.RemoveAll(d.copy(r.Name)) //nolint:wrapcheck // names the copy
	}
	fresh := d.copy(".new")
	if err := errors.Join(os.RemoveAll(fresh), duplicate(r.Work, fresh)); err != nil {
		return errors.Join(err, os.RemoveAll(fresh))
	}
	if err := errors.Join(os.RemoveAll(d.copy(r.Name)), os.Rename(fresh, d.copy(r.Name))); err != nil {
		return err
	}
	return d.link(d.copy(r.Name), r.Name)
}

// link makes a page open work, in one step: the page is never missing in between.
func (d Dir) link(work, name string) error {
	fresh := d.path(".new")
	if err := os.Remove(fresh); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err //nolint:wrapcheck // names the link
	}
	if err := os.Symlink(work, fresh); err != nil {
		return err //nolint:wrapcheck // names the link
	}
	return os.Rename(fresh, d.path(name)) //nolint:wrapcheck // names both
}

// Remove takes a page offline, from its name or its address. The work it was a link to does not
// change.
func (d Dir) Remove(name string) error {
	name = path.Base(name)
	_, err := os.Readlink(d.path(name))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%w: %s", ErrNoPage, name)
	case err != nil:
		return fmt.Errorf("%w: %s is the work itself, delete it yourself", ErrNotLink, d.path(name))
	}
	return errors.Join(os.Remove(d.path(name)), os.RemoveAll(d.copy(name)))
}

func (d Dir) path(name string) string { return filepath.Join(string(d), name) }

func (d Dir) copy(name string) string { return filepath.Join(string(d), kept, name) }

// duplicate copies a file or a folder, without its hidden files.
func duplicate(from, to string) error {
	info, err := os.Stat(from)
	if err != nil {
		return err //nolint:wrapcheck // names the file
	}
	if !info.IsDir() {
		content, err := os.ReadFile(from) //nolint:gosec // the user chose this file
		if err != nil {
			return err //nolint:wrapcheck // names the file
		}
		return os.WriteFile(to, content, 0o600) //nolint:wrapcheck,gosec // names the file, in the folder of the copies
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return err //nolint:wrapcheck // names the folder
	}
	if err := os.Mkdir(to, 0o750); err != nil {
		return err //nolint:wrapcheck // names the folder
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		source := filepath.Join(from, entry.Name())
		// Such a link may lead to a folder that holds it, without an end.
		if target, err := os.Stat(source); err == nil && target.IsDir() && !entry.IsDir() {
			return fmt.Errorf("%s is a link to a folder, which a copy cannot take", source)
		}
		if err := duplicate(source, filepath.Join(to, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}
