package todos

import "context"

var quadrants = []string{"do_first", "schedule", "delegate", "delete"}

type Tile struct {
	Count  int     `json:"count"`
	Oldest *string `json:"oldest"` // the oldest created_at (RFC 3339), null when empty
}

type Matrix struct {
	Tiles    map[string]Tile `json:"tiles"`    // all four quadrants, always
	Unsorted int             `json:"unsorted"` // the Sort list's length
}

// Matrix counts each quadrant's open to-dos (any list, as list_quadrant).
func (s *Service) Matrix(ctx context.Context) (Matrix, error) {
	m := Matrix{Tiles: map[string]Tile{}}
	for _, q := range quadrants {
		m.Tiles[q] = Tile{}
	}
	rows, err := s.pool.Query(ctx, `select quadrant, count(*)::int,
		to_char(min(created_at) at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		from public.todos where status = 'open' and not trashed and repeat_rule is null and quadrant is not null
		group by quadrant`)
	if err != nil {
		return m, err
	}
	defer rows.Close()
	for rows.Next() {
		var q string
		var tile Tile
		if err := rows.Scan(&q, &tile.Count, &tile.Oldest); err != nil {
			return m, err
		}
		m.Tiles[q] = tile
	}
	if err := rows.Err(); err != nil {
		return m, err
	}
	n, err := s.q.CountSort(ctx)
	m.Unsorted = int(n)
	return m, err
}
