package todos

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/store"
)

// ErrNotFound is returned for an unknown id. Bulk and reorder also give it
// for a repeat template, which no list function shows.
var ErrNotFound = errors.New("not found")

// ErrNotEmpty refuses to trash an area or a project that still holds
// something; the error names what is left.
var ErrNotEmpty = errors.New("not empty")

type Project struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AreaID    *int64  `json:"area_id"`
	Status    string  `json:"status"`
	Icon      *string `json:"icon"`       // a lucide name, null: none
	IconColor *string `json:"icon_color"` // one of iconColors, null with no icon
}

type Area struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Icon      *string   `json:"icon"`
	IconColor *string   `json:"icon_color"`
	Projects  []Project `json:"projects"`
}

type Sidebar struct {
	Areas     []Area    `json:"areas"`
	Loose     []Project `json:"projects"`       // active projects without an area
	Others    []Project `json:"other_projects"` // done or canceled: their to-dos still name them
	Today     int       `json:"today"`
	Inbox     int       `json:"inbox"`
	Unsorted  int       `json:"unsorted"`   // the Sort list's length (Home's Matrix count)
	DoneToday int       `json:"done_today"` // done, not trashed, done_at on today (IST)
}

type ProjectTodos struct {
	Project   Project `json:"project"`
	Todos     []Todo  `json:"todos"`
	Repeating int     `json:"repeating"` // its open repeat templates, which Complete Project completes too (project page only)
}

type AreaPage struct {
	Area     Area           `json:"area"`
	Todos    []Todo         `json:"todos"`
	Projects []ProjectTodos `json:"projects"`
}

type ChecklistItem struct {
	ID        int64   `json:"id"`
	TodoID    int64   `json:"todo_id"`
	Title     string  `json:"title"`
	Done      bool    `json:"done"`
	SortOrder float64 `json:"sort_order"`
}

type Service struct {
	pool *pgxpool.Pool
	q    *store.Queries
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, now func() time.Time) *Service {
	return &Service{pool: pool, q: store.New(pool), now: now}
}

// todoRow has the fields of Todo in the same order, so Todo(row) converts it.
// The queries are written by hand: sqlc loses the nullability of the columns
// of a "setof public.todos" function.
type todoRow struct {
	ID             int64      `db:"id"`
	Title          string     `db:"title"`
	Notes          string     `db:"notes"`
	List           string     `db:"list"`
	Status         string     `db:"status"`
	AreaID         *int64     `db:"area_id"`
	ProjectID      *int64     `db:"project_id"`
	StartOn        *string    `db:"start_on"`
	DueOn          *string    `db:"due_on"`
	DueHandled     *string    `db:"due_handled"`
	RemindAt       *time.Time `db:"remind_at"`
	DoneAt         *time.Time `db:"done_at"`
	Trashed        bool       `db:"trashed"`
	SortOrder      *float64   `db:"sort_order"`
	TodayOrder     *float64   `db:"today_order"`
	RepeatOf       *int64     `db:"repeat_of"`
	Repeat         *Repeat    `db:"-"` // filled after the scan (fillRepeats)
	ChecklistTotal int        `db:"checklist_total"`
	CreatedAt      time.Time  `db:"created_at"`
	Urgent         *bool      `db:"urgent"`
	Important      *bool      `db:"important"`
	Quadrant       *string    `db:"quadrant"`
	SeenOn         *string    `db:"seen_on"`
}

// Explicit columns, never "*": the generated search column stays in the database.
// from is a table or function with alias t.
func todoSelect(from string) string {
	return `select t.id, t.title, coalesce(t.notes, '') as notes, t.list, t.status, t.area_id, t.project_id,
		t.start_on::text as start_on, t.due_on::text as due_on, t.due_handled::text as due_handled, t.remind_at, t.done_at, t.trashed, t.sort_order, t.today_order, t.repeat_of,
		(select count(*) from public.checklist_items c where c.todo_id = t.id)::int as checklist_total, t.created_at, t.urgent, t.important, t.quadrant, t.seen_on::text as seen_on
		from ` + from + ` t `
}

// listSelect reads a list function in the order the function returns its rows.
func listSelect(fn string) string {
	return todoSelect(fn+" with ordinality") + "order by t.ordinality"
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func collect(ctx context.Context, db querier, sql string, args ...any) ([]Todo, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	rs, err := pgx.CollectRows(rows, pgx.RowToStructByName[todoRow])
	if err != nil {
		return nil, err
	}
	out := make([]Todo, len(rs))
	for i, r := range rs {
		// pgx scans timestamptz into time.Local; instants cross the API in UTC.
		r.CreatedAt = r.CreatedAt.UTC()
		r.RemindAt, r.DoneAt = utc(r.RemindAt), utc(r.DoneAt)
		out[i] = Todo(r)
	}
	return out, nil
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// one returns the single to-do of a query, or ErrNotFound.
func one(ctx context.Context, db querier, sql string, args ...any) (Todo, error) {
	ts, err := collect(ctx, db, sql, args...)
	if err != nil {
		return Todo{}, err
	}
	if len(ts) == 0 {
		return Todo{}, ErrNotFound
	}
	return ts[0], nil
}

// mapErr turns a foreign key violation (a link to a to-do, area or project
// that does not exist) into ErrInvalid, so the caller can answer 400.
func mapErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		return invalid("linked row does not exist")
	}
	return err
}

func (s *Service) List(ctx context.Context, name string, offset int) ([]Todo, error) {
	today := Today(s.now())
	var from string
	var args []any
	switch name {
	case "inbox":
		from = "lifeos_admin.list_inbox()"
	case "today":
		from, args = "lifeos_admin.list_today($1::text::date)", []any{today}
	case "upcoming":
		return s.upcoming(ctx, today)
	case "repeating":
		return s.repeating(ctx)
	case "anytime":
		from, args = "lifeos_admin.list_anytime($1::text::date)", []any{today}
	case "someday":
		from = "lifeos_admin.list_someday()"
	case "logbook":
		if offset < 0 {
			return nil, invalid("offset %d", offset)
		}
		from, args = "lifeos_admin.list_logbook(100, $1)", []any{offset}
	case "trash":
		from = "lifeos_admin.list_trash()"
	case "sort":
		from = "lifeos_admin.list_sort()"
	case "do_first", "schedule", "delegate", "delete":
		from, args = "lifeos_admin.list_quadrant($1)", []any{name}
	default:
		return nil, invalid("list %q", name)
	}
	return collect(ctx, s.pool, listSelect(from), args...)
}

func (s *Service) Sidebar(ctx context.Context) (Sidebar, error) {
	areas, err := s.q.ListAreas(ctx)
	if err != nil {
		return Sidebar{}, err
	}
	projects, err := s.q.ListActiveProjects(ctx)
	if err != nil {
		return Sidebar{}, err
	}
	others, err := s.q.ListOtherProjects(ctx)
	if err != nil {
		return Sidebar{}, err
	}
	sb := Sidebar{Areas: make([]Area, len(areas)), Loose: []Project{}, Others: make([]Project, len(others))}
	for i, r := range others {
		sb.Others[i] = Project(r)
	}
	byID := map[int64]int{}
	for i, a := range areas {
		sb.Areas[i] = Area{ID: a.ID, Name: a.Name, Icon: a.Icon, IconColor: a.IconColor, Projects: []Project{}}
		byID[a.ID] = i
	}
	for _, r := range projects {
		p := Project(r)
		if i, ok := byID[derefID(p.AreaID)]; ok {
			sb.Areas[i].Projects = append(sb.Areas[i].Projects, p)
		} else {
			sb.Loose = append(sb.Loose, p)
		}
	}
	today, err := s.q.CountToday(ctx, Today(s.now()))
	if err != nil {
		return Sidebar{}, err
	}
	inbox, err := s.q.CountInbox(ctx)
	if err != nil {
		return Sidebar{}, err
	}
	unsorted, err := s.q.CountSort(ctx)
	if err != nil {
		return Sidebar{}, err
	}
	done, err := s.q.CountDoneToday(ctx, Today(s.now()))
	if err != nil {
		return Sidebar{}, err
	}
	sb.Today, sb.Inbox, sb.Unsorted, sb.DoneToday = int(today), int(inbox), int(unsorted), int(done)
	return sb, nil
}

func derefID(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func (s *Service) Area(ctx context.Context, id int64) (AreaPage, error) {
	a, err := s.q.GetArea(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return AreaPage{}, ErrNotFound
	} else if err != nil {
		return AreaPage{}, err
	}
	todos, err := collect(ctx, s.pool, listSelect("lifeos_admin.list_area($1, $2::text::date)"), id, Today(s.now()))
	if err != nil {
		return AreaPage{}, err
	}
	page := AreaPage{Area: Area{ID: a.ID, Name: a.Name, Icon: a.Icon, IconColor: a.IconColor, Projects: []Project{}}, Todos: todos, Projects: []ProjectTodos{}}
	projects, err := s.q.ListActiveProjects(ctx)
	if err != nil {
		return AreaPage{}, err
	}
	for _, r := range projects {
		if derefID(r.AreaID) != id {
			continue
		}
		pt, err := s.projectTodos(ctx, Project(r))
		if err != nil {
			return AreaPage{}, err
		}
		page.Projects = append(page.Projects, pt)
	}
	return page, nil
}

func (s *Service) projectTodos(ctx context.Context, p Project) (ProjectTodos, error) {
	todos, err := collect(ctx, s.pool, listSelect("lifeos_admin.list_project($1)"), p.ID)
	return ProjectTodos{Project: p, Todos: todos}, err
}

func (s *Service) Project(ctx context.Context, id int64) (ProjectTodos, error) {
	p, err := s.q.GetProject(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProjectTodos{}, ErrNotFound
	} else if err != nil {
		return ProjectTodos{}, err
	}
	pt, err := s.projectTodos(ctx, Project(p))
	if err != nil {
		return ProjectTodos{}, err
	}
	err = s.pool.QueryRow(ctx, `select count(*)::int from public.todos
		where project_id = $1 and repeat_rule is not null and status = 'open' and not trashed`, id).Scan(&pt.Repeating)
	return pt, err
}

// Get returns any to-do, a repeat template with its Repeat too.
func (s *Service) Get(ctx context.Context, id int64) (Todo, []ChecklistItem, error) {
	t, err := withRepeat(ctx, s.pool, id)
	if err != nil {
		return Todo{}, nil, err
	}
	rows, err := s.q.ListChecklist(ctx, id)
	if err != nil {
		return Todo{}, nil, err
	}
	items := make([]ChecklistItem, len(rows))
	for i, r := range rows {
		items[i] = ChecklistItem(r)
	}
	return t, items, nil
}

func (s *Service) Create(ctx context.Context, title, notes string, target Target) (Todo, error) {
	t, err := New(title, notes, target, s.now())
	if err != nil {
		return Todo{}, err
	}
	id, err := s.q.InsertTodo(ctx, store.InsertTodoParams{
		Title: t.Title, Notes: &t.Notes, List: t.List, AreaID: t.AreaID, ProjectID: t.ProjectID, StartOn: t.StartOn, SeenOn: t.SeenOn,
	})
	if err != nil {
		return Todo{}, mapErr(err)
	}
	return one(ctx, s.pool, todoSelect("public.todos")+"where t.id = $1", id)
}

func (s *Service) Act(ctx context.Context, id int64, a Action) (Todo, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Todo{}, err
	}
	defer tx.Rollback(ctx)
	var template bool
	err = tx.QueryRow(ctx, `select repeat_rule is not null from public.todos where id = $1`, id).Scan(&template)
	if errors.Is(err, pgx.ErrNoRows) {
		return Todo{}, ErrNotFound
	} else if err != nil {
		return Todo{}, err
	}
	// Title, notes and place shape the future copies; the rule has the date (F21).
	if template && a.Type != "title" && a.Type != "notes" && a.Type != "move" && a.Type != "flags" {
		return Todo{}, invalid("a repeat template takes only title, notes, move and flags, not %q", a.Type)
	}
	stored, err := s.act(ctx, tx, id, a, s.now(), template)
	if err != nil {
		return Todo{}, err
	}
	if template {
		ts := []Todo{stored}
		if err := fillRepeats(ctx, tx, ts); err != nil {
			return Todo{}, err
		}
		stored = ts[0]
	}
	if err := tx.Commit(ctx); err != nil {
		return Todo{}, err
	}
	return stored, nil
}

// act applies a to the to-do id inside tx and returns the stored row. A
// repeat template counts as not found unless template is true.
func (s *Service) act(ctx context.Context, tx pgx.Tx, id int64, a Action, now time.Time, template bool) (Todo, error) {
	t, err := one(ctx, tx, todoSelect("public.todos")+"where t.id = $1 and (t.repeat_rule is null or $2) for update of t", id, template)
	if err != nil {
		return Todo{}, err
	}
	t2, err := Apply(t, a, now)
	if err != nil {
		return Todo{}, err
	}
	err = s.q.WithTx(tx).UpdateTodo(ctx, store.UpdateTodoParams{
		ID: id, Title: t2.Title, Notes: &t2.Notes, List: t2.List, Status: t2.Status,
		AreaID: t2.AreaID, ProjectID: t2.ProjectID, StartOn: t2.StartOn, DueOn: t2.DueOn, DueHandled: t2.DueHandled,
		RemindAt: t2.RemindAt, DoneAt: t2.DoneAt, Trashed: t2.Trashed, TodayOrder: t2.TodayOrder,
		Urgent: t2.Urgent, Important: t2.Important, SeenOn: t2.SeenOn,
	})
	if err != nil {
		return Todo{}, mapErr(err)
	}
	// Read the stored row back: triggers may have changed it.
	return one(ctx, tx, todoSelect("public.todos")+"where t.id = $1", id)
}

func (s *Service) Search(ctx context.Context, q string) ([]Todo, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return []Todo{}, nil
	}
	like := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
	return collect(ctx, s.pool, todoSelect("public.todos")+`
		where t.status in ('open', 'done', 'canceled') and not t.trashed and t.repeat_rule is null
		  and (t.search @@ websearch_to_tsquery('simple', $1) or t.title ilike '%' || $2 || '%')
		order by case t.status when 'open' then 0 when 'done' then 1 else 2 end,
		         case when t.status = 'open' then t.created_at end desc,
		         t.done_at desc nulls last, t.id desc limit 50`, q, like)
}

func (s *Service) AddChecklistItem(ctx context.Context, todoID int64, title string) (ChecklistItem, error) {
	title, err := cleanTitle(title)
	if err != nil {
		return ChecklistItem{}, err
	}
	r, err := s.q.AddChecklistItem(ctx, store.AddChecklistItemParams{TodoID: todoID, Title: title})
	if err != nil {
		if errors.Is(mapErr(err), ErrInvalid) {
			return ChecklistItem{}, ErrNotFound // the only link is the to-do
		}
		return ChecklistItem{}, err
	}
	return ChecklistItem(r), nil
}

func (s *Service) SetChecklistItem(ctx context.Context, id int64, title *string, done *bool) (ChecklistItem, error) {
	if title != nil {
		clean, err := cleanTitle(*title)
		if err != nil {
			return ChecklistItem{}, err
		}
		title = &clean
	}
	var doneAt *time.Time
	if done != nil && *done {
		n := s.now().UTC()
		doneAt = &n
	}
	r, err := s.q.SetChecklistItem(ctx, store.SetChecklistItemParams{ID: id, Title: title, Done: done, DoneAt: doneAt})
	if errors.Is(err, pgx.ErrNoRows) {
		return ChecklistItem{}, ErrNotFound
	} else if err != nil {
		return ChecklistItem{}, err
	}
	return ChecklistItem(r), nil
}

func (s *Service) DeleteChecklistItem(ctx context.Context, id int64) error {
	n, err := s.q.DeleteChecklistItem(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
