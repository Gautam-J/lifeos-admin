package web

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/Gautam-J/lifeos-admin/internal/habits"
)

// The habit tracker's routes (internal/habits).

// habitsReady answers 503 when the router has no habit service.
func (a *api) habitsReady(w http.ResponseWriter) bool {
	if a.habits == nil {
		writeError(w, http.StatusServiceUnavailable, "habits are not set up")
		return false
	}
	return true
}

func (a *api) listHabits(w http.ResponseWriter, r *http.Request) {
	if !a.habitsReady(w) {
		return
	}
	o, err := a.habits.List(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (a *api) getHabit(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok || !a.habitsReady(w) {
		return
	}
	d, err := a.habits.Get(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *api) createHabit(w http.ResponseWriter, r *http.Request) {
	if !a.habitsReady(w) {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &body) {
		return
	}
	h, err := a.habits.Create(r.Context(), body.Name)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"habit": h})
}

func (a *api) actHabit(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok || !a.habitsReady(w) {
		return
	}
	var action habits.Action
	if !decode(w, r, &action) {
		return
	}
	h, err := a.habits.Act(r.Context(), id, action)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"habit": h})
}

// setHabitDay logs a day (PUT, body {"status": "done" | "skipped"}) or
// clears it (DELETE, no body).
func (a *api) setHabitDay(w http.ResponseWriter, r *http.Request) {
	id, ok := routeID(w, r)
	if !ok || !a.habitsReady(w) {
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if r.Method == http.MethodPut {
		if !decode(w, r, &body) {
			return
		}
		if body.Status == "" {
			writeError(w, http.StatusBadRequest, "status is missing")
			return
		}
	}
	h, err := a.habits.SetDay(r.Context(), id, chi.URLParam(r, "day"), body.Status)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"habit": h})
}
