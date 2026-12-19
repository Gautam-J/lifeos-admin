package migrations_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

// Migration 00018: the app reads and writes habits and their logs, deletes
// a log but never a habit, and each change notifies the app.
func TestAppRoleWritesHabits(t *testing.T) {
	_, app := testdb.NewAdmin(t)
	ctx := context.Background()
	var habit, log int64
	mustQuery(t, app, `insert into habits(name, source) values ('Read', 'test') returning id`, &habit)
	mustExec(t, app, `update habits set name = 'Read Book', active = false where id = $1`, habit)
	mustQuery(t, app, `insert into habit_logs(habit_id, logged_on, status, source) values ($1, '2026-12-19', 'done', 'test') returning id`, &log, habit)
	mustExec(t, app, `update habit_logs set status = 'skipped' where id = $1`, log)
	var status string
	mustQuery(t, app, `select status from habit_logs where id = $1`, &status, log)
	if status != "skipped" {
		t.Errorf("status %q, want skipped", status)
	}
	mustExec(t, app, `delete from habit_logs where id = $1`, log)
	if _, err := app.Exec(ctx, `delete from habits`); err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("lifeos_admin delete from habits: %v, want permission denied", err)
	}
}

func TestNotifyOnHabitChange(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()
	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `listen lifeos_changes`); err != nil {
		t.Fatal(err)
	}
	wait := func(table, op string, id int64) {
		t.Helper()
		wctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		n, err := conn.Conn().WaitForNotification(wctx)
		if err != nil {
			t.Fatalf("%s %s: %v", table, op, err)
		}
		if want := fmt.Sprintf(`{"table" : %q, "id" : %d, "op" : %q}`, table, id, op); n.Payload != want {
			t.Errorf("payload %s, want %s", n.Payload, want)
		}
	}
	var habit, log int64
	mustQuery(t, app, `insert into habits(name) values ('Meditate') returning id`, &habit)
	wait("habits", "INSERT", habit)
	mustQuery(t, app, `insert into habit_logs(habit_id) values ($1) returning id`, &log, habit)
	wait("habit_logs", "INSERT", log)
	mustExec(t, app, `delete from habit_logs where id = $1`, log)
	wait("habit_logs", "DELETE", log)
}

func TestHabitsDown(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 18); err != nil {
		t.Fatal(err)
	}
	if err := migrations.DownTo(ctx, db, 17); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`select count(*) from pg_policies where tablename in ('habits', 'habit_logs') and policyname = 'lifeos_admin_all'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("policies left after Down: %d, %v", n, err)
	}
	if err := db.QueryRow(`select count(*) from pg_trigger where tgname = 'notify_change'
		and tgrelid in ('public.habits'::regclass, 'public.habit_logs'::regclass)`).Scan(&n); err != nil || n != 0 {
		t.Errorf("triggers left after Down: %d, %v", n, err)
	}
	var has bool
	if err := db.QueryRow(`select has_table_privilege('lifeos_admin', 'public.habit_logs', 'select')`).Scan(&has); err != nil || has {
		t.Errorf("lifeos_admin still reads habit_logs after Down (%v, %v)", has, err)
	}
}
