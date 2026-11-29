package reminders_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
