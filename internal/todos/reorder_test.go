package todos

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

func orderOf(t *testing.T, s *Service, id int64, col string) (o *float64) {
	t.Helper()
	if err := s.pool.QueryRow(context.Background(), `select `+col+` from todos where id = $1`, id).Scan(&o); err != nil {
		t.Fatal(err)
	}
	return o
}

func TestReorderTodos(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into todos (title, sort_order) values ('A', 1)`)
	b := seed(t, pool, `insert into todos (title, sort_order) values ('B', 2)`)
	c := seed(t, pool, `insert into todos (title, sort_order) values ('C', 3)`)
	if err := s.Reorder(ctx, "todos", []int64{c, a, b}); err != nil {
		t.Fatal(err)
	}
	got, _ := s.List(ctx, "inbox", 0)
	if want := []int64{c, a, b}; !slices.Equal(ids(got), want) {
		t.Errorf("inbox = %v, want %v", ids(got), want)
	}
}

func TestReorderTodayLeavesSortOrder(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into todos (title, list, start_on, sort_order) values ('A', 'anytime', '2026-11-30', 1)`)
	b := seed(t, pool, `insert into todos (title, list, start_on, sort_order) values ('B', 'anytime', '2026-11-30', 2)`)
	if err := s.Reorder(ctx, "today", []int64{b, a}); err != nil {
		t.Fatal(err)
	}
	got, _ := s.List(ctx, "today", 0)
	if want := []int64{b, a}; !slices.Equal(ids(got), want) {
		t.Errorf("today = %v, want %v", ids(got), want)
	}
	if o := orderOf(t, s, a, "sort_order"); o == nil || *o != 1 {
		t.Errorf("sort_order of A = %v, want 1", o)
	}
	if o := orderOf(t, s, b, "today_order"); o == nil || *o != 1 {
		t.Errorf("today_order of B = %v, want 1", o)
	}
}

func TestReorderChecklist(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	td, _ := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	var item []int64
	for _, title := range []string{"one", "two", "three"} {
		i, err := s.AddChecklistItem(ctx, td.ID, title)
		if err != nil {
			t.Fatal(err)
		}
		item = append(item, i.ID)
	}
	if err := s.Reorder(ctx, "checklist", []int64{item[2], item[0], item[1]}); err != nil {
		t.Fatal(err)
	}
	_, items, _ := s.Get(ctx, td.ID)
	var got []string
	for _, i := range items {
		got = append(got, i.Title)
	}
	if want := []string{"three", "one", "two"}; !slices.Equal(got, want) {
		t.Errorf("items = %v, want %v", got, want)
	}
}

func TestReorderChecklistOfTwoTodosInvalid(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	x, _ := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	y, _ := s.Create(ctx, "y", "", Target{Kind: "inbox"})
	i1, _ := s.AddChecklistItem(ctx, x.ID, "one")
	i2, _ := s.AddChecklistItem(ctx, y.ID, "two")
	if err := s.Reorder(ctx, "checklist", []int64{i2.ID, i1.ID}); !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
}

func TestReorderUnknownIDChangesNothing(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into todos (title, sort_order, today_order) values ('A', 1, 5)`)
	b := seed(t, pool, `insert into todos (title, sort_order, today_order) values ('B', 2, 6)`)
	tpl := seed(t, pool, `insert into todos (title, sort_order, repeat_rule) values ('T', 3, '{"raw":"x"}')`)
	for _, c := range []struct {
		kind string
		ids  []int64
	}{
		{"todos", []int64{b, 9999, a}},
		{"today", []int64{b, 9999, a}},
		{"todos", []int64{b, tpl, a}}, // a template counts as not found
		{"today", []int64{b, tpl, a}},
	} {
		if err := s.Reorder(ctx, c.kind, c.ids); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s %v: err = %v, want ErrNotFound", c.kind, c.ids, err)
		}
	}
	for id, want := range map[int64][2]float64{a: {1, 5}, b: {2, 6}, tpl: {3, 0}} {
		if o := orderOf(t, s, id, "sort_order"); o == nil || *o != want[0] {
			t.Errorf("sort_order of %d = %v, want %v", id, o, want[0])
		}
		if id != tpl {
			if o := orderOf(t, s, id, "today_order"); o == nil || *o != want[1] {
				t.Errorf("today_order of %d = %v, want %v", id, o, want[1])
			}
		}
	}
}

func TestReorderDuplicateInvalid(t *testing.T) {
	s, pool := newService(t)
	a := seed(t, pool, `insert into todos (title) values ('A')`)
	if err := s.Reorder(context.Background(), "todos", []int64{a, a}); !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
}

func TestReorderInvalidInput(t *testing.T) {
	s, _ := newService(t)
	many := make([]int64, 1001)
	for i := range many {
		many[i] = int64(i + 1)
	}
	for name, c := range map[string]struct {
		kind string
		ids  []int64
	}{
		"unknown kind": {"nope", []int64{1}},
		"no ids":       {"todos", nil},
		"too many":     {"todos", many},
		"zero id":      {"todos", []int64{1, 0}},
		"negative id":  {"todos", []int64{-3}},
	} {
		if err := s.Reorder(context.Background(), c.kind, c.ids); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}
}

func TestReorderAreasAndProjects(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	var a, b, p, q int64
	admin.QueryRow(ctx, `insert into areas (name) values ('A area') returning id`).Scan(&a)
	admin.QueryRow(ctx, `insert into areas (name) values ('B area') returning id`).Scan(&b)
	admin.QueryRow(ctx, `insert into projects (name, area_id, status) values ('p', $1, 'active') returning id`, a).Scan(&p)
	admin.QueryRow(ctx, `insert into projects (name, area_id, status) values ('q', $1, 'active') returning id`, a).Scan(&q)
	if err := s.Reorder(ctx, "areas", []int64{b, a}); err != nil {
		t.Fatal(err)
	}
	if err := s.Reorder(ctx, "projects", []int64{q, p}); err != nil {
		t.Fatal(err)
	}
	sb, err := s.Sidebar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(sb.Areas) != 2 || sb.Areas[0].ID != b || sb.Areas[1].ID != a {
		t.Fatalf("areas = %+v, want B then A", sb.Areas)
	}
	if ps := sb.Areas[1].Projects; len(ps) != 2 || ps[0].ID != q || ps[1].ID != p {
		t.Errorf("projects = %+v, want q then p", ps)
	}
	if err := s.Reorder(ctx, "areas", []int64{b, 9999}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown area: err = %v, want ErrNotFound", err)
	}
}
