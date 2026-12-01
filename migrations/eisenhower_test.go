package migrations_test

import (
	"context"
	"testing"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

func TestQuadrantGenerated(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	vals := []string{"true", "false", "null"}
	for _, u := range vals {
		for _, i := range vals {
			mustExec(t, admin, `insert into todos (title, urgent, important) values ('`+u+`/`+i+`', `+u+`, `+i+`)`)
		}
	}
	var got string
	if err := admin.QueryRow(ctx, `select string_agg(title || '=' || coalesce(quadrant, '-'), ' ' order by id) from todos`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	want := "true/true=do_first true/false=delegate true/null=- false/true=schedule false/false=delete false/null=- null/true=- null/false=- null/null=-"
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	if _, err := admin.Exec(ctx, `update todos set quadrant = 'delete'`); err == nil {
		t.Error("quadrant was writable")
	}
}

func TestListSortAndQuadrant(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	for _, q := range []string{
		`insert into todos (title, list, urgent, important, created_at) values
		 ('half old', 'anytime', true, null, now() - interval '9 days'),
		 ('half inbox', 'inbox', null, false, now() - interval '1 day'),
		 ('inbox', 'inbox', null, null, now() - interval '2 days'),
		 ('any old', 'anytime', null, null, now() - interval '8 days'),
		 ('any new', 'anytime', null, null, now() - interval '3 days'),
		 ('someday', 'someday', null, null, now() - interval '20 days'),
		 ('sorted inbox', 'inbox', false, true, now() - interval '20 days'),
		 ('sched someday', 'someday', false, true, now() - interval '5 days')`,
		`insert into todos (title, list, status, done_at, urgent, important) values ('done', 'anytime', 'done', now(), false, true)`,
		`insert into todos (title, list, trashed) values ('trashed', 'anytime', true)`,
		`insert into todos (title, list, repeat_rule) values ('template', 'anytime', '{"x":1}')`,
	} {
		mustExec(t, admin, q)
	}
	get := func(fn string) string {
		var got string
		if err := admin.QueryRow(ctx, `select coalesce(string_agg(t.title, ', ' order by t.n), '') from (select title, row_number() over () n from `+fn+`) t`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got, want := get("lifeos_admin.list_sort()"), "half old, half inbox, inbox, any old, any new"; got != want {
		t.Errorf("list_sort:\n got %s\nwant %s", got, want)
	}
	if got, want := get("lifeos_admin.list_quadrant('schedule')"), "sched someday, sorted inbox"; got != want {
		t.Errorf("list_quadrant(schedule): got %s, want %s", got, want)
	}
}

// A to-do with a When date is decided already: not in Sort, not under Schedule.
func TestScheduledLeavesSortAndSchedule(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	mustExec(t, admin, `insert into todos (title, list, start_on, urgent, important) values
		('when unsorted', 'anytime', '2026-12-05', null, null),
		('when schedule', 'anytime', '2026-12-05', false, true),
		('when do first', 'anytime', '2026-12-01', true, true),
		('free schedule', 'anytime', null, false, true)`)
	get := func(fn string) string {
		var got string
		if err := admin.QueryRow(ctx, `select coalesce(string_agg(title, ', ' order by title), '') from `+fn).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := get("lifeos_admin.list_sort()"); got != "" {
		t.Errorf("list_sort = %q, want none", got)
	}
	if got := get("lifeos_admin.list_quadrant('schedule')"); got != "free schedule" {
		t.Errorf("schedule = %q, want free schedule", got)
	}
	if got := get("lifeos_admin.list_quadrant('do_first')"); got != "when do first" {
		t.Errorf("do_first = %q, want when do first", got)
	}
}

// Same rights as the other list functions: the app and Claude's connector, nobody else.
func TestEisenhowerFunctionRights(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	for _, f := range []string{"lifeos_admin.list_quadrant(text)", "lifeos_admin.list_sort()"} {
		for role, want := range map[string]bool{"anon": false, "authenticated": false, "lifeos_admin": true, "postgres": true} {
			var has bool
			if err := admin.QueryRow(ctx, `select has_function_privilege($1, $2, 'execute')`, role, f).Scan(&has); err != nil {
				t.Fatal(err)
			}
			if has != want {
				t.Errorf("%s execute %s = %v, want %v", role, f, has, want)
			}
		}
	}
}

func TestSeenOnColumn(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	mustExec(t, admin, `insert into todos (title, seen_on) values ('x', '2026-12-01')`)
	var got string
	if err := admin.QueryRow(context.Background(), `select seen_on::text from todos`).Scan(&got); err != nil || got != "2026-12-01" {
		t.Fatalf("seen_on %q, %v", got, err)
	}
}
