# lifeos-admin release 3b Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship the 7 feedback items of 1 Dec 2026: Quick Find order, reminder time cleared after the send, Inbox count, Gruvbox Material dark hard, icons for areas and projects, and 3 signed ntfy buttons with no body link.

**Architecture:** Two goose migrations (00009 reminders, 00010 icons). A new Go package `internal/hook` signs and checks the button links. `reminders` puts the links in the ntfy message. A route `/hook/r/{id}/{action}`, outside the Access check, calls a new `todos.Service.ReminderAction`. The web app gets colour tokens in `styles.css`, a `PlaceIcon` component and an `IconSheet` picker.

**Tech Stack:** Go (chi, pgx v5, sqlc, goose), React 19 + TypeScript + Vite + Tailwind v4, lucide-react (already installed), vitest.

**Spec:** `docs/superpowers/specs/2026-12-01-lifeos-admin-release-3b-design.md`

## Global Constraints

- Run Go tests only through `make test PKG=./internal/x ARGS="-run TestY -v"`. The Makefile sets `LIFEOS_TEST_DATABASE_URL`. Run web tests with `npm --prefix web run test -- --run <file>`.
- After a change to `queries/*.sql` or to a migration that sqlc reads, run `make generate`. Never commit `internal/store` (generated, git-ignored), `web/dist`, `deploy/.env`, `.reference/` or `e2e/.token`.
- Commits: conventional format, one concern per commit, with these trailer lines:
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` and
  `Claude-Session: https://claude.ai/code/session_019P3iL3hg4MfrokmAA3F7Tb`.
- Never touch the live database. Migrations run against test databases only. Claude runs the live deploy (Task 10).
- Every migration starts with `set local lock_timeout = '5s';` in Up and in Down, as 00001–00008 do.
- IST (Asia/Kolkata, +05:30, no daylight saving) is the only time zone. `todos.Today(now)` gives the IST date.
- Palette (Gruvbox Material, dark, hard, foreground "material"): bg_dim `#141617`, bg0 `#1d2021`, bg1 `#282828`, bg3 `#3c3836`, bg5 `#504945`, bg_visual_blue `#2e3b3b`, bg_visual_red `#442e2d`, fg0 `#d4be98`, fg1 `#ddc7a1`, grey0 `#7c6f64`, grey1 `#928374`, grey2 `#a89984`, red `#ea6962`, orange `#e78a4e`, yellow `#d8a657`, green `#a9b665`, aqua `#89b482`, blue `#7daea3`, purple `#d3869b`.
- Icon colour names: exactly `red`, `orange`, `yellow`, `green`, `aqua`, `blue`, `purple`, `grey` (grey draws grey1).
- Button labels, exactly and in this order: `Done`, `In 1 hour`, `Tomorrow 9:00`. URL actions, in the same order: `done`, `hour`, `tomorrow`.
- No `Click` header on the ntfy message.
- `/hook/r/{id}/{action}` is the only route outside `Check.Require`.

## Review Focus

1. "In 1 hour" tapped at 23:30 IST → `start_on` is tomorrow's date and the reminder is at 00:30 tomorrow (Task 5 test).
2. "Tomorrow 9:00" on a to-do whose deadline has passed → the to-do leaves Today (`due_handled = due_on`, through `when`) (Task 5 test).
3. A valid signature for an id that is a repeat template, trashed, done, or not in the table → no change, 200 for stale, 404 for a missing id, and never a 500 (Task 5 test).
4. Names: `🛒 Errands` → `Errands` with no icon; `Work` is unchanged; a name that is only an emoji (`🛒`) keeps its name, because an empty name is not allowed (Task 7 test).
5. A tampered `n`, `id` or action, or an action outside the 3 → 403 or 404, and nothing changes (Task 4 and Task 5 tests).

---

### Task 1: Quick Find order

**Files:**
- Modify: `internal/todos/service.go:385-395` (`Search`)
- Test: `internal/todos/service_test.go`

**Interfaces:** `func (s *Service) Search(ctx context.Context, q string) ([]Todo, error)`. The signature does not change.

- [ ] **Step 1: Write the failing test `TestSearchOrdersOpenDoneCanceled`.** Seed matches for "milk":
  - open A (created 1 Nov) and open B (created 2 Nov);
  - done C (done_at 3 Nov) and done D (done_at 5 Nov);
  - canceled E (done_at 4 Nov);
  - a trashed match and a repeat-template match, which must not come back.

  Assert the ids come back in this order: `[B, A, D, C, E]`.
- [ ] **Step 2: Write the failing test `TestSearchLimitFillsWithOpenFirst`.** Seed 50 open matches and 1 done match. Assert 50 rows, all open.
- [ ] **Step 3: Run `make test PKG=./internal/todos ARGS="-run TestSearch -v"`.** Expected: FAIL. E is missing, and the order is wrong.
- [ ] **Step 4: Change the query.** Use `status in ('open','done','canceled')` and
  `order by case t.status when 'open' then 0 when 'done' then 1 else 2 end, case when t.status = 'open' then t.created_at end desc, t.done_at desc nulls last, t.id desc limit 50`.
- [ ] **Step 5: Run the tests again.** Expected: PASS.
- [ ] **Step 6: Commit** `feat(search): open, then done, then canceled`.

### Task 2: Inbox count on Home

**Files:**
- Modify: `web/src/screens/Home.tsx:65`
- Test: `web/src/screens/Home.test.tsx` (create, in the style of `ListScreen.test.tsx`)

- [ ] **Step 1: Write the failing test.** With sidebar data `{ today: 3, inbox: 5 }`, the Inbox link has the text `5`. With `inbox: 0`, the Inbox link has no number.
- [ ] **Step 2: Run** `npm --prefix web run test -- --run src/screens/Home.test.tsx`. Expected: FAIL.
- [ ] **Step 3: Implement.** Show `data.inbox` on the `inbox` row, with the same element and class as the Today count. Hide it when the count is 0.
- [ ] **Step 4: Run the test.** Expected: PASS.
- [ ] **Step 5: Commit** `feat(home): inbox count`.

### Task 3: The send clears the reminder time

**Files:**
- Create: `migrations/00009_reminder_buttons.sql`
- Modify: `internal/reminders/reminders.go` (`Reminder`, `Tick`, `recordSent`)
- Test: `migrations/reminders_test.go` (create, in the style of `migrations/lists_test.go`), `internal/reminders/reminders_test.go`

**Interfaces:**
- Produces: `reminders.Reminder` gains `Notified time.Time`. Tick sets it to the `now` that it writes into `notified_at`, before it calls `Send`. Task 4 reads it.

- [ ] **Step 1: Write the failing migration tests** in `migrations/reminders_test.go`:
  - `TestSendKeepsNotifiedWhenRemindCleared`: `update todos set remind_at = null, notified_at = X`. Then `notified_at = X`.
  - `TestNewRemindClearsNotified`: from notified X, set `remind_at` to a new time. Then `notified_at` is null.
  - `TestWhenOrListChangeClearsNotified`: from notified X, a change of `start_on` gives null. From notified X again, a change of `list` to `someday` gives null.
  - `TestBackfillClearsSentReminders`: before Up, a row with `notified_at` and `remind_at` set, and a row with only `remind_at` set. After Up, the first has `remind_at` null and the same `notified_at`. The second is unchanged.
- [ ] **Step 2: Write the migration.** Up:
  1. `create or replace function lifeos_admin.clear_notified_on_remind_change()`. It sets `new.notified_at := null` when `(new.remind_at is not null and new.remind_at is distinct from old.remind_at) or new.start_on is distinct from old.start_on or new.list is distinct from old.list`.
  2. `update public.todos set remind_at = null where notified_at is not null and remind_at is not null;`

  Down: restore the 00002 function body (clear when `new.remind_at is distinct from old.remind_at`). The backfill is not undone; write a comment that says so.
- [ ] **Step 3: Run** `make test PKG=./migrations ARGS="-run 'Notified|Backfill' -v"`. Expected: PASS.
- [ ] **Step 4: Write the failing Tick tests** in `internal/reminders/reminders_test.go`:
  - `TestTickClearsRemindAt`: after a sent reminder, `remind_at` is null and `notified_at = now`. The fake sender saw `Reminder.Notified == now`.
  - `TestTickTooLateClearsRemindAt`: the `maxLate` path gives the same state.
  - `recordSent` also clears `remind_at`. Extend the existing failed-tick test, if there is one; else add `TestRecordSentClearsRemindAt`.
- [ ] **Step 5: Implement.** Both updates set `notified_at = $1, remind_at = null`. Set `r.Notified = now` before `s.Send`.
- [ ] **Step 6: Run** `make test PKG=./internal/reminders`. Expected: PASS. `TestConcurrentTicksSendOnce` is a known timing flake on the Pi; run it once more before you call it a failure.
- [ ] **Step 7: Commit** in two commits:
  1. `feat(db): sent reminders keep notified_at, lose their time`;
  2. `feat(reminders): clear the time at the send`.

### Task 4: Signed button links in the ntfy message

**Files:**
- Create: `internal/hook/hook.go`, `internal/hook/hook_test.go`
- Modify: `internal/reminders/ntfy.go`, `internal/reminders/ntfy_test.go`, `cmd/lifeos-admin/main.go`, `cmd/lifeos-admin/main_test.go`, `deploy/.env.example`, `deploy/lifeos-admin.service` (comment lists env names)

**Interfaces (produces):**
```go
package hook
var Actions = []string{"done", "hour", "tomorrow"}
func Sign(key []byte, id int64, action string, notified int64) string // base64url (no padding) HMAC-SHA256 of "{id}|{action}|{notified}"
func Valid(key []byte, id int64, action string, notified int64, sig string) bool // hmac.Equal
func URL(publicURL string, key []byte, id int64, action string, notified int64) string
// URL → publicURL + "/hook/r/{id}/{action}?n={notified}&s={sig}"
func ParseKey(hexKey string) ([]byte, error) // exactly 32 bytes from 64 hex chars, else error
```
`reminders.NewNtfy(baseURL, topic, token, publicURL string, hookKey []byte) Sender`

- [ ] **Step 1: Write the failing tests** in `hook_test.go`:
  - `Sign` is the same for the same input;
  - `Valid` is true for its own signature;
  - `Valid` is false when one of `id`, `action`, `notified` or `key` differs;
  - `Valid` is false for an empty signature;
  - `URL` has the exact form above;
  - `ParseKey` rejects 63 or 66 hex chars and non-hex input.
- [ ] **Step 2: Implement `internal/hook`.** Run `make test PKG=./internal/hook`. Expected: PASS.
- [ ] **Step 3: Change `TestNtfyRequest`.** Assert:
  - no `Click` header;
  - `Title: Reminder`;
  - the body is the title;
  - an `Actions` header equal to `http, Done, <URL done>, method=POST, clear=true; http, In 1 hour, <URL hour>, method=POST, clear=true; http, Tomorrow 9:00, <URL tomorrow>, method=POST, clear=true`, where each `<URL …>` is `hook.URL(publicURL, key, 42, action, r.Notified.Unix())`.

  The ntfy short header format splits fields on `,` and actions on `;`. The URLs hold neither.
- [ ] **Step 4: Implement it in `ntfy.Send`.** Run `make test PKG=./internal/reminders`. Expected: PASS.
- [ ] **Step 5: Wire it in `main.go`.**
  - Add `LIFEOS_HOOK_KEY` to `requireEnv`.
  - Parse it with `hook.ParseKey`. On an error, return `fmt.Errorf("LIFEOS_HOOK_KEY: %w", err)`, and do not print the key.
  - Pass the key to `NewNtfy`.
  - Keep the `[]byte` for Task 5 (`web.Deps.HookKey`).
  - Update `main_test.go`, which holds the env name lists.
  - Add `LIFEOS_HOOK_KEY=` with a comment to `deploy/.env.example`: "64 hex chars: `openssl rand -hex 32`. Also in Supabase Vault as lifeos_hook_key".
- [ ] **Step 6: Run** `make test PKG=./cmd/... ` and `go build ./...`. Expected: PASS.
- [ ] **Step 7: Commit** in two commits:
  1. `feat(hook): signed reminder links`;
  2. `feat(reminders): Done, In 1 hour, Tomorrow 9:00 buttons, no body link`.

### Task 5: The button endpoint

**Files:**
- Create: `internal/todos/hook.go`, `internal/todos/hook_test.go`, `internal/web/hook.go`, `internal/web/hook_test.go`
- Modify: `internal/web/router.go` (`Deps`, `NewRouter`), `cmd/lifeos-admin/main.go`

**Interfaces:**
- Consumes: `hook.Valid`, `hook.Actions` (Task 4).
- Produces:
  ```go
  // ReminderAction runs one button of a sent reminder, in one transaction.
  // It returns acted=false (no error) when the guard fails. It returns
  // ErrNotFound when no to-do has that id, and ErrInvalid for an unknown action.
  func (s *Service) ReminderAction(ctx context.Context, id int64, action string, notified time.Time) (acted bool, err error)
  ```
  The `web.Deps` field is `HookKey []byte`.

- [ ] **Step 1: Write the failing service tests** in `internal/todos/hook_test.go`. Use a fixed `now` from `NewService(pool, func() time.Time { return now })`.
  1. **done:** status becomes `done`. A second call returns `acted=false`, and `done_at` is unchanged.
  2. **hour at 14:10 IST:** `start_on` = today and `remind_at` = 15:10 IST. `notified_at` is null after the call, so a second call returns false.
  3. **hour at 23:30 IST:** `start_on` = tomorrow and `remind_at` = 00:30 IST tomorrow.
  4. **tomorrow:** `start_on` = tomorrow, `remind_at` = 09:00 IST tomorrow, and `list = anytime`.
  5. **tomorrow on a to-do with `due_on` = yesterday:** `due_handled = due_on`, and the to-do is not in `list_today(today)`.
  6. **Stale cases:**
     - `notified` differs from `notified_at`;
     - `remind_at` is not null;
     - status is `done`;
     - `trashed`;
     - a repeat template.

     Each returns `acted=false` and changes no column.
  7. **Errors:** an unknown id gives `ErrNotFound`. Action `"snooze"` gives `ErrInvalid`.

  The cut "to the minute" drops the seconds: 14:10:45 + 1 h gives 15:10.
- [ ] **Step 2: Implement `ReminderAction`.** In one transaction:
  1. `select … for update` the to-do.
  2. Check the guard: `notified_at = notified` (compare in Unix seconds), `remind_at is null`, `status = 'open'`, `not trashed`, `repeat_rule is null`.
  3. Apply the actions through `s.act(ctx, tx, id, a, now, false)`, one call per action:
     - `done` → `{type:"complete"}`.
     - `hour` → `at := now.In(ist).Truncate(time.Minute).Add(time.Hour)`. Then `{type:"when",kind:"date",date:at's IST date}`, then `{type:"remind",time:at's "15:04"}`.
     - `tomorrow` → `{type:"when",kind:"date",date:tomorrow}`, then `{type:"remind",time:"09:00"}`.

  `when` always runs before `remind`. `remind` places the reminder on `start_on` when that is after today.
- [ ] **Step 3: Run** `make test PKG=./internal/todos ARGS="-run TestReminderAction -v"`. Expected: PASS.
- [ ] **Step 4: Write the failing HTTP tests** in `internal/web/hook_test.go`:
  - `POST /hook/r/{id}/done?n=…&s=<valid>` with no Access header gives 200, and the to-do is done;
  - a bad `s` gives 403;
  - a missing `n` or `s` gives 403;
  - a non-number `n` gives 403;
  - a valid signature for action `snooze` gives 404 (the route accepts only `hook.Actions`; check before the signature);
  - an unknown id with a valid signature gives 404;
  - a stale call gives 200;
  - `GET` gives 405;
  - `GET /api/sidebar` with no Access header still gives 403, so `TestNoTokenGets403` stays green;
  - `/hookx` and `/hook/other` with no Access header give 403 (they stay behind Access).
- [ ] **Step 5: Implement it.**
  - `internal/web/hook.go`: one handler. It logs with slog at info level: `"hook"`, id, action, `acted` (true/false). It never logs `s`.
  - `NewRouter` builds an outer chi router:
    - `outer.Post("/hook/r/{id}/{action}", h)`;
    - `outer.Mount("/", d.Check.Require(inner))`.
  - The inner router keeps every existing route.
  - Pass `HookKey` from `main.go`.
- [ ] **Step 6: Run** `make test PKG=./internal/web`. Expected: PASS.
- [ ] **Step 7: Commit** in two commits:
  1. `feat(todos): reminder button actions with a one-tap guard`;
  2. `feat(web): /hook route outside Access`.

### Task 6: Gruvbox Material dark hard

**Files:**
- Modify: `web/src/styles.css`, every `web/src/**/*.tsx` and `*.ts` with a hex literal (171 uses, 50 distinct), `web/index.html` (theme-color), `web/public/manifest.webmanifest` (`background_color`, and `theme_color` if present)
- Test: `web/src/palette.test.ts` (create)

**Interfaces (produces):** Tailwind v4 tokens in `@theme`, one per palette entry in Global Constraints. Each is named `--color-<token>` with `_` written as `-`: `--color-bg-dim`, `--color-bg0`, `--color-bg1`, `--color-bg3`, `--color-bg5`, `--color-bg-visual-blue`, `--color-bg-visual-red`, `--color-fg0`, `--color-fg1`, `--color-grey0`, `--color-grey1`, `--color-grey2`, `--color-red`, `--color-orange`, `--color-yellow`, `--color-green`, `--color-aqua`, `--color-blue`, `--color-purple`. Classes are `bg-bg0`, `text-fg0` and so on. In JS, use `'var(--color-blue)'`. Task 8 uses these names.

- [ ] **Step 1: Write the failing test `palette.test.ts`.** It reads every file under `web/src` except `styles.css` and `*.test.*` (with `import.meta.glob('./**/*.{ts,tsx}', { query: '?raw', eager: true })`). It expects no match of `/#[0-9a-fA-F]{3,8}\b/`, and it names the file and the match when one is found. It also expects `index.html` and the manifest to hold `#1d2021`. Read those two with `fs` from `__dirname/..`.
- [ ] **Step 2: Run** `npm --prefix web run test -- --run src/palette.test.ts`. Expected: FAIL, with the list of files.
- [ ] **Step 3: Add the tokens to `styles.css`.** Set `html, body, #root` to background `var(--color-bg0)` and colour `var(--color-fg0)`.
- [ ] **Step 4: Replace each hex value.** Use the role mapping in spec section 4 (table "Use" column):
  - near-black backgrounds → bg0;
  - card and sheet greys → bg1;
  - pressed and input greys → bg3;
  - borders and rings → bg5;
  - white-ish text → fg0, titles → fg1;
  - mid greys → grey2, grey1 or grey0, by lightness;
  - each Things accent → its Gruvbox accent: Inbox blue, Today yellow, Upcoming red, Anytime aqua, Someday orange, Logbook green, Trash grey1, deadline red, done checkbox green, links and primary buttons blue, Repeating blue;
  - text on a filled accent button → bg0;
  - `white/10`-style alpha classes may stay.
- [ ] **Step 5: Run** `make test` (all Go and web tests). Expected: PASS. `ListScreen` Logbook is a known flake; run it again once.
- [ ] **Step 6: Check the result.** Run `make build`. Then run `npx playwright screenshot` (or the e2e server, as in earlier releases) on Home, Today, a to-do card and the When sheet. Open the screenshots, and check that no old blue or black is left and that text is readable.
- [ ] **Step 7: Commit** `feat(ui): Gruvbox Material dark hard palette`.

### Task 7: Icons in the database and the API

**Files:**
- Create: `migrations/00010_place_icons.sql`, `migrations/icons_test.go`
- Modify: `queries/sidebar.sql`, `internal/todos/service.go` (`Area`, `Project`, sidebar and area page), `internal/todos/places.go` (`areaCols`, `projectCols`, scans, `PlaceAction`, `ActArea`, `ActProject`), `internal/todos/places_test.go`, `internal/web/api_test.go`

**Interfaces (produces):**
- Go `Area`: drop `Emoji`; add `Icon *string \`json:"icon"\`` and `IconColor *string \`json:"icon_color"\``. Do the same for `Project`.
- `PlaceAction` gains `Icon *string \`json:"icon"\`` and `Color *string \`json:"color"\``. Type `"icon"` works for both areas and projects. A null `Icon` sets both columns to null. Otherwise it sets `icon = Icon` and `icon_color = coalesce(Color, current icon_color, default)`, where the default is `aqua` for an area and `blue` for a project. A bad format gives `ErrInvalid` (HTTP 400): icon `^[a-z0-9-]{1,40}$`, and a colour outside the 8 names.
- The JSON of areas and projects everywhere has `icon` and `icon_color` (null or string), and no `emoji`.

- [ ] **Step 1: Write the failing migration tests** in `migrations/icons_test.go`. Seed these names before Up, with `areas.emoji` set as live does:
  - areas: `⏳ Productivity`, `🏍️ Bike`, `👨‍💻 Personal`, `🛒 Errands`, `Work`, `🛒`;
  - project: `📖 Reading Goal`.

  After Up:
  - `Productivity` has `hourglass`/`yellow`;
  - `Bike` has `motorbike`/`red`;
  - `Personal` has `user`/`blue`;
  - `Errands` has null/null;
  - `Work` is unchanged and has null;
  - `🛒` keeps its name and has null;
  - `Reading Goal` has `book-open`/`orange`;
  - `areas.emoji` no longer exists;
  - `update areas set icon_color = 'pink'` fails;
  - `update areas set icon = 'Bad Name'` fails;
  - Down adds `emoji` back (null) and drops `icon` and `icon_color`.
- [ ] **Step 2: Write `00010_place_icons.sql`.** Up:
  1. Add `icon text` and `icon_color text` to both tables, with the two checks from the spec.
  2. Map and strip, for each of `public.areas` and `public.projects`:

     ```sql
     with m(prefix, icon, color) as (values
       ('⏳','hourglass','yellow'), ('♟️','crown','purple'), ('🍿','popcorn','red'),
       ('🎸','guitar','orange'), ('🏍️','motorbike','red'), ('🏠','house','aqua'),
       ('👨‍💻','user','blue'), ('💪','heart-pulse','red'), ('💰','wallet','green'),
       ('💻','code','blue'), ('💾','cpu','aqua'), ('📈','trending-up','green'),
       ('📚','book-open','yellow'), ('🟣','circle','purple'), ('🎓','graduation-cap','yellow'),
       ('📖','book-open','orange'), ('🟢','circle','green'))
     update public.areas a set icon = m.icon, icon_color = m.color
     from m where a.name like m.prefix || ' %';
     ```

     Then strip every leading run of non-alphanumeric, non-space characters and the spaces after it, but only where something is left:
     `update … set name = regexp_replace(name, '^[^[:alnum:][:space:]]+[[:space:]]+', '') where name ~ '^[^[:alnum:][:space:]]+[[:space:]]+[[:alnum:]]';`
  3. `alter table public.areas drop column emoji;`

  Down:
  1. Add `areas.emoji text` back.
  2. Drop the 4 columns, with their checks.
  3. Leave the names unchanged, and write a comment: "the backup has the old names".

  Write the emoji in the file as UTF-8 exactly as above. The live names use these exact sequences, with U+FE0F after ♟ and 🏍 and the ZWJ in 👨‍💻.
- [ ] **Step 3: Run** `make generate`, then `make test PKG=./migrations ARGS="-run Icon -v"`. Expected: PASS.
- [ ] **Step 4: Write the failing service and API tests.**
  - `ActArea(id, {type:"icon", icon:"house", color:"aqua"})` stores both.
  - The same with `icon: null` clears both.
  - `icon:"house"` with no colour on an area with no colour stores `aqua`. On a project, it stores `blue`.
  - `color:"pink"` gives `ErrInvalid`.
  - `GET /api/sidebar` JSON has `icon` and `icon_color` on areas and projects, and no `emoji` key.
  - `POST /api/areas/{id}/actions` with an unknown key still gives 400.
- [ ] **Step 5: Implement it.**
  - Update `queries/sidebar.sql` (select `icon, icon_color`; drop `emoji`), the column constants, the scans and the action cases.
  - Run `make generate`.
- [ ] **Step 6: Run** `make test PKG=./internal/...`. Expected: PASS.
- [ ] **Step 7: Commit** in two commits:
  1. `feat(db): icons for areas and projects, emoji mapped and removed`;
  2. `feat(api): icon action, icon fields`.

### Task 8: Icons in the web app

**Files:**
- Create: `web/src/icons.ts`, `web/src/icons.test.ts`, `web/src/components/PlaceIcon.tsx`, `web/src/components/IconSheet.tsx`, `web/src/components/IconSheet.test.tsx`
- Modify:
  - `web/src/api.ts` (types `Area` and `Project`, `actArea` and `actProject` action types);
  - `web/src/screens/Home.tsx` (lines 26 and 106);
  - `web/src/screens/AreaScreen.tsx` (25, 41);
  - `web/src/screens/ProjectScreen.tsx` (20);
  - `web/src/components/PlaceHeader.tsx` (12–14), `MoveSheet.tsx` (8, 34), `NewMenu.tsx` (49), `NewPlaceSheet.tsx`, `PlaceMenu.tsx`;
  - every test fixture with `emoji:`.
- Delete: `e2e/emoji.spec.ts`

**Interfaces:**
- Consumes: the colour tokens (Task 6) and the API fields and action (Task 7).
- Produces:
  ```ts
  // icons.ts
  export type IconColor = 'red'|'orange'|'yellow'|'green'|'aqua'|'blue'|'purple'|'grey'
  export const ICON_COLORS: IconColor[] // in this order
  export const colorVar = (c: IconColor) => string // 'var(--color-red)'…, grey → 'var(--color-grey1)'
  export const ICONS: { name: string; Icon: LucideIcon; words: string }[] // about 120, static imports
  export function findIcons(query: string): typeof ICONS // case-insensitive match on name or words; '' → all
  // PlaceIcon.tsx
  export function PlaceIcon(p: { kind: 'area'|'project'; icon?: string|null; color?: string|null; size: number }): JSX.Element
  // IconSheet.tsx
  export function IconSheet(p: { kind: 'area'|'project'; icon: string|null; color: string|null; onPick: (icon: string|null, color: IconColor|null) => void; onClose: () => void }): JSX.Element
  ```

- [ ] **Step 1: Write the failing tests.** In `icons.test.ts`:
  - every name is unique and matches `^[a-z0-9-]+$`;
  - every one of the 15 distinct map icons from Task 7 is in `ICONS`: `hourglass`, `crown`, `popcorn`, `guitar`, `motorbike`, `house`, `user`, `heart-pulse`, `wallet`, `code`, `cpu`, `trending-up`, `book-open`, `circle`, `graduation-cap`;
  - `findIcons('money')` includes `wallet`;
  - `findIcons('')` returns all of them;
  - `ICONS.length` is between 100 and 140.

  In `IconSheet.test.tsx`:
  - a tap on an icon calls `onPick('house', <selected colour>)`;
  - a tap on a colour dot with an icon set calls `onPick(icon, 'red')`;
  - "Remove icon" shows only when `icon` is set, and it calls `onPick(null, null)`;
  - typing "money" in the search field leaves `wallet` in the grid and removes `house`.
- [ ] **Step 2: Run the tests.** Expected: FAIL.
- [ ] **Step 3: Implement `icons.ts`.**
  - The curated list has about 120 Lucide icons for life areas and projects: home, health, money, work, travel, people, learning, hobbies, music, sport, tools, vehicles, nature, food and tech.
  - Each icon has a few English search words.
  - Use only static named imports from `lucide-react`.
- [ ] **Step 4: Implement `PlaceIcon`.**
  - With a known `icon`, it draws that icon with stroke width 1.75 in `colorVar(color ?? default)`.
  - Otherwise, an area draws `Box` in aqua, and a project draws `Circle` (strokeWidth 2) in blue.
  - Unknown names fall back to the default.
- [ ] **Step 5: Implement `IconSheet`.** Use the existing `Sheet` component:
  1. a search input;
  2. a grid of icon buttons, each with an `aria-label` of its name;
  3. 8 colour dot buttons, each with an `aria-label` of its colour name;
  4. "Remove icon" when one is set.

  The selected colour starts at `color ?? (kind === 'area' ? 'aqua' : 'blue')`.
- [ ] **Step 6: Wire it in.**
  - Replace each `Box` and `Circle` in the files listed above with `PlaceIcon`, passing the item's `icon` and `icon_color`. Keep the current sizes.
  - `PlaceMenu` gets an item `Icon…`, which opens `IconSheet` and sends `{type:'icon', icon, color}` through `actArea` or `actProject`.
  - `NewPlaceSheet` gets an icon button left of the name field. It opens `IconSheet` and keeps the choice in state. After the create call, it sends the icon action when one was picked.
  - Remove every `emoji` use.
- [ ] **Step 7: Run** `make test` and `make build`. Expected: PASS. Check a screenshot of Home and an area page.
- [ ] **Step 8: Commit** in two commits:
  1. `feat(ui): place icons and picker`;
  2. `chore(e2e): drop emoji spec`.

### Task 9: Docs and the lifeos skill

**Files:**
- Modify: `README.md` ("First deploy" and a new "Release 3b" runbook part), `~/digital-data-for-lifeos/migration/skills/lifeos/SKILL.md` (a different repo, branch `master`)

- [ ] **Step 1: README.**
  - Under "First deploy", add the Access application "LifeOS hook" (path `lifeos.neoquant.trade/hook`, policy Bypass, Everyone).
  - Add the cloudflared ingress rule before the current one:

    ```yaml
    - hostname: lifeos.neoquant.trade
      path: ^/hook/
      service: http://127.0.0.1:8600
    ```

  - Add `LIFEOS_HOOK_KEY` to the `make run` env list.
  - Add the smoke check: `curl -s -o /dev/null -w '%{http_code}' -X POST 'https://lifeos.neoquant.trade/hook/r/1/done?n=1&s=x'` gives `403` from the app, and `/` still gives `302`.
- [ ] **Step 2: SKILL.md.**
  - The `areas` row: no `emoji` column; names have no emoji (for example `Bike`, `Health`, `BFHL`); `icon` and `icon_color` exist, and Claude never writes them unless asked.
  - Fix every example that names `🏠 Home` or other emoji names.
  - The `todos` row: after the app sends a reminder, `remind_at` is null and `notified_at` is set. "Reminded to-dos" = `notified_at is not null`.
  - Run `grep -n "emoji\|🏠\|💪\|🏍" SKILL.md`. Expected: no hits that describe the old names.
- [ ] **Step 3: Commit.** README: `docs(readme): hook route and release 3b`. Skill repo: `docs(skill): no emoji names, reminder time cleared after send`.

### Task 10: Deploy (controller, not a subagent)

- [ ] 1. `make test` on the merged branch. Then `make build`.
- [ ] 2. Run `openssl rand -hex 32` into `deploy/.env` as `LIFEOS_HOOK_KEY`, without printing it. Store the same key in Supabase Vault as `lifeos_hook_key` with `vault.create_secret`.
- [ ] 3. Use the Cloudflare API token from Vault, as in release 1:
  - create the Access application "LifeOS hook" with a Bypass/Everyone policy;
  - add the ingress rule to `/etc/cloudflared/config.yml`, after a backup copy;
  - restart cloudflared;
  - check that the bad-signature POST gives 403 and that `/` gives 302.
- [ ] 4. Deploy:
  1. `sudo systemctl stop lifeos-admin`;
  2. `pg_dump` to `~/backups/lifeos-before-release3b-2026-12-01.dump`;
  3. copy the binary to `~/backups/lifeos-admin-release3a`;
  4. `( set -a; . deploy/.env; set +a; bin/lifeos-admin migrate --live )`. Expected: 00009 and 00010 applied;
  5. `make install`;
  6. start the service.
- [ ] 5. Read-only checks on live:
  - no area or project name starts with a non-alphanumeric character, except names that are only an emoji;
  - 19 rows have `icon`;
  - no open to-do has both `notified_at` and `remind_at`;
  - the counts of to-dos, areas and projects are unchanged.

  Then run curl smoke checks: local 403 and public 302. Read the journal.
- [ ] 6. Send one real test reminder: set `remind_at` = now + 1 min on a test to-do through the API. Check that the journal says sent, and that the message has the 3 buttons. Then trash the test to-do.
- [ ] 7. Merge `feat/release-3b` into `main` (fast-forward). Do not push: a push needs Gautam's request. Rebuild the skill zip. Update the memory file `lifeos-admin.md`. Write the summary for Gautam.
