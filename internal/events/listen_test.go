package events_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/events"
	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

func TestListenPublishesChanges(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	hub := events.NewHub(time.Hour)
	ch, cancel := hub.Subscribe()
	defer cancel()
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- events.Listen(ctx, admin, hub) }()
	defer func() {
		stop()
		if err := <-done; err != nil {
			t.Errorf("Listen returned %v after ctx ended", err)
		}
	}()

	waitListening(t, admin)
	var id int64
	if err := admin.QueryRow(ctx, `insert into todos (title) values ('x') returning id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	select {
	case c := <-ch:
		if c != (events.Change{Table: "todos", ID: id, Op: "INSERT"}) {
			t.Errorf("change = %+v", c)
		}
	case <-time.After(time.Second):
		t.Fatal("no change within 1 s")
	}
}

func TestListenReconnects(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	hub := events.NewHub(time.Hour)
	ch, cancel := hub.Subscribe()
	defer cancel()
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- events.Listen(ctx, admin, hub) }()
	defer func() {
		stop()
		<-done
	}()

	waitListening(t, admin)
	// Kill the listening backend.
	if _, err := admin.Exec(ctx, `select pg_terminate_backend(pid) from pg_stat_activity where query ilike 'listen%' and pid <> pg_backend_pid()`); err != nil {
		t.Fatal(err)
	}
	// After the 1 s backoff Listen listens again and tells the screens to refetch.
	select {
	case c := <-ch:
		if c != (events.Change{Table: "*", ID: 0, Op: "RESYNC"}) {
			t.Fatalf("change = %+v, want RESYNC", c)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no RESYNC within 5 s of the lost connection")
	}
	var id int64
	if err := admin.QueryRow(ctx, `insert into todos (title) values ('x') returning id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	select {
	case c := <-ch:
		if c != (events.Change{Table: "todos", ID: id, Op: "INSERT"}) {
			t.Errorf("change = %+v", c)
		}
	case <-time.After(time.Second):
		t.Fatal("no change after the reconnect")
	}
}

func TestListenSkipsMalformedPayload(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	hub := events.NewHub(time.Hour)
	ch, cancel := hub.Subscribe()
	defer cancel()
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- events.Listen(ctx, admin, hub) }()
	defer func() {
		stop()
		<-done
	}()

	waitListening(t, admin)
	if _, err := admin.Exec(ctx, `select pg_notify('lifeos_changes', 'garbage')`); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := admin.QueryRow(ctx, `insert into todos (title) values ('x') returning id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	select {
	case c := <-ch:
		if c != (events.Change{Table: "todos", ID: id, Op: "INSERT"}) {
			t.Errorf("change = %+v, want only the real INSERT", c)
		}
	case <-time.After(time.Second):
		t.Fatal("no change within 1 s")
	}
	select {
	case c := <-ch:
		t.Errorf("extra change %+v", c)
	case <-time.After(100 * time.Millisecond):
	}
}

// waitListening returns once a backend runs LISTEN.
func waitListening(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		var n int
		if err := pool.QueryRow(context.Background(), `select count(*) from pg_stat_activity where query ilike 'listen%' and pid <> pg_backend_pid()`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
	}
	t.Fatal("nobody is listening")
}
