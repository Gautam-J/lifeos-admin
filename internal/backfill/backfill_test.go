package backfill

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

func TestBackfillThings(t *testing.T) {
	ctx := context.Background()
	admin, _ := testdb.NewAdmin(t)
	for _, q := range []string{
		`insert into areas (id, name) overriding system value values (1, 'Home')`,
		`insert into todos (title, source, source_key, start_on) values
			('t-inbox',   'things', 'u-inbox',   null),
			('t-anytime', 'things', 'u-anytime', null),
			('t-someday', 'things', 'u-someday', '2026-11-20'),
			('t-sched',   'things', 'u-sched',   '2026-12-05'),
			('t-today',   'things', 'u-today',   '2026-11-30'),
			('t-nomatch', 'things', 'u-nomatch', null)`,
		`insert into todos (title, source, source_key) values ('o-free', 'agent', 'k1')`,
		`insert into todos (title, source, source_key, area_id) values ('o-linked', 'agent', 'k2', 1)`,
	} {
		if _, err := admin.Exec(ctx, q); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	rows := []ThingsRow{
		{"u-inbox", 0, 3}, {"u-anytime", 1, 7.5}, {"u-someday", 2, 9},
		{"u-sched", 2, 11}, {"u-today", 2, 12}, {"u-absent", 1, 1},
	}
	// Today: start_on must be later than this date to count as scheduled.
	want := Result{Matched: 5, Inbox: 1, Anytime: 2, Someday: 2, OtherInbox: 1, OtherAnytime: 1}

	var updatedBefore time.Time
	if err := admin.QueryRow(ctx, `select updated_at from todos where title = 't-inbox'`).Scan(&updatedBefore); err != nil {
		t.Fatal(err)
	}
	for run := 1; run <= 2; run++ {
		got, err := Things(ctx, admin, rows, "2026-11-30")
		if err != nil {
			t.Fatalf("run %d: %v", run, err)
		}
		if got != want {
			t.Errorf("run %d: result = %+v, want %+v", run, got, want)
		}
	}

	type state struct {
		List  string
		Order *float64
	}
	f := func(v float64) *float64 { return &v }
	wantState := map[string]state{
		"t-inbox": {"inbox", f(3)}, "t-anytime": {"anytime", f(7.5)}, "t-someday": {"someday", f(9)},
		"t-sched": {"anytime", f(11)}, "t-today": {"someday", f(12)}, "t-nomatch": {"inbox", nil},
		"o-free": {"inbox", nil}, "o-linked": {"anytime", nil},
	}
	got := map[string]state{}
	r, err := admin.Query(ctx, `select title, list, sort_order from todos`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for r.Next() {
		var title string
		var s state
		if err := r.Scan(&title, &s.List, &s.Order); err != nil {
			t.Fatal(err)
		}
		got[title] = s
	}
	if !reflect.DeepEqual(got, wantState) {
		t.Errorf("state = %v, want %v", got, wantState)
	}
	r.Close()

	var updatedAfter time.Time
	if err := admin.QueryRow(ctx, `select updated_at from todos where title = 't-inbox'`).Scan(&updatedAfter); err != nil {
		t.Fatal(err)
	}
	if !updatedAfter.Equal(updatedBefore) {
		t.Errorf("updated_at changed: %v -> %v", updatedBefore, updatedAfter)
	}
}

func TestThingsRejectsUnknownStart(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	_, err := Things(context.Background(), admin, []ThingsRow{{"u", 3, 1}}, "2026-11-30")
	if err == nil {
		t.Fatal("no error for start = 3")
	}
}

func TestReadCSV(t *testing.T) {
	got, err := ReadCSV(strings.NewReader("uuid,start,index\nA,0,1\nB,2,-4.5\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []ThingsRow{{"A", 0, 1}, {"B", 2, -4.5}}; !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
	for _, bad := range []string{"", "a,b,c\nA,0,1\n", "uuid,start,index\nA,x,1\n", "uuid,start,index\nA,0\n"} {
		if _, err := ReadCSV(strings.NewReader(bad)); err == nil {
			t.Errorf("no error for %q", bad)
		}
	}
}
