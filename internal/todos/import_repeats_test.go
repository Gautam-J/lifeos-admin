package todos

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

// The export of scripts/things_repeats.py: a weekly rule on Sunday whose
// Things next date (29 Nov) is past, with a reminder at 18:00, and a paused
// monthly rule on the 1st; one open copy of the weekly one.
const thingsJSON = `{"templates": [
	{"uuid": "T-week", "next": 132824704, "reminder": 1207959552, "paused": false,
	 "rule": {"ed": 64092211200.0, "fa": 1, "fu": 256, "ia": 1693094400.0, "of": [{"wd": 0}], "rc": 0, "rrv": 4, "sr": 1692576000.0, "tp": 0, "ts": 0}},
	{"uuid": "T-month", "next": 132825216, "reminder": null, "paused": true,
	 "rule": {"ed": 64092211200.0, "fa": 1, "fu": 8, "ia": 1746057600.0, "of": [{"dy": 0}], "rc": 0, "rrv": 4, "sr": 1746057600.0, "tp": 0, "ts": 0}}],
 "instances": [{"uuid": "C-week", "template": "T-week"}]}`

func thingsExport(t *testing.T, s string) ThingsRepeats {
	t.Helper()
	var e ThingsRepeats
	if err := json.Unmarshal([]byte(s), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

// seedThingsRepeats inserts the two templates and the copy as the Things
// migration left them: templates with the raw plist in repeat_rule.
func seedThingsRepeats(t *testing.T, admin *pgxpool.Pool) (week, month, copyID int64) {
	t.Helper()
	week = seed(t, admin, `insert into todos (title, source, source_key, repeat_rule) values ('bins', 'things', 'T-week', '{"fu": 256}')`)
	month = seed(t, admin, `insert into todos (title, source, source_key, repeat_rule) values ('rent', 'things', 'T-month', '{"fu": 8}')`)
	copyID = seed(t, admin, `insert into todos (title, source, source_key, list, start_on, updated_at)
		values ('bins', 'things', 'C-week', 'anytime', '2026-11-29', '2026-11-28 10:00+00')`)
	return week, month, copyID
}

// snapshot is every row of todos and recurrences as JSON.
func snapshot(t *testing.T, admin *pgxpool.Pool) string {
	t.Helper()
	var s string
	if err := admin.QueryRow(context.Background(), `select
		(select coalesce(json_agg(t order by id), '[]') from todos t)::text ||
		(select coalesce(json_agg(r order by todo_id), '[]') from recurrences r)::text`).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestImportRepeats(t *testing.T) {
	ctx := context.Background()
	admin, _ := testdb.NewAdmin(t)
	week, month, copyID := seedThingsRepeats(t, admin)

	got, err := ImportRepeats(ctx, admin, thingsExport(t, thingsJSON), "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	if want := (ImportResult{Inserted: 2, Skipped: 0, Linked: 1}); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}

	type row struct {
		Unit, Anchor, Next, Source string
		Every                      int
		Weekdays                   []int
		MonthDay                   *int
		Remind                     *string
		Paused                     bool
	}
	read := func(id int64) row {
		var r row
		if err := admin.QueryRow(ctx, `select unit, anchor_on::text, next_on::text, source, every, weekdays, month_day,
			to_char(remind_time, 'HH24:MI'), paused from recurrences where todo_id = $1`, id).
			Scan(&r.Unit, &r.Anchor, &r.Next, &r.Source, &r.Every, &r.Weekdays, &r.MonthDay, &r.Remind, &r.Paused); err != nil {
			t.Fatalf("recurrence of %d: %v", id, err)
		}
		return r
	}
	w := read(week)
	if w.Unit != "week" || w.Every != 1 || len(w.Weekdays) != 1 || w.Weekdays[0] != 0 || w.Anchor != "2026-11-29" ||
		w.Next != "2026-12-06" || w.Remind == nil || *w.Remind != "18:00" || w.Paused || w.Source != "things" {
		t.Errorf("weekly = %+v", w)
	}
	m := read(month)
	if m.Unit != "month" || m.MonthDay == nil || *m.MonthDay != 1 || m.Next != "2026-12-01" || m.Remind != nil || !m.Paused {
		t.Errorf("monthly = %+v", m)
	}

	var repeatOf *int64
	var updated time.Time
	var rule string
	if err := admin.QueryRow(ctx, `select repeat_of, updated_at from todos where id = $1`, copyID).Scan(&repeatOf, &updated); err != nil {
		t.Fatal(err)
	}
	if repeatOf == nil || *repeatOf != week {
		t.Errorf("copy repeat_of = %v, want %d", repeatOf, week)
	}
	if want := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC); !updated.Equal(want) {
		t.Errorf("copy updated_at = %v, want it unchanged (%v)", updated, want)
	}
	if err := admin.QueryRow(ctx, `select repeat_rule::text from todos where id = $1`, week).Scan(&rule); err != nil || rule != `{"fu": 256}` {
		t.Errorf("template repeat_rule = %s (%v), want the raw plist kept", rule, err)
	}
	var touch bool
	if err := admin.QueryRow(ctx, `select tgenabled <> 'D' from pg_trigger where tgname = 'touch' and tgrelid = 'public.todos'::regclass`).Scan(&touch); err != nil || !touch {
		t.Errorf("trigger touch on todos enabled = %v (%v), want it on again", touch, err)
	}
}

func TestImportSecondRunChangesNothing(t *testing.T) {
	ctx := context.Background()
	admin, _ := testdb.NewAdmin(t)
	seedThingsRepeats(t, admin)
	export := thingsExport(t, thingsJSON)
	if _, err := ImportRepeats(ctx, admin, export, "2026-11-30"); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, admin)
	got, err := ImportRepeats(ctx, admin, export, "2026-12-08") // a later day changes no next_on either
	if err != nil {
		t.Fatal(err)
	}
	if want := (ImportResult{Inserted: 0, Skipped: 2, Linked: 0}); got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
	if after := snapshot(t, admin); after != before {
		t.Errorf("the second run changed rows:\nbefore %s\nafter  %s", before, after)
	}
}

func TestImportUnmatchedTemplateFails(t *testing.T) {
	ctx := context.Background()
	admin, _ := testdb.NewAdmin(t)
	seedThingsRepeats(t, admin)
	before := snapshot(t, admin)
	// T-month is second: the first template would have been written.
	export := thingsExport(t, strings.Replace(thingsJSON, `"uuid": "T-month"`, `"uuid": "T-absent"`, 1))
	_, err := ImportRepeats(ctx, admin, export, "2026-11-30")
	if err == nil || !strings.Contains(err.Error(), "T-absent") {
		t.Fatalf("err = %v, want one that names T-absent", err)
	}
	if after := snapshot(t, admin); after != before {
		t.Errorf("a failed import wrote rows:\nbefore %s\nafter  %s", before, after)
	}
}

func TestImportUnknownRuleFails(t *testing.T) {
	ctx := context.Background()
	admin, _ := testdb.NewAdmin(t)
	seedThingsRepeats(t, admin)
	before := snapshot(t, admin)
	export := thingsExport(t, strings.Replace(thingsJSON, `"rc": 0, "rrv": 4, "sr": 1746057600.0`, `"rc": 5, "rrv": 4, "sr": 1746057600.0`, 1))
	if _, err := ImportRepeats(ctx, admin, export, "2026-11-30"); err == nil || !strings.Contains(err.Error(), "T-month") {
		t.Fatalf("err = %v, want one that names T-month", err)
	}
	if after := snapshot(t, admin); after != before {
		t.Errorf("a refused rule wrote rows:\nbefore %s\nafter  %s", before, after)
	}
}
