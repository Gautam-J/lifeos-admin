package habits_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/habits"
	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

// 19 Dec 2026, 00:30 IST: still the 18th in UTC.
var now = time.Date(2026, 12, 18, 19, 0, 0, 0, time.UTC)

func newService(t *testing.T) (*habits.Service, context.Context) {
	t.Helper()
	return habits.NewService(testdb.New(t), func() time.Time { return now }), context.Background()
}

func TestCreateListAndLog(t *testing.T) {
	s, ctx := newService(t)
	read, err := s.Create(ctx, "  Read Book ")
	if err != nil {
		t.Fatal(err)
	}
	if read.Name != "Read Book" || !read.Active || read.Today != nil {
		t.Errorf("created %+v", read)
	}
	chess, err := s.Create(ctx, "Chess")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetDay(ctx, read.ID, "2026-12-18", "done"); err != nil {
		t.Fatal(err)
	}
	h, err := s.SetDay(ctx, read.ID, "2026-12-19", "done")
	if err != nil {
		t.Fatal(err)
	}
	if h.Streak != 2 || h.Today == nil || *h.Today != "done" {
		t.Errorf("after two days: streak %d, today %v", h.Streak, h.Today)
	}
	// Done again, then skipped: one log per day.
	if _, err := s.SetDay(ctx, read.ID, "2026-12-19", "done"); err != nil {
		t.Fatal(err)
	}
	if h, err = s.SetDay(ctx, read.ID, "2026-12-19", "skipped"); err != nil || h.Total != 1 || *h.Today != "skipped" {
		t.Errorf("skipped: %+v, %v", h, err)
	}
	if h, err = s.SetDay(ctx, read.ID, "2026-12-19", ""); err != nil || h.Today != nil {
		t.Errorf("cleared: %+v, %v", h, err)
	}

	if _, err := s.Act(ctx, chess.ID, habits.Action{Type: "archive"}); err != nil {
		t.Fatal(err)
	}
	o, err := s.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if o.Today != "2026-12-19" {
		t.Errorf("today %s, want 2026-12-19 (IST)", o.Today)
	}
	if len(o.Habits) != 2 || o.Habits[0].Name != "Read Book" || o.Habits[1].Name != "Chess" || o.Habits[1].Active {
		t.Errorf("list %+v, want Read Book then archived Chess", o.Habits)
	}

	d, err := s.Get(ctx, read.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Days) != 1 || d.Days[0] != (habits.Day{On: "2026-12-18", Status: "done"}) {
		t.Errorf("days %+v", d.Days)
	}
}

func TestRules(t *testing.T) {
	s, ctx := newService(t)
	h, err := s.Create(ctx, "Meditate")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		err  error
		run  func() error
	}{
		{"empty name", habits.ErrInvalid, func() error { _, err := s.Create(ctx, " \t"); return err }},
		{"same name, other case", habits.ErrConflict, func() error { _, err := s.Create(ctx, "meditate"); return err }},
		{"future day", habits.ErrInvalid, func() error { _, err := s.SetDay(ctx, h.ID, "2026-12-20", "done"); return err }},
		{"bad day", habits.ErrInvalid, func() error { _, err := s.SetDay(ctx, h.ID, "19/12/2026", "done"); return err }},
		{"bad status", habits.ErrInvalid, func() error { _, err := s.SetDay(ctx, h.ID, "2026-12-19", "maybe"); return err }},
		{"unknown habit, log", habits.ErrNotFound, func() error { _, err := s.SetDay(ctx, 999, "2026-12-19", "done"); return err }},
		{"unknown habit, clear", habits.ErrNotFound, func() error { _, err := s.SetDay(ctx, 999, "2026-12-19", ""); return err }},
		{"unknown habit, act", habits.ErrNotFound, func() error { _, err := s.Act(ctx, 999, habits.Action{Type: "archive"}); return err }},
		{"unknown action", habits.ErrInvalid, func() error { _, err := s.Act(ctx, h.ID, habits.Action{Type: "delete"}); return err }},
	} {
		if err := tc.run(); !errors.Is(err, tc.err) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.err)
		}
	}
	// Renaming to its own name in another case is fine.
	if r, err := s.Act(ctx, h.ID, habits.Action{Type: "rename", Value: "meditate"}); err != nil || r.Name != "meditate" {
		t.Errorf("rename: %+v, %v", r, err)
	}
}
