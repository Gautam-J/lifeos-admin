# Today new-to-dos marker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** A yellow dot on to-dos new in Today, a "You have N new to-dos · OK" bar, cleared by OK or by opening the card.

**Architecture:** Migration 00014 adds `todos.seen_on date`. Twin `seen` action plus a rule in `Apply`/`applyAction`: a
changed `start_on` or `due_on` sets `seen_on` to today. `isNew(todo, today)` in `web/src/dates.ts` drives the dot, the bar
and the open hook.

**Spec:** `docs/superpowers/specs/2026-12-01-lifeos-admin-today-new-design.md`

## Global Constraints

- New on day d: in Today, (`start_on = d` or (`due_on = d` and `due_handled` distinct from `due_on`)), `seen_on` null or < d.
- `seen` sets `seen_on = Today(now)`. A changed `start_on` or `due_on` sets `seen_on = Today(now)`. `New` with target today sets it.
- Dot in Today only. OK = one bulk `seen` for the new rows. Card open = `seen` when new.
- Never commit `deploy/.env`, `web/dist`, `internal/store`, `.reference/`, `e2e/.token`. Backup before live migrate.

## Review Focus

1. A to-do scheduled yesterday for today: new today. → fixture + isNew test.
2. A leftover (start_on yesterday, never seen): not new. → isNew test.
3. A to-do set to Today today: not new. → fixture.
4. Deadline due today pulls it in: new; seen: not new. → isNew test.
5. Repeat copy made today for today: new (seen_on null). → repeat insert leaves seen_on null (no change needed).

### Task 1: Migration 00014 + Go

**Files:** `migrations/00014_seen_on.sql`; `internal/todos/model.go` (`SeenOn *string json:"seen_on"`), `rules.go`
(`seen` case; start/due change rule; `New` today), `service.go` (todoRow, todoSelect, UpdateTodo param), `queries/todos.sql`,
`testdata/actions.json` (new cases; existing cases whose start_on or due_on change get `after.seen_on`).

- [ ] Fixture cases: `seen` sets seen_on; `when today` sets seen_on; deadline change sets it; title does not.
- [ ] Run Go fixture test → FAIL; implement; `make generate`; `go test ./internal/... ./migrations/` → PASS.
- [ ] Commit `feat(todos): seen_on and the seen action`.

### Task 2: Web

**Files:** `types.ts`, `actions.ts`, `dates.ts` (`isNew`), `components/TodoRow.tsx` (dot on /today; open sends seen),
`components/NewBar.tsx`, `screens/ListScreen.tsx` (bar on today), `styles.css` (`--color-bg-visual-yellow: #473c29`).

- [ ] Tests: twin fixture passes; `isNew` cases from Review Focus; NewBar shows count, hides at 0, OK calls bulk seen with
  the new ids; TodoRow dot only on /today; opening a new row sends `seen`.
- [ ] Implement; `npm --prefix web test` → PASS. Commit `feat(ui): new to-dos dot and bar in Today`.

### Task 3: Deploy

- [ ] `make test`; stop app; `pg_dump` to `~/backups/lifeos-before-today-new-2026-12-01.dump`; copy binary to
  `~/backups/lifeos-admin-eisenhower-rev3`; `make build`; migrate `--live`; `make install`; start; smoke (local 403,
  public 302, hook 404); read-only check that `seen_on` exists; fast-forward main (no push without Gautam's ask).
