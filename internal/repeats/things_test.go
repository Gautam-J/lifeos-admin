package repeats

import (
	"errors"
	"reflect"
	"testing"
)

func TestThingsDate(t *testing.T) {
	for v, want := range map[int64]string{132824576: "2026-11-28", 132845696: "2027-01-01", 132850816: "2027-02-09"} {
		if got := ThingsDate(v); got != want {
			t.Errorf("ThingsDate(%d) = %s, want %s", v, got, want)
		}
	}
}

func TestThingsTime(t *testing.T) {
	for v, want := range map[int64]string{619708416: "09:15", 1207959552: "18:00", 536870912: "08:00"} {
		if got := ThingsTime(v); got != want {
			t.Errorf("ThingsTime(%d) = %s, want %s", v, got, want)
		}
	}
}

// plist is a rule of the export as JSON gives it: numbers are float64. Each
// has the keys every live rule has, which carry nothing the import needs.
func plist(fu, fa float64, of ...map[string]any) map[string]any {
	list := make([]any, len(of))
	for i, o := range of {
		list[i] = o
	}
	return map[string]any{"ed": 64092211200.0, "fa": fa, "fu": fu, "ia": 1706054400.0, "of": list,
		"rc": 0.0, "rrv": 4.0, "sr": 1709251200.0, "tp": 0.0, "ts": 0.0}
}

func with(m map[string]any, k string, v any) map[string]any {
	m[k] = v
	return m
}

func TestFromThings(t *testing.T) {
	o := func(kv ...any) map[string]any {
		m := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	for _, tc := range []struct {
		name string
		raw  map[string]any
		next string
		want Rule
	}{
		{"weekly on Sunday", plist(256, 1, o("wd", 0.0)), "2026-11-29", Rule{Unit: "week", Every: 1, Weekdays: []int{0}}},
		{"every 2 weeks", plist(256, 2, o("wd", 0.0)), "2026-11-29", Rule{Unit: "week", Every: 2, Weekdays: []int{0}}},
		{"weekly on Saturday", plist(256, 1, o("wd", 6.0)), "2026-11-28", Rule{Unit: "week", Every: 1, Weekdays: []int{6}}},
		{"monthly on the 1st", plist(8, 1, o("dy", 0.0)), "2026-12-01", Rule{Unit: "month", Every: 1, MonthDay: p(1)}},
		{"monthly on the 2nd", plist(8, 1, o("dy", 1.0)), "2026-12-02", Rule{Unit: "month", Every: 1, MonthDay: p(2)}},
		{"monthly on the last day", plist(8, 1, o("dy", -1.0)), "2026-11-30", Rule{Unit: "month", Every: 1, MonthDay: p(-1)}},
		{"every 3 months on the 1st Sunday", plist(8, 3, o("wd", 0.0, "wdo", 1.0)), "2026-12-06",
			Rule{Unit: "month", Every: 3, Nth: p(1), Weekdays: []int{0}}},
		{"yearly on 1 January", plist(4, 1, o("dy", 0.0, "mo", 0.0)), "2027-01-01", Rule{Unit: "year", Every: 1, Month: p(1), MonthDay: p(1)}},
		{"after completion: the day of next", with(plist(8, 3, o("dy", 23.0)), "tp", 1.0), "2027-02-09",
			Rule{Unit: "month", Every: 3, MonthDay: p(9)}},
	} {
		got, err := FromThings(tc.raw, tc.next)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
		} else if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}

	weekly := func() map[string]any { return plist(256, 1, o("wd", 0.0)) }
	for _, tc := range []struct {
		name string
		raw  map[string]any
		next string
	}{
		{"an end date", with(weekly(), "ed", 1798761600.0), "2026-11-29"},
		{"a count", with(weekly(), "rc", 5.0), "2026-11-29"},
		{"unit 2", plist(2, 1, o("wd", 0.0)), "2026-11-29"},
		{"an unknown key", with(weekly(), "dl", 1.0), "2026-11-29"},
		{"an unknown key in of", plist(256, 1, o("wd", 0.0, "xx", 1.0)), "2026-11-29"},
		{"no fa", with(weekly(), "fa", nil), "2026-11-29"},
		{"a fraction", plist(256, 1.5, o("wd", 0.0)), "2026-11-29"},
		{"two month days", plist(8, 1, o("dy", 0.0), o("dy", 14.0)), "2026-12-01"},
		{"a shape the rule refuses", plist(256, 1), "2026-11-29"},
		{"tp 2", with(weekly(), "tp", 2.0), "2026-11-29"},
		{"ts set", with(weekly(), "ts", 1.0), "2026-11-29"},
		{"rule version 3", with(weekly(), "rrv", 3.0), "2026-11-29"},
		{"no next date", weekly(), ThingsDate(0)},
	} {
		if _, err := FromThings(tc.raw, tc.next); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", tc.name, err)
		}
	}
}
