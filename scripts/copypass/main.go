// Command copypass runs one pass of the repeat copies (todos.MakeCopies) on
// the dry-run copy, as if it were the given instant. scripts/dryrun-r2.sh
// uses it to show which copies the first pass after go-live makes.
//
// Usage: LIFEOS_DRYRUN_URL=<url> go run ./scripts/copypass <RFC 3339 instant>
//
// It writes, so it refuses the live ports and any database without the
// schema dryrun. It has no --live: it never runs on the live database.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/todos"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: LIFEOS_DRYRUN_URL=<url> copypass <RFC 3339 instant>")
	}
	now, err := time.Parse(time.RFC3339, os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(os.Getenv("LIFEOS_DRYRUN_URL"))
	if err != nil {
		log.Fatal("cannot read LIFEOS_DRYRUN_URL")
	}
	if p := cfg.ConnConfig.Port; slices.Contains([]uint16{5432, 5435, 6543}, p) {
		log.Fatalf("LIFEOS_DRYRUN_URL points at port %d, which reaches the live database", p)
	}
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	var isCopy bool
	if err := pool.QueryRow(ctx, `select to_regnamespace('dryrun') is not null`).Scan(&isCopy); err != nil {
		log.Fatal(err)
	}
	if !isCopy {
		log.Fatal("the database has no schema dryrun, so it is not a dry-run copy")
	}
	made, skipped, err := todos.NewService(pool, func() time.Time { return now }).MakeCopies(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("made %d, skipped %d\n", made, skipped)
}
