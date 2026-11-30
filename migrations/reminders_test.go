package migrations_test

import (
	"context"
	"testing"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

var sentAt = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// notifiedAfter runs one update on a to-do that was reminded at sentAt and
// returns its notified_at.
func notifiedAfter(t *testing.T, set string) *time.Time {
	t.Helper()
	admin, _ := testdb.NewAdmin(t)
	id := add(t, admin, "r", map[string]string{"remind_at": "now()", "notified_at": "'" + sentAt.Format(time.RFC3339) + "'"})
	mustExec(t, admin, `update todos set `+set+` where id = $1`, id)
	var at *time.Time
	mustQuery(t, admin, `select notified_at from todos where id = $1`, &at, id)
	return at
}

func TestSendKeepsNotifiedWhenRemindCleared(t *testing.T) {
	if at := notifiedAfter(t, `remind_at = null`); at == nil || !at.Equal(sentAt) {
		t.Errorf("notified_at = %v, want %v", at, sentAt)
	}
}

func TestNewRemindClearsNotified(t *testing.T) {
	if at := notifiedAfter(t, `remind_at = now() + interval '1 hour'`); at != nil {
		t.Errorf("notified_at = %v, want null", at)
	}
}

func TestWhenOrListChangeClearsNotified(t *testing.T) {
	for _, set := range []string{`start_on = '2026-12-05'`, `list = 'someday'`} {
		if at := notifiedAfter(t, set); at != nil {
			t.Errorf("%s: notified_at = %v, want null", set, at)
		}
	}
}

func TestStatusChangeClearsNotified(t *testing.T) {
	if at := notifiedAfter(t, `status = 'done'`); at != nil {
		t.Errorf("notified_at = %v, want null", at)
	}
}

func TestBackfillClearsSentReminders(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 8); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`insert into todos (id, title, remind_at, notified_at) overriding system value values (1, 'sent', now(), '2026-11-29T12:00:00Z')`,
		`insert into todos (id, title, remind_at) overriding system value values (2, 'waiting', '2026-12-05T09:00:00Z')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	snap := func(q string) string {
		var s string
		if err := db.QueryRow(q).Scan(&s); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return s
	}
	const updatedQ = `select string_agg(updated_at::text, ',' order by id) from todos`
	updated := snap(updatedQ)
	if err := migrations.UpTo(ctx, db, 9); err != nil {
		t.Fatal(err)
	}
	got := snap(`select string_agg(id || ':' || coalesce(remind_at at time zone 'utc', '-infinity')::text || ' ' || coalesce(notified_at at time zone 'utc', '-infinity')::text, '; ' order by id) from todos`)
	if want := "1:-infinity 2026-11-29 12:00:00; 2:2026-12-05 09:00:00 -infinity"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// The backfill is not an edit by the user.
	if got := snap(updatedQ); got != updated {
		t.Errorf("updated_at changed: %s, want %s", got, updated)
	}
}
