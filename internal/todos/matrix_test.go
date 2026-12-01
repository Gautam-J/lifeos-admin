package todos

import (
	"context"
	"slices"
	"testing"
)

func TestMatrixListsAndCounts(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	half := seed(t, pool, `insert into todos (title, list, urgent, created_at) values ('half', 'inbox', true, '2026-11-01')`)
	unsorted := seed(t, pool, `insert into todos (title, list) values ('plain', 'anytime')`)
	seed(t, pool, `insert into todos (title, list) values ('deferred', 'someday')`)
	sched := seed(t, pool, `insert into todos (title, list, urgent, important, created_at) values ('later', 'someday', false, true, '2026-10-02T05:00:00Z')`)
	seed(t, pool, `insert into todos (title, list, urgent, important, status, done_at) values ('done', 'anytime', false, true, 'done', now())`)
	seed(t, pool, `insert into todos (title, list, start_on, urgent, important) values ('planned', 'anytime', '2026-12-03', false, true)`)
	seed(t, pool, `insert into todos (title, list, start_on) values ('planned unsorted', 'anytime', '2026-12-03')`)
	if got, err := s.List(ctx, "sort", 0); err != nil || !slices.Equal(ids(got), []int64{half, unsorted}) {
		t.Errorf("sort = %v, %v; want %v", ids(got), err, []int64{half, unsorted})
	}
	if got, err := s.List(ctx, "schedule", 0); err != nil || !slices.Equal(ids(got), []int64{sched}) {
		t.Errorf("schedule = %v, %v; want [%d]", ids(got), err, sched)
	}
	if got, err := s.List(ctx, "do_first", 0); err != nil || len(got) != 0 {
		t.Errorf("do_first = %v, %v; want none (half-sorted is unsorted)", ids(got), err)
	}
	m, err := s.Matrix(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if m.Unsorted != 2 || len(m.Tiles) != 4 || m.Tiles["schedule"].Count != 1 || m.Tiles["do_first"].Count != 0 || m.Tiles["do_first"].Oldest != nil {
		t.Errorf("matrix = %+v", m)
	}
	if o := m.Tiles["schedule"].Oldest; o == nil || *o != "2026-10-02T05:00:00Z" {
		t.Errorf("schedule oldest = %v", o)
	}
	sb, err := s.Sidebar(ctx)
	if err != nil || sb.Unsorted != 2 {
		t.Errorf("sidebar unsorted = %d, %v; want 2", sb.Unsorted, err)
	}
}
