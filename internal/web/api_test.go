package web_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/habits"
	"github.com/Gautam-J/lifeos-admin/internal/testaccess"
	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/internal/todos"
	"github.com/Gautam-J/lifeos-admin/internal/web"
)

// 00:30 on 30 Nov in IST.
var apiNow = time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC)

type apiEnv struct {
	h     http.Handler
	token string
	admin *pgxpool.Pool
	app   *pgxpool.Pool
}

func newAPI(t *testing.T) *apiEnv {
	t.Helper()
	admin, app := testdb.NewAdmin(t)
	ta := testaccess.New(t)
	h := web.NewRouter(web.Deps{
		Check:  access.NewCheck(ta.Issuer, ta.Audience),
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}},
		Events: events.NewHub(time.Hour),
		Todos:  todos.NewService(app, func() time.Time { return apiNow }),
		Habits: habits.NewService(app, func() time.Time { return apiNow }),
	})
	return &apiEnv{h: h, token: ta.Token(), admin: admin, app: app}
}

func (e *apiEnv) do(method, path, body string) *httptest.ResponseRecorder {
	return e.doType(method, path, body, "application/json")
}

func (e *apiEnv) doType(method, path, body, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set(testaccess.Header, e.token)
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

// call checks the status and decodes the JSON answer.
func (e *apiEnv) call(t *testing.T, method, path, body string, status int) map[string]json.RawMessage {
	t.Helper()
	rec := e.do(method, path, body)
	if rec.Code != status {
		t.Fatalf("%s %s = %d %s, want %d", method, path, rec.Code, rec.Body, status)
	}
	if rec.Code == http.StatusNoContent {
		return nil
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("body %q: %v", rec.Body, err)
	}
	return out
}

func (e *apiEnv) seed(t *testing.T, sql string) int64 {
	t.Helper()
	var id int64
	if err := e.admin.QueryRow(context.Background(), sql+" returning id").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func unmarshal[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return v
}

func (e *apiEnv) create(t *testing.T, body string) todos.Todo {
	t.Helper()
	return unmarshal[todos.Todo](t, e.call(t, "POST", "/api/todos", body, http.StatusCreated)["todo"])
}

func TestSidebar(t *testing.T) {
	e := newAPI(t)
	e.seed(t, `insert into areas (name) values ('Home')`)
	out := e.call(t, "GET", "/api/sidebar", "", 200)
	if got := unmarshal[[]todos.Area](t, out["areas"]); len(got) != 1 || got[0].Name != "Home" {
		t.Errorf("areas = %+v", got)
	}
}

// Areas and projects carry icon and icon_color (null or a string), and no emoji.
func TestSidebarIconFields(t *testing.T) {
	e := newAPI(t)
	a := e.seed(t, `insert into areas (name, icon, icon_color) values ('Home', 'house', 'aqua')`)
	e.seed(t, `insert into projects (name, area_id, status) values ('Fix', `+strconv.FormatInt(a, 10)+`, 'active')`)
	e.seed(t, `insert into projects (name, status, icon, icon_color) values ('Loose', 'active', 'book', 'red')`)
	out := e.call(t, "GET", "/api/sidebar", "", 200)
	var areas []map[string]any
	if err := json.Unmarshal(out["areas"], &areas); err != nil {
		t.Fatal(err)
	}
	if len(areas) != 1 || areas[0]["icon"] != "house" || areas[0]["icon_color"] != "aqua" {
		t.Errorf("areas = %v", areas)
	}
	if _, ok := areas[0]["emoji"]; ok {
		t.Errorf("area has an emoji key: %v", areas[0])
	}
	if in := areas[0]["projects"].([]any)[0].(map[string]any); in["icon"] != nil || in["icon_color"] != nil {
		t.Errorf("area project = %v, want null icon and colour", in)
	} else if _, ok := in["icon"]; !ok {
		t.Errorf("area project has no icon key: %v", in)
	}
	var loose []map[string]any
	if err := json.Unmarshal(out["projects"], &loose); err != nil {
		t.Fatal(err)
	}
	if len(loose) != 1 || loose[0]["icon"] != "book" || loose[0]["icon_color"] != "red" {
		t.Errorf("loose projects = %v", loose)
	}
}

func TestIconActionRoutes(t *testing.T) {
	e := newAPI(t)
	a := e.seed(t, `insert into areas (name) values ('Home')`)
	p := e.seed(t, `insert into projects (name, area_id) values ('Fix', `+strconv.FormatInt(a, 10)+`)`)
	ap := "/api/areas/" + strconv.FormatInt(a, 10) + "/actions"
	pp := "/api/projects/" + strconv.FormatInt(p, 10) + "/actions"
	got := unmarshal[todos.Area](t, e.call(t, "POST", ap, `{"type":"icon","icon":"house","color":"green"}`, 200)["area"])
	if got.Icon == nil || *got.Icon != "house" || got.IconColor == nil || *got.IconColor != "green" {
		t.Errorf("area = %+v", got)
	}
	pr := unmarshal[todos.Project](t, e.call(t, "POST", pp, `{"type":"icon","icon":"book"}`, 200)["project"])
	if pr.IconColor == nil || *pr.IconColor != "blue" {
		t.Errorf("project = %+v, want colour blue", pr)
	}
	e.call(t, "POST", ap, `{"type":"icon","icon":"house","color":"pink"}`, 400)
	e.call(t, "POST", pp, `{"type":"icon","icon":"Bad Name"}`, 400)
	e.call(t, "POST", ap, `{"type":"icon","icon":"house","emoji":"x"}`, 400)
	e.call(t, "POST", pp, `{"type":"icon","nope":1}`, 400)
}

func TestListAndOffset(t *testing.T) {
	e := newAPI(t)
	e.create(t, `{"title":"a","target":{"kind":"inbox"}}`)
	if got := e.call(t, "GET", "/api/lists/inbox", "", 200); len(unmarshal[[]todos.Todo](t, got["todos"])) != 1 {
		t.Errorf("inbox = %s", got["todos"])
	}
	e.call(t, "GET", "/api/lists/logbook?offset=0", "", 200)
	for _, p := range []string{"/api/lists/nope", "/api/lists/inbox?offset=x", "/api/lists/logbook?offset=-1"} {
		e.call(t, "GET", p, "", 400)
	}
}

func TestAreaAndProject(t *testing.T) {
	e := newAPI(t)
	a := e.seed(t, `insert into areas (name) values ('Home')`)
	p := e.seed(t, `insert into projects (name, area_id) values ('Fix', `+strconv.FormatInt(a, 10)+`)`)
	e.call(t, "GET", "/api/areas/"+strconv.FormatInt(a, 10), "", 200)
	e.call(t, "GET", "/api/projects/"+strconv.FormatInt(p, 10), "", 200)
	e.call(t, "GET", "/api/areas/9999", "", 404)
	e.call(t, "GET", "/api/projects/9999", "", 404)
	for _, bad := range []string{"x", "0", "-3"} {
		e.call(t, "GET", "/api/areas/"+bad, "", 400)
	}
}

func TestSearch(t *testing.T) {
	e := newAPI(t)
	e.create(t, `{"title":"pay rent","target":{"kind":"inbox"}}`)
	out := e.call(t, "GET", "/api/search?q=rent", "", 200)
	if got := unmarshal[[]todos.Todo](t, out["todos"]); len(got) != 1 {
		t.Errorf("search = %s", out["todos"])
	}
}

func TestCreateAndGet(t *testing.T) {
	e := newAPI(t)
	td := e.create(t, `{"title":"pay rent","notes":"n","target":{"kind":"today"}}`)
	out := e.call(t, "GET", "/api/todos/"+strconv.FormatInt(td.ID, 10), "", 200)
	if got := unmarshal[todos.Todo](t, out["todo"]); got.Title != "pay rent" || got.Notes != "n" {
		t.Errorf("todo = %+v", got)
	}
	if string(out["checklist"]) != "[]" {
		t.Errorf("checklist = %s, want []", out["checklist"])
	}
}

func TestCreateBlankTitleIs400(t *testing.T) {
	e := newAPI(t)
	e.call(t, "POST", "/api/todos", `{"title":"   ","target":{"kind":"inbox"}}`, 400)
	var n int
	if err := e.admin.QueryRow(context.Background(), `select count(*) from todos`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("%d rows written, want none", n)
	}
}

func TestWrongContentTypeIs415(t *testing.T) {
	e := newAPI(t)
	td := e.create(t, `{"title":"x"}`)
	id := strconv.FormatInt(td.ID, 10)
	item := unmarshal[todos.ChecklistItem](t, e.call(t, "POST", "/api/todos/"+id+"/checklist", `{"title":"s"}`, 201)["item"])
	for _, c := range []struct{ method, path string }{
		{"POST", "/api/todos"},
		{"POST", "/api/todos/" + id + "/actions"},
		{"POST", "/api/todos/" + id + "/checklist"},
		{"PATCH", "/api/checklist/" + strconv.FormatInt(item.ID, 10)},
	} {
		for _, ct := range []string{"text/plain", "", "application/jsonx"} {
			rec := e.doType(c.method, c.path, `{"title":"y"}`, ct)
			if rec.Code != 415 || !strings.Contains(rec.Body.String(), `"error"`) {
				t.Errorf("%s %s %q = %d %s, want 415", c.method, c.path, ct, rec.Code, rec.Body)
			}
		}
	}
	rec := e.doType("POST", "/api/todos", `{"title":"y"}`, "application/json; charset=utf-8")
	if rec.Code != 201 {
		t.Errorf("charset parameter: %d %s, want 201", rec.Code, rec.Body)
	}
}

func TestTrailingDataIs400(t *testing.T) {
	e := newAPI(t)
	e.call(t, "POST", "/api/todos", `{"title":"x"} junk`, 400)
	e.call(t, "POST", "/api/todos", `{"title":"x"}{"title":"y"}`, 400)
	e.call(t, "POST", "/api/todos", `{"title":"x"}`+"\n", 201)
}

func TestCreateOtherTargetsGoToInbox(t *testing.T) {
	e := newAPI(t)
	for _, kind := range []string{"upcoming", "logbook", "trash", "search", "empty", ""} {
		td := e.create(t, `{"title":"x","target":{"kind":"`+kind+`"}}`)
		if td.List != "inbox" {
			t.Errorf("kind %q: list = %q, want inbox", kind, td.List)
		}
	}
	if td := e.create(t, `{"title":"y"}`); td.List != "inbox" {
		t.Errorf("no target: list = %q, want inbox", td.List)
	}
}

func TestCreateUnknownFieldIs400(t *testing.T) {
	e := newAPI(t)
	e.call(t, "POST", "/api/todos", `{"title":"x","bogus":1}`, 400)
	e.call(t, "POST", "/api/todos", `not json`, 400)
}

func TestBodyTooLargeIs413(t *testing.T) {
	e := newAPI(t)
	e.call(t, "POST", "/api/todos", `{"title":"x","notes":"`+strings.Repeat("a", 65<<10)+`"}`, 413)
}

func TestUnknownTodoIs404(t *testing.T) {
	e := newAPI(t)
	e.call(t, "GET", "/api/todos/9999", "", 404)
	e.call(t, "POST", "/api/todos/9999/actions", `{"type":"trash"}`, 404)
	e.call(t, "POST", "/api/todos/9999/checklist", `{"title":"x"}`, 404)
	e.call(t, "PATCH", "/api/checklist/9999", `{"done":true}`, 404)
	e.call(t, "DELETE", "/api/checklist/9999", "", 404)
	e.call(t, "GET", "/api/todos/abc", "", 400)
}

func TestActionReturnsTodo(t *testing.T) {
	e := newAPI(t)
	td := e.create(t, `{"title":"x","target":{"kind":"inbox"}}`)
	path := "/api/todos/" + strconv.FormatInt(td.ID, 10) + "/actions"
	out := e.call(t, "POST", path, `{"type":"complete"}`, 200)
	if got := unmarshal[todos.Todo](t, out["todo"]); got.Status != "done" {
		t.Errorf("status = %q, want done", got.Status)
	}
	e.call(t, "POST", path, `{"type":"title","value":" "}`, 400)
	out = e.call(t, "GET", "/api/todos/"+strconv.FormatInt(td.ID, 10), "", 200)
	if got := unmarshal[todos.Todo](t, out["todo"]); got.Title != "x" {
		t.Errorf("title = %q after the blank edit, want x", got.Title)
	}
	e.call(t, "POST", path, `{"type":"nope"}`, 400)
}

func TestChecklistRoutes(t *testing.T) {
	e := newAPI(t)
	td := e.create(t, `{"title":"x","target":{"kind":"inbox"}}`)
	id := strconv.FormatInt(td.ID, 10)
	out := e.call(t, "POST", "/api/todos/"+id+"/checklist", `{"title":"step"}`, 201)
	item := unmarshal[todos.ChecklistItem](t, out["item"])
	if item.Title != "step" || item.TodoID != td.ID {
		t.Errorf("item = %+v", item)
	}
	e.call(t, "POST", "/api/todos/"+id+"/checklist", `{"title":" "}`, 400)

	ip := "/api/checklist/" + strconv.FormatInt(item.ID, 10)
	out = e.call(t, "PATCH", ip, `{"done":true,"title":"step 2"}`, 200)
	if got := unmarshal[todos.ChecklistItem](t, out["item"]); !got.Done || got.Title != "step 2" {
		t.Errorf("patched = %+v", got)
	}
	e.call(t, "PATCH", ip, `{"title":"  "}`, 400)
	out = e.call(t, "GET", "/api/todos/"+id, "", 200)
	if got := unmarshal[[]todos.ChecklistItem](t, out["checklist"]); len(got) != 1 || got[0].Title != "step 2" {
		t.Errorf("checklist = %+v after the blank edit, want title step 2", got)
	}
	e.call(t, "DELETE", ip, "", 204)
	e.call(t, "DELETE", ip, "", 404)
}

func TestUnexpectedErrorIs500WithoutDetail(t *testing.T) {
	e := newAPI(t)
	e.app.Close()
	rec := e.do("GET", "/api/sidebar", "")
	if rec.Code != 500 || strings.TrimSpace(rec.Body.String()) != `{"error":"internal error"}` {
		t.Errorf("got %d %s", rec.Code, rec.Body)
	}
}

func TestReorderRoute(t *testing.T) {
	e := newAPI(t)
	a := e.seed(t, `insert into todos (title, sort_order) values ('A', 1)`)
	b := e.seed(t, `insert into todos (title, sort_order) values ('B', 2)`)
	body := `{"kind":"todos","ids":[` + strconv.FormatInt(b, 10) + `,` + strconv.FormatInt(a, 10) + `]}`
	e.call(t, "POST", "/api/reorder", body, 204)
	out := e.call(t, "GET", "/api/lists/inbox", "", 200)
	got := unmarshal[[]todos.Todo](t, out["todos"])
	if len(got) != 2 || got[0].ID != b || got[1].ID != a {
		t.Errorf("inbox = %+v, want B then A", got)
	}
	e.call(t, "POST", "/api/reorder", `{"kind":"todos","ids":[9999]}`, 404)
}

func TestReorderBadKindIs400(t *testing.T) {
	e := newAPI(t)
	e.call(t, "POST", "/api/reorder", `{"kind":"nope","ids":[1]}`, 400)
	e.call(t, "POST", "/api/reorder", `{"kind":"todos","ids":[]}`, 400)
}

func TestBulkRoute(t *testing.T) {
	e := newAPI(t)
	a := e.create(t, `{"title":"A","target":{"kind":"inbox"}}`)
	b := e.create(t, `{"title":"B","target":{"kind":"inbox"}}`)
	body := `{"ids":[` + strconv.FormatInt(b.ID, 10) + `,` + strconv.FormatInt(a.ID, 10) + `],"action":{"type":"complete"}}`
	got := unmarshal[[]todos.Todo](t, e.call(t, "POST", "/api/todos/bulk", body, 200)["todos"])
	if len(got) != 2 || got[0].ID != b.ID || got[1].ID != a.ID || got[0].Status != "done" || got[1].Status != "done" {
		t.Errorf("todos = %+v, want B then A, both done", got)
	}
	e.call(t, "POST", "/api/todos/bulk", `{"ids":[],"action":{"type":"complete"}}`, 400)
}

func TestBulkUnknownIDIs404(t *testing.T) {
	e := newAPI(t)
	a := e.create(t, `{"title":"A","target":{"kind":"inbox"}}`)
	e.call(t, "POST", "/api/todos/bulk", `{"ids":[`+strconv.FormatInt(a.ID, 10)+`,9999],"action":{"type":"complete"}}`, 404)
	got := unmarshal[[]todos.Todo](t, e.call(t, "GET", "/api/lists/inbox", "", 200)["todos"])
	if len(got) != 1 || got[0].Status != "open" {
		t.Errorf("inbox = %+v, want A still open", got)
	}
}

func TestCreateAreaRoute(t *testing.T) {
	e := newAPI(t)
	a := unmarshal[todos.Area](t, e.call(t, "POST", "/api/areas", `{"name":" 🌱 Garden "}`, 201)["area"])
	if a.Name != "🌱 Garden" || a.ID == 0 {
		t.Errorf("area = %+v", a)
	}
	e.call(t, "POST", "/api/areas", `{"name":" "}`, 400)
	p := unmarshal[todos.Project](t, e.call(t, "POST", "/api/projects", `{"name":"Fence","area_id":`+strconv.FormatInt(a.ID, 10)+`}`, 201)["project"])
	if p.Name != "Fence" || p.AreaID == nil || *p.AreaID != a.ID || p.Status != "active" {
		t.Errorf("project = %+v", p)
	}
	path := "/api/projects/" + strconv.FormatInt(p.ID, 10) + "/actions"
	p = unmarshal[todos.Project](t, e.call(t, "POST", path, `{"type":"move","area_id":null}`, 200)["project"])
	if p.AreaID != nil {
		t.Errorf("moved project = %+v, want no area", p)
	}
	a = unmarshal[todos.Area](t, e.call(t, "POST", "/api/areas/"+strconv.FormatInt(a.ID, 10)+"/actions", `{"type":"rename","value":"Yard"}`, 200)["area"])
	if a.Name != "Yard" {
		t.Errorf("renamed area = %+v", a)
	}
}

func TestTrashNonEmptyIs409(t *testing.T) {
	e := newAPI(t)
	p := e.seed(t, `insert into projects (name, status) values ('p', 'active')`)
	e.seed(t, `insert into todos (title, project_id) values ('a', `+strconv.FormatInt(p, 10)+`), ('b', `+strconv.FormatInt(p, 10)+`)`)
	rec := e.do("POST", "/api/projects/"+strconv.FormatInt(p, 10)+"/actions", `{"type":"trash"}`)
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "2 open to-dos") {
		t.Errorf("got %d %s, want 409 naming 2 open to-dos", rec.Code, rec.Body)
	}
}

func TestUnknownAreaIs404(t *testing.T) {
	e := newAPI(t)
	e.call(t, "POST", "/api/areas/999/actions", `{"type":"trash"}`, 404)
	e.call(t, "POST", "/api/projects/999/actions", `{"type":"complete"}`, 404)
	e.call(t, "POST", "/api/projects", `{"name":"x","area_id":999}`, 400)
}

func TestPutRepeatRoute(t *testing.T) {
	e := newAPI(t)
	td := e.create(t, `{"title":"bins","target":{"kind":"inbox"}}`)
	id := strconv.FormatInt(td.ID, 10)
	out := e.call(t, "PUT", "/api/todos/"+id+"/repeat",
		`{"rule":{"unit":"week","every":1,"weekdays":[0]},"next_on":"2026-12-01","remind_time":"07:00"}`, 200)
	got := unmarshal[todos.Todo](t, out["todo"])
	if got.Repeat == nil || got.Repeat.NextOn != "2026-12-06" || got.Repeat.RemindTime == nil || *got.Repeat.RemindTime != "07:00" {
		t.Errorf("todo = %s", out["todo"])
	}
	if !strings.Contains(string(out["todo"]), `"next_dates":["2026-12-06","2026-12-13","2026-12-20"]`) {
		t.Errorf("next_dates missing: %s", out["todo"])
	}
	out = e.call(t, "POST", "/api/todos/"+id+"/repeat/actions", `{"type":"pause"}`, 200)
	if got := unmarshal[todos.Todo](t, out["todo"]); got.Repeat == nil || !got.Repeat.Paused {
		t.Errorf("after pause: %s", out["todo"])
	}
	e.call(t, "PUT", "/api/todos/9999/repeat", `{"rule":{"unit":"day","every":1},"next_on":"2026-12-01"}`, 404)
	e.call(t, "POST", "/api/todos/9999/repeat/actions", `{"type":"pause"}`, 404)
}

func TestPutRepeatInvalidIs400(t *testing.T) {
	e := newAPI(t)
	id := strconv.FormatInt(e.create(t, `{"title":"x"}`).ID, 10)
	for _, body := range []string{
		`{"rule":{"unit":"week","every":1},"next_on":"2026-12-01"}`,
		`{"rule":{"unit":"day","every":0},"next_on":"2026-12-01"}`,
		`{"rule":{"unit":"day","every":1},"next_on":"1 Dec"}`,
		`{"rule":{"unit":"day","every":1,"hour":3},"next_on":"2026-12-01"}`,
	} {
		e.call(t, "PUT", "/api/todos/"+id+"/repeat", body, 400)
	}
	var n int
	if err := e.admin.QueryRow(context.Background(), `select count(*) from recurrences`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d recurrences (%v), want none", n, err)
	}
}

func TestRepeatActionUnknownIs400(t *testing.T) {
	e := newAPI(t)
	id := strconv.FormatInt(e.create(t, `{"title":"x"}`).ID, 10)
	e.call(t, "PUT", "/api/todos/"+id+"/repeat", `{"rule":{"unit":"day","every":1},"next_on":"2026-12-01"}`, 200)
	e.call(t, "POST", "/api/todos/"+id+"/repeat/actions", `{"type":"skip"}`, 400)
}

func TestGetTemplate(t *testing.T) {
	e := newAPI(t)
	id := strconv.FormatInt(e.create(t, `{"title":"rent"}`).ID, 10)
	e.call(t, "PUT", "/api/todos/"+id+"/repeat", `{"rule":{"unit":"month","every":1,"month_day":1},"next_on":"2026-12-01"}`, 200)
	out := e.call(t, "GET", "/api/todos/"+id, "", 200)
	got := unmarshal[todos.Todo](t, out["todo"])
	if got.Repeat == nil || got.Repeat.Unit != "month" || got.Repeat.MonthDay == nil || *got.Repeat.MonthDay != 1 {
		t.Errorf("todo = %s", out["todo"])
	}
	upcoming := unmarshal[[]todos.Todo](t, e.call(t, "GET", "/api/lists/upcoming", "", 200)["todos"])
	if len(upcoming) != 1 || upcoming[0].Repeat == nil || *upcoming[0].StartOn != "2026-12-01" {
		t.Errorf("upcoming = %+v", upcoming)
	}
}

func TestMatrixAndFlags(t *testing.T) {
	e := newAPI(t)
	id := strconv.FormatInt(e.seed(t, `insert into todos (title, list) values ('x', 'inbox')`), 10)
	e.call(t, "POST", "/api/todos/"+id+"/actions", `{"type":"flags","urgent":"yes"}`, 400)
	e.call(t, "POST", "/api/todos/"+id+"/actions", `{"type":"flags"}`, 400)
	out := e.call(t, "POST", "/api/todos/"+id+"/actions", `{"type":"flags","urgent":true,"important":true}`, 200)
	if td := unmarshal[todos.Todo](t, out["todo"]); td.Quadrant == nil || *td.Quadrant != "do_first" || td.List != "anytime" {
		t.Errorf("todo = %+v", td)
	}
	out = e.call(t, "GET", "/api/matrix", "", 200)
	if got := unmarshal[map[string]todos.Tile](t, out["tiles"]); len(got) != 4 || got["do_first"].Count != 1 {
		t.Errorf("tiles = %+v", got)
	}
}

// Pins the act errors and the flags null-versus-absent rule through HTTP, so
// the move of the rules into SQL (migration 00015) cannot change them.
func TestActErrors(t *testing.T) {
	e := newAPI(t)
	td := e.create(t, `{"title":"x","target":{"kind":"inbox"}}`)
	path := "/api/todos/" + strconv.FormatInt(td.ID, 10) + "/actions"
	e.call(t, "POST", path, `{"type":"when","kind":"x"}`, 400)
	e.call(t, "POST", path, `{"type":"move","to":"project","id":999999}`, 400)
	e.call(t, "POST", "/api/todos/999999/actions", `{"type":"seen"}`, 404)
	e.call(t, "POST", path, `{"type":"flags","urgent":true,"important":false}`, 200)
	got := unmarshal[todos.Todo](t, e.call(t, "POST", path, `{"type":"flags","urgent":null}`, 200)["todo"])
	if got.Urgent != nil || got.Important == nil || *got.Important {
		t.Errorf("flags urgent null: urgent %v important %v; want nil, false", got.Urgent, got.Important)
	}
	tmpl := e.seed(t, `insert into todos (title, repeat_rule) values ('tmpl', '{}')`)
	tp := "/api/todos/" + strconv.FormatInt(tmpl, 10) + "/actions"
	e.call(t, "POST", tp, `{"type":"when","kind":"today"}`, 400)
	e.call(t, "POST", tp, `{"type":"title","value":"t2"}`, 200)
	e.call(t, "POST", "/api/todos/bulk", `{"ids":[`+strconv.FormatInt(tmpl, 10)+`],"action":{"type":"complete"}}`, 404)
}
