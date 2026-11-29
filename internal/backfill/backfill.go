// Package backfill sets the list and the sort order of the to-dos that
// existed before the app, once, from the Things export.
package backfill

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ThingsRow is one to-do of the Things database (TMTask, type 0).
type ThingsRow struct {
	UUID  string
	Start int // 0 inbox, 1 anytime, 2 someday
	Index float64
}

// Result counts what Things changed. Matched is Inbox + Anytime + Someday.
type Result struct {
	Matched, Inbox, Anytime, Someday, OtherInbox, OtherAnytime int
}

// ReadCSV reads the file of scripts/things_export.py: a header
// "uuid,start,index" and one row per to-do.
func ReadCSV(r io.Reader) ([]ThingsRow, error) {
	records, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("backfill: read csv: %w", err)
	}
	if len(records) == 0 || len(records[0]) != 3 || records[0][0] != "uuid" || records[0][1] != "start" || records[0][2] != "index" {
		return nil, errors.New("backfill: csv must start with the header uuid,start,index")
	}
	rows := make([]ThingsRow, 0, len(records)-1)
	for i, rec := range records[1:] {
		start, err := strconv.Atoi(rec[1])
		if err != nil {
			return nil, fmt.Errorf("backfill: csv line %d: start: %w", i+2, err)
		}
		index, err := strconv.ParseFloat(rec[2], 64)
		if err != nil {
			return nil, fmt.Errorf("backfill: csv line %d: index: %w", i+2, err)
		}
		rows = append(rows, ThingsRow{rec[0], start, index})
	}
	return rows, nil
}

// Things sets list and sort_order in one transaction.
//
// For a to-do with source "things" and source_key = a row's UUID: list is
// inbox, anytime or someday from Start, except that Start 2 with a start_on
// is anytime, whatever the date (the to-do is scheduled in Things, and its
// start_on puts it in Upcoming); sort_order is Index. For any other source
// whose list is still the default inbox, list is anytime when the to-do has an
// area or a project. Other lists stay as a writer set them. Result counts the
// to-dos of other sources by the list they end in.
//
// It runs once: lifeos_admin.backfill_runs, which it creates if needed, holds
// a row for each run, and it refuses to run again unless again is true. The
// check and the row are in the transaction of the updates, behind a table
// lock, so a failed run leaves no row and two runs cannot both pass. It leaves
// updated_at as it is: this is not an edit by the user.
func Things(ctx context.Context, db *pgxpool.Pool, rows []ThingsRow, again bool) (Result, error) {
	uuids := make([]string, len(rows))
	starts := make([]int32, len(rows))
	indexes := make([]float64, len(rows))
	for i, r := range rows {
		if r.Start < 0 || r.Start > 2 {
			return Result{}, fmt.Errorf("backfill: to-do %s has start %d; want 0, 1 or 2", r.UUID, r.Start)
		}
		uuids[i], starts[i], indexes[i] = r.UUID, int32(r.Start), r.Index
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	defer tx.Rollback(ctx)

	// Give up after 5 s instead of queueing every request behind a lock on todos.
	for _, q := range []string{
		`set local lock_timeout = '5s'`,
		`create table if not exists lifeos_admin.backfill_runs (
		   id bigint generated always as identity primary key,
		   ran_at timestamptz not null default now(),
		   csv_rows int not null,
		   result jsonb not null)`,
		`lock table lifeos_admin.backfill_runs in exclusive mode`,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return Result{}, fmt.Errorf("backfill: %w", err)
		}
	}
	var previous int
	if err := tx.QueryRow(ctx, `select count(*) from lifeos_admin.backfill_runs`).Scan(&previous); err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	if previous > 0 && !again {
		return Result{}, fmt.Errorf("backfill: it already ran %d time(s) (lifeos_admin.backfill_runs); nothing changed. Pass --again to run it once more", previous)
	}

	if _, err := tx.Exec(ctx, `alter table public.todos disable trigger touch`); err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	var res Result
	err = tx.QueryRow(ctx, `
		with changed as (
		  update public.todos t set sort_order = s.idx,
		    list = case when s.start = 0 then 'inbox'
		                when s.start = 2 and t.start_on is null then 'someday'
		                else 'anytime' end
		  from unnest($1::text[], $2::int[], $3::float8[]) as s(uuid, start, idx)
		  where t.source = 'things' and t.source_key = s.uuid
		  returning t.list)
		select count(*), count(*) filter (where list = 'inbox'),
		       count(*) filter (where list = 'anytime'), count(*) filter (where list = 'someday')
		from changed`, uuids, starts, indexes).
		Scan(&res.Matched, &res.Inbox, &res.Anytime, &res.Someday)
	if err != nil {
		return Result{}, fmt.Errorf("backfill: things: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		update public.todos set list = 'anytime'
		where source <> 'things' and list = 'inbox' and (area_id is not null or project_id is not null)`); err != nil {
		return Result{}, fmt.Errorf("backfill: other sources: %w", err)
	}
	err = tx.QueryRow(ctx, `
		select count(*) filter (where list = 'inbox'), count(*) filter (where list = 'anytime')
		from public.todos where source <> 'things'`).Scan(&res.OtherInbox, &res.OtherAnytime)
	if err != nil {
		return Result{}, fmt.Errorf("backfill: other sources: %w", err)
	}
	if _, err := tx.Exec(ctx, `alter table public.todos enable trigger touch`); err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	recorded, err := json.Marshal(res)
	if err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	if _, err := tx.Exec(ctx, `insert into lifeos_admin.backfill_runs (csv_rows, result) values ($1, $2)`, len(rows), recorded); err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	return res, nil
}
