package migrations_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

// add inserts a to-do with the given columns (value is SQL text) and returns
// its id. Insert, not update: the touch trigger would reset updated_at.
func add(t *testing.T, db *pgxpool.Pool, title string, cols map[string]string) int64 {
	t.Helper()
	names, vals := []string{"title"}, []string{"$1"}
	for c, v := range cols {
		names, vals = append(names, c), append(vals, v)
	}
	var id int64
	q := fmt.Sprintf(`insert into todos(%s) values (%s) returning id`, strings.Join(names, ","), strings.Join(vals, ","))
	if err := db.QueryRow(context.Background(), q, title).Scan(&id); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return id
}

// titles runs a query that returns to-dos and returns their titles in order.
func titles(t *testing.T, db *pgxpool.Pool, q string, args ...any) []string {
	t.Helper()
	rows, err := db.Query(context.Background(), q, args...)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func wantTitles(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

const d = "'2026-11-29'"

func TestListToday(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "start today", map[string]string{"start_on": d, "sort_order": "2"})
	add(t, admin, "start past, someday list", map[string]string{"start_on": "'2026-11-01'", "list": "'someday'", "sort_order": "1"})
	add(t, admin, "due today", map[string]string{"due_on": d, "sort_order": "3"})
	add(t, admin, "overdue", map[string]string{"due_on": "'2026-11-20'", "sort_order": "1"}) // ties with the one above on sort_order: created_at decides
	add(t, admin, "start future", map[string]string{"start_on": "'2026-11-30'"})
	add(t, admin, "due future", map[string]string{"due_on": "'2026-12-05'"})
	add(t, admin, "no dates", nil)
	add(t, admin, "done", map[string]string{"start_on": d, "status": "'done'"})
	add(t, admin, "trashed", map[string]string{"start_on": d, "trashed": "true"})
	add(t, admin, "template", map[string]string{"start_on": d, "repeat_rule": `'{"raw":"x"}'`})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_today(`+d+`)`),
		"start past, someday list", "overdue", "start today", "due today")
}

// A When picked under a deadline (due_handled = due_on) ends its pull into
// Today; a new deadline pulls again (migration 00008).
func TestListTodayDueHandled(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "overdue, moved to a later day", map[string]string{"due_on": "'2026-11-20'", "due_handled": "'2026-11-20'", "start_on": "'2026-12-05'"})
	add(t, admin, "overdue, When cleared", map[string]string{"due_on": "'2026-11-20'", "due_handled": "'2026-11-20'"})
	add(t, admin, "overdue, moved to today", map[string]string{"due_on": "'2026-11-20'", "due_handled": "'2026-11-20'", "start_on": d, "sort_order": "1"})
	add(t, admin, "new deadline after a handled one", map[string]string{"due_on": d, "due_handled": "'2026-11-20'", "sort_order": "2"})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_today(`+d+`)`),
		"overdue, moved to today", "new deadline after a handled one")
}

func TestListUpcoming(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "due Dec 10", map[string]string{"due_on": "'2026-12-10'"})
	add(t, admin, "start Dec 5, tie b", map[string]string{"start_on": "'2026-12-05'", "sort_order": "2"})
	add(t, admin, "start Dec 5, tie a", map[string]string{"start_on": "'2026-12-05'", "sort_order": "1"})
	add(t, admin, "start Nov 30", map[string]string{"start_on": "'2026-11-30'"})
	add(t, admin, "start Dec 1, due Dec 20", map[string]string{"start_on": "'2026-12-01'", "due_on": "'2026-12-20'"}) // grouped by start_on, not due_on
	add(t, admin, "start today", map[string]string{"start_on": d})
	add(t, admin, "due today, no start", map[string]string{"due_on": d})
	add(t, admin, "start past, due future", map[string]string{"start_on": "'2026-11-01'", "due_on": "'2026-12-30'"}) // Today, not Upcoming
	add(t, admin, "done", map[string]string{"start_on": "'2026-12-01'", "status": "'canceled'"})
	add(t, admin, "trashed", map[string]string{"start_on": "'2026-12-01'", "trashed": "true"})
	add(t, admin, "template", map[string]string{"start_on": "'2026-12-01'", "repeat_rule": `'{"raw":"x"}'`})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_upcoming(`+d+`)`),
		"start Nov 30", "start Dec 1, due Dec 20", "start Dec 5, tie a", "start Dec 5, tie b", "due Dec 10")
}

func TestListAnytime(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	var a1, a2, p1 int64
	mustQuery(t, admin, `insert into areas(name) values ('A1') returning id`, &a1)
	mustQuery(t, admin, `insert into areas(name) values ('A2') returning id`, &a2)
	mustQuery(t, admin, `insert into projects(name, area_id) values ('P1', $1) returning id`, &p1, a1)
	inAnytime := func(extra map[string]string) map[string]string {
		extra["list"] = "'anytime'"
		return extra
	}
	add(t, admin, "a2 own", inAnytime(map[string]string{"area_id": fmt.Sprint(a2)}))
	add(t, admin, "a1 project 2", inAnytime(map[string]string{"project_id": fmt.Sprint(p1), "sort_order": "2"}))
	add(t, admin, "a1 project 1", inAnytime(map[string]string{"project_id": fmt.Sprint(p1), "sort_order": "1"}))
	add(t, admin, "a1 own", inAnytime(map[string]string{"area_id": fmt.Sprint(a1)}))
	add(t, admin, "loose", inAnytime(map[string]string{}))
	add(t, admin, "started", inAnytime(map[string]string{"start_on": d}))
	add(t, admin, "scheduled", inAnytime(map[string]string{"start_on": "'2026-12-01'"}))
	add(t, admin, "someday", map[string]string{"list": "'someday'"})
	add(t, admin, "inbox", nil)
	add(t, admin, "done", inAnytime(map[string]string{"status": "'done'"}))
	add(t, admin, "trashed", inAnytime(map[string]string{"trashed": "true"}))
	add(t, admin, "template", inAnytime(map[string]string{"repeat_rule": `'{"raw":"x"}'`}))

	// Unlinked first (the newer on top: the trigger of 00005), then by area (a
	// project counts in its area): the area's own to-dos, then its projects.
	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_anytime(`+d+`)`),
		"started", "loose", "a1 own", "a1 project 1", "a1 project 2", "a2 own")
}

func TestListSomeday(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "b", map[string]string{"list": "'someday'", "sort_order": "2"})
	add(t, admin, "a", map[string]string{"list": "'someday'", "sort_order": "1"})
	add(t, admin, "dated someday", map[string]string{"list": "'someday'", "start_on": "'2027-01-01'", "sort_order": "3"})
	add(t, admin, "anytime", map[string]string{"list": "'anytime'"})
	add(t, admin, "done", map[string]string{"list": "'someday'", "status": "'done'"})
	add(t, admin, "trashed", map[string]string{"list": "'someday'", "trashed": "true"})
	add(t, admin, "template", map[string]string{"list": "'someday'", "repeat_rule": `'{"raw":"x"}'`})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_someday()`), "a", "b", "dated someday")
}

func TestListInbox(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "second", map[string]string{"sort_order": "2"})
	add(t, admin, "first", map[string]string{"sort_order": "1"})
	add(t, admin, "unsorted", nil) // the trigger of 00005 gives it a position below every other
	add(t, admin, "anytime", map[string]string{"list": "'anytime'"})
	add(t, admin, "done", map[string]string{"status": "'done'"})
	add(t, admin, "trashed", map[string]string{"trashed": "true"})
	add(t, admin, "template", map[string]string{"repeat_rule": `'{"raw":"x"}'`})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_inbox()`), "unsorted", "first", "second")
}

func TestListLogbookPaging(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "oldest", map[string]string{"status": "'done'", "done_at": "'2026-11-01T10:00:00Z'"})
	add(t, admin, "newest", map[string]string{"status": "'canceled'", "done_at": "'2026-11-28T10:00:00Z'"})
	add(t, admin, "middle", map[string]string{"status": "'done'", "done_at": "'2026-11-15T10:00:00Z'"})
	add(t, admin, "open", map[string]string{"done_at": "'2026-11-29T10:00:00Z'"})
	add(t, admin, "trashed", map[string]string{"status": "'done'", "done_at": "'2026-11-29T10:00:00Z'", "trashed": "true"})
	add(t, admin, "template", map[string]string{"status": "'done'", "done_at": "'2026-11-29T10:00:00Z'", "repeat_rule": `'{"raw":"x"}'`})

	q := `select title from lifeos_admin.list_logbook($1, $2)`
	wantTitles(t, titles(t, app, q, 10, 0), "newest", "middle", "oldest")
	wantTitles(t, titles(t, app, q, 2, 0), "newest", "middle")
	wantTitles(t, titles(t, app, q, 2, 2), "oldest")
	wantTitles(t, titles(t, app, q, 2, 3))
}

func TestListTrash(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "older", map[string]string{"trashed": "true", "updated_at": "'2026-11-01T00:00:00Z'"})
	add(t, admin, "newer done", map[string]string{"trashed": "true", "status": "'done'", "updated_at": "'2026-11-20T00:00:00Z'"})
	add(t, admin, "live", nil)
	add(t, admin, "template", map[string]string{"trashed": "true", "repeat_rule": `'{"raw":"x"}'`})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_trash()`), "newer done", "older")
}

func TestListArea(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	var a, other, p int64
	mustQuery(t, admin, `insert into areas(name) values ('Home') returning id`, &a)
	mustQuery(t, admin, `insert into areas(name) values ('Work') returning id`, &other)
	mustQuery(t, admin, `insert into projects(name, area_id) values ('Paint', $1) returning id`, &p, a)
	in := fmt.Sprint(a)
	add(t, admin, "b", map[string]string{"area_id": in, "list": "'anytime'", "sort_order": "2"})
	add(t, admin, "a", map[string]string{"area_id": in, "list": "'anytime'", "sort_order": "1"})
	add(t, admin, "started", map[string]string{"area_id": in, "list": "'anytime'", "start_on": d, "sort_order": "3"})
	add(t, admin, "scheduled", map[string]string{"area_id": in, "list": "'anytime'", "start_on": "'2026-12-01'"})
	add(t, admin, "someday", map[string]string{"area_id": in, "list": "'someday'"})
	add(t, admin, "inbox", map[string]string{"area_id": in})
	add(t, admin, "of project", map[string]string{"project_id": fmt.Sprint(p), "list": "'anytime'"}) // the app composes this from list_project
	add(t, admin, "other area", map[string]string{"area_id": fmt.Sprint(other), "list": "'anytime'"})
	add(t, admin, "done", map[string]string{"area_id": in, "list": "'anytime'", "status": "'done'"})
	add(t, admin, "trashed", map[string]string{"area_id": in, "list": "'anytime'", "trashed": "true"})
	add(t, admin, "template", map[string]string{"area_id": in, "list": "'anytime'", "repeat_rule": `'{"raw":"x"}'`})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_area($1, `+d+`)`, a), "a", "b", "started")
}

func TestListProject(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	var p, other int64
	mustQuery(t, admin, `insert into projects(name) values ('Paint') returning id`, &p)
	mustQuery(t, admin, `insert into projects(name) values ('Other') returning id`, &other)
	in := fmt.Sprint(p)
	add(t, admin, "b", map[string]string{"project_id": in, "list": "'anytime'", "sort_order": "2"})
	add(t, admin, "a", map[string]string{"project_id": in, "list": "'someday'", "sort_order": "1"})
	add(t, admin, "scheduled", map[string]string{"project_id": in, "list": "'anytime'", "start_on": "'2026-12-01'", "sort_order": "3"}) // Things shows these too
	add(t, admin, "other project", map[string]string{"project_id": fmt.Sprint(other)})
	add(t, admin, "done", map[string]string{"project_id": in, "status": "'done'"})
	add(t, admin, "trashed", map[string]string{"project_id": in, "trashed": "true"})
	add(t, admin, "template", map[string]string{"project_id": in, "repeat_rule": `'{"raw":"x"}'`})

	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_project($1)`, p), "a", "b", "scheduled")
}

func TestListsUseISTDate(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()
	ist, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	// today() must not depend on the session's time zone.
	for _, zone := range []string{"UTC", "Pacific/Kiritimati", "America/Los_Angeles"} {
		conn, err := app.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		before := time.Now().In(ist).Format("2006-01-02")
		if _, err := conn.Exec(ctx, `set time zone '`+zone+`'`); err != nil {
			t.Fatal(err)
		}
		var got time.Time
		err = conn.QueryRow(ctx, `select lifeos_admin.today()`).Scan(&got)
		conn.Exec(ctx, `reset time zone`)
		conn.Release()
		if err != nil {
			t.Fatal(err)
		}
		after := time.Now().In(ist).Format("2006-01-02")
		// Either side of a midnight that passed during the query is right.
		if g := got.Format("2006-01-02"); g != before && g != after {
			t.Errorf("today() in zone %s = %s, want the IST date %s", zone, g, before)
		}
	}
	add(t, admin, "tomorrow", map[string]string{"start_on": "'2026-11-30'"})
	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_today('2026-11-30')`), "tomorrow")
	wantTitles(t, titles(t, app, `select title from lifeos_admin.list_upcoming('2026-11-30')`))
}

func TestTemplatesHidden(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	add(t, admin, "tpl", map[string]string{"repeat_rule": `'{"raw":"x"}'`, "start_on": "lifeos_admin.today()"})
	for _, q := range []string{
		`list_inbox()`, `list_today(lifeos_admin.today())`, `list_upcoming(lifeos_admin.today())`,
		`list_anytime(lifeos_admin.today())`, `list_someday()`, `list_logbook(10, 0)`, `list_trash()`,
	} {
		if got := titles(t, app, `select title from lifeos_admin.`+q); len(got) != 0 {
			t.Errorf("%s shows %v", q, got)
		}
	}
}

func TestViews(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	add(t, admin, "inbox", nil)
	add(t, admin, "today", map[string]string{"list": "'anytime'", "start_on": "lifeos_admin.today()"})
	add(t, admin, "upcoming", map[string]string{"list": "'anytime'", "start_on": "lifeos_admin.today() + 3"})
	add(t, admin, "someday", map[string]string{"list": "'someday'"})
	add(t, admin, "logged", map[string]string{"status": "'done'", "done_at": "now()"})

	for view, want := range map[string]string{
		"v_inbox": "inbox", "v_today": "today", "v_upcoming": "upcoming",
		"v_anytime": "today", "v_someday": "someday", "v_logbook": "logged",
	} {
		wantTitles(t, titles(t, admin, `select title from public.`+view), want)
	}
	var n int
	if err := admin.QueryRow(context.Background(), `select count(*) from pg_class
		where relnamespace = 'public'::regnamespace and relname like 'v\_%' and relkind = 'v'
		and reloptions @> array['security_invoker=true']`).Scan(&n); err != nil || n != 7 {
		t.Errorf("%d views with security_invoker, want 7 (%v)", n, err)
	}
}

func TestNotifyOnChange(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()
	id := add(t, admin, "t", nil)
	var area, project int64
	mustQuery(t, admin, `insert into areas(name) values ('Home') returning id`, &area)

	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `listen lifeos_changes`); err != nil {
		t.Fatal(err)
	}
	// Each step changes one row and must send exactly one notification.
	step := func(table, op string, change func() int64) {
		t.Helper()
		rowID := change()
		wctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		n, err := conn.Conn().WaitForNotification(wctx)
		if err != nil {
			t.Fatalf("%s %s: %v", table, op, err)
		}
		if want := fmt.Sprintf(`{"table" : %q, "id" : %d, "op" : %q}`, table, rowID, op); n.Payload != want {
			t.Errorf("payload %s, want %s", n.Payload, want)
		}
	}
	step("todos", "UPDATE", func() int64 {
		mustExec(t, app, `update todos set title = 'u' where id = $1`, id)
		return id
	})
	step("todos", "INSERT", func() int64 { return add(t, app, "new", nil) })
	step("projects", "INSERT", func() int64 {
		mustQuery(t, admin, `insert into projects(name) values ('Paint') returning id`, &project)
		return project
	})
	step("projects", "UPDATE", func() int64 {
		mustExec(t, admin, `update projects set name = 'Paint 2' where id = $1`, project)
		return project
	})
	step("checklist_items", "INSERT", func() int64 {
		var item int64
		mustQuery(t, app, `insert into checklist_items(todo_id, title, sort_order) values ($1, 'x', 0) returning id`, &item, id)
		return item
	})
	step("areas", "DELETE", func() int64 {
		mustExec(t, admin, `delete from areas where id = $1`, area)
		return area
	})
}

func TestGrantsAreTight(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ctx := context.Background()
	id := add(t, admin, "t", nil)

	_, err := app.Exec(ctx, `delete from todos where id = $1`, id)
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("lifeos_admin delete from todos: %v, want permission denied", err)
	}
	// What the app does need.
	mustExec(t, app, `update todos set title = 'u' where id = $1`, id)
	add(t, app, "by app", nil)
	var item int64
	mustQuery(t, app, `insert into checklist_items(todo_id, title, sort_order) values ($1, 'x', 0) returning id`, &item, id)
	mustExec(t, app, `update checklist_items set done = true where id = $1`, item)
	mustExec(t, app, `delete from checklist_items where id = $1`, item)
	if got := titles(t, app, `select name from areas union all select name from projects`); len(got) != 0 {
		t.Errorf("unexpected rows %v", got)
	}
	// The app never deletes an area or a project (00006 lets it write them).
	for _, q := range []string{`delete from areas`, `delete from projects`} {
		if _, err := app.Exec(ctx, q); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("lifeos_admin %q: %v, want permission denied", q, err)
		}
	}

	// The rights themselves, since a view over a function anon cannot run
	// fails anyway.
	for _, v := range []string{"v_inbox", "v_today", "v_upcoming", "v_anytime", "v_someday", "v_logbook"} {
		for _, role := range []string{"anon", "authenticated"} {
			var has bool
			mustQuery(t, admin, `select has_table_privilege($1, 'public.'||$2, 'select')`, &has, role, v)
			if has {
				t.Errorf("%s can select from %s", role, v)
			}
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
	for _, q := range []string{
		`select * from v_today`, `select * from v_logbook`,
		`select * from checklist_items`, `select nextval('checklist_items_id_seq')`,
		`select * from lifeos_admin.list_inbox()`, `select lifeos_admin.today()`,
	} {
		if _, err := conn.Exec(ctx, q); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("anon %q: %v, want permission denied", q, err)
		}
	}
}

// Claude's SQL connector (role postgres, no superuser, bypasses row security)
// reads the views, so every function in them needs a grant to it.
func TestPostgresRoleReadsViews(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	var super bool
	mustQuery(t, admin, `select rolsuper from pg_roles where rolname = 'postgres'`, &super)

	var has bool
	mustQuery(t, admin, `select has_schema_privilege('postgres', 'lifeos_admin', 'usage')`, &has)
	if !has {
		t.Error("postgres has no usage on schema lifeos_admin")
	}
	for _, f := range []string{"today()", "list_inbox()", "list_today(date)", "list_upcoming(date)", "list_anytime(date)",
		"list_someday()", "list_logbook(int, int)", "list_trash()", "list_area(bigint, date)", "list_project(bigint)"} {
		mustQuery(t, admin, `select has_function_privilege('postgres', $1, 'execute')`, &has, "lifeos_admin."+f)
		if !has {
			t.Errorf("postgres cannot execute %s", f)
		}
	}
	for _, v := range []string{"v_inbox", "v_today", "v_upcoming", "v_anytime", "v_someday", "v_logbook"} {
		mustQuery(t, admin, `select has_table_privilege('postgres', $1, 'select')`, &has, "public."+v)
		if !has {
			t.Errorf("postgres cannot select from %s", v)
		}
	}
	if super {
		t.Log("postgres is a superuser on this server: only the privilege checks above prove anything")
		return
	}
	// On the live server postgres reads the tables through Supabase's default privileges.
	mustExec(t, admin, `grant select on todos, projects, areas to postgres`)
	add(t, admin, "today", map[string]string{"start_on": "lifeos_admin.today()"})
	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `set role postgres`); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(ctx, `reset role`)
	var n int
	if err := conn.QueryRow(ctx, `select count(*) from v_today`).Scan(&n); err != nil || n != 1 {
		t.Errorf("postgres reads %d rows from v_today, err %v; want 1", n, err)
	}
}

func TestListsDownReverses(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 4); err != nil {
		t.Fatal(err)
	}
	if err := migrations.DownTo(ctx, db, 3); err != nil {
		t.Fatal(err)
	}
	count := func(q string) (n int) {
		t.Helper()
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	if n := count(`select count(*) from pg_class where relnamespace = 'public'::regnamespace and relname like 'v\_%'`); n != 0 {
		t.Errorf("%d views left", n)
	}
	if n := count(`select count(*) from pg_proc where pronamespace = 'lifeos_admin'::regnamespace
		and proname not in ('clear_area_when_project', 'clear_notified_on_remind_change')`); n != 0 {
		t.Errorf("%d functions left", n)
	}
	if n := count(`select count(*) from pg_policies where policyname = 'lifeos_admin_all'`); n != 0 {
		t.Errorf("%d policies left", n)
	}
	if n := count(`select count(*) from pg_trigger where tgname = 'notify_change'`); n != 0 {
		t.Errorf("%d notify triggers left", n)
	}
	if n := count(`select count(*) from information_schema.table_privileges where grantee = 'lifeos_admin' and table_schema = 'public'`); n != 0 {
		t.Errorf("%d grants to lifeos_admin left", n)
	}
	if n := count(`select count(*) from pg_proc where pronamespace = 'lifeos_admin'::regnamespace
		and exists (select 1 from aclexplode(proacl) a where a.grantee = 'lifeos_admin'::regrole)`); n != 0 {
		t.Errorf("%d functions still list lifeos_admin in their ACL", n)
	}
	if n := count(`select has_function_privilege('anon', 'lifeos_admin.clear_area_when_project()', 'execute')::int`); n != 1 {
		t.Error("execute on the older functions was not given back to public")
	}
	if err := migrations.UpTo(ctx, db, 4); err != nil {
		t.Errorf("Up again: %v", err)
	}
}

func mustQuery(t *testing.T, db *pgxpool.Pool, q string, dest any, args ...any) {
	t.Helper()
	if err := db.QueryRow(context.Background(), q, args...).Scan(dest); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}
