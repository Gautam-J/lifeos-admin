package todos

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func names(ps []Project) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return out
}

func sidebar(t *testing.T, s *Service) Sidebar {
	t.Helper()
	sb, err := s.Sidebar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return sb
}

func areaNames(sb Sidebar) []string {
	out := []string{}
	for _, a := range sb.Areas {
		out = append(out, a.Name)
	}
	return out
}

func TestCreateAreaAtEnd(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	seed(t, pool, `insert into areas (name, sort_order) values ('Zed', 1), ('Alpha', 2)`)
	a, err := s.CreateArea(ctx, "  🌱 Garden \n")
	if err != nil {
		t.Fatal(err)
	}
	if a.Name != "🌱 Garden" || a.ID == 0 || a.Projects == nil {
		t.Errorf("area = %+v", a)
	}
	if got := areaNames(sidebar(t, s)); !slices.Equal(got, []string{"Zed", "Alpha", "🌱 Garden"}) {
		t.Errorf("areas = %v", got)
	}
	var source string
	pool.QueryRow(ctx, `select source from areas where id = $1`, a.ID).Scan(&source)
	if source != "lifeos-admin" {
		t.Errorf("source = %q", source)
	}
}

func TestCreateProjectInAreaAtEnd(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	seed(t, pool, `insert into projects (name, area_id, status, sort_order) values ('Zed', $1, 'active', 1), ('Alpha', $1, 'active', 2)`, a)
	p, err := s.CreateProject(ctx, "Fence", &a)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Fence" || p.Status != "active" || p.AreaID == nil || *p.AreaID != a {
		t.Errorf("project = %+v", p)
	}
	if got := names(sidebar(t, s).Areas[0].Projects); !slices.Equal(got, []string{"Zed", "Alpha", "Fence"}) {
		t.Errorf("projects = %v", got)
	}
	var started, source string
	pool.QueryRow(ctx, `select started_on::text, source from projects where id = $1`, p.ID).Scan(&started, &source)
	if started != "2026-11-30" || source != "lifeos-admin" {
		t.Errorf("started_on %q source %q, want 2026-11-30 (IST) and lifeos-admin", started, source)
	}
	if _, err := s.CreateProject(ctx, "x", ptr(int64(999))); !errors.Is(err, ErrInvalid) {
		t.Errorf("unknown area: %v, want ErrInvalid", err)
	}
}

func TestCreateProjectWithoutArea(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.CreateProject(context.Background(), "Loose", nil); err != nil {
		t.Fatal(err)
	}
	if got := names(sidebar(t, s).Loose); !slices.Equal(got, []string{"Loose"}) {
		t.Errorf("loose = %v", got)
	}
}

func TestRenameBlankInvalid(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	p := seed(t, pool, `insert into projects (name, status) values ('Paint', 'active')`)
	if _, err := s.CreateArea(ctx, " "); !errors.Is(err, ErrInvalid) {
		t.Errorf("create blank area: %v", err)
	}
	if _, err := s.ActArea(ctx, a, PlaceAction{Type: "rename", Value: ptr("\t")}); !errors.Is(err, ErrInvalid) {
		t.Errorf("rename area blank: %v", err)
	}
	if _, err := s.ActProject(ctx, p, PlaceAction{Type: "rename"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("rename project without value: %v", err)
	}
	got, err := s.ActArea(ctx, a, PlaceAction{Type: "rename", Value: ptr(" 🏡 House ")})
	if err != nil || got.Name != "🏡 House" {
		t.Errorf("rename area = %+v, %v", got, err)
	}
	gp, err := s.ActProject(ctx, p, PlaceAction{Type: "rename", Value: ptr("Paint walls")})
	if err != nil || gp.Name != "Paint walls" {
		t.Errorf("rename project = %+v, %v", gp, err)
	}
	if _, err := s.ActArea(ctx, a, PlaceAction{Type: "nope"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("unknown action: %v", err)
	}
	if _, err := s.ActArea(ctx, 999, PlaceAction{Type: "rename", Value: ptr("x")}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown area: %v", err)
	}
}

func TestTrashAreaNotEmpty(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	p := seed(t, pool, `insert into projects (name, area_id, status) values ('p1', $1, 'active'), ('p2', $1, 'active')`, a)
	seed(t, pool, `insert into todos (title, area_id) values ('own', $1), ('own2', $1)`, a)
	seed(t, pool, `insert into todos (title, project_id) values ('in p', $1)`, p)
	seed(t, pool, `insert into todos (title, area_id, status) values ('done', $1, 'done')`, a)
	seed(t, pool, `insert into todos (title, area_id, trashed) values ('trashed', $1, true)`, a)

	_, err := s.ActArea(ctx, a, PlaceAction{Type: "trash"})
	if !errors.Is(err, ErrNotEmpty) || !strings.Contains(err.Error(), "2 active projects and 3 open to-dos") {
		t.Fatalf("trash = %v, want ErrNotEmpty naming 2 active projects and 3 open to-dos", err)
	}
	if got := areaNames(sidebar(t, s)); !slices.Equal(got, []string{"Home"}) {
		t.Errorf("areas = %v", got)
	}
}

func TestTrashEmptyArea(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Old')`)
	seed(t, pool, `insert into areas (name) values ('Keep')`)
	seed(t, pool, `insert into projects (name, area_id, status) values ('finished', $1, 'done')`, a)
	seed(t, pool, `insert into todos (title, area_id, status) values ('done', $1, 'done')`, a)

	got, err := s.ActArea(ctx, a, PlaceAction{Type: "trash"})
	if err != nil || got.ID != a {
		t.Fatalf("trash = %+v, %v", got, err)
	}
	sb := sidebar(t, s)
	if got := areaNames(sb); !slices.Equal(got, []string{"Keep"}) { // the Move sheet lists the sidebar's areas
		t.Errorf("areas = %v", got)
	}
	if got := names(sb.Others); !slices.Equal(got, []string{"finished"}) {
		t.Errorf("other projects = %v", got)
	}
	if _, err := s.Area(ctx, a); !errors.Is(err, ErrNotFound) {
		t.Errorf("area page of a trashed area: %v", err)
	}
	if _, err := s.ActArea(ctx, a, PlaceAction{Type: "trash"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("trash again: %v", err)
	}
}

func TestTrashProjectWithOpenTodoRefused(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	p := seed(t, pool, `insert into projects (name, status) values ('p', 'active')`)
	seed(t, pool, `insert into todos (title, project_id) values ('open', $1)`, p)
	_, err := s.ActProject(ctx, p, PlaceAction{Type: "trash"})
	if !errors.Is(err, ErrNotEmpty) || !strings.Contains(err.Error(), "1 open to-do") {
		t.Fatalf("trash = %v, want ErrNotEmpty naming 1 open to-do", err)
	}
	if got := names(sidebar(t, s).Loose); !slices.Equal(got, []string{"p"}) {
		t.Errorf("loose = %v", got)
	}
	empty := seed(t, pool, `insert into projects (name, status) values ('empty', 'active')`)
	if _, err := s.ActProject(ctx, empty, PlaceAction{Type: "trash"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Project(ctx, empty); !errors.Is(err, ErrNotFound) {
		t.Errorf("page of a trashed project: %v", err)
	}
}

func TestCompleteProject(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	p := seed(t, pool, `insert into projects (name, area_id, status) values ('Fence', $1, 'active')`, a)
	open := seed(t, pool, `insert into todos (title, project_id) values ('open', $1)`, p)
	tmpl := seed(t, pool, `insert into todos (title, project_id, repeat_rule) values ('tmpl', $1, '{}')`, p)
	canceled := seed(t, pool, `insert into todos (title, project_id, status) values ('canceled', $1, 'canceled')`, p)

	got, err := s.ActProject(ctx, p, PlaceAction{Type: "complete"})
	if err != nil || got.Status != "done" {
		t.Fatalf("complete = %+v, %v", got, err)
	}
	var completed string
	pool.QueryRow(ctx, `select completed_on::text from projects where id = $1`, p).Scan(&completed)
	if completed != "2026-11-30" {
		t.Errorf("completed_on = %q, want 2026-11-30 (IST)", completed)
	}
	for id, want := range map[int64]string{open: "done", tmpl: "done", canceled: "canceled"} {
		var status string
		var doneAt *string
		pool.QueryRow(ctx, `select status, done_at::text from todos where id = $1`, id).Scan(&status, &doneAt)
		if status != want || doneAt == nil && want == "done" {
			t.Errorf("to-do %d: %s done_at %v, want %s", id, status, doneAt, want)
		}
	}
	sb := sidebar(t, s)
	if len(sb.Areas[0].Projects) != 0 || !slices.Equal(names(sb.Others), []string{"Fence"}) {
		t.Errorf("area projects %v, others %v", names(sb.Areas[0].Projects), names(sb.Others))
	}
}

func TestMoveProjectToNoArea(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	b := seed(t, pool, `insert into areas (name) values ('Work')`)
	p := seed(t, pool, `insert into projects (name, area_id, status) values ('p', $1, 'active')`, a)
	seed(t, pool, `insert into projects (name, area_id, status, sort_order) values ('first', $1, 'active', 5)`, b)

	got, err := s.ActProject(ctx, p, PlaceAction{Type: "move", AreaID: &b, HasArea: true})
	if err != nil || got.AreaID == nil || *got.AreaID != b {
		t.Fatalf("move to Work = %+v, %v", got, err)
	}
	if got := names(sidebar(t, s).Areas[1].Projects); !slices.Equal(got, []string{"first", "p"}) {
		t.Errorf("Work = %v, want p at the end", got)
	}
	got, err = s.ActProject(ctx, p, PlaceAction{Type: "move", HasArea: true})
	if err != nil || got.AreaID != nil {
		t.Fatalf("move to no area = %+v, %v", got, err)
	}
	if got := names(sidebar(t, s).Loose); !slices.Equal(got, []string{"p"}) {
		t.Errorf("loose = %v", got)
	}
	if _, err := s.ActProject(ctx, p, PlaceAction{Type: "move", AreaID: ptr(int64(999)), HasArea: true}); !errors.Is(err, ErrInvalid) {
		t.Errorf("move to unknown area: %v", err)
	}
}

func TestCompleteOnlyActiveProject(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	for _, status := range []string{"done", "canceled"} {
		p := seed(t, pool, `insert into projects (name, status, completed_on) values ('p', $1, '2026-01-02')`, status)
		if _, err := s.ActProject(ctx, p, PlaceAction{Type: "complete"}); !errors.Is(err, ErrInvalid) {
			t.Errorf("complete a %s project: %v, want ErrInvalid", status, err)
		}
		var got, completed string
		pool.QueryRow(ctx, `select status, completed_on::text from projects where id = $1`, p).Scan(&got, &completed)
		if got != status || completed != "2026-01-02" {
			t.Errorf("%s project became %s, completed_on %s", status, got, completed)
		}
	}
}

func TestCompleteLeavesTrashedTodos(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	p := seed(t, pool, `insert into projects (name, status) values ('p', 'active')`)
	trashed := seed(t, pool, `insert into todos (title, project_id, trashed) values ('in trash', $1, true)`, p)
	if _, err := s.ActProject(ctx, p, PlaceAction{Type: "complete"}); err != nil {
		t.Fatal(err)
	}
	var status string
	pool.QueryRow(ctx, `select status from todos where id = $1`, trashed).Scan(&status)
	if status != "open" {
		t.Errorf("trashed to-do is %s, want open", status)
	}
}

func TestMoveNeedsAreaID(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	p := seed(t, pool, `insert into projects (name, area_id, status, sort_order) values ('p', $1, 'active', 1)`, a)
	seed(t, pool, `insert into projects (name, area_id, status, sort_order) values ('q', $1, 'active', 2)`, a)

	var pa PlaceAction
	if err := json.Unmarshal([]byte(`{"type":"move"}`), &pa); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ActProject(ctx, p, pa); !errors.Is(err, ErrInvalid) {
		t.Errorf("move without area_id: %v, want ErrInvalid", err)
	}
	// Its own area: nothing moves.
	if err := json.Unmarshal([]byte(`{"type":"move","area_id":`+itoa(a)+`}`), &pa); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ActProject(ctx, p, pa); err != nil {
		t.Fatal(err)
	}
	if got := names(sidebar(t, s).Areas[0].Projects); !slices.Equal(got, []string{"p", "q"}) {
		t.Errorf("Home = %v, want p still first", got)
	}
	if err := json.Unmarshal([]byte(`{"type":"move","area_id":null}`), &pa); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ActProject(ctx, p, pa); err != nil || got.AreaID != nil {
		t.Errorf("move with area_id null = %+v, %v; want no area", got, err)
	}
	if err := json.Unmarshal([]byte(`{"type":"move","nope":1}`), &pa); err == nil {
		t.Error("an unknown field is accepted")
	}
}

// The area and project pages do not list repeat templates: the refusal
// names them apart, or it would name to-dos the page does not show.
func TestTrashNamesRepeatingTodos(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	p := seed(t, pool, `insert into projects (name, status) values ('p', 'active')`)
	for _, target := range []Target{{Kind: "project", ID: p}, {Kind: "area", ID: a}} {
		td, err := s.Create(ctx, "bins", "", target)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.SetRepeat(ctx, td.ID, RepeatInput{Rule: weeklySunday, NextOn: "2026-12-01"}); err != nil {
			t.Fatal(err)
		}
	}
	_, err := s.ActProject(ctx, p, PlaceAction{Type: "trash"})
	if !errors.Is(err, ErrNotEmpty) || !strings.HasSuffix(err.Error(), ": 1 repeating to-do") {
		t.Errorf("trash project = %v, want ErrNotEmpty naming 1 repeating to-do", err)
	}
	seed(t, pool, `insert into todos (title, area_id) values ('open', $1)`, a)
	_, err = s.ActArea(ctx, a, PlaceAction{Type: "trash"})
	if !errors.Is(err, ErrNotEmpty) || !strings.HasSuffix(err.Error(), ": 1 open to-do and 1 repeating to-do") {
		t.Errorf("trash area = %v, want ErrNotEmpty naming 1 open to-do and 1 repeating to-do", err)
	}
}

func TestIconAction(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	p := seed(t, pool, `insert into projects (name, area_id, status) values ('Fix', $1, 'active')`, a)
	look := func(got *string) string { return deref(got) }
	area := func(act PlaceAction) Area {
		t.Helper()
		got, err := s.ActArea(ctx, a, act)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	project := func(act PlaceAction) Project {
		t.Helper()
		got, err := s.ActProject(ctx, p, act)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	if got := area(PlaceAction{Type: "icon", Icon: ptr("house"), Color: ptr("green")}); look(got.Icon) != "house" || look(got.IconColor) != "green" {
		t.Errorf("area = %v/%v, want house/green", look(got.Icon), look(got.IconColor))
	}
	// No colour keeps the one it has.
	if got := area(PlaceAction{Type: "icon", Icon: ptr("tent")}); look(got.Icon) != "tent" || look(got.IconColor) != "green" {
		t.Errorf("area = %v/%v, want tent/green", look(got.Icon), look(got.IconColor))
	}
	if got := area(PlaceAction{Type: "icon"}); got.Icon != nil || got.IconColor != nil {
		t.Errorf("cleared area = %v/%v, want null/null", got.Icon, got.IconColor)
	}
	// No colour and none to keep: aqua for an area, blue for a project.
	if got := area(PlaceAction{Type: "icon", Icon: ptr("house")}); look(got.IconColor) != "aqua" {
		t.Errorf("area colour = %v, want aqua", got.IconColor)
	}
	if got := project(PlaceAction{Type: "icon", Icon: ptr("house")}); look(got.Icon) != "house" || look(got.IconColor) != "blue" {
		t.Errorf("project = %v/%v, want house/blue", look(got.Icon), look(got.IconColor))
	}
	if got := project(PlaceAction{Type: "icon", Icon: ptr("book"), Color: ptr("red")}); look(got.Icon) != "book" || look(got.IconColor) != "red" || got.Status != "active" {
		t.Errorf("project = %+v, want book/red", got)
	}
	if got := project(PlaceAction{Type: "icon", Color: ptr("red")}); got.Icon != nil || got.IconColor != nil {
		t.Errorf("cleared project = %v/%v, want null/null", got.Icon, got.IconColor)
	}
	// What the sidebar shows.
	area(PlaceAction{Type: "icon", Icon: ptr("house"), Color: ptr("aqua")})
	project(PlaceAction{Type: "icon", Icon: ptr("book"), Color: ptr("red")})
	if sb := sidebar(t, s); look(sb.Areas[0].Icon) != "house" || look(sb.Areas[0].Projects[0].IconColor) != "red" {
		t.Errorf("sidebar = %+v", sb.Areas)
	}
}

func TestIconActionInvalid(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	a := seed(t, pool, `insert into areas (name) values ('Home')`)
	p := seed(t, pool, `insert into projects (name, area_id, status) values ('Fix', $1, 'active')`, a)
	for _, act := range []PlaceAction{
		{Type: "icon", Icon: ptr("house"), Color: ptr("pink")},
		{Type: "icon", Color: ptr("pink")},
		{Type: "icon", Icon: ptr("Bad Name")},
		{Type: "icon", Icon: ptr("")},
		{Type: "icon", Icon: ptr(strings.Repeat("a", 41))},
	} {
		if _, err := s.ActArea(ctx, a, act); !errors.Is(err, ErrInvalid) {
			t.Errorf("area %+v: %v, want ErrInvalid", act, err)
		}
		if _, err := s.ActProject(ctx, p, act); !errors.Is(err, ErrInvalid) {
			t.Errorf("project %+v: %v, want ErrInvalid", act, err)
		}
	}
	if got := sidebar(t, s).Areas[0]; got.Icon != nil {
		t.Errorf("icon after refusals = %v, want null", got.Icon)
	}
	if _, err := s.ActArea(ctx, 9999, PlaceAction{Type: "icon", Icon: ptr("house")}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown area: %v, want ErrNotFound", err)
	}
}
