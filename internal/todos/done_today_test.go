package todos

import (
	"context"
	"testing"
)

// testNow is 00:30 on 30 Nov in IST: the IST day, not the UTC day, counts.
func TestSidebarDoneToday(t *testing.T) {
	s, pool := newService(t)
	seed(t, pool, `insert into todos (title, status, done_at) values ('today', 'done', '2026-11-29T19:00:00Z')`)
	seed(t, pool, `insert into todos (title, status, done_at) values ('yesterday 23:59 IST', 'done', '2026-11-29T18:29:00Z')`)
	seed(t, pool, `insert into todos (title, status, done_at) values ('canceled', 'canceled', '2026-11-29T19:00:00Z')`)
	seed(t, pool, `insert into todos (title, status, done_at, trashed) values ('trashed', 'done', '2026-11-29T19:00:00Z', true)`)
	sb, err := s.Sidebar(context.Background())
	if err != nil || sb.DoneToday != 1 {
		t.Errorf("done today = %d, %v; want 1", sb.DoneToday, err)
	}
}
