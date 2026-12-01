package migrations_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

// Migration 00017: a row without a writer is labeled 'unknown', not 'shortcut', the old
// Shortcut's anon policies are gone, and v_repeats shows only open repeats.
func TestShortcutLeftoversGone(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	var n int
	if err := admin.QueryRow(ctx, `select count(*) from information_schema.columns
		where table_schema = 'public' and column_name = 'source' and column_default like '%shortcut%'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("source columns that default to shortcut: %d, %v", n, err)
	}
	var source string
	if err := admin.QueryRow(ctx, `insert into public.areas (name) values ('no source') returning source`).Scan(&source); err != nil || source != "unknown" {
		t.Errorf("default source = %q, %v", source, err)
	}
	if err := admin.QueryRow(ctx, `select count(*) from pg_policies where 'anon' = any(roles)`).Scan(&n); err != nil || n != 0 {
		t.Errorf("anon policies: %d, %v", n, err)
	}
	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `set role anon`); err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(ctx, `insert into todos(title, source) values ('from phone', 'shortcut')`)
	conn.Exec(ctx, `reset role`)
	conn.Release()
	if sqlCode(err) != "42501" {
		t.Errorf("insert as anon: %v, want SQLSTATE 42501", err)
	}
	var id int64
	if err := admin.QueryRow(ctx, `insert into public.todos (title, status, repeat_rule, source) values ('done tmpl', 'done', '{}', 'test') returning id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `insert into public.recurrences (todo_id, unit, every, anchor_on, next_on) values ($1, 'day', 1, '2026-12-01', '2026-12-02')`, id); err != nil {
		t.Fatal(err)
	}
	if err := admin.QueryRow(ctx, `select count(*) from public.v_repeats where id = $1`, id).Scan(&n); err != nil || n != 0 {
		t.Errorf("v_repeats shows a done repeat: %d, %v", n, err)
	}
}

func sqlCode(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return ""
}
