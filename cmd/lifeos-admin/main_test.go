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

func TestRefuseLive(t *testing.T) {
	for _, tc := range []struct {
		name, url string
		live      bool
		refused   bool
	}{
		{"live port", "postgres://u:pw@127.0.0.1:5432/postgres", false, true},
		{"default port is 5432", "postgres://u:pw@127.0.0.1/postgres", false, true},
		{"key/value form", "host=127.0.0.1 port=5432 user=u dbname=postgres", false, true},
		{"second host on 5432", "postgres://u:pw@127.0.0.1:5499,127.0.0.1:5432/postgres", false, true},
		{"live, allowed", "postgres://u:pw@127.0.0.1:5432/postgres", true, false},
		{"dry-run port", "postgres://u:pw@127.0.0.1:5499/postgres", false, false},
		{"test port", "postgres://u:pw@127.0.0.1:5433/postgres", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := refuseLive(tc.url, tc.live)
			if (err != nil) != tc.refused {
				t.Fatalf("refuseLive error = %v, want refused = %v", err, tc.refused)
			}
			if err != nil && strings.Contains(err.Error(), "pw") {
				t.Errorf("error %q shows the password", err)
			}
		})
	}
	if err := refuseLive("not a url ://", false); err == nil {
		t.Error("an unparsable URL is not refused")
	}
}

func TestTakeLive(t *testing.T) {
	getenv := func(v string) func(string) string { return func(string) string { return v } }
	for _, tc := range []struct {
		args []string
		env  string
		rest []string
		live bool
	}{
		{[]string{"down"}, "", []string{"down"}, false},
		{[]string{"--live"}, "", []string{}, true},
		{[]string{"x.csv", "--live"}, "", []string{"x.csv"}, true},
		{nil, "1", []string{}, true},
		{nil, "yes", []string{}, false},
	} {
		rest, live := takeLive(tc.args, getenv(tc.env))
		if !slices.Equal(rest, tc.rest) || live != tc.live {
			t.Errorf("takeLive(%q, env %q) = %q, %v; want %q, %v", tc.args, tc.env, rest, live, tc.rest, tc.live)
		}
	}
}
