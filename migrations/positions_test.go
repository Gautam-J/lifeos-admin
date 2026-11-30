package migrations_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

func TestNewToDoGoesOnTop(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	add(t, admin, "three", map[string]string{"sort_order": "3"})
	add(t, admin, "minus two", map[string]string{"sort_order": "-2"})
	add(t, admin, "first", nil)
	add(t, admin, "second", nil)

	got := titles(t, admin, `select title from todos order by sort_order`)
	wantTitles(t, got, "second", "first", "minus two", "three")
	var a, b float64
	mustQuery(t, admin, `select sort_order from todos where title = 'first'`, &a)
	mustQuery(t, admin, `select sort_order from todos where title = 'second'`, &b)
	if a != -3 || b != -4 {
		t.Errorf("sort_order of first, second = %v, %v; want -3, -4", a, b)
	}
}

// The Shortcut inserts as anon, which row security leaves blind to every row.
func TestShortcutInsertGoesOnTop(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	add(t, admin, "a", map[string]string{"sort_order": "-5"})
	add(t, admin, "b", map[string]string{"sort_order": "7"})

	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `set role anon`); err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(ctx, `insert into todos(title) values ('phone')`)
	conn.Exec(ctx, `reset role`)
	if err != nil {
		t.Fatal(err)
	}
	wantTitles(t, titles(t, admin, `select title from todos order by sort_order`), "phone", "a", "b")
	var so float64
	mustQuery(t, admin, `select sort_order from todos where title = 'phone'`, &so)
	if so != -6 {
		t.Errorf("sort_order of phone = %v, want -6", so)
	}
}

func TestExplicitSortOrderKept(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	add(t, admin, "other", map[string]string{"sort_order": "1"})
	id := add(t, admin, "explicit", map[string]string{"sort_order": "5"})
	var so float64
	mustQuery(t, admin, `select sort_order from todos where id = $1`, &so, id)
	if so != 5 {
		t.Errorf("sort_order = %v, want 5", so)
	}
}

func TestPositionsFilledByName(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 4); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`insert into areas (id, name) overriding system value values (1, 'b'), (2, 'a')`,
		`insert into projects (id, name, area_id) overriding system value values
			(10, 'y', 1), (11, 'x', 1), (12, 'z', 2), (13, 'loose2', null), (14, 'loose1', null)`,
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
	updated := snap(`select string_agg(updated_at::text, ',' order by id) from (select id, updated_at from areas union all select id + 100, updated_at from projects) x`)
	if err := migrations.UpTo(ctx, db, 5); err != nil {
		t.Fatal(err)
	}
	if got := snap(`select string_agg(name || '=' || sort_order::int, ' ' order by sort_order) from areas`); got != "a=1 b=2" {
		t.Errorf("areas: %s, want a=1 b=2", got)
	}
	// Numbered per area; projects of no area form one group.
	if got := snap(`select string_agg(name || '=' || sort_order::int, ' ' order by id) from projects`); got != "y=2 x=1 z=1 loose2=2 loose1=1" {
		t.Errorf("projects: %s, want y=2 x=1 z=1 loose2=2 loose1=1", got)
	}
	// The fill is not an edit by the user.
	if got := snap(`select string_agg(updated_at::text, ',' order by id) from (select id, updated_at from areas union all select id + 100, updated_at from projects) x`); got != updated {
		t.Errorf("updated_at changed: %s, want %s", got, updated)
	}
	var n int
	if err := db.QueryRow(`select count(*) from pg_trigger where tgname = 'touch' and tgenabled = 'O'
		and tgrelid in ('public.areas'::regclass, 'public.projects'::regclass, 'public.todos'::regclass)`).Scan(&n); err != nil || n != 3 {
		t.Errorf("%d touch triggers enabled, want 3 (%v)", n, err)
	}
}

func TestTodayOrderFirst(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "ordered 2", map[string]string{"start_on": d, "sort_order": "1", "today_order": "2"})
	add(t, admin, "ordered 1", map[string]string{"start_on": d, "sort_order": "9", "today_order": "1"})
	add(t, admin, "new b", map[string]string{"start_on": d, "sort_order": "5"})
	add(t, admin, "new a", map[string]string{"start_on": d, "sort_order": "4"})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_today('2026-11-29')`),
		"new a", "new b", "ordered 1", "ordered 2")
}

func TestAppRoleUpdatesPositionsOnly(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()
	mustExec(t, admin, `insert into areas(name) values ('a')`)
	mustExec(t, admin, `insert into projects(name) values ('p')`)
	for _, table := range []string{"areas", "projects"} {
		mustExec(t, app, `update `+table+` set sort_order = 9`)
		_, err := app.Exec(ctx, `update `+table+` set name = 'x'`)
		if err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("update %s set name: %v, want permission denied", table, err)
		}
	}
}

func TestPositionsDown(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 5); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`insert into todos(title, start_on, sort_order, today_order) values ('b', '2026-11-29', 2, 1), ('a', '2026-11-29', 1, 2)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrations.DownTo(ctx, db, 4); err != nil {
		t.Fatal(err)
	}
	count := func(q string) (n int) {
		t.Helper()
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	for _, c := range [][2]string{{"todos", "today_order"}, {"areas", "sort_order"}, {"projects", "sort_order"}} {
		if n := count(fmt.Sprintf(`select count(*) from information_schema.columns where table_name = '%s' and column_name = '%s'`, c[0], c[1])); n != 0 {
			t.Errorf("column %s.%s is still there", c[0], c[1])
		}
	}
	if n := count(`select count(*) from pg_trigger where tgname = 'todos_new_on_top'`); n != 0 {
		t.Error("trigger todos_new_on_top is still there")
	}
	if n := count(`select count(*) from pg_proc where proname = 'new_on_top'`); n != 0 {
		t.Error("function new_on_top is still there")
	}
	if n := count(`select count(*) from pg_indexes where indexname = 'todos_sort_order_idx'`); n != 0 {
		t.Error("index todos_sort_order_idx is still there")
	}
	// list_today orders by sort_order again.
	rows, err := db.Query(`select title from lifeos_admin.list_today('2026-11-29')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		got = append(got, s)
	}
	wantTitles(t, got, "a", "b")
	if err := migrations.UpTo(ctx, db, 5); err != nil {
		t.Errorf("Up again: %v", err)
	}
}
