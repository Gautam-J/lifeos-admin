// Package repeats computes the dates of a repeat rule ("Regularly" only).
// It is pure: dates are "YYYY-MM-DD" days of the calendar, with no clock and
// no time zone (the caller gives IST days).
package repeats

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// Rule is the shape of a row of public.recurrences. Weekdays: 0 = Sunday … 6.
type Rule struct {
	Unit     string `json:"unit"`
	Every    int    `json:"every"`
	Weekdays []int  `json:"weekdays,omitempty"`
	MonthDay *int   `json:"month_day,omitempty"` // 1–31, or -1 = the last day (month)
	Nth      *int   `json:"nth,omitempty"`       // 1–4, or -1 = the last (month, one weekday)
	Month    *int   `json:"month,omitempty"`     // 1–12 (year)
}

var ErrInvalid = errors.New("invalid rule")

func bad(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...)
}

// Validate checks the shapes of the check recurrences_shape (migration 00007);
// an empty Weekdays counts as none (the caller stores it as null).
func (r Rule) Validate() error {
	if r.Every < 1 || r.Every > 30 {
		return bad("every %d is not 1 to 30", r.Every)
	}
	weekdaysOK := func(min, max int) bool {
		return len(r.Weekdays) >= min && len(r.Weekdays) <= max &&
			!slices.ContainsFunc(r.Weekdays, func(d int) bool { return d < 0 || d > 6 })
	}
	in := func(p *int, lo, hi int) bool { return p != nil && *p >= lo && *p <= hi }
	switch r.Unit {
	case "day":
		if len(r.Weekdays) > 0 || r.MonthDay != nil || r.Nth != nil || r.Month != nil {
			return bad("a daily rule takes no day")
		}
	case "week":
		if !weekdaysOK(1, 7) || r.MonthDay != nil || r.Nth != nil || r.Month != nil {
			return bad("a weekly rule takes 1 to 7 weekdays and nothing else")
		}
	case "month":
		byDay := (in(r.MonthDay, 1, 31) || in(r.MonthDay, -1, -1)) && r.Nth == nil && len(r.Weekdays) == 0
		byWeekday := (in(r.Nth, 1, 4) || in(r.Nth, -1, -1)) && weekdaysOK(1, 1) && r.MonthDay == nil
		if r.Month != nil || !(byDay || byWeekday) {
			return bad("a monthly rule takes a day (1–31 or -1), or nth (1–4 or -1) and one weekday")
		}
	case "year":
		if !in(r.Month, 1, 12) || !in(r.MonthDay, 1, 31) || len(r.Weekdays) > 0 || r.Nth != nil {
			return bad("a yearly rule takes a month (1–12) and a day (1–31)")
		}
	default:
		return bad("unit %q", r.Unit)
	}
	return nil
}

func parse(s string) (time.Time, bool) {
	t, err := time.Parse(time.DateOnly, s)
	return t, err == nil
}

func lastDay(y int, m time.Month) int { return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day() }

// dayIn is day d of the month, or its last day when d is -1 or past the end.
func dayIn(y int, m time.Month, d int) time.Time {
	if last := lastDay(y, m); d == -1 || d > last {
		d = last
	}
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// nthWeekday is the nth (1–4, or -1 = last) weekday wd of the month.
func nthWeekday(y int, m time.Month, nth, wd int) time.Time {
	if nth == -1 {
		last := dayIn(y, m, -1)
		return last.AddDate(0, 0, -((int(last.Weekday()) - wd + 7) % 7))
	}
	first := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 0, (wd-int(first.Weekday())+7)%7+(nth-1)*7)
}

func days(a, b time.Time) int { return int(b.Sub(a).Hours() / 24) }

// First is the first occurrence on or after max(from, anchor) whose period
// (days, weeks from the Sunday of the anchor's week, months or years since
// the anchor) is a multiple of Every. The periods count from the first day of
// the rule on or after the anchor, so an anchor off the rule's days does not
// start a period late. It is "" for an invalid rule or date.
func First(r Rule, anchor, from string) string {
	a, ok1 := parse(anchor)
	f, ok2 := parse(from)
	if !ok1 || !ok2 || r.Validate() != nil {
		return ""
	}
	if r.Every > 1 {
		one := r
		one.Every = 1
		anchor = First(one, anchor, anchor)
		a, _ = parse(anchor)
	}
	start := a
	if f.After(a) {
		start = f
	}
	var got time.Time
	switch r.Unit {
	case "day":
		n := (days(a, start) + r.Every - 1) / r.Every * r.Every
		got = a.AddDate(0, 0, n)
	case "week":
		sunday := a.AddDate(0, 0, -int(a.Weekday()))
		for d := start; ; d = d.AddDate(0, 0, 1) {
			week := days(sunday, d) / 7
			if week%r.Every == 0 && slices.Contains(r.Weekdays, int(d.Weekday())) {
				got = d
				break
			}
		}
	case "month":
		y, m := start.Year(), start.Month()
		for {
			if ((y-a.Year())*12+int(m-a.Month()))%r.Every == 0 {
				if r.MonthDay != nil {
					got = dayIn(y, m, *r.MonthDay)
				} else {
					got = nthWeekday(y, m, *r.Nth, r.Weekdays[0])
				}
				if !got.Before(start) {
					break
				}
			}
			if m++; m > 12 {
				y, m = y+1, 1
			}
		}
	case "year":
		for y := start.Year(); ; y++ {
			if (y-a.Year())%r.Every == 0 {
				if got = dayIn(y, time.Month(*r.Month), *r.MonthDay); !got.Before(start) {
					break
				}
			}
		}
	}
	return got.Format(time.DateOnly)
}

// Dates are the first n occurrences on or after max(from, anchor).
func Dates(r Rule, anchor, from string, n int) []string {
	out := make([]string, 0, n)
	for len(out) < n {
		d := First(r, anchor, from)
		if d == "" {
			break
		}
		out = append(out, d)
		next, _ := parse(d)
		from = next.AddDate(0, 0, 1).Format(time.DateOnly)
	}
	return out
}
