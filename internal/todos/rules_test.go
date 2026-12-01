package todos

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

type fixtureCase struct {
	Name   string    `json:"name"`
	Now    time.Time `json:"now"`
	Before Todo      `json:"before"`
	Action Action    `json:"action"`
	After  *Todo     `json:"after"`
	Error  bool      `json:"error"`
}

func sameInstant(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

// sameTodo compares instants with Equal and everything else with DeepEqual.
func sameTodo(a, b Todo) bool {
	ok := sameInstant(a.RemindAt, b.RemindAt) && sameInstant(a.DoneAt, b.DoneAt) && a.CreatedAt.Equal(b.CreatedAt)
	a.RemindAt, b.RemindAt, a.DoneAt, b.DoneAt, a.CreatedAt, b.CreatedAt = nil, nil, nil, nil, time.Time{}, time.Time{}
	return ok && reflect.DeepEqual(a, b)
}

func TestApplyFixture(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/actions.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []fixtureCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty fixture")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			before, _ := json.Marshal(c.Before)
			got, err := Apply(c.Before, c.Action, c.Now)
			if after, _ := json.Marshal(c.Before); string(before) != string(after) {
				t.Fatalf("input changed\nbefore %s\nafter  %s", before, after)
			}
			if c.Error {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("want ErrInvalid, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !sameTodo(got, *c.After) {
				g, _ := json.Marshal(got)
				w, _ := json.Marshal(c.After)
				t.Fatalf("got  %s\nwant %s", g, w)
			}
		})
	}
}

func TestNewTargets(t *testing.T) {
	now := time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC) // 30 Nov in IST
	str := func(s string) *string { return &s }
	id := func(n int64) *int64 { return &n }
	tests := []struct {
		name   string
		target Target
		list   string
		start  *string
		area   *int64
		proj   *int64
	}{
		{"inbox", Target{Kind: "inbox"}, "inbox", nil, nil, nil},
		{"today", Target{Kind: "today"}, "anytime", str("2026-11-30"), nil, nil},
		{"anytime", Target{Kind: "anytime"}, "anytime", nil, nil, nil},
		{"someday", Target{Kind: "someday"}, "someday", nil, nil, nil},
		{"area", Target{Kind: "area", ID: 3}, "anytime", nil, id(3), nil},
		{"project", Target{Kind: "project", ID: 7}, "anytime", nil, nil, id(7)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := New("  Buy milk ", "n", tc.target, now)
			if err != nil {
				t.Fatal(err)
			}
			if got.Title != "Buy milk" || got.Notes != "n" || got.Status != "open" || got.List != tc.list ||
				!reflect.DeepEqual(got.StartOn, tc.start) || !reflect.DeepEqual(got.AreaID, tc.area) || !reflect.DeepEqual(got.ProjectID, tc.proj) ||
				!reflect.DeepEqual(got.SeenOn, tc.start) { // a to-do made in Today is seen; elsewhere it has no day
				t.Fatalf("got %+v", got)
			}
		})
	}
	for name, c := range map[string]struct {
		title  string
		target Target
	}{
		"blank title":     {"   ", Target{Kind: "inbox"}},
		"unknown target":  {"x", Target{Kind: "upcoming"}},
		"area without id": {"x", Target{Kind: "area"}},
	} {
		if _, err := New(c.title, "", c.target, now); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: want ErrInvalid, got %v", name, err)
		}
	}
}

func TestInstantsAreUTC(t *testing.T) {
	now := time.Date(2026, 11, 30, 0, 30, 0, 0, ist)
	done, err := Apply(Todo{Status: "open"}, Action{Type: "complete"}, now)
	if err != nil {
		t.Fatal(err)
	}
	created, err := New("x", "", Target{Kind: "inbox"}, now)
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]Todo{"done_at": done, "created_at": created} {
		raw, _ := json.Marshal(v)
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		if s, _ := m[name].(string); !strings.HasSuffix(s, "Z") {
			t.Errorf("%s = %q, want a UTC instant ending in Z", name, s)
		}
	}
}
