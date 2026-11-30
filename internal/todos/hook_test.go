package todos

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// sent seeds a to-do whose reminder went out at notified, as Tick leaves it.
func sent(t *testing.T, pool *pgxpool.Pool, notified time.Time, cols, vals string) int64 {
	t.Helper()
	return seed(t, pool, `insert into todos (title, list, start_on, notified_at`+cols+`)
		values ('x', 'anytime', '2026-11-30', $1`+vals+`)`, notified)
}

// rowJSON is the whole stored to-do, to see that nothing changed.
func rowJSON(t *testing.T, pool *pgxpool.Pool, id int64) string {
	t.Helper()
	var s string
	if err := pool.QueryRow(context.Background(), `select to_jsonb(t)::text from todos t where id = $1`, id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func col[T any](t *testing.T, pool *pgxpool.Pool, id int64, expr string) T {
	t.Helper()
	var v T
	if err := pool.QueryRow(context.Background(), `select `+expr+` from todos where id = $1`, id).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func act(t *testing.T, s *Service, id int64, action string, notified time.Time) bool {
	t.Helper()
	acted, err := s.ReminderAction(context.Background(), id, action, notified)
	if err != nil {
		t.Fatal(err)
	}
	return acted
}

func istTime(day string, hhmm string) time.Time {
	at, err := time.ParseInLocation("2006-01-02 15:04:05", day+" "+hhmm, ist)
	if err != nil {
		panic(err)
	}
	return at
}

func TestReminderActionDone(t *testing.T) {
	now := istTime("2026-11-30", "14:10:45")
	s, pool := newServiceAt(t, now)
	notified := now.Add(-time.Minute)
	id := sent(t, pool, notified, "", "")
	if !act(t, s, id, "done", notified) {
		t.Fatal("acted = false, want true")
	}
	if got := col[string](t, pool, id, "status"); got != "done" {
		t.Errorf("status = %s, want done", got)
	}
	doneAt := col[time.Time](t, pool, id, "done_at")
	if act(t, s, id, "done", notified) {
		t.Error("second tap acted")
	}
	if got := col[time.Time](t, pool, id, "done_at"); !got.Equal(doneAt) {
		t.Errorf("done_at = %v, want %v kept", got, doneAt)
	}
}

func TestReminderActionHour(t *testing.T) {
	now := istTime("2026-11-30", "14:10:45")
	s, pool := newServiceAt(t, now)
	notified := now.Add(-time.Minute)
	id := sent(t, pool, notified, "", "")
	if !act(t, s, id, "hour", notified) {
		t.Fatal("acted = false, want true")
	}
	if got := col[string](t, pool, id, "start_on::text"); got != "2026-11-30" {
		t.Errorf("start_on = %s, want 2026-11-30", got)
	}
	if got, want := col[time.Time](t, pool, id, "remind_at"), istTime("2026-11-30", "15:10:00"); !got.Equal(want) {
		t.Errorf("remind_at = %v, want %v", got, want)
	}
	if col[bool](t, pool, id, "notified_at is not null") {
		t.Error("notified_at is set, want null")
	}
	if act(t, s, id, "hour", notified) {
		t.Error("second tap acted")
	}
}

func TestReminderActionHourLateEvening(t *testing.T) {
	now := istTime("2026-11-30", "23:30:00")
	s, pool := newServiceAt(t, now)
	id := sent(t, pool, now, "", "")
	if !act(t, s, id, "hour", now) {
		t.Fatal("acted = false, want true")
	}
	if got := col[string](t, pool, id, "start_on::text"); got != "2026-12-01" {
		t.Errorf("start_on = %s, want 2026-12-01", got)
	}
	if got, want := col[time.Time](t, pool, id, "remind_at"), istTime("2026-12-01", "00:30:00"); !got.Equal(want) {
		t.Errorf("remind_at = %v, want %v", got, want)
	}
}

func TestReminderActionTomorrow(t *testing.T) {
	now := istTime("2026-11-30", "14:10:45")
	s, pool := newServiceAt(t, now)
	id := seed(t, pool, `insert into todos (title, list, notified_at) values ('x', 'inbox', $1)`, now)
	if !act(t, s, id, "tomorrow", now) {
		t.Fatal("acted = false, want true")
	}
	if got := col[string](t, pool, id, "start_on::text"); got != "2026-12-01" {
		t.Errorf("start_on = %s, want 2026-12-01", got)
	}
	if got, want := col[time.Time](t, pool, id, "remind_at"), istTime("2026-12-01", "09:00:00"); !got.Equal(want) {
		t.Errorf("remind_at = %v, want %v", got, want)
	}
	if got := col[string](t, pool, id, "list"); got != "anytime" {
		t.Errorf("list = %s, want anytime", got)
	}
}

func TestReminderActionTomorrowHandlesOverdueDeadline(t *testing.T) {
	now := istTime("2026-11-30", "14:10:45")
	s, pool := newServiceAt(t, now)
	id := sent(t, pool, now, ", due_on", ", '2026-11-29'")
	if !act(t, s, id, "tomorrow", now) {
		t.Fatal("acted = false, want true")
	}
	if got := col[string](t, pool, id, "coalesce(due_handled::text, '')"); got != "2026-11-29" {
		t.Errorf("due_handled = %q, want 2026-11-29", got)
	}
	if inList(t, s, "today", id) {
		t.Error("the to-do is still in Today")
	}
}

func TestReminderActionStale(t *testing.T) {
	now := istTime("2026-11-30", "14:10:45")
	s, pool := newServiceAt(t, now)
	n := now.Add(-time.Minute)
	cases := []struct {
		name string
		id   int64
		tap  time.Time
	}{
		{"other notification", sent(t, pool, n, "", ""), n.Add(-time.Hour)},
		{"set again", sent(t, pool, n, ", remind_at", ", now() + interval '1 day'"), n},
		{"done", sent(t, pool, n, ", status, done_at", ", 'done', now()"), n},
		{"trashed", sent(t, pool, n, ", trashed", ", true"), n},
		{"template", sent(t, pool, n, ", repeat_rule", `, '{"unit":"day","every":1}'`), n},
	}
	for _, c := range cases {
		for _, action := range []string{"done", "hour", "tomorrow"} {
			before := rowJSON(t, pool, c.id)
			if act(t, s, c.id, action, c.tap) {
				t.Errorf("%s: %s acted", c.name, action)
			}
			if after := rowJSON(t, pool, c.id); after != before {
				t.Errorf("%s: %s changed the row:\n%s\n%s", c.name, action, before, after)
			}
		}
	}
}

func TestReminderActionErrors(t *testing.T) {
	now := istTime("2026-11-30", "14:10:45")
	s, pool := newServiceAt(t, now)
	if _, err := s.ReminderAction(context.Background(), 999, "done", now); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown id: %v, want ErrNotFound", err)
	}
	id := sent(t, pool, now, "", "")
	if _, err := s.ReminderAction(context.Background(), id, "snooze", now); !errors.Is(err, ErrInvalid) {
		t.Errorf("snooze: %v, want ErrInvalid", err)
	}
}

// The link carries notified_at in whole seconds; the column keeps microseconds.
func TestReminderActionSubSecondNotified(t *testing.T) {
	now := istTime("2026-11-30", "14:10:45")
	s, pool := newServiceAt(t, now)
	notified := istTime("2026-11-30", "14:10:00").Add(700 * time.Millisecond)
	id := sent(t, pool, notified, "", "")
	if !act(t, s, id, "done", time.Unix(notified.Unix(), 0)) {
		t.Error("acted = false, want true for the floored second")
	}
}
