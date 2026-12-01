package todos

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"log"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Gautam-J/lifeos-admin/internal/repeats"
	"github.com/Gautam-J/lifeos-admin/internal/testdb"
)

func newServiceAt(t *testing.T, now time.Time) (*Service, *pgxpool.Pool) {
	t.Helper()
	pool := testdb.New(t)
	return NewService(pool, func() time.Time { return now }), pool
}

func ip(n int) *int { return &n }

var (
	weeklySunday = repeats.Rule{Unit: "week", Every: 1, Weekdays: []int{0}}
	daily        = repeats.Rule{Unit: "day", Every: 1}
	monthlyFirst = repeats.Rule{Unit: "month", Every: 1, MonthDay: ip(1)}
)

// makeTemplate creates an Inbox to-do and makes it repeat from next.
func makeTemplate(t *testing.T, s *Service, title string, rule repeats.Rule, next string, remind *string) Todo {
	t.Helper()
	ctx := context.Background()
	td, err := s.Create(ctx, title, "", Target{Kind: "inbox"})
	if err != nil {
		t.Fatal(err)
	}
	tpl, err := s.SetRepeat(ctx, td.ID, RepeatInput{Rule: rule, NextOn: next, RemindTime: remind})
	if err != nil {
		t.Fatal(err)
	}
	return tpl
}

func copiesOf(t *testing.T, pool *pgxpool.Pool, tpl int64) []Todo {
	t.Helper()
	out, err := collect(context.Background(), pool, todoSelect("public.todos")+"where t.repeat_of = $1 order by t.start_on, t.id", tpl)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func nextOn(t *testing.T, pool *pgxpool.Pool, tpl int64) string {
	t.Helper()
	var d string
	if err := pool.QueryRow(context.Background(), `select next_on::text from recurrences where todo_id = $1`, tpl).Scan(&d); err != nil {
		t.Fatal(err)
	}
	return d
}

// testNow is 30 Nov 2026 (a Monday) in IST.
func TestSetRepeatMakesTemplate(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	tpl := makeTemplate(t, s, "bins", weeklySunday, "2026-12-01", nil)
	if inList(t, s, "inbox", tpl.ID) {
		t.Error("the template is still in the Inbox")
	}
	got, _, err := s.Get(ctx, tpl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Repeat == nil {
		t.Fatal("Get gives no Repeat")
	}
	if got.Repeat.NextOn != "2026-12-06" {
		t.Errorf("next_on = %s, want the Sunday 2026-12-06", got.Repeat.NextOn)
	}
	if want := []string{"2026-12-06", "2026-12-13", "2026-12-20"}; !slices.Equal(got.Repeat.NextDates, want) {
		t.Errorf("next_dates = %v, want %v", got.Repeat.NextDates, want)
	}
	if got.StartOn != nil || got.RemindAt != nil {
		t.Errorf("template keeps start_on %v remind_at %v", got.StartOn, got.RemindAt)
	}
	if n := len(copiesOf(t, pool, tpl.ID)); n != 0 {
		t.Errorf("%d copies, want none before the Sunday", n)
	}
}

func TestSetRepeatTodayMakesFirstCopy(t *testing.T) {
	s, pool := newService(t)
	tpl := makeTemplate(t, s, "stretch", daily, "2026-11-30", nil)
	cs := copiesOf(t, pool, tpl.ID)
	if len(cs) != 1 || *cs[0].StartOn != "2026-11-30" {
		t.Fatalf("copies %+v, want one on 2026-11-30", cs)
	}
	if !inList(t, s, "today", cs[0].ID) {
		t.Error("the first copy is not in Today")
	}
	if d := nextOn(t, pool, tpl.ID); d != "2026-12-01" {
		t.Errorf("next_on = %s, want 2026-12-01", d)
	}
}

// A Next off the rule's days starts at the first day on or after it, not a period later.
func TestSetRepeatOffDayNextStartsAtTheFirstDay(t *testing.T) {
	s, _ := newService(t)
	for _, tc := range []struct {
		rule repeats.Rule
		want []string
	}{
		{repeats.Rule{Unit: "month", Every: 3, MonthDay: ip(1)}, []string{"2026-12-01", "2027-03-01", "2027-06-01"}},
		{repeats.Rule{Unit: "week", Every: 2, Weekdays: []int{0}}, []string{"2026-12-06", "2026-12-20", "2027-01-03"}},
	} {
		tpl := makeTemplate(t, s, "off day", tc.rule, "2026-11-30", nil)
		if tpl.Repeat == nil || tpl.Repeat.NextOn != tc.want[0] || !slices.Equal(tpl.Repeat.NextDates, tc.want) {
			t.Errorf("%+v: repeat = %+v, want next_dates %v", tc.rule, tpl.Repeat, tc.want)
		}
	}
}

func TestSetRepeatInvalid(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	td, _ := s.Create(ctx, "x", "", Target{Kind: "inbox"})
	bad := []RepeatInput{
		{Rule: repeats.Rule{Unit: "week", Every: 1}, NextOn: "2026-12-01"},
		{Rule: daily, NextOn: "tomorrow"},
		{Rule: daily, NextOn: "2026-12-01", RemindTime: ptr("8am")},
	}
	for _, in := range bad {
		if _, err := s.SetRepeat(ctx, td.ID, in); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v: err = %v, want ErrInvalid", in, err)
		}
	}
	if _, err := s.SetRepeat(ctx, 999999, RepeatInput{Rule: daily, NextOn: "2026-12-01"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown id: err = %v, want ErrNotFound", err)
	}
	if !inList(t, s, "inbox", td.ID) {
		t.Error("a refused SetRepeat changed the to-do")
	}
}

func TestSetRepeatEditsRule(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	tpl := makeTemplate(t, s, "bins", weeklySunday, "2026-12-01", nil)
	got, err := s.SetRepeat(ctx, tpl.ID, RepeatInput{Rule: monthlyFirst, NextOn: "2026-12-01", RemindTime: ptr("09:15")})
	if err != nil {
		t.Fatal(err)
	}
	if got.Repeat == nil || got.Repeat.Unit != "month" || got.Repeat.NextOn != "2026-12-01" || *got.Repeat.RemindTime != "09:15" {
		t.Errorf("repeat after edit = %+v", got.Repeat)
	}
	if n := len(copiesOf(t, pool, tpl.ID)); n != 0 {
		t.Errorf("%d copies after an edit, want none", n)
	}
}

func TestCopyFields(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	area := seed(t, pool, `insert into areas (name) values ('Home')`)
	td, _ := s.Create(ctx, "water plants", "the balcony too", Target{Kind: "area", ID: area})
	item, _ := s.AddChecklistItem(ctx, td.ID, "fern")
	s.AddChecklistItem(ctx, td.ID, "cactus")
	if _, err := s.SetChecklistItem(ctx, item.ID, nil, ptr(true)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Act(ctx, td.ID, Action{Type: "flags", Urgent: ptr(true), HasUrgent: true, Important: ptr(false), HasImportant: true}); err != nil {
		t.Fatal(err)
	}
	other, _ := s.Create(ctx, "older", "", Target{Kind: "anytime"})
	if _, err := s.SetRepeat(ctx, td.ID, RepeatInput{Rule: daily, NextOn: "2026-11-30", RemindTime: ptr("08:30")}); err != nil {
		t.Fatal(err)
	}
	cs := copiesOf(t, pool, td.ID)
	if len(cs) != 1 {
		t.Fatalf("%d copies, want 1", len(cs))
	}
	c := cs[0]
	if c.Title != "water plants" || c.Notes != "the balcony too" || c.AreaID == nil || *c.AreaID != area || c.List != "anytime" ||
		c.Status != "open" || *c.StartOn != "2026-11-30" || c.RepeatOf == nil || *c.RepeatOf != td.ID {
		t.Errorf("copy = %+v", c)
	}
	if c.Quadrant == nil || *c.Quadrant != "delegate" {
		t.Errorf("copy quadrant = %v, want delegate (the template's flags)", c.Quadrant)
	}
	if want := time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC); c.RemindAt == nil || !c.RemindAt.Equal(want) {
		t.Errorf("remind_at = %v, want %v (08:30 IST)", c.RemindAt, want)
	}
	_, items, err := s.Get(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Title != "fern" || items[0].Done || items[1].Title != "cactus" {
		t.Errorf("copy checklist = %+v, want fern, cactus, not done", items)
	}
	var source string
	pool.QueryRow(ctx, `select source from todos where id = $1`, c.ID).Scan(&source)
	if source != "lifeos-admin" {
		t.Errorf("source = %q", source)
	}
	today, _ := s.List(ctx, "today", 0)
	if len(today) == 0 || today[0].ID != c.ID {
		t.Errorf("Today = %v, want the copy first (before %d)", ids(today), other.ID)
	}
}

// A copy made after its reminder time is marked as notified, so it does not
// ping at once; one made before its reminder time waits for it.
func TestCopyAfterItsReminderTimeDoesNotPing(t *testing.T) {
	notified := func(pool *pgxpool.Pool, id int64) *time.Time {
		var at *time.Time
		if err := pool.QueryRow(context.Background(), `select notified_at from todos where id = $1`, id).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	evening := time.Date(2026, 11, 30, 14, 30, 0, 0, time.UTC) // 20:00 IST
	s, pool := newServiceAt(t, evening)
	tpl := makeTemplate(t, s, "pills", daily, "2026-11-30", ptr("09:00"))
	cs := copiesOf(t, pool, tpl.ID)
	if len(cs) != 1 {
		t.Fatalf("%d copies, want 1", len(cs))
	}
	if at := notified(pool, cs[0].ID); at == nil || !at.Equal(evening) {
		t.Errorf("late copy notified_at = %v, want %v", at, evening)
	}

	s, pool = newService(t) // 00:30 IST
	tpl = makeTemplate(t, s, "pills", daily, "2026-11-30", ptr("09:00"))
	cs = copiesOf(t, pool, tpl.ID)
	if len(cs) != 1 {
		t.Fatalf("%d copies, want 1", len(cs))
	}
	if at := notified(pool, cs[0].ID); at != nil {
		t.Errorf("early copy notified_at = %v, want null", at)
	}
}

func TestCopyAtISTMidnight(t *testing.T) {
	s, pool := newServiceAt(t, time.Date(2026, 11, 30, 18, 31, 0, 0, time.UTC)) // 00:01 on 1 Dec IST
	tpl := makeTemplate(t, s, "rent", monthlyFirst, "2026-12-01", nil)
	cs := copiesOf(t, pool, tpl.ID)
	if len(cs) != 1 || *cs[0].StartOn != "2026-12-01" {
		t.Fatalf("copies %+v, want one on 2026-12-01", cs)
	}
	if made, _, err := s.MakeCopies(context.Background()); err != nil || made != 0 {
		t.Errorf("second pass made %d (%v), want 0", made, err)
	}
	if d := nextOn(t, pool, tpl.ID); d != "2027-01-01" {
		t.Errorf("next_on = %s, want 2027-01-01", d)
	}
}

func TestCatchUpMakesOneCopy(t *testing.T) {
	s, pool := newService(t)
	tpl := makeTemplate(t, s, "stretch", daily, "2026-12-01", nil)
	if _, err := pool.Exec(context.Background(), `update recurrences set next_on = '2026-11-27', anchor_on = '2026-11-27'`); err != nil {
		t.Fatal(err)
	}
	made, skipped, err := s.MakeCopies(context.Background())
	if err != nil || made != 1 || skipped != 3 {
		t.Fatalf("made %d skipped %d (%v), want 1 and 3", made, skipped, err)
	}
	cs := copiesOf(t, pool, tpl.ID)
	if len(cs) != 1 || *cs[0].StartOn != "2026-11-30" {
		t.Errorf("copies %+v, want one dated today", cs)
	}
	if d := nextOn(t, pool, tpl.ID); d != "2026-12-01" {
		t.Errorf("next_on = %s, want 2026-12-01", d)
	}
}

func TestConcurrentTicksCopyOnce(t *testing.T) {
	s, pool := newService(t)
	var tpls []int64
	for range 5 {
		tpls = append(tpls, makeTemplate(t, s, "t", daily, "2026-12-01", nil).ID)
	}
	if _, err := pool.Exec(context.Background(), `update recurrences set next_on = '2026-11-30'`); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			made, _, err := s.MakeCopies(context.Background())
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			total += made
			mu.Unlock()
		}()
	}
	wg.Wait()
	for _, id := range tpls {
		if n := len(copiesOf(t, pool, id)); n != 1 {
			t.Errorf("template %d: %d copies, want 1", id, n)
		}
	}
	if total != 5 {
		t.Errorf("made %d in all, want 5", total)
	}
}

func TestPausedMakesNoCopy(t *testing.T) {
	s, pool := newService(t)
	tpl := makeTemplate(t, s, "t", daily, "2026-12-01", nil)
	if _, err := s.RepeatAction(context.Background(), tpl.ID, "pause"); err != nil {
		t.Fatal(err)
	}
	pool.Exec(context.Background(), `update recurrences set next_on = '2026-11-30'`)
	if made, _, err := s.MakeCopies(context.Background()); err != nil || made != 0 {
		t.Errorf("made %d (%v), want 0", made, err)
	}
}

func TestResumeSkipsPast(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	tpl := makeTemplate(t, s, "bins", weeklySunday, "2026-11-01", nil) // a copy for 29 Nov at once
	s.RepeatAction(ctx, tpl.ID, "pause")
	pool.Exec(ctx, `update recurrences set next_on = '2026-11-15'`)
	got, err := s.RepeatAction(ctx, tpl.ID, "resume")
	if err != nil {
		t.Fatal(err)
	}
	if got.Repeat.Paused || got.Repeat.NextOn != "2026-12-06" {
		t.Errorf("after resume %+v, want active, next 2026-12-06", got.Repeat)
	}
	if n := len(copiesOf(t, pool, tpl.ID)); n != 1 {
		t.Errorf("%d copies, want the 1 from SetRepeat (none for the paused weeks)", n)
	}
}

func TestStopTrashesTemplate(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	tpl := makeTemplate(t, s, "t", daily, "2026-11-30", nil)
	got, err := s.RepeatAction(ctx, tpl.ID, "stop")
	if err != nil || !got.Trashed {
		t.Fatalf("stop = %+v, %v", got, err)
	}
	cs := copiesOf(t, pool, tpl.ID)
	if len(cs) != 1 || cs[0].Trashed {
		t.Errorf("copies after stop = %+v, want the one copy kept", cs)
	}
	pool.Exec(ctx, `update recurrences set next_on = '2026-11-30'`)
	if made, _, _ := s.MakeCopies(ctx); made != 0 {
		t.Errorf("a stopped repeat made %d copies", made)
	}
	if inList(t, s, "trash", tpl.ID) {
		t.Error("the template shows in the Trash")
	}
}

func TestNextCopyNow(t *testing.T) {
	s, pool := newService(t)
	tpl := makeTemplate(t, s, "bins", weeklySunday, "2026-12-01", nil)
	got, err := s.RepeatAction(context.Background(), tpl.ID, "next_copy")
	if err != nil {
		t.Fatal(err)
	}
	cs := copiesOf(t, pool, tpl.ID)
	if len(cs) != 1 || *cs[0].StartOn != "2026-12-06" {
		t.Errorf("copies %+v, want one for 2026-12-06", cs)
	}
	if got.Repeat.NextOn != "2026-12-13" {
		t.Errorf("next_on = %s, want 2026-12-13", got.Repeat.NextOn)
	}
}

func TestRepeatActionUnknown(t *testing.T) {
	s, _ := newService(t)
	tpl := makeTemplate(t, s, "t", daily, "2026-12-01", nil)
	if _, err := s.RepeatAction(context.Background(), tpl.ID, "skip"); !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
	td, _ := s.Create(context.Background(), "plain", "", Target{Kind: "inbox"})
	if _, err := s.RepeatAction(context.Background(), td.ID, "pause"); !errors.Is(err, ErrNotFound) {
		t.Errorf("plain to-do: err = %v, want ErrNotFound", err)
	}
}

func TestCompletedTemplateMakesNoCopy(t *testing.T) {
	s, pool := newService(t)
	tpl := makeTemplate(t, s, "t", daily, "2026-12-01", nil)
	pool.Exec(context.Background(), `update todos set status = 'done', done_at = now() where id = $1`, tpl.ID)
	pool.Exec(context.Background(), `update recurrences set next_on = '2026-11-30'`)
	if made, _, err := s.MakeCopies(context.Background()); err != nil || made != 0 {
		t.Errorf("made %d (%v), want 0", made, err)
	}
}

func TestUpcomingShowsProjection(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	later := seed(t, pool, `insert into todos (title, list, start_on) values ('later', 'anytime', '2026-12-10')`)
	soon := seed(t, pool, `insert into todos (title, list, start_on) values ('soon', 'anytime', '2026-12-02')`)
	bins := makeTemplate(t, s, "bins", weeklySunday, "2026-12-01", ptr("07:00"))
	paused := makeTemplate(t, s, "paused", monthlyFirst, "2026-12-01", nil)
	s.RepeatAction(ctx, paused.ID, "pause")
	stopped := makeTemplate(t, s, "stopped", monthlyFirst, "2026-12-01", nil)
	s.RepeatAction(ctx, stopped.ID, "stop")

	got, err := s.List(ctx, "upcoming", 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{soon, bins.ID, later, paused.ID}; !slices.Equal(ids(got), want) {
		t.Fatalf("upcoming = %v, want %v", ids(got), want)
	}
	b := got[1]
	if b.Repeat == nil || *b.StartOn != "2026-12-06" || b.RemindAt == nil || !b.RemindAt.Equal(time.Date(2026, 12, 6, 1, 30, 0, 0, time.UTC)) {
		t.Errorf("projection = %+v", b)
	}
	if p := got[3]; p.Repeat == nil || !p.Repeat.Paused || p.StartOn != nil {
		t.Errorf("paused = %+v", p)
	}
	if got[0].Repeat != nil {
		t.Error("an ordinary to-do has a Repeat")
	}
}

func TestRepeatingListsEveryTemplate(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	seed(t, pool, `insert into todos (title, list, start_on) values ('ordinary', 'anytime', '2026-12-02')`)
	bins := makeTemplate(t, s, "bins", weeklySunday, "2026-12-01", ptr("07:00"))
	paused := makeTemplate(t, s, "paused", monthlyFirst, "2026-12-01", nil)
	s.RepeatAction(ctx, paused.ID, "pause")
	stopped := makeTemplate(t, s, "stopped", monthlyFirst, "2026-12-01", nil)
	s.RepeatAction(ctx, stopped.ID, "stop")

	got, err := s.List(ctx, "repeating", 0)
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(got, func(a, b Todo) int { return cmp.Compare(a.ID, b.ID) })
	if want := []int64{bins.ID, paused.ID}; !slices.Equal(ids(got), want) {
		t.Fatalf("repeating = %v, want %v", ids(got), want)
	}
	if b := got[0]; b.Repeat == nil || b.Repeat.NextOn != "2026-12-06" || b.StartOn != nil {
		t.Errorf("active = %+v", b)
	}
	if p := got[1]; p.Repeat == nil || !p.Repeat.Paused || p.StartOn != nil {
		t.Errorf("paused = %+v", p)
	}
}

func TestActOnTemplate(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	tpl := makeTemplate(t, s, "t", daily, "2026-12-01", nil)
	got, err := s.Act(ctx, tpl.ID, Action{Type: "title", Value: ptr("renamed")})
	if err != nil || got.Title != "renamed" || got.Repeat == nil {
		t.Errorf("title on a template = %+v, %v", got, err)
	}
	for _, a := range []Action{{Type: "complete"}, {Type: "when", Kind: "today"}, {Type: "trash"}} {
		if _, err := s.Act(ctx, tpl.ID, a); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s on a template: err = %v, want ErrInvalid", a.Type, err)
		}
	}
	if _, err := s.Bulk(ctx, []int64{tpl.ID}, Action{Type: "move", To: "none"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("bulk on a template: err = %v, want ErrNotFound", err)
	}
}

// A copy pass holds a key-share lock on its template (the copy's repeat_of)
// while it waits for the rule row that SetRepeat writes next: SetRepeat must
// not wait for that lock, or the two deadlock.
func TestSetRepeatDoesNotWaitForACopy(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	tpl := makeTemplate(t, s, "bins", weeklySunday, "2026-12-01", nil)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `insert into todos (title, repeat_of) values ('copy', $1)`, tpl.ID); err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if _, err := s.SetRepeat(short, tpl.ID, RepeatInput{Rule: monthlyFirst, NextOn: "2026-12-01"}); err != nil {
		t.Fatalf("SetRepeat waited for the copy's lock: %v", err)
	}
}

// A template already due (the server was off on 29 Nov, the loop has not run
// yet): Create Next Copy makes the copy the loop would make, today's, and
// moves next_on past today, so the loop makes no second copy that day.
func TestNextCopyWhenDue(t *testing.T) {
	s, pool := newService(t)
	ctx := context.Background()
	tpl := makeTemplate(t, s, "stretch", daily, "2026-12-01", nil)
	if _, err := pool.Exec(ctx, `update recurrences set next_on = '2026-11-29', anchor_on = '2026-11-29'`); err != nil {
		t.Fatal(err)
	}
	got, err := s.RepeatAction(ctx, tpl.ID, "next_copy")
	if err != nil {
		t.Fatal(err)
	}
	if got.Repeat.NextOn != "2026-12-01" {
		t.Errorf("next_on = %s, want 2026-12-01", got.Repeat.NextOn)
	}
	if made, _, err := s.MakeCopies(ctx); err != nil || made != 0 {
		t.Errorf("the loop then made %d (%v), want 0", made, err)
	}
	cs := copiesOf(t, pool, tpl.ID)
	if len(cs) != 1 || *cs[0].StartOn != "2026-11-30" {
		t.Errorf("copies %+v, want one dated today", cs)
	}
}

// A pass that fails rolls back every copy it made, so it logs none of them.
func TestCopyLoggedOnlyAfterCommit(t *testing.T) {
	admin, app := testdb.NewAdmin(t)
	s := NewService(app, func() time.Time { return testNow })
	ctx := context.Background()
	makeTemplate(t, s, "ok", daily, "2026-12-01", nil) // copied first: the pass goes by todo_id
	makeTemplate(t, s, "boom", daily, "2026-12-01", nil)
	for _, q := range []string{
		`create function boom() returns trigger language plpgsql as $$ begin raise exception 'boom'; end $$`,
		`create trigger boom before insert on todos for each row when (new.title = 'boom') execute function boom()`,
		`update recurrences set next_on = '2026-11-30'`,
	} {
		if _, err := admin.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	defer func(l *slog.Logger) { slog.SetDefault(l); log.SetOutput(os.Stderr); log.SetFlags(log.LstdFlags) }(slog.Default())
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	if _, _, err := s.MakeCopies(ctx); err == nil {
		t.Fatal("the pass did not fail")
	}
	if strings.Contains(buf.String(), "repeats: copy") {
		t.Errorf("a rolled-back copy was logged:\n%s", buf.String())
	}
}
