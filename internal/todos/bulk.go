package todos

import (
	"context"
	"slices"
)

// maxBulk is the most to-dos that one bulk action takes.
const maxBulk = 500

// Bulk applies a to every to-do of ids in one transaction and returns the
// stored rows in the order of ids. Any error changes no row at all.
func (s *Service) Bulk(ctx context.Context, ids []int64, a Action) ([]Todo, error) {
	if len(ids) == 0 || len(ids) > maxBulk {
		return nil, invalid("bulk takes 1 to %d ids, got %d", maxBulk, len(ids))
	}
	if a.Type == "title" || a.Type == "notes" { // one text for many to-dos is a mistake, not an action
		return nil, invalid("%s is not a bulk action", a.Type)
	}
	sorted := slices.Sorted(slices.Values(ids))
	if sorted[0] <= 0 {
		return nil, invalid("id %d", sorted[0])
	}
	if len(slices.Compact(sorted)) != len(ids) {
		return nil, invalid("an id is listed twice")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	// Lock them all first, in id order; a template counts as not found (F17).
	var n int
	if err := tx.QueryRow(ctx, `select count(*) from (select 1 from public.todos
		where id = any($1) and repeat_rule is null order by id for update) x`, ids).Scan(&n); err != nil {
		return nil, err
	}
	if n != len(ids) {
		return nil, ErrNotFound
	}
	now := s.now() // one instant: every row done at the same time
	out := make([]Todo, len(ids))
	for i, id := range ids {
		if out[i], err = s.act(ctx, tx, id, a, now, false); err != nil {
			return nil, err
		}
	}
	return out, tx.Commit(ctx)
}
