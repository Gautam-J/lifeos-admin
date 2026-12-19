// Command lifeos-admin serves the to-do app of LifeOS and keeps its data in
// Postgres.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/backfill"
	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/habits"
	"github.com/Gautam-J/lifeos-admin/internal/hook"
	"github.com/Gautam-J/lifeos-admin/internal/journal"
	"github.com/Gautam-J/lifeos-admin/internal/reminders"
	"github.com/Gautam-J/lifeos-admin/internal/todos"
	"github.com/Gautam-J/lifeos-admin/internal/web"
	"github.com/Gautam-J/lifeos-admin/migrations"
	webui "github.com/Gautam-J/lifeos-admin/web"
)

const listenAddr = "127.0.0.1:8600"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "serve":
		err = serve()
	case "migrate":
		err = migrate(os.Args[2:])
	case "backfill-things":
		err = backfillThings(os.Args[2:])
	case "import-repeats":
		err = importRepeats(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "lifeos-admin: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "lifeos-admin %s: %v\n", os.Args[1], err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: lifeos-admin <command>")
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "  serve          serve the app on "+listenAddr)
	fmt.Fprintln(os.Stderr, "  migrate        apply the migrations to LIFEOS_MIGRATE_DATABASE_URL")
	fmt.Fprintln(os.Stderr, "  migrate down   revert the newest migration")
	fmt.Fprintln(os.Stderr, "  backfill-things <csv> [--again]")
	fmt.Fprintln(os.Stderr, "                 set list and sort_order from the CSV of scripts/things_export.py;")
	fmt.Fprintln(os.Stderr, "                 it runs once, and --again runs it one more time")
	fmt.Fprintln(os.Stderr, "  import-repeats <json>")
	fmt.Fprintln(os.Stderr, "                 give the Things repeat templates their rules from the JSON of")
	fmt.Fprintln(os.Stderr, "                 scripts/things_repeats.py; a second run changes nothing")
	fmt.Fprintln(os.Stderr, "                 (migrate, backfill-things and import-repeats refuse the live database, port 5432,")
	fmt.Fprintln(os.Stderr, "                 5435 or 6543, and any database without a schema dryrun,")
	fmt.Fprintln(os.Stderr, "                 unless given --live)")
}

// requireEnv returns the values of the named variables, in order. It fails
// when one is empty, and the error names each empty one.
func requireEnv(getenv func(string) string, names ...string) ([]string, error) {
	values := make([]string, len(names))
	var missing []string
	for i, name := range names {
		values[i] = getenv(name)
		if values[i] == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}
	return values, nil
}

// envOr returns the value of the named variable, or def when it is empty.
func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// journalClient returns the Outline client of the journal, or nil when
// LIFEOS_OUTLINE_TOKEN is not set: then the journal endpoint answers 503.
func journalClient() *journal.Client {
	token := os.Getenv("LIFEOS_OUTLINE_TOKEN")
	if token == "" {
		return nil
	}
	return &journal.Client{URL: envOr("LIFEOS_OUTLINE_URL", "http://127.0.0.1:8500"), Token: token}
}

func serve() error {
	env, err := requireEnv(os.Getenv, "LIFEOS_DATABASE_URL", "CF_ACCESS_TEAM", "LIFEOS_AUD", "LIFEOS_NTFY_TOKEN", "LIFEOS_HOOK_KEY")
	if err != nil {
		return err
	}
	databaseURL, team, aud, ntfyToken := env[0], env[1], env[2], env[3]
	// The error does not hold the value: it is a secret.
	hookKey, err := hook.ParseKey(env[4])
	if err != nil {
		return fmt.Errorf("LIFEOS_HOOK_KEY: %w", err)
	}
	ntfyURL := envOr("LIFEOS_NTFY_URL", "http://127.0.0.1:2586")
	ntfyTopic := envOr("LIFEOS_NTFY_TOPIC", "lifeos-reminders")
	publicURL := envOr("LIFEOS_PUBLIC_URL", "https://lifeos.neoquant.trade")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("database: %w", err)
	}

	hub := events.NewHub(25 * time.Second)
	listenCtx, stopListen := context.WithCancel(ctx)
	defer stopListen()
	go events.Listen(listenCtx, pool, hub)
	// Deferred after pool.Close, so it runs first: the loops are over before
	// the pool closes.
	loopDone := make(chan struct{})
	go func() {
		defer close(loopDone)
		reminders.Run(listenCtx, pool, reminders.NewNtfy(ntfyURL, ntfyTopic, ntfyToken, publicURL, hookKey), 30*time.Second, time.Now)
	}()
	svc := todos.NewService(pool, time.Now)
	copiesDone := make(chan struct{})
	go func() {
		defer close(copiesDone)
		todos.RunCopies(listenCtx, svc, time.Minute)
	}()
	defer func() {
		stopListen()
		<-loopDone
		<-copiesDone
	}()
	handler := web.NewRouter(web.Deps{
		Check:   access.NewCheck("https://"+team+".cloudflareaccess.com", aud),
		Static:  webui.Dist(),
		Events:  hub,
		Todos:   svc,
		HookKey: hookKey,
		Journal: journalClient(),
		Habits:  habits.NewService(pool, time.Now),
	})

	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	// The event streams never end by themselves: Shutdown cancels their
	// requests, so that it does not wait for them.
	streams, endStreams := context.WithCancel(context.Background())
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return streams },
	}
	server.RegisterOnShutdown(endStreams)
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	slog.Info("lifeos-admin is listening", "addr", listener.Addr().String())

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// migrateDirection reads the arguments after "migrate": none means up, "down"
// means revert one step.
func migrateDirection(args []string) (down bool, err error) {
	switch {
	case len(args) == 0:
		return false, nil
	case len(args) == 1 && args[0] == "down":
		return true, nil
	}
	return false, fmt.Errorf("unexpected arguments %q; use \"migrate\" or \"migrate down\"", args)
}

// takeFlag removes the flag from args and reports whether it was there.
func takeFlag(args []string, flag string) (rest []string, found bool) {
	rest = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == flag })
	return rest, len(rest) < len(args)
}

// liveProxyPorts are the ports on this host that reach the live database:
// the server itself (5432) and the session (5435) and transaction (6543)
// ports of the supabase pooler. A dry run uses another port.
var liveProxyPorts = []uint16{5432, 5435, 6543}

// refuseLive fails when databaseURL points at one of liveProxyPorts (also
// when the URL leaves the port out and PGPORT does too) and live is false.
// It does not put the URL in the error, because the URL holds a password.
// This is the first layer; refuseUnlessDryrun asks the server.
func refuseLive(databaseURL string, live bool) error {
	cfg, err := pgconn.ParseConfig(databaseURL)
	if err != nil {
		return errors.New("cannot read LIFEOS_MIGRATE_DATABASE_URL")
	}
	if live {
		return nil
	}
	for _, c := range append([]*pgconn.FallbackConfig{{Port: cfg.Port}}, cfg.Fallbacks...) {
		if slices.Contains(liveProxyPorts, c.Port) {
			return fmt.Errorf("LIFEOS_MIGRATE_DATABASE_URL points at port %d, which reaches the live database; pass --live to run it there", c.Port)
		}
	}
	return nil
}

// dryrunQuery asks a database whether it is a dry-run copy: scripts/dryrun.sh
// creates the schema dryrun in the copy, and the live database has none.
const dryrunQuery = `select to_regnamespace('dryrun') is not null`

// refuseUnlessDryrun is the second layer, whatever the port: it fails unless
// the row of dryrunQuery says the database has the schema dryrun, or live is
// true. It runs before the first write. It always reads the row, also with
// live: an unread row keeps its connection, and pool.Close waits for it for ever.
func refuseUnlessDryrun(row interface{ Scan(dest ...any) error }, live bool) error {
	var isCopy bool
	if err := row.Scan(&isCopy); err != nil {
		return fmt.Errorf("database: %w", err)
	}
	if !isCopy && !live {
		return errors.New("the database has no schema dryrun, so it is not a dry-run copy; pass --live to run it on the live database")
	}
	return nil
}

func migrate(args []string) error {
	args, live := takeFlag(args, "--live")
	down, err := migrateDirection(args)
	if err != nil {
		return err
	}
	env, err := requireEnv(os.Getenv, "LIFEOS_MIGRATE_DATABASE_URL")
	if err != nil {
		return err
	}
	if err := refuseLive(env[0], live); err != nil {
		return err
	}
	db, err := sql.Open("pgx", env[0])
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := refuseUnlessDryrun(db.QueryRowContext(ctx, dryrunQuery), live); err != nil {
		return err
	}
	if down {
		result, err := migrations.Down(ctx, db)
		if err != nil {
			return err
		}
		fmt.Printf("reverted %d %s\n", result.Source.Version, result.Source.Path)
		return nil
	}
	results, err := migrations.Up(ctx, db)
	if err != nil {
		return err
	}
	for _, r := range results {
		fmt.Printf("applied %d %s\n", r.Source.Version, r.Source.Path)
	}
	if len(results) == 0 {
		fmt.Println("nothing to apply")
	}
	return nil
}

func backfillThings(args []string) error {
	args, live := takeFlag(args, "--live")
	args, again := takeFlag(args, "--again")
	if len(args) != 1 {
		return errors.New("usage: lifeos-admin backfill-things <csv> [--again] [--live]")
	}
	env, err := requireEnv(os.Getenv, "LIFEOS_MIGRATE_DATABASE_URL")
	if err != nil {
		return err
	}
	if err := refuseLive(env[0], live); err != nil {
		return err
	}
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	rows, err := backfill.ReadCSV(f)
	f.Close()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, env[0])
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()
	if err := refuseUnlessDryrun(pool.QueryRow(ctx, dryrunQuery), live); err != nil {
		return err
	}
	res, err := backfill.Things(ctx, pool, rows, again)
	if err != nil {
		return err
	}
	fmt.Printf("csv rows %d\n%+v\n", len(rows), res)
	return nil
}

func importRepeats(args []string) error {
	args, live := takeFlag(args, "--live")
	if len(args) != 1 {
		return errors.New("usage: lifeos-admin import-repeats <json> [--live]")
	}
	env, err := requireEnv(os.Getenv, "LIFEOS_MIGRATE_DATABASE_URL")
	if err != nil {
		return err
	}
	if err := refuseLive(env[0], live); err != nil {
		return err
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	var export todos.ThingsRepeats
	if err := json.Unmarshal(raw, &export); err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, env[0])
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()
	if err := refuseUnlessDryrun(pool.QueryRow(ctx, dryrunQuery), live); err != nil {
		return err
	}
	res, err := todos.ImportRepeats(ctx, pool, export, todos.Today(time.Now()))
	if err != nil {
		return err
	}
	fmt.Printf("templates %d, copies %d\n%+v\n", len(export.Templates), len(export.Instances), res)
	return nil
}
