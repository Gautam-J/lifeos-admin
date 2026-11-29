// Package web serves the app: the JSON API and the built React files.
package web

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/events"
)

// Deps holds what the router needs.
type Deps struct {
	Check *access.Check
	// Static holds the built app: index.html and assets/.
	Static fs.FS
	Events *events.Hub
}

// NewRouter returns the handler of the service. The check of Cloudflare
// Access is the outermost layer.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Get("/api/events", d.Events.ServeHTTP)
	r.Handle("/api/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	}))
	r.Handle("/*", static(d.Static))
	return d.Check.Require(r)
}

// static serves a file of the app. Vite names the files of assets/ by their
// content, so a browser keeps them for good. Each other path that is not a
// file is a route of the app and gets index.html, which a browser must ask
// for again each time.
func static(files fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		info, err := fs.Stat(files, name)
		if err == nil && !info.IsDir() {
			w.Header().Set("Cache-Control", cacheControl(name))
			http.ServeFileFS(w, r, files, name)
			return
		}
		if strings.HasPrefix(name, "assets/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, files, "index.html")
	})
}

func cacheControl(name string) string {
	if strings.HasPrefix(name, "assets/") {
		return "public, max-age=31536000, immutable"
	}
	return "no-cache"
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
