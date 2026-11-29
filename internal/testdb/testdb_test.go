package testdb_test

import (
	"context"
	"slices"
	"testing"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

func TestBaselineMatchesLive(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()

	rows, err := db.QueryContext(ctx, `select column_name from information_schema.columns
		where table_schema = 'public' and table_name = 'todos' order by ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		got = append(got, c)
	}
	want := []string{"id", "title", "notes", "status", "area_id", "project_id", "heading", "tags",
		"start_on", "due_on", "done_at", "checklist", "repeat_rule", "trashed",
		"created_at", "updated_at", "source", "source_key", "attrs"}
	if !slices.Equal(got, want) {
		t.Errorf("todos columns = %v, want %v", got, want)
	}

	var rls int
	if err := db.QueryRowContext(ctx, `select count(*) from pg_class
		where relnamespace = 'public'::regnamespace and relname in ('areas', 'projects', 'todos')
		and relrowsecurity`).Scan(&rls); err != nil {
		t.Fatal(err)
	}
	if rls != 3 {
		t.Errorf("%d of 3 tables have RLS enabled", rls)
	}

	var policy int
	if err := db.QueryRowContext(ctx, `select count(*) from pg_policies
		where schemaname = 'public' and tablename = 'todos' and policyname = 'phone_insert'`).Scan(&policy); err != nil {
		t.Fatal(err)
	}
	if policy != 1 {
		t.Errorf("policy phone_insert exists %d times, want 1", policy)
	}
}

func TestMigrationsUpAndDown(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()

	applied, err := migrations.Up(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) == 0 {
		t.Fatal("Up applied nothing")
	}
	if again, err := migrations.Up(ctx, db); err != nil || len(again) != 0 {
		t.Fatalf("second Up = %d migrations, %v; want none", len(again), err)
	}
	if _, err := migrations.Down(ctx, db); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := db.QueryRowContext(ctx, `select count(*) from lifeos_admin.goose_db_version where version_id > 0`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != len(applied)-1 {
		t.Errorf("%d versions left after Down, want %d", left, len(applied)-1)
	}
}

func TestNewAdminSharesOneDatabase(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()

	var adminDB, appDB, appUser string
	if err := admin.QueryRow(ctx, `select current_database(), current_user`).Scan(&adminDB, new(string)); err != nil {
		t.Fatal(err)
	}
	if err := app.QueryRow(ctx, `select current_database(), current_user`).Scan(&appDB, &appUser); err != nil {
		t.Fatal(err)
	}
	if adminDB != appDB {
		t.Errorf("pools use different databases: %s, %s", adminDB, appDB)
	}
	if appUser != "lifeos_admin" {
		t.Errorf("app pool user = %s, want lifeos_admin", appUser)
	}
}
