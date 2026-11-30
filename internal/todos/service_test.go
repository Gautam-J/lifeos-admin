package todos

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

// 00:30 on 30 Nov in IST.
var testNow = time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC)

func newService(t *testing.T) (*Service, *pgxpool.Pool) {
	t.Helper()
	pool := testdb.New(t)
	return NewService(pool, func() time.Time { return testNow }), pool
}

func seed(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(), sql+" returning id", args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func ids(todos []Todo) []int64 {
	out := make([]int64, len(todos))
	for i, t := range todos {
		out[i] = t.ID
	}
	return out
}

func inList(t *testing.T, s *Service, list string, id int64) bool {
	t.Helper()
	got, err := s.List(context.Background(), list, 0)
	if err != nil {
		t.Fatal(err)
	}
	return slices.Contains(ids(got), id)
}

func TestListsUseISTDate(t *testing.T) {
	s, pool := newService(t)
	id := seed(t, pool, `insert into todos (title, list, start_on) values ('x', 'anytime', '2026-11-30')`)
	if !inList(t, s, "today", id) {
		t.Error("start_on 2026-11-30 is not in today at 00:30 IST")
	}
	if inList(t, s, "upcoming", id) {
		t.Error("start_on 2026-11-30 is in upcoming at 00:30 IST")
	}
}

func TestCreateTargets(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	today, err := s.Create(ctx, "pay rent", "", Target{Kind: "today"})
	if err != nil {
		t.Fatal(err)
	}
	inbox, err := s.Create(ctx, "call mum", "", Target{Kind: "inbox"})
	if err != nil {
		t.Fatal(err)
	}
	if today.ID == 0 || today.CreatedAt.IsZero() {
		t.Errorf("stored row not returned: %+v", today)
	}
	if !inList(t, s, "today", today.ID) || inList(t, s, "inbox", today.ID) {
		t.Error("today target is not only in today")
	}
	if !inList(t, s, "inbox", inbox.ID) || inList(t, s, "today", inbox.ID) {
		t.Error("inbox target is not only in inbox")
	}
}

func TestCreateSetsSource(t *testing.T) {
	s, pool := newService(t)
	td, err := s.Create(context.Background(), "x", "", Target{Kind: "inbox"})
	if err != nil {
		t.Fatal(err)
	}
	var src string
	if err := pool.QueryRow(context.Background(), `select source from todos where id = $1`, td.ID).Scan(&src); err != nil {
		t.Fatal(err)
	}
	if src != "lifeos-admin" {
		t.Errorf("source = %q", src)
	}
}

func TestCreateRejectsBlankTitle(t *testing.T) {
	s, pool := newService(t)
	_, err := s.Create(context.Background(), "   ", "", Target{Kind: "inbox"})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	var n int
	if err := pool.QueryRow(context.Background(), `select count(*) from todos`).Scan(&n); err != nil || n != 0 {
		t.Errorf("rows = %d, err = %v", n, err)
	}
}

func TestCreateUnknownProjectIsInvalid(t *testing.T) {
	s, _ := newService(t)
	_, err := s.Create(context.Background(), "x", "", Target{Kind: "project", ID: 999})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}

func TestActMovesBetweenLists(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	td, err := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	if err != nil {
		t.Fatal(err)
	}
	d := "2026-12-01"
	got, err := s.Act(ctx, td.ID, Action{Type: "when", Kind: "date", Date: &d})
	if err != nil {
		t.Fatal(err)
	}
	if got.StartOn == nil || *got.StartOn != d || got.List != "anytime" {
		t.Errorf("got %+v", got)
	}
	if !inList(t, s, "upcoming", td.ID) || inList(t, s, "inbox", td.ID) {
		t.Error("not moved from inbox to upcoming")
	}
}

func TestActPersistsEveryField(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	var area int64
	if err := admin.QueryRow(ctx, `insert into areas (name) values ('Home') returning id`).Scan(&area); err != nil {
		t.Fatal(err)
	}
	td, _ := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	at := "09:30"
	for _, a := range []Action{
		{Type: "notes", Value: ptr("n")},
		{Type: "remind", Time: &at},
		{Type: "deadline", Date: ptr("2026-12-09")},
		{Type: "move", To: "area", ID: area},
		{Type: "complete"},
	} {
		if _, err := s.Act(ctx, td.ID, a); err != nil {
			t.Fatalf("%v: %v", a, err)
		}
	}
	got, _, err := s.Get(ctx, td.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Notes != "n" || got.Status != "done" || got.DoneAt == nil || got.AreaID == nil || *got.AreaID != area ||
		got.DueOn == nil || *got.DueOn != "2026-12-09" || got.RemindAt == nil ||
		!got.RemindAt.Equal(time.Date(2026, 11, 30, 4, 0, 0, 0, time.UTC)) || got.List != "anytime" {
		t.Errorf("got %+v", got)
	}
	if _, err := s.Act(ctx, td.ID, Action{Type: "trash"}); err != nil {
		t.Fatal(err)
	}
	if !inList(t, s, "trash", td.ID) {
		t.Error("not in trash")
	}
}

func TestActNotFound(t *testing.T) {
	s, pool := newService(t)
	if _, err := s.Act(context.Background(), 12345, Action{Type: "complete"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown id: err = %v", err)
	}
	// A template is found (release 2): Act refuses all but title, notes and
	// move (TestActOnTemplate), and Get shows it without a Repeat until its rule exists.
	tpl := seed(t, pool, `insert into todos (title, repeat_rule) values ('tpl', '{"every":"week"}')`)
	if _, err := s.Act(context.Background(), tpl, Action{Type: "complete"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("template: err = %v, want ErrInvalid", err)
	}
	if got, _, err := s.Get(context.Background(), tpl); err != nil || got.Repeat != nil {
		t.Errorf("Get template: %+v, %v", got, err)
	}
}

func TestActInvalidKeepsRow(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	td, _ := s.Create(ctx, "keep", "", Target{Kind: "inbox"})
	if _, err := s.Act(ctx, td.ID, Action{Type: "title", Value: ptr("  ")}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
	got, _, _ := s.Get(ctx, td.ID)
	if got.Title != "keep" {
		t.Errorf("title = %q", got.Title)
	}
}

func TestSidebarCounts(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	var b, a int64
	admin.QueryRow(ctx, `insert into areas (name, icon, icon_color) values ('B area', 'house', 'aqua') returning id`).Scan(&b)
	admin.QueryRow(ctx, `insert into areas (name) values ('A area') returning id`).Scan(&a)
	for _, sql := range []string{
		`insert into projects (name, area_id, status) values ('p-active', ` + itoa(a) + `, 'active')`,
		`insert into projects (name, area_id, status) values ('p-done', ` + itoa(a) + `, 'done')`,
		`insert into projects (name, status) values ('loose', 'active')`,
		`insert into projects (name, status) values ('loose-canceled', 'canceled')`,
	} {
		if _, err := admin.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	for _, sql := range []string{
		`insert into todos (title) values ('i1'), ('i2')`,
		`insert into todos (title, list, start_on) values ('t1', 'anytime', '2026-11-30')`,
		`insert into todos (title, list, start_on) values ('later', 'anytime', '2026-12-30')`,
	} {
		if _, err := app.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	sb, err := s.Sidebar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sb.Inbox != 2 || sb.Today != 1 {
		t.Errorf("inbox %d today %d", sb.Inbox, sb.Today)
	}
	if len(sb.Areas) != 2 || sb.Areas[0].Name != "A area" || sb.Areas[1].Name != "B area" || deref(sb.Areas[1].Icon) != "house" || deref(sb.Areas[1].IconColor) != "aqua" || sb.Areas[0].Icon != nil {
		t.Fatalf("areas = %+v", sb.Areas)
	}
	if p := sb.Areas[0].Projects; len(p) != 1 || p[0].Name != "p-active" || p[0].AreaID == nil || *p[0].AreaID != a {
		t.Errorf("area projects = %+v", p)
	}
	if len(sb.Areas[1].Projects) != 0 {
		t.Errorf("B projects = %+v", sb.Areas[1].Projects)
	}
	if len(sb.Loose) != 1 || sb.Loose[0].Name != "loose" {
		t.Errorf("loose = %+v", sb.Loose)
	}
}

// Rows of a done or canceled project still name it (Logbook, Search).
func TestSidebarOtherProjects(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	var a int64
	admin.QueryRow(ctx, `insert into areas (name) values ('Home') returning id`).Scan(&a)
	for _, sql := range []string{
		`insert into projects (name, area_id, status) values ('active', ` + itoa(a) + `, 'active')`,
		`insert into projects (name, area_id, status) values ('done', ` + itoa(a) + `, 'done')`,
		`insert into projects (name, status) values ('canceled', 'canceled')`,
	} {
		if _, err := admin.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	sb, err := s.Sidebar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range sb.Others {
		names = append(names, p.Name+"/"+p.Status)
	}
	if !slices.Equal(names, []string{"canceled/canceled", "done/done"}) {
		t.Errorf("others = %v", names)
	}
	if len(sb.Areas) != 1 || len(sb.Areas[0].Projects) != 1 || sb.Areas[0].Projects[0].Name != "active" || len(sb.Loose) != 0 {
		t.Errorf("areas = %+v, loose = %+v", sb.Areas, sb.Loose)
	}
}

func TestAreaAndProjectPages(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	var a, p int64
	admin.QueryRow(ctx, `insert into areas (name) values ('Home') returning id`).Scan(&a)
	admin.QueryRow(ctx, `insert into projects (name, area_id, status) values ('Paint', $1, 'active') returning id`, a).Scan(&p)
	own := seed(t, app, `insert into todos (title, list, area_id) values ('own', 'anytime', $1)`, a)
	inProj := seed(t, app, `insert into todos (title, list, project_id, start_on) values ('proj', 'anytime', $1, '2026-12-25')`, p)

	ap, err := s.Area(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if ap.Area.Name != "Home" || !slices.Equal(ids(ap.Todos), []int64{own}) ||
		len(ap.Projects) != 1 || ap.Projects[0].Project.ID != p || !slices.Equal(ids(ap.Projects[0].Todos), []int64{inProj}) {
		t.Errorf("area page = %+v", ap)
	}
	seed(t, app, `insert into todos (title, list, project_id, repeat_rule) values ('tpl', 'anytime', $1, '{}')`, p)
	seed(t, app, `insert into todos (title, list, project_id, repeat_rule, trashed) values ('gone', 'anytime', $1, '{}', true)`, p)
	pp, err := s.Project(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if pp.Project.Name != "Paint" || !slices.Equal(ids(pp.Todos), []int64{inProj}) || pp.Repeating != 1 {
		t.Errorf("project page = %+v", pp)
	}
	if _, err := s.Area(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("area err = %v", err)
	}
	if _, err := s.Project(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("project err = %v", err)
	}
}

func TestListLogbookPagesOf100(t *testing.T) {
	s, pool := newService(t)
	if _, err := pool.Exec(context.Background(), `insert into todos (title, status, done_at)
		select 'd' || i, 'done', now() - i * interval '1 minute' from generate_series(1, 101) i`); err != nil {
		t.Fatal(err)
	}
	first, _ := s.List(context.Background(), "logbook", 0)
	rest, _ := s.List(context.Background(), "logbook", 100)
	if len(first) != 100 || len(rest) != 1 {
		t.Errorf("pages %d, %d", len(first), len(rest))
	}
	if _, err := s.List(context.Background(), "nope", 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("unknown list: err = %v", err)
	}
}

func TestChecklistCRUD(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	td, _ := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	one, err := s.AddChecklistItem(ctx, td.ID, "one")
	if err != nil {
		t.Fatal(err)
	}
	two, err := s.AddChecklistItem(ctx, td.ID, "two")
	if err != nil {
		t.Fatal(err)
	}
	if two.SortOrder <= one.SortOrder || one.TodoID != td.ID {
		t.Errorf("one %+v two %+v", one, two)
	}
	done := true
	if got, err := s.SetChecklistItem(ctx, one.ID, nil, &done); err != nil || !got.Done {
		t.Fatalf("tick: %+v %v", got, err)
	}
	name := "deux"
	if got, err := s.SetChecklistItem(ctx, two.ID, &name, nil); err != nil || got.Title != "deux" || got.Done {
		t.Fatalf("rename: %+v %v", got, err)
	}
	blank := " "
	if _, err := s.SetChecklistItem(ctx, two.ID, &blank, nil); !errors.Is(err, ErrInvalid) {
		t.Errorf("blank rename: %v", err)
	}
	if err := s.DeleteChecklistItem(ctx, one.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteChecklistItem(ctx, one.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete: %v", err)
	}
	if _, err := s.SetChecklistItem(ctx, one.ID, nil, &done); !errors.Is(err, ErrNotFound) {
		t.Errorf("set deleted: %v", err)
	}
	if _, err := s.AddChecklistItem(ctx, 999, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("add to unknown: %v", err)
	}
	_, items, err := s.Get(ctx, td.ID)
	if err != nil || len(items) != 1 || items[0].Title != "deux" {
		t.Fatalf("items = %+v, %v", items, err)
	}
	inbox, _ := s.List(ctx, "inbox", 0)
	if len(inbox) != 1 || inbox[0].ChecklistTotal != 1 {
		t.Errorf("inbox = %+v", inbox)
	}
}

func TestSearchFindsNotes(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	hit := seed(t, pool, `insert into todos (title, notes) values ('cook', 'honey + salt')`)
	title := seed(t, pool, `insert into todos (title) values ('Buy SALTED nuts')`)
	pct := seed(t, pool, `insert into todos (title) values ('save 100% of it')`)
	done := seed(t, pool, `insert into todos (title, notes, status) values ('old', 'salt', 'done')`)
	canceled := seed(t, pool, `insert into todos (title, notes, status) values ('no', 'salt', 'canceled')`)
	seed(t, pool, `insert into todos (title, notes, trashed) values ('gone', 'salt', true)`)
	seed(t, pool, `insert into todos (title, notes, repeat_rule) values ('tpl', 'salt', '{"every":"week"}')`)
	seed(t, pool, `insert into todos (title) values ('other')`)

	got, err := s.Search(ctx, "salt")
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{title, hit, done, canceled} // open, done, canceled; "SALTED" matches the ilike
	if !slices.Equal(ids(got), want) {
		t.Errorf("salt: got %v want %v", ids(got), want)
	}
	if got, _ := s.Search(ctx, "100%"); !slices.Equal(ids(got), []int64{pct}) {
		t.Errorf("100%%: got %v", ids(got))
	}
	if got, _ := s.Search(ctx, "_ther"); len(got) != 0 {
		t.Errorf("_ is a wildcard: %v", ids(got))
	}
	if got, err := s.Search(ctx, "  "); err != nil || len(got) != 0 {
		t.Errorf("blank: %v %v", got, err)
	}
}

func TestSearchOrdersOpenDoneCanceled(t *testing.T) {
	s, pool := newService(t)
	a := seed(t, pool, `insert into todos (title, created_at) values ('milk a', '2026-11-01')`)
	b := seed(t, pool, `insert into todos (title, created_at) values ('milk b', '2026-11-02')`)
	c := seed(t, pool, `insert into todos (title, status, done_at) values ('milk c', 'done', '2026-11-03')`)
	d := seed(t, pool, `insert into todos (title, status, done_at) values ('milk d', 'done', '2026-11-05')`)
	e := seed(t, pool, `insert into todos (title, status, done_at) values ('milk e', 'canceled', '2026-11-04')`)
	seed(t, pool, `insert into todos (title, trashed) values ('milk gone', true)`)
	seed(t, pool, `insert into todos (title, repeat_rule) values ('milk tpl', '{"every":"week"}')`)

	got, err := s.Search(context.Background(), "milk")
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{b, a, d, c, e}; !slices.Equal(ids(got), want) {
		t.Errorf("got %v want %v", ids(got), want)
	}
}

func TestSearchLimitFillsWithOpenFirst(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `insert into todos (title) select 'milk ' || i from generate_series(1, 50) i`); err != nil {
		t.Fatal(err)
	}
	// Newest of all, yet it must lose to the 50 open ones.
	seed(t, pool, `insert into todos (title, status, done_at, created_at) values ('milk done', 'done', now(), now() + interval '1 day')`)

	got, err := s.Search(ctx, "milk")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 50 {
		t.Fatalf("got %d rows", len(got))
	}
	for _, td := range got {
		if td.Status != "open" {
			t.Fatalf("to-do %d is %s, want open", td.ID, td.Status)
		}
	}
}

func TestInstantsAreUTCOnNonUTCHost(t *testing.T) {
	old := time.Local
	time.Local = time.FixedZone("X", 5*3600+1800)
	t.Cleanup(func() { time.Local = old })
	s, _ := newService(t)
	ctx := context.Background()
	td, _ := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	at := "09:30"
	for _, a := range []Action{{Type: "remind", Time: &at}, {Type: "complete"}} {
		if _, err := s.Act(ctx, td.ID, a); err != nil {
			t.Fatal(err)
		}
	}
	got, _, err := s.Get(ctx, td.ID)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(got)
	var m map[string]any
	json.Unmarshal(b, &m)
	for _, k := range []string{"remind_at", "done_at", "created_at"} {
		if v, _ := m[k].(string); !strings.HasSuffix(v, "Z") {
			t.Errorf("%s = %v, want UTC", k, m[k])
		}
	}
	acted, err := s.Act(ctx, td.ID, Action{Type: "notes", Value: ptr("n")})
	if err != nil {
		t.Fatal(err)
	}
	if acted.CreatedAt.Location() != time.UTC {
		t.Errorf("Act created_at zone = %v", acted.CreatedAt.Location())
	}
}

func TestListLogbookRejectsNegativeOffset(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.List(context.Background(), "logbook", -1); !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
}

func TestListKeepsFunctionOrder(t *testing.T) {
	s, pool := newService(t)
	c := seed(t, pool, `insert into todos (title, sort_order) values ('c', 3)`)
	a := seed(t, pool, `insert into todos (title, sort_order) values ('a', 1)`)
	b := seed(t, pool, `insert into todos (title, sort_order) values ('b', 2)`)
	got, _ := s.List(context.Background(), "inbox", 0)
	if !slices.Equal(ids(got), []int64{a, b, c}) {
		t.Errorf("order = %v", ids(got))
	}
}

func TestActReturnsStoredRow(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	var area, project int64
	admin.QueryRow(ctx, `insert into areas (name) values ('Home') returning id`).Scan(&area)
	admin.QueryRow(ctx, `insert into projects (name, area_id, status) values ('P', $1, 'active') returning id`, area).Scan(&project)
	td, _ := s.Create(ctx, "x", "", Target{Kind: "area", ID: area})
	got, err := s.Act(ctx, td.ID, Action{Type: "move", To: "project", ID: project})
	if err != nil {
		t.Fatal(err)
	}
	stored, _, _ := s.Get(ctx, td.ID)
	if got.AreaID != nil || got.ProjectID == nil || !reflect.DeepEqual(got, stored) {
		t.Errorf("got %+v, stored %+v", got, stored)
	}
}

func TestActUnknownLinkIsInvalid(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	td, _ := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	for _, to := range []string{"area", "project"} {
		if _, err := s.Act(ctx, td.ID, Action{Type: "move", To: to, ID: 999}); !errors.Is(err, ErrInvalid) {
			t.Errorf("move to unknown %s: err = %v", to, err)
		}
	}
	got, _, _ := s.Get(ctx, td.ID)
	if got.List != "inbox" || got.AreaID != nil || got.ProjectID != nil {
		t.Errorf("row changed: %+v", got)
	}
}

func TestAreaPageProjectsIsNotNull(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	var a int64
	admin.QueryRow(context.Background(), `insert into areas (name, icon, icon_color) values ('Home', 'house', 'aqua') returning id`).Scan(&a) // a null icon is not an array
	page, err := s.Area(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(page)
	if strings.Contains(string(b), "null") {
		t.Errorf("json has null: %s", b)
	}
}

func TestChecklistTickKeepsDoneAt(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	td, _ := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	item, _ := s.AddChecklistItem(ctx, td.ID, "one")
	done := true
	if _, err := s.SetChecklistItem(ctx, item.ID, nil, &done); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `update checklist_items set done_at = '2020-01-01Z' where id = $1`, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetChecklistItem(ctx, item.ID, nil, &done); err != nil {
		t.Fatal(err)
	}
	var at time.Time
	pool.QueryRow(ctx, `select done_at from checklist_items where id = $1`, item.ID).Scan(&at)
	if at.Year() != 2020 {
		t.Errorf("done_at = %v, want kept", at)
	}
	undone := false
	if _, err := s.SetChecklistItem(ctx, item.ID, nil, &undone); err != nil {
		t.Fatal(err)
	}
	var n int
	pool.QueryRow(ctx, `select count(*) from checklist_items where id = $1 and done_at is null`, item.ID).Scan(&n)
	if n != 1 {
		t.Error("done_at not cleared on untick")
	}
}

func ptr[T any](v T) *T { return &v }

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// A new to-do goes on top of its list, above the rows already there (the
// trigger of 00005 gives it a position below every other).
func TestCreateGoesOnTop(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	old1 := seed(t, pool, `insert into todos (title, sort_order) values ('old 1', 1)`)
	old2 := seed(t, pool, `insert into todos (title, sort_order) values ('old 2', 2)`)
	a, err := s.Create(ctx, "A", "", Target{Kind: "inbox"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Create(ctx, "B", "", Target{Kind: "inbox"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.List(ctx, "inbox", 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{b.ID, a.ID, old1, old2}; !slices.Equal(ids(got), want) {
		t.Errorf("inbox = %v, want %v", ids(got), want)
	}
}

func TestCreateInTodayGoesOnTop(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	old := seed(t, pool, `insert into todos (title, list, start_on, sort_order) values ('old', 'anytime', '2026-11-30', 1)`)
	ordered := seed(t, pool, `insert into todos (title, list, start_on, sort_order, today_order) values ('ordered', 'anytime', '2026-11-30', 0, 1)`)
	a, err := s.Create(ctx, "A", "", Target{Kind: "today"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.List(ctx, "today", 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{a.ID, old, ordered}; !slices.Equal(ids(got), want) {
		t.Errorf("today = %v, want %v", ids(got), want)
	}
}

func TestActWhenClearsTodayOrder(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	id := seed(t, pool, `insert into todos (title, list, start_on, today_order) values ('x', 'anytime', '2026-11-30', 4)`)
	order := func() (o *float64) {
		t.Helper()
		if err := pool.QueryRow(ctx, `select today_order from todos where id = $1`, id).Scan(&o); err != nil {
			t.Fatal(err)
		}
		return o
	}
	if _, err := s.Act(ctx, id, Action{Type: "title", Value: ptr("y")}); err != nil {
		t.Fatal(err)
	}
	if o := order(); o == nil || *o != 4 {
		t.Errorf("today_order after a title change = %v, want 4", o)
	}
	if _, err := s.Act(ctx, id, Action{Type: "when", Kind: "date", Date: ptr("2026-12-05")}); err != nil {
		t.Fatal(err)
	}
	if o := order(); o != nil {
		t.Errorf("today_order after a new day = %v, want null", *o)
	}
}

func TestSidebarFollowsSortOrder(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	var a, z int64
	admin.QueryRow(ctx, `insert into areas (name, sort_order) values ('A area', 2) returning id`).Scan(&a)
	admin.QueryRow(ctx, `insert into areas (name, sort_order) values ('Z area', 1) returning id`).Scan(&z)
	for _, sql := range []string{
		`insert into projects (name, area_id, status, sort_order) values ('p-a', ` + itoa(z) + `, 'active', 2)`,
		`insert into projects (name, area_id, status, sort_order) values ('p-b', ` + itoa(z) + `, 'active', 1)`,
		`insert into projects (name, status, sort_order) values ('loose-a', 'active', 2)`,
		`insert into projects (name, status, sort_order) values ('loose-b', 'active', 1)`,
		`insert into projects (name, status, sort_order) values ('other-a', 'done', 2)`,
		`insert into projects (name, status, sort_order) values ('other-b', 'done', 1)`,
	} {
		if _, err := admin.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	sb, err := s.Sidebar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names := func(ps []Project) (out []string) {
		for _, p := range ps {
			out = append(out, p.Name)
		}
		return out
	}
	if len(sb.Areas) != 2 || sb.Areas[0].Name != "Z area" || sb.Areas[1].Name != "A area" {
		t.Fatalf("areas = %+v, want Z area then A area", sb.Areas)
	}
	if got := names(sb.Areas[0].Projects); !slices.Equal(got, []string{"p-b", "p-a"}) {
		t.Errorf("area projects = %v", got)
	}
	if got := names(sb.Loose); !slices.Equal(got, []string{"loose-b", "loose-a"}) {
		t.Errorf("loose = %v", got)
	}
	if got := names(sb.Others); !slices.Equal(got, []string{"other-b", "other-a"}) {
		t.Errorf("others = %v", got)
	}
}
