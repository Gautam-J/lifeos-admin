# lifeos-admin Release 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Things-3-style web app for Gautam's to-dos in Supabase, at `https://lifeos.neoquant.trade`, that replaces Things 3 on his iPhone.

**Architecture:** One Go binary (`lifeos-admin`) behind Cloudflare Access serves a React app (embedded static files) and a JSON API. It talks to the Supabase Postgres directly with pgx as role `lifeos_admin`, forwards Postgres `NOTIFY` events to the app as Server-Sent Events, and sends due reminders to ntfy. The list rules live in SQL functions, so Claude (through SQL views) and the app agree.

**Tech Stack:** Go 1.27, chi v5, pgx v5, sqlc 1.31.1, goose v3; React 19 + TypeScript + Vite, Tailwind CSS v4, TanStack Query v5, React Router v7 (library mode), vaul (bottom sheets), lucide-react (icons), Vitest; Playwright (end-to-end, Chromium with iPhone emulation); Python 3 stdlib (one export script).

**Spec:** `docs/superpowers/specs/2026-11-29-lifeos-admin-design.md` (approved 2026-11-29). Read it before any task. Reference screenshots of Things on iOS: `.reference/things-ios/*.png` (git-ignored; personal data, never commit).

**Pattern to copy:** `~/excalidraw-canvas` (Access check, test database helper, Makefile, systemd unit, e2e server). Copy code from it where a task says so; keep its comments' style.

## Global Constraints

- Listen on `127.0.0.1:8600` only. Hostname `lifeos.neoquant.trade`.
- Every request passes the Access check (`Cf-Access-Jwt-Assertion`, team `aged-breeze-aafb`, audience from `LIFEOS_AUD`). The server does not start without `CF_ACCESS_TEAM` and `LIFEOS_AUD`.
- Env of `serve`: `LIFEOS_DATABASE_URL` (role `lifeos_admin`), `CF_ACCESS_TEAM`, `LIFEOS_AUD`, `LIFEOS_NTFY_URL` (default `http://127.0.0.1:2586`), `LIFEOS_NTFY_TOPIC` (default `lifeos-reminders`), `LIFEOS_NTFY_TOKEN`, `LIFEOS_PUBLIC_URL` (default `https://lifeos.neoquant.trade`). Env of `migrate` and `backfill-things`: `LIFEOS_MIGRATE_DATABASE_URL` (role `supabase_admin`). Tests: `LIFEOS_TEST_DATABASE_URL` (server `postgres-test` of pi-infra, port 5433).
- "Today" is the date in `Asia/Kolkata`. Go imports `time/tzdata`. Dates cross the API as `"YYYY-MM-DD"` strings; instants as RFC 3339 in UTC.
- Role `lifeos_admin` never gets `DELETE` on `todos`. No route deletes a to-do.
- Lists never show a repeat template (`repeat_rule is not null`).
- No service worker. Vite's hashed files under `/assets/` get `Cache-Control: public, max-age=31536000, immutable`; `index.html` gets `Cache-Control: no-cache`. (This removes risk 2 of the spec.)
- No key, password or Supabase URL in the browser. The browser talks only to its own origin.
- Do not touch the live database before Task 15. Every test uses `postgres-test` or the dry-run container.
- Commits: conventional (commitizen) format, one concern per commit, with the attribution lines of the session. Never commit `.reference/`, `deploy/.env`, `web/dist/`, `internal/store/` (generated) or Things data.

## Review Focus

1. **IST midnight.** At 2026-11-29T19:00:00Z it is 00:30 on 30 Nov in IST: Today must use 2026-11-30, and a to-do with `start_on = 2026-11-30` is in Today, not Upcoming. → `TestListsUseISTDate` in Task 6.
2. **Other writers.** The iOS Shortcut inserts `{title}` as `anon`; Claude with the old skill writes both `area_id` and `project_id`. Neither may fail. → `TestShortcutInsertStillWorks`, `TestBothLinksClearArea` in Task 4.
3. **A reminder is sent once.** Two ticks that run at the same time (or a restart during a send) must not post the same reminder twice. → `TestConcurrentTicksSendOnce` in Task 10.
4. **Blank titles.** A title of only spaces (create or edit) is refused with 400, and the old title stays. → rows in `testdata/actions.json` (Task 7) and `TestCreateRejectsBlankTitle` (Task 8).
5. **The server refuses an optimistic change** (network drop, 500). The screen goes back to the old state and shows a short message. → `rollback.spec.ts` in Task 14.

---

### Task 1: Server skeleton, Access check, app shell

**Files:**
- Create: `go.mod` (`module github.com/Gautam-J/lifeos-admin`, `go 1.27`), `cmd/lifeos-admin/main.go`, `cmd/lifeos-admin/main_test.go`
- Create (copy from canvas, rename package paths): `internal/access/{access.go,access_test.go,export_test.go}`, `internal/testaccess/testaccess.go`
- Create: `internal/events/hub.go`, `internal/events/hub_test.go`
- Create: `internal/web/router.go`, `internal/web/router_test.go`
- Create: `web/` (Vite React TS app): `package.json`, `vite.config.ts`, `tsconfig.json`, `index.html`, `public/manifest.webmanifest`, `public/apple-touch-icon.png` (180×180), `src/main.tsx`, `src/App.tsx`, `src/styles.css`, `web/embed.go`
- Create: `Makefile`, `README.md`; modify `.gitignore` (add `web/dist/`, `web/node_modules/`, `bin/`, `internal/store/`, `deploy/.env`)

**Interfaces:**
- Produces:
  - `events.Change{Table string \`json:"table"\`; ID int64 \`json:"id"\`; Op string \`json:"op"\`}`
  - `events.NewHub(heartbeat time.Duration) *events.Hub`; `(*Hub).Publish(c Change)`; `(*Hub).Subscribe() (<-chan Change, func())`; `(*Hub).ServeHTTP(w, r)` (SSE: `event: change` + JSON data per Change; `event: ping` + `data: {}` every `heartbeat` (an event, not a comment, so the app can count it); headers `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`; flush after each write).
  - `web.Deps{Check *access.Check; Static fs.FS; Events *events.Hub}` (later tasks add fields) and `web.NewRouter(d web.Deps) http.Handler`.
  - `webui.Dist() fs.FS` in `web/embed.go` (package `webui`, `//go:embed all:dist`, returns the `dist` sub-FS).
  - `main`: subcommands `serve` and `migrate` (migrate is a stub that exits with "no migrations yet" until Task 3); `requireEnv` copied from canvas.

- [ ] **Step 1: Write the failing tests**
  - `internal/events/hub_test.go`:
    - `TestHubDeliversToEverySubscriber`: two subscribers, one `Publish`, both receive the same `Change`.
    - `TestUnsubscribeStopsDelivery`: after the cancel func, no receive within 50 ms and the channel is closed.
    - `TestServeHTTPStreamsChangesAndPings`: `httptest.NewServer(hub)` with heartbeat 20 ms; read the body; expect the lines `event: ping` and `data: {}` within 100 ms, then after `Publish(Change{"todos",7,"UPDATE"})` the lines `event: change` and `data: {"table":"todos","id":7,"op":"UPDATE"}`.
  - `internal/web/router_test.go` (use `testaccess.New(t)` as in canvas):
    - `TestNoTokenGets403`: `GET /` without the header → 403.
    - `TestIndexIsNoCache`: with a token, `GET /` → 200, body contains `<div id="root">`, header `Cache-Control: no-cache`.
    - `TestAssetsAreImmutable`: `GET /assets/x.js` from an `fstest.MapFS{"index.html":…, "assets/x.js":…}` → `Cache-Control: public, max-age=31536000, immutable`.
    - `TestUnknownPathServesIndex`: `GET /t/123` → 200 with the index body (client-side routes).
    - `TestUnknownAPIPathIs404`: `GET /api/nope` → 404 JSON `{"error":"not found"}`.
  - `cmd/lifeos-admin/main_test.go`: copy `TestRequireEnv` from canvas.

- [ ] **Step 2: Run the tests to verify they fail**

Run: `go test ./...` → FAIL (packages missing).

- [ ] **Step 3: Implement** the hub, the router (chi; `/api/events` → hub; `/api/*` unknown → 404 JSON; everything else from `Static` with the cache rules of Global Constraints and index fallback), `main.go` (`serve`: build `access.NewCheck("https://"+team+".cloudflareaccess.com", aud)`, open a `pgxpool` on `LIFEOS_DATABASE_URL` and `Ping` it, `http.Server{Addr: "127.0.0.1:8600"}`, graceful shutdown on SIGTERM).

- [ ] **Step 4: Scaffold `web/`.** `npm create vite@latest web -- --template react-ts`, then add `tailwindcss @tailwindcss/vite @tanstack/react-query react-router vaul lucide-react` and dev `vitest`. `index.html`: `<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">`, `<meta name="apple-mobile-web-app-capable" content="yes">`, `<meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">`, `<link rel="apple-touch-icon" href="/apple-touch-icon.png">`, `<link rel="manifest" href="/manifest.webmanifest">`. Manifest: `name` "LifeOS", `display` "standalone", `background_color`/`theme_color` `#000000`, `start_url` "/". `App.tsx` for now: black screen, "LifeOS" title, and a line "Live: N pings, last HH:MM:SS" that counts the `ping` events of `new EventSource('/api/events')`. This screen is the spike page of Task 2; Task 11 replaces it.

- [ ] **Step 5: Makefile.** Targets copied from canvas, renamed: `tools`, `generate` (sqlc; a no-op until Task 5), `web` (`npm --prefix web ci && npm --prefix web run build`), `web-dist` (`test -f web/dist/index.html || $(MAKE) web`), `build: web generate` → `bin/lifeos-admin`, `test: generate web-dist` (`go vet ./...`, `go test $(PKG) $(ARGS)`, `npm --prefix web run test -- --run`), `migrate`, `run`, `install` (to `/usr/local/bin/lifeos-admin`). `-include deploy/.env` and the `LIFEOS_TEST_DATABASE_URL` export as in canvas.

- [ ] **Step 6: Run all tests**

Run: `make test` → PASS.

- [ ] **Step 7: Commit**

```bash
git add go.mod go.sum cmd internal web Makefile README.md .gitignore
git commit -m "feat: add server skeleton with Access check, SSE hub and app shell"
```

### Task 2: Deploy the skeleton and run the iPhone spike (gate)

**Files:**
- Create: `deploy/.env.example`, `deploy/lifeos-admin.service`, `deploy/create-role.sh`
- Modify: `README.md` (section "First deploy"), `/etc/cloudflared/config.yml` (sudo; not in git)

**Interfaces:**
- Consumes: `bin/lifeos-admin serve` (Task 1).
- Produces: a running `lifeos-admin.service`; Postgres role `lifeos_admin` (LOGIN, password `LIFEOS_DB_PASSWORD`, no other rights yet); the result of the spike in `README.md`.

- [ ] **Step 1: Write `deploy/create-role.sh`**: reads `deploy/.env`; runs `docker exec -i supabase-db psql -U supabase_admin -d postgres -v ON_ERROR_STOP=1` with `create role lifeos_admin login password :'pw'` if it does not exist, else `alter role … password`; then `grant connect on database postgres to lifeos_admin`. The password goes in through `psql -v`, never in the SQL text (Postgres logs failed statements).
- [ ] **Step 2: Write the unit** from canvas's: `Description=lifeos-admin (Things-style to-do app on Supabase)`, `EnvironmentFile=/home/gautam/lifeos-admin/deploy/.env`, `UnsetEnvironment=LIFEOS_DB_PASSWORD LIFEOS_MIGRATE_DATABASE_URL TEST_PG_PASSWORD NTFY_PASSWORD`, `ExecStart=/usr/local/bin/lifeos-admin serve`, same hardening lines, `OnFailure=notify@%n.service`.
- [ ] **Step 3: Write `deploy/.env.example`** with every key of Global Constraints plus `LIFEOS_DB_PASSWORD`, `TEST_PG_PASSWORD`, `NTFY_PASSWORD`, each with a one-line comment, as in canvas.
- [ ] **Step 4: Ask Gautam to do the Cloudflare steps** (he owns the dashboard):
  1. Zero Trust → Access → Applications → Add → Self-hosted: domain `lifeos.neoquant.trade`, policy "Allow Gautam" (his email), login method one-time PIN, session duration 1 month.
  2. Send the Application Audience (AUD) tag.
  3. DNS: `CNAME lifeos` → `0180e4f8-b99c-4a3c-9273-ae2e1ec14243.cfargotunnel.com`, proxied.
- [ ] **Step 5: Deploy.** Set up ntfy: `docker exec -it infra-ntfy-1 ntfy user add lifeos` (password = `NTFY_PASSWORD`), `ntfy access lifeos lifeos-reminders write-only`, `ntfy token add lifeos` → `LIFEOS_NTFY_TOKEN`. Fill `deploy/.env` (mode 600); `deploy/create-role.sh`; `make install`; copy the unit to `/etc/systemd/system/`, `systemctl enable --now lifeos-admin`. Add to `/etc/cloudflared/config.yml` before the 404 rule:

```yaml
  - hostname: lifeos.neoquant.trade
    service: http://127.0.0.1:8600
    originRequest:
      access:
        required: true
        teamName: aged-breeze-aafb
        audTag:
          - <AUD from step 4>
```
  Then `sudo systemctl restart cloudflared`.
- [ ] **Step 6: Verify from the Pi**: `curl -s -o /dev/null -w '%{http_code}' https://lifeos.neoquant.trade/` → `302` or `401` (Access answers, not the app); `curl -s -o /dev/null -w '%{http_code}' -H 'Cf-Access-Jwt-Assertion: x' http://127.0.0.1:8600/` → `403`.
- [ ] **Step 7: Gautam runs the spike on his iPhone** and reports each line:
  1. Safari → `https://lifeos.neoquant.trade` → email code → the page shows "LifeOS" and the ping count grows every 30 s for 5 minutes.
  2. Share → Add to Home Screen → open the icon. Does it ask for the email code? Does the page load and the ping count grow?
  3. Close the app, open it again after 1 hour. Still logged in?
  4. Gautam subscribes to `lifeos-reminders` in the ntfy iOS app. From the Pi: `curl -H "Authorization: Bearer $LIFEOS_NTFY_TOKEN" -H "Click: https://lifeos.neoquant.trade/t/1" -d test http://127.0.0.1:2586/lifeos-reminders`. Tap the notification: Safari opens; does it ask for the email code?
- [ ] **Step 8: Gate.** Write the four results under "Spike (2026-11-xx)" in `README.md`. If line 2 or 3 fails, stop and bring the result to Gautam before Task 3 (fallback in the spec: the Safari tab; look at the Access session length). If line 1's pings stop or arrive in bursts, fix streaming before going on.
- [ ] **Step 9: Commit**

```bash
git add deploy/.env.example deploy/lifeos-admin.service deploy/create-role.sh README.md
git commit -m "chore(deploy): add systemd unit, role script and spike results"
```

### Task 3: Test database with the live baseline schema, migration runner

**Files:**
- Create: `internal/testdb/testdb.go`, `internal/testdb/baseline.sql`, `internal/testdb/testdb_test.go`
- Create: `migrations/migrations.go`
- Modify: `cmd/lifeos-admin/main.go` (`migrate` subcommand)

**Interfaces:**
- Produces:
  - `migrations.Up(ctx, db *sql.DB) ([]*goose.MigrationResult, error)` and `migrations.Down(ctx, db *sql.DB) (*goose.MigrationResult, error)` (one step); the goose table is `lifeos_admin.goose_db_version`; `Up` runs `create schema if not exists lifeos_admin` first.
  - `lifeos-admin migrate` (all up) and `lifeos-admin migrate down` (one step), both on `LIFEOS_MIGRATE_DATABASE_URL`.
  - Note for Tasks 4 and 5: role `lifeos_admin` gets its grants only in migration 00003 (Task 6), so their tests seed and query through the admin pool of `testdb.NewAdmin`.
  - `testdb.New(t) *pgxpool.Pool`: a fresh database on `LIFEOS_TEST_DATABASE_URL`, `baseline.sql` applied, every migration applied, and a pool whose connections run `set role lifeos_admin` (so tests hit the same grants and RLS as production).
  - `testdb.NewAdmin(t) (*pgxpool.Pool, *pgxpool.Pool)`: the same database, returning (admin pool without `set role`, lifeos_admin pool). Tests that seed data or act as `anon` use the admin pool.
  - `testdb.Baseline(t) *sql.DB`: a fresh database with `baseline.sql` only (for migration up/down tests).

- [ ] **Step 1: Make `baseline.sql`.** `docker exec supabase-db pg_dump -U supabase_admin -d postgres --schema-only -t public.areas -t public.projects -t public.todos` plus the function `public.touch_updated_at()` (from `pg_dump -s -n public` or `\sf`). Remove `\restrict` lines, `OWNER TO`, and grants to roles other than `anon`, `authenticated`. Prepend: create the roles `anon`, `authenticated`, `lifeos_admin` (NOLOGIN) if missing, in a `DO` block that ignores `duplicate_object` (tests in parallel packages race).
- [ ] **Step 2: Write the failing test** `TestBaselineMatchesLive`: in `testdb_test.go`, `Baseline(t)` then assert columns of `public.todos` (names, in order) equal the 19 live columns: `id, title, notes, status, area_id, project_id, heading, tags, start_on, due_on, done_at, checklist, repeat_rule, trashed, created_at, updated_at, source, source_key, attrs`; and that RLS is enabled on the 3 tables and policy `phone_insert` exists.
- [ ] **Step 3: Run it** → FAIL (no `testdb`).
- [ ] **Step 4: Implement** `testdb` (adapted from canvas: random name `lifeos_test_<hex>`, drop with FORCE on cleanup) and `migrations` (goose provider with `goose.WithStore` on table `lifeos_admin.goose_db_version`; embed `*.sql`; no migration files yet is fine). `main migrate` opens `LIFEOS_MIGRATE_DATABASE_URL` and prints each applied version.
- [ ] **Step 5: Run** `make test` → PASS.
- [ ] **Step 6: Commit**: `git commit -m "test: add test database with the live baseline schema and migration runner"`

### Task 4: Migration 00001 — todo columns, area rule, search

**Files:**
- Create: `migrations/00001_todo_columns.sql`, `migrations/migrations_test.go`

**Interfaces:**
- Produces (schema): `todos.list text not null default 'inbox'` with check (`inbox`,`anytime`,`someday`); `todos.sort_order double precision`; `todos.remind_at timestamptz`; `todos.notified_at timestamptz`; `todos.search tsvector generated always as (to_tsvector('simple', coalesce(title,'') || ' ' || coalesce(notes,''))) stored` + GIN index `todos_search_idx`; table `lifeos_admin.area_fix_20261129(todo_id bigint primary key, area_id bigint not null)`; check `todos_one_link` (`area_id is null or project_id is null`); trigger function `lifeos_admin.clear_area_when_project()` + trigger `todos_clear_area` (before insert or update; sets `area_id = null` when both set); trigger function `lifeos_admin.clear_notified_on_remind_change()` + trigger `todos_clear_notified` (before update; when `remind_at` changes, `notified_at = null`).

- [ ] **Step 1: Write the failing tests** in `migrations_test.go` (seed with the admin pool):
  - `TestAreaFixRecordsAndClears`: seed area 1, project 10 (area 1), to-dos A (area 1 + project 10), B (area 1 only), C (project 10 only); after `Up`: A has `area_id` null, B and C unchanged; `area_fix_20261129` holds exactly (A, 1).
  - `TestDownRestoresArea`: after `Down` of 00001, A has `area_id = 1` again and the new columns are gone.
  - `TestBothLinksClearArea`: as `postgres`-like admin, `insert … (title, area_id, project_id) values ('x', 1, 10)` succeeds and the row has `area_id` null.
  - `TestShortcutInsertStillWorks`: `set role anon; insert into todos(title) values ('from phone')` succeeds; the row has `list = 'inbox'`, `status = 'open'`.
  - `TestRemindChangeClearsNotified`: set `remind_at` and `notified_at`, then update `remind_at` → `notified_at` is null; update `title` only → `notified_at` kept.
  - `TestSearchColumn`: a to-do with notes "honey salt" is found by `search @@ plainto_tsquery('simple','salt')`.
- [ ] **Step 2: Run** `make test PKG=./migrations` → FAIL.
- [ ] **Step 3: Write `00001_todo_columns.sql`** (goose Up/Down; order in Up: columns → copy rows with both links into the fix table → clear `area_id` → check → triggers → search column + index). Down reverses in the opposite order and restores `area_id` from the fix table.
- [ ] **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(db): add list, sort order, reminder and search columns and the one-link rule"`

### Task 5: Migration 00002 — checklist_items

**Files:**
- Create: `migrations/00002_checklist_items.sql`; modify `migrations/migrations_test.go`

**Interfaces:**
- Produces: `public.checklist_items(id bigint generated always as identity primary key, todo_id bigint not null references public.todos on delete cascade, title text not null, done boolean not null default false, done_at timestamptz, sort_order double precision not null, created_at timestamptz not null default now(), updated_at timestamptz not null default now())`, index on `(todo_id, sort_order)`, trigger `touch` (`public.touch_updated_at()`), RLS enabled with no policy; `todos.checklist` dropped.

- [ ] **Step 1: Write the failing tests**
  - `TestChecklistCopiedInOrder`: seed a to-do with `checklist = '[{"title":"a","done":false,"done_at":null},{"title":"b","done":true,"done_at":1700000000}]'`; after `Up`: two rows, `sort_order` 0 and 1, `b.done_at = to_timestamp(1700000000)`, column `todos.checklist` gone.
  - `TestChecklistDownRebuildsJSON`: `Down` gives back the same JSON array (same order, same `done_at` numbers).
  - `TestAnonSeesNoChecklist`: `set role anon; select count(*) from checklist_items` → 0 rows visible (RLS) even with data present.
- [ ] **Step 2: Run** → FAIL. **Step 3: Write the migration** (copy with `jsonb_array_elements … with ordinality`, `ordinality - 1` as `sort_order`; `done_at` numbers are Unix seconds → `to_timestamp`). **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(db): move checklists into checklist_items"`

### Task 6: Migration 00003 — list functions, views, NOTIFY, grants

**Files:**
- Create: `migrations/00003_lists_and_grants.sql`, `migrations/lists_test.go`

**Interfaces:**
- Produces (all `language sql stable`, `security invoker`, in schema `lifeos_admin`, returning `setof public.todos`; each one leaves out templates (`repeat_rule is not null`) and trashed rows (except `list_trash`, which shows only trashed rows), and each one except `list_logbook` and `list_trash` shows only `status = 'open'`):
  - `lifeos_admin.today() returns date` = `(now() at time zone 'Asia/Kolkata')::date`
  - `list_inbox()`, `list_today(d date)`, `list_upcoming(d date)`, `list_anytime(d date)`, `list_someday()`, `list_logbook(lim int, off int)`, `list_trash()`, `list_area(area bigint, d date)` (the area's own to-dos, `list = 'anytime'` and not future), `list_project(project bigint)` — the rules and orders are the spec's "Lists" table.
  - Views in `public`, `with (security_invoker = true)`: `v_inbox`, `v_today`, `v_upcoming`, `v_anytime`, `v_someday`, `v_logbook` (`list_logbook(200, 0)`), each `select * from lifeos_admin.list_x(lifeos_admin.today())` (or no argument). `revoke all … from anon, authenticated`.
  - `revoke execute on all functions in schema lifeos_admin from public, anon, authenticated`.
  - Trigger function `lifeos_admin.notify_change()` (`pg_notify('lifeos_changes', json_build_object('table', TG_TABLE_NAME, 'id', coalesce(NEW.id, OLD.id), 'op', TG_OP)::text)`), `after insert or update or delete for each row` on `todos`, `checklist_items`, `areas`, `projects`.
  - Grants to `lifeos_admin`: `usage on schema public, lifeos_admin`; `select on areas, projects`; `select, insert, update on todos`; `select, insert, update, delete on checklist_items`; `usage on sequence todos_id_seq, checklist_items_id_seq`; `execute on all functions in schema lifeos_admin`. RLS policies `lifeos_admin_all … for all to lifeos_admin using (true) with check (true)` on the 4 tables.
- [ ] **Step 1: Write the failing tests** in `lists_test.go` (seed through the admin pool, query through the `lifeos_admin` pool), each one a table of to-dos and the expected ids in order:
  - `TestListToday`: `start_on <= d` or `due_on <= d`, any `list`; excludes done, trashed, templates.
  - `TestListUpcoming`: `start_on > d`; and no `start_on` with `due_on > d`.
  - `TestListAnytime`, `TestListSomeday`, `TestListInbox`, `TestListLogbookPaging` (newest `done_at` first; `lim`/`off` work), `TestListTrash`, `TestListArea`, `TestListProject`.
  - `TestListsUseISTDate`: through the view `v_today` is not testable with a fixed clock, so assert `lifeos_admin.today()` equals `(now() at time zone 'Asia/Kolkata')::date` and that `list_today('2026-11-30')` contains a to-do with `start_on = '2026-11-30'` while `list_upcoming('2026-11-30')` does not. The Go side of this case is in Task 8.
  - `TestTemplatesHidden`: a to-do with `repeat_rule = '{"raw":"x"}'` and `start_on` today is in no list.
  - `TestNotifyOnChange`: `LISTEN lifeos_changes` on a separate conn; update a to-do; receive payload `{"table":"todos","id":<id>,"op":"UPDATE"}` within 1 s.
  - `TestGrantsAreTight`: as `lifeos_admin`, `delete from todos` fails with "permission denied"; as `anon`, `select * from v_today` fails with "permission denied".
- [ ] **Step 2: Run** → FAIL. **Step 3: Write the migration.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat(db): add list functions, views, change notifications and the app role's grants"`

### Task 7: Action rules (Go and TypeScript, one fixture)

**Files:**
- Create: `testdata/actions.json`, `internal/todos/model.go`, `internal/todos/rules.go`, `internal/todos/rules_test.go`, `web/src/actions.ts`, `web/src/actions.test.ts`, `web/src/types.ts`

**Interfaces:**
- Produces (Go, package `todos`):
  - `type Todo struct { ID int64 \`json:"id"\`; Title string \`json:"title"\`; Notes string \`json:"notes"\`; List string \`json:"list"\`; Status string \`json:"status"\`; AreaID *int64 \`json:"area_id"\`; ProjectID *int64 \`json:"project_id"\`; StartOn *string \`json:"start_on"\`; DueOn *string \`json:"due_on"\`; RemindAt *time.Time \`json:"remind_at"\`; DoneAt *time.Time \`json:"done_at"\`; Trashed bool \`json:"trashed"\`; SortOrder *float64 \`json:"sort_order"\`; ChecklistTotal int \`json:"checklist_total"\`; CreatedAt time.Time \`json:"created_at"\` }`
  - `type Action struct { Type string \`json:"type"\`; Kind string \`json:"kind,omitempty"\`; Date *string \`json:"date,omitempty"\`; Time *string \`json:"time,omitempty"\`; To string \`json:"to,omitempty"\`; ID int64 \`json:"id,omitempty"\`; Value *string \`json:"value,omitempty"\` }`. Types: `title{value}`, `notes{value}`, `when{kind: today|date|someday|clear, date}`, `remind{time:"HH:MM"}` (`time` absent or null clears), `deadline{date}` (null clears), `move{to: inbox|none|area|project, id}`, `complete`, `cancel`, `reopen`, `trash`, `restore`.
  - `type Target struct { Kind string \`json:"kind"\`; ID int64 \`json:"id,omitempty"\` }` (kinds: `inbox`, `today`, `anytime`, `someday`, `area`, `project`).
  - `var ErrInvalid = errors.New("invalid")` (wrapped with a message).
  - `func Today(now time.Time) string` (IST date).
  - `func Apply(t Todo, a Action, now time.Time) (Todo, error)`
  - `func New(title, notes string, target Target, now time.Time) (Todo, error)`
- Produces (TS): the same `Todo`, `Action`, `Target` types in `web/src/types.ts`; `applyAction(t: Todo, a: Action, now: Date): Todo` (throws on invalid) in `web/src/actions.ts`.

Rules (from the spec's table; this list is the fixture's content):
- `when today|date` → `start_on` = that date, `list = 'anytime'`; `when someday` → `list = 'someday'`, `start_on = null`; `when clear` → `start_on = null`, `remind_at = null`, `list` unchanged.
- `remind` with time → `remind_at` = (`start_on` or today) at that time in IST; `start_on` = that date; an `inbox` to-do becomes `anytime`. `remind` without time → `remind_at = null`.
- `deadline` → `due_on`; no other field.
- `move inbox` → both links null, `list = 'inbox'`, `start_on = null`, `remind_at = null`; `move none` → both links null, `list` unchanged; `move area|project` → that link set, the other null, `inbox` → `anytime`.
- `complete|cancel` → `status`, `done_at = now`; `reopen` → `open`, `done_at = null`; `trash|restore` → `trashed`.
- `title` → trimmed; empty after trim → `ErrInvalid`. `notes` → as given (empty allowed).
- `New` with target `today` → `list = 'anytime'`, `start_on = today`; `inbox` → `inbox`; `anytime|someday` → that list; `area|project` → that link, `anytime`.

- [ ] **Step 1: Write `testdata/actions.json`**: an array of `{"name", "now" (RFC 3339 Z), "before" (Todo), "action", "after" (Todo) | "error": true}`; one case per rule line above, plus: the IST midnight case (`now` `2026-11-29T19:00:00Z`, `when today` → `start_on` `2026-11-30`), a `remind 05:00` on an undated inbox to-do at that same `now` (→ `remind_at` `2026-11-29T23:30:00Z`, `start_on` `2026-11-30`, `list` `anytime`), and blank title `"   "` → error.
- [ ] **Step 2: Write the failing tests**: Go `TestApplyFixture` (loops the fixture; compares instants with `Equal`), `TestNewTargets` (table); TS `actions.test.ts` loops the same JSON (import `../../testdata/actions.json`), compares instants with `Date.parse`.
- [ ] **Step 3: Run** `make test` → FAIL. **Step 4: Implement** `rules.go` and `actions.ts`. **Step 5: Run** → PASS.
- [ ] **Step 6: Commit**: `git commit -m "feat: add the Things action rules in Go and TypeScript with a shared fixture"`

### Task 8: Store queries and the todos service

**Files:**
- Create: `sqlc.yaml` (from canvas; `schema: [internal/testdb/baseline.sql, migrations]`), `queries/todos.sql`, `queries/checklist.sql`, `queries/sidebar.sql`, `internal/todos/service.go`, `internal/todos/service_test.go`

**Interfaces:**
- Consumes: Tasks 3–7.
- Produces (package `todos`):
  - `type Service struct` with `NewService(pool *pgxpool.Pool, now func() time.Time) *Service`
  - `type Area struct{ID int64; Name string; Emoji string; Projects []Project}`, `type Project struct{ID int64; Name string; AreaID *int64; Status string}`, `type Sidebar struct{Areas []Area \`json:"areas"\`; Loose []Project \`json:"projects"\` /* projects without area */; Today int \`json:"today"\`; Inbox int \`json:"inbox"\`}` (JSON in snake_case; only projects with `status = 'active'`)
  - `type ChecklistItem struct{ID int64; TodoID int64; Title string; Done bool; SortOrder float64}`
  - `var ErrNotFound = errors.New("not found")`
  - `(*Service).Sidebar(ctx) (Sidebar, error)`
  - `(*Service).List(ctx, name string, offset int) ([]Todo, error)` — `name` ∈ `inbox, today, upcoming, anytime, someday, logbook, trash`; `today` from `Today(s.now())`; logbook pages of 100.
  - `(*Service).Area(ctx, id int64) (AreaPage, error)` with `AreaPage{Area Area; Todos []Todo; Projects []ProjectTodos}`; `(*Service).Project(ctx, id int64) (ProjectTodos, error)` with `ProjectTodos{Project Project; Todos []Todo}`
  - `(*Service).Get(ctx, id int64) (Todo, []ChecklistItem, error)`
  - `(*Service).Create(ctx, title, notes string, target Target) (Todo, error)` — `source = 'lifeos-admin'`
  - `(*Service).Act(ctx, id int64, a Action) (Todo, error)` — one transaction: `select … for update`, `Apply`, update all mutable columns.
  - `(*Service).Search(ctx, q string) ([]Todo, error)` — `search @@ websearch_to_tsquery('simple', q)` or `title ilike '%'||q||'%'`, open and done, not trashed, no templates, newest 50.
  - `(*Service).AddChecklistItem(ctx, todoID int64, title string) (ChecklistItem, error)`, `SetChecklistItem(ctx, id int64, title *string, done *bool) (ChecklistItem, error)`, `DeleteChecklistItem(ctx, id int64) error`
- [ ] **Step 1: Write the failing tests** (`testdb.New`, a fixed `now`):
  - `TestListsUseISTDate`: `now` = `2026-11-29T19:00:00Z`; a to-do with `start_on 2026-11-30` is in `List("today")`, not in `List("upcoming")`.
  - `TestCreateTargets`: `Create("pay rent","",Target{Kind:"today"})` → in `List("today")`; `Target{Kind:"inbox"}` → in `List("inbox")`.
  - `TestCreateRejectsBlankTitle`: `Create("   ", …)` → `errors.Is(err, ErrInvalid)`; no row inserted.
  - `TestActMovesBetweenLists`: inbox to-do, `Act(when date tomorrow)` → in `List("upcoming")`, not in `List("inbox")`.
  - `TestActNotFound`: unknown id → `ErrNotFound`.
  - `TestSidebarCounts`: counts of Today and Inbox; only active projects; areas sorted by name.
  - `TestChecklistCRUD`: add two, tick one, rename one, delete one; `ChecklistTotal` of the to-do in a list is 1.
  - `TestSearchFindsNotes`: "salt" finds the to-do whose notes say "honey + salt".
- [ ] **Step 2: Run** → FAIL. **Step 3: Write the queries** (call the `lifeos_admin.list_*` functions; add `checklist_total` with a subquery; if sqlc cannot type a `setof` function, write that query by hand with `pgx.CollectRows(rows, pgx.RowToStructByName[...])`). **Step 4: Implement** the service. **Step 5: Run** → PASS.
- [ ] **Step 6: Commit**: `git commit -m "feat: add the todos service over the list functions"`

### Task 9: JSON API and live changes

**Files:**
- Create: `internal/web/api.go`, `internal/web/api_test.go`, `internal/events/listen.go`, `internal/events/listen_test.go`
- Modify: `internal/web/router.go` (`Deps` gains `Todos *todos.Service`), `cmd/lifeos-admin/main.go` (start `events.Listen`)

**Interfaces:**
- Consumes: `todos.Service` (Task 8), `events.Hub` (Task 1).
- Produces:
  - Routes (JSON; errors as `{"error": "..."}`; `ErrInvalid` → 400, `ErrNotFound` → 404, others → 500 with a log line): `GET /api/sidebar`; `GET /api/lists/{name}?offset=`; `GET /api/areas/{id}`; `GET /api/projects/{id}`; `GET /api/search?q=`; `GET /api/todos/{id}` → `{"todo","checklist"}`; `POST /api/todos` `{"title","notes","target"}` → 201 `{"todo"}`; `POST /api/todos/{id}/actions` `<Action>` → `{"todo"}`; `POST /api/todos/{id}/checklist` `{"title"}` → 201 `{"item"}`; `PATCH /api/checklist/{id}` `{"title"?, "done"?}` → `{"item"}`; `DELETE /api/checklist/{id}` → 204. Bodies over 64 KB → 413.
  - `events.Listen(ctx context.Context, pool *pgxpool.Pool, hub *Hub) error`: acquires one connection, `LISTEN lifeos_changes`, publishes each payload as a `Change`; on a lost connection it reconnects with backoff (1 s doubling to 30 s) until `ctx` ends.
- [ ] **Step 1: Write the failing tests**: `api_test.go` — one test per route for the happy path and the mapped error (`TestCreateBlankTitleIs400`, `TestUnknownTodoIs404`, `TestActionReturnsTodo`, `TestBodyTooLargeIs413`); `listen_test.go` — `TestListenPublishesChanges` (update a row through the admin pool, a subscriber gets the `Change` within 1 s), `TestListenReconnects` (`pg_terminate_backend` the listening connection; a later change still arrives within 5 s).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: add the JSON API and forward database changes to the app"`

### Task 10: Reminder loop and ntfy

**Files:**
- Create: `internal/reminders/reminders.go`, `internal/reminders/ntfy.go`, `internal/reminders/reminders_test.go`, `internal/reminders/ntfy_test.go`
- Modify: `cmd/lifeos-admin/main.go` (start the loop every 30 s)

**Interfaces:**
- Produces:
  - `type Reminder struct{ ID int64; Title string; RemindAt time.Time }`
  - `type Sender interface{ Send(ctx context.Context, r Reminder) error }`
  - `reminders.Tick(ctx, pool *pgxpool.Pool, s Sender, now time.Time) (sent, skipped int, err error)`: one transaction; rows `remind_at <= now and notified_at is null and status = 'open' and not trashed and repeat_rule is null`, ordered by `remind_at`, `limit 20`, `for update skip locked`; a row more than 12 h late → `notified_at = now`, counted as skipped, no send; else send, and on success `notified_at = now`; a failed send leaves the row. Log one line per sent, skipped or failed reminder (id, minutes late, error).
  - `reminders.Run(ctx, pool, s Sender, every time.Duration, now func() time.Time)`
  - `reminders.NewNtfy(baseURL, topic, token, publicURL string) Sender`: `POST {baseURL}/{topic}`, body = title, headers `Authorization: Bearer {token}`, `Title: Reminder`, `Tags: bell`, `Click: {publicURL}/t/{id}`; non-2xx → error.
- [ ] **Step 1: Write the failing tests**:
  - `TestTickSendsDue`: due row sent once, `notified_at` set; a row due in 1 min not sent.
  - `TestTickRetriesFailedSend`: a sender that fails once → `notified_at` stays null; next tick sends.
  - `TestTickSkipsVeryLate`: `remind_at` 13 h before `now` → skipped, not sent, `notified_at` set.
  - `TestTickIgnoresDoneTrashedTemplates`.
  - `TestConcurrentTicksSendOnce`: two `Tick` calls in parallel with a sender that sleeps 200 ms → exactly one send in total.
  - `TestNtfyRequest` (`httptest.Server`): method, path `/lifeos-reminders`, the four headers, body.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit**: `git commit -m "feat: send due reminders to ntfy with retry"`

### Task 11: App frame — Home, routing, data layer, live refresh

Look at `.reference/things-ios/06-home.png` and `01-today.png` before you start.

**Files:**
- Create: `web/src/api.ts`, `web/src/queries.ts`, `web/src/events.ts`, `web/src/dates.ts`, `web/src/dates.test.ts`, `web/src/screens/Home.tsx`, `web/src/components/ListIcon.tsx`, `web/src/components/AddButton.tsx`, `web/src/components/Toast.tsx`
- Modify: `web/src/main.tsx`, `web/src/App.tsx`, `web/src/styles.css`

**Interfaces:**
- Consumes: the API of Task 9; `types.ts` (Task 7).
- Produces:
  - `api.ts`: `getSidebar()`, `getList(name, offset?)`, `getArea(id)`, `getProject(id)`, `getTodo(id)`, `search(q)`, `createTodo(title, notes, target)`, `act(id, action)`, `addChecklistItem(todoId, title)`, `setChecklistItem(id, patch)`, `deleteChecklistItem(id)`; each throws `ApiError{status, message}`.
  - Query keys: `['sidebar']`, `['list', name]`, `['area', id]`, `['project', id]`, `['todo', id]`, `['search', q]`.
  - `events.ts`: `useLiveRefresh(queryClient)` — `EventSource('/api/events')`; on `change` invalidate all keys except `['search']`, debounced 300 ms; on `visibilitychange` to visible, invalidate everything; reconnect is the browser's.
  - `dates.ts`: `todayIST(now: Date): string`; `addDays(d: string, n: number): string`; `dayHeading(d: string, today: string): {num: string; label: string}` (`label` "Tomorrow" for today+1, else the weekday name, e.g. `{num:"1", label:"Tuesday"}`); `shortDate(d, today)` ("Today", "Tomorrow", "Tue", or "1 Dec"); `timeOfDay(iso: string): string` ("05:00", IST).
  - Routes: `/` Home; `/inbox`, `/today`, `/upcoming`, `/anytime`, `/someday`, `/logbook`, `/trash`; `/area/:id`; `/project/:id`; `/search`; `/t/:id`.
- [ ] **Step 1: Write the failing tests** `dates.test.ts`: `todayIST(new Date('2026-11-29T19:00:00Z'))` → `'2026-11-30'`; `dayHeading('2026-11-30','2026-11-29')` → `{num:'30', label:'Tomorrow'}`; `dayHeading('2026-12-01','2026-11-29')` → `{num:'1', label:'Tuesday'}`; `timeOfDay('2026-11-29T23:30:00Z')` → `'05:00'`.
- [ ] **Step 2: Run** `npm --prefix web run test -- --run` → FAIL. **Step 3: Implement** `dates.ts`, then the rest.
- [ ] **Step 4: Build Home** like `06-home.png`: black background, Quick Find field (taps go to `/search`), the seven lists with their icons and colours (Inbox blue tray, Today yellow star with the count on the right, Upcoming red calendar, Anytime teal stack, Someday beige box, Logbook green book, Trash grey bin), a divider, then each area (box icon + emoji + name, chevron) that expands to its projects (circle icon). Respect `env(safe-area-inset-*)`. At widths ≥ 900 px, Home is a fixed left sidebar and the list shows on the right.
- [ ] **Step 5: Verify** with `make build && make run` behind a local token (use the e2e server of Task 14 if it is there; else `curl` the API) and a Playwright screenshot at 393×852; compare with `06-home.png` by eye.
- [ ] **Step 6: Run** `make test` → PASS. **Step 7: Commit**: `git commit -m "feat(web): add Home, routing, data layer and live refresh"`

### Task 12: Lists and rows, with optimistic tick, cancel and trash

Look at `01-today.png` and `07-upcoming.png`.

**Files:**
- Create: `web/src/screens/ListScreen.tsx` (Inbox, Today, Anytime, Someday, Logbook, Trash), `web/src/screens/Upcoming.tsx`, `web/src/screens/AreaScreen.tsx`, `web/src/screens/ProjectScreen.tsx`, `web/src/components/TodoRow.tsx`, `web/src/components/UndoBar.tsx`, `web/src/useAct.ts`, `web/src/useAct.test.ts`

**Interfaces:**
- Produces: `useAct()` → `(todo: Todo, action: Action) => void`: in `onMutate`, cancel queries, snapshot every cached list/area/project/todo entry that holds the id, replace the to-do with `applyAction(todo, action, new Date())` in each; `onError` restores the snapshots and shows `Toast` "Couldn't save. Try again."; `onSettled` invalidates `['list']`, `['sidebar']`, `['area']`, `['project']`, `['todo', id]`.
  - `TodoRow` props: `{todo: Todo; showArea?: boolean; onOpen(): void}`; a done row stays visible struck through until the screen unmounts (keep ids ticked in this screen's state, merge them back into the refetched list).
- [ ] **Step 1: Write the failing test** `useAct.test.ts` (Vitest + a `QueryClient` with a seeded `['list','today']` and a mocked `act` that rejects): after the call, the list shows the to-do as done; after the rejection, it is open again and a toast was raised.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.**
- [ ] **Step 4: Build the screens**: list header with the list icon and a large title; rows: round-cornered checkbox, one-line title with ellipsis, icons after the title (bell if `remind_at`, page if notes, list if `checklist_total`, flag + short date if `due_on`); Upcoming groups by `start_on` (else `due_on`) with `dayHeading`, a thin rule after the heading, and the area name (emoji + name) under each title (`showArea`); Logbook shows "Load more" after each 100; Trash rows have "Restore"; the round **+** button bottom right (Task 13 wires it). Trash and cancel from a row are in the card (Task 13); the row checkbox does `complete` / `reopen`. After `trash`, `UndoBar` shows "Moved to Trash · Undo" for 5 s; Undo sends `restore`.
- [ ] **Step 5: Verify** screenshots at 393×852 of Today and Upcoming against `01-today.png`, `07-upcoming.png`.
- [ ] **Step 6: Run** `make test` → PASS. **Step 7: Commit**: `git commit -m "feat(web): add the lists with optimistic tick and trash"`

### Task 13: To-do card, When, Move, deadline, checklist, quick add, search, deep link

Look at `02-todo-card.png`, `03-when.png`, `04-reminder-time.png`, `05-move.png`, `08-upcoming-card.png`, `09-when-with-reminder.png`, `10-new-todo.png`.

**Files:**
- Create: `web/src/components/TodoCard.tsx`, `WhenSheet.tsx`, `TimeWheel.tsx`, `MoveSheet.tsx`, `DeadlineSheet.tsx`, `Checklist.tsx`, `NewTodoCard.tsx`, `web/src/screens/Search.tsx`, `web/src/screens/TodoLink.tsx`, `web/src/components/TimeWheel.test.tsx`

**Interfaces:**
- Consumes: `useAct` (Task 12), `api.ts`, `dates.ts`.
- Produces:
  - `TodoCard` props `{todo: Todo; onClose(): void}`: opens in place of the row (other rows dim); title and notes edit in place and save on blur or Enter (title) with `useAct` (`title`, `notes`); a When chip (`★ Today` / `📅 Tomorrow 🔔05:00` style) opens `WhenSheet`; the checklist and flag icons; bottom bar **Move · Cancel · Trash** (Cancel sends `cancel`; Trash sends `trash` and closes). Tap outside closes it.
  - `WhenSheet` (vaul bottom sheet; `{todo; onPick(a: Action): void}`): "When?" title and ✕; Today (★, check when selected); month grid starting this week's Sunday, 4 weeks, "›" for the next 4; Someday; "Add Reminder" → `TimeWheel`; "Reminder HH:MM ⊗" when set; red **Clear**.
  - `TimeWheel` `{value: string | null; onSet(t: string): void; onCancel(): void}`: two scroll-snap columns, hours 00–23 and minutes 00–55 in steps of 5; Cancel and Set.
  - `MoveSheet` `{todo; onPick(a: Action)}`: Inbox, No Project (`move none`), then from `['sidebar']` each area (selectable) and its active projects; a check on the current place.
  - `DeadlineSheet`: the same month grid; picks `deadline {date}`; "Remove deadline" when set.
  - `Checklist` `{todoId}`: items with round checkboxes; tap text to rename; "+" to add; swipe-free delete via a small ✕ on the focused item.
  - `NewTodoCard` `{target: Target; onDone(): void}`: the **+** button opens it at the top of the list with the keyboard up (autofocus); Enter (or ✓) creates with `createTodo`, adds it to the list's cache at once (optimistic, temporary negative id), and keeps the card open empty for the next to-do; Esc or tap outside closes. Targets per screen: Inbox → `inbox`, Today → `today`, Anytime → `anytime`, Someday → `someday`, area → `area`, project → `project`, others → `inbox`.
  - `Search`: field with autofocus; results after 250 ms debounce; tap opens the card.
  - `TodoLink` (`/t/:id`): loads `getTodo`, shows its list name and the open card; unknown id → "This to-do doesn't exist."
- [ ] **Step 1: Write the failing test** `TimeWheel.test.tsx`: renders 24 hour and 12 minute options; with `value` `"05:00"` the selected cells are 05 and 00; Set calls `onSet("05:00")`.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement** all components.
- [ ] **Step 4: Verify** screenshots at 393×852 of the card, When, the time wheel, Move and a new to-do against the reference PNGs.
- [ ] **Step 5: Run** `make test` → PASS. **Step 6: Commit**: `git commit -m "feat(web): add the to-do card, When, Move, deadline, checklist, quick add and search"`

### Task 14: End-to-end tests of the four daily jobs

**Files:**
- Create: `e2e/server/main_test.go` (build tag `e2e`, from canvas: `testdb.New`, `testaccess`, real router on `127.0.0.1:8601`, writes `e2e/.token`, seeds 2 areas, 3 projects, 6 to-dos), `e2e/package.json`, `e2e/playwright.config.ts` (Chromium, `devices['iPhone 15']` viewport and touch, `extraHTTPHeaders` with the token), `e2e/daily.spec.ts`, `e2e/rollback.spec.ts`
- Modify: `Makefile` (target `e2e`, as in canvas)

- [ ] **Step 1: Write the tests**
  - `daily.spec.ts`:
    - `quick add to Inbox and Today`: in Today, + → type "buy milk" → Enter → row visible; reload → still in Today. Same in Inbox.
    - `edit a to-do`: open a row → type notes → set a reminder 05:00 tomorrow → set a deadline → Move to a project → Trash; after each step the screen changes before the network answers (assert within 100 ms with `page.route` delaying `/api/todos/*/actions` by 1 s), and the final state survives a reload (the to-do is in Trash).
    - `inbox and today actions`: tick → struck through; leave and come back → in Logbook. Cancel from the card → in Logbook with the cancelled mark.
    - `upcoming`: a to-do with a reminder tomorrow and one with only a deadline in 3 days appear under "Tomorrow" and under their day heading.
    - `live change`: insert a to-do through the admin pool (an e2e helper route `POST /e2e/insert` that exists only in the e2e server) → it appears in Inbox within 2 s without reload.
  - `rollback.spec.ts`: `page.route('**/api/todos/*/actions', r => r.abort())`; tick → the row ticks, then unticks, and the toast "Couldn't save. Try again." shows.
- [ ] **Step 2: Run** `make e2e` → PASS (fix the app until it does).
- [ ] **Step 3: Commit**: `git commit -m "test(e2e): cover the four daily jobs at an iPhone viewport"`

### Task 15: Things export script, backfill, and the dry run on a copy of the real data

**Files:**
- Create: `scripts/things_export.py` (stdlib only: reads `main.sqlite` read-only by URI, writes CSV `uuid,start,index` for `TMTask` rows with `type = 0` to stdout), `internal/backfill/backfill.go`, `internal/backfill/backfill_test.go`, `scripts/dryrun.sh`
- Modify: `cmd/lifeos-admin/main.go` (subcommand `backfill-things <csv>`, uses `LIFEOS_MIGRATE_DATABASE_URL`)

**Interfaces:**
- Produces: `backfill.Things(ctx, db *pgxpool.Pool, rows []ThingsRow, today string) (Result, error)` with `ThingsRow{UUID string; Start int; Index float64}` and `Result{Matched, Inbox, Anytime, Someday, OtherInbox, OtherAnytime int}`. One transaction: for `source = 'things'` rows matched on `source_key = uuid`: `list` = `inbox|anytime|someday` from `start` 0/1/2, except `start = 2` with `start_on > today` → `anytime`; `sort_order = index`. Then for `source <> 'things'`: no link → `inbox`, a link → `anytime`. Idempotent.
- [ ] **Step 1: Write the failing test** `TestBackfillThings`: seed four Things rows (start 0, 1, 2, and 2 with `start_on` in the future) and two other-source rows (unlinked, linked); assert each `list`, each `sort_order`, and the `Result` counts; run it twice → same result.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement** `backfill`, the subcommand and the script. **Step 4: Run** → PASS.
- [ ] **Step 5: Write `scripts/dryrun.sh`** and run it:
  1. `docker run -d --rm --name lifeos-dryrun -e POSTGRES_PASSWORD=<random> -p 127.0.0.1:5499:5432 supabase/postgres:17.6.1.136`; wait for ready.
  2. In the dry-run container, `drop schema public cascade`. Then `docker exec supabase-db pg_dump -U supabase_admin -d postgres -n public --no-owner` piped into `psql` on the dry-run container as `supabase_admin`. Errors about the missing roles `grafana_reader` and `dbeaver_ro` are expected; any other error stops the dry run.
  3. Record counts before: `todos` 6,292 (or the live number of the day), sum of checklist items 2,477 in 423 to-dos, to-dos with both links 694.
  4. `LIFEOS_MIGRATE_DATABASE_URL=<dry-run> bin/lifeos-admin migrate`; `python3 -I scripts/things_export.py <copy of main.sqlite> > /tmp/…/things.csv`; `bin/lifeos-admin backfill-things …`.
  5. Check after: `todos` count unchanged; `checklist_items` = 2,477; `lifeos_admin.area_fix_20261129` = 694 rows; 0 rows with both links; open untrashed Things to-dos by list ≈ 51 / 674+13 / 63−13 (record the real numbers); `select count(*) from v_today` runs; every `checklist_items.done_at` is between 2015 and now.
  6. Run `migrate down` three times and check that `todos.checklist` JSON equals the original for all 423 to-dos (compare `md5` of the column before and after), and that the 694 area ids are back. Then stop the container.
- [ ] **Step 6: Commit**: `git commit -m "feat: add the Things backfill and a dry run on a copy of the real data"`

### Task 16: Writers outside this repo — lifeos skill and Grafana

**Files:**
- Modify: `~/digital-data-for-lifeos/migration/skills/lifeos/SKILL.md` (branch `feat/lifeos-skill`)
- Modify: `~/pi-infra/dashboards/supabase-data.json` (panels "Open todos per area" at about line 347 and the open to-dos table at about line 425)

- [ ] **Step 1: Skill.** In R3 and the schema notes: `project_id` only for a to-do in a project, `area_id` only without a project; set `list` (`inbox` when he gives no date, area or project; `anytime` when he names a date, area or project; `someday` for "someday"/"later"); "remind me at …" → `remind_at` (IST) and `start_on` that date; checklists → `checklist_items` (not a JSON column); list questions ("what's on today") → `select * from v_today` etc.; `todos.checklist` no longer exists. Keep every other rule.
- [ ] **Step 2: Check the skill** by one dry-run subagent (read-only SQL, as in the skill tests of 29 Nov) on three messages: "todo: call landlord tomorrow 6pm, home", "todo: lifeos — add grafana panel for reminders", "remind me to pay rent on 1 Jan at 9am". Expected: correct `list`, one link, `remind_at` `…T03:30:00Z`.
- [ ] **Step 3: Grafana.** Use `coalesce(t.area_id, p.area_id)` with a join to `projects p` in both queries; check both panels in Grafana show the same totals as before the migration (open to-dos per area sum = open to-dos).
- [ ] **Step 4: Commit in each repo**: skill: `git commit -m "docs(skill): follow the lifeos-admin schema (list, remind_at, one link, checklist_items)"`; rebuild `lifeos-skill.zip` as on 29 Nov and send it to Gautam. pi-infra: `git commit -m "fix(dashboards): take a to-do's area through its project"`.

### Task 17: Go live

- [ ] **Step 1: Back up first**: `sudo systemctl start backup.service`; wait; `sudo restic snapshots --latest 1` (env from `~/pi-infra/.env`) shows a new snapshot.
- [ ] **Step 2: Migrate and backfill live**: `make migrate` (with `LIFEOS_MIGRATE_DATABASE_URL`), `things_export.py` on a fresh copy of the 27 Nov `main.sqlite`, `backfill-things`; run the checks of Task 15 step 5.5 on live; they must match the dry run.
- [ ] **Step 3: Deploy**: `make install`, `sudo systemctl restart lifeos-admin`; `journalctl -u lifeos-admin -n 50` shows "listening on 127.0.0.1:8600" and "listening for lifeos_changes".
- [ ] **Step 4: Smoke test with Gautam on his iPhone**: add a to-do in Today; set a reminder 2 minutes ahead → the notification arrives within 1 minute of the time, and its tap opens the to-do in Safari; ask Claude (claude.ai, new skill zip) to add "test from claude" → it appears in the open app without reload; trash both test to-dos.
- [ ] **Step 5: Update** todo 18802 (reminders) to done with a note "sent by lifeos-admin, not pg_cron", and record the go-live in `README.md`. Commit: `git commit -m "docs: record the go-live of release 1"`.
- [ ] **Step 6: Switch day** (Gautam): add the post-27-Nov Things to-dos by hand, re-create the 14 repeating to-dos' next occurrences, delete Things.
