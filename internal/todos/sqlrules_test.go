package todos

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

// sqlCode is the SQLSTATE of err, or "".
func sqlCode(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return ""
}

// rowOf reads one to-do that a query returns as jsonb.
func rowOf(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) (Todo, error) {
	t.Helper()
	var raw []byte
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&raw); err != nil {
		return Todo{}, err
	}
	var got Todo
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	return got, nil
}

// The shared fixture against SQL apply: the raw action JSON, so that a null
// flag and an absent flag stay different.
func TestApplyFixtureSQL(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/actions.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string          `json:"name"`
		Now    time.Time       `json:"now"`
		Before json.RawMessage `json:"before"`
		Action json.RawMessage `json:"action"`
		After  *Todo           `json:"after"`
		Error  bool            `json:"error"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	pool := testdb.New(t)
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			got, err := rowOf(t, pool, `select to_jsonb(lifeos_admin.apply(jsonb_populate_record(null::public.todos, $1), $2, $3))`, c.Before, c.Action, c.Now)
			if c.Error {
				if sqlCode(err) != "22023" {
					t.Fatalf("want 22023, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got.ChecklistTotal = c.After.ChecklistTotal // not a column
			if !sameTodo(got, *c.After) {
				g, _ := json.Marshal(got)
				w, _ := json.Marshal(c.After)
				t.Fatalf("got  %s\nwant %s", g, w)
			}
		})
	}
}

func TestNewTodoSQL(t *testing.T) {
	pool := testdb.New(t)
	now := time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC) // 30 Nov in IST
	str := func(s string) *string { return &s }
	id := func(n int64) *int64 { return &n }
	tests := []struct {
		name   string
		target string
		list   string
		start  *string
		area   *int64
		proj   *int64
	}{
		{"inbox", `{"kind":"inbox"}`, "inbox", nil, nil, nil},
		{"today", `{"kind":"today"}`, "anytime", str("2026-11-30"), nil, nil},
		{"anytime", `{"kind":"anytime"}`, "anytime", nil, nil, nil},
		{"someday", `{"kind":"someday"}`, "someday", nil, nil, nil},
		{"area", `{"kind":"area","id":3}`, "anytime", nil, id(3), nil},
		{"project", `{"kind":"project","id":7}`, "anytime", nil, nil, id(7)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := rowOf(t, pool, `select to_jsonb(lifeos_admin.new_todo($1, 'n', $2, $3))`, "  Buy milk ", tc.target, now)
			if err != nil {
				t.Fatal(err)
			}
			if got.Title != "Buy milk" || got.Notes != "n" || got.Status != "open" || got.List != tc.list ||
				!reflect.DeepEqual(got.StartOn, tc.start) || !reflect.DeepEqual(got.AreaID, tc.area) || !reflect.DeepEqual(got.ProjectID, tc.proj) ||
				!reflect.DeepEqual(got.SeenOn, tc.start) {
				t.Fatalf("got %+v", got)
			}
		})
	}
	for name, c := range map[string][2]string{
		"blank title":     {"   ", `{"kind":"inbox"}`},
		"unknown target":  {"x", `{"kind":"upcoming"}`},
		"area without id": {"x", `{"kind":"area"}`},
	} {
		if _, err := rowOf(t, pool, `select to_jsonb(lifeos_admin.new_todo($1, '', $2, $3))`, c[0], c[1], now); sqlCode(err) != "22023" {
			t.Errorf("%s: want 22023, got %v", name, err)
		}
	}
}

func TestTodoAct(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC) // 30 Nov in IST
	id := seed(t, pool, `insert into todos (title, list) values ('a', 'inbox')`)
	act := func(id int64, actions string) (Todo, error) {
		return rowOf(t, pool, `select to_jsonb(r) from lifeos_admin.todo_act($1, $2, $3) r`, id, actions, at)
	}
	got, err := act(id, `[{"type":"title","value":"b"},{"type":"when","kind":"today"}]`)
	if err != nil || got.Title != "b" || got.StartOn == nil || *got.StartOn != "2026-11-30" || got.List != "anytime" {
		t.Fatalf("two actions: %+v, %v", got, err)
	}
	stored, err := rowOf(t, pool, `select to_jsonb(t) from public.todos t where id = $1`, id)
	if err != nil || !reflect.DeepEqual(got, stored) {
		t.Fatalf("returned %+v, stored %+v, %v", got, stored, err)
	}
	if got, err := act(id, `{"type":"notes","value":"one object"}`); err != nil || got.Notes != "one object" {
		t.Fatalf("one object: %+v, %v", got, err)
	}
	if _, err := act(id, `[]`); sqlCode(err) != "22023" {
		t.Errorf("empty array: want 22023, got %v", err)
	}
	if _, err := act(999999, `{"type":"seen"}`); sqlCode(err) != "P0002" {
		t.Errorf("unknown id: want P0002, got %v", err)
	}
	tmpl := seed(t, pool, `insert into todos (title, repeat_rule) values ('tmpl', '{}')`)
	if got, err := act(tmpl, `{"type":"flags","urgent":true}`); err != nil || got.Urgent == nil || !*got.Urgent {
		t.Errorf("template flags: %+v, %v", got, err)
	}
	if _, err := act(tmpl, `{"type":"when","kind":"today"}`); sqlCode(err) != "22023" {
		t.Errorf("template when: want 22023, got %v", err)
	}
	var title string
	if err := pool.QueryRow(ctx, `select title from todos where id = $1`, id).Scan(&title); err != nil || title != "b" {
		t.Errorf("a refused call changed the row: %q, %v", title, err)
	}
}

func TestTodoNew(t *testing.T) {
	pool := testdb.New(t)
	at := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC) // 1 Dec 08:30 IST
	got, err := rowOf(t, pool, `select to_jsonb(r) from lifeos_admin.todo_new('Buy eggs', '', '{"kind":"anytime"}',
		'[{"type":"when","kind":"date","date":"2026-12-02"},{"type":"remind","time":"08:00"}]', $1, 'agent') r`, at)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 2, 2, 30, 0, 0, time.UTC)
	if got.StartOn == nil || *got.StartOn != "2026-12-02" || got.RemindAt == nil || !got.RemindAt.Equal(want) || got.List != "anytime" || got.SeenOn != nil {
		t.Fatalf("eggs: %+v", got)
	}
	var source string
	if err := pool.QueryRow(context.Background(), `select source from todos where id = $1`, got.ID).Scan(&source); err != nil || source != "agent" {
		t.Errorf("source = %q, %v", source, err)
	}
	got, err = rowOf(t, pool, `select to_jsonb(r) from lifeos_admin.todo_new('milk', target => '{"kind":"today"}', at => $1) r`, at)
	if err != nil || got.SeenOn == nil || *got.SeenOn != "2026-12-01" {
		t.Fatalf("today: %+v, %v", got, err)
	}
	if err := pool.QueryRow(context.Background(), `select source from todos where id = $1`, got.ID).Scan(&source); err != nil || source != "lifeos-admin" {
		t.Errorf("default source = %q, %v", source, err)
	}
	past := time.Date(2026, 11, 30, 6, 30, 0, 0, time.UTC)
	got, err = rowOf(t, pool, `select to_jsonb(r) from lifeos_admin.todo_new('done yesterday', actions => '{"type":"complete"}', at => $1) r`, past)
	if err != nil || got.Status != "done" || got.DoneAt == nil || !got.DoneAt.Equal(past) {
		t.Fatalf("past complete: %+v, %v", got, err)
	}
	// A null at means now, not a done to-do without done_at.
	got, err = rowOf(t, pool, `select to_jsonb(r) from lifeos_admin.todo_new('null at', actions => '{"type":"complete"}', at => null) r`)
	if err != nil || got.DoneAt == nil {
		t.Fatalf("todo_new null at: %+v, %v", got, err)
	}
	got, err = rowOf(t, pool, `select to_jsonb(r) from lifeos_admin.todo_act($1, '{"type":"when","kind":"today"}', null) r`, got.ID)
	if err != nil || got.StartOn == nil {
		t.Fatalf("todo_act null at: %+v, %v", got, err)
	}
	if _, err := rowOf(t, pool, `select to_jsonb(r) from lifeos_admin.todo_new('x', actions => '{"type":"when","kind":"x"}') r`); sqlCode(err) != "22023" {
		t.Errorf("bad action: want 22023, got %v", err)
	}
}
