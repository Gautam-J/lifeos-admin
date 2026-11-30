package backfill

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

func seedThings(t *testing.T, admin *pgxpool.Pool) {
	t.Helper()
	for _, q := range []string{
		`insert into areas (id, name) overriding system value values (1, 'Home')`,
		`insert into todos (title, source, source_key, start_on) values
			('t-inbox',   'things', 'u-inbox',   null),
			('t-anytime', 'things', 'u-anytime', null),
			('t-someday', 'things', 'u-someday', null),
			('t-past',    'things', 'u-past',    '2026-11-20'),
			('t-future',  'things', 'u-future',  '2026-12-05'),
			('t-nomatch', 'things', 'u-nomatch', null)`,
		`insert into todos (title, source, source_key) values ('o-free', 'agent', 'k1')`,
		`insert into todos (title, source, source_key, area_id) values ('o-linked', 'agent', 'k2', 1)`,
		// A writer set this list already: the backfill must leave it.
		`insert into todos (title, source, source_key, area_id, list) values ('o-set', 'agent', 'k3', 1, 'someday')`,
	} {
		if _, err := admin.Exec(context.Background(), q); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
}

var testRows = []ThingsRow{
	{"u-inbox", 0, 3}, {"u-anytime", 1, 7.5}, {"u-someday", 2, 9},
	{"u-past", 2, 11}, {"u-future", 2, 12}, {"u-absent", 1, 1},
}

// wantResult: Other counts the to-dos of other sources by the list they end in.
var wantResult = Result{Matched: 5, Inbox: 1, Anytime: 3, Someday: 1, OtherInbox: 1, OtherAnytime: 1}

type state struct {
	List  string
	Order *float64
}

func lists(t *testing.T, admin *pgxpool.Pool) map[string]state {
	t.Helper()
	r, err := admin.Query(context.Background(), `select title, list, sort_order from todos`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	got := map[string]state{}
	for r.Next() {
		var title string
		var s state
		if err := r.Scan(&title, &s.List, &s.Order); err != nil {
			t.Fatal(err)
		}
		got[title] = s
	}
	return got
}

func TestBackfillThings(t *testing.T) {
	ctx := context.Background()
	admin, _ := testdb.NewAdmin(t)
	seedThings(t, admin)
	seeded := lists(t, admin) // the trigger of 00005 gives each row a sort_order, which the rows that do not match keep

	var updatedBefore time.Time
	if err := admin.QueryRow(ctx, `select updated_at from todos where title = 't-inbox'`).Scan(&updatedBefore); err != nil {
		t.Fatal(err)
	}
	got, err := Things(ctx, admin, testRows, false)
	if err != nil {
		t.Fatal(err)
	}
	if got != wantResult {
		t.Errorf("result = %+v, want %+v", got, wantResult)
	}

	f := func(v float64) *float64 { return &v }
	wantState := map[string]state{
		"t-inbox": {"inbox", f(3)}, "t-anytime": {"anytime", f(7.5)},
		// start 2 with a null start_on is someday; with any start_on, past or future, it is anytime.
		"t-someday": {"someday", f(9)}, "t-past": {"anytime", f(11)}, "t-future": {"anytime", f(12)},
		"t-nomatch": {"inbox", seeded["t-nomatch"].Order},
		"o-free":    {"inbox", seeded["o-free"].Order}, "o-linked": {"anytime", seeded["o-linked"].Order}, "o-set": {"someday", seeded["o-set"].Order},
	}
	if got := lists(t, admin); !reflect.DeepEqual(got, wantState) {
		t.Errorf("state = %v, want %v", got, wantState)
	}

	var updatedAfter time.Time
	if err := admin.QueryRow(ctx, `select updated_at from todos where title = 't-inbox'`).Scan(&updatedAfter); err != nil {
		t.Fatal(err)
	}
	if !updatedAfter.Equal(updatedBefore) {
		t.Errorf("updated_at changed: %v -> %v", updatedBefore, updatedAfter)
	}
	var runs int
	var csvRows int
	var recorded string
	if err := admin.QueryRow(ctx, `select count(*), max(csv_rows), max(result::text) from lifeos_admin.backfill_runs`).Scan(&runs, &csvRows, &recorded); err != nil {
		t.Fatal(err)
	}
	if runs != 1 || csvRows != len(testRows) || !strings.Contains(recorded, `"Matched": 5`) {
		t.Errorf("backfill_runs: %d runs, csv_rows %d, result %s", runs, csvRows, recorded)
	}
}

func TestBackfillRunsOnce(t *testing.T) {
	ctx := context.Background()
	admin, _ := testdb.NewAdmin(t)
	seedThings(t, admin)
	if _, err := Things(ctx, admin, testRows, false); err != nil {
		t.Fatal(err)
	}
	// Something changed after the first run: a second run must not undo it.
	if _, err := admin.Exec(ctx, `update todos set list = 'someday', sort_order = 99 where title = 't-inbox'`); err != nil {
		t.Fatal(err)
	}
	before := lists(t, admin)
	if _, err := Things(ctx, admin, testRows, false); err == nil || !strings.Contains(err.Error(), "--again") {
		t.Fatalf("second run error = %v, want one that names --again", err)
	}
	if got := lists(t, admin); !reflect.DeepEqual(got, before) {
		t.Errorf("a refused run changed rows: %v, was %v", got, before)
	}

	got, err := Things(ctx, admin, testRows, true)
	if err != nil {
		t.Fatalf("again: %v", err)
	}
	if got != wantResult {
		t.Errorf("again: result = %+v, want %+v", got, wantResult)
	}
	if s := lists(t, admin)["t-inbox"]; s.List != "inbox" || *s.Order != 3 {
		t.Errorf("again did not set t-inbox: %+v", s)
	}
	var runs int
	if err := admin.QueryRow(ctx, `select count(*) from lifeos_admin.backfill_runs`).Scan(&runs); err != nil || runs != 2 {
		t.Errorf("backfill_runs = %d (%v), want 2", runs, err)
	}
}

func TestBackfillFailureLeavesNoMarker(t *testing.T) {
	ctx := context.Background()
	admin, _ := testdb.NewAdmin(t)
	seedThings(t, admin)
	// The update of t-someday breaks this rule, in the middle of the transaction.
	if _, err := admin.Exec(ctx, `alter table todos add constraint no_someday check (list <> 'someday' or title = 'o-set')`); err != nil {
		t.Fatal(err)
	}
	before := lists(t, admin)
	if _, err := Things(ctx, admin, testRows, false); err == nil {
		t.Fatal("no error")
	}
	var exists bool
	if err := admin.QueryRow(ctx, `select to_regclass('lifeos_admin.backfill_runs') is not null`).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		var marker int
		if err := admin.QueryRow(ctx, `select count(*) from lifeos_admin.backfill_runs`).Scan(&marker); err != nil || marker != 0 {
			t.Errorf("marker rows after a failed run = %d (%v)", marker, err)
		}
	}
	if got := lists(t, admin); !reflect.DeepEqual(got, before) {
		t.Errorf("a failed run changed rows: %v, was %v", got, before)
	}
	if _, err := admin.Exec(ctx, `alter table todos drop constraint no_someday`); err != nil {
		t.Fatal(err)
	}
	if _, err := Things(ctx, admin, testRows, false); err != nil {
		t.Fatalf("run after the failure: %v", err)
	}
}

func TestThingsRejectsUnknownStart(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	_, err := Things(context.Background(), admin, []ThingsRow{{"u", 3, 1}}, false)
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
