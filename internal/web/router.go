// Package web serves the app: the JSON API and the built React files.
package web

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/habits"
	"github.com/Gautam-J/lifeos-admin/internal/journal"
	"github.com/Gautam-J/lifeos-admin/internal/todos"
)

// Deps holds what the router needs.
type Deps struct {
	Check *access.Check
	// Static holds the built app: index.html and assets/.
	Static fs.FS
	Events *events.Hub
	Todos  *todos.Service
	// HookKey signs the links of the buttons of a reminder.
	HookKey []byte
	// Journal writes to Outline; nil when no Outline token is set.
	Journal *journal.Client
	// Habits is the habit tracker; nil answers its routes with 503.
	Habits *habits.Service
}

// NewRouter returns the handler of the service. Cloudflare Access guards
// every route but the buttons of a reminder, which carry a signature.
func NewRouter(d Deps) http.Handler {
	outer := chi.NewRouter()
	// Handle, not Post: chi would send other methods on to Access, not answer 405.
	outer.Handle("/hook/r/{id}/{action}", reminderHook(d.HookKey, d.Todos))
	r := chi.NewRouter()
	r.Get("/api/events", d.Events.ServeHTTP)
	(&api{todos: d.Todos, journal: d.Journal, habits: d.Habits}).routes(r)
	r.Handle("/api/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	}))
	r.Handle("/*", static(d.Static))
	outer.Mount("/", d.Check.Require(r))
	return outer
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
