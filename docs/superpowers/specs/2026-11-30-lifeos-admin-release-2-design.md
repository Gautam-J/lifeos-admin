# lifeos-admin: design (release 2)

Date: 2026-11-30
Release 1 spec: `docs/superpowers/specs/2026-11-29-lifeos-admin-design.md` (live since
2026-11-29 22:05 IST). Everything in it still holds unless this spec changes it.
Decision doc: https://claude.ai/artifact/J2wcJJPe3RGUhrk88p5LrD, section "Round Two -
feedback reference" (25 screenshots). Local copies: `.reference/things-ios/r2/NN-*.png`,
described in `.reference/things-ios/r2/INDEX.md` (git-ignored; personal data).

Gautam asked for this release to be specified, planned and built without him. Every
open question was decided by Claude; the decisions are listed below, each with its
reason, so he can read them in the morning and overrule any of them.

## Intent

Release 1 replaced Things 3 on Gautam's iPhone. His smoke test passed: quick add,
reminders and the lists work. Release 2 fixes what felt wrong in daily use, makes the
lists look like his Things screenshots, and adds what he still misses from Things:
repeating to-dos, drag and drop, multi-select with bulk actions, and creating,
renaming and deleting areas and projects.

Success: for one week he does all his to-do work in the app, including the 14
repeating to-dos, without opening a database tool or asking Claude to fix a list.

## Goals (release 2)

### A. His feedback (2026-11-29), each item

1. Upcoming groups like Things: days, then the rest of the month, months, years,
   Later (screenshots 09–11).
2. Quick Find on Home opens the keyboard on the first tap.
3. Home's **+** opens the new to-do with the keyboard up.
4. The new to-do card closes after it saves (also when saved from the keyboard).
5. New to-dos stay at the top of the list, where they were typed.
6. Every list shows the area or project under the title, with the row icons, as
   Upcoming does (03).
7. The app icon shows the number of open to-dos in Today (iOS badge).
8. A tap on a day in the When sheet does not close it, so a time can be set next.
9. One emoji in front of an area, not two.
10. Create, rename and delete areas and projects; a project with or without an area.
11. Drag and drop: to-dos, areas and projects.
12. Multi-select of to-dos: bulk done, move, When (with reminders) and deadline.
13. Repeating to-dos, "Regularly" only (16–25).

Not changed, as he said: the open card does not show its area ("okay as it is").

### B. From the screenshots

- Rows: ★ before a to-do that is also in Today (04); the deadline as "⚑ 2d left" on
  the right (03); a dashed box for Someday (05, 06); a grey ↻ after the title of a
  repeat copy and a blue ↻ before a projected repeat (09, 14).
- The card shows the deadline as "Tue, 1 Dec · 2 days left" (02), and dates of
  another year with the year (12).
- Anytime and Someday grouped under area and project headers (04, 06).
- Checklist items reorder by a handle (08).
- Home's **+** menu: New To-Do, New Project, New Area (13).
- Multi-select bar: When · Move · Delete · … (14).

### C. Postponed from release 1

- Repeating to-dos: the `recurrences` table and the 14 active Things templates.
- Drag to reorder.
- Keyboard shortcuts: moved to Release 3 (decision 37).
- Release 1 deferred minors that matter now: focus without a scroll jump, and a
  message when a refresh fails because the Access login ran out.

## Non-goals

Dropped (Gautam's words, or not part of daily use):

- "After Completion" repeats (his words).
- Repeat options: Ends On Date, Ends After N, Add Deadline, and "the nth weekday" for
  yearly repeats (decision 24).
- The card's "…" menu items Duplicate, Convert to Project, Find in Text, Share
  (decision 26).
- Tags (dropped in release 1; the card's tag icon stays out).
- Calendar events in Upcoming (decision 8).
- The area link under an open card (his "okay as it is").
- Drag across lists, groups or areas, and drag in Upcoming, Logbook, Trash and Search
  (decision 17). Move does that.
- Restoring a deleted area or project from the app (decision 12).
- Web Push, a service worker, or a badge that updates while the app is closed
  (decision 9).

Release 3 (later, not in this build): see the list at the end.

## Decisions (made autonomously, 2026-11-30)

Reading the feedback

1. **"New tasks added stay at top, not at the bottom".** Read as: a new to-do must stay
   at the top of the list, where its card opened; today it jumps to the bottom after
   saving. Things puts new to-dos on top (08: the newest to-dos head Today), and the
   release 1 ledger noted the same gap. *Why: it matches the screenshot and the
   release 1 code, which appends new rows at the end.*
2. **Every writer's new to-do goes on top**, not only the app's: a database trigger gives
   a new row without a position the lowest position minus one. *Why: to-dos from
   Claude, the Shortcut and repeat copies then behave the same.*
3. **Enter on the new to-do card saves and closes it**; the keyboard goes down. Notes
   keep Enter for a new line. *Why: his words; one to-do per tap of +.*
4. **When sheet:** a tap on Today or a day saves at once and leaves the sheet open, with
   the day checked; ✕, Esc or a tap outside closes it. Someday and Clear still close it.
   *Why: he sets a time after the day; nothing follows Someday or Clear.*
5. **One emoji:** the live area names already start with their emoji, and the app also
   showed `areas.emoji`. The app shows the name only. The column stays as it is.
   *Why: 16 of 17 names hold the emoji; one name has it and no column value.*
6. **The area or project line** shows under every row, except where the screen or a
   group header already names it (the area page, the project page, Anytime and Someday
   groups). A to-do in a project shows the project's name; one in an area, the area's.
   *Why: this is what Things does (03, 04, 06).*
7. **Upcoming groups:** each of the next 7 days ("30 Tomorrow", "1 Tuesday"); then the
   rest of that month ("December 7–31"); then the next 3 months by name; then the rest
   of that year and each later year up to this year + 4 ("2027" … "2030"); then
   "Later". Rows outside the day groups carry a "13/12" badge (in Later: the year).
   Only groups with rows show. *Why: matches 09–11; empty headers add scrolling and
   Upcoming has no drag that needs them.*
8. **No calendar events** in Upcoming (or Today). *Why: the server would need a Google
   Calendar login; release 1 dropped the calendar bar for good. Release 3.*
9. **Badge:** while the app is open, it sets the icon badge to the Today count
   (`navigator.setAppBadge`), and clears it at 0. iOS allows this only after
   notification permission, so Home shows a one-time row "Show the Today count on the
   app icon" that asks for it. No service worker, no push. *Limit, honestly: iOS runs no
   code of a closed web app, so the badge shows the count of the last time the app ran.
   It is stale after midnight, or after Claude adds a to-do, until the app is opened.
   A badge that updates while closed needs Web Push, which Gautam rejected in release 1
   (Release 3 if he wants it).*
10. **Keyboard on iOS:** iOS opens the keyboard only when a field gets the focus inside
    the tap itself. A tap that changes screen (Quick Find, New To-Do from Home, New
    Project, New Area) first focuses a hidden text field in the same tap; the new
    screen then moves the focus to its own field, and iOS keeps the keyboard up.
    *Why: the known way to keep the keyboard across a navigation; no screen redesign.*
11. **Home's + opens a menu** (New To-Do, New Project, New Area), as in 13. The +
    of every list still opens the new to-do directly. *Why: the only place to create
    areas and projects, as in Things; costs one tap only from Home.*

Areas and projects

12. **Delete only when empty:** an area with no active project and no open to-do, a
    project with no open to-do. Delete sets a new `trashed` flag; no row is deleted.
    Otherwise the app says what is left ("2 open to-dos"). *Why: no data loss and no
    restore screen; multi-select empties a project in three taps.*
13. **Complete Project** asks first, then marks the project done (`completed_on` today)
    and its open to-dos done. *Why: Things' default; one step to finish a project.*
14. **Emoji of a new area or project:** typed into the name. *Why: the live names work
    this way; no picker to build.*
15. **New areas and projects go to the end** of Home (of their area for a project).
    Areas and projects start in their current order (by name). *Why: Things adds them
    at the end; the order then is his to drag.*
16. **Completed projects** are not listed in the app in this release; rows of their
    to-dos (Logbook, Search) still show the project's name. *Why: Logbook of projects is
    not daily use. Release 3.*

Drag and drop

17. **What drags:** to-dos within one list or group (Inbox, Today, an Anytime group, a
    Someday group, a section of an area page, a project page), checklist items by their
    handle, areas on Home, and projects within their area on Home. Not: Upcoming (its
    order is the date; When reschedules), Logbook, Trash, Search; nothing across groups
    or areas (Move does that). *Why: half the code of cross-container drag, and no
    accidental moves on a phone.*
18. **Library: @dnd-kit** (`core`, `sortable`, `utilities`). Touch starts with a long
    press (300 ms), so taps and scrolling still work; the mouse starts after a 5 px move;
    the keyboard can move a row too. *Why: native HTML drag does not work with touch on
    iOS; dnd-kit does and supports React 19.*
19. **Saving an order:** the drop sends the ids of that section in their new order and
    the server writes positions 1..n. *Why: no fractional maths; a lost update is fixed
    by the next drag.*
20. **Today has its own order** (`today_order`), as Things has. Rows not yet ordered in
    Today (new, or just arrived by date) come first, then the ordered ones. Changing a
    to-do's When date clears its Today position. *Why: ordering Today must not reorder
    projects, and arrivals show on top like new to-dos.*

Multi-select

21. **Entry:** "…" → Select in a list's header (long press is drag). Rows show a
    selection circle on the right (14); the header shows Done. Lists: Inbox, Today,
    Upcoming (copies, not projected repeats), Anytime, Someday, area and project pages.
    Not Logbook, Trash, Search. *Why: those are the lists of open to-dos.*
22. **Bar:** When · Move · Delete · …, the "…" holding Mark as Done, Cancel, Deadline…,
    Select All. After an action the app leaves selection mode (When: when its sheet
    closes). *Why: his list (done, move, reminders, deadline) plus Things' bar.*
23. **One request, all or nothing**, up to 500 to-dos; the screen changes at once and
    goes back if the server refuses. Delete shows "Moved 3 to Trash · Undo". *Why: a
    half-applied bulk action is the worst result.*

Repeats

24. **Options kept** (Regularly only):
    - Every N day / week / month / year, N from 1 to 30 (17). *Why: the core of a rule.*
    - On: one or more weekdays for a week (18, 19). *Why: 6 of the 14 live rules.*
    - On for a month: a day (1–31, or the last day), or "the 1st–4th or last weekday".
      *Why: 5 live rules use a day, 1 uses "the first Sunday".*
    - On for a year: a month and a day. *Why: 1 live rule (1 January).*
    - Next: the date of the next copy (20). *Why: sets when the series starts.*
    - Add Reminder: the time for each copy. *Why: 7 live rules have one.*
    - The card line "Repeat every month on the 1st day – 1 Dec, 1 Jan, 1 Feb, …" (24).
    - The line's menu: Edit Rule…, Create Next Copy, Pause / Resume, Stop (25). *Why:
      editing, doing one early, holidays and ending are all daily cases.*

    **Dropped:** After Completion (his words); Ends On Date and Ends After N (no live
    rule ends; Stop ends one by hand); Add Deadline (no live rule has one; a copy's day
    already puts it in Today); "the nth weekday" for a year (no live rule uses it).
25. **The Repeat button** sits in the card's bottom bar (↻), not in a "…" menu. *Why:
    the menu would hold only Repeat, and todo 12456 asks for no hidden features.*
26. **Card "…" menu items not built:** Duplicate, Convert to Project, Find in Text,
    Share. *Why: not daily use; Move is already in the bar. Duplicate and Convert to
    Project go to Release 3.*
27. **Model:** the template stays a row of `todos` with `repeat_rule is not null`, as
    today; its rule lives in a new table `recurrences`; each copy is an ordinary to-do
    with `repeat_of` = the template's id. App-made templates get `repeat_rule = '{}'`.
    *Why: every list function, the reminder loop and Claude's views already hide
    templates by that test, so none of them changes.*
28. **Making a to-do repeat turns it into the template** (as in Things); the first copy
    comes on the Next date, at once if that is today or earlier. *Why: otherwise the
    first day would have two copies.*
29. **Copies are made on their day** (within a minute of IST midnight) by a loop in the
    Go server. *Why: the same reasons as the reminder loop in release 1 (no pg_cron).*
30. **After downtime, one copy:** only the latest missed date gets a copy; older ones are
    skipped and logged. *Why: no flood of copies after the Pi was off.*
31. **Day 29–31 in a shorter month** falls on that month's last day. *Why: no month
    without its copy.*
32. **Upcoming shows one projected row per active repeat** at its next date (09).
    Paused repeats show in a "Paused" group at the end of Upcoming. *Why: like Things,
    and a paused repeat must stay findable to resume it.*
33. **Stop** puts the template in the Trash (hidden there, as templates are); the copies
    already made stay. **Edits** of a template (title, notes, checklist, area or project,
    rule, reminder) change future copies only. *Why: Things behaves so; no copy changes
    behind his back.*
34. **Reminders on repeats:** each copy gets `remind_at` = its day at the template's
    time (IST); the release 1 loop sends it. A template itself never notifies.
35. **Import of the 14 live templates** reads the Things export, not the text in
    `repeat_rule`: the export also holds the 7 reminder times and the next dates, which
    the database lacks. The raw plist stays in `repeat_rule`. The 3 open Things copies
    get `repeat_of`. *Why: the only source of the reminder times.*
36. **Import rules:** the next date is the first one on or after the import day, in the
    phase of Things' next date; no back-dated copies at go-live. The one "after
    completion" template (every 3 months) becomes "every 3 months on the 9th", the day
    of its Things next date (9 Feb 2027), which it keeps. A rule the import cannot map
    stops the import instead of guessing. *Why: no surprise copies, his due date kept,
    no silent loss.*

Scope

37. **Keyboard shortcuts go to Release 3.** *Why: Mac only, not in his feedback, and the
    build must fit about two days.*
38. **The Gruvbox Material palette** (a to-do in his Today list, 15) goes to Release 3.
    *Why: colours are hard-coded in about 25 components; a palette needs a token
    refactor of its own.*
39. **Not taken from the screenshots:** the project progress pie on Home (Release 3),
    the tag icon, Things' calendar picker for the deadline (release 1's grid works).
40. **The new to-do card stays title + notes** (release 1); When, checklist and deadline
    on it go to Release 3. *Why: the card now closes on save; the row's card has them.*
41. **The lifeos skill** learns the new parts: repeats are read through `v_repeats`
    (Claude does not write rules), positions are automatic, and "tomorrow 6pm" sets
    `start_on` and `remind_at` (the open question of release 1). The new zip goes to
    Gautam to upload.
42. **Go-live without Gautam:** dry run on a copy, backup, checks, migrate and import
    with `--live`, deploy, server-side checks. What only the iPhone can show (keyboard,
    long-press drag, badge) goes on a short morning checklist for him.

## Data model changes

Each migration has a Down, starts with `set local lock_timeout = '5s'`, and is tested
up and down on `postgres-test`. None rewrites an existing value.

### 00005_positions

- `todos.today_order double precision` (null = not ordered in Today).
- `areas.sort_order`, `projects.sort_order double precision`, filled with 1..n by name
  (projects: per area).
- Index `todos_sort_order_idx` on `todos(sort_order)`.
- Trigger `todos_new_on_top`, before insert on `todos`: when `sort_order` is null, it
  becomes `coalesce(min(sort_order), 0) - 1` over all to-dos. The function is
  `security definer` with an empty `search_path`: the Shortcut inserts as `anon`, which
  row security would leave blind to the other rows.
- `list_today` orders by `today_order nulls first, sort_order, created_at, id`.
- Grant `lifeos_admin` `update (sort_order)` on `areas` and `projects`.

### 00006_area_project_writes

- `areas.trashed`, `projects.trashed boolean not null default false`.
- Grant `lifeos_admin` `insert, update` on `areas` and `projects`, and `usage` on their
  sequences. Still no `delete` on any table but `checklist_items`.

### 00007_recurrences

```
public.recurrences (
  todo_id      bigint primary key references public.todos on delete cascade,  -- the template
  unit         text not null check (unit in ('day','week','month','year')),
  every        smallint not null check (every between 1 and 30),
  weekdays     smallint[],   -- 0 = Sunday … 6; week: 1–7 days; month with nth: 1 day
  month_day    smallint,     -- 1–31, or -1 = the last day (month, year)
  nth          smallint,     -- 1–4, or -1 = last (month only, with one weekday)
  month        smallint,     -- 1–12 (year only)
  anchor_on    date not null, -- an occurrence; the phase of "every N" counts from it
  next_on      date not null, -- the day of the next copy
  remind_time  time,          -- IST time of each copy's reminder
  paused       boolean not null default false,
  source       text not null default 'lifeos-admin',
  created_at, updated_at timestamptz not null default now()
)
```

- A check per unit keeps the shape valid (week: weekdays only; month: `month_day` or
  `nth` + one weekday; year: `month` + `month_day`; day: none of them).
- `todos.repeat_of bigint references public.todos on delete set null`.
- Row security on, policy `lifeos_admin_all`; all rights revoked from `anon` and
  `authenticated`; `lifeos_admin` gets `select, insert, update`; trigger `touch` and
  a change notification (`{table: 'recurrences', id: todo_id, op}`; the table has no
  `id`, so release 1's `notify_change` cannot serve it).
- View `public.v_repeats` (`security_invoker`): each template's id, title, area,
  project and rule; `select` for `postgres` (Claude), none for `anon`.

## Lists

Release 1's rules stay. Changes:

| List | Change |
|---|---|
| Today | order `today_order nulls first`, then `sort_order`, `created_at` |
| Upcoming | adds one projected row per active repeat at `next_on`, and a "Paused" group; grouped by decision 7 |
| Anytime, Someday | grouped in the app: unlinked first, then each area (Home's order) with its own to-dos, then its projects |
| Inbox, area, project | unchanged rules; new to-dos come first |

The new `List("upcoming")` merges `list_upcoming(d)` with the active templates (their
`start_on` and `remind_at` set to the next copy's). The `list_*` functions still never
return a template.

Action rules (Go `Apply` and TypeScript `applyAction`, one fixture):

| Action | Effect |
|---|---|
| any action that changes `start_on` | `today_order = null` |
| title, notes, move on a template | allowed (they shape future copies) |
| any other action on a template | refused (400): its rule has the date |

## API changes

JSON as in release 1; errors `{"error"}`; a new `409` for "not empty".

- `GET /api/sidebar`: areas and active projects in `sort_order`, without trashed ones;
  new `other_projects` (done or canceled, not trashed) so rows can name them.
- `Todo` gains `today_order`, `repeat_of`, and `repeat` (templates only):
  `{unit, every, weekdays, month_day, nth, month, next_on, remind_time, paused,
  next_dates: [3 dates]}`.
- `GET /api/lists/upcoming`: also the projected templates (see Lists).
- `GET /api/todos/{id}`: also a template.
- `POST /api/reorder` `{kind: todos|today|checklist|areas|projects, ids}` → 204. 1–1,000
  distinct ids that exist; checklist ids of one to-do.
- `POST /api/todos/bulk` `{ids, action}` → `{todos}`. 1–500 ids; all or nothing.
- `POST /api/areas` `{name}` → 201 `{area}`; `POST /api/areas/{id}/actions`
  `{type: rename, value} | {type: trash}` → `{area}`.
- `POST /api/projects` `{name, area_id|null}` → 201 `{project}`;
  `POST /api/projects/{id}/actions` `{type: rename, value} | {type: move, area_id|null}
  | {type: complete} | {type: trash}` → `{project}`. Trash of a non-empty one → 409.
- `PUT /api/todos/{id}/repeat` `{rule, next_on, remind_time|null}` → `{todo}`: makes a
  to-do repeat, or edits a template's rule.
- `POST /api/todos/{id}/repeat/actions` `{type: pause|resume|stop|next_copy}` → `{todo}`.

## Screens

Screenshots are in `.reference/things-ios/r2/`.

1. **Home** (13): Quick Find (keyboard on the first tap); the lists; areas and projects
   in their order, dragged by a long press; **+** opens New To-Do / New Project /
   New Area; the one-time badge row.
2. **Rows** (03, 04, 09, 14): the area or project line; ★ for Today outside Today; the
   deadline "⚑ 2d left", "⚑ today" or "⚑ 2d ago" (red from the day); dashed box for
   Someday; bell, notes and checklist icons; grey ↻ after a copy's title; blue ↻ before
   a projected repeat; a date badge in Upcoming's wider groups.
3. **Upcoming** (09–12): the groups of decision 7.
4. **Anytime, Someday** (04, 06): area and project headers (cube or circle, name, ›)
   that open their page.
5. **Card** (02, 05, 08, 24): deadline "⚑ Tue, 1 Dec · 2 days left"; dates of another
   year with the year; checklist items with a ≡ handle; the bar Move · Cancel · Trash ·
   ↻; for a template, the repeat line and its menu (25), and the bar Move only.
6. **When sheet:** stays open after a day (decision 4).
7. **Repeat sheet** (16–20): Every (wheel: 1–30 × unit), On (per unit), Next (the
   calendar), Reminder (the time wheel), ✕ and ✓. Sub-panels open inside the sheet with
   a back arrow, as in Things.
8. **Header "…"** (03): Select; on a project page also Rename, Move…, Complete Project,
   Delete Project; on an area page also Rename, Delete Area.
9. **Selection mode** (14): circles on the right, Done top right, the bulk bar.
10. **New Project / New Area sheets:** a name field with the keyboard up; New Project
    also lists No Area and the areas.

## Repeat engine

- Package `internal/repeats`, pure: `Rule`, `Validate`, `First(rule, anchor, from)` (the
  first occurrence on or after `from`, in the phase of `anchor`), `Dates(…, n)`. Phase:
  days, weeks (from the Sunday of the anchor's week), months or years between the
  anchor and the date are a multiple of `every`.
- Saving a rule snaps `next_on` to `First(rule, next, next)` and sets
  `anchor_on = next_on`. Resume moves a past `next_on` to the first date from today.
- The loop (every 60 s, and at start) takes due templates (`not paused`, template open
  and not trashed, `next_on <= today`) with `for update skip locked`. For each it makes
  one copy on the latest due date, sets `next_on` to the date after it, and logs one
  line. Copy: title, notes, area or project, `list = 'anytime'`, `start_on` = the day,
  `remind_at` = the day at `remind_time` IST, `repeat_of`, `source = 'lifeos-admin'`,
  and the checklist items (not done). The trigger puts it on top.
- Create Next Copy makes the copy for `next_on` now and moves `next_on` on.
- Completing a project also completes its templates (they are open rows of it), so the
  loop makes no more copies there.

### The 14 live templates

Live data (read-only, 2026-11-30): 17 rows have `repeat_rule`; 3 are trashed and stay as
they are. The 14 others: 6 weekly (1 every 2 weeks; 5 on Sunday, 1 on Saturday), 7
monthly (4 on the 1st, 1 on the 2nd, 1 on the first Sunday every 3 months, 1 "after
completion" every 3 months), 1 yearly (1 January). 7 have a reminder time. None has an
end, a count or a deadline.

`scripts/things_repeats.py` (stdlib: `sqlite3`, `plistlib`) reads a copy of the Things
export and prints JSON: per open template its uuid, the plist as a dict, the next date
and reminder time (Things' packed integers), the paused flag; and the open copies with
their template's uuid. `lifeos-admin import-repeats <json> [--live]` maps each rule in
Go (`fu` 16/256/8/4 = day/week/month/year, `fa` = every, `of` = `wd` weekday 0 = Sunday,
`dy` 0-based day or -1, `wdo` = nth, `mo` 0-based month; `tp` 1 = after completion,
decision 36), inserts the `recurrences` rows (`source = 'things'`, `on conflict do
nothing`, so a second run changes nothing), and links the copies. It has the live guard
of release 1 (`--live`, the `dryrun` schema check).

## Drag and drop

- Rows drag after a long press (touch) or a 5 px move (mouse); the row lifts, the others
  make room; the drop saves at once (optimistic) and goes back with a message if the
  server refuses.
- Rows and Home items get `-webkit-touch-callout: none` and no text selection, so the
  long press does not open iOS's menu.
- No drag while a card is open or in selection mode.

## Areas and projects

Create from Home's +; rename and the rest from the page's "…"; Move… on a project picks
an area or No Area; projects are dragged within their area on Home. Rules: decisions
12–16. Names are trimmed; a blank name is refused (400).

## The badge

`web/src/badge.ts`: when the sidebar loads, it calls `navigator.setAppBadge(today)` (or
`clearAppBadge` at 0) if the API exists and notification permission is granted. The
Home row asks for permission once, from a tap; it shows only in the Home Screen app
(Safari tabs have no Notification API on iOS) and while permission is "default".
Limits: decision 9.

## The keyboard on iOS

`web/src/keyboard.ts`: `primeKeyboard()` focuses a hidden 16 px text field that the app
renders once. Quick Find, New To-Do from Home, New Project and New Area call it in the
tap, then navigate or open their sheet; the target field calls `focus()` when it mounts.
The new to-do card's Enter saves, blurs and closes.

## Other writers

- iOS Shortcut: no change; its to-dos go on top of the Inbox through the trigger.
- Claude: the skill notes of decision 41.
- Grafana: no change (no column is dropped or renamed).

## Testing

- Go, on `postgres-test`: each migration up and down; the trigger (also as `anon`); the
  grants (no delete on the new tables; `anon` sees no recurrence; `postgres` reads
  `v_repeats`); reorder, bulk, areas and projects; the rule fixture
  `testdata/repeats.json` (week phase, month end, last weekday, leap day, the live
  shapes); the loop (IST midnight, catch-up, two loops at once make one copy, paused,
  resume, stop); the import (each live shape, refusal of an unknown rule, second run).
- TypeScript (Vitest): the action fixture (now with `today_order`), Upcoming groups,
  place and deadline texts, repeat summaries, bulk rollback, the badge.
- Playwright at the iPhone 15 viewport (`make e2e`): one spec per feature (quick add on
  top and closing, When stays open, rows, Upcoming groups, drag by mouse and by a long
  touch, select and bulk, areas and projects, repeats).
- Dry run: the three migrations and the import on a copy of live (`public` and
  `lifeos_admin`) in a throwaway container, with read-only checks before and after, and
  three Downs back to the copy's state.
- On the device only (Gautam's morning checklist): the keyboard, the long-press drag,
  the badge.

## Go-live

Same as release 1, without stopping for Gautam: tests and the dry run pass; back up
`public` and `lifeos_admin` and keep the release 1 binary; checks before; `migrate
--live`; `import-repeats --live`; checks after; install and restart; server-side checks.
Rollback: the release 1 binary first, then three `migrate down --live`. Data made in
release 2 (orders, trashed flags, rules) goes with the Down; the backup keeps it.

## Release 3 (not in this build)

- Keyboard shortcuts on the Mac.
- The Gruvbox Material dark hard palette, through colour tokens.
- Calendar events in Upcoming.
- A badge that updates while the app is closed (Web Push with `app_badge`).
- Duplicate, Convert to Project; Logbook of completed projects; project progress pie.
- When, checklist and deadline on the new to-do card.
- Drag a to-do onto an area or project in the Mac sidebar; Cmd-click selection.
- Repeat options dropped in decision 24, if he asks for them.
