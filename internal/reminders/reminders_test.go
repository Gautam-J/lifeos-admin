package reminders_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/reminders"
	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

var now = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// fakeSender records what it is asked to send. fail decides, per call
// number (1-based), whether the send fails; delay slows every send.
type fakeSender struct {
	mu    sync.Mutex
	sent  []reminders.Reminder
	calls int
	fail  func(call int) bool
	delay time.Duration
	// block makes Send wait for its context to end, like a hung server.
	block bool
	// after runs once a send is recorded.
	after func()
}

func (f *fakeSender) Send(ctx context.Context, r reminders.Reminder) error {
	time.Sleep(f.delay)
	if f.block {
		<-ctx.Done()
		f.mu.Lock()
		f.calls++
		f.mu.Unlock()
		return ctx.Err()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.fail != nil && f.fail(f.calls) {
		return errors.New("ntfy is down")
	}
	f.sent = append(f.sent, r)
	if f.after != nil {
		f.after()
	}
	return nil
}

func (f *fakeSender) ids() []int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	var ids []int64
	for _, r := range f.sent {
		ids = append(ids, r.ID)
	}
	return ids
}

// seed inserts a to-do through the admin pool and returns its id. set is
// extra column assignments, e.g. "status = 'done'".
func seed(t *testing.T, admin *pgxpool.Pool, title string, remindAt time.Time, set string) int64 {
	t.Helper()
	q := `insert into todos (title, remind_at) values ($1, $2) returning id`
	var id int64
	if err := admin.QueryRow(context.Background(), q, title, remindAt).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if set != "" {
		if _, err := admin.Exec(context.Background(), `update todos set `+set+` where id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func notified(t *testing.T, admin *pgxpool.Pool, id int64) *time.Time {
	t.Helper()
	var at *time.Time
	if err := admin.QueryRow(context.Background(), `select notified_at from todos where id = $1`, id).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

func TestTickSendsDue(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	due := seed(t, admin, "Call mum", now.Add(-time.Minute), "")
	later := seed(t, admin, "Later", now.Add(time.Minute), "")
	s := &fakeSender{}

	sent, skipped, err := reminders.Tick(context.Background(), app, s, now)
	if err != nil || sent != 1 || skipped != 0 {
		t.Fatalf("Tick = %d, %d, %v; want 1, 0, nil", sent, skipped, err)
	}
	if got := s.sent; len(got) != 1 || got[0].ID != due || got[0].Title != "Call mum" || !got[0].RemindAt.Equal(now.Add(-time.Minute)) {
		t.Errorf("sent = %+v", got)
	}
	if at := notified(t, admin, due); at == nil || !at.Equal(now) {
		t.Errorf("notified_at of the due row = %v, want %v", at, now)
	}
	if at := notified(t, admin, later); at != nil {
		t.Errorf("notified_at of the later row = %v, want null", at)
	}

	// The same reminder is not sent again.
	if sent, _, _ := reminders.Tick(context.Background(), app, s, now); sent != 0 || len(s.sent) != 1 {
		t.Errorf("second tick sent %d, total %d; want 0, 1", sent, len(s.sent))
	}
}

func remindAt(t *testing.T, admin *pgxpool.Pool, id int64) *time.Time {
	t.Helper()
	var at *time.Time
	if err := admin.QueryRow(context.Background(), `select remind_at from todos where id = $1`, id).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

// The send keeps notified_at and drops the time; the sender sees the same
// notified time that was written.
func TestTickClearsRemindAt(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	id := seed(t, admin, "Call mum", now.Add(-time.Minute), "")
	s := &fakeSender{}

	if sent, _, err := reminders.Tick(context.Background(), app, s, now); err != nil || sent != 1 {
		t.Fatalf("Tick = %d, %v; want 1, nil", sent, err)
	}
	if at := remindAt(t, admin, id); at != nil {
		t.Errorf("remind_at = %v, want null", at)
	}
	if at := notified(t, admin, id); at == nil || !at.Equal(now) {
		t.Errorf("notified_at = %v, want %v", at, now)
	}
	if len(s.sent) != 1 || !s.sent[0].Notified.Equal(now) {
		t.Errorf("sent = %+v, want Notified %v", s.sent, now)
	}
}

func TestTickTooLateClearsRemindAt(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	id := seed(t, admin, "Missed", now.Add(-13*time.Hour), "")

	if _, skipped, err := reminders.Tick(context.Background(), app, &fakeSender{}, now); err != nil || skipped != 1 {
		t.Fatalf("Tick skipped %d, %v; want 1, nil", skipped, err)
	}
	if at := remindAt(t, admin, id); at != nil {
		t.Errorf("remind_at = %v, want null", at)
	}
	if at := notified(t, admin, id); at == nil || !at.Equal(now) {
		t.Errorf("notified_at = %v, want %v", at, now)
	}
}

func TestTickRetriesFailedSend(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	id := seed(t, admin, "Pills", now.Add(-time.Minute), "")
	s := &fakeSender{fail: func(call int) bool { return call == 1 }}

	sent, _, err := reminders.Tick(context.Background(), app, s, now)
	if err != nil || sent != 0 {
		t.Fatalf("first Tick = %d, %v; want 0, nil", sent, err)
	}
	if at := notified(t, admin, id); at != nil {
		t.Fatalf("notified_at after a failed send = %v, want null", at)
	}
	sent, _, err = reminders.Tick(context.Background(), app, s, now.Add(30*time.Second))
	if err != nil || sent != 1 {
		t.Fatalf("second Tick = %d, %v; want 1, nil", sent, err)
	}
	if at := notified(t, admin, id); at == nil || !at.Equal(now.Add(30*time.Second)) {
		t.Errorf("notified_at = %v", at)
	}
}

func TestTickFailureKeepsOtherRows(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	a := seed(t, admin, "a", now.Add(-3*time.Minute), "")
	b := seed(t, admin, "b", now.Add(-2*time.Minute), "")
	c := seed(t, admin, "c", now.Add(-time.Minute), "")
	s := &fakeSender{fail: func(call int) bool { return call == 2 }}

	sent, _, err := reminders.Tick(context.Background(), app, s, now)
	if err != nil || sent != 2 {
		t.Fatalf("Tick = %d, %v; want 2, nil", sent, err)
	}
	if notified(t, admin, a) == nil || notified(t, admin, b) != nil || notified(t, admin, c) == nil {
		t.Error("want a and c notified, b not")
	}
}

func TestTickSkipsVeryLate(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	late := seed(t, admin, "Missed", now.Add(-13*time.Hour), "")
	edge := seed(t, admin, "Just in time", now.Add(-12*time.Hour), "")
	s := &fakeSender{}

	sent, skipped, err := reminders.Tick(context.Background(), app, s, now)
	if err != nil || sent != 1 || skipped != 1 {
		t.Fatalf("Tick = %d, %d, %v; want 1, 1, nil", sent, skipped, err)
	}
	if ids := s.ids(); len(ids) != 1 || ids[0] != edge {
		t.Errorf("sent ids = %v, want [%d]", ids, edge)
	}
	if at := notified(t, admin, late); at == nil || !at.Equal(now) {
		t.Errorf("notified_at of the late row = %v, want %v", at, now)
	}
}

func TestTickIgnoresDoneTrashedTemplates(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	ids := []int64{
		seed(t, admin, "done", now.Add(-time.Minute), "status = 'done'"),
		seed(t, admin, "canceled", now.Add(-time.Minute), "status = 'canceled'"),
		seed(t, admin, "trashed", now.Add(-time.Minute), "trashed = true"),
		seed(t, admin, "template", now.Add(-time.Minute), `repeat_rule = '{"every":"day"}'`),
		seed(t, admin, "very late and done", now.Add(-20*time.Hour), "status = 'done'"),
	}
	s := &fakeSender{}

	sent, skipped, err := reminders.Tick(context.Background(), app, s, now)
	if err != nil || sent != 0 || skipped != 0 || s.calls != 0 {
		t.Fatalf("Tick = %d, %d, %v with %d sends; want 0, 0, nil, 0", sent, skipped, err, s.calls)
	}
	for _, id := range ids {
		if at := notified(t, admin, id); at != nil {
			t.Errorf("to-do %d got notified_at %v", id, at)
		}
	}
}

func TestTickLimitsToTwentyPerRun(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	for i := range 25 {
		seed(t, admin, "x", now.Add(-time.Duration(i+1)*time.Second), "")
	}
	s := &fakeSender{}
	if sent, _, err := reminders.Tick(context.Background(), app, s, now); err != nil || sent != 20 {
		t.Fatalf("first Tick = %d, %v; want 20", sent, err)
	}
	if sent, _, err := reminders.Tick(context.Background(), app, s, now); err != nil || sent != 5 {
		t.Fatalf("second Tick = %d, %v; want 5", sent, err)
	}
}

func TestConcurrentTicksSendOnce(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	seed(t, admin, "Once", now.Add(-time.Minute), "")
	s := &fakeSender{delay: 200 * time.Millisecond}

	var wg sync.WaitGroup
	took := make([]time.Duration, 2)
	for i := range took {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			if _, _, err := reminders.Tick(context.Background(), app, s, now); err != nil {
				t.Errorf("Tick: %v", err)
			}
			took[i] = time.Since(start)
		}()
	}
	wg.Wait()
	if s.calls != 1 {
		t.Errorf("sends = %d, want exactly 1", s.calls)
	}
	// skip locked: the Tick that lost does not wait for the one that sends.
	if fast := min(took[0], took[1]); fast > 150*time.Millisecond {
		t.Errorf("the faster Tick took %v, want < 150ms (it waited for the lock)", fast)
	}
}

// A shutdown during a send must not undo the tick: the send is not cut, its
// notified_at is written and committed, and no further row is sent.
func TestTickKeepsSentRowWhenCancelledDuringSend(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	first := seed(t, admin, "first", now.Add(-2*time.Minute), "")
	second := seed(t, admin, "second", now.Add(-time.Minute), "")
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	s := &fakeSender{after: stop}

	sent, _, err := reminders.Tick(ctx, app, s, now)
	if err != nil || sent != 1 {
		t.Fatalf("Tick = %d, %v; want 1, nil", sent, err)
	}
	if at := notified(t, admin, first); at == nil || !at.Equal(now) {
		t.Errorf("notified_at of the sent row = %v, want %v", at, now)
	}
	if at := notified(t, admin, second); at != nil || s.calls != 1 {
		t.Errorf("second row: notified_at %v, %d sends; want null, 1", at, s.calls)
	}
}

// A hung ntfy holds the locks only for the send window of the tick.
func TestTickStopsSendingAfterWindow(t *testing.T) {
	defer reminders.SetSendWindow(300 * time.Millisecond)()
	admin, app := testdb.NewAdmin(t)
	var ids []int64
	for i := range 5 {
		ids = append(ids, seed(t, admin, "x", now.Add(-time.Duration(5-i)*time.Minute), ""))
	}
	s := &fakeSender{block: true}

	start := time.Now()
	sent, _, err := reminders.Tick(context.Background(), app, s, now)
	if took := time.Since(start); err != nil || sent != 0 || took > 2*time.Second {
		t.Fatalf("Tick = %d, %v after %v; want 0, nil, about 300ms", sent, err, took)
	}
	if s.calls != 1 {
		t.Errorf("sends started = %d, want 1 (none after the window)", s.calls)
	}
	for _, id := range ids {
		if at := notified(t, admin, id); at != nil {
			t.Errorf("to-do %d got notified_at %v", id, at)
		}
	}
}

// A failure of the transaction after a send must not lead to a second send:
// the sent ids are recorded outside the failed transaction.
func TestTickRecordsSentRowsWhenTransactionFails(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	first := seed(t, admin, "first", now.Add(-2*time.Minute), "")
	s := &fakeSender{}
	s.after = func() {
		// Kill the backend of the open transaction, so the update fails.
		if _, err := admin.Exec(context.Background(), `select pg_terminate_backend(pid) from pg_stat_activity
			where datname = current_database() and state like 'idle in transaction%' and pid <> pg_backend_pid()`); err != nil {
			t.Error(err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	if _, _, err := reminders.Tick(context.Background(), app, s, now); err == nil {
		t.Fatal("Tick returned no error although its transaction was killed")
	}
	if at := notified(t, admin, first); at == nil || !at.Equal(now) {
		t.Errorf("notified_at = %v, want %v (recorded after the failure)", at, now)
	}
	if at := remindAt(t, admin, first); at != nil {
		t.Errorf("remind_at = %v, want null (cleared by recordSent)", at)
	}
}

// A reminder time the user sets after the failed tick is not wiped.
func TestRecordSentKeepsNewerRemindAt(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	first := seed(t, admin, "first", now.Add(-2*time.Minute), "")
	later := now.Add(time.Hour)
	s := &fakeSender{}
	s.after = func() {
		if _, err := admin.Exec(context.Background(), `select pg_terminate_backend(pid) from pg_stat_activity
			where datname = current_database() and state like 'idle in transaction%' and pid <> pg_backend_pid()`); err != nil {
			t.Error(err)
		}
		time.Sleep(100 * time.Millisecond)
		if _, err := admin.Exec(context.Background(), `update todos set remind_at = $1 where id = $2`, later, first); err != nil {
			t.Error(err)
		}
	}

	if _, _, err := reminders.Tick(context.Background(), app, s, now); err == nil {
		t.Fatal("Tick returned no error although its transaction was killed")
	}
	if at := remindAt(t, admin, first); at == nil || !at.Equal(later) {
		t.Errorf("remind_at = %v, want %v (set by the user after the tick)", at, later)
	}
	if at := notified(t, admin, first); at != nil {
		t.Errorf("notified_at = %v, want null", at)
	}
}

func TestRunTicksUntilCancelled(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	id := seed(t, admin, "Run", now.Add(-time.Minute), "")
	s := &fakeSender{}
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		reminders.Run(ctx, app, s, 20*time.Millisecond, func() time.Time { return now })
		close(done)
	}()
	for end := time.Now().Add(3 * time.Second); notified(t, admin, id) == nil && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
	}
	stop()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return after ctx ended")
	}
	if ids := s.ids(); len(ids) != 1 {
		t.Errorf("sent ids = %v, want one", ids)
	}
}
