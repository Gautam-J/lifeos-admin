# Habit tracker (short design)

Asked for by Gautam 19 Dec 2026 ("add Habit Tracker to my lifeos application"). Not yet approved: the PR is the
proposal.

**Why:** habits live in `public.habits` and `public.habit_logs` (10 habits, about 270 logs since Dec 2025), and only
Claude writes them. The app gets a screen to tick them in one tap.

**Data:** no new tables or columns. Migration 00018 gives the role `lifeos_admin` select, insert and update on
`habits` (no delete: Archive sets `active = false`), select, insert, update and delete on `habit_logs` (delete clears
a day), a `lifeos_admin_all` policy on each, and the `notify_change` trigger on each, so an open screen refreshes when
Claude logs a habit. The app writes `source = 'lifeos-admin'`.

**Rules:** one log per habit per day (the existing unique key), status `done` or `skipped`, days are IST dates, no day
after today. A name is 1 to 80 characters and unique with case ignored (Claude finds a habit by `lower(name)`).

**Streaks:** a run is consecutive logged days; a done day counts, a skipped day neither counts nor breaks the run (a
planned rest), a day with no log breaks it. The current streak is the run that reaches today, or yesterday while today
is not logged yet. Best is the longest run ever. Worked out in Go from all logs (hundreds of rows).

**API:** `GET /api/habits` (today and every habit with today's status, streak, best, total, last done day, the last 7
days); `GET /api/habits/{id}` (the habit and all its logs, newest first); `POST /api/habits {"name"}`;
`POST /api/habits/{id}/actions {"type": "rename", "value"} | {"type": "archive" | "restore"}`;
`PUT /api/habits/{id}/days/{YYYY-MM-DD} {"status": "done" | "skipped"}`; `DELETE` on the same path clears the day.
Errors: 400 invalid, 404 unknown habit, 409 name taken.

**Screens:** Home gets a Habits row under Matrix with the count of active habits not logged today. `/habits`: a round
box per habit (tap: done today, tap again: clear), a Skip button while today is open, the streak, and 7 dots for the
last 7 days; archived habits under a fold; + adds a habit. `/habits/{id}`: streak, best, done in the last 30 days and
in all; Done and Skip for today; a month calendar from the first log (24 months at most) where a tap on a past day
goes none, done, skipped, none; "…" has Rename and Archive or Restore.

**Not in scope:** habits on some weekdays only, a target per week, reminders, reordering, deleting a habit.
