package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Gautam-J/lifeos-admin/internal/habits"
	"github.com/Gautam-J/lifeos-admin/internal/journal"
	"github.com/Gautam-J/lifeos-admin/internal/todos"
)

// maxBody is the largest body that a route reads.
const maxBody = 64 << 10

type api struct {
	todos   *todos.Service
	journal *journal.Client
	habits  *habits.Service
}

func (a *api) routes(r chi.Router) {
	r.Get("/api/sidebar", a.sidebar)
	r.Get("/api/matrix", a.matrix)
	r.Get("/api/lists/{name}", a.list)
	r.Get("/api/areas/{id}", a.area)
	r.Get("/api/projects/{id}", a.project)
	r.Post("/api/areas", a.createArea)
	r.Post("/api/areas/{id}/actions", a.actArea)
	r.Post("/api/projects", a.createProject)
	r.Post("/api/projects/{id}/actions", a.actProject)
	r.Get("/api/search", a.search)
	r.Post("/api/reorder", a.reorder)
	r.Post("/api/todos", a.create)
	r.Post("/api/todos/bulk", a.bulk)
	r.Get("/api/todos/{id}", a.get)
	r.Post("/api/todos/{id}/actions", a.act)
	r.Put("/api/todos/{id}/repeat", a.setRepeat)
	r.Post("/api/todos/{id}/repeat/actions", a.repeatAction)
	r.Post("/api/todos/{id}/checklist", a.addItem)
	r.Patch("/api/checklist/{id}", a.setItem)
	r.Delete("/api/checklist/{id}", a.deleteItem)
	r.Post("/api/journal/log", a.logJournal)
	r.Get("/api/habits", a.listHabits)
	r.Post("/api/habits", a.createHabit)
	r.Get("/api/habits/{id}", a.getHabit)
	r.Post("/api/habits/{id}/actions", a.actHabit)
	r.Put("/api/habits/{id}/days/{day}", a.setHabitDay)
	r.Delete("/api/habits/{id}/days/{day}", a.setHabitDay)
}

// logJournal adds the text to the Log of today's journal page in Outline.
func (a *api) logJournal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
	}
	if !decode(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.Text) == "" {
		writeError(w, http.StatusBadRequest, "text is empty")
		return
	}
	if a.journal == nil {
		writeError(w, http.StatusServiceUnavailable, "the journal is not set up")
		return
	}
	url, line, err := a.journal.Log(r.Context(), time.Now(), body.Text)
	if err != nil {
		slog.Error("api: journal log", "err", err)
		writeError(w, http.StatusBadGateway, "outline failed")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"url": url, "line": line})
}

// writeJSON answers with v. API data must not be cached by a browser or Cloudflare.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("api: write answer", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// fail answers with the status of a service error. The client never sees
// the text of an unexpected one.
func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, todos.ErrInvalid), errors.Is(err, habits.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, todos.ErrNotFound), errors.Is(err, habits.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, habits.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, todos.ErrNotEmpty):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, context.Canceled): // the client went away
		slog.Debug("api: request canceled", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		slog.Error("api: request failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

// routeID reads {id} and answers 400 when it is not a positive number.
func routeID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

// decode reads the body of r into v and answers the error itself. The body
// must be one JSON value and the request must say so. It reports whether the
// body is usable.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	d.DisallowUnknownFields()
	err := d.Decode(v)
	if err == nil {
		if err = d.Decode(&struct{}{}); err == io.EOF {
			return true
		} else if err == nil {
			err = errors.New("data after the JSON value")
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "the body is larger than 64 KB")
	} else {
		writeError(w, http.StatusBadRequest, "the body is not valid JSON")
	}
	return false
}

func (a *api) sidebar(w http.ResponseWriter, r *http.Request) {
	sb, err := a.todos.Sidebar(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sb)
}

func (a *api) matrix(w http.ResponseWriter, r *http.Request) {
	m, err := a.todos.Matrix(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (a *api) list(w http.ResponseWriter, r *http.Request) {
	offset := 0
	if s := r.URL.Query().Get("offset"); s != "" {
		var err error
		if offset, err = strconv.Atoi(s); err != nil {
			writeError(w, http.StatusBadRequest, "invalid offset")
			return
		}
	}
	ts, err := a.todos.List(r.Context(), chi.URLParam(r, "name"), offset)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"todos": ts})
}

func (a *api) area(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	page, err := a.todos.Area(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (a *api) project(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	page, err := a.todos.Project(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (a *api) search(w http.ResponseWriter, r *http.Request) {
	ts, err := a.todos.Search(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"todos": ts})
}

func (a *api) get(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	t, items, err := a.todos.Get(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"todo": t, "checklist": items})
}

func (a *api) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title  string       `json:"title"`
		Notes  string       `json:"notes"`
		Target todos.Target `json:"target"`
	}
	if !decode(w, r, &body) {
		return
	}
	switch body.Target.Kind {
	case "inbox", "today", "anytime", "someday", "area", "project":
	default: // "+" in Upcoming, Logbook, Trash or Search creates in the Inbox
		body.Target = todos.Target{Kind: "inbox"}
	}
	t, err := a.todos.Create(r.Context(), body.Title, body.Notes, body.Target)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"todo": t})
}

func (a *api) act(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	var action todos.Action
	if !decode(w, r, &action) {
		return
	}
	t, err := a.todos.Act(r.Context(), id, action)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"todo": t})
}

func (a *api) setRepeat(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	var in todos.RepeatInput
	if !decode(w, r, &in) {
		return
	}
	t, err := a.todos.SetRepeat(r.Context(), id, in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"todo": t})
}

func (a *api) repeatAction(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	var body struct {
		Type string `json:"type"`
	}
	if !decode(w, r, &body) {
		return
	}
	t, err := a.todos.RepeatAction(r.Context(), id, body.Type)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"todo": t})
}

func (a *api) bulk(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs    []int64      `json:"ids"`
		Action todos.Action `json:"action"`
	}
	if !decode(w, r, &body) {
		return
	}
	ts, err := a.todos.Bulk(r.Context(), body.IDs, body.Action)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"todos": ts})
}

func (a *api) addItem(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	var body struct {
		Title string `json:"title"`
	}
	if !decode(w, r, &body) {
		return
	}
	item, err := a.todos.AddChecklistItem(r.Context(), id, body.Title)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"item": item})
}

func (a *api) setItem(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	var body struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
	}
	if !decode(w, r, &body) {
		return
	}
	item, err := a.todos.SetChecklistItem(r.Context(), id, body.Title, body.Done)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"item": item})
}

func (a *api) deleteItem(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	if err := a.todos.DeleteChecklistItem(r.Context(), id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) reorder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Kind string  `json:"kind"`
		IDs  []int64 `json:"ids"`
	}
	if !decode(w, r, &body) {
		return
	}
	if err := a.todos.Reorder(r.Context(), body.Kind, body.IDs); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) createArea(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &body) {
		return
	}
	area, err := a.todos.CreateArea(r.Context(), body.Name)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"area": area})
}

func (a *api) actArea(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	var action todos.PlaceAction
	if !decode(w, r, &action) {
		return
	}
	area, err := a.todos.ActArea(r.Context(), id, action)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"area": area})
}

func (a *api) createProject(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name   string `json:"name"`
		AreaID *int64 `json:"area_id"`
	}
	if !decode(w, r, &body) {
		return
	}
	p, err := a.todos.CreateProject(r.Context(), body.Name, body.AreaID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"project": p})
}

func (a *api) actProject(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok {
		return
	}
	var action todos.PlaceAction
	if !decode(w, r, &action) {
		return
	}
	p, err := a.todos.ActProject(r.Context(), id, action)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"project": p})
}
