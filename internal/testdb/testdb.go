// Package testdb gives each test its own Postgres database. The databases
// are on the server postgres-test of pi-infra, whose data is in memory, and
// start from the schema of the live database (baseline.sql).
package testdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/Gautam-J/lifeos-admin/migrations"
)

//go:embed baseline.sql
var baselineSQL string

// create makes an empty database with a random name, dropped when the test
// ends, and returns the config to connect to it.
func create(t *testing.T) *pgxpool.Config {
	t.Helper()
	url := os.Getenv("LIFEOS_TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("LIFEOS_TEST_DATABASE_URL is not set; run the tests with `make test`")
	}
	ctx := context.Background()

	server, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("testdb: connect: %v; start the server of the tests with `docker compose up -d postgres-test` in ~/pi-infra", err)
	}
	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		t.Fatalf("testdb: random name: %v", err)
	}
	name := "lifeos_test_" + hex.EncodeToString(suffix)
	if _, err := server.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("testdb: create database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := server.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("testdb: drop database: %v", err)
		}
		server.Close(ctx)
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("testdb: parse url: %v", err)
	}
	cfg.ConnConfig.Database = name
	return cfg
}

// Baseline creates a database that has baseline.sql and no migration, for
// tests of the migrations themselves.
func Baseline(t *testing.T) *sql.DB {
	t.Helper()
	cfg := create(t)
	db := stdlib.OpenDB(*cfg.ConnConfig)
	t.Cleanup(func() { db.Close() })
	// The pgx driver sends a statement without arguments as one simple
	// query, which may hold several commands.
	if _, err := db.ExecContext(context.Background(), baselineSQL); err != nil {
		t.Fatalf("testdb: baseline: %v", err)
	}
	return db
}

// New creates a database with the baseline and every migration, and returns
// a pool whose connections run as the role lifeos_admin, so tests meet the
// same grants and row security as production.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	_, app := NewAdmin(t)
	return app
}

// NewAdmin is New with a second pool on the same database. It returns the
// admin pool, which does not switch role and so can seed data or act as
// another role, and the pool of lifeos_admin.
func NewAdmin(t *testing.T) (admin, app *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	cfg := create(t)

	db := stdlib.OpenDB(*cfg.ConnConfig)
	if _, err := db.ExecContext(ctx, baselineSQL); err != nil {
		t.Fatalf("testdb: baseline: %v", err)
	}
	if _, err := migrations.Up(ctx, db); err != nil {
		t.Fatalf("testdb: migrate: %v", err)
	}
	db.Close()

	admin, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("testdb: open admin pool: %v", err)
	}
	t.Cleanup(admin.Close)

	appCfg := cfg.Copy()
	appCfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, "set role lifeos_admin")
		return err
	}
	app, err = pgxpool.NewWithConfig(ctx, appCfg)
	if err != nil {
		t.Fatalf("testdb: open app pool: %v", err)
	}
	t.Cleanup(app.Close)
	return admin, app
}
