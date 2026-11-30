# lifeos-admin Release 2 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Gautam's release 1 feedback fixed, the lists as in his Things screenshots, and the features he still misses from Things: drag and drop, multi-select with bulk actions, areas and projects that he can create and delete, and repeating to-dos (the 14 live Things templates included). Built and deployed without him.

**Architecture:** Unchanged from release 1: one Go binary behind Cloudflare Access serves the React app and the JSON API, talks to Supabase Postgres as `lifeos_admin`, forwards `NOTIFY` as SSE, and runs background loops (reminders, and now repeat copies). Positions and the repeat rules are new columns and a new table; the list functions stay the single definition of the lists.

**Tech Stack:** as release 1 (Go 1.27, chi v5, pgx v5, sqlc 1.31.1, goose v3; React 19, TypeScript, Vite, Tailwind v4, TanStack Query v5, React Router, vaul, lucide-react, Vitest; Playwright). New: `@dnd-kit/core@6.3.1`, `@dnd-kit/sortable@10.0.0`, `@dnd-kit/utilities@3.2.2` (exact versions). Python 3 stdlib (`sqlite3`, `plistlib`) for one export script.

**Spec:** `docs/superpowers/specs/2026-11-30-lifeos-admin-release-2-design.md`. Read it before any task, with its "Decisions" section; a task that says "decision N" means that list. Release 1 spec and plan still hold where this plan is silent. Screenshots: `.reference/things-ios/r2/NN-*.png` and `INDEX.md` (git-ignored; personal data, never commit).

**Effort:** 27 tasks, about 2 days of agent work (Tasks 1–9 about 4 h, 10–14 about 4 h, 15–19 about 5 h, 20–24 about 6 h, 25–27 about 3 h).

## Global Constraints

- Everything in release 1's Global Constraints still holds: `127.0.0.1:8600`, the Access check on every request, the env names, IST dates (`Asia/Kolkata`, dates as `"YYYY-MM-DD"`, instants RFC 3339 UTC), no service worker, nothing secret in the browser, conventional commits with one concern each and the session's attribution lines, never commit `.reference/`, `deploy/.env`, `web/dist/`, `internal/store/`, Things data or dry-run files.
- Branch: `feat/release-2`, made by the controller from `feat/release-1` (which holds the release 1 go-live and this plan). Work in the main checkout (release 1 ruling: `deploy/.env` and the unit use `~/lifeos-admin`).
- The live database is only read until Task 27. Tests use `postgres-test` (port 5433); the dry run uses the throwaway container.
- Role `lifeos_admin` gets no `DELETE` on `todos`, `areas`, `projects` or `recurrences`. No route deletes a to-do, an area, a project or a rule.
- A repeat template is a to-do with `repeat_rule is not null`. The `list_*` functions never return one. Only Upcoming's projections and its Paused group show templates, through the repeat query of Task 22.
- Each migration: goose Up and Down, `set local lock_timeout = '5s'` first, version-proof tests with `migrations.UpTo` / `migrations.DownTo` (as release 1 Tasks 4–6).
- `migrate` and the new `import-repeats` refuse the live database unless given `--live` (release 1's two layers: the port check and the `dryrun` schema check).
- Each UI task adds or updates a Playwright spec at the iPhone 15 viewport and ends with `make test` and `make e2e` passing. Optimistic changes roll back with a toast when the server refuses (release 1 pattern, `useAct`).
- What only an iPhone can show (the keyboard, the long-press drag, the badge) is written on the morning checklist of Task 27, not claimed as tested.

## Review Focus

1. **New to-dos on top, from every writer.** The trigger must work for the Shortcut (`anon`, blind under row security) and for Claude (`postgres`). → `TestShortcutInsertGoesOnTop` in Task 10, `TestCreateGoesOnTop` in Task 11.
2. **Repeat dates.** IST midnight, month ends, "every 2 weeks" phase, the last weekday, a leap day. → `testdata/repeats.json` (Task 21), `TestCopyAtISTMidnight` (Task 22).
3. **One copy per day.** Two loops at the same time, or a restart, must not make two copies. → `TestConcurrentTicksCopyOnce` (Task 22).
4. **The import loses nothing and guesses nothing.** The 7 reminder times arrive, the raw plists stay, an unknown rule stops the import, a second run changes nothing. → `TestFromThings`, `TestImportRepeats`, `TestImportSecondRunChangesNothing` (Task 23), dry-run checks (Task 26).
5. **All or nothing.** A bulk action or a reorder with one bad id changes no row, and the screen goes back. → `TestBulkAllOrNothing` (Task 15), `TestReorderUnknownIDChangesNothing` (Task 12), `useActMany.test.ts` (Task 16).
6. **Grants stay tight.** No delete on the new or newly writable tables; `anon` sees no rule; `postgres` reads `v_repeats`. → Tasks 10, 17, 20.

---

## Part A — quick fixes from the feedback (web only, except Task 5's sidebar field)

### Task 1: The keyboard opens on Quick Find and on New To-Do from Home

Feedback items 2 and 3; decision 10.

**Files:**
- Create: `web/src/keyboard.ts`, `web/src/keyboard.test.ts`, `e2e/keyboard.spec.ts`
- Modify: `web/src/App.tsx` (render the proxy once), `web/src/screens/Home.tsx` (Quick Find and + call `primeKeyboard()` in their click), `web/src/screens/Search.tsx` and `web/src/components/NewTodoCard.tsx` (focus their field in a mount effect)

**Interfaces:**
- Produces: `KeyboardProxy()` — `<input id="keyboard-proxy" aria-hidden="true" tabIndex={-1}>`, `position: fixed; top: 0; left: 0; width: 1px; height: 1px; opacity: 0; font-size: 16px` (16 px: iOS zooms on smaller fields); `primeKeyboard(): void` — focuses the proxy if it exists, else does nothing; `useFocusOnMount(ref: RefObject<HTMLElement | null>)`.

- [ ] **Step 1: Write the failing tests**
  - `keyboard.test.ts`: `primeKeyboard focuses the proxy` (render `KeyboardProxy`, call, `document.activeElement.id === 'keyboard-proxy'`); `primeKeyboard without a proxy does not throw`.
  - `e2e/keyboard.spec.ts`: `Quick Find focuses the search field` (Home → tap Quick Find → `expect(page.getByRole('searchbox', { name: 'Quick Find' })).toBeFocused()`); `Home + focuses the new to-do title` (Home → tap + → the textarea "Title" is focused). Task 19 changes the second test for the + menu.
- [ ] **Step 2: Run** `npm --prefix web run test -- --run` and `make e2e` → FAIL.
- [ ] **Step 3: Implement.** The click handlers call `primeKeyboard()` first, then navigate. Keep `autoFocus` on the fields as well.
- [ ] **Step 4: Run** `make test` and `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "fix(web): keep the iOS keyboard up when Quick Find or New To-Do opens a new screen"`

### Task 2: The new to-do card closes when it saves

Feedback item 4; decision 3.

**Files:**
- Modify: `web/src/components/NewTodoCard.tsx`, `web/src/components/NewTodoCard.test.tsx`, `e2e/daily.spec.ts` (the quick-add test types one to-do per +)

- [ ] **Step 1: Write the failing tests**
  - `NewTodoCard.test.tsx`: `Enter saves and closes` (type "milk", Enter → the mocked `createTodo` called once with "milk", `onDone` called once); `Enter on a blank title keeps the card` (`onDone` not called, no request); `Enter in notes adds a line` (the notes value holds `\n`, no save).
  - `e2e/daily.spec.ts` `quick add to Inbox and Today`: after Enter, `section[aria-label="New To-Do"]` is gone, the row is visible, the + button is visible again.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement**: the title's Enter calls `save()`, blurs the field and calls `onDone()`; drop "keeps the card open empty" from the comment; a refused draft still comes back in the next card (release 1 behaviour).
- [ ] **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "fix(web): close the new to-do card after it saves"`

### Task 3: The When sheet stays open after a day

Feedback item 8; decision 4.

**Files:**
- Modify: `web/src/components/TodoCard.tsx` (`pick` closes the sheet only for `someday` and `clear`), `web/src/components/WhenSheet.tsx` (comment; the chosen day shows its check: `selected` also for today, via the Today row)
- Create: `e2e/when.spec.ts`

- [ ] **Step 1: Write the failing test** `e2e/when.spec.ts`:
  - `a day keeps the sheet open`: open a to-do's card → When → tap tomorrow → the dialog "When?" is still visible and tomorrow's button has `aria-pressed="true"`; Add Reminder → 09:00 → Set → close with ✕ → the chip reads "Tomorrow" with "09:00"; reload → same.
  - `Someday closes the sheet`: When → Someday → the dialog is gone, the chip reads "Someday".
- [ ] **Step 2: Run** `make e2e` → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "fix(web): keep the When sheet open after a day is picked"`

### Task 4: One emoji per area

Feedback item 9; decision 5.

**Files:**
- Modify: `web/src/screens/Home.tsx`, `web/src/screens/AreaScreen.tsx`, `web/src/components/MoveSheet.tsx` (show `name` only, never `emoji`)
- Modify: `e2e/server/main_test.go` (seed areas as live has them: names `'🛒 Errands'`, `'💼 Work'` with the same emoji in `emoji`), and every e2e selector that used the bare names
- Create: `e2e/emoji.spec.ts`

- [ ] **Step 1: Write the failing test** `emoji.spec.ts`: on Home the area link's text is exactly "🛒 Errands" (one 🛒); the area page's heading is "🛒 Errands"; in a card's Move sheet the area row reads "🛒 Errands".
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "fix(web): show an area's name once, without the emoji column"`

### Task 5: Rows show their place and Things' icons

Feedback item 6; decisions 6 and 16. Look at `r2/03`, `04`, `05`, `02`, `12`.

**Files:**
- Modify: `queries/sidebar.sql` (new `ListOtherProjects`: `status in ('done','canceled')`, order by name, id), `internal/todos/service.go` (`Sidebar.Others []Project \`json:"other_projects"\``), `internal/todos/service_test.go`
- Create: `web/src/place.ts`, `web/src/place.test.ts`
- Modify: `web/src/api.ts` (`Sidebar.other_projects`), `web/src/dates.ts`, `web/src/dates.test.ts`, `web/src/components/TodoRow.tsx`, `web/src/components/TodoCheckbox.tsx`, `web/src/components/TodoCard.tsx`, `web/src/screens/AreaScreen.tsx`, `web/src/screens/ProjectScreen.tsx`, `web/src/screens/Upcoming.tsx`
- Create: `e2e/rows.spec.ts`

**Interfaces:**
- Produces (TS): `placeOf(t: Todo, sb: Sidebar | undefined): string | null` (the project's name when `project_id` is found among the areas' projects, `projects` or `other_projects`; else the area's name; else null); `deadlineText(due: string, today: string): {short: string; long: string; late: boolean}`; `longDate(d: string, today: string): string`.
- `TodoRow` / `TodoList` props: `hidePlace?: boolean` replaces `showArea` (the line shows by default).
- Row: ★ (yellow, 13 px) before the title when the to-do is in Today (`start_on <= today` or `due_on <= today`) and the screen is not Today; the flag with `deadlineText.short` on the right, red when `late`; `TodoCheckbox` draws a dashed border for an open to-do with `list = 'someday'`. Card: "⚑ Tue, 1 Dec · 2 days left" (`longDate` + `long`), red when late; When chip dates of another year use `longDate`.

- [ ] **Step 1: Write the failing tests**
  - Go `TestSidebarOtherProjects`: a done and a canceled project are in `Others`, an active one is not; `Areas` unchanged.
  - `place.test.ts`: project to-do → the project's name; area to-do → the area's name (with its emoji, from the name); to-do of a done project → its name from `other_projects`; unlinked → null.
  - `dates.test.ts`: `deadlineText('2026-12-01','2026-11-29')` → `{short:'2d left', long:'2 days left', late:false}`; `('2026-11-29','2026-11-29')` → `{short:'today', long:'today', late:true}`; `('2026-11-28','2026-11-29')` → `{short:'1d ago', long:'1 day ago', late:true}`; `longDate('2026-12-01','2026-11-29')` → `'Tue, 1 Dec'`; `longDate('2036-01-01','2026-11-29')` → `'1 Jan 2036'`.
  - `e2e/rows.spec.ts`: in Today, a seeded to-do of project "Garden" shows "Garden" under its title; on the project page the same row has no place line; a to-do due in 2 days shows "2d left"; in Anytime a to-do also in Today shows ★; a Someday to-do's box is dashed (`data-someday` on the box).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** Area and project pages pass `hidePlace`.
- [ ] **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(web): show the area or project and Things' icons on every row"`

### Task 6: Upcoming groups as in Things

Feedback item 1; decision 7. Look at `r2/09`–`12`.

**Files:**
- Modify: `web/src/dates.ts`, `web/src/dates.test.ts`, `web/src/screens/Upcoming.tsx`, `web/src/components/TodoRow.tsx` (prop `badge?: string`), `e2e/daily.spec.ts` (test `upcoming`)

**Interfaces:**
- Produces: `type UpcomingGroup = { key: string; kind: 'day' | 'range' | 'month' | 'year' | 'later'; num?: string; label: string }`; `upcomingGroup(d: string, today: string): UpcomingGroup`; `dateBadge(d: string, kind: UpcomingGroup['kind']): string | null` (`day` → null; `later` → `'2034'`; else `'13/12'`).
- Rules: `today+1 … today+7` → day (`num` = day of month, `label` "Tomorrow" or the weekday); then the rest of the month of `today+8` (`'December 7–31'`; none when `today+8` is a 1st); then the next 3 calendar months by full name (`'January'`); then the rest of that year and each later year up to `today`'s year + 4 by number (`'2027'`); later → `'Later'`. The screen sorts groups by their first date and shows only groups with rows; a day group keeps release 1's heading ("30 Tomorrow"), the others a plain heading.

- [ ] **Step 1: Write the failing tests** (`dates.test.ts`, today `2026-11-29` unless said):
  - `2026-11-30` → day 30 Tomorrow; `2026-12-06` → day 6 Sunday; `2026-12-07` and `2026-12-31` → range `December 7–31`; `2027-01-01` → month `January`; `2027-03-31` → month `March`; `2027-04-01` and `2027-12-31` → year `2027`; `2030-01-31` → year `2030`; `2031-01-01` → later.
  - today `2026-11-23` (`today+8` = 1 Dec): `2026-12-01` → month `December`; `2027-02-28` → month `February`; `2027-03-01` → year `2027`.
  - today `2026-12-25`: `2027-01-02` → range `January 2–31`; `2027-04-30` → month `April`; `2027-05-01` → year `2027`.
  - `dateBadge('2026-12-13','range')` → `'13/12'`; `dateBadge('2034-01-01','later')` → `'2034'`.
  - e2e `upcoming`: insert to-dos at +1, +10, +60 days and +6 years (helper `insert` with `start_days`); the headings computed with `upcomingGroup` (import `../web/src/dates`) are visible in order; the +10 row shows its `dd/mm` badge, the +6 years row its year.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(web): group Upcoming by days, the month, months, years and Later"`

### Task 7: Anytime and Someday grouped by area and project

Decision 6. Look at `r2/04`, `06`.

**Files:**
- Modify: `web/src/place.ts`, `web/src/place.test.ts`, `web/src/screens/ListScreen.tsx`
- Create: `web/src/components/PlaceHeader.tsx`, `e2e/groups.spec.ts`

**Interfaces:**
- Produces: `groupByPlace(rows: Todo[], sb: Sidebar | undefined): { key: string; kind: 'none' | 'area' | 'project'; id?: number; name?: string; todos: Todo[] }[]` — unlinked first (no header), then for each area in the sidebar's order its own group and its projects' groups (sidebar order), then projects without area, then any other project (from `other_projects`, else "Project"), in first-seen order. Rows keep their input order inside a group.
- `PlaceHeader {kind, id, name}`: cube (area) or circle (project) icon, the name, `›`, a link to `/area/:id` or `/project/:id`, a rule under it (04).

- [ ] **Step 1: Write the failing tests**: `place.test.ts` `groupByPlace orders groups like Home` (keys `['none','a:1','p:10','a:2','p:30']` for a mixed input; rows of `p:10` in input order); `e2e/groups.spec.ts`: Anytime shows the header "🛒 Errands" with its to-do under it and no place line on that row; a tap on the header opens the area page; Someday shows the same kind of header.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(web): group Anytime and Someday under area and project headers"`

### Task 8: The Today count on the app icon

Feedback item 7; decision 9.

**Files:**
- Create: `web/src/badge.ts`, `web/src/badge.test.ts`
- Modify: `web/src/App.tsx` (sync on every sidebar load), `web/src/screens/Home.tsx` (the one-time row)

**Interfaces:**
- Produces: `badgeSupported(): boolean` (`'setAppBadge' in navigator && 'Notification' in window`); `canAskBadge(): boolean` (supported and `Notification.permission === 'default'`); `askBadge(): Promise<boolean>` (from a tap: `Notification.requestPermission()`, then syncs the last count; true when granted); `syncBadge(count: number): void` (granted only; `setAppBadge(count)`, or `clearAppBadge()` at 0; swallows a rejected promise).
- Home row (only when `canAskBadge()`): "Show the Today count on the app icon", hidden after the answer.

- [ ] **Step 1: Write the failing tests** (`badge.test.ts`, stubs on `navigator` and `Notification`): granted → `syncBadge(3)` calls `setAppBadge(3)`, `syncBadge(0)` calls `clearAppBadge()`; permission `default` → no call; no API → no throw and `badgeSupported()` false; `askBadge()` with `requestPermission` → `'granted'` resolves true and sets the last synced count; a rejected `setAppBadge` does not throw.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test` → PASS (no e2e: Chromium has no iOS badge; the morning checklist covers it).
- [ ] **Step 5: Commit**: `git commit -m "feat(web): show the Today count on the Home Screen icon while the app runs"`

### Task 9: Release 1 polish — no scroll jump, a message when a refresh fails

Spec, Goals C (the release 1 deferred minors that matter now).

**Files:**
- Modify: `web/src/components/TodoRow.tsx` and `web/src/components/UndoBar.tsx` (`focus({ preventScroll: true })`), `web/src/queries.ts`
- Create: `web/src/queries.test.ts`

**Interfaces:**
- `queryCache.onError`: when the query already has data and the error is an `ApiError` with status 0, 401, 403, or the message "the answer is not JSON" (Access's login page), show "Couldn't refresh. Open the app again to log in." at most once a minute. Release 1's toast for a screen without data stays.

- [ ] **Step 1: Write the failing tests** `queries.test.ts`: a cached query whose refetch throws `ApiError(200, 'the answer is not JSON')` raises the toast once; a second failure within 60 s raises none; a 404 raises none; a query without data keeps release 1's message.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "fix(web): say when a refresh fails on a cached screen, and focus without scrolling"`

## Part B — order and drag and drop

### Task 10: Migration 00005 — positions and new to-dos on top

Decisions 1, 2, 15, 20.

**Files:**
- Create: `migrations/00005_positions.sql`, `migrations/positions_test.go`

**Interfaces:**
- Produces (schema): `todos.today_order double precision`; `areas.sort_order`, `projects.sort_order double precision` filled with `row_number() over (order by name, id)` (projects `partition by area_id`); index `todos_sort_order_idx on todos(sort_order)`; function `lifeos_admin.new_on_top()` (`security definer`, `set search_path = ''`, `revoke execute … from public`): `if new.sort_order is null then new.sort_order := coalesce((select min(sort_order) from public.todos), 0) - 1; end if`; trigger `todos_new_on_top before insert on public.todos`; `create or replace` `lifeos_admin.list_today(d)` ordering `t.today_order nulls first, t.sort_order, t.created_at, t.id`; `grant update (sort_order) on public.areas, public.projects to lifeos_admin`. Down: the reverse, restoring release 1's `list_today` body word for word.

- [ ] **Step 1: Write the failing tests** (`UpTo(…, 5)`; seed with the admin pool):
  - `TestNewToDoGoesOnTop`: seed rows with `sort_order` 3 and −2; insert two without one → the first gets −3, the second −4.
  - `TestShortcutInsertGoesOnTop`: `set role anon; insert into todos(title) values ('phone')` → its `sort_order` is below every other row's.
  - `TestExplicitSortOrderKept`: an insert with `sort_order = 5` keeps 5.
  - `TestPositionsFilledByName`: areas "b", "a" → `a` 1, `b` 2; projects numbered per area.
  - `TestTodayOrderFirst`: in `list_today('2026-11-30')`, rows with no `today_order` come first by `sort_order`, then rows with `today_order` 1, 2.
  - `TestAppRoleUpdatesPositionsOnly`: as `lifeos_admin`, `update areas set sort_order = 9` works; `update areas set name = 'x'` fails with "permission denied".
  - `TestPositionsDown`: `DownTo(…, 4)` → the three columns, the trigger, the function and the index are gone; `list_today` orders by `sort_order` again.
- [ ] **Step 2: Run** `make test PKG=./migrations` → FAIL. **Step 3: Write the migration.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(db): add positions for Today, areas and projects, and put new to-dos on top"`

### Task 11: New to-dos on top in the app

Feedback item 5; decisions 1, 20.

**Files:**
- Modify: `internal/todos/model.go` (`TodayOrder *float64 \`json:"today_order"\``), `internal/todos/rules.go`, `testdata/actions.json`, `web/src/types.ts`, `web/src/actions.ts`, `queries/todos.sql` (`UpdateTodo` writes `today_order`), `internal/todos/service.go` (`todoSelect`, `todoRow`, `Act`), `queries/sidebar.sql` (areas and projects `order by sort_order, name, id`), `internal/todos/service_test.go`, `web/src/components/NewTodoCard.tsx` (optimistic row first), `web/src/components/NewTodoCard.test.tsx`, `e2e/daily.spec.ts`

**Interfaces:**
- Rule (Go `Apply` and TS `applyAction`): after any action, if `start_on` differs from before, `today_order = null`.

- [ ] **Step 1: Write the failing tests**
  - Fixture rows: `when date clears today_order`; `title keeps today_order`; `remind on an undated to-do clears today_order` (its `start_on` is set); `when today on a to-do already today keeps today_order`.
  - Go `TestCreateGoesOnTop` (Inbox: create A, then B → `List("inbox")` starts B, A, before the seeded rows), `TestCreateInTodayGoesOnTop`, `TestSidebarFollowsSortOrder` (areas by `sort_order`, not by name).
  - `NewTodoCard.test.tsx` `the optimistic row is first`.
  - e2e `quick add stays on top`: in Inbox add "first", then "second" → the first row is "second"; after reload too.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: keep new to-dos at the top of their list"`

### Task 12: Reorder API

Decisions 17, 19.

**Files:**
- Create: `internal/todos/reorder.go`, `internal/todos/reorder_test.go`
- Modify: `internal/web/api.go` (route), `internal/web/api_test.go`, `web/src/api.ts` (`reorder(kind, ids)`)

**Interfaces:**
- Produces: `(*Service).Reorder(ctx, kind string, ids []int64) error` — kinds `todos` (`sort_order`), `today` (`today_order`), `checklist`, `areas`, `projects` (`sort_order`). One transaction: `update … set <col> = o.n from unnest($1::bigint[]) with ordinality o(id, n) where x.id = o.id`; the updated count must equal `len(ids)`, else roll back and return `ErrNotFound`. `ErrInvalid`: unknown kind, 0 or more than 1,000 ids, a duplicate, an id ≤ 0, checklist items of more than one to-do. Templates count as not found for `todos` and `today`.
- Route: `POST /api/reorder` `{kind, ids}` → 204.

- [ ] **Step 1: Write the failing tests**: `TestReorderTodos` (Inbox A, B, C → `[C, A, B]` → `List("inbox")` is C, A, B); `TestReorderTodayLeavesSortOrder`; `TestReorderChecklist`; `TestReorderChecklistOfTwoTodosInvalid`; `TestReorderUnknownIDChangesNothing` (the known ids keep their old values); `TestReorderDuplicateInvalid`; `TestReorderAreasAndProjects` (the sidebar follows); API `TestReorderRoute` (204), `TestReorderBadKindIs400`.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: add the reorder API for to-dos, Today, checklists, areas and projects"`

### Task 13: Drag and drop in lists and checklists

Feedback item 11; decisions 17, 18. Look at `r2/08`.

**Files:**
- Modify: `web/package.json`, `web/package-lock.json` (`npm --prefix web install --save-exact @dnd-kit/core@6.3.1 @dnd-kit/sortable@10.0.0 @dnd-kit/utilities@3.2.2`)
- Create: `web/src/components/Sortable.tsx`, `web/src/useReorder.ts`, `web/src/useReorder.test.ts`, `e2e/touch.ts`, `e2e/drag.spec.ts`
- Modify: `web/src/components/TodoRow.tsx` (`TodoList` prop `reorder?: 'todos' | 'today'`), `web/src/components/Checklist.tsx` (a ≡ handle per item), `web/src/screens/ListScreen.tsx`, `web/src/screens/AreaScreen.tsx`, `web/src/screens/ProjectScreen.tsx`, `web/src/styles.css` (rows and handles: `-webkit-touch-callout: none; -webkit-user-select: none; user-select: none`)

**Interfaces:**
- `Sortable.tsx`: `SortableList<T>({ items: T[]; id(t: T): number; onReorder(ids: number[]): void; disabled?: boolean; handle?: boolean; children(t: T, drag: { ref; style; handleProps; dragging: boolean }): ReactNode })` — `DndContext` with `PointerSensor` (`activationConstraint: { distance: 5 }`), `TouchSensor` (`{ delay: 300, tolerance: 8 }`), `KeyboardSensor` (`sortableKeyboardCoordinates`); `SortableContext` with `verticalListSortingStrategy`; the row's transform keeps x at 0 (no `@dnd-kit/modifiers`).
- `useReorder(kind: 'todos' | 'today' | 'checklist' | 'areas' | 'projects', key: QueryKey)`: returns `(ids: number[]) => void`; reorders those rows in the cached data at once (others keep their places), sends `reorder`, and on failure puts the old order back and shows "Couldn't save the order."
- Where: Inbox, Today (`today`), each Anytime and Someday group, the area page's own to-dos and each project section, the project page, checklist items (by the handle only). Disabled while a card is open, in selection mode (Task 16), and for rows with a negative id.

- [ ] **Step 1: Write the failing tests**
  - `useReorder.test.ts`: cached `['list','inbox']` A, B, C → call with `[C, A, B]` → the cache reads C, A, B before the request answers; a rejected request → A, B, C and the toast.
  - `e2e/touch.ts`: `longPressDrag(page, from: Locator, to: Locator)` — CDP `Input.dispatchTouchEvent` (`touchStart`, wait 400 ms, 10 `touchMove` steps, `touchEnd`).
  - `e2e/drag.spec.ts`: `mouse drag reorders the Inbox` (drag the 3rd row above the 1st with `page.mouse`; the order changes; after reload it stays); `long press drags in Today` (`longPressDrag`; order changes and stays); `a tap still opens the card and a swipe still scrolls` (tap → card; a quick touch swipe changes `window.scrollY` and not the order); `checklist items reorder by their handle` (item 3 to the top; after reload it stays).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(web): drag to reorder to-dos and checklist items"`

### Task 14: Drag and drop of areas and projects on Home

Feedback item 11; decision 17.

**Files:**
- Modify: `web/src/screens/Home.tsx`, `web/src/useReorder.ts` (the `['sidebar']` shape), `web/src/useReorder.test.ts`
- Create: `e2e/drag-home.spec.ts`

- [ ] **Step 1: Write the failing tests**: `useReorder.test.ts` `reorders areas in the sidebar cache`; `e2e/drag-home.spec.ts`: drag the area "💼 Work" above "🛒 Errands" (mouse) → Home shows Work first, after reload too; drag a project above its sibling in the same area → the order stays after reload; a project cannot be dropped into another area (it snaps back; its area is unchanged).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement**: one `SortableList` of area sections (the area moves with its projects) and one per area for its projects; the projects without area are one more list.
- [ ] **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(web): drag to reorder areas and projects on Home"`

## Part C — multi-select

### Task 15: Bulk API

Decision 23.

**Files:**
- Create: `internal/todos/bulk.go`, `internal/todos/bulk_test.go`
- Modify: `internal/todos/service.go` (`Act` split into `act(ctx, tx pgx.Tx, id, a) (Todo, error)` used by both), `internal/web/api.go`, `internal/web/api_test.go`, `web/src/api.ts` (`bulk(ids, action)`)

**Interfaces:**
- Produces: `(*Service).Bulk(ctx, ids []int64, a Action) ([]Todo, error)` — 1–500 distinct positive ids (else `ErrInvalid`); one transaction; `select … for update` of all of them (templates excluded); fewer rows than ids → `ErrNotFound`; `Apply` and update each; returns the stored rows in the order of `ids`. Any error rolls back every row.
- Route: `POST /api/todos/bulk` `{ids, action}` → `{todos}`.

- [ ] **Step 1: Write the failing tests**: `TestBulkCompletes` (3 to-dos → all done with the same `done_at`); `TestBulkMovesToProject`; `TestBulkRemindUsesEachDate` (two to-dos on different days, `remind 09:00` → each `remind_at` on its own day); `TestBulkAllOrNothing` (one unknown id → `ErrNotFound`, the others unchanged); `TestBulkInvalidActionChangesNothing` (a bad date → `ErrInvalid`); `TestBulkLimit` (501 ids → `ErrInvalid`); `TestBulkRefusesTemplates`; API `TestBulkRoute`, `TestBulkUnknownIDIs404`.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: add the bulk action API, all or nothing"`

### Task 16: Multi-select and the bulk bar

Feedback item 12; decisions 21–23. Look at `r2/14`.

**Files:**
- Create: `web/src/selection.ts`, `web/src/components/HeaderMenu.tsx`, `web/src/components/BulkBar.tsx`, `web/src/useActMany.test.ts`, `e2e/select.spec.ts`
- Modify: `web/src/components/Screen.tsx` (a "…" button top right with `menu` items; in selection mode the title row shows Done), `web/src/components/TodoRow.tsx` (the selection circle on the right; a tap toggles), `web/src/useAct.ts` (`useActMany`), `web/src/components/WhenSheet.tsx`, `MoveSheet.tsx`, `DeadlineSheet.tsx` (`todo` optional: no checks in bulk), `web/src/components/UndoBar.tsx` ("Moved 3 to Trash · Undo" restores all)

**Interfaces:**
- `selection.ts`: per screen, `useSelection()` → `{ on: boolean; ids: ReadonlySet<number>; start(); stop(); toggle(id); all(ids) }`.
- `useActMany(): (todos: Todo[], a: Action) => void` — the release 1 rollback per to-do (versions), for each row, around one `bulk` request.
- `BulkBar`: When · Move · Delete · …; "…" holds Mark as Done, Cancel, Deadline…, Select All. Hidden while nothing is selected. Every action ends selection mode (When when its sheet closes).
- "…" → Select on Inbox, Today, Upcoming (not on projected repeats, Task 24), Anytime, Someday, area and project pages.

- [ ] **Step 1: Write the failing tests**
  - `useActMany.test.ts`: three cached rows, `complete` → all done at once; the request fails → all three open again and one toast.
  - `e2e/select.spec.ts`: in Today, … → Select → tap 2 rows → … → Mark as Done → both struck through and selection mode is off; in Inbox select 2 → Move → project "Garden" → both leave the Inbox and are in the project; select 2 → When → Add Reminder 09:00 → Set → close → both rows show the bell; select 1 → Delete → "Moved 1 to Trash · Undo" → Undo → back; select 2 → … → Deadline… → a day → both show the flag; a refused bulk (`page.route` answers 500) → the rows go back and the toast shows.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(web): select many to-dos and act on them at once"`

## Part D — areas and projects

### Task 17: Migration 00006 — areas and projects become writable

Decision 12.

**Files:**
- Create: `migrations/00006_area_project_writes.sql`, `migrations/places_test.go`

**Interfaces:**
- Produces: `areas.trashed boolean not null default false`, `projects.trashed boolean not null default false`; `grant insert, update on public.areas, public.projects to lifeos_admin`; `grant usage on sequence public.areas_id_seq, public.projects_id_seq to lifeos_admin`. Down: revoke those, grant `update (sort_order)` again (a table-level revoke also takes the column grants of 00005), drop the columns.

- [ ] **Step 1: Write the failing tests** (`UpTo(…, 6)`): `TestAppRoleWritesAreasProjects` (as `lifeos_admin`: insert an area and a project, rename them; `delete` fails with "permission denied"); `TestTrashedDefaultsFalse`; `TestPlacesDown` (`DownTo(…, 5)`: the columns are gone, an insert as `lifeos_admin` fails, `update (sort_order)` still works).
- [ ] **Step 2: Run** → FAIL. **Step 3: Write the migration.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(db): let the app create, rename and trash areas and projects"`

### Task 18: Areas and projects in the service and the API

Decisions 12–16.

**Files:**
- Create: `internal/todos/places.go`, `internal/todos/places_test.go`
- Modify: `queries/sidebar.sql` (`not trashed` everywhere; `GetArea`/`GetProject` too), `internal/todos/service.go` (`ErrNotEmpty`), `internal/web/api.go` (409 for `ErrNotEmpty`; routes), `internal/web/api_test.go`, `web/src/api.ts`

**Interfaces:**
- Produces: `var ErrNotEmpty = errors.New("not empty")` (wrapped with what is left: "2 active projects and 3 open to-dos"); `type PlaceAction struct { Type string \`json:"type"\`; Value *string \`json:"value,omitempty"\`; AreaID *int64 \`json:"area_id"\` }`; `(*Service).CreateArea(ctx, name string) (Area, error)` (`sort_order` = max + 1, `source = 'lifeos-admin'`); `ActArea(ctx, id int64, a PlaceAction) (Area, error)` (`rename`, `trash`); `CreateProject(ctx, name string, areaID *int64) (Project, error)` (`status = 'active'`, `started_on` today, end of its area); `ActProject(ctx, id int64, a PlaceAction) (Project, error)` (`rename`, `move` — `area_id` null = no area, `complete`, `trash`). Names go through `cleanTitle`. `trash` refuses with `ErrNotEmpty` when an area has an active untrashed project or an open untrashed to-do (own, or in its projects), or a project has an open untrashed to-do. `complete`: one transaction; project `status = 'done'`, `completed_on` = today (IST); every open row of the project (templates too) → `done`, `done_at = now`.
- Routes: `POST /api/areas` `{name}` → 201 `{area}`; `POST /api/areas/{id}/actions` → `{area}`; `POST /api/projects` `{name, area_id}` → 201 `{project}`; `POST /api/projects/{id}/actions` → `{project}`.

- [ ] **Step 1: Write the failing tests**: `TestCreateAreaAtEnd`; `TestCreateProjectInAreaAtEnd`; `TestCreateProjectWithoutArea` (in `Loose`); `TestRenameBlankInvalid`; `TestTrashAreaNotEmpty` (`errors.Is(err, ErrNotEmpty)`, message names the counts, nothing changed); `TestTrashEmptyArea` (gone from `Sidebar` and from the areas the Move sheet lists; its done projects stay in `other_projects`); `TestTrashProjectWithOpenTodoRefused`; `TestCompleteProject` (done, `completed_on`, its open to-dos done, gone from the sidebar, in `other_projects`); `TestMoveProjectToNoArea`; API `TestCreateAreaRoute` (201), `TestTrashNonEmptyIs409`, `TestUnknownAreaIs404`.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: add area and project create, rename, move, complete and trash"`

### Task 19: Areas and projects in the app

Feedback item 10; decisions 11–14. Look at `r2/13`.

**Files:**
- Create: `web/src/components/NewMenu.tsx`, `web/src/components/NewPlaceSheet.tsx`, `web/src/components/ConfirmSheet.tsx`, `e2e/places.spec.ts`
- Modify: `web/src/screens/Home.tsx` (+ opens `NewMenu`), `web/src/screens/AreaScreen.tsx`, `web/src/screens/ProjectScreen.tsx` (header menu items; inline rename of the title), `web/src/components/HeaderMenu.tsx`, `e2e/keyboard.spec.ts` (Home + → New To-Do)

**Interfaces:**
- `NewMenu` (a `Sheet`): New To-Do ("Quickly add a to-do to your inbox."), New Project, New Area, with 13's icons and lines. New To-Do calls `primeKeyboard()` and goes to `/inbox` with `{add: true}`; New Project / New Area call `primeKeyboard()` and open `NewPlaceSheet`.
- `NewPlaceSheet {kind: 'area' | 'project'}`: a name field (focused on mount), for a project the list No Area + areas (check on the chosen one), Create → the new page.
- Header "…": project → Rename, Move…, Complete Project, Delete Project, Select; area → Rename, Delete Area, Select. Rename turns the title into a field in the same tap (focus inside the click, so iOS shows the keyboard); Enter or blur saves. Complete and Delete ask in `ConfirmSheet` ("Complete the project and its 3 open to-dos?"); a 409 shows the server's text in a toast.

- [ ] **Step 1: Write the failing tests** `e2e/places.spec.ts`: Home + → New Area → "🌱 Garden Two" → Create → the area page shows it and Home lists it last; rename it; New Project "Fence" in it → under the area on Home; add a to-do to the project, then Complete Project → confirm → the project leaves Home and the to-do is in Logbook with "Fence" under it; Delete Area on an area with a project → the toast names what is left and the area stays; Delete Area on an empty area → gone from Home and from the Move sheet; `e2e/keyboard.spec.ts`: Home + → New To-Do → the title is focused.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(web): create, rename, complete and delete areas and projects"`

## Part E — repeating to-dos

### Task 20: Migration 00007 — recurrences

Decision 27.

**Files:**
- Create: `migrations/00007_recurrences.sql`, `migrations/recurrences_test.go`

**Interfaces:**
- Produces: `public.recurrences` exactly as in the spec ("00007_recurrences"), with the checks: `unit = 'week'` ⇒ `cardinality(weekdays) between 1 and 7`, all in 0–6, and `month_day`, `nth`, `month` null; `unit = 'month'` ⇒ `month` null and either (`month_day` in 1–31 or −1, `nth` and `weekdays` null) or (`nth` in 1–4 or −1, `cardinality(weekdays) = 1`, `month_day` null); `unit = 'year'` ⇒ `month` 1–12, `month_day` 1–31, the rest null; `unit = 'day'` ⇒ all four null. `todos.repeat_of bigint references public.todos(id) on delete set null`; index on `todos(repeat_of)`. Row security on, policy `lifeos_admin_all`; `revoke all … from anon, authenticated`; `grant select, insert, update … to lifeos_admin`; trigger `touch` and a notify trigger (Step 3). View `public.v_repeats with (security_invoker = true)`: `t.id, t.title, t.area_id, t.project_id, r.unit, r.every, r.weekdays, r.month_day, r.nth, r.month, r.next_on, r.remind_time, r.paused` for untrashed templates; `revoke all … from anon, authenticated`; `grant select on public.v_repeats, public.recurrences to postgres`. Down drops all of it.

- [ ] **Step 1: Write the failing tests** (`UpTo(…, 7)`): `TestRecurrenceShapes` (valid week, month-day, month-nth, year, day rows insert; week without weekdays, month with both `month_day` and `nth`, `every = 0`, `every = 31` fail); `TestRecurrenceGrants` (`lifeos_admin` insert and update work, delete is denied; `anon` select is denied); `TestPostgresReadsVRepeats`; `TestNotifyOnRecurrence` (payload table `recurrences`, id = `todo_id`); `TestRepeatOfLinks`; `TestRecurrencesDown` (`DownTo(…, 6)`).
- [ ] **Step 2: Run** → FAIL. **Step 3: Write the migration.** `recurrences` has no `id` column, so `notify_change` (which reads `new.id`) cannot serve it: add `lifeos_admin.notify_recurrence()` that sends `{table: 'recurrences', id: todo_id, op}`. **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(db): add recurrences for repeating to-dos and link copies to their template"`

### Task 21: The repeat rule engine

Decisions 24, 31. Pure Go, no database.

**Files:**
- Create: `internal/repeats/rule.go`, `internal/repeats/rule_test.go`, `testdata/repeats.json`

**Interfaces:**
- Produces (package `repeats`): `type Rule struct { Unit string \`json:"unit"\`; Every int \`json:"every"\`; Weekdays []int \`json:"weekdays,omitempty"\`; MonthDay *int \`json:"month_day,omitempty"\`; Nth *int \`json:"nth,omitempty"\`; Month *int \`json:"month,omitempty"\` }`; `var ErrInvalid = errors.New("invalid rule")`; `(Rule).Validate() error` (the shapes of Task 20, `Every` 1–30; wraps `ErrInvalid`); `First(r Rule, anchor, from string) string` — the first occurrence on or after `max(from, anchor)` whose period (days, weeks counted from the Sunday of the anchor's week, months, or years since the anchor) is a multiple of `Every`; a `month_day` past the month's end, or 29 Feb in another year, falls on the last day; `nth = -1` is the last such weekday; `Dates(r Rule, anchor, from string, n int) []string`.
- The service (Task 22) wraps `ErrInvalid` into `todos.ErrInvalid` so the API answers 400.

- [ ] **Step 1: Write the failing tests**
  - `testdata/repeats.json` rows `{name, rule, anchor, from, want}`: every 3 days; weekly Sunday (`anchor 2026-11-29`, `from 2026-11-30` → `2026-12-06`); every 2 weeks on Sunday (same → `2026-12-13`); weekly Sunday + Wednesday (`from 2026-11-30` → `2026-12-02`); monthly on the 1st (→ `2026-12-01`); monthly on the 31st from `2027-02-01` → `2027-02-28`; monthly last day from `2028-02-01` → `2028-02-29`; every 3 months on the first Sunday (`anchor 2026-12-06`, `from 2026-12-07` → `2027-03-07`); monthly last Friday from `2026-12-01` → `2026-12-25`; yearly 1 Jan (→ `2027-01-01`); yearly 29 Feb from `2027-01-01` → `2027-02-28`; every 3 months on the 9th (`anchor 2027-02-09`, `from 2026-11-30` → `2027-02-09`).
  - `TestFixture` (loops it), `TestValidate` (a table of good and bad rules), `TestDatesGivesThree` (monthly 1st from `2026-11-30` → `2026-12-01, 2027-01-01, 2027-02-01`).
- [ ] **Step 2: Run** `make test PKG=./internal/repeats` → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: add the repeat rule engine with a date fixture"`

### Task 22: Repeats in the service, the copy loop and the API

Decisions 27–34.

**Files:**
- Create: `internal/todos/repeat.go`, `internal/todos/repeat_test.go`
- Modify: `internal/todos/model.go` (`RepeatOf *int64 \`json:"repeat_of"\``, `Repeat *Repeat \`json:"repeat"\``), `internal/todos/service.go` (`todoSelect` reads `repeat_of`; `Get` returns templates with `Repeat`; `Act` allows `title`, `notes`, `move` on a template and refuses the rest with `ErrInvalid`; `List("upcoming")` merges the projections), `internal/web/api.go`, `internal/web/api_test.go`, `cmd/lifeos-admin/main.go` (start `RunCopies` every 60 s), `web/src/types.ts`, `web/src/api.ts`

**Interfaces:**
- Produces: `type Repeat struct { repeats.Rule; NextOn string \`json:"next_on"\`; RemindTime *string \`json:"remind_time"\`; Paused bool \`json:"paused"\`; NextDates []string \`json:"next_dates"\` }`; `type RepeatInput struct { Rule repeats.Rule \`json:"rule"\`; NextOn string \`json:"next_on"\`; RemindTime *string \`json:"remind_time"\` }`.
- `(*Service).SetRepeat(ctx, id int64, in RepeatInput) (Todo, error)`: one transaction; validates; `next_on = First(rule, in.NextOn, in.NextOn)`, `anchor_on = next_on`; a plain to-do becomes the template (`repeat_rule = '{}'`, `start_on`, `remind_at`, `today_order` cleared); upsert the `recurrences` row; then makes the first copy at once when `next_on <= today`. On a template it edits the rule (copies unchanged).
- `(*Service).RepeatAction(ctx, id int64, typ string) (Todo, error)`: `pause`; `resume` (a past `next_on` becomes `First(rule, anchor_on, today)`); `stop` (template `trashed = true`); `next_copy` (a copy for `next_on` now, then `next_on` moves on). Unknown type → `ErrInvalid`.
- `(*Service).MakeCopies(ctx) (made, skipped int, err error)`: one transaction; due templates (`not paused`, template `status = 'open'` and not trashed, `next_on <= today`) `for update of r skip locked`; per template the latest due date `d` (count the skipped earlier ones), one copy (title, notes, area, project, `list = 'anytime'`, `start_on = d`, `remind_at = d` at `remind_time` IST, `repeat_of`, `source = 'lifeos-admin'`; its checklist items, not done), then `next_on = First(rule, anchor_on, d + 1 day)`. Logs one line per copy ("repeats: copy", template id, date, skipped). `RunCopies(ctx, svc, every time.Duration)` runs it at start and every `every`.
- Upcoming: `List("upcoming")` = `list_upcoming(d)` rows plus each active template with `next_on > today` as a row with `start_on = next_on`, `remind_at` = that day at `remind_time`, `Repeat` set; then each paused template with `start_on = null` (the app puts these in "Paused"). Sorted by date, then `sort_order`; paused last.
- Routes: `PUT /api/todos/{id}/repeat` `RepeatInput` → `{todo}`; `POST /api/todos/{id}/repeat/actions` `{type}` → `{todo}`.

- [ ] **Step 1: Write the failing tests** (fixed `now`):
  - `TestSetRepeatMakesTemplate` (an Inbox to-do + weekly Sunday from tomorrow → it leaves `List("inbox")`; `Get` shows `Repeat` with `next_on` snapped to the Sunday, `NextDates` 3 Sundays).
  - `TestSetRepeatTodayMakesFirstCopy`.
  - `TestCopyFields` (title, notes, area, checklist copied not done, `start_on`, `remind_at` = day at the time in IST, `repeat_of`, `list = 'anytime'`, first in its list).
  - `TestCopyAtISTMidnight` (`now = 2026-11-30T18:31:00Z`, a monthly-1st template with `next_on 2026-12-01` → one copy dated `2026-12-01`).
  - `TestCatchUpMakesOneCopy` (daily, `next_on` 3 days ago → one copy dated today, `skipped = 3`, `next_on` tomorrow).
  - `TestConcurrentTicksCopyOnce` (two `MakeCopies` in parallel → one copy).
  - `TestPausedMakesNoCopy`, `TestResumeSkipsPast`, `TestStopTrashesTemplate` (copies stay), `TestNextCopyNow`.
  - `TestCompletedTemplateMakesNoCopy` (status done → none).
  - `TestUpcomingShowsProjection` (one row per active template at `next_on`, with `Repeat`; a paused one last with `start_on` null; none for a stopped one).
  - `TestActOnTemplate` (`title` works; `complete` → `ErrInvalid`).
  - API: `TestPutRepeatRoute`, `TestPutRepeatInvalidIs400`, `TestRepeatActionUnknownIs400`, `TestGetTemplate`.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: make repeat copies on their day and show repeats in Upcoming"`

### Task 23: Import of the Things repeat templates

Decisions 35, 36. Spec: "The 14 live templates".

**Files:**
- Create: `scripts/things_repeats.py`, `internal/repeats/things.go`, `internal/repeats/things_test.go`, `internal/todos/import_repeats.go`, `internal/todos/import_repeats_test.go`
- Modify: `cmd/lifeos-admin/main.go` (subcommand `import-repeats <json> [--live]`, usage text), `cmd/lifeos-admin/main_test.go`

**Interfaces:**
- `scripts/things_repeats.py <main.sqlite>` (stdlib; opens the file read-only by `Path.as_uri()` + `?mode=ro`, as `things_export.py`): prints `{"templates": [{"uuid", "rule": <plistlib dict of rt1_recurrenceRule>, "next": rt1_nextInstanceStartDate, "reminder": reminderTime | null, "paused": rt1_instanceCreationPaused}], "instances": [{"uuid", "template": rt1_repeatingTemplate}]}` for open, untrashed templates (`rt1_recurrenceRule is not null`) and open, untrashed copies.
- `repeats.ThingsDate(v int64) string` (`year = v >> 16`, `month = (v >> 12) & 15`, `day = (v >> 7) & 31`); `repeats.ThingsTime(v int64) string` (`hour = v >> 26`, `minute = (v >> 20) & 63`, "HH:MM"); `repeats.FromThings(raw map[string]any, next string) (Rule, error)` — `fu` 16/256/8/4 → day/week/month/year; `fa` → `Every`; `of`: `wd` (0 = Sunday) → `Weekdays`; `dy` → `MonthDay = dy + 1` (−1 stays −1); `wdo` → `Nth`; `mo` → `Month = mo + 1`; `tp = 1` → the same unit and every, `MonthDay` = the day of `next` (decision 36); an end date before year 4000 (`ed`), `rc > 0`, or any other `fu`/key → error.
- `todos.ImportRepeats(ctx, pool, export ThingsRepeats, today string) (ImportResult, error)` with `ImportResult{Inserted, Skipped, Linked int}`: one transaction, `lock_timeout 5s`; each template matched on `source = 'things' and source_key = uuid and repeat_rule is not null` (no match → error, nothing written); `insert into recurrences … on conflict (todo_id) do nothing` with `source = 'things'`, `anchor_on = next`, `next_on = First(rule, next, today)`, `remind_time`, `paused`; each instance: `update todos set repeat_of = <template id> where source = 'things' and source_key = uuid and repeat_of is null`, with the `touch` trigger disabled around it (not a user edit, release 1 pattern).
- `lifeos-admin import-repeats <json> [--live]` on `LIFEOS_MIGRATE_DATABASE_URL`, with `refuseLive` and `refuseUnlessDryrun` as `backfill-things`; prints the result.

- [ ] **Step 1: Write the failing tests**
  - `TestThingsDate` (`132824576` → `2026-11-28`, `132845696` → `2027-01-01`, `132850816` → `2027-02-09`); `TestThingsTime` (`619708416` → `09:15`, `1207959552` → `18:00`, `536870912` → `08:00`).
  - `TestFromThings` (a table of the live shapes: `fu 256 fa 1 of [{wd 0}]`; `fu 256 fa 2`; `fu 256 of [{wd 6}]`; `fu 8 of [{dy 0}]`; `fu 8 of [{dy 1}]`; `fu 8 of [{dy -1}]`; `fu 8 fa 3 of [{wd 0, wdo 1}]`; `fu 4 of [{dy 0, mo 0}]`; `fu 8 fa 3 tp 1 of [{dy 23}]` with next `2027-02-09` → month day 9; refusals: `ed` = a real date, `rc 5`, `fu 2`).
  - `TestImportRepeats` (seed two templates and one copy with Things uuids; today `2026-11-30`; weekly Sunday anchored `2026-11-29` → `next_on 2026-12-06`; `remind_time` 18:00 kept; the copy's `repeat_of` set and its `updated_at` unchanged; result `{2, 0, 1}`).
  - `TestImportSecondRunChangesNothing` (result `{0, 2, 0}`, rows unchanged).
  - `TestImportUnmatchedTemplateFails` (nothing written).
  - `main_test.go` `TestImportRepeatsRefusesLivePort` (a URL on port 5432 without `--live` → error before connecting).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** Run the script once on the existing copy of the export in the scratchpad (never in the export folder) and check by eye: 14 templates, 3 instances, 7 reminders.
- [ ] **Step 4: Run** `make test` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: import the Things repeat templates with their reminder times"`

### Task 24: Repeats in the app

Feedback item 13; decisions 24, 25, 28, 32, 33. Look at `r2/15`–`20`, `24`, `25` (not 21–23: Ends is dropped).

**Files:**
- Create: `web/src/repeat.ts`, `web/src/repeat.test.ts`, `web/src/components/RepeatSheet.tsx`, `web/src/components/RepeatLine.tsx`, `e2e/repeat.spec.ts`
- Modify: `web/src/components/TodoCard.tsx` (↻ in the bar; a template's card: the repeat line, the When chip read-only with the next date and time, bar Move only), `web/src/components/TodoRow.tsx` (blue ↻ before a template's title, grey ↻ after a copy's), `web/src/screens/Upcoming.tsx` (projections in their groups; "Paused" group last; projections not selectable), `web/src/types.ts`, `web/src/api.ts` (`setRepeat`, `repeatAction`), `e2e/server/main_test.go` (seed one weekly template with a recurrence)

**Interfaces:**
- `repeatText(r: Repeat): string`: "every day", "every 3 days", "every week on Sunday", "every 2 weeks on Sunday", "every week on Sunday, Tuesday and Thursday", "every month on the 1st day", "every month on the last day", "every 3 months on the 1st Sunday", "every month on the last Friday", "every year on 1 Jan".
- `RepeatSheet {todo; open; onClose}` (16): ✕ and ✓; rows Every (17: two wheels, 1–30 × day/week/month/year), On (18–19: weekdays multi-check for a week; for a month a toggle Day / Weekday with a day wheel 1–31 + Last, or 1st–4th + Last × weekday; for a year month × day; hidden for days), Next (20: release 1's `Calendar`), Reminder (release 1's `TimeWheel`, with remove). Defaults for a plain to-do: weekly on the weekday of its date (else today's), Next = its date or today, reminder = its reminder's time. ✓ sends `setRepeat`; the card closes (the to-do became the template).
- `RepeatLine` (24): "↻ Repeat every month on the 1st day – 1 Dec, 1 Jan, 1 Feb, …" (`next_dates`); a tap opens the menu (25): Edit Rule…, Create Next Copy, Pause or Resume, Stop (Stop asks first). On a copy's card the line reads "↻ Repeats <repeatText>" and opens `/t/<repeat_of>`.

- [ ] **Step 1: Write the failing tests**
  - `repeat.test.ts`: each `repeatText` string above from its rule.
  - `e2e/repeat.spec.ts`: open an Inbox to-do → ↻ → On Wednesday → Next: the coming Wednesday → Reminder 09:00 → ✓ → it leaves the Inbox; Upcoming shows it under that day with the blue ↻ and the bell; open it → the line names "every week on Wednesday" and 3 dates; Pause → it moves to "Paused"; Resume → back; Create Next Copy → a copy with the grey ↻ appears under that day and the template moves a week on; Stop → confirm → the template is gone, the copy stays; the copy's card line opens the template link.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** `make test`, `make e2e` → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(web): make to-dos repeat and manage repeats from Upcoming"`

## Part F — ship

### Task 25: The lifeos skill

Decision 41. In another repository: commit there, do not push (release 1 ruling R7).

**Files:**
- Modify: `~/digital-data-for-lifeos/migration/skills/lifeos/SKILL.md` (branch `feat/lifeos-skill`)

- [ ] **Step 1: Edit the skill**: (a) "remind me … tomorrow at 6pm" → `start_on` = that day and `remind_at` = that time in IST; `due_on` only for "by"/"deadline" words (release 1's open question); (b) repeating to-dos: answer from `v_repeats`; never insert or update `recurrences` or set `repeat_rule`; to change a repeat, say "use the app's ↻"; (c) new to-dos need no `sort_order` (the database puts them on top); (d) a deleted area or project is `trashed`, not gone: filter `not trashed` when listing them. Keep every other rule.
- [ ] **Step 2: Check** with read-only SQL as `postgres` in a transaction that is rolled back: the insert the skill now writes for "remind me to call the bank tomorrow at 6pm" gives `start_on` tomorrow and `remind_at` `…T12:30:00Z`; `select count(*) from v_repeats` works.
- [ ] **Step 3: Commit** in that repo: `git commit -m "docs(skill): follow lifeos-admin release 2 (repeats, positions, trashed places, reminders)"`; rebuild `lifeos-skill.zip` as on 29 Nov; put it in the morning summary for Gautam to upload.

### Task 26: The release 2 dry run

**Files:**
- Create: `scripts/dryrun-r2.sh`, `scripts/checks-r2.sh`
- Modify: `README.md` (section "Release 2 go-live runbook")

**Interfaces:**
- `scripts/checks-r2.sh before|after|after --down <dir>` (read-only, as `scripts/checks.sh`: `default_transaction_read_only=on`, psql from the supabase image, the URL from `LIFEOS_CHECK_DATABASE_URL`, snapshots as mode-700 files):
  - `before`: counts (todos, checklist items, areas, projects, templates) and snapshots of `todos`, `areas`, `projects` (`to_jsonb` per row).
  - `after`: the same counts; every to-do equal to its snapshot apart from the new keys (`today_order`, `repeat_of`), and `repeat_of` set on exactly the Things copies of the JSON (3 on 30 Nov); `updated_at` unchanged everywhere; `recurrences` = the templates of the JSON (14), 7 with `remind_time`, every `next_on >= today`; every area and project has a `sort_order`; `select count(*) from v_today` and `from v_repeats` run; `new_on_top` exists.
  - `after --down`: every row equal to its `before` snapshot; no `recurrences`, no new columns.
- `scripts/dryrun-r2.sh <copy of main.sqlite>`: as `scripts/dryrun.sh` (throwaway `supabase/postgres:17.6.1.136` on 127.0.0.1:5499, random password in the environment, `trap` cleanup), but restores `pg_dump -n public -n lifeos_admin` (live is past 00004); creates schema `dryrun`; `checks-r2 before`; `migrate` (00005–00007); `python3 -I scripts/things_repeats.py` → JSON in the work dir; `import-repeats`; `checks-r2 after`; `import-repeats` again → `Inserted 0`; `migrate down` three times; `checks-r2 after --down`.

- [ ] **Step 1: Write both scripts.**
- [ ] **Step 2: Run** `scripts/dryrun-r2.sh <scratchpad copy of main.sqlite>` → every line `ok`. Record the counts in the ledger.
- [ ] **Step 3: Write the README runbook** (the steps of Task 27, with the subshell pattern of release 1: never type the live URL).
- [ ] **Step 4: Commit**: `git commit -m "feat: add the release 2 dry run and its read-only checks"`

### Task 27: Go live (no stop for Gautam)

Decision 42. Do it in one sitting, after `make test`, `make e2e` and a dry run of the same day pass on `feat/release-2`.

- [ ] **Step 1: Backup.** `docker exec supabase-db pg_dump -U supabase_admin -d postgres -n public -n lifeos_admin --no-owner -Fc > ~/backups/lifeos-before-release2-$(date +%F).dump`; check it is not empty and that `pg_restore -l` of it lists `TABLE public todos` and the `lifeos_admin` functions. Keep the release 1 binary: `cp /usr/local/bin/lifeos-admin ~/backups/lifeos-admin-release1`.
- [ ] **Step 2: Checks before.** `( set -a; . deploy/.env; set +a; export LIFEOS_CHECK_DATABASE_URL="$LIFEOS_MIGRATE_DATABASE_URL"; scripts/checks-r2.sh before <dir> )`. Numbers as the dry run's, apart from to-dos changed since.
- [ ] **Step 3: Migrate.** `( set -a; . deploy/.env; set +a; bin/lifeos-admin migrate --live )` → 00005, 00006, 00007.
- [ ] **Step 4: Import.** `python3 -I scripts/things_repeats.py <fresh scratchpad copy of main.sqlite> > <dir>/repeats.json`, then `( set -a; . deploy/.env; set +a; bin/lifeos-admin import-repeats <dir>/repeats.json --live )` → `Inserted 14, Skipped 0, Linked 3` (or the dry run's numbers).
- [ ] **Step 5: Checks after.** `scripts/checks-r2.sh after <dir>` (same subshell) → every line `ok`.
- [ ] **Step 6: Deploy.** `make install`, `sudo systemctl restart lifeos-admin`; `journalctl -u lifeos-admin -n 50` shows "listening on 127.0.0.1:8600", "listening for lifeos_changes" and the first repeats pass without error.
- [ ] **Step 7: Server-side smoke checks** (no iPhone needed): `curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8600/` → 403; `https://lifeos.neoquant.trade/` → 302; read-only SQL: `v_repeats` has 14 rows, every `next_on >= today`; a copy exists for every template whose `next_on` was today; no `ERROR` in `journalctl -u lifeos-admin --since "-10 min"`; the reminder loop logged its ticks. Wait past the next full minute and check the journal again.
- [ ] **Step 8: Rollback, only if a step above fails.** Install `~/backups/lifeos-admin-release1`, restart, then `migrate down --live` three times and `checks-r2.sh after --down <dir>`. Write what failed in the ledger and the morning summary.
- [ ] **Step 9: Record and hand over.** README: "Go-live of release 2 (date)" with the counts. Morning checklist for Gautam in the summary (only the device can show these): (1) Quick Find and Home + → New To-Do open the keyboard on the first tap; (2) Enter closes the new card and the to-do stays on top; (3) the When sheet stays open after a day; (4) one emoji per area; (5) a long press drags a row, a tap still opens it; (6) … → Select works with When, Move, Delete; (7) Home's row "Show the Today count on the app icon" → Allow → the icon shows the count; (8) Upcoming shows the 14 repeats at their next dates; (9) upload the new skill zip (Task 25). Commit: `git commit -m "docs: record the go-live of release 2"`.
