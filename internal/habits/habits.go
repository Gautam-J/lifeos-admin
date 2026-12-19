// Package habits is the habit tracker: public.habits and one log per habit
// and day in public.habit_logs (status done or skipped). Days are IST dates.
package habits

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrInvalid is a request the rules refuse; its text says why.
	ErrInvalid = errors.New("invalid")
	// ErrNotFound is an unknown habit.
	ErrNotFound = errors.New("not found")
	// ErrConflict is a name that another habit has (case ignored).
	ErrConflict = errors.New("conflict")
)

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

var ist = time.FixedZone("IST", 5*3600+1800)

// recentDays is how many days, today included, a Habit carries in Recent.
const recentDays = 7

// maxName is the longest name, in characters.
const maxName = 80

// Habit is a habit with its numbers as of today.
type Habit struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Active    bool      `json:"active"` // false: archived
	CreatedAt time.Time `json:"created_at"`
	Today     *string   `json:"today"`  // today's status, null: not logged yet
	Streak    int       `json:"streak"` // see streaks
	Best      int       `json:"best"`
	Total     int       `json:"total"`     // days done, ever
	LastDone  *string   `json:"last_done"` // the newest day done, null: never
	Recent    []string  `json:"recent"`    // the last 7 days, oldest first: "done", "skipped" or ""
}

// Day is one log.
type Day struct {
	On     string `json:"on"` // YYYY-MM-DD
	Status string `json:"status"`
}

// Overview is the Habits screen: active habits first, then archived ones.
type Overview struct {
	Today  string  `json:"today"`
	Habits []Habit `json:"habits"`
}

// Detail is one habit's screen: every log, newest first.
type Detail struct {
	Today string `json:"today"`
	Habit Habit  `json:"habit"`
	Days  []Day  `json:"days"`
}

// Action changes a habit: rename (Value), archive or restore.
type Action struct {
	Type  string `json:"type"`
	Value string `json:"value,omitempty"`
}

type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, now func() time.Time) *Service {
	return &Service{pool: pool, now: now}
}

func (s *Service) today() string { return s.now().In(ist).Format(time.DateOnly) }

type habitRow struct {
	ID        int64
	Name      string
	Active    bool
	CreatedAt time.Time
}

const habitCols = `id, name, active, created_at`

func scanHabit(row pgx.Row) (habitRow, error) {
	var h habitRow
	err := row.Scan(&h.ID, &h.Name, &h.Active, &h.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return h, ErrNotFound
	}
	h.CreatedAt = h.CreatedAt.UTC()
	return h, err
}

// logs reads the logs of one habit, or of all when id is 0, oldest first.
func (s *Service) logs(ctx context.Context, id int64) (map[int64][]Day, error) {
	rows, err := s.pool.Query(ctx, `select habit_id, logged_on::text, status from public.habit_logs
		where $1 = 0 or habit_id = $1 order by habit_id, logged_on`, id)
	if err != nil {
		return nil, err
	}
	out := map[int64][]Day{}
	var hid int64
	var d Day
	_, err = pgx.ForEachRow(rows, []any{&hid, &d.On, &d.Status}, func() error {
		out[hid] = append(out[hid], d)
		return nil
	})
	return out, err
}

// List gives every habit: active ones first, then archived, each group in
// the order they were made.
func (s *Service) List(ctx context.Context) (Overview, error) {
	rows, err := s.pool.Query(ctx, `select `+habitCols+` from public.habits order by active desc, id`)
	if err != nil {
		return Overview{}, err
	}
	hs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (habitRow, error) { return scanHabit(r) })
	if err != nil {
		return Overview{}, err
	}
	logs, err := s.logs(ctx, 0)
	if err != nil {
		return Overview{}, err
	}
	today := s.today()
	out := Overview{Today: today, Habits: make([]Habit, len(hs))}
	for i, h := range hs {
		out.Habits[i] = summarize(h, logs[h.ID], today)
	}
	return out, nil
}

// Get gives one habit and all its logs.
func (s *Service) Get(ctx context.Context, id int64) (Detail, error) {
	h, err := scanHabit(s.pool.QueryRow(ctx, `select `+habitCols+` from public.habits where id = $1`, id))
	if err != nil {
		return Detail{}, err
	}
	logs, err := s.logs(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	today := s.today()
	days := slices.Clone(logs[id])
	slices.Reverse(days)
	if days == nil {
		days = []Day{}
	}
	return Detail{Today: today, Habit: summarize(h, logs[id], today), Days: days}, nil
}

func (s *Service) habit(ctx context.Context, id int64) (Habit, error) {
	d, err := s.Get(ctx, id)
	return d.Habit, err
}

func cleanName(name string) (string, error) {
	name = strings.TrimFunc(name, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
	if name == "" {
		return "", invalid("name is empty")
	}
	if len([]rune(name)) > maxName {
		return "", invalid("name is longer than %d characters", maxName)
	}
	return name, nil
}

// nameFree refuses a name that another habit has, case ignored: Claude
// finds a habit by lower(name).
func (s *Service) nameFree(ctx context.Context, name string, self int64) error {
	var taken bool
	if err := s.pool.QueryRow(ctx, `select exists(select 1 from public.habits where lower(name) = lower($1) and id <> $2)`,
		name, self).Scan(&taken); err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("%w: a habit named %q exists", ErrConflict, name)
	}
	return nil
}

func mapErr(err error, name string) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505": // habits_name_key: a race with nameFree
			return fmt.Errorf("%w: a habit named %q exists", ErrConflict, name)
		case "23503": // a log of a habit that is gone
			return ErrNotFound
		}
	}
	return err
}

// Create adds an active habit.
func (s *Service) Create(ctx context.Context, name string) (Habit, error) {
	name, err := cleanName(name)
	if err != nil {
		return Habit{}, err
	}
	if err := s.nameFree(ctx, name, 0); err != nil {
		return Habit{}, err
	}
	h, err := scanHabit(s.pool.QueryRow(ctx, `insert into public.habits (name, source) values ($1, 'lifeos-admin')
		returning `+habitCols, name))
	if err != nil {
		return Habit{}, mapErr(err, name)
	}
	return summarize(h, nil, s.today()), nil
}

// Act renames, archives or restores a habit. An archived habit keeps its
// logs and can still be logged.
func (s *Service) Act(ctx context.Context, id int64, a Action) (Habit, error) {
	var err error
	switch a.Type {
	case "rename":
		var name string
		if name, err = cleanName(a.Value); err != nil {
			return Habit{}, err
		}
		if err = s.nameFree(ctx, name, id); err != nil {
			return Habit{}, err
		}
		err = s.exec(ctx, `update public.habits set name = $2, updated_at = now() where id = $1`, id, name)
		err = mapErr(err, name)
	case "archive", "restore":
		err = s.exec(ctx, `update public.habits set active = $2, updated_at = now() where id = $1`, id, a.Type == "restore")
	default:
		return Habit{}, invalid("unknown action %q", a.Type)
	}
	if err != nil {
		return Habit{}, err
	}
	return s.habit(ctx, id)
}

// exec runs an update of one habit and gives ErrNotFound when no row matched.
func (s *Service) exec(ctx context.Context, sql string, args ...any) error {
	tag, err := s.pool.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetDay logs a day of a habit as done or skipped, or clears it when status
// is "". A day after today (IST) is refused.
func (s *Service) SetDay(ctx context.Context, id int64, day, status string) (Habit, error) {
	if _, err := time.Parse(time.DateOnly, day); err != nil {
		return Habit{}, invalid("day %q is not YYYY-MM-DD", day)
	}
	if day > s.today() {
		return Habit{}, invalid("day %s is in the future", day)
	}
	var err error
	switch status {
	case "done", "skipped":
		_, err = s.pool.Exec(ctx, `insert into public.habit_logs (habit_id, logged_on, status, source)
			values ($1, $2::text::date, $3, 'lifeos-admin')
			on conflict (habit_id, logged_on) do update set status = excluded.status, updated_at = now()
			where habit_logs.status <> excluded.status`, id, day, status)
		err = mapErr(err, "")
	case "":
		_, err = s.pool.Exec(ctx, `delete from public.habit_logs where habit_id = $1 and logged_on = $2::text::date`, id, day)
	default:
		return Habit{}, invalid("unknown status %q", status)
	}
	if err != nil {
		return Habit{}, err
	}
	return s.habit(ctx, id)
}

func addDay(d string, n int) string {
	t, _ := time.Parse(time.DateOnly, d)
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

// summarize works out a habit's numbers from its logs (oldest first).
func summarize(h habitRow, logs []Day, today string) Habit {
	out := Habit{ID: h.ID, Name: h.Name, Active: h.Active, CreatedAt: h.CreatedAt, Recent: make([]string, recentDays)}
	by := make(map[string]string, len(logs))
	for _, d := range logs {
		by[d.On] = d.Status
		if d.Status == "done" {
			out.Total++
			on := d.On
			out.LastDone = &on
		}
	}
	if st, ok := by[today]; ok {
		out.Today = &st
	}
	for i := range recentDays {
		out.Recent[i] = by[addDay(today, i-recentDays+1)]
	}
	out.Streak, out.Best = streaks(logs, by, today)
	return out
}

// streaks gives the current and the best streak. A streak counts the done
// days in a run of logged days with no day missing between them; a skipped
// day neither counts nor breaks the run (a planned rest). The current streak
// is the run that reaches today, or yesterday while today is not logged yet.
func streaks(logs []Day, by map[string]string, today string) (current, best int) {
	d := today
	if _, ok := by[d]; !ok {
		d = addDay(today, -1)
	}
	for {
		st, ok := by[d]
		if !ok {
			break
		}
		if st == "done" {
			current++
		}
		d = addDay(d, -1)
	}
	run, prev := 0, ""
	for _, l := range logs {
		if prev != "" && l.On != addDay(prev, 1) {
			run = 0
		}
		if l.Status == "done" {
			run++
		}
		best = max(best, run)
		prev = l.On
	}
	return current, best
}
