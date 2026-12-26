package site

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
)

// Preview serves the site from memory and builds it again after a change.
type Preview struct {
	source fs.FS
	mu     sync.Mutex
	seen   time.Time
	files  Files
	err    error
}

// NewPreview serves the site in source.
func NewPreview(source fs.FS) *Preview { return &Preview{source: source} }

func (p *Preview) current() (Files, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	newest, err := newestChange(p.source)
	if err != nil {
		return nil, err
	}
	if p.files == nil || !newest.Equal(p.seen) {
		p.files, p.err = Build(p.source, "", time.Now(), "")
		p.seen = newest
	}
	return p.files, p.err
}

func newestChange(source fs.FS) (newest time.Time, err error) {
	for _, root := range []string{"_config.yml", "_data", "_posts_en", "_posts_he", "assets", "templates"} {
		err = fs.WalkDir(source, root, func(_ string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := entry.Info()
			if err == nil && info.ModTime().After(newest) {
				newest = info.ModTime()
			}
			return err
		})
		if err != nil {
			return newest, err
		}
	}
	return newest, nil
}

// ServeHTTP finds pages the way GitHub Pages does.
func (p *Preview) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	files, err := p.current()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" || strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	for _, candidate := range []string{name, name + ".html"} {
		if data, found := files[candidate]; found {
			w.Header().Set("Cache-Control", "no-store")
			http.ServeContent(w, r, path.Base(candidate), time.Time{}, bytes.NewReader(data))
			return
		}
	}
	if _, found := files[name+"/index.html"]; found {
		http.Redirect(w, r, "/"+name+"/", http.StatusMovedPermanently)
		return
	}
	http.NotFound(w, r)
}
