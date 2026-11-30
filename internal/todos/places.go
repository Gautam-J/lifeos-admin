package todos

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// PlaceAction is one change to an area or a project. AreaID is used by move
// (null: no area); HasArea says the body named it, so a move that forgot it
// does not take the project out of its area.
type PlaceAction struct {
	Type    string  `json:"type"`
	Value   *string `json:"value,omitempty"`
	AreaID  *int64  `json:"area_id"`
	HasArea bool    `json:"-"`
	Icon    *string `json:"icon"`  // icon: a lucide name; null clears icon and colour
	Color   *string `json:"color"` // icon: null keeps the colour the place has
}

func (a *PlaceAction) UnmarshalJSON(b []byte) error {
	type plain PlaceAction // without this method
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields() // as the API's decode does
	if err := d.Decode((*plain)(a)); err != nil {
		return err
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		return err
	}
	_, a.HasArea = keys["area_id"]
	return nil
}

const areaCols = `id, name, icon, icon_color`
const projectCols = `id, name, area_id, coalesce(status, '')::text, icon, icon_color`

var iconName = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
var iconColors = []string{"red", "orange", "yellow", "green", "aqua", "blue", "purple", "grey"}

// checkIcon validates the icon action. The database has the same checks, but
// this gives a 400 instead of a 500.
func checkIcon(a PlaceAction) error {
	if a.Icon != nil && !iconName.MatchString(*a.Icon) {
		return invalid("icon %q is not a lowercase name of 1 to 40 letters, digits or dashes", *a.Icon)
	}
	if a.Color != nil && !slices.Contains(iconColors, *a.Color) {
		return invalid("color %q is not one of %s", *a.Color, strings.Join(iconColors, ", "))
	}
	return nil
}

// iconSQL sets the icon of an area or a project. No icon clears the colour
// too; no colour keeps the one it has, or takes the default ($4).
func iconSQL(table, cols string) string {
	return `update public.` + table + ` set icon = $2::text,
		icon_color = case when $2::text is null then null else coalesce($3::text, icon_color, $4::text) end
		where id = $1 and not trashed returning ` + cols
}

type row interface{ Scan(dest ...any) error }

func scanArea(r row) (Area, error) {
	a := Area{Projects: []Project{}}
	err := r.Scan(&a.ID, &a.Name, &a.Icon, &a.IconColor)
	if errors.Is(err, pgx.ErrNoRows) {
		return Area{}, ErrNotFound
	}
	return a, mapErr(err)
}

func scanProject(r row) (Project, error) {
	var p Project
	err := r.Scan(&p.ID, &p.Name, &p.AreaID, &p.Status, &p.Icon, &p.IconColor)
	if errors.Is(err, pgx.ErrNoRows) {
		return Project{}, ErrNotFound
	}
	return p, mapErr(err)
}

// New areas go to the end of Home.
func (s *Service) CreateArea(ctx context.Context, name string) (Area, error) {
	name, err := cleanTitle(name)
	if err != nil {
		return Area{}, err
	}
	return scanArea(s.pool.QueryRow(ctx, `insert into public.areas (name, sort_order, source)
		values ($1, (select coalesce(max(sort_order), 0) + 1 from public.areas), 'lifeos-admin')
		returning `+areaCols, name))
}

// New projects go to the end of their area (or of the projects without one).
func (s *Service) CreateProject(ctx context.Context, name string, areaID *int64) (Project, error) {
	name, err := cleanTitle(name)
	if err != nil {
		return Project{}, err
	}
	if err := liveArea(ctx, s.pool, areaID); err != nil {
		return Project{}, err
	}
	return scanProject(s.pool.QueryRow(ctx, `insert into public.projects (name, area_id, status, started_on, sort_order, source)
		values ($1, $2, 'active', $3::text::date,
			(select coalesce(max(sort_order), 0) + 1 from public.projects where area_id is not distinct from $2), 'lifeos-admin')
		returning `+projectCols, name, areaID, Today(s.now())))
}

// liveArea refuses an area that does not exist or is trashed; nil is no area.
func liveArea(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id *int64) error {
	if id == nil {
		return nil
	}
	var ok bool
	if err := db.QueryRow(ctx, `select exists (select 1 from public.areas where id = $1 and not trashed)`, *id).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return invalid("area %d does not exist", *id)
	}
	return nil
}

func (s *Service) ActArea(ctx context.Context, id int64, a PlaceAction) (Area, error) {
	switch a.Type {
	case "rename":
		name, err := cleanTitle(deref(a.Value))
		if err != nil {
			return Area{}, err
		}
		return scanArea(s.pool.QueryRow(ctx, `update public.areas set name = $2 where id = $1 and not trashed returning `+areaCols, id, name))
	case "icon":
		if err := checkIcon(a); err != nil {
			return Area{}, err
		}
		return scanArea(s.pool.QueryRow(ctx, iconSQL("areas", areaCols), id, a.Icon, a.Color, "aqua"))
	case "trash":
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return Area{}, err
		}
		defer tx.Rollback(ctx)
		if _, err := scanArea(tx.QueryRow(ctx, `select `+areaCols+` from public.areas where id = $1 and not trashed for update`, id)); err != nil {
			return Area{}, err
		}
		var projects, open, repeating int
		if err := tx.QueryRow(ctx, `select
			(select count(*) from public.projects where area_id = $1 and status = 'active' and not trashed)::int,
			count(*) filter (where t.repeat_rule is null)::int, count(*) filter (where t.repeat_rule is not null)::int
			from public.todos t where t.status = 'open' and not t.trashed and (t.area_id = $1
				or t.project_id in (select id from public.projects where area_id = $1 and not trashed))`, id).Scan(&projects, &open, &repeating); err != nil {
			return Area{}, err
		}
		if err := notEmpty(projects, open, repeating); err != nil {
			return Area{}, err
		}
		out, err := scanArea(tx.QueryRow(ctx, `update public.areas set trashed = true where id = $1 returning `+areaCols, id))
		if err != nil {
			return Area{}, err
		}
		return out, tx.Commit(ctx)
	}
	return Area{}, invalid("area action %q", a.Type)
}

func (s *Service) ActProject(ctx context.Context, id int64, a PlaceAction) (Project, error) {
	switch a.Type {
	case "rename":
		name, err := cleanTitle(deref(a.Value))
		if err != nil {
			return Project{}, err
		}
		return scanProject(s.pool.QueryRow(ctx, `update public.projects set name = $2 where id = $1 and not trashed returning `+projectCols, id, name))
	case "icon":
		if err := checkIcon(a); err != nil {
			return Project{}, err
		}
		return scanProject(s.pool.QueryRow(ctx, iconSQL("projects", projectCols), id, a.Icon, a.Color, "blue"))
	case "move", "complete", "trash":
	default:
		return Project{}, invalid("project action %q", a.Type)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Project{}, err
	}
	defer tx.Rollback(ctx)
	cur, err := scanProject(tx.QueryRow(ctx, `select `+projectCols+` from public.projects where id = $1 and not trashed for update`, id))
	if err != nil {
		return Project{}, err
	}
	var out Project
	switch a.Type {
	case "move": // to the end of the new area; its own area keeps its place
		if !a.HasArea {
			return Project{}, invalid("move needs area_id (null: no area)")
		}
		if err := liveArea(ctx, tx, a.AreaID); err != nil {
			return Project{}, err
		}
		out, err = scanProject(tx.QueryRow(ctx, `update public.projects set area_id = $2,
			sort_order = case when area_id is not distinct from $2 then sort_order else
				(select coalesce(max(sort_order), 0) + 1 from public.projects where area_id is not distinct from $2 and id <> $1) end
			where id = $1 returning `+projectCols, id, a.AreaID))
	case "complete": // templates too: a done project makes no copies
		if cur.Status != "active" { // a done or canceled project keeps its completed_on
			return Project{}, invalid("the project is %s", cur.Status)
		}
		if _, err = tx.Exec(ctx, `update public.todos set status = 'done', done_at = $2 where project_id = $1 and status = 'open' and not trashed`, id, s.now().UTC()); err != nil {
			return Project{}, err
		}
		out, err = scanProject(tx.QueryRow(ctx, `update public.projects set status = 'done', completed_on = $2::text::date
			where id = $1 returning `+projectCols, id, Today(s.now())))
	case "trash":
		var open, repeating int
		if err := tx.QueryRow(ctx, `select count(*) filter (where repeat_rule is null)::int, count(*) filter (where repeat_rule is not null)::int
			from public.todos where project_id = $1 and status = 'open' and not trashed`, id).Scan(&open, &repeating); err != nil {
			return Project{}, err
		}
		if err := notEmpty(0, open, repeating); err != nil {
			return Project{}, err
		}
		// The trigger of 00006 moves its to-dos to its area.
		out, err = scanProject(tx.QueryRow(ctx, `update public.projects set trashed = true where id = $1 returning `+projectCols, id))
	}
	if err != nil {
		return Project{}, err
	}
	return out, tx.Commit(ctx)
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// notEmpty names what is left, as "2 active projects and 3 open to-dos".
// Repeat templates are named apart: the pages do not list them.
func notEmpty(projects, todos, repeating int) error {
	var left []string
	if projects > 0 {
		left = append(left, plural(projects, "active project"))
	}
	if todos > 0 {
		left = append(left, plural(todos, "open to-do"))
	}
	if repeating > 0 {
		left = append(left, plural(repeating, "repeating to-do"))
	}
	if len(left) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrNotEmpty, strings.Join(left, " and "))
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}
