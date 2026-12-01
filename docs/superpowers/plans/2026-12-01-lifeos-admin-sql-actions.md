# To-do writes as SQL functions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move Go `Apply` and `New` into Postgres functions that the Go API and Claude (Supabase MCP) both call.

**Architecture:** Migration 00015 adds 2 pure functions (`apply`, `new_todo`) and 2 writing functions (`todo_act`,
`todo_new`) in schema `lifeos_admin`. Go calls the writing functions and deletes its copy. The shared fixture
`testdata/actions.json` runs against SQL `apply` and TS `applyAction`. The lifeos skill writes to-dos only through the
functions.

**Tech Stack:** PostgreSQL 15 (Supabase) PL/pgSQL, goose, Go (pgx v5, sqlc), vitest/Playwright (unchanged web).

**Spec:** `docs/superpowers/specs/2026-12-01-lifeos-admin-sql-actions-design.md` (approved 1 Dec, keep the dot).

## Global Constraints

- No change in app behavior. Every existing fixture case passes against SQL `apply` unchanged.
- `apply(t public.todos, a jsonb, at timestamptz) returns public.todos` and `new_todo(title text, notes text, target jsonb,
  at timestamptz) returns public.todos`: no table reads, no writes, no `now()`; `at` is the only time input.
- `todo_act(id bigint, actions jsonb, at timestamptz default now()) returns setof public.todos`.
- `todo_new(title text, notes text default '', target jsonb default '{"kind":"inbox"}', actions jsonb default '[]',
  at timestamptz default now(), source text default 'lifeos-admin') returns setof public.todos`.
- `actions`: one JSON object or a non-empty array of them, applied in order.
- Bad action or target: SQLSTATE `22023` → Go `ErrInvalid` (400). Unknown id: SQLSTATE `P0002` → Go `ErrNotFound` (404).
- A repeat template takes only `title`, `notes`, `move`, `flags`.
- Keep the dot: after its actions, `todo_new` sets `seen_on` back to the `new_todo` value.
- Title trim set = Go `unicode.IsSpace` + U+FEFF, as an explicit character list, not `\s`.
- IST is `Asia/Kolkata`. Never commit `deploy/.env`, `web/dist`, `internal/store`, `.reference/`, `e2e/.token`.
  Live DB only at deploy, after a `pg_dump`. Never type the live DB URL on a command line.

## Review Focus

1. Title trim parity: U+0085, U+3000, U+FEFF trimmed; an inner space kept. → fixture cases in Task 1.
2. `when` on a to-do with a reminder moves the reminder to the new day at the same IST time (R25), across UTC midnight
   (reminder 04:00 IST = 22:30 UTC the day before). → fixture case in Task 1.
3. A template takes `flags` but not `when`; Bulk still treats a template as not found. → Task 1 and Task 2 tests.
4. A bad action returns 400 and an unknown id 404 through the HTTP API, not 500. → Task 2 web test.
5. Claude's flow: `todo_new` with `when` date + `remind` gives `seen_on` null, `source` `'agent'`, `remind_at` 02:30 UTC
   on that day. → Task 1 test.

---

### Task 1: Migration 00015

**Files:**
- Create: `migrations/00015_todo_functions.sql`
- Create: `internal/todos/sqlrules_test.go`
- Modify: `testdata/actions.json` (new trim and R25 cases)

**Interfaces:**
- Produces: the 4 functions and grants above. Down drops the 4 functions.

- [ ] **Step 1: Find the MCP role.** Run `select current_user` through `mcp__claude_ai_Supabase__execute_sql`. Grant
  `execute` on the 4 functions to that role and to the app role used by migration 00004 grants.
- [ ] **Step 2: Fixture cases.** Add to `testdata/actions.json`: title `"\u0085　 Buy  milk ﻿"` → `"Buy  milk"`;
  `when` date on a to-do with `remind_at` `2026-11-29T22:30:00Z` (04:00 IST on 30 Nov) to `2026-12-05` →
  `remind_at` `2026-12-04T22:30:00Z`. Run `npm --prefix web test -- --run actions` → PASS (TS twin already right) or
  fix the case.
- [ ] **Step 3: Failing SQL tests** in `sqlrules_test.go` (uses `testdb.New`):
  - `TestApplyFixtureSQL`: each fixture case through
    `select to_jsonb(lifeos_admin.apply(jsonb_populate_record(null::public.todos, $1), $2, $3))`, unmarshal into `Todo`,
    compare with `sameTodo`; error cases expect SQLSTATE `22023`.
  - `TestNewTodoSQL`: the `TestNewTargets` table through `new_todo`, plus its 3 error cases → `22023`.
  - `TestTodoAct`: array of 2 actions applied in order; `[]` → `22023`; unknown id → `P0002`; template + `flags` OK,
    template + `when` → `22023`; the returned row equals the stored row.
  - `TestTodoNew`: `todo_new('Buy eggs', '', '{"kind":"anytime"}', '[{"type":"when","kind":"date","date":"2026-12-02"},
    {"type":"remind","time":"08:00"}]', '2026-12-01T03:00:00Z', 'agent')` → `start_on` 2026-12-02, `remind_at`
    `2026-12-02T02:30:00Z`, `list` anytime, `seen_on` null, `source` agent. Target today → `seen_on` today.
    Default `source` → `lifeos-admin`. A past `at` with `complete` → `done_at` = `at`.
  Run `make test PKG=./internal/todos/ ARGS='-run SQL\|TodoAct\|TodoNew'` → FAIL (functions missing).
- [ ] **Step 4: Write the migration.** `apply` follows `rules.go` case for case, including the `today_order` reset and
  the `seen_on` rule after the switch, and recomputes `quadrant`.
- [ ] **Step 5:** same command → PASS. `make test` → PASS (Go `Apply` still exists and still passes).
- [ ] **Step 6: Commit** `feat(db): to-do write functions apply, new_todo, todo_act, todo_new`.

### Task 2: Go calls the functions

**Files:**
- Modify: `internal/todos/service.go` (`Create`, `act`, `mapErr`), `internal/todos/rules.go` (delete `Apply`, `New`,
  `dateArg`, `sameDate`, `quadrantOf` if unused), `internal/todos/rules_test.go` (delete `TestApplyFixture`,
  `TestNewTargets`; keep the rest), `queries/todos.sql` (delete `InsertTodo` and `UpdateTodo` if unused).
- Test: `internal/web/api_test.go`.

**Interfaces:**
- Consumes: Task 1 functions.
- Produces: `Service.Create` and `Service.act` with unchanged signatures.

- [ ] **Step 1: Guard test** `TestActErrors`: POST a bad action (`{"type":"when","kind":"x"}`) → 400; act on id
  999999 → 404; act `when` on a template → 400; bulk with a template id → 404. Run it on the current code → PASS (it
  pins today's behavior, so the switch in Step 2 cannot change it).
- [ ] **Step 2:** `act` runs `select id from lifeos_admin.todo_act($1, $2, $3)` with `s.now()` (the template check
  moves into SQL; `Act` keeps its template query for `fillRepeats`). `Create` runs `todo_new($1, $2, $3, '[]', $4)`.
  `mapErr`: `22023` → `invalid(pg.Message)`, `P0002` → `ErrNotFound`. Delete the dead Go code; `make generate`.
- [ ] **Step 3:** `make test` → PASS. Run the e2e script (`scratchpad/e2erun.sh`) → all pass.
- [ ] **Step 4: Commit** `refactor(todos): the API writes to-dos through the SQL functions`.

### Task 3: lifeos skill

**Files:** `~/digital-data-for-lifeos/migration/skills/lifeos/SKILL.md`, `~/digital-data-for-lifeos/migration/TAXONOMY.md`.

- [ ] **Step 1:** to-do write rows of the SKILL.md table and the R3 steps call `todo_new(..., source => 'agent')` or
  `todo_act(...)` with the action JSON (list each action type and its keys once). Remove the to-do rule prose that the
  functions now own (`due_handled`, list choice by actions, `+05:30` handling). Add the `at` rule from the spec. Direct
  `insert`/`update` on `todos` becomes a "never". Reads, checklist items and other tables unchanged.
- [ ] **Step 2:** TAXONOMY lists the 4 functions. Rebuild the zip from `migration/skills`:
  `zip -r -X <scratchpad>/lifeos-skill.zip lifeos`; check it contains `todo_new`.
- [ ] **Step 3: Commit** in the skill repo `docs(skill): write to-dos through the SQL functions`. No push without
  Gautam's ask.

### Task 4: Deploy

- [ ] `make test` → PASS. Stop the app. `pg_dump` to `~/backups/lifeos-before-sql-actions-2026-12-01.dump`. Copy the
  binary to `~/backups/lifeos-admin-new-todo-dot`. `make build`. Migrate `--live` (subshell env). `make install`. Start.
- [ ] Smoke: local 403, public 302, hook 404, no journal errors.
- [ ] Live check in a rolled-back transaction: `begin; select title, start_on, remind_at, seen_on, source from
  lifeos_admin.todo_new('sql check', '', '{"kind":"anytime"}', '[{"type":"when","kind":"date","date":"<tomorrow>"}]',
  now(), 'agent'); rollback;`.
- [ ] Through the MCP, `select` one function call inside `begin … rollback` to prove the grant.
- [ ] Fast-forward `main`. No push without Gautam's ask. Gautam uploads the new skill zip.
