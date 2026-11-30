package todos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/repeats"
)

// ThingsRepeats is the JSON of scripts/things_repeats.py: the open repeat
// templates of a Things export and their open copies.
type ThingsRepeats struct {
	Templates []struct {
		UUID     string         `json:"uuid"`
		Rule     map[string]any `json:"rule"`     // the plist rt1_recurrenceRule
		Next     int64          `json:"next"`     // packed date, repeats.ThingsDate
		Reminder *int64         `json:"reminder"` // packed time, repeats.ThingsTime
		Paused   bool           `json:"paused"`
	} `json:"templates"`
	Instances []struct {
		UUID     string `json:"uuid"`
		Template string `json:"template"` // the template's uuid
	} `json:"instances"`
}

// ImportResult counts the rules inserted, the templates that had one
// already, and the copies linked to their template.
type ImportResult struct{ Inserted, Skipped, Linked int }

// ImportRepeats gives each Things template its recurrences row and links
// the open copies, in one transaction (decisions 35, 36). Every rule is
// mapped before anything is written: a rule it cannot map, or a template
// that is not in the database, stops it with nothing written. A second run
// changes nothing: existing rules and links stay as they are. The first
// copy comes on the first date on or after today in the phase of Things'
// next date, so no copy is back-dated.
func ImportRepeats(ctx context.Context, pool *pgxpool.Pool, export ThingsRepeats, today string) (ImportResult, error) {
	rules := make([]repeats.Rule, len(export.Templates))
	for i, tp := range export.Templates {
		r, err := repeats.FromThings(tp.Rule, repeats.ThingsDate(tp.Next))
		if err != nil {
			return ImportResult{}, fmt.Errorf("import: template %s: %w", tp.UUID, err)
		}
		rules[i] = r
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return ImportResult{}, fmt.Errorf("import: %w", err)
	}
	defer tx.Rollback(ctx)
	// Give up after 5 s instead of queueing every request behind a lock on todos.
	if _, err := tx.Exec(ctx, `set local lock_timeout = '5s'`); err != nil {
		return ImportResult{}, fmt.Errorf("import: %w", err)
	}
	var res ImportResult
	var done [][]any // logged after the commit
	ids := map[string]int64{}
	for i, tp := range export.Templates {
		var id int64
		err := tx.QueryRow(ctx, `select id from public.todos
			where source = 'things' and source_key = $1 and repeat_rule is not null`, tp.UUID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportResult{}, fmt.Errorf("import: template %s is not in the database (source things, with a repeat_rule)", tp.UUID)
		} else if err != nil {
			return ImportResult{}, fmt.Errorf("import: template %s: %w", tp.UUID, err)
		}
		ids[tp.UUID] = id
		var remind *string
		if tp.Reminder != nil {
			s := repeats.ThingsTime(*tp.Reminder)
			remind = &s
		}
		r, next := rules[i], repeats.ThingsDate(tp.Next)
		first := repeats.First(r, next, today)
		tag, err := tx.Exec(ctx, `insert into public.recurrences
			(todo_id, unit, every, weekdays, month_day, nth, month, anchor_on, next_on, remind_time, paused, source)
			values ($1, $2, $3, $4, $5, $6, $7, $8::text::date, $9::text::date, $10::text::time, $11, 'things')
			on conflict (todo_id) do nothing`,
			id, r.Unit, r.Every, r.Weekdays, r.MonthDay, r.Nth, r.Month, next, first, remind, tp.Paused)
		if err != nil {
			return ImportResult{}, fmt.Errorf("import: template %s: %w", tp.UUID, err)
		}
		rule, _ := json.Marshal(r)
		line := []any{"uuid", tp.UUID, "todo", id, "rule", string(rule), "things_next", next,
			"remind_time", deref(remind), "paused", tp.Paused}
		if tag.RowsAffected() == 1 {
			res.Inserted++
			line = append(line, "next_on", first)
		} else {
			res.Skipped++
			line = append(line, "skipped", "it has a rule already")
		}
		done = append(done, line)
	}

	// Linking a copy is not an edit by the user: updated_at stays.
	if _, err := tx.Exec(ctx, `alter table public.todos disable trigger touch`); err != nil {
		return ImportResult{}, fmt.Errorf("import: %w", err)
	}
	for _, in := range export.Instances {
		tpl, ok := ids[in.Template]
		if !ok {
			return ImportResult{}, fmt.Errorf("import: copy %s: its template %s is not an open template of the export", in.UUID, in.Template)
		}
		tag, err := tx.Exec(ctx, `update public.todos set repeat_of = $2
			where source = 'things' and source_key = $1 and repeat_of is null`, in.UUID, tpl)
		if err != nil {
			return ImportResult{}, fmt.Errorf("import: copy %s: %w", in.UUID, err)
		}
		res.Linked += int(tag.RowsAffected())
	}
	if _, err := tx.Exec(ctx, `alter table public.todos enable trigger touch`); err != nil {
		return ImportResult{}, fmt.Errorf("import: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return ImportResult{}, fmt.Errorf("import: %w", err)
	}
	for _, d := range done {
		slog.Info("import: template", d...)
	}
	return res, nil
}
