package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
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
		pgport    string
		live      bool
		refused   bool
	}{
		{"live port", "postgres://u:pw@127.0.0.1:5432/postgres", "", false, true},
		{"default port is 5432", "postgres://u:pw@127.0.0.1/postgres", "", false, true},
		{"session pooler", "postgres://u.tenant:pw@127.0.0.1:5435/postgres", "", false, true},
		{"transaction pooler", "postgres://u.tenant:pw@127.0.0.1:6543/postgres", "", false, true},
		{"PGPORT, no port in the URL", "postgres://u:pw@127.0.0.1/postgres", "5435", false, true},
		{"PGPORT, key/value form", "host=127.0.0.1 user=u dbname=postgres password=pw", "6543", false, true},
		{"key/value form", "host=127.0.0.1 port=5432 user=u dbname=postgres password=pw", "", false, true},
		{"key/value form, pooler", "host=127.0.0.1 port=5435 user=u dbname=postgres password=pw", "", false, true},
		{"second host on 5432", "postgres://u:pw@127.0.0.1:5499,127.0.0.1:5432/postgres", "", false, true},
		{"second host on 6543", "postgres://u:pw@127.0.0.1:5499,127.0.0.1:6543/postgres", "", false, true},
		{"live, allowed", "postgres://u:pw@127.0.0.1:5432/postgres", "", true, false},
		{"pooler, allowed", "postgres://u:pw@127.0.0.1:5435/postgres", "", true, false},
		{"dry-run port", "postgres://u:pw@127.0.0.1:5499/postgres", "", false, false},
		{"test port", "postgres://u:pw@127.0.0.1:5433/postgres", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PGPORT", tc.pgport)
			err := refuseLive(tc.url, tc.live)
			if (err != nil) != tc.refused {
				t.Fatalf("refuseLive error = %v, want refused = %v", err, tc.refused)
			}
			if err != nil && strings.Contains(err.Error(), "pw") {
				t.Errorf("error %q shows the password", err)
			}
		})
	}
	err := refuseLive("postgres://u:pw@bad host:5499/postgres", false)
	if err == nil {
		t.Error("an unparsable URL is not refused")
	} else if strings.Contains(err.Error(), "pw") {
		t.Errorf("error %q shows the password", err)
	}
}

// Only the flag unlocks live: nothing set in a shell does.
func TestTakeFlag(t *testing.T) {
	t.Setenv("LIFEOS_I_MEAN_LIVE", "1")
	for _, tc := range []struct {
		args  []string
		rest  []string
		found bool
	}{
		{[]string{"down"}, []string{"down"}, false},
		{[]string{"--live"}, []string{}, true},
		{[]string{"x.csv", "--live"}, []string{"x.csv"}, true},
		{[]string{"--live", "x.csv", "--live"}, []string{"x.csv"}, true},
	} {
		rest, found := takeFlag(tc.args, "--live")
		if !slices.Equal(rest, tc.rest) || found != tc.found {
			t.Errorf("takeFlag(%q) = %q, %v; want %q, %v", tc.args, rest, found, tc.rest, tc.found)
		}
	}
}

// The second layer: the server itself says it is a dry-run copy.
func TestRefuseUnlessDryrun(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	check := func(live bool) error { return refuseUnlessDryrun(db.QueryRowContext(ctx, dryrunQuery), live) }

	if err := check(false); err == nil {
		t.Error("a database with no schema dryrun is not refused")
	}
	if err := check(true); err != nil {
		t.Errorf("--live: %v", err)
	}
	if _, err := db.Exec(`create schema dryrun`); err != nil {
		t.Fatal(err)
	}
	if err := check(false); err != nil {
		t.Errorf("a database with schema dryrun is refused: %v", err)
	}
}
