package migrations_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

func template(t *testing.T, admin *pgxpool.Pool) int64 {
	t.Helper()
	return add(t, admin, "tpl", map[string]string{"repeat_rule": `'{}'`})
}

func TestRecurrenceShapes(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	insert := func(cols string) error {
		id := template(t, admin)
		_, err := admin.Exec(ctx, fmt.Sprintf(`insert into recurrences (todo_id, anchor_on, next_on, %s`,
			strings.Replace(cols, "values (", fmt.Sprintf("values (%d, '2026-11-29', '2026-11-29', ", id), 1)))
		return err
	}
	for _, c := range []string{
		`unit, every, weekdays) values ('week', 1, '{0}')`,
		`unit, every, weekdays) values ('week', 2, '{0,1,2,3,4,5,6}')`,
		`unit, every, month_day) values ('month', 1, 31)`,
		`unit, every, month_day) values ('month', 1, -1)`,
		`unit, every, nth, weekdays) values ('month', 3, 1, '{0}')`,
		`unit, every, nth, weekdays) values ('month', 1, -1, '{5}')`,
		`unit, every, month, month_day) values ('year', 1, 1, 1)`,
		`unit, every) values ('day', 3)`,
		`unit, every) values ('day', 30)`,
	} {
		if err := insert(c); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
	for _, c := range []string{
		`unit, every) values ('week', 1)`,
		`unit, every, weekdays) values ('week', 1, '{}')`,
		`unit, every, weekdays) values ('week', 1, '{7}')`,
		`unit, every, weekdays) values ('week', 1, '{null}')`,
		`unit, every, weekdays, month_day) values ('week', 1, '{0}', 1)`,
		`unit, every, month_day, nth, weekdays) values ('month', 1, 1, 1, '{0}')`,
		`unit, every) values ('month', 1)`,
		`unit, every, month_day) values ('month', 1, 0)`,
		`unit, every, month_day) values ('month', 1, 32)`,
		`unit, every, nth, weekdays) values ('month', 1, 5, '{0}')`,
		`unit, every, nth, weekdays) values ('month', 1, 1, '{0,1}')`,
		`unit, every, month, month_day) values ('month', 1, 1, 1)`,
		`unit, every, month_day) values ('year', 1, 1)`,
		`unit, every, month, month_day) values ('year', 1, 13, 1)`,
		`unit, every, month, month_day) values ('year', 1, 1, -1)`,
		`unit, every, weekdays) values ('day', 1, '{0}')`,
		`unit, every) values ('hour', 1)`,
		`unit, every) values ('day', 0)`,
		`unit, every) values ('day', 31)`,
	} {
		if err := insert(c); err == nil || !strings.Contains(err.Error(), "violates check constraint") {
			t.Errorf("%s: %v, want a check violation", c, err)
		}
	}
}

func TestRecurrenceGrants(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()
	id := template(t, admin)
	mustExec(t, app, `insert into recurrences (todo_id, unit, every, anchor_on, next_on) values ($1, 'day', 1, '2026-11-29', '2026-11-29')`, id)
	mustExec(t, app, `update recurrences set paused = true where todo_id = $1`, id)
	var paused bool
	mustQuery(t, app, `select paused from recurrences where todo_id = $1`, &paused, id)
	if !paused {
		t.Error("update by lifeos_admin did not stick")
	}
	if _, err := app.Exec(ctx, `delete from recurrences`); err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("lifeos_admin delete from recurrences: %v, want permission denied", err)
	}
	for _, role := range []string{"anon", "authenticated"} {
		for _, rel := range []string{"recurrences", "v_repeats"} {
			var has bool
			mustQuery(t, admin, `select has_table_privilege($1, 'public.'||$2, 'select, insert, update, delete')`, &has, role, rel)
			if has {
				t.Errorf("%s has rights on %s", role, rel)
			}
		}
		var has bool
		mustQuery(t, admin, `select has_function_privilege($1, 'lifeos_admin.notify_recurrence()', 'execute')`, &has, role)
		if has {
			t.Errorf("%s can execute notify_recurrence", role)
		}
	}
	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `set role anon`); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(ctx, `reset role`)
	for _, q := range []string{`select * from recurrences`, `select * from v_repeats`} {
		if _, err := conn.Exec(ctx, q); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("anon %q: %v, want permission denied", q, err)
		}
	}
}

func TestPostgresReadsVRepeats(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	for _, rel := range []string{"v_repeats", "recurrences"} {
		var has bool
		mustQuery(t, admin, `select has_table_privilege('postgres', 'public.'||$1, 'select')`, &has, rel)
		if !has {
			t.Errorf("postgres cannot select from %s", rel)
		}
	}
	id := template(t, admin)
	gone := template(t, admin)
	mustExec(t, admin, `update todos set trashed = true where id = $1`, gone)
	for _, tid := range []int64{id, gone} {
		mustExec(t, admin, `insert into recurrences (todo_id, unit, every, weekdays, anchor_on, next_on, remind_time)
			values ($1, 'week', 2, '{0}', '2026-11-29', '2026-12-13', '08:00')`, tid)
	}
	var super bool
	mustQuery(t, admin, `select rolsuper from pg_roles where rolname = 'postgres'`, &super)
	if super {
		t.Log("postgres is a superuser on this server: only the privilege checks above prove anything")
		return
	}
	// On the live server postgres reads the tables through Supabase's default privileges.
	mustExec(t, admin, `grant select on todos to postgres`)
	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `set role postgres`); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(ctx, `reset role`)
	var got string
	if err := conn.QueryRow(ctx, `select string_agg(format('%s %s %s %s %s %s %s', id, title, unit, every, weekdays, next_on, remind_time), ';')
		from v_repeats`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("%d tpl week 2 {0} 2026-12-13 08:00:00", id); got != want {
		t.Errorf("v_repeats as postgres = %q, want %q (the trashed one hidden)", got, want)
	}
}

func TestNotifyOnRecurrence(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()
	id := template(t, admin)
	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `listen lifeos_changes`); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ op, q string }{
		{"INSERT", `insert into recurrences (todo_id, unit, every, anchor_on, next_on) values ($1, 'day', 1, '2026-11-29', '2026-11-29')`},
		{"UPDATE", `update recurrences set next_on = '2026-11-30' where todo_id = $1`},
	} {
		mustExec(t, app, step.q, id)
		wctx, cancel := context.WithTimeout(ctx, time.Second)
		n, err := conn.Conn().WaitForNotification(wctx)
		cancel()
		if err != nil {
			t.Fatalf("%s: %v", step.op, err)
		}
		if want := fmt.Sprintf(`{"table" : "recurrences", "id" : %d, "op" : %q}`, id, step.op); n.Payload != want {
			t.Errorf("payload %s, want %s", n.Payload, want)
		}
	}
	var touched bool
	mustQuery(t, admin, `select updated_at > created_at from recurrences where todo_id = $1`, &touched, id)
	if !touched {
		t.Error("the touch trigger did not move updated_at")
	}
}

func TestRepeatOfLinks(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()
	tpl := template(t, admin)
	var copyID int64
	mustQuery(t, app, `insert into todos (title, repeat_of) values ('copy', $1) returning id`, &copyID, tpl)
	if _, err := app.Exec(ctx, `insert into todos (title, repeat_of) values ('bad', 999999)`); err == nil {
		t.Error("repeat_of to a missing to-do was accepted")
	}
	mustExec(t, admin, `delete from todos where id = $1`, tpl)
	var of *int64
	mustQuery(t, admin, `select repeat_of from todos where id = $1`, &of, copyID)
	if of != nil {
		t.Errorf("repeat_of = %d after the template was deleted, want null", *of)
	}
	var n int
	mustQuery(t, admin, `select count(*) from pg_indexes where tablename = 'todos' and indexdef like '%(repeat_of)%'`, &n)
	if n != 1 {
		t.Errorf("%d indexes on todos(repeat_of), want 1", n)
	}
}

func TestRecurrencesDown(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 7); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`insert into todos (title, repeat_rule) values ('tpl', '{}');
		insert into recurrences (todo_id, unit, every, anchor_on, next_on) select id, 'day', 1, '2026-11-29', '2026-11-29' from todos;
		insert into todos (title, repeat_of) select 'copy', id from todos`); err != nil {
		t.Fatal(err)
	}
	if err := migrations.DownTo(ctx, db, 6); err != nil {
		t.Fatal(err)
	}
	count := func(q string) (n int) {
		t.Helper()
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	for what, q := range map[string]string{
		"table recurrences":          `select count(*) from pg_class where relname in ('recurrences', 'v_repeats')`,
		"column repeat_of":           `select count(*) from information_schema.columns where table_name = 'todos' and column_name = 'repeat_of'`,
		"function notify_recurrence": `select count(*) from pg_proc where proname = 'notify_recurrence'`,
	} {
		if n := count(q); n != 0 {
			t.Errorf("%s is still there (%d)", what, n)
		}
	}
	if n := count(`select count(*) from todos`); n != 2 {
		t.Errorf("%d to-dos after Down, want 2", n)
	}
	if err := migrations.UpTo(ctx, db, 7); err != nil {
		t.Errorf("Up again: %v", err)
	}
}
