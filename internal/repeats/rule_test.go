package repeats

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestFixture(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/repeats.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Name, Anchor, From, Want string
		Rule                     Rule
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) < 12 {
		t.Fatalf("%d fixture rows, want at least 12", len(rows))
	}
	for _, r := range rows {
		if err := r.Rule.Validate(); err != nil {
			t.Errorf("%s: %v", r.Name, err)
		}
		if got := First(r.Rule, r.Anchor, r.From); got != r.Want {
			t.Errorf("%s: First(%s, %s) = %s, want %s", r.Name, r.Anchor, r.From, got, r.Want)
		}
	}
}

func p(n int) *int { return &n }

func TestValidate(t *testing.T) {
	good := []Rule{
		{Unit: "day", Every: 1},
		{Unit: "day", Every: 30},
		{Unit: "day", Every: 1, Weekdays: []int{}}, // JSON "weekdays": [] means none
		{Unit: "week", Every: 2, Weekdays: []int{0}},
		{Unit: "week", Every: 1, Weekdays: []int{0, 1, 2, 3, 4, 5, 6}},
		{Unit: "month", Every: 1, MonthDay: p(31)},
		{Unit: "month", Every: 1, MonthDay: p(-1)},
		{Unit: "month", Every: 3, Nth: p(1), Weekdays: []int{0}},
		{Unit: "month", Every: 1, Nth: p(-1), Weekdays: []int{5}},
		{Unit: "year", Every: 1, Month: p(1), MonthDay: p(1)},
	}
	bad := []Rule{
		{Unit: "hour", Every: 1},
		{Unit: "day", Every: 0},
		{Unit: "day", Every: 31},
		{Unit: "day", Every: 1, Weekdays: []int{0}},
		{Unit: "week", Every: 1},
		{Unit: "week", Every: 1, Weekdays: []int{7}},
		{Unit: "week", Every: 1, Weekdays: []int{-1}},
		{Unit: "week", Every: 1, Weekdays: []int{0, 1, 2, 3, 4, 5, 6, 0}},
		{Unit: "week", Every: 1, Weekdays: []int{0}, MonthDay: p(1)},
		{Unit: "month", Every: 1},
		{Unit: "month", Every: 1, MonthDay: p(0)},
		{Unit: "month", Every: 1, MonthDay: p(32)},
		{Unit: "month", Every: 1, MonthDay: p(1), Nth: p(1), Weekdays: []int{0}},
		{Unit: "month", Every: 1, Nth: p(5), Weekdays: []int{0}},
		{Unit: "month", Every: 1, Nth: p(0), Weekdays: []int{0}},
		{Unit: "month", Every: 1, Nth: p(1), Weekdays: []int{0, 1}},
		{Unit: "month", Every: 1, Nth: p(1)},
		{Unit: "month", Every: 1, MonthDay: p(1), Month: p(1)},
		{Unit: "year", Every: 1, MonthDay: p(1)},
		{Unit: "year", Every: 1, Month: p(13), MonthDay: p(1)},
		{Unit: "year", Every: 1, Month: p(1), MonthDay: p(-1)},
		{Unit: "year", Every: 1, Month: p(1), MonthDay: p(1), Weekdays: []int{0}},
	}
	for _, r := range good {
		if err := r.Validate(); err != nil {
			t.Errorf("%+v: %v", r, err)
		}
	}
	for _, r := range bad {
		if err := r.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v: %v, want ErrInvalid", r, err)
		}
	}
}

func TestDatesGivesThree(t *testing.T) {
	r := Rule{Unit: "month", Every: 1, MonthDay: p(1)}
	got := Dates(r, "2026-12-01", "2026-11-30", 3)
	if want := []string{"2026-12-01", "2027-01-01", "2027-02-01"}; !slices.Equal(got, want) {
		t.Errorf("Dates = %v, want %v", got, want)
	}
}

// Every date that First gives for a valid rule is itself an occurrence:
// First from that date gives the same date back.
func TestFirstIsStable(t *testing.T) {
	rules := []Rule{
		{Unit: "day", Every: 7},
		{Unit: "week", Every: 3, Weekdays: []int{1, 5}},
		{Unit: "month", Every: 2, MonthDay: p(30)},
		{Unit: "month", Every: 5, Nth: p(-1), Weekdays: []int{0}},
		{Unit: "year", Every: 4, Month: p(2), MonthDay: p(29)},
	}
	for _, r := range rules {
		for _, d := range Dates(r, "2026-01-31", "2026-01-31", 20) {
			if got := First(r, "2026-01-31", d); got != d {
				t.Errorf("%+v: First from %s = %s", r, d, got)
			}
		}
	}
}

// The 14 live templates (Task 23 import, 30 Nov 2026): each anchor is Things'
// own next date, an occurrence, so the anchor snap changes no date of theirs.
func TestImportedShapesKeepTheirDates(t *testing.T) {
	sunday := Rule{Unit: "week", Every: 1, Weekdays: []int{0}}
	first := Rule{Unit: "month", Every: 1, MonthDay: p(1)}
	for _, tc := range []struct {
		rule   Rule
		anchor string
		want   []string // next_on as imported, then the two after
	}{
		{first, "2026-12-01", []string{"2026-12-01", "2027-01-01", "2027-02-01"}}, // ×4
		{Rule{Unit: "month", Every: 1, MonthDay: p(2)}, "2026-12-02", []string{"2026-12-02", "2027-01-02", "2027-02-02"}},
		{Rule{Unit: "week", Every: 1, Weekdays: []int{6}}, "2026-11-28", []string{"2026-12-05", "2026-12-12", "2026-12-19"}},
		{Rule{Unit: "month", Every: 3, Nth: p(1), Weekdays: []int{0}}, "2026-12-06", []string{"2026-12-06", "2027-03-07", "2027-06-06"}},
		{sunday, "2026-11-29", []string{"2026-12-06", "2026-12-13", "2026-12-20"}}, // ×4
		{Rule{Unit: "week", Every: 2, Weekdays: []int{0}}, "2026-11-29", []string{"2026-12-13", "2026-12-27", "2027-01-10"}},
		{Rule{Unit: "year", Every: 1, Month: p(1), MonthDay: p(1)}, "2027-01-01", []string{"2027-01-01", "2028-01-01", "2029-01-01"}},
		{Rule{Unit: "month", Every: 3, MonthDay: p(9)}, "2027-02-09", []string{"2027-02-09", "2027-05-09", "2027-08-09"}},
	} {
		if got := Dates(tc.rule, tc.anchor, "2026-11-30", 3); !slices.Equal(got, tc.want) {
			t.Errorf("%+v from %s: %v, want %v", tc.rule, tc.anchor, got, tc.want)
		}
	}
}
