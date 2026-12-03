package web_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/journal"
	"github.com/Gautam-J/lifeos-admin/internal/testaccess"
	"github.com/Gautam-J/lifeos-admin/internal/web"
)

func TestJournalLog(t *testing.T) {
	var updated string
	outline := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]any
		json.NewDecoder(r.Body).Decode(&in)
		data := map[string]any{
			"/api/collections.list":      []map[string]string{{"id": "jc", "name": "Journal"}},
			"/api/collections.documents": []map[string]any{},
			"/api/documents.create":      map[string]string{"id": "x", "url": "/doc/x"},
		}[r.URL.Path]
		if r.URL.Path == "/api/documents.create" {
			updated, _ = in["text"].(string)
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer outline.Close()
	ta := testaccess.New(t)
	router := func(j *journal.Client) http.Handler {
		return web.NewRouter(web.Deps{
			Check:   access.NewCheck(ta.Issuer, ta.Audience),
			Static:  fstest.MapFS{"index.html": {Data: []byte("x")}},
			Events:  events.NewHub(time.Hour),
			Journal: j,
		})
	}
	post := func(h http.Handler, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/journal/log", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(testaccess.Header, ta.Token())
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	h := router(&journal.Client{URL: outline.URL, Token: "t"})
	rec := post(h, `{"text":"ate a laddoo"}`)
	var got struct{ URL, Line string }
	json.Unmarshal(rec.Body.Bytes(), &got)
	if rec.Code != http.StatusCreated || got.URL != "/doc/x" || !regexp.MustCompile(`^\* \d\d:\d\d ate a laddoo$`).MatchString(got.Line) || !strings.Contains(updated, got.Line) {
		t.Errorf("log: %d %s, page %q", rec.Code, rec.Body, updated)
	}
	if rec := post(h, `{"text":"  \n "}`); rec.Code != http.StatusBadRequest {
		t.Errorf("blank text: %d", rec.Code)
	}
	if rec := post(router(&journal.Client{URL: "http://127.0.0.1:1", Token: "t"}), `{"text":"x"}`); rec.Code != http.StatusBadGateway {
		t.Errorf("outline down: %d", rec.Code)
	}
	if rec := post(router(nil), `{"text":"x"}`); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("no outline token: %d", rec.Code)
	}
}
