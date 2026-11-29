package migrations_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

// seedBoth seeds area 1, project 10 (area 1), and to-dos A (area + project),
// B (area only), C (project only) with ids 1, 2, 3. It must run before 00002.
func seedBoth(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, q := range []string{
		`insert into areas (id, name) overriding system value values (1, 'Home')`,
		`insert into projects (id, name, area_id) overriding system value values (10, 'Paint', 1)`,
		`insert into todos (id, title, area_id, project_id) overriding system value values
			(1, 'A', 1, 10), (2, 'B', 1, null), (3, 'C', null, 10)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
}

// areaOf returns the area_id of a to-do, or -1 when it is null.
func areaOf(t *testing.T, db *sql.DB, id int) int {
	t.Helper()
	var a sql.NullInt64
	if err := db.QueryRow(`select area_id from todos where id = $1`, id).Scan(&a); err != nil {
		t.Fatal(err)
	}
	if !a.Valid {
		return -1
	}
	return int(a.Int64)
}

func TestAreaFixRecordsAndClears(t *testing.T) {
	db := testdb.Baseline(t)
	seedBoth(t, db)
	var before time.Time
	if err := db.QueryRow(`select updated_at from todos where id = 1`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err := migrations.UpTo(context.Background(), db, 2); err != nil {
		t.Fatal(err)
	}

	if got := []int{areaOf(t, db, 1), areaOf(t, db, 2), areaOf(t, db, 3)}; !slices.Equal(got, []int{-1, 1, -1}) {
		t.Errorf("area_id of A, B, C = %v, want [-1 1 -1]", got)
	}
	rows, err := db.Query(`select todo_id, area_id from lifeos_admin.area_fix_20261129 order by todo_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var fix [][2]int
	for rows.Next() {
		var p [2]int
		if err := rows.Scan(&p[0], &p[1]); err != nil {
			t.Fatal(err)
		}
		fix = append(fix, p)
	}
	if len(fix) != 1 || fix[0] != [2]int{1, 1} {
		t.Errorf("area_fix_20261129 = %v, want [[1 1]]", fix)
	}
	// The data fix is not an edit by the user: it must not bump updated_at.
	var same bool
	if err := db.QueryRow(`select updated_at = $1 from todos where id = 1`, before).Scan(&same); err != nil || !same {
		t.Errorf("updated_at of A changed by the migration (same=%v, err=%v)", same, err)
	}
}

func TestDownRestoresArea(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	seedBoth(t, db)
	var before time.Time
	if err := db.QueryRow(`select updated_at from todos where id = 1`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err := migrations.UpTo(ctx, db, 2); err != nil {
		t.Fatal(err)
	}
	if err := migrations.DownTo(ctx, db, 1); err != nil {
		t.Fatal(err)
	}

	if got := []int{areaOf(t, db, 1), areaOf(t, db, 2), areaOf(t, db, 3)}; !slices.Equal(got, []int{1, 1, -1}) {
		t.Errorf("area_id of A, B, C = %v, want [1 1 -1]", got)
	}
	var cols, objs int
	if err := db.QueryRow(`select count(*) from information_schema.columns
		where table_schema = 'public' and table_name = 'todos'
		and column_name in ('list', 'sort_order', 'remind_at', 'notified_at', 'search')`).Scan(&cols); err != nil {
		t.Fatal(err)
	}
	if cols != 0 {
		t.Errorf("%d new columns left after Down", cols)
	}
	// Constraint, triggers, functions, index and fix table are all gone;
	// the old touch trigger and its function stay.
	if err := db.QueryRow(`select
		(select count(*) from pg_constraint where conname = 'todos_one_link')
		+ (select count(*) from pg_trigger where tgrelid = 'public.todos'::regclass and tgname in ('todos_clear_area', 'todos_clear_notified'))
		+ (select count(*) from pg_proc where pronamespace = 'lifeos_admin'::regnamespace
			and proname in ('clear_area_when_project', 'clear_notified_on_remind_change'))
		+ (select count(*) from pg_class where relname in ('todos_search_idx', 'area_fix_20261129'))`).Scan(&objs); err != nil {
		t.Fatal(err)
	}
	if objs != 0 {
		t.Errorf("%d objects of 00002 left after Down", objs)
	}
	var touch int
	if err := db.QueryRow(`select count(*) from pg_trigger where tgrelid = 'public.todos'::regclass and tgname = 'touch' and tgenabled = 'O'`).Scan(&touch); err != nil || touch != 1 {
		t.Errorf("touch trigger on todos enabled = %d, %v; want 1", touch, err)
	}
	var same bool
	if err := db.QueryRow(`select updated_at = $1 from todos where id = 1`, before).Scan(&same); err != nil || !same {
		t.Errorf("updated_at of A changed by Up and Down (same=%v, err=%v)", same, err)
	}
}

func TestDownRevertsExactlyOneStep(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if _, err := migrations.Up(ctx, db); err != nil {
		t.Fatal(err)
	}
	applied := func() []int {
		rows, err := db.Query(`select version_id from lifeos_admin.goose_db_version
			where is_applied and version_id > 0 order by version_id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var v []int
		for rows.Next() {
			var n int
			if err := rows.Scan(&n); err != nil {
				t.Fatal(err)
			}
			v = append(v, n)
		}
		return v
	}
	before := applied()
	if len(before) < 2 {
		t.Fatalf("applied versions = %v, want at least 2", before)
	}
	if _, err := migrations.Down(ctx, db); err != nil {
		t.Fatal(err)
	}
	if got, want := applied(), before[:len(before)-1]; !slices.Equal(got, want) {
		t.Errorf("applied versions after one Down = %v, want %v", got, want)
	}
}

// The guard of Down: an area is put back only for a to-do that is still in
// a project, and only if the area still exists.
func TestDownRestoreGuard(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	seedBoth(t, db)
	for _, q := range []string{
		`insert into areas (id, name) overriding system value values (2, 'Work')`,
		`insert into projects (id, name, area_id) overriding system value values (20, 'Ship', 2)`,
		`insert into todos (id, title, area_id, project_id) overriding system value values
			(4, 'D', 2, 20), (5, 'E', 1, 10)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrations.UpTo(ctx, db, 2); err != nil {
		t.Fatal(err)
	}
	// After Up: A and E (area 1) and D (area 2) are in a project and have no area.
	for _, q := range []string{
		`update todos set project_id = null where id = 5`, // E left its project
		`delete from areas where id = 2`,                  // the area of D is gone
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrations.DownTo(ctx, db, 1); err != nil {
		t.Fatalf("Down with a deleted area: %v", err)
	}
	if got := []int{areaOf(t, db, 1), areaOf(t, db, 4), areaOf(t, db, 5)}; !slices.Equal(got, []int{1, -1, -1}) {
		t.Errorf("area_id of A, D, E = %v, want [1 -1 -1]", got)
	}
}

func TestBothLinksClearArea(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	mustExec(t, admin, `insert into areas (id, name) overriding system value values (1, 'Home')`)
	mustExec(t, admin, `insert into projects (id, name, area_id) overriding system value values (10, 'Paint', 1)`)

	var id int64
	if err := admin.QueryRow(ctx, `insert into todos (title, area_id, project_id) values ('x', 1, 10) returning id`).Scan(&id); err != nil {
		t.Fatalf("insert with both links: %v", err)
	}
	if a := areaIs(t, admin, id); a != nil {
		t.Errorf("area_id after insert with both links = %d, want null", *a)
	}

	// An update that adds a project to an area to-do also clears the area.
	if err := admin.QueryRow(ctx, `insert into todos (title, area_id) values ('y', 1) returning id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	mustExec(t, admin, `update todos set project_id = 10 where id = $1`, id)
	if a := areaIs(t, admin, id); a != nil {
		t.Errorf("area_id after adding a project = %d, want null", *a)
	}
	// An area alone is still allowed.
	mustExec(t, admin, `update todos set project_id = null, area_id = 1 where id = $1`, id)
	if a := areaIs(t, admin, id); a == nil || *a != 1 {
		t.Errorf("area_id after moving to an area = %v, want 1", a)
	}
}

// The trigger hides the check, so test the check with the trigger off.
func TestOneLinkCheck(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	var n int
	if err := admin.QueryRow(ctx, `select count(*) from pg_constraint where conname = 'todos_one_link'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("constraint todos_one_link count = %d, %v; want 1", n, err)
	}
	mustExec(t, admin, `insert into areas (id, name) overriding system value values (1, 'Home')`)
	mustExec(t, admin, `insert into projects (id, name, area_id) overriding system value values (10, 'Paint', 1)`)
	mustExec(t, admin, `alter table todos disable trigger todos_clear_area`)
	_, err := admin.Exec(ctx, `insert into todos (title, area_id, project_id) values ('x', 1, 10)`)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Errorf("insert with both links and no trigger = %v, want SQLSTATE 23514", err)
	}
}

func TestShortcutInsertStillWorks(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `set role anon`); err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(ctx, `insert into todos(title) values ('from phone')`)
	if _, rerr := conn.Exec(ctx, `reset role`); rerr != nil {
		t.Fatal(rerr)
	}
	if err != nil {
		t.Fatalf("insert as anon: %v", err)
	}
	var list, status string
	if err := conn.QueryRow(ctx, `select list, status from todos where title = 'from phone'`).Scan(&list, &status); err != nil {
		t.Fatal(err)
	}
	if list != "inbox" || status != "open" {
		t.Errorf("list, status = %q, %q; want inbox, open", list, status)
	}
}

func TestListCheck(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	if _, err := admin.Exec(context.Background(), `insert into todos(title, list) values ('x', 'nowhere')`); err == nil {
		t.Error("list 'nowhere' accepted, want check violation")
	}
	for _, l := range []string{"inbox", "anytime", "someday"} {
		mustExec(t, admin, `insert into todos(title, list) values ('x', $1)`, l)
	}
}

func TestRemindChangeClearsNotified(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	var id int64
	if err := admin.QueryRow(ctx, `insert into todos(title, remind_at, notified_at)
		values ('r', now() + interval '1 hour', now()) returning id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	notified := func() bool {
		var n bool
		if err := admin.QueryRow(ctx, `select notified_at is not null from todos where id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	mustExec(t, admin, `update todos set title = 'r2' where id = $1`, id)
	if !notified() {
		t.Error("notified_at cleared by a title-only update")
	}
	mustExec(t, admin, `update todos set remind_at = remind_at where id = $1`, id)
	if !notified() {
		t.Error("notified_at cleared by an update that kept remind_at")
	}
	mustExec(t, admin, `update todos set remind_at = now() + interval '2 hours' where id = $1`, id)
	if notified() {
		t.Error("notified_at kept after remind_at changed")
	}
	// Clearing the reminder counts as a change too.
	mustExec(t, admin, `update todos set notified_at = now() where id = $1`, id)
	mustExec(t, admin, `update todos set remind_at = null where id = $1`, id)
	if notified() {
		t.Error("notified_at kept after remind_at was cleared")
	}
}

func TestSearchColumn(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	mustExec(t, admin, `insert into todos(title, notes) values ('buy', 'honey salt'), ('Salt cellar', null), ('other', null)`)
	var titles []string
	rows, err := admin.Query(ctx, `select title from todos where search @@ plainto_tsquery('simple', 'salt') order by title collate "C"`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		titles = append(titles, s)
	}
	if !slices.Equal(titles, []string{"Salt cellar", "buy"}) {
		t.Errorf("search for salt found %v, want [Salt cellar buy]", titles)
	}
	var idx int
	if err := admin.QueryRow(ctx, `select count(*) from pg_indexes where indexname = 'todos_search_idx' and indexdef like '%gin%'`).Scan(&idx); err != nil || idx != 1 {
		t.Errorf("GIN index todos_search_idx count = %d, %v; want 1", idx, err)
	}
}

func mustExec(t *testing.T, db *pgxpool.Pool, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(context.Background(), q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// areaIs returns the area_id of a to-do, nil when null.
func areaIs(t *testing.T, db *pgxpool.Pool, id int64) *int64 {
	t.Helper()
	var a *int64
	if err := db.QueryRow(context.Background(), `select area_id from todos where id = $1`, id).Scan(&a); err != nil {
		t.Fatal(err)
	}
	return a
}
