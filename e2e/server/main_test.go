//go:build e2e

// Package server runs the real router on 127.0.0.1:8601 for the browser
// tests in e2e/, over a fresh test database with a few areas, projects and
// to-dos. It is a test, so the signer of testaccess never gets into the
// production binary.
package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/access"
	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/habits"
	"github.com/Gautam-J/lifeos-admin/internal/testaccess"
	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/internal/todos"
	"github.com/Gautam-J/lifeos-admin/internal/web"
	webui "github.com/Gautam-J/lifeos-admin/web"
)

// seed is made-up data, relative to today in IST, so each list has rows, and
// one weekly repeat template. Area names are plain, as on the live database
// since 00010 (the emoji now live in the icon column). Errands has two
// projects, so Home can drag one above the other. Positions in name order, as 00005 gives
// the live rows: a new area or project goes after them.
const seed = `
with d as (select (now() at time zone 'Asia/Kolkata')::date as today),
a as (insert into areas (name, sort_order) values ('Errands', 1), ('Work', 2) returning id, name),
p as (insert into projects (name, area_id, status, sort_order) values
	('Garden', (select id from a where name = 'Errands'), 'active', 2),
	('Compost', (select id from a where name = 'Errands'), 'active', 1),
	('Launch site', (select id from a where name = 'Work'), 'active', 1),
	('Learn Spanish', null, 'active', 1) returning id, name)
insert into todos (title, notes, list, status, area_id, project_id, start_on, remind_at, done_at)
select v.title, v.notes, v.list, v.status, (select id from a where name = v.area), (select id from p where name = v.project),
	d.today + v.days, (d.today + v.days + v.remind) at time zone 'Asia/Kolkata', v.done_at
from d, (values
	('Call the plumber', null, 'inbox', 'open', null, null, null::int, null::interval, null::timestamptz),
	('Buy stamps', null, 'inbox', 'open', null, null, null, null, null),
	('Pay electricity bill', null, 'anytime', 'open', 'Errands', null, 0, interval '18 hours', null),
	('Draft the agenda', 'Three points, ten minutes each', 'anytime', 'open', null, 'Launch site', 0, null, null),
	('Water the plants', null, 'anytime', 'open', null, 'Garden', 1, interval '5 hours', null),
	('Renew passport', null, 'anytime', 'open', 'Errands', null, 2, null, null),
	('Read a chapter', null, 'anytime', 'open', null, 'Learn Spanish', null, null, null),
	('Learn the guitar', null, 'someday', 'open', null, null, null, null, null),
	('Book flights', null, 'anytime', 'done', 'Work', null, null, null, now())
) as v(title, notes, list, status, area, project, days, remind, done_at);
-- A weekly repeat template, its next copy in 4 days at 07:30.
with d as (select (now() at time zone 'Asia/Kolkata')::date + 4 as next),
t as (insert into todos (title, list, area_id, repeat_rule)
	select 'Take out the bins', 'anytime', id, '{}' from areas where name = 'Errands' returning id)
insert into recurrences (todo_id, unit, every, weekdays, anchor_on, next_on, remind_time)
select t.id, 'week', 1, array[extract(dow from d.next)::smallint], d.next, d.next, '07:30' from t, d`

// insert is the helper of the browser tests: POST /e2e/insert adds a to-do
// through the admin pool, as another writer would, so a test can watch it
// appear. The body is {"title", "list", "start_days", "due_days", "remind"}:
// list defaults to inbox, the days count from today in IST (absent: none)
// and remind is an IST time "HH:MM" on the start day.
const insert = `
insert into todos (title, list, start_on, due_on, remind_at)
select $1, $2, d.today + $3::int, d.today + $4::int, (d.today + $3::int + $5::time) at time zone 'Asia/Kolkata'
from (select (now() at time zone 'Asia/Kolkata')::date as today) d`

func insertHandler(admin *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Title     string
			List      string
			StartDays *int `json:"start_days"`
			DueDays   *int `json:"due_days"`
			Remind    *string
		}
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil || b.Title == "" {
			http.Error(w, "need a JSON body with a title", http.StatusBadRequest)
			return
		}
		if b.List == "" {
			b.List = "inbox"
		}
		if _, err := admin.Exec(r.Context(), insert, b.Title, b.List, b.StartDays, b.DueDays, b.Remind); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}

// TestServe serves the app until SIGTERM. It writes a token to e2e/.token
// once the server listens.
func TestServe(t *testing.T) {
	// First, so a signal during the setup still ends the test and runs the cleanups.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	admin, app := testdb.NewAdmin(t)
	if _, err := admin.Exec(context.Background(), seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	a := testaccess.New(t)

	hub := events.NewHub(25 * time.Second)
	listenCtx, stopListen := context.WithCancel(context.Background())
	listenDone := make(chan struct{})
	go func() {
		defer close(listenDone)
		events.Listen(listenCtx, app, hub)
	}()
	// Runs before the pools close: cleanups run last first.
	t.Cleanup(func() {
		stopListen()
		<-listenDone
	})

	router := web.NewRouter(web.Deps{
		Check:  access.NewCheck(a.Issuer, a.Audience),
		Static: webui.Dist(),
		Events: hub,
		Todos:  todos.NewService(app, time.Now),
		Habits: habits.NewService(app, time.Now),
	})
	// The helper is only here, never in the production router.
	mux := http.NewServeMux()
	mux.HandleFunc("POST /e2e/insert", insertHandler(admin))
	mux.Handle("/", router)
	ln, err := net.Listen("tcp", "127.0.0.1:8601")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: mux}
	go server.Serve(ln)
	t.Cleanup(func() { server.Close() })

	claims := a.Claims()
	claims["exp"] = time.Now().Add(12 * time.Hour).Unix()
	tokenFile := filepath.Join("..", ".token")
	if err := os.WriteFile(tokenFile, []byte(a.Sign(claims)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(tokenFile) })
	t.Log("serving on http://127.0.0.1:8601")
	<-stop
}
