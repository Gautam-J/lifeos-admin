package hook_test

import (
	"strings"
	"testing"

	"github.com/Gautam-J/lifeos-admin/internal/hook"
)

var key = []byte("0123456789abcdef0123456789abcdef")

func TestSignAndValid(t *testing.T) {
	sig := hook.Sign(key, 42, "done", 1000)
	if sig != hook.Sign(key, 42, "done", 1000) {
		t.Error("Sign is not stable")
	}
	if !hook.Valid(key, 42, "done", 1000, sig) {
		t.Error("Valid rejects its own signature")
	}
	other := []byte("ffffffffffffffffffffffffffffffff")
	for name, ok := range map[string]bool{
		"id":       hook.Valid(key, 43, "done", 1000, sig),
		"action":   hook.Valid(key, 42, "hour", 1000, sig),
		"notified": hook.Valid(key, 42, "done", 1001, sig),
		"key":      hook.Valid(other, 42, "done", 1000, sig),
		"empty":    hook.Valid(key, 42, "done", 1000, ""),
	} {
		if ok {
			t.Errorf("Valid accepts a changed %s", name)
		}
	}
}

func TestURL(t *testing.T) {
	want := "https://x/hook/r/42/done?n=1000&s=" + hook.Sign(key, 42, "done", 1000)
	if got := hook.URL("https://x", key, 42, "done", 1000); got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
}

func TestParseKey(t *testing.T) {
	k, err := hook.ParseKey(strings.Repeat("ab", 32))
	if err != nil || len(k) != 32 {
		t.Fatalf("ParseKey(64 hex) = %d bytes, %v", len(k), err)
	}
	for _, bad := range []string{strings.Repeat("a", 63), strings.Repeat("a", 66), strings.Repeat("zz", 32), ""} {
		if _, err := hook.ParseKey(bad); err == nil {
			t.Errorf("ParseKey(%d chars) has no error", len(bad))
		}
	}
}
