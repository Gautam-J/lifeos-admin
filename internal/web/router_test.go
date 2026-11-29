package web_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/testaccess"
	"github.com/Gautam-J/lifeos-admin/internal/web"
)

const indexHTML = `<!doctype html><div id="root"></div>`

func setup(t *testing.T) (http.Handler, string) {
	t.Helper()
	ta := testaccess.New(t)
	handler := web.NewRouter(web.Deps{
		Check: access.NewCheck(ta.Issuer, ta.Audience),
		Static: fstest.MapFS{
			"index.html":  {Data: []byte(indexHTML)},
			"assets/x.js": {Data: []byte("console.log(1)")},
		},
		Events: events.NewHub(time.Hour),
	})
	return handler, ta.Token()
}

func get(handler http.Handler, token, path string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		request.Header.Set(testaccess.Header, token)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestNoTokenGets403(t *testing.T) {
	handler, _ := setup(t)
	if got := get(handler, "", "/").Code; got != http.StatusForbidden {
		t.Errorf("status = %d, want 403", got)
	}
}

func TestIndexIsNoCache(t *testing.T) {
	handler, token := setup(t)
	response := get(handler, token, "/")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if !strings.Contains(response.Body.String(), `<div id="root">`) {
		t.Errorf("body = %q, want the index", response.Body.String())
	}
	if got := response.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", got)
	}
}

func TestAssetsAreImmutable(t *testing.T) {
	handler, token := setup(t)
	response := get(handler, token, "/assets/x.js")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if got, want := response.Header().Get("Cache-Control"), "public, max-age=31536000, immutable"; got != want {
		t.Errorf("Cache-Control = %q, want %q", got, want)
	}
}

func TestUnknownPathServesIndex(t *testing.T) {
	handler, token := setup(t)
	response := get(handler, token, "/t/123")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if response.Body.String() != indexHTML {
		t.Errorf("body = %q, want the index", response.Body.String())
	}
}

func TestUnknownAPIPathIs404(t *testing.T) {
	handler, token := setup(t)
	response := get(handler, token, "/api/nope")
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", response.Code)
	}
	if got := strings.TrimSpace(response.Body.String()); got != `{"error":"not found"}` {
		t.Errorf("body = %q, want the JSON error", got)
	}
	if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("Content-Type = %q, want JSON", got)
	}
}
