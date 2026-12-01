# To-do writes as SQL functions — design

Asked by Gautam, 1 Dec 2026: "spec option 1". Status: **draft, waiting for Gautam's approval.**

## Intent

The rules for changing a to-do live in 3 copies today:

1. Go `Apply` and `New` (`internal/todos/rules.go`), used by the app's API.
2. TypeScript `applyAction` (`web/src/actions.ts`), used for the instant UI. The shared fixture `testdata/actions.json`
   keeps copies 1 and 2 equal.
3. Prose in the lifeos skill (`~/.claude/skills/lifeos/SKILL.md`), which Claude follows when it writes SQL by hand. No
   test checks it, and it has drifted already: it does not know `seen_on`.

Goal: copy 1 moves into Postgres functions. The Go API and Claude (through the Supabase MCP) call the same functions.
Copy 3 goes away. Copy 2 stays (the browser needs it) and the fixture now checks it against SQL.

## Goals

- One server-side copy of the to-do write rules, with tests.
- Claude writes to-dos only through these functions; the skill stops carrying rule prose for to-dos.
- No change in what the app does. The fixture passes unchanged (except the `seen_on` call below).

## Non-goals

- Repeats (`repeat.go`), reminders sending, checklist items, areas, projects, reorder, backfill: stay in Go.
- Reads: Claude keeps using the `v_*` views.
- The TS twin stays.

## Anti-goals

- A slower app. Each action is one function call in the same transaction as today.
- Claude able to break a repeat template or set generated or app-owned columns.

## Approaches

- **Chosen: SQL functions, Go and Claude both call them** (option 1).
- Triggers on `todos` for stored-value rules only: cheaper, but what an action means ("When = Someday") stays in prose.
  Rejected as the whole answer.
- Claude calls the Go API through an Access service token: a second auth path and more moving parts. Rejected.

## Design

Migration 00015 adds, in schema `lifeos_admin`:

1. **`apply(t public.todos, a jsonb, at timestamptz) returns public.todos`** — pure: no reads, no writes, no clock
   (`at` is the only time input). It is `Apply` in PL/pgSQL, case for case, with the same action JSON as the API
   (`type`, `kind`, `date`, `time`, `to`, `id`, `value`, `urgent`, `important`). A bad action raises SQLSTATE `22023`
   with a message; Go maps `22023` to `ErrInvalid` (HTTP 400).
2. **`new_todo(title text, notes text, target jsonb, at timestamptz) returns public.todos`** — pure: `New` in PL/pgSQL.
3. **`todo_act(id bigint, actions jsonb, at timestamptz default now()) returns setof public.todos`** — locks the row,
   refuses a repeat template except title, notes, move and flags (the rule now in `Service.Act`), applies one action or
   an array of actions in order, updates the row, returns the stored row.
4. **`todo_new(title text, notes text default '', target jsonb default '{"kind":"inbox"}', actions jsonb default '[]',
   at timestamptz default now(), source text default 'lifeos-admin') returns setof public.todos`** — inserts `new_todo(...)`
   with `source`, then applies `actions` in order, in one statement for Claude ("call him tomorrow 6pm, by Friday, in
   Health" = one call). The app passes no `source` (default `'lifeos-admin'`, the value its rows have now); Claude passes `'agent'`, as the skill does today. The column default `'shortcut'` stays for the iOS Shortcut.

Go:

- `Service.act` calls `todo_act` (one action), `Service.Create` calls `todo_new` (no actions). Both then read the row
  with `todoSelect`, as now. `Bulk` uses `Service.act`, so it follows.
- `Apply` and `New` are deleted from `rules.go`. `cleanTitle` stays (checklist items use it).
- `TestApplyFixture` runs each case through `select (lifeos_admin.apply(jsonb_populate_record(null::public.todos,
  $before), $action, $now)).*` against the test database. No seeding: `apply` is pure.
- `TestNewTargets` runs against `new_todo` the same way.

Title clean-up in SQL trims the same characters as Go's `unicode.IsSpace` plus U+FEFF, written as an explicit list,
not `\s` (its meaning depends on the locale). A fixture case pins U+0085 and U+3000.

Rights: `execute` on the 4 functions for the app's role and for the role the Supabase MCP connects as (the builder
checks it with `select current_user` through the MCP before writing the grant).

Skill: the to-do rows of the SKILL.md table say "call `lifeos_admin.todo_new(...)`" or "`todo_act(...)`" with the
action JSON, and the rule prose for to-do writes (R3 steps for dates, list, `due_handled`) goes. Reads stay on views.
Direct `insert` or `update` on `todos` becomes a "never". The skill explains `at`: it is the time the action happens, so "I finished X yesterday" is
`todo_act(id, '{"type":"complete"}', '<yesterday> 12:00+05:30')` (the event time when he names one), which sets
`done_at` to that time. `at` also sets "today" for that call, so Claude passes a past `at` only with `complete` or
`cancel`, never in the same call as `when`, `remind`, `seen` or a deadline change. TAXONOMY lists the 4 functions. The zip is rebuilt.

## Open question for Gautam

**`seen_on` for to-dos that Claude makes.** Today the skill inserts rows with `seen_on` null, so a to-do that Claude
adds for tomorrow gets the yellow dot tomorrow (the new-to-dos spec says so). With `todo_new` plus a `when` action, the
"changed When marks it seen" rule would set `seen_on` = today, so **no dot** tomorrow.

- **Keep the dot (my pick):** `todo_new` puts `seen_on` back to what `new_todo` gave (today only for target today)
  after its actions. Claude's to-dos keep the dot on their day, as now. The app's "+" is unchanged.
- No dot: treat Claude's to-dos like ones you schedule yourself in the app.

## Builder's calls

- `todo_act` with an empty array is an error, like `flags` with no keys.
- Errors from `todo_act` on a missing id: SQLSTATE `P0002` (no_data_found) → Go `ErrNotFound`.
- Down migration drops the 4 functions; the old Go binary (backed up at deploy) still works with the schema.

## Deploy

`make test`; stop app; `pg_dump`; back up binary; migrate `--live`; install; start; smoke; then one read-only
`select` of `apply` on a live row with `begin; ... rollback;`. Then the skill change (commit in the skill repo; push only
when Gautam asks).

## Size

About 1 day of build: half for `apply` in PL/pgSQL until the fixture passes, the rest for Go wiring, the skill and deploy.
