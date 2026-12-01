package todos

import (
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // the binary must not depend on system zoneinfo
	"unicode"
)

// ErrInvalid is wrapped by every error that a bad action or target causes.
var ErrInvalid = errors.New("invalid")

var ist = func() *time.Location {
	l, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		panic(err)
	}
	return l
}()

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...)
}

// Today is the date of now in Asia/Kolkata, as "YYYY-MM-DD".
func Today(now time.Time) string { return now.In(ist).Format(time.DateOnly) }

func cleanTitle(s string) (string, error) {
	// Same set as the TypeScript twin: Unicode white space (incl. U+0085) and U+FEFF.
	s = strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
	if s == "" {
		return "", invalid("title is empty")
	}
	return s, nil
}

func dateArg(d *string) (string, error) {
	if d == nil {
		return "", invalid("date is missing")
	}
	if _, err := time.Parse(time.DateOnly, *d); err != nil {
		return "", invalid("date %q is not YYYY-MM-DD", *d)
	}
	return *d, nil
}

// Apply returns t after action a. It reads no clock: now is the only time input.
func Apply(t Todo, a Action, now time.Time) (Todo, error) {
	start, due := t.StartOn, t.DueOn
	switch a.Type {
	case "title":
		if a.Value == nil {
			return t, invalid("title is missing")
		}
		title, err := cleanTitle(*a.Value)
		if err != nil {
			return t, err
		}
		t.Title = title
	case "notes":
		if a.Value == nil {
			return t, invalid("notes are missing")
		}
		t.Notes = *a.Value
	case "when":
		switch a.Kind {
		case "today", "date":
			d := Today(now)
			if a.Kind == "date" {
				var err error
				if d, err = dateArg(a.Date); err != nil {
					return t, err
				}
			}
			if t.RemindAt != nil && d < Today(now) { // a reminder cannot sit on a past day
				d = Today(now)
			}
			t.StartOn, t.List = &d, "anytime"
			if t.RemindAt != nil { // ruling R25: the reminder moves with the day, at its time of day in IST
				day, err := time.ParseInLocation("2006-01-02", d, ist)
				if err != nil {
					return t, invalid("date %q", d)
				}
				at := t.RemindAt.In(ist)
				moved := time.Date(day.Year(), day.Month(), day.Day(), at.Hour(), at.Minute(), at.Second(), at.Nanosecond(), ist).UTC()
				t.RemindAt = &moved
			}
		case "someday":
			t.List, t.StartOn, t.RemindAt = "someday", nil, nil
		case "clear":
			t.StartOn, t.RemindAt = nil, nil
		default:
			return t, invalid("when kind %q", a.Kind)
		}
		if t.DueOn != nil && *t.DueOn <= Today(now) { // a picked When ends the deadline's pull into Today
			d := *t.DueOn
			t.DueHandled = &d
		}
	case "remind":
		if a.Time == nil {
			t.RemindAt = nil
			break
		}
		if len(*a.Time) != 5 {
			return t, invalid("time %q is not HH:MM", *a.Time)
		}
		day := Today(now)
		if t.StartOn != nil && *t.StartOn > day { // an overdue to-do's reminder goes on today
			day = *t.StartOn
		}
		at, err := time.ParseInLocation("2006-01-02 15:04", day+" "+*a.Time, ist)
		if err != nil {
			return t, invalid("time %q is not HH:MM", *a.Time)
		}
		at = at.UTC()
		t.RemindAt, t.StartOn = &at, &day
		t.List = "anytime" // a reminder needs a date, so inbox and someday become scheduled
	case "deadline":
		var due *string
		if a.Date != nil {
			d, err := dateArg(a.Date)
			if err != nil {
				return t, err
			}
			due = &d
		}
		if (due == nil) != (t.DueOn == nil) || (due != nil && *due != *t.DueOn) { // a new deadline is not handled yet
			t.DueHandled = nil
		}
		t.DueOn = due
	case "move":
		switch a.To {
		case "inbox":
			t.AreaID, t.ProjectID, t.List, t.StartOn, t.RemindAt = nil, nil, "inbox", nil, nil
		case "none":
			t.AreaID, t.ProjectID = nil, nil
		case "area", "project":
			if a.ID <= 0 {
				return t, invalid("move to %s needs an id", a.To)
			}
			id := a.ID
			t.AreaID, t.ProjectID = nil, nil
			if a.To == "area" {
				t.AreaID = &id
			} else {
				t.ProjectID = &id
			}
			if t.List == "inbox" {
				t.List = "anytime"
			}
		default:
			return t, invalid("move target %q", a.To)
		}
	case "complete", "cancel":
		status := map[string]string{"complete": "done", "cancel": "canceled"}[a.Type]
		if t.Status == status && t.DoneAt != nil {
			break // already so: keep the original done_at
		}
		n := now.UTC()
		t.Status, t.DoneAt = status, &n
	case "reopen":
		t.Status, t.DoneAt = "open", nil
	case "flags":
		if !a.HasUrgent && !a.HasImportant {
			return t, invalid("flags needs urgent or important")
		}
		if a.HasUrgent {
			t.Urgent = a.Urgent
		}
		if a.HasImportant {
			t.Important = a.Important
		}
		t.Quadrant = quadrantOf(t.Urgent, t.Important)
		if t.Quadrant != nil && t.List == "inbox" { // a sorted to-do leaves the Inbox
			t.List = "anytime"
		}
	case "seen":
		d := Today(now)
		t.SeenOn = &d
	case "trash":
		t.Trashed = true
	case "restore":
		t.Trashed = false
	default:
		return t, invalid("action type %q", a.Type)
	}
	if (start == nil) != (t.StartOn == nil) || (start != nil && *start != *t.StartOn) {
		t.TodayOrder = nil // a new day gives it a new place in Today
	}
	if !sameDate(start, t.StartOn) || !sameDate(due, t.DueOn) { // the person picked the day, so saw it
		d := Today(now)
		t.SeenOn = &d
	}
	return t, nil
}

// New returns the to-do that "+" creates in the given place. The caller sets ID.
func New(title, notes string, target Target, now time.Time) (Todo, error) {
	title, err := cleanTitle(title)
	if err != nil {
		return Todo{}, err
	}
	t := Todo{Title: title, Notes: notes, List: "anytime", Status: "open", CreatedAt: now.UTC()}
	switch target.Kind {
	case "inbox":
		t.List = "inbox"
	case "today":
		d := Today(now)
		t.StartOn, t.SeenOn = &d, &d
	case "anytime":
	case "someday":
		t.List = "someday"
	case "area", "project":
		if target.ID <= 0 {
			return Todo{}, invalid("%s target needs an id", target.Kind)
		}
		id := target.ID
		if target.Kind == "area" {
			t.AreaID = &id
		} else {
			t.ProjectID = &id
		}
	default:
		return Todo{}, invalid("target %q", target.Kind)
	}
	return t, nil
}

func sameDate(a, b *string) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}
