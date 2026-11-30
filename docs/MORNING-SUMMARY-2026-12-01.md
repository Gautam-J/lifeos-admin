# Morning summary — 1 December 2026

Written by Claude for Gautam. Both releases are live at https://lifeos.neoquant.trade.

## First, on your iPhone (about 10 minutes)

1. **Upload the new skill.** claude.ai → Settings → Capabilities → Skills → replace `lifeos` with
   `/tmp/claude-1000/-home-gautam/f6816d8d-3993-4412-85ad-31e36ac24520/scratchpad/lifeos-skill.zip`
   (sent in chat too). Until then, Claude's old skill fails on checklists (the old column is gone).
2. Check what only the phone can show, and note what is wrong:
   1. Quick Find and Home **+** → New To-Do open the keyboard on the first tap.
   2. Enter saves a new to-do, closes the card, and the to-do is at the top of its list.
   3. The When sheet stays open after you pick a day, so you can add a time.
   4. One emoji per area.
   5. A long press drags a row; a tap still opens it; scrolling still works.
   6. **…** → Select: pick several, then When, Move, Deadline, Mark as Done / Mark as Canceled.
   7. Home row "Show the Today count on the app icon" → Allow → the icon shows the count (it updates while the app is open; it can go stale when closed — an iOS limit without Web Push).
   8. Upcoming shows your 14 repeats at their next dates; this morning there should be 4 new copies dated 1 Dec (the 1st-of-the-month ones).
   9. Areas and projects: create, rename, move, complete, delete (from Home **+** or the area/project page).

## What happened

| When (IST) | What |
|---|---|
| 29 Nov 22:05 | Release 1 live (Things replacement). Your smoke test: quick add, reminders and lists worked. |
| 29 Nov night | Task 16 (skill + Grafana per-area panels), final review of release 1, one hotfix: a reminder on an overdue to-do now goes on today (it was placed on the old date and skipped). |
| 30 Nov | Release 2 designed from your feedback and 25 screenshots, planned (27 tasks), built and reviewed task by task. |
| 30 Nov 18:22 | Release 2 live: migrations 00005–00007, your 14 Things repeats imported with 7 reminder times. All checks passed; 6,297 to-dos, 2,479 checklist items, 17 areas, 39 projects unchanged. |
| 30 Nov 22:25 | Final review of release 2 → one fix wave deployed (new repeats with "every 2+" no longer start a period late, and 3 small fixes). |

Backups: `~/backups/lifeos-before-release1-2026-11-29.dump`, `~/backups/lifeos-before-release2-2026-11-30.dump`, and the release 1 binary `~/backups/lifeos-admin-release1`.

## What changed in release 2 (your feedback → result)

- Keyboard on Quick Find and Home **+**; the new card closes after it saves; new to-dos go on top.
- Every list row shows its area or project with Things' icons; Upcoming groups as in Things (days, rest of the month, months, years, Later); Anytime and Someday group by area and project.
- The When sheet stays open after a day; one emoji per area; the Today count on the app icon.
- Drag and drop: to-dos in every ordered list, checklist items, areas and projects on Home (long press on the phone, mouse on the Mac).
- Multi-select with bulk When, Move, Deadline, Mark as Done, Mark as Canceled.
- Create, rename, move, complete and delete areas and projects; delete works only when empty and moves it to Trash.
- Repeats ("Regularly" only): every N days/weeks/months/years, weekdays, day of month or nth/last weekday, a reminder time, pause/resume/stop, create next copy. One copy per occurrence, made just after midnight IST.
- The lifeos skill knows all of this; a plan day is the When date and a time is a reminder (a deadline only for "by/before/due").

## Decisions I made for you

- **Release 2 design:** 65 numbered decisions with reasons are in `docs/superpowers/specs/2026-11-30-lifeos-admin-release-2-design.md` ("Decisions"). The ones you are most likely to want changed:
  - "New tasks … stay at top" was read as: new to-dos go to the top (Things behaviour).
  - Repeats keep only "Regularly"; no end date, no count, no "add deadline", no yearly nth weekday (no red boxes were in the screenshots, so I chose).
  - After downtime, a repeat makes one copy (today), not one per missed day; a copy made after its reminder time does not ping.
  - Deleting an area or project needs it empty and only trashes it.
  - The app icon count updates only while the app runs.
- **Build rulings:** every ruling (R1–R31 for release 1, R2-0–R2-14 for release 2) is in the two ledgers:
  `.superpowers/sdd/2026-11-29-lifeos-admin-release-1/progress.md` and `.superpowers/sdd/2026-11-30-lifeos-admin-release-2/progress.md` (git-ignored, on the Pi). Each has its reason and its cost if wrong.

## Still open (nothing blocks daily use)

- **Git:** `~/lifeos-admin` has branches `feat/release-1` and `feat/release-2` (release 2 on top of release 1), no remote yet, not merged into `main`. The skill repo branch `feat/lifeos-skill` has 2 new commits not pushed (PR #2 has the earlier ones). pi-infra `263b902` (Grafana) is not pushed.
- **Release 3 list** (in the spec): keyboard shortcuts, calendar events in Upcoming, the Gruvbox palette.
- **Known minors** (from the final reviews; full list in `final-review.md` of each ledger folder): `v_repeats` still lists repeats of a completed project (needs a migration); one failing repeat would block the copy pass until fixed (none can fail today); screen-reader names for drag; a few test timing flakes on the Pi.
