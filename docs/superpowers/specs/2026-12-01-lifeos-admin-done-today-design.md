# Today: "done today" counter — design (short)

Asked by Gautam, 1 Dec 2026 ("build done today counter, write spec, build, and deploy"). No open questions; the calls below are Claude's.

## Intent

Make the day's wins visible. With ADHD, finished work that is not seen does not register; a count in Today shows progress.

## What it does

- A line at the top of Today, above the new to-dos bar: a green check icon and "**N** done today".
- N = to-dos with status `done`, not trashed, whose `done_at` falls on today's date in IST.
- The line hides when N = 0 (a zero is not a win).
- Tapping the line opens the Logbook (`/logbook`).

## Approach

- **Chosen: a server count in the sidebar payload** (`Sidebar.done_today`, query `CountDoneToday(today)`), like `today`,
  `inbox` and `unsorted`. The sidebar already reloads after each action settles, so the count goes up about a second
  after a tick. One small query, no new endpoint.
- Count in the browser from the Today rows: misses to-dos done from other screens and from ntfy. Rejected.
- New endpoint: more code for the same number. Rejected.

## Builder's calls

- Canceled to-dos do not count. Checklist items do not count. Repeat copies count (they are real to-dos).
- The day boundary is IST, as `lifeos_admin.today()`.
- Look: `text-green`, 15 px, Lucide `CircleCheck` 16 px, tap target at least 44 px tall.

## Non-goals

No streaks, no history chart, no count on Home.
