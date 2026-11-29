package main

import (
	"slices"
	"strings"
	"testing"
)

func TestRequireEnv(t *testing.T) {
	names := []string{"LIFEOS_DATABASE_URL", "CF_ACCESS_TEAM", "LIFEOS_AUD", "LIFEOS_NTFY_TOKEN"}
	getenv := func(set map[string]string) func(string) string {
		return func(name string) string { return set[name] }
	}

	t.Run("all set", func(t *testing.T) {
		got, err := requireEnv(getenv(map[string]string{
			"LIFEOS_DATABASE_URL": "postgres://db", "CF_ACCESS_TEAM": "team", "LIFEOS_AUD": "aud", "LIFEOS_NTFY_TOKEN": "tk",
		}), names...)
		if err != nil {
			t.Fatalf("requireEnv: %v", err)
		}
		if want := []string{"postgres://db", "team", "aud", "tk"}; !slices.Equal(got, want) {
			t.Errorf("values = %q, want %q", got, want)
		}
	})

	t.Run("none set", func(t *testing.T) {
		_, err := requireEnv(getenv(nil), names...)
		if err == nil {
			t.Fatal("no error")
		}
		for _, name := range names {
			if !strings.Contains(err.Error(), name) {
				t.Errorf("error %q does not name %s", err, name)
			}
		}
	})

	t.Run("one empty", func(t *testing.T) {
		_, err := requireEnv(getenv(map[string]string{
			"LIFEOS_DATABASE_URL": "postgres://db", "CF_ACCESS_TEAM": "", "LIFEOS_AUD": "aud", "LIFEOS_NTFY_TOKEN": "tk",
		}), names...)
		if err == nil {
			t.Fatal("no error")
		}
		if !strings.Contains(err.Error(), "CF_ACCESS_TEAM") {
			t.Errorf("error %q does not name CF_ACCESS_TEAM", err)
		}
		for _, name := range []string{"LIFEOS_DATABASE_URL", "LIFEOS_AUD", "LIFEOS_NTFY_TOKEN"} {
			if strings.Contains(err.Error(), name) {
				t.Errorf("error %q names %s, which is set", err, name)
			}
		}
	})
}

func TestMigrateDirection(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		down    bool
		wantErr bool
	}{
		{nil, false, false},
		{[]string{"down"}, true, false},
		{[]string{"up"}, false, true},
		{[]string{"down", "extra"}, false, true},
	} {
		down, err := migrateDirection(tc.args)
		if (err != nil) != tc.wantErr || down != tc.down {
			t.Errorf("migrateDirection(%q) = %v, %v; want %v, error %v", tc.args, down, err, tc.down, tc.wantErr)
		}
	}
}
