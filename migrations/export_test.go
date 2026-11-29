package migrations

import (
	"context"
	"database/sql"
)

// UpTo applies the migrations up to and including version, and no further,
// so tests of one migration do not break when a newer one is added.
func UpTo(ctx context.Context, db *sql.DB, version int64) error {
	p, err := provider(ctx, db)
	if err != nil {
		return err
	}
	_, err = p.UpTo(ctx, version)
	return err
}

// DownTo reverts every migration newer than version.
func DownTo(ctx context.Context, db *sql.DB, version int64) error {
	p, err := provider(ctx, db)
	if err != nil {
		return err
	}
	_, err = p.DownTo(ctx, version)
	return err
}
