package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"strings"
)

// Mount serves the kit's CSS and JS at <base>/_kit/ on mux.
func (s *Site) Mount(mux *http.ServeMux) { mux.Handle("GET "+s.cfg.Base+"/_kit/", s.Assets()) }

// Assets serves the kit's static files. A request carrying the current ?v= hash is cached for a
// year; anything else must revalidate, so a new kit version shows up at once.
func (s *Site) Assets() http.Handler {
	files := http.StripPrefix(s.cfg.Base+"/_kit/", http.FileServerFS(s.static))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, s.cfg.Base+"/_kit/")
		if strings.HasSuffix(name, ".webmanifest") {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		if v, ok := s.version[name]; ok && r.URL.Query().Get("v") == v {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}

func (s *Site) asset(name string) string {
	return s.cfg.Base + "/_kit/" + name + "?v=" + s.version[name]
}

func (s *Site) hashAssets() error {
	return fs.WalkDir(s.static, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(s.static, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		s.version[p] = hex.EncodeToString(sum[:4])
		return nil
	})
}
