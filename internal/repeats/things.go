package repeats

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"
)

// ThingsDate unpacks a date of the Things database (year, month and day in
// the bits of one integer) as "YYYY-MM-DD".
func ThingsDate(v int64) string {
	return fmt.Sprintf("%04d-%02d-%02d", v>>16, (v>>12)&15, (v>>7)&31)
}

// ThingsTime unpacks a reminder time of the Things database as "HH:MM".
func ThingsTime(v int64) string {
	return fmt.Sprintf("%02d:%02d", v>>26, (v>>20)&63)
}

// Things gives a rule without an end the end date 4001-01-01 (seconds since 1970).
var noEnd = time.Date(4000, 1, 1, 0, 0, 0, 0, time.UTC).Unix()

var thingsUnits = map[int]string{16: "day", 256: "week", 8: "month", 4: "year"}

// thingsKeys are the keys of every live rule; ia and sr (dates Things keeps
// for itself) carry nothing a Rule needs.
var thingsKeys = []string{"ed", "fa", "fu", "ia", "of", "rc", "rrv", "sr", "tp", "ts"}

func thingsNum(m map[string]any, k string) (int, error) {
	f, ok := m[k].(float64)
	if !ok || f != math.Trunc(f) {
		return 0, bad("things: %s = %v is not a whole number", k, m[k])
	}
	return int(f), nil
}

// FromThings maps a rule of the Things export (the plist rt1_recurrenceRule,
// read from JSON) to a Rule; next is the template's next date. It maps only
// what it knows exactly and refuses the rest: an end date, a count, another
// unit, type or key. An "after completion" rule (tp 1) becomes the same unit
// and every on the day of next (decision 36).
func FromThings(raw map[string]any, next string) (Rule, error) {
	for k := range raw {
		if !slices.Contains(thingsKeys, k) {
			return Rule{}, bad("things: unknown key %q", k)
		}
	}
	var n [7]int
	var errs [7]error
	for i, k := range []string{"fu", "fa", "tp", "ed", "rc", "ts", "rrv"} {
		n[i], errs[i] = thingsNum(raw, k)
	}
	if err := errors.Join(errs[:]...); err != nil {
		return Rule{}, err
	}
	fu, fa, tp, ed, rc, ts, rrv := n[0], n[1], n[2], n[3], n[4], n[5], n[6]
	unit, ok := thingsUnits[fu]
	switch {
	case !ok:
		return Rule{}, bad("things: unit fu = %d", fu)
	case int64(ed) < noEnd:
		return Rule{}, bad("things: the rule ends on %s", time.Unix(int64(ed), 0).UTC().Format(time.DateOnly))
	case rc != 0:
		return Rule{}, bad("things: the rule ends after %d times", rc)
	case tp != 0 && tp != 1, ts != 0, rrv != 4:
		return Rule{}, bad("things: tp %d, ts %d, rrv %d (known: tp 0 or 1, ts 0, rrv 4)", tp, ts, rrv)
	}
	day, err := time.Parse(time.DateOnly, next)
	if err != nil {
		return Rule{}, bad("things: next date %q", next)
	}
	of, ok := raw["of"].([]any)
	if !ok {
		return Rule{}, bad("things: of = %v", raw["of"])
	}

	r := Rule{Unit: unit, Every: fa}
	once := func(dst **int, k string, v int) error {
		if *dst != nil {
			return bad("things: of sets %s twice", k)
		}
		*dst = &v
		return nil
	}
	if tp == 1 { // its of is the day of the first one; the next date holds the day it keeps
		d := day.Day()
		r.MonthDay, of = &d, nil
	}
	for _, e := range of {
		m, ok := e.(map[string]any)
		if !ok {
			return Rule{}, bad("things: of entry %v", e)
		}
		for k := range m {
			v, err := thingsNum(m, k)
			if err != nil {
				return Rule{}, err
			}
			switch k {
			case "wd":
				r.Weekdays = append(r.Weekdays, v)
			case "dy": // 0-based; -1 is the last day
				if v >= 0 {
					v++
				}
				err = once(&r.MonthDay, k, v)
			case "wdo":
				err = once(&r.Nth, k, v)
			case "mo": // 0-based
				err = once(&r.Month, k, v+1)
			default:
				err = bad("things: unknown key %q in of", k)
			}
			if err != nil {
				return Rule{}, err
			}
		}
	}
	slices.Sort(r.Weekdays)
	if err := r.Validate(); err != nil {
		return Rule{}, err
	}
	return r, nil
}
