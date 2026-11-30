package main

import (
	"context"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

func TestRequireEnv(t *testing.T) {
	names := []string{"LIFEOS_DATABASE_URL", "CF_ACCESS_TEAM", "LIFEOS_AUD", "LIFEOS_NTFY_TOKEN", "LIFEOS_HOOK_KEY"}
	getenv := func(set map[string]string) func(string) string {
		return func(name string) string { return set[name] }
	}

	t.Run("all set", func(t *testing.T) {
		got, err := requireEnv(getenv(map[string]string{
			"LIFEOS_DATABASE_URL": "postgres://db", "CF_ACCESS_TEAM": "team", "LIFEOS_AUD": "aud", "LIFEOS_NTFY_TOKEN": "tk", "LIFEOS_HOOK_KEY": "hk",
		}), names...)
		if err != nil {
			t.Fatalf("requireEnv: %v", err)
		}
		if want := []string{"postgres://db", "team", "aud", "tk", "hk"}; !slices.Equal(got, want) {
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
			"LIFEOS_DATABASE_URL": "postgres://db", "CF_ACCESS_TEAM": "", "LIFEOS_AUD": "aud", "LIFEOS_NTFY_TOKEN": "tk", "LIFEOS_HOOK_KEY": "hk",
		}), names...)
		if err == nil {
			t.Fatal("no error")
		}
		if !strings.Contains(err.Error(), "CF_ACCESS_TEAM") {
			t.Errorf("error %q does not name CF_ACCESS_TEAM", err)
		}
		for _, name := range []string{"LIFEOS_DATABASE_URL", "LIFEOS_AUD", "LIFEOS_NTFY_TOKEN", "LIFEOS_HOOK_KEY"} {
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

// testURL returns a URL of the database that pool is connected to.
func testURL(pool *pgxpool.Pool) string {
	c := pool.Config().ConnConfig
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, strconv.Itoa(int(c.Port))),
		Path:     "/" + c.Database,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

// returnsWithin runs f and fails the test when it does not return in 2 s: a
// connection that is never released makes pool.Close wait for ever.
func returnsWithin(t *testing.T, f func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- f() }()
	select {
	case err := <-done:
		return err
	case <-time.After(2 * time.Second):
		t.Fatal("the command did not return within 2 s (a connection is not released)")
		return nil
	}
}

// With --live the check of the schema dryrun is skipped, but its row must be
// read all the same: an unread row keeps its connection, and pool.Close
// waits for it for ever.
func TestRefuseUnlessDryrunReleasesTheConnection(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	_ = returnsWithin(t, func() error {
		_ = refuseUnlessDryrun(pool.QueryRow(ctx, dryrunQuery), true)
		pool.Close()
		return nil
	})
}

func TestBackfillThingsLiveReturnsAndReportsErrors(t *testing.T) {
	pool := testdb.New(t)
	t.Setenv("LIFEOS_MIGRATE_DATABASE_URL", testURL(pool))
	csvPath := filepath.Join(t.TempDir(), "things.csv")
	if err := os.WriteFile(csvPath, []byte("uuid,start,index\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := returnsWithin(t, func() error { return backfillThings([]string{"--live", csvPath}) }); err != nil {
		t.Fatalf("first run: %v", err)
	}
	// The second run is refused: its error must come back, not hang.
	err := returnsWithin(t, func() error { return backfillThings([]string{"--live", csvPath}) })
	if err == nil || !strings.Contains(err.Error(), "--again") {
		t.Fatalf("second run error = %v, want one that names --again", err)
	}
	if err := returnsWithin(t, func() error { return backfillThings([]string{"--live", "--again", csvPath}) }); err != nil {
		t.Fatalf("run with --again: %v", err)
	}
}

func TestMigrateLiveReturns(t *testing.T) {
	pool := testdb.New(t)
	t.Setenv("LIFEOS_MIGRATE_DATABASE_URL", testURL(pool))
	for _, args := range [][]string{{"--live"}, {"--live", "down"}} {
		if err := returnsWithin(t, func() error { return migrate(args) }); err != nil {
			t.Fatalf("migrate %v: %v", args, err)
		}
	}
}

func writeExport(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "repeats.json")
	if err := os.WriteFile(path, []byte(`{"templates": [], "instances": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// The port check comes before any connection: the host does not resolve,
// so only the check can give an error that names --live.
func TestImportRepeatsRefusesLivePort(t *testing.T) {
	t.Setenv("LIFEOS_MIGRATE_DATABASE_URL", "postgres://u:pw@nohost.invalid:5432/postgres")
	err := importRepeats([]string{writeExport(t)})
	if err == nil || !strings.Contains(err.Error(), "--live") {
		t.Fatalf("err = %v, want the refusal that names --live", err)
	}
}

// The second layer: a database without the schema dryrun is refused unless
// --live; with it, or with --live, the import runs and returns.
func TestImportRepeatsNeedsDryrunOrLive(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	t.Setenv("LIFEOS_MIGRATE_DATABASE_URL", testURL(admin))
	path := writeExport(t)
	err := returnsWithin(t, func() error { return importRepeats([]string{path}) })
	if err == nil || !strings.Contains(err.Error(), "dryrun") {
		t.Fatalf("no schema dryrun: err = %v, want the refusal", err)
	}
	if err := returnsWithin(t, func() error { return importRepeats([]string{path, "--live"}) }); err != nil {
		t.Fatalf("--live: %v", err)
	}
	if _, err := admin.Exec(context.Background(), `create schema dryrun`); err != nil {
		t.Fatal(err)
	}
	if err := returnsWithin(t, func() error { return importRepeats([]string{path}) }); err != nil {
		t.Fatalf("dry-run copy: %v", err)
	}
}
