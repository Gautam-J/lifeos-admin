package reminders_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Gautam-J/lifeos-admin/internal/reminders"
)

func TestNtfyRequest(t *testing.T) {
	var got *http.Request
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		b, _ := io.ReadAll(r.Body)
		body = string(b)
	}))
	defer srv.Close()

	s := reminders.NewNtfy(srv.URL, "lifeos-reminders", "tk_secret", "https://lifeos.example")
	r := reminders.Reminder{ID: 42, Title: "Buy café au lait ☕", RemindAt: time.Now()}
	if err := s.Send(context.Background(), r); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got.Method != http.MethodPost || got.URL.Path != "/lifeos-reminders" {
		t.Errorf("request = %s %s", got.Method, got.URL.Path)
	}
	for k, want := range map[string]string{
		"Authorization": "Bearer tk_secret",
		"Title":         "Reminder",
		"Tags":          "bell",
		"Click":         "https://lifeos.example/t/42",
	} {
		if v := got.Header.Get(k); v != want {
			t.Errorf("header %s = %q, want %q", k, v, want)
		}
	}
	if body != r.Title {
		t.Errorf("body = %q, want %q", body, r.Title)
	}
}

func TestNtfyNon2xxIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer srv.Close()

	err := reminders.NewNtfy(srv.URL, "t", "tk_secret", "https://x").Send(context.Background(), reminders.Reminder{ID: 1, Title: "x"})
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("err = %v, want one with 403", err)
	}
	if strings.Contains(err.Error(), "tk_secret") {
		t.Errorf("error leaks the token: %v", err)
	}
}

func TestNtfyTruncatesLongTitle(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
	}))
	defer srv.Close()

	title := strings.Repeat("é☕", 1000) // 5000 bytes, runes of 2 and 3 bytes
	if err := reminders.NewNtfy(srv.URL, "t", "tk", "https://x").Send(context.Background(), reminders.Reminder{ID: 1, Title: title}); err != nil {
		t.Fatal(err)
	}
	if len(body) > 1000 || !utf8.ValidString(body) || !strings.HasSuffix(body, "…") || !strings.HasPrefix(title, strings.TrimSuffix(body, "…")) {
		t.Errorf("body is %d bytes, valid UTF-8 %v, ends %q", len(body), utf8.ValidString(body), body[max(0, len(body)-6):])
	}
	if len(body) < 990 {
		t.Errorf("body is %d bytes; cut too much", len(body))
	}
}
