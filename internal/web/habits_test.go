package web_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

// apiNow is 30 Nov 2026, 00:30 IST.
func TestHabitRoutes(t *testing.T) {
	e := newAPI(t)
	rec := e.do("POST", "/api/habits", `{"name":"Cold Shower"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var created struct {
		Habit struct {
			ID int64 `json:"id"`
		} `json:"habit"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	id := created.Habit.ID
	path := "/api/habits/" + strconv.FormatInt(id, 10)

	if rec := e.do("POST", "/api/habits", `{"name":"cold shower"}`); rec.Code != http.StatusConflict {
		t.Errorf("same name: %d %s, want 409", rec.Code, rec.Body)
	}
	if rec := e.do("PUT", path+"/days/2026-11-30", `{"status":"done"}`); rec.Code != http.StatusOK {
		t.Errorf("log today: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do("PUT", path+"/days/2026-12-01", `{"status":"done"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("log tomorrow: %d %s, want 400", rec.Code, rec.Body)
	}
	if rec := e.do("PUT", path+"/days/2026-11-29", `{}`); rec.Code != http.StatusBadRequest {
		t.Errorf("no status: %d %s, want 400", rec.Code, rec.Body)
	}
	if rec := e.do("PUT", "/api/habits/999/days/2026-11-30", `{"status":"done"}`); rec.Code != http.StatusNotFound {
		t.Errorf("unknown habit: %d %s, want 404", rec.Code, rec.Body)
	}

	rec = e.do("GET", "/api/habits", "")
	var o struct {
		Today  string `json:"today"`
		Habits []struct {
			Name   string   `json:"name"`
			Today  *string  `json:"today"`
			Streak int      `json:"streak"`
			Recent []string `json:"recent"`
		} `json:"habits"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("list: %d %s %v", rec.Code, rec.Body, err)
	}
	if o.Today != "2026-11-30" || len(o.Habits) != 1 || o.Habits[0].Today == nil || *o.Habits[0].Today != "done" || o.Habits[0].Streak != 1 {
		t.Errorf("list %s", rec.Body)
	}

	if rec := e.do("DELETE", path+"/days/2026-11-30", ""); rec.Code != http.StatusOK {
		t.Errorf("clear: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do("POST", path+"/actions", `{"type":"rename","value":"Cold shower"}`); rec.Code != http.StatusOK {
		t.Errorf("rename: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do("POST", path+"/actions", `{"type":"archive"}`); rec.Code != http.StatusOK {
		t.Errorf("archive: %d %s", rec.Code, rec.Body)
	}
	rec = e.do("GET", path, "")
	var d struct {
		Habit struct {
			Name   string `json:"name"`
			Active bool   `json:"active"`
		} `json:"habit"`
		Days []any `json:"days"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("get: %d %s %v", rec.Code, rec.Body, err)
	}
	if d.Habit.Name != "Cold shower" || d.Habit.Active || d.Days == nil || len(d.Days) != 0 {
		t.Errorf("get %s", rec.Body)
	}
	if rec := e.do("GET", "/api/habits/0", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("id 0: %d, want 400", rec.Code)
	}
}
