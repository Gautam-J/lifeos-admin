// Package migrations holds the goose SQL migrations of lifeos-admin and
// applies them. The baseline (the tables of the live database) is not here:
// it already exists in production, and tests load it from internal/testdb.
package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

//go:embed *.sql
var files embed.FS

// The goose table lives in the schema of the app, not in public.
const table = "lifeos_admin.goose_db_version"

func provider(ctx context.Context, db *sql.DB) (*goose.Provider, error) {
	// The goose table needs its schema before goose can look for it.
	if _, err := db.ExecContext(ctx, "create schema if not exists lifeos_admin"); err != nil {
		return nil, fmt.Errorf("migrations: create schema: %w", err)
	}
	p, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithTableName(table))
	if err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}
	return p, nil
}

// Up applies every migration that db does not have yet. It returns the
// results of the migrations it applied, oldest first.
func Up(ctx context.Context, db *sql.DB) ([]*goose.MigrationResult, error) {
	p, err := provider(ctx, db)
	if err != nil {
		return nil, err
	}
	results, err := p.Up(ctx)
	if err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}
	return results, nil
}

// Down reverts the newest applied migration, and only that one.
func Down(ctx context.Context, db *sql.DB) (*goose.MigrationResult, error) {
	p, err := provider(ctx, db)
	if err != nil {
		return nil, err
	}
	result, err := p.Down(ctx)
	if err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}
	return result, nil
}
