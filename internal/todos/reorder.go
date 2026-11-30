package todos

import (
	"context"
	"fmt"
	"slices"
)

// maxReorder is the most ids that one reorder takes.
const maxReorder = 1000

// reorderTarget names what each kind writes. A repeat template is in no list,
// so the to-do kinds skip it, and an id of one counts as not found.
var reorderTarget = map[string]struct{ table, column, where string }{
	"todos":     {"todos", "sort_order", " and x.repeat_rule is null"},
	"today":     {"todos", "today_order", " and x.repeat_rule is null"},
	"checklist": {"checklist_items", "sort_order", ""},
	"areas":     {"areas", "sort_order", ""},
	"projects":  {"projects", "sort_order", ""},
}

// Reorder gives the rows of ids the positions 1..n in the order given, in one
// transaction. Any id that is not a row of that kind changes nothing at all.
func (s *Service) Reorder(ctx context.Context, kind string, ids []int64) error {
	target, ok := reorderTarget[kind]
	if !ok {
		return invalid("reorder kind %q", kind)
	}
	if len(ids) == 0 || len(ids) > maxReorder {
		return invalid("reorder takes 1 to %d ids, got %d", maxReorder, len(ids))
	}
	sorted := slices.Sorted(slices.Values(ids))
	if sorted[0] <= 0 {
		return invalid("id %d", sorted[0])
	}
	if len(slices.Compact(sorted)) != len(ids) {
		return invalid("an id is listed twice")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if kind == "checklist" {
		var todos int
		if err := tx.QueryRow(ctx, `select count(distinct todo_id) from public.checklist_items where id = any($1)`, ids).Scan(&todos); err != nil {
			return err
		}
		if todos > 1 {
			return invalid("the items belong to %d to-dos", todos)
		}
	}
	tag, err := tx.Exec(ctx, fmt.Sprintf(
		`update public.%[1]s x set %[2]s = o.n from unnest($1::bigint[]) with ordinality o(id, n) where x.id = o.id%[3]s`,
		target.table, target.column, target.where), ids)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != int64(len(ids)) {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}
