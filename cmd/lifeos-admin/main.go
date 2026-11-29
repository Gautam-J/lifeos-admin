// Command lifeos-admin serves the to-do app of LifeOS and keeps its data in
// Postgres.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/web"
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
		err = migrate()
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
	fmt.Fprintln(os.Stderr, "  serve     serve the app on "+listenAddr)
	fmt.Fprintln(os.Stderr, "  migrate   apply the migrations to LIFEOS_MIGRATE_DATABASE_URL")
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

func serve() error {
	env, err := requireEnv(os.Getenv, "LIFEOS_DATABASE_URL", "CF_ACCESS_TEAM", "LIFEOS_AUD")
	if err != nil {
		return err
	}
	databaseURL, team, aud := env[0], env[1], env[2]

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

	handler := web.NewRouter(web.Deps{
		Check:  access.NewCheck("https://"+team+".cloudflareaccess.com", aud),
		Static: webui.Dist(),
		Events: events.NewHub(25 * time.Second),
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

// migrate has nothing to apply until the first migration exists.
func migrate() error {
	return errors.New("no migrations yet")
}
