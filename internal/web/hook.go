package web

import (
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Gautam-J/lifeos-admin/internal/hook"
	"github.com/Gautam-J/lifeos-admin/internal/todos"
)

// reminderHook runs a button of a reminder notification. It sits outside
// Cloudflare Access, so the signature of the link is the only check.
func reminderHook(key []byte, svc *todos.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// One log line per refused call; never the signature or n.
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		w = ww
		defer func() {
			if s := ww.Status(); s >= 400 && s < 500 {
				slog.Info("hook refused", "id", chi.URLParam(r, "id"), "action", chi.URLParam(r, "action"), "status", s)
			}
		}()
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		action := chi.URLParam(r, "action")
		if !slices.Contains(hook.Actions, action) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		id, ok := routeID(w, r)
		if !ok {
			return
		}
		n, err := strconv.ParseInt(r.URL.Query().Get("n"), 10, 64)
		if err != nil || !hook.Valid(key, id, action, n, r.URL.Query().Get("s")) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		acted, err := svc.ReminderAction(r.Context(), id, action, time.Unix(n, 0))
		if err != nil {
			fail(w, err)
			return
		}
		slog.Info("hook", "id", id, "action", action, "acted", acted)
		// A stale tap is still 200: the notification is gone, and there is nothing to retry.
		writeJSON(w, http.StatusOK, map[string]bool{"acted": acted})
	}
}
