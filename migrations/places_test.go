package migrations_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

func TestAppRoleWritesAreasProjects(t *testing.T) {
	_, app := testdb.NewAdmin(t)
	ctx := context.Background()
	var area, project int64
	mustQuery(t, app, `insert into areas(name) values ('a') returning id`, &area)
	mustQuery(t, app, `insert into projects(name, area_id) values ('p', $1) returning id`, &project, area)
	mustExec(t, app, `update areas set name = 'a2', trashed = true where id = $1`, area)
	mustExec(t, app, `update projects set name = 'p2', trashed = true where id = $1`, project)
	if got := titles(t, app, `select name from areas union all select name from projects`); strings.Join(got, ",") != "a2,p2" {
		t.Errorf("names %v, want [a2 p2]", got)
	}
	for _, table := range []string{"areas", "projects", "todos"} {
		if _, err := app.Exec(ctx, `delete from `+table); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("lifeos_admin delete from %s: %v, want permission denied", table, err)
		}
	}
}

func TestTrashedDefaultsFalse(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	var a, p bool
	mustQuery(t, admin, `insert into areas(name) values ('a') returning trashed`, &a)
	mustQuery(t, admin, `insert into projects(name) values ('p') returning trashed`, &p)
	if a || p {
		t.Errorf("trashed = %v, %v; want false, false", a, p)
	}
}

func TestPlacesDown(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 6); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`insert into areas(name) values ('a'); insert into projects(name) values ('p')`); err != nil {
		t.Fatal(err)
	}
	if err := migrations.DownTo(ctx, db, 5); err != nil {
		t.Fatal(err)
	}
	count := func(q string) (n int) {
		t.Helper()
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	if n := count(`select count(*) from information_schema.columns where table_name in ('areas', 'projects') and column_name = 'trashed'`); n != 0 {
		t.Errorf("%d trashed columns left", n)
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `set role lifeos_admin`); err != nil {
		t.Fatal(err)
	}
	defer conn.ExecContext(ctx, `reset role`)
	for _, q := range []string{`insert into areas(name) values ('x')`, `insert into projects(name) values ('x')`, `update areas set name = 'x'`} {
		if _, err := conn.ExecContext(ctx, q); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("lifeos_admin %q after Down: %v, want permission denied", q, err)
		}
	}
	for _, q := range []string{`update areas set sort_order = 3`, `update projects set sort_order = 3`} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Errorf("lifeos_admin %q after Down: %v", q, err)
		}
	}
	conn.ExecContext(ctx, `reset role`)
	if err := migrations.UpTo(ctx, db, 6); err != nil {
		t.Errorf("Up again: %v", err)
	}
}
