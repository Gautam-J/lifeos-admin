package web_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/hook"
	"github.com/Gautam-J/lifeos-admin/internal/testaccess"
	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/internal/todos"
	"github.com/Gautam-J/lifeos-admin/internal/web"
)

var hookKey = make([]byte, 32)

// hookPath is the link of one button, with a signature of these values.
func hookPath(id int64, action string, n int64) string {
	return fmt.Sprintf("/hook/r/%d/%s?n=%d&s=%s", id, action, n, hook.Sign(hookKey, id, action, n))
}

// noAccess sends a request without the header of Cloudflare Access.
func noAccess(h http.Handler, method, path string) int {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec.Code
}

func TestHook(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ta := testaccess.New(t)
	h := web.NewRouter(web.Deps{
		Check:   access.NewCheck(ta.Issuer, ta.Audience),
		Static:  fstest.MapFS{"index.html": {Data: []byte("x")}},
		Events:  events.NewHub(time.Hour),
		Todos:   todos.NewService(app, func() time.Time { return apiNow }),
		HookKey: hookKey,
	})
	ctx := context.Background()
	notified := apiNow.Add(-time.Minute)
	n := notified.Unix()
	var id int64
	if err := admin.QueryRow(ctx, `insert into todos (title, list, start_on, notified_at)
		values ('x', 'anytime', '2026-11-30', $1) returning id`, notified).Scan(&id); err != nil {
		t.Fatal(err)
	}
	good := hookPath(id, "done", n)

	for _, c := range []struct {
		name, method, path string
		want               int
	}{
		{"bad signature", "POST", fmt.Sprintf("/hook/r/%d/done?n=%d&s=x", id, n), 403},
		{"no n", "POST", fmt.Sprintf("/hook/r/%d/done?s=%s", id, hook.Sign(hookKey, id, "done", n)), 403},
		{"no s", "POST", fmt.Sprintf("/hook/r/%d/done?n=%d", id, n), 403},
		{"n not a number", "POST", fmt.Sprintf("/hook/r/%d/done?n=x&s=%s", id, hook.Sign(hookKey, id, "done", n)), 403},
		{"unknown action", "POST", hookPath(id, "snooze", n), 404},
		{"unknown id", "POST", hookPath(9999, "done", n), 404},
		{"GET", "GET", good, 405},
		{"api", "GET", "/api/sidebar", 403},
		{"hookx", "GET", "/hookx", 403},
		{"hook/other", "GET", "/hook/other", 403},
		{"hookx POST", "POST", "/hookx", 403},
		{"hook/other POST", "POST", "/hook/other", 403},
	} {
		if got := noAccess(h, c.method, c.path); got != c.want {
			t.Errorf("%s: %s %s = %d, want %d", c.name, c.method, c.path, got, c.want)
		}
	}
	var status string
	if err := admin.QueryRow(ctx, `select status from todos where id = $1`, id).Scan(&status); err != nil || status != "open" {
		t.Fatalf("after refused calls: status = %s (%v), want open", status, err)
	}

	if got := noAccess(h, "POST", good); got != 200 {
		t.Fatalf("valid tap = %d, want 200", got)
	}
	if err := admin.QueryRow(ctx, `select status from todos where id = $1`, id).Scan(&status); err != nil || status != "done" {
		t.Errorf("status = %s (%v), want done", status, err)
	}
	if got := noAccess(h, "POST", good); got != 200 {
		t.Errorf("stale tap = %d, want 200", got)
	}
}
