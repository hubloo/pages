// Package site is the web site of the pages.
package site

import (
	"cmp"
	_ "embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rs/zerolog"

	"github.com/hubloo/pages/internal/config"
	"github.com/hubloo/pages/internal/library"
)

//go:embed home.html
var homePage string

var home = template.Must(template.New("home").Parse(homePage))

// Site serves the pages of a folder.
type Site struct {
	dir   library.Dir
	title string
	files http.Handler
	log   zerolog.Logger
}

// New returns the site of the pages of a configuration.
func New(cfg config.Config, log zerolog.Logger) *Site {
	return &Site{dir: library.Dir(cfg.Dir), title: cfg.Title, files: http.FileServer(visible{http.Dir(cfg.Dir)}), log: log}
}

func (s *Site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "The pages are read only.", http.StatusMethodNotAllowed)
		return
	}
	address := path.Clean("/" + r.URL.Path)
	page, _, _ := strings.Cut(address[1:], "/")
	// The browser asks again each time: an edit shows on the next load.
	w.Header().Set("Cache-Control", "no-cache")
	switch {
	case address == "/":
		s.home(w)
	case hidden(address), !s.dir.Has(page):
		http.NotFound(w, r)
	default:
		// A date would not do: a page may change twice in a second, or now open an older file.
		r.Header.Del("If-Modified-Since")
		if tag := s.tag(address); tag != "" {
			w.Header().Set("ETag", tag)
		}
		s.files.ServeHTTP(w, r)
	}
}

// tag changes with the file an address opens. The address is a clean one: it never leaves the folder.
func (s *Site) tag(address string) string {
	file := filepath.Join(string(s.dir), filepath.FromSlash(address))
	info, err := os.Stat(file) //nolint:gosec // a clean address
	if err == nil && info.IsDir() {
		info, err = os.Stat(filepath.Join(file, "index.html")) //nolint:gosec // a clean address
	}
	if err != nil {
		return ""
	}
	return fmt.Sprintf(`"%x-%x"`, info.ModTime().UnixNano(), info.Size())
}

// home lists the pages, the last changed first.
func (s *Site) home(w http.ResponseWriter) {
	pages, err := s.dir.Pages()
	if err != nil {
		s.log.Error().Err(err).Msg("pages not listed")
		http.Error(w, "The pages cannot be listed.", http.StatusInternalServerError)
		return
	}
	slices.SortFunc(pages, func(a, b library.Page) int {
		return cmp.Or(b.Changed.Compare(a.Changed), strings.Compare(a.Name, b.Name))
	})

	type line struct{ Link, Name, Day string }
	content := struct {
		Title string
		Pages []line
	}{Title: s.title}
	for _, page := range pages {
		link := "./" + url.PathEscape(page.Name) + "/"
		content.Pages = append(content.Pages, line{Link: link, Name: page.Name, Day: page.Changed.Local().Format("2006-01-02 15:04")})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := home.Execute(w, content); err != nil {
		s.log.Warn().Err(err).Msg("home page not sent")
	}
}

// hidden tells whether a file or one of its folders starts with a dot.
func hidden(address string) bool { return strings.Contains(address, "/.") }

// visible leaves the hidden files out of the folders http.FileServer lists.
type visible struct{ http.FileSystem }

func (v visible) Open(name string) (http.File, error) {
	file, err := v.FileSystem.Open(name)
	if err != nil {
		return nil, err //nolint:wrapcheck // http.FileServer tells its kind
	}
	return listing{file}, nil
}

type listing struct{ http.File }

func (l listing) Readdir(count int) ([]fs.FileInfo, error) {
	files, err := l.File.Readdir(count)
	files = slices.DeleteFunc(files, func(file fs.FileInfo) bool { return strings.HasPrefix(file.Name(), ".") })
	return files, err //nolint:wrapcheck // http.FileServer tells its kind
}
