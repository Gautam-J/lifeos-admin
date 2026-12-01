package todos

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

func three(t *testing.T, s *Service) []int64 {
	t.Helper()
	var out []int64
	for _, title := range []string{"a", "b", "c"} {
		td, err := s.Create(context.Background(), title, "", Target{Kind: "inbox"})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, td.ID)
	}
	return out
}

func TestBulkCompletes(t *testing.T) {
	s, _ := newService(t)
	in := three(t, s)
	got, err := s.Bulk(context.Background(), []int64{in[2], in[0], in[1]}, Action{Type: "complete"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{in[2], in[0], in[1]}; !slices.Equal(ids(got), want) {
		t.Errorf("order = %v, want %v", ids(got), want)
	}
	for _, td := range got {
		if td.Status != "done" || td.DoneAt == nil || !td.DoneAt.Equal(*got[0].DoneAt) {
			t.Errorf("%d: status %s done_at %v, want done at %v", td.ID, td.Status, td.DoneAt, got[0].DoneAt)
		}
	}
}

func TestBulkMovesToProject(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	in := three(t, s)
	p := seed(t, admin, `insert into projects (name, status) values ('Garden', 'active')`)
	if _, err := s.Bulk(context.Background(), in[:2], Action{Type: "move", To: "project", ID: p}); err != nil {
		t.Fatal(err)
	}
	page, err := s.Project(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(page.Todos); len(got) != 2 || !slices.Contains(got, in[0]) || !slices.Contains(got, in[1]) {
		t.Errorf("project = %v, want %v", got, in[:2])
	}
	if !inList(t, s, "inbox", in[2]) || inList(t, s, "inbox", in[0]) {
		t.Error("only the third stays in the inbox")
	}
}

func TestBulkRemindUsesEachDate(t *testing.T) {
	s, pool := newService(t)
	a := seed(t, pool, `insert into todos (title, list, start_on) values ('a', 'anytime', '2026-12-02')`)
	b := seed(t, pool, `insert into todos (title, list, start_on) values ('b', 'anytime', '2026-12-05')`)
	nine := "09:00"
	got, err := s.Bulk(context.Background(), []int64{a, b}, Action{Type: "remind", Time: &nine})
	if err != nil {
		t.Fatal(err)
	}
	want := []time.Time{time.Date(2026, 12, 2, 3, 30, 0, 0, time.UTC), time.Date(2026, 12, 5, 3, 30, 0, 0, time.UTC)}
	for i, td := range got {
		if td.RemindAt == nil || !td.RemindAt.Equal(want[i]) {
			t.Errorf("%d: remind_at = %v, want %v", td.ID, td.RemindAt, want[i])
		}
	}
}

func TestBulkAllOrNothing(t *testing.T) {
	s, _ := newService(t)
	in := three(t, s)
	_, err := s.Bulk(context.Background(), append(in, 999999), Action{Type: "complete"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	for _, id := range in {
		if !inList(t, s, "inbox", id) {
			t.Errorf("%d changed", id)
		}
	}
}

func TestBulkInvalidActionChangesNothing(t *testing.T) {
	s, _ := newService(t)
	in := three(t, s)
	bad := "30-11-2026"
	_, err := s.Bulk(context.Background(), in, Action{Type: "deadline", Date: &bad})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	for _, id := range in {
		td, _, _ := s.Get(context.Background(), id)
		if td.DueOn != nil {
			t.Errorf("%d: due_on = %v", id, *td.DueOn)
		}
	}
}

func TestBulkLimit(t *testing.T) {
	s, _ := newService(t)
	many := make([]int64, 501)
	for i := range many {
		many[i] = int64(i + 1)
	}
	for name, in := range map[string][]int64{"501": many, "none": {}, "zero": {0}, "twice": {1, 1}} {
		if _, err := s.Bulk(context.Background(), in, Action{Type: "complete"}); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}
}

func TestBulkRefusesTemplates(t *testing.T) {
	s, pool := newService(t)
	a := seed(t, pool, `insert into todos (title) values ('a')`)
	tpl := seed(t, pool, `insert into todos (title, repeat_rule) values ('tpl', '{"every":"week"}')`)
	if _, err := s.Bulk(context.Background(), []int64{a, tpl}, Action{Type: "trash"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	var trashed bool
	if err := pool.QueryRow(context.Background(), `select bool_or(trashed) from todos`).Scan(&trashed); err != nil || trashed {
		t.Errorf("trashed = %v (%v), want none", trashed, err)
	}
}

func TestBulkRefusesTitleAndNotes(t *testing.T) {
	s, _ := newService(t)
	in := three(t, s)
	v := "same"
	for _, typ := range []string{"title", "notes"} {
		if _, err := s.Bulk(context.Background(), in, Action{Type: typ, Value: &v}); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", typ, err)
		}
	}
	got, _ := s.List(context.Background(), "inbox", 0)
	for _, td := range got {
		if td.Title == v || td.Notes == v {
			t.Errorf("%d changed: %+v", td.ID, td)
		}
	}
}

// The second row fails after the first was written: the first goes back too.
func TestBulkMidBatchFailureChangesNothing(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	in := three(t, s)
	for _, sql := range []string{
		`create function public.boom() returns trigger language plpgsql as $$ begin raise exception 'boom'; end $$`,
		`create trigger boom before update on public.todos for each row when (new.id = ` + itoa(in[1]) + `) execute function public.boom()`,
	} {
		if _, err := admin.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Bulk(ctx, in, Action{Type: "complete"}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v, want boom", err)
	}
	for _, id := range in {
		if td, _, _ := s.Get(ctx, id); td.Status != "open" || td.DoneAt != nil {
			t.Errorf("%d: status %s done_at %v, want open", id, td.Status, td.DoneAt)
		}
	}
}

// Only the flags in the action change; each to-do keeps its other flag.
func TestBulkFlagsKeepOtherFlag(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	in := three(t, s)
	for i, u := range []bool{true, false} {
		if _, err := s.Act(ctx, in[i], Action{Type: "flags", Urgent: ptr(u), HasUrgent: true}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Bulk(ctx, in, Action{Type: "flags", Important: ptr(true), HasImportant: true})
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]string{in[0]: "do_first/anytime", in[1]: "schedule/anytime", in[2]: "-/inbox"}
	for _, td := range got {
		q := "-"
		if td.Quadrant != nil {
			q = *td.Quadrant
		}
		if q+"/"+td.List != want[td.ID] || td.Important == nil || !*td.Important {
			t.Errorf("%d: %s/%s important %v, want %s", td.ID, q, td.List, td.Important, want[td.ID])
		}
	}
}
