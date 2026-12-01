package migrations_test

import (
	"context"
	"testing"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

// The list views are select * of functions that return todos rows; Postgres
// fixes the column list when a view is made, so a new todos column needs the
// views made again (migration 00016). This fails when one is missing.
func TestListViewsHaveEveryTodoColumn(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	rows, err := admin.Query(context.Background(), `
		select v.table_name, string_agg(v.column_name, ',' order by v.ordinal_position),
		       (select string_agg(column_name, ',' order by ordinal_position) from information_schema.columns
		         where table_schema = 'public' and table_name = 'todos')
		from information_schema.columns v
		where v.table_schema = 'public' and v.table_name in ('v_inbox', 'v_today', 'v_upcoming', 'v_anytime', 'v_someday', 'v_logbook')
		group by v.table_name order by 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var view, got, want string
		if err := rows.Scan(&view, &got, &want); err != nil {
			t.Fatal(err)
		}
		n++
		if got != want {
			t.Errorf("%s columns\n got %s\nwant %s", view, got, want)
		}
	}
	if n != 6 {
		t.Errorf("found %d list views, want 6", n)
	}
}
