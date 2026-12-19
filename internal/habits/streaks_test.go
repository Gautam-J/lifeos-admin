package habits

import (
	"slices"
	"testing"
	"time"
)

func days(pairs ...string) []Day {
	var out []Day
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, Day{On: pairs[i], Status: pairs[i+1]})
	}
	return out
}

func TestSummarize(t *testing.T) {
	const today = "2026-12-19"
	for _, tc := range []struct {
		name         string
		logs         []Day
		streak, best int
		total        int
		todayStatus  string
		recent       []string
		lastDone     string
	}{
		{name: "no logs", recent: []string{"", "", "", "", "", "", ""}},
		{
			name:   "today open: the run to yesterday counts",
			logs:   days("2026-12-16", "done", "2026-12-17", "done", "2026-12-18", "done"),
			streak: 3, best: 3, total: 3,
			recent:   []string{"", "", "", "done", "done", "done", ""},
			lastDone: "2026-12-18",
		},
		{
			name:   "today done",
			logs:   days("2026-12-18", "done", "2026-12-19", "done"),
			streak: 2, best: 2, total: 2, todayStatus: "done",
			recent:   []string{"", "", "", "", "", "done", "done"},
			lastDone: "2026-12-19",
		},
		{
			name:   "a missed day breaks the run",
			logs:   days("2026-12-10", "done", "2026-12-11", "done", "2026-12-12", "done", "2026-12-14", "done", "2026-12-18", "done"),
			streak: 1, best: 3, total: 5,
			recent:   []string{"", "done", "", "", "", "done", ""},
			lastDone: "2026-12-18",
		},
		{
			name:   "a skipped day neither counts nor breaks",
			logs:   days("2026-12-16", "done", "2026-12-17", "skipped", "2026-12-18", "done", "2026-12-19", "skipped"),
			streak: 2, best: 2, total: 2, todayStatus: "skipped",
			recent:   []string{"", "", "", "done", "skipped", "done", "skipped"},
			lastDone: "2026-12-18",
		},
		{
			name:   "nothing since the day before yesterday",
			logs:   days("2026-12-16", "done", "2026-12-17", "done"),
			streak: 0, best: 2, total: 2,
			recent:   []string{"", "", "", "done", "done", "", ""},
			lastDone: "2026-12-17",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := summarize(habitRow{ID: 1, Name: "x", Active: true, CreatedAt: time.Now()}, tc.logs, today)
			if h.Streak != tc.streak || h.Best != tc.best || h.Total != tc.total {
				t.Errorf("streak, best, total = %d, %d, %d; want %d, %d, %d", h.Streak, h.Best, h.Total, tc.streak, tc.best, tc.total)
			}
			got := ""
			if h.Today != nil {
				got = *h.Today
			}
			if got != tc.todayStatus {
				t.Errorf("today = %q, want %q", got, tc.todayStatus)
			}
			if !slices.Equal(h.Recent, tc.recent) {
				t.Errorf("recent = %q, want %q", h.Recent, tc.recent)
			}
			last := ""
			if h.LastDone != nil {
				last = *h.LastDone
			}
			if last != tc.lastDone {
				t.Errorf("last done = %q, want %q", last, tc.lastDone)
			}
		})
	}
}
