# Eisenhower matrix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Two explicit flags (urgent, important) on to-dos, a generated quadrant, row markers, card pills, a Matrix screen, four quadrant lists, a Sort screen, Grafana panels and skill support.

**Architecture:** Migration 00011 adds `urgent`, `important` and a stored generated `quadrant`, plus list functions. The Go `flags` action (twin in `actions.ts`) sets the flags; list names `do_first|schedule|delegate|delete|sort` reuse `/api/lists/{name}`; `/api/matrix` returns tile counts. The web adds `quadrants.ts`, a `FlagControl`, and three screens.

**Tech Stack:** Go (chi, pgx v5, sqlc, goose), React 19 + TS + Vite + Tailwind v4 + TanStack Query, vitest, lucide-react.

**Spec:** `docs/superpowers/specs/2026-12-01-lifeos-admin-eisenhower-design.md` (approved, 8cdf50d).

## Global Constraints

- Quadrant values: `do_first`, `schedule`, `delegate`, `delete`; null = Unsorted. `quadrant` is read-only (generated).
- Not set never means "Not". Half-sorted (one flag set) = Unsorted.
- Inbox rule: when both flags are set after a `flags` action and `list = 'inbox'`, set `list = 'anytime'`. Never move back.
- The `flags` action never changes When, deadline, reminder, area, project. It is refused on a trashed to-do.
- Sort set: open, not trashed, `repeat_rule is null`, list in (inbox, anytime), quadrant is null. Order: half-sorted first, then inbox, then rest; each oldest first (`created_at`, `id`).
- Tile/list set: open, not trashed, `repeat_rule is null`, any list.
- Identity: Do First `CircleAlert` red; Schedule `CalendarClock` yellow; Delegate `Forward` aqua; Delete `Ban` grey1. Literal map, no hex outside `styles.css`.
- Card: pill "Urgent" if urgent true, pill "Important" if important true; nothing else. `Grid2x2` button when no pill.
- Repeat copies copy both flags from the template.
- Never commit `deploy/.env`, `web/dist`, `internal/store`, `.reference/`, `e2e/.token`. Live DB only at deploy, backup first.
- Tap targets ≥ 44 px.

## Review Focus

1. Half-sorted to-do (urgent=true, important=null): no marker, no tile count, first in Sort, stays in Inbox. → tests in Tasks 1, 2, 3.
2. `{type:'flags', urgent:null}` clears; `{type:'flags'}` with no key is 400; absent key keeps the flag. → Task 2 (Go and TS).
3. Bulk with only Important touched keeps each to-do's own Urgent. → Task 2 bulk test.
4. A Someday unsorted to-do: not in Sort, not in the Unsorted count; a sorted Someday to-do counts in its tile. → Task 3.
5. Done/canceled to-do keeps flags and does not count in tiles. → Task 3.

---

### Task 1: Migration 00011

**Files:** Create `migrations/00011_eisenhower.sql`; Test `migrations/eisenhower_test.go` (same package/pattern as `icons_test.go`).

**Produces:** columns `todos.urgent boolean`, `todos.important boolean`, `todos.quadrant text` (generated, stored, CASE from the spec, every branch tests both flags); functions
`lifeos_admin.list_quadrant(q text) returns setof public.todos` (tile set, `quadrant = q`, Anytime order: `coalesce(t.area_id, p.area_id) nulls first, t.project_id nulls first, t.sort_order, t.id`) and
`lifeos_admin.list_sort() returns setof public.todos` (Sort set and order). Down drops both functions and the 3 columns.

- [ ] Step 1: test `TestQuadrantGenerated` inserts 9 rows (urgent, important each in true/false/null) and asserts quadrant: (t,t) do_first, (f,t) schedule, (t,f) delegate, (f,f) delete, all 5 others null.
- [ ] Step 2: test `TestListSort` asserts order [half-sorted anytime old, half-sorted inbox new, inbox unsorted, anytime unsorted old, anytime unsorted new] and absence of: someday unsorted, sorted inbox, done, trashed, template.
- [ ] Step 3: test `TestListQuadrant` asserts `list_quadrant('schedule')` includes an open Someday schedule to-do and excludes a done one.
- [ ] Step 4: write the migration; run `go test ./migrations/` → PASS; also the Down/Up round trip test that exists passes.
- [ ] Step 5: commit `feat(db): urgent and important flags with a generated quadrant`.

### Task 2: Go flags action

**Files:** `internal/todos/model.go`, `rules.go`, `service.go` (todoRow, todoSelect), `queries/todos.sql` (UpdateTodo sets `urgent`, `important`), `repeat.go:133` (copy `t.urgent, t.important`), tests `rules_test.go`, `bulk_test.go`, `repeat_test.go`.

**Produces:** `Todo.Urgent *bool json:"urgent"`, `Todo.Important *bool json:"important"`, `Todo.Quadrant *string json:"quadrant"`; `Action.Urgent, Action.Important json.RawMessage` (`omitempty`): absent = keep, `null` = clear, `true/false` = set, anything else invalid.

- [ ] Step 1: rules tests: set urgent only (important stays nil); clear with null; no key → error; `"yes"` → error; inbox + both set → list anytime; inbox + one set → inbox; anytime + clear → anytime; When/deadline/remind fields unchanged; quadrant recomputed in Apply (helper `quadrantOf(u, i *bool) *string`, same table) so the response is right before reload.
- [ ] Step 2: bulk test: two to-dos (urgent true / urgent false), bulk `{flags, important:true}` → each keeps its urgent.
- [ ] Step 3: repeat test: template urgent=true important=false → copy has the same.
- [ ] Step 4: implement; `make generate`; trashed refusal follows the existing edit rule; `go test ./internal/...` → PASS.
- [ ] Step 5: commit `feat(todos): flags action for urgent and important`.

### Task 3: Go lists and matrix endpoint

**Files:** `service.go` List switch, `queries/sidebar.sql`, `internal/web/api.go`, tests `service_test.go`, web api test.

**Produces:** `List(ctx, "do_first"|"schedule"|"delegate"|"delete")` → `list_quadrant($1)`; `List(ctx, "sort")` → `list_sort()`; `Sidebar.Unsorted int json:"unsorted"` (`CountSort`: count of `list_sort()`); `GET /api/matrix` → `Matrix{Tiles map[string]Tile json:"tiles"; Unsorted int json:"unsorted"}`, `Tile{Count int json:"count"; Oldest *string json:"oldest"}` (`Oldest` = min `created_at` RFC 3339, null when 0); all four keys always present.

- [ ] Step 1: service tests for the Review Focus items 1, 4, 5 through `List` and `Matrix`.
- [ ] Step 2: implement; `make test` Go part → PASS.
- [ ] Step 3: commit `feat(api): quadrant lists, sort list and matrix counts`.

### Task 4: Web model, twin and marker

**Files:** `web/src/types.ts`, `actions.ts` (+test), create `web/src/quadrants.ts` (+test), `components/TodoRow.tsx`.

**Produces:** `type Quadrant = 'do_first'|'schedule'|'delegate'|'delete'`; `Todo.urgent?: boolean|null`, `important?`, `quadrant?: Quadrant|null`; Action `{ type:'flags'; urgent?: boolean|null; important?: boolean|null }`; `QUADRANTS: Record<Quadrant,{name,icon,color}>` (color = literal CSS var string), `quadrantOf(u,i)`, `QuadrantIcon({q,size})`; `TodoRow` prop `hideQuadrant?`.

- [ ] Step 1: actions tests mirror Task 2 Step 1 cases (twin parity).
- [ ] Step 2: TodoRow test: marker `aria` text "Do First: " for do_first; none for half-sorted; hidden with `hideQuadrant`; grey0 when done.
- [ ] Step 3: implement; marker after the Today star, before the title, 13 px; `npm --prefix web test` → PASS.
- [ ] Step 4: commit `feat(ui): quadrant marker on to-do rows`.

### Task 5: Flag control, card pills, bulk

**Files:** create `components/FlagControl.tsx`, `components/FlagsSheet.tsx`; modify `TodoCard.tsx`, `BulkBar.tsx`, `styles.css` (`--color-bg-visual-green`).

**Produces:** `FlagControl({urgent, important, onChange(patch:{urgent?:boolean|null; important?:boolean|null}), clearable})` with buttons "Urgent"/"Not urgent", "Important"/"Not important" and the result line ("→ Schedule" or "Unsorted"); `FlagsSheet({todo|null, open, onClose, onPick(action)})`.

- [ ] Step 1: FlagControl test: tap Not urgent → `onChange({urgent:false})`; tap chosen with clearable → `{urgent:null}`; without clearable → no call; result line text.
- [ ] Step 2: TodoCard test: pills exactly per spec (none for false/null); `Grid2x2` "Urgent / Important" button only when no pill; pill opens sheet.
- [ ] Step 3: BulkBar "Urgent / Important…" opens sheet with nothing chosen; only touched flags are sent.
- [ ] Step 4: implement; tests PASS; commit `feat(ui): urgent and important pills and sheet`.

### Task 6: Matrix, quadrant lists, Sort

**Files:** create `screens/Matrix.tsx`, `screens/QuadrantList.tsx`, `screens/Sort.tsx` (+tests); modify `App.tsx` routes, `Home.tsx` (Matrix row below Someday, count `sidebar.unsorted`), `queries.ts` (`matrixQuery()`).

- [ ] Step 1: Matrix test: 4 tiles in order DF, S / DG, D with counts and "oldest N d" (hidden at 0); "Unsorted N" + Sort link hidden at 0.
- [ ] Step 2: QuadrantList test: groups by place (`groupByPlace`), `hideQuadrant`, no drag.
- [ ] Step 3: Sort test: shows first of `listQuery('sort')`; setting second flag sends one `flags` action with both values and advances; Skip advances without a call; a chosen button does nothing; counter "1 sorted · N left"; empty → "All sorted".
- [ ] Step 4: implement; routes `/matrix`, `/matrix/sort`, `/matrix/:quadrant` (unknown → redirect `/matrix`); tests PASS; commit `feat(ui): matrix, quadrant lists and sort screens`.

### Task 7: Grafana

**Files:** `~/pi-infra/dashboards/supabase-data.json` (pi-infra repo).

- [ ] Step 1: add row "Eisenhower" with 3 panels per spec (pie; stacked weekly bars, IST weeks, 12 weeks; median age bars), overrides colouring by name with Gruvbox hexes (dashboard JSON is outside the web palette test).
- [ ] Step 2: validate JSON (`python3 -m json.tool`); run each SQL read-only against live; reload Grafana provisioning; commit in pi-infra `feat(grafana): eisenhower panels`.

### Task 8: lifeos skill

**Files:** skill repo `SKILL.md`, `TAXONOMY.md`.

- [ ] Step 1: add flags rules per spec; TAXONOMY lists the 3 columns (and drop the stale `areas.emoji` line); rebuild zip; commit `docs(skill): urgent and important flags`.

### Task 9: Deploy

- [ ] `make test` all green; stop app; `pg_dump` to `~/backups/lifeos-before-eisenhower-2026-12-01.dump`; copy binary to `~/backups/lifeos-admin-release3b-icons`; migrate `--live` (subshell env); `make install`; start; smoke: local 403, public 302, hook-snooze 404; read-only check: 3 columns exist, all flags null, open count unchanged; fast-forward main.
