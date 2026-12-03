package journal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var at = time.Date(2026, 12, 31, 18, 45, 0, 0, time.UTC) // 1 Jan 2027 00:15 IST

func TestLine(t *testing.T) {
	for in, want := range map[string]string{
		"ate a laddoo":        "* 00:15 ate a laddoo",
		"two\nlines \n\n":     "* 00:15 two\n  lines",
		"crlf\r\nnext":        "* 00:15 crlf\n  next",
		"  spaced   inside  ": "* 00:15   spaced   inside",
	} {
		if got := Line(at, in); got != want {
			t.Errorf("Line(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAddLine(t *testing.T) {
	const l = "* 12:00 new"
	for name, c := range map[string][2]string{
		"after the last item":     {"## Log\n\n* 10:08 a\n* 11:01 b\n", "## Log\n\n* 10:08 a\n* 11:01 b\n* 12:00 new\n"},
		"before the next heading": {"## Log\n\n* a\n\n## tl;dr\n\nshort\n", "## Log\n\n* a\n* 12:00 new\n\n## tl;dr\n\nshort\n"},
		"empty section":           {"## Log\n\n## Reflections\n\nx\n", "## Log\n\n* 12:00 new\n\n## Reflections\n\nx\n"},
		"no section":              {"## Grateful for\n\n* tea\n", "## Grateful for\n\n* tea\n\n## Log\n\n* 12:00 new\n"},
		"empty page":              {"", "## Log\n\n* 12:00 new\n"},
		"multi-line item kept":    {"## Log\n\n* a\n  more\n", "## Log\n\n* a\n  more\n* 12:00 new\n"},
	} {
		if got := AddLine(c[0], l); got != c[1] {
			t.Errorf("%s:\n got %q\nwant %q", name, got, c[1])
		}
	}
}

// fake is an Outline API with one collection tree in memory.
type fake struct {
	tree    []node
	texts   map[string]string
	created []map[string]any
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer tok" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var in map[string]any
	json.NewDecoder(r.Body).Decode(&in)
	var out any
	switch r.URL.Path {
	case "/api/collections.list":
		out = []map[string]string{{"id": "other", "name": "Wiki"}, {"id": "jc", "name": "Journal"}}
	case "/api/collections.documents":
		out = f.tree
	case "/api/documents.create":
		f.created = append(f.created, in)
		id := in["title"].(string)
		f.texts[id] = in["text"].(string)
		out = map[string]string{"id": id, "url": "/doc/" + id}
	case "/api/documents.info":
		out = map[string]string{"id": in["id"].(string), "text": f.texts[in["id"].(string)], "url": "/doc/" + in["id"].(string)}
	case "/api/documents.update":
		f.texts[in["id"].(string)] = in["text"].(string)
		out = map[string]string{"id": in["id"].(string), "url": "/doc/" + in["id"].(string)}
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"data": out})
}

func TestLogCreatesYearMonthDay(t *testing.T) {
	f := &fake{tree: []node{{ID: "y26", Title: "2026"}}, texts: map[string]string{}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	url, line, err := (&Client{URL: srv.URL, Token: "tok"}).Log(context.Background(), at, "happy new year")
	if err != nil {
		t.Fatal(err)
	}
	if line != "* 00:15 happy new year" || url != "/doc/2027-01-01 Fri" {
		t.Errorf("url %q, line %q", url, line)
	}
	want := [][3]string{{"2027", "", ""}, {"2027-01 January", "2027", ""}, {"2027-01-01 Fri", "2027-01 January", "## Log\n\n* 00:15 happy new year\n"}}
	if len(f.created) != 3 {
		t.Fatalf("created %v", f.created)
	}
	for i, w := range want {
		c := f.created[i]
		parent, _ := c["parentDocumentId"].(string)
		if c["title"] != w[0] || parent != w[1] || c["text"] != w[2] || c["collectionId"] != "jc" || c["publish"] != true {
			t.Errorf("create %d = %v, want %v", i, c, w)
		}
	}
}

func TestLogAppendsToExistingDay(t *testing.T) {
	f := &fake{
		tree:  []node{{ID: "y27", Title: "2027", Children: []node{{ID: "m", Title: "2027-01 January", Children: []node{{ID: "d", Title: "2027-01-01 Fri"}}}}}},
		texts: map[string]string{"d": "## Log\n\n* 00:01 first\n"},
	}
	srv := httptest.NewServer(f)
	defer srv.Close()
	if _, _, err := (&Client{URL: srv.URL, Token: "tok"}).Log(context.Background(), at, "second"); err != nil {
		t.Fatal(err)
	}
	if len(f.created) != 0 || f.texts["d"] != "## Log\n\n* 00:01 first\n* 00:15 second\n" {
		t.Errorf("created %v, text %q", f.created, f.texts["d"])
	}
}

func TestLogOutlineError(t *testing.T) {
	srv := httptest.NewServer(&fake{texts: map[string]string{}})
	defer srv.Close()
	if _, _, err := (&Client{URL: srv.URL, Token: "wrong"}).Log(context.Background(), at, "x"); err == nil {
		t.Error("want an error for a refused token")
	}
}
