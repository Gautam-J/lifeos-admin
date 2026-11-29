// Package backfill sets the list and the sort order of the to-dos that
// existed before the app, once, from the Things export.
package backfill

import (
	"context"
	"encoding/csv"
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

// Things sets list and sort_order in one transaction, and it can run again
// with the same result.
//
// For a to-do with source "things" and source_key = a row's UUID: list is
// inbox, anytime or someday from Start, except that Start 2 with a start_on
// after today (a "YYYY-MM-DD" date) is anytime, as Things shows it as
// scheduled; sort_order is Index. For any other source, list is inbox when
// the to-do has no area and no project, else anytime.
//
// It leaves updated_at as it is: this is not an edit by the user.
func Things(ctx context.Context, db *pgxpool.Pool, rows []ThingsRow, today string) (Result, error) {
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

	if _, err := tx.Exec(ctx, `alter table public.todos disable trigger touch`); err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	var res Result
	err = tx.QueryRow(ctx, `
		with changed as (
		  update public.todos t set sort_order = s.idx,
		    list = case when s.start = 0 then 'inbox'
		                when s.start = 2 and not coalesce(t.start_on > $4::date, false) then 'someday'
		                else 'anytime' end
		  from unnest($1::text[], $2::int[], $3::float8[]) as s(uuid, start, idx)
		  where t.source = 'things' and t.source_key = s.uuid
		  returning t.list)
		select count(*), count(*) filter (where list = 'inbox'),
		       count(*) filter (where list = 'anytime'), count(*) filter (where list = 'someday')
		from changed`, uuids, starts, indexes, today).
		Scan(&res.Matched, &res.Inbox, &res.Anytime, &res.Someday)
	if err != nil {
		return Result{}, fmt.Errorf("backfill: things: %w", err)
	}
	err = tx.QueryRow(ctx, `
		with changed as (
		  update public.todos set
		    list = case when area_id is null and project_id is null then 'inbox' else 'anytime' end
		  where source <> 'things'
		  returning list)
		select count(*) filter (where list = 'inbox'), count(*) filter (where list = 'anytime') from changed`).
		Scan(&res.OtherInbox, &res.OtherAnytime)
	if err != nil {
		return Result{}, fmt.Errorf("backfill: other sources: %w", err)
	}
	if _, err := tx.Exec(ctx, `alter table public.todos enable trigger touch`); err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("backfill: %w", err)
	}
	return res, nil
}
