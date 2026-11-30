package todos

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Gautam-J/lifeos-admin/internal/repeats"
)

// Repeat is the rule of a template as the app shows it.
type Repeat struct {
	repeats.Rule
	NextOn     string   `json:"next_on"`
	RemindTime *string  `json:"remind_time"` // "HH:MM" in IST
	Paused     bool     `json:"paused"`
	NextDates  []string `json:"next_dates"`
}

// RepeatInput makes a to-do repeat, or edits a template's rule.
type RepeatInput struct {
	Rule       repeats.Rule `json:"rule"`
	NextOn     string       `json:"next_on"`
	RemindTime *string      `json:"remind_time"`
}

// recurrence is a row of public.recurrences.
type recurrence struct {
	TodoID     int64   `db:"todo_id"`
	Unit       string  `db:"unit"`
	Every      int     `db:"every"`
	Weekdays   []int   `db:"weekdays"`
	MonthDay   *int    `db:"month_day"`
	Nth        *int    `db:"nth"`
	Month      *int    `db:"month"`
	AnchorOn   string  `db:"anchor_on"`
	NextOn     string  `db:"next_on"`
	RemindTime *string `db:"remind_time"`
	Paused     bool    `db:"paused"`
}

const recurrenceSelect = `select r.todo_id, r.unit, r.every, r.weekdays, r.month_day, r.nth, r.month,
	r.anchor_on::text as anchor_on, r.next_on::text as next_on, to_char(r.remind_time, 'HH24:MI') as remind_time, r.paused
	from public.recurrences r `

func (r recurrence) rule() repeats.Rule {
	return repeats.Rule{Unit: r.Unit, Every: r.Every, Weekdays: r.Weekdays, MonthDay: r.MonthDay, Nth: r.Nth, Month: r.Month}
}

func recurrences(ctx context.Context, db querier, sql string, args ...any) ([]recurrence, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[recurrence])
}

// fillRepeats sets Repeat on each to-do of ts that has a rule.
func fillRepeats(ctx context.Context, db querier, ts []Todo) error {
	ids := make([]int64, len(ts))
	for i, t := range ts {
		ids[i] = t.ID
	}
	rs, err := recurrences(ctx, db, recurrenceSelect+"where r.todo_id = any($1)", ids)
	if err != nil {
		return err
	}
	for _, r := range rs {
		i := slices.IndexFunc(ts, func(t Todo) bool { return t.ID == r.TodoID })
		rule := r.rule()
		ts[i].Repeat = &Repeat{Rule: rule, NextOn: r.NextOn, RemindTime: r.RemindTime, Paused: r.Paused,
			NextDates: repeats.Dates(rule, r.AnchorOn, r.NextOn, 3)}
	}
	return nil
}

// withRepeat reads one to-do, with its Repeat when it is a template.
func withRepeat(ctx context.Context, db querier, id int64) (Todo, error) {
	t, err := one(ctx, db, todoSelect("public.todos")+"where t.id = $1", id)
	if err != nil {
		return Todo{}, err
	}
	ts := []Todo{t}
	err = fillRepeats(ctx, db, ts)
	return ts[0], err
}

func dayAfter(d string) string {
	t, _ := time.Parse(time.DateOnly, d)
	return t.AddDate(0, 0, 1).Format(time.DateOnly)
}

// dayAt is day d at hh:mm in IST, or nil without a time.
func dayAt(d string, hhmm *string) *time.Time {
	if hhmm == nil {
		return nil
	}
	at, err := time.ParseInLocation("2006-01-02 15:04", d+" "+*hhmm, ist)
	if err != nil {
		return nil
	}
	u := at.UTC()
	return &u
}

// copied is the log line of a copy, written once its transaction commits.
type copied []any

func logCopies(cs ...copied) {
	for _, c := range cs {
		if c != nil {
			slog.Info("repeats: copy", c...)
		}
	}
}

// copyOn makes the copy of template r for day d, on top of its list, and
// moves next_on to the occurrence after d. The copy's reminder is sent by
// the reminder loop, like any to-do's, unless its time had passed by now:
// then it is marked as notified, so it does not ping late.
func copyOn(ctx context.Context, tx pgx.Tx, r recurrence, d string, skipped int, now time.Time) (copied, error) {
	remind := dayAt(d, r.RemindTime)
	var notified *time.Time
	if remind != nil && remind.Before(now) {
		notified = &now
	}
	var id int64
	err := tx.QueryRow(ctx, `insert into public.todos (title, notes, list, status, area_id, project_id, start_on, remind_at, notified_at, repeat_of, source)
		select t.title, t.notes, 'anytime', 'open', t.area_id, t.project_id, $2::text::date, $3, $4, t.id, 'lifeos-admin'
		from public.todos t where t.id = $1
		returning id`, r.TodoID, d, remind, notified).Scan(&id)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `insert into public.checklist_items (todo_id, title, sort_order)
		select $2, title, sort_order from public.checklist_items where todo_id = $1`, r.TodoID, id); err != nil {
		return nil, err
	}
	next := repeats.First(r.rule(), r.AnchorOn, dayAfter(d))
	if _, err := tx.Exec(ctx, `update public.recurrences set next_on = $2::text::date where todo_id = $1`, r.TodoID, next); err != nil {
		return nil, err
	}
	return copied{"template", r.TodoID, "copy", id, "date", d, "skipped", skipped, "next", next}, nil
}

// latestDue is the latest date of r from next_on to today, and how many
// older ones it skips (decision 30). next_on must be today or earlier.
func latestDue(r recurrence, today string) (d string, skipped int) {
	rule, d := r.rule(), r.NextOn
	for {
		n := repeats.First(rule, r.AnchorOn, dayAfter(d))
		if n == "" || n > today {
			return d, skipped
		}
		d, skipped = n, skipped+1
	}
}

// copyDue makes the one copy of an active template that is due by today:
// on the latest due date, the older ones skipped. c is nil when none is due.
func copyDue(ctx context.Context, tx pgx.Tx, r recurrence, now time.Time) (c copied, skipped int, err error) {
	today := Today(now)
	if r.Paused || r.NextOn > today {
		return nil, 0, nil
	}
	d, skipped := latestDue(r, today)
	c, err = copyOn(ctx, tx, r, d, skipped, now)
	return c, skipped, err
}

// MakeCopies makes the copies that are due, one per template, in one
// transaction. The rows stay locked (skip locked) until the commit, which
// also moves their next_on: a second pass at the same time, or after a
// restart, finds nothing left to copy.
func (s *Service) MakeCopies(ctx context.Context) (made, skipped int, err error) {
	now := s.now()
	today := Today(now)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)
	due, err := recurrences(ctx, tx, recurrenceSelect+`where not r.paused and r.next_on <= $1::text::date
		and exists (select 1 from public.todos t where t.id = r.todo_id
			and t.repeat_rule is not null and t.status = 'open' and not t.trashed)
		order by r.todo_id for update of r skip locked`, today)
	if err != nil {
		return 0, 0, err
	}
	var done []copied
	for _, r := range due {
		c, n, err := copyDue(ctx, tx, r, now)
		if err != nil {
			return 0, 0, err
		}
		if c != nil {
			done, skipped = append(done, c), skipped+n
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	logCopies(done...)
	return len(done), skipped, nil
}

// RunCopies calls MakeCopies at once and then every interval, until ctx ends.
func RunCopies(ctx context.Context, s *Service, every time.Duration) {
	slog.Info("repeats: loop started", "every", every)
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if _, _, err := s.MakeCopies(ctx); err != nil && ctx.Err() == nil {
			slog.Error("repeats: pass failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// SetRepeat makes the open to-do id repeat (it becomes the template, as in
// Things) or edits its rule; copies already made do not change. next_on
// snaps to the rule and becomes its anchor; the first copy comes at once
// when that day has come.
func (s *Service) SetRepeat(ctx context.Context, id int64, in RepeatInput) (Todo, error) {
	rule := in.Rule
	if len(rule.Weekdays) == 0 {
		rule.Weekdays = nil // stored as null, not '{}'
	}
	if err := rule.Validate(); err != nil {
		return Todo{}, invalid("%v", err)
	}
	if _, err := dateArg(&in.NextOn); err != nil {
		return Todo{}, err
	}
	if in.RemindTime != nil {
		if _, err := time.Parse("15:04", *in.RemindTime); err != nil {
			return Todo{}, invalid("time %q is not HH:MM", *in.RemindTime)
		}
	}
	next := repeats.First(rule, in.NextOn, in.NextOn)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Todo{}, err
	}
	defer tx.Rollback(ctx)
	var template, open bool
	// no key update: a copy pass holds a key share on the template (its
	// copy's repeat_of) while it waits for the rule row; for update would deadlock with it.
	err = tx.QueryRow(ctx, `select repeat_rule is not null, status = 'open' and not trashed
		from public.todos where id = $1 for no key update`, id).Scan(&template, &open)
	if errors.Is(err, pgx.ErrNoRows) {
		return Todo{}, ErrNotFound
	} else if err != nil {
		return Todo{}, err
	}
	if !open {
		return Todo{}, invalid("only an open to-do can repeat")
	}
	if !template {
		if _, err := tx.Exec(ctx, `update public.todos set repeat_rule = '{}', start_on = null, remind_at = null,
			today_order = null where id = $1`, id); err != nil {
			return Todo{}, err
		}
	}
	if _, err := tx.Exec(ctx, `insert into public.recurrences
		(todo_id, unit, every, weekdays, month_day, nth, month, anchor_on, next_on, remind_time)
		values ($1, $2, $3, $4, $5, $6, $7, $8::text::date, $8::text::date, $9::text::time)
		on conflict (todo_id) do update set unit = excluded.unit, every = excluded.every, weekdays = excluded.weekdays,
			month_day = excluded.month_day, nth = excluded.nth, month = excluded.month, anchor_on = excluded.anchor_on,
			next_on = excluded.next_on, remind_time = excluded.remind_time`,
		id, rule.Unit, rule.Every, rule.Weekdays, rule.MonthDay, rule.Nth, rule.Month, next, in.RemindTime); err != nil {
		return Todo{}, err
	}
	rs, err := recurrences(ctx, tx, recurrenceSelect+"where r.todo_id = $1", id)
	if err != nil {
		return Todo{}, err
	}
	c, _, err := copyDue(ctx, tx, rs[0], s.now())
	if err != nil {
		return Todo{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Todo{}, err
	}
	logCopies(c)
	return withRepeat(ctx, s.pool, id)
}

// RepeatAction acts on the rule of a template that is not stopped:
// pause, resume, stop (the template goes to the Trash, its copies stay) or
// next_copy (the copy for next_on now, then next_on moves on).
func (s *Service) RepeatAction(ctx context.Context, id int64, typ string) (Todo, error) {
	switch typ {
	case "pause", "resume", "stop", "next_copy":
	default:
		return Todo{}, invalid("repeat action %q", typ)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Todo{}, err
	}
	defer tx.Rollback(ctx)
	rs, err := recurrences(ctx, tx, recurrenceSelect+`where r.todo_id = $1 and exists (select 1 from public.todos t
		where t.id = r.todo_id and t.repeat_rule is not null and not t.trashed) for update of r`, id)
	if err != nil {
		return Todo{}, err
	}
	if len(rs) == 0 {
		return Todo{}, ErrNotFound
	}
	now := s.now()
	r, today := rs[0], Today(now)
	var c copied
	switch typ {
	case "pause":
		_, err = tx.Exec(ctx, `update public.recurrences set paused = true where todo_id = $1`, id)
	case "resume":
		if r.NextOn < today { // no copies for the days it was paused
			r.NextOn = repeats.First(r.rule(), r.AnchorOn, today)
		}
		r.Paused = false
		if _, err = tx.Exec(ctx, `update public.recurrences set paused = false, next_on = $2::text::date where todo_id = $1`, id, r.NextOn); err == nil {
			c, _, err = copyDue(ctx, tx, r, now)
		}
	case "stop":
		_, err = tx.Exec(ctx, `update public.todos set trashed = true where id = $1`, id)
	case "next_copy":
		d, skipped := r.NextOn, 0
		if d <= today { // due: the copy the loop would make, so next_on passes today and the loop makes no second one
			d, skipped = latestDue(r, today)
		}
		c, err = copyOn(ctx, tx, r, d, skipped, now)
	}
	if err != nil {
		return Todo{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Todo{}, err
	}
	logCopies(c)
	return withRepeat(ctx, s.pool, id)
}

// upcoming is list_upcoming plus one projected row per active template at
// its next_on (start_on and remind_at those of the next copy), sorted by
// date then sort_order, and then the paused templates without a date.
func (s *Service) upcoming(ctx context.Context, today string) ([]Todo, error) {
	ts, err := collect(ctx, s.pool, listSelect("lifeos_admin.list_upcoming($1::text::date)"), today)
	if err != nil {
		return nil, err
	}
	tpls, err := collect(ctx, s.pool, todoSelect("public.todos")+`join public.recurrences r on r.todo_id = t.id
		where t.repeat_rule is not null and t.status = 'open' and not t.trashed
			and (r.paused or r.next_on > $1::text::date)
		order by t.sort_order, t.id`, today)
	if err != nil {
		return nil, err
	}
	if err := fillRepeats(ctx, s.pool, tpls); err != nil {
		return nil, err
	}
	var paused []Todo
	for _, t := range tpls {
		if t.Repeat.Paused {
			paused = append(paused, t)
			continue
		}
		next := t.Repeat.NextOn
		t.StartOn, t.RemindAt = &next, dayAt(next, t.Repeat.RemindTime)
		ts = append(ts, t)
	}
	date := func(t Todo) string {
		if t.StartOn != nil {
			return *t.StartOn
		}
		return *t.DueOn // list_upcoming: no start_on means a deadline
	}
	order := func(t Todo) float64 { // nulls last, as in list_upcoming
		if t.SortOrder == nil {
			return 1e300
		}
		return *t.SortOrder
	}
	slices.SortStableFunc(ts, func(a, b Todo) int {
		return cmp.Or(cmp.Compare(date(a), date(b)), cmp.Compare(order(a), order(b)))
	})
	return append(ts, paused...), nil
}

// repeating is every open template, paused ones too, in sort_order (the
// Repeating screen groups them by area and project). An active one has the
// start_on and remind_at of its next copy, as in upcoming.
func (s *Service) repeating(ctx context.Context) ([]Todo, error) {
	ts, err := collect(ctx, s.pool, todoSelect("public.todos")+`join public.recurrences r on r.todo_id = t.id
		where t.repeat_rule is not null and t.status = 'open' and not t.trashed
		order by t.sort_order nulls last, t.id`)
	if err != nil {
		return nil, err
	}
	if err := fillRepeats(ctx, s.pool, ts); err != nil {
		return nil, err
	}
	for i, t := range ts {
		if !t.Repeat.Paused {
			next := t.Repeat.NextOn
			ts[i].StartOn, ts[i].RemindAt = &next, dayAt(next, t.Repeat.RemindTime)
		}
	}
	return ts, nil
}
