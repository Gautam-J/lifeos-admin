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

// Matrix counts each quadrant's list (list_quadrant).
func (s *Service) Matrix(ctx context.Context) (Matrix, error) {
	m := Matrix{Tiles: map[string]Tile{}}
	for _, q := range quadrants {
		m.Tiles[q] = Tile{}
	}
	// Through list_quadrant, so a tile counts exactly what its list shows.
	rows, err := s.pool.Query(ctx, `select q, count(*)::int,
		to_char(min(t.created_at) at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		from unnest($1::text[]) q cross join lateral lifeos_admin.list_quadrant(q) t
		group by q`, quadrants)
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
