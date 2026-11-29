# lifeos-admin: design (release 1, the Things 3 replacement)

Date: 2026-11-29
Decision doc: https://claude.ai/artifact/J2wcJJPe3RGUhrk88p5LrD ("Things 3 Features vs
LifeOS Stack"; Gautam accepted every change in it on 2026-11-29).

## Intent

Gautam uses Things 3 on his iPhone every day. He wants to delete it. His to-dos
already live in Supabase (`public.todos`, 6,292 rows, migrated from Things on
2026-11-28), and Claude and Duet write to-dos there through the `lifeos` skill.
What is missing is the screen that he uses every day.

The result: `https://lifeos.neoquant.trade` is a web app that he adds to the Home
Screen of his iPhone. It looks and behaves like Things 3 on iOS (screenshots: the
"iOS Screenshots" section of the decision doc). It also works in a browser on his
Mac, with a wider layout. Later, the same app grows into a NocoDB-style browser for
all his Supabase tables; that is why it is called lifeos-admin and not "todos".

Success: on the switch day he deletes Things. After that, for one week, he does the
four daily jobs below in this app only, and each reminder reaches his iPhone less
than one minute late.

## Goals (release 1)

Gautam's four daily jobs (his words, 2026-11-29):

1. "quick way to log my todos, either under inbox or in today list"
2. "tap a todo to add more notes, set reminder and deadline, move it to an
   area/project, delete it"
3. "quickly view what's on inbox and today list, mark them as done / cancelled, or
   delete it"
4. "an upcoming list view that shows the todos that are scheduled with either
   reminder or deadline"

Also in release 1 (proposed by Claude, accepted by Gautam with "LGTM"):

- The lists Anytime, Someday and Logbook, and one page for each area and each
  project.
- Quick Find: search over the titles and notes of to-dos.
- Checklists in the to-do card: show, tick and add items.
- iPhone Safari first, as a Home Screen app; a wider layout in a browser on the Mac.
- Live updates: a to-do that Claude, Duet or the iOS Shortcut adds appears in the
  open app without a reload.
- Reminders arrive as ntfy push notifications. A tap on the notification opens that
  to-do in a Safari tab, not in the Home Screen app: iOS opens a link from another
  app in Safari (Gautam's decision, option B, 2026-11-29). The tab may ask for the
  Access email code first, because Safari keeps its own cookies.

## Non-goals

Dropped for good (Gautam, 2026-11-29): This Evening, tags, the calendar event bar
in Today, Quick Entry and the Share extension, Mail to Things, widgets and Control
Center, Siri, the Apple Watch app, offline use, Spotlight.

Release 2 (Gautam: "second release"): repeating to-dos (the `recurrences` table and
the 14 active repeat rules), drag to reorder, keyboard shortcuts.

Later: the NocoDB-style data browser (Phase 3 of the decision doc).

Not in release 1 either (Claude's calls):

- Create, rename or delete areas and projects. Claude and SQL do this for now; the
  app shows them only.
- Mark a project done. The same.
- Headings. The column `heading` stays; the app does not show it.
- A second user, sharing, or a login of the app's own.
- An "Empty Trash" action. Trashed to-dos stay in the database.

## Anti-goals (a failure, also when the rest works)

- Data loss. A tap deletes a row, or a migration loses a value of an existing
  column (the migrated data is the only copy apart from the backups).
- The app answers a request that has no Cloudflare Access login, or the browser
  holds a database password or a Supabase key.
- A to-do that Claude, Duet or the iOS Shortcut writes is refused by the new
  database rules (the Shortcut posts only `{title}`).
- A tap waits for the server. Ticking, moving and editing must change the screen at
  once, also on a slow mobile connection.
- A reminder that fails to send is lost without a retry, or a reminder is sent
  twice.

## Constraints

- Hardware: Raspberry Pi 4, linux/arm64, 7.6 GB RAM, shared with Supabase,
  Outline, Grafana and the other services.
- Postgres: the Supabase container `supabase-db` (Postgres 17.6), database
  `postgres`, schema `public`, on `127.0.0.1:5432`. The tables belong to
  `supabase_admin`. Supabase gives the roles `anon` and `authenticated` all rights
  on each new table and view in `public` by default; RLS is what protects the
  tables today.
- Time zone: Gautam lives in IST. "Today" and every date in the app are dates in
  `Asia/Kolkata`. The database runs in UTC.
- Network: each service listens on `127.0.0.1` only. The Cloudflare Tunnel is the
  only way in. Ports in use include 2586, 3000, 4318, 5432, 5433, 5435, 6543,
  8000, 8095, 8096, 8300, 8400, 8500, 9090. This design uses 8600.
- Other writers of `todos` that must keep working:
  - the iOS Shortcut: `POST /rest/v1/todos` with `{title}`, as role `anon`
    (policy `phone_insert`), behind an Access service token;
  - Claude and Duet through the `lifeos` skill
    (`~/digital-data-for-lifeos/migration/skills/lifeos/SKILL.md`, PR #2 of
    `lifeos-data-migration`), as role `postgres` through the Supabase connector.
- Existing pattern to follow: `~/excalidraw-canvas` (Go, chi, pgx, sqlc, goose,
  the Access token check in `internal/access`, tests against the server
  `postgres-test` of pi-infra on port 5433, a hardened systemd unit with
  `DynamicUser`, `OnFailure=notify@%n.service`).
- Repository: a new repository `~/lifeos-admin`, its own GitHub repo (private).

## Approaches

Considered (2026-11-29), with Gautam's pick:

1. **React app + Go API (picked by Gautam).** A React + TypeScript app (Vite) that
   installs as a Home Screen app. A Go server serves it, checks the Access token,
   and talks to Postgres directly with pgx. Best UI libraries (bottom sheets now,
   drag in release 2, spreadsheet grids for Phase 3); the canvas pattern for the
   server; no key in the browser.
2. Svelte app + the same Go API. As good for release 1; weaker grid libraries for
   Phase 3.
3. React app on Supabase directly (`supabase-js`, PostgREST, Supabase Auth). No
   server of its own, but two logins on the phone (Access and Supabase Auth), RLS
   policies on every table, and requests to a second Access-protected hostname.

Dropped before the comparison: Go + HTMX (each tap waits for a round trip, so it
cannot feel like Things); Next.js (a Node server on the Pi that does the job of the
Go server, with a slow, memory-heavy build).

Gautam asked to look at Supabase Realtime and Supabase Queues. Claude's calls:

- **Live updates use Postgres `LISTEN/NOTIFY`, not Supabase Realtime.** Triggers
  send a `NOTIFY`; the Go server forwards it to the app as Server-Sent Events on
  its own origin. Realtime in the browser needs a Supabase Auth login (back to
  approach 3); Realtime on the Go side adds a hop and a client library for the
  same effect.
- **No Supabase Queues (`pgmq`) in release 1.** The `todos` row is the queue of its
  own reminder (`remind_at`, `notified_at`), so a failed send stays due and the
  next run retries it. A copy in a queue goes stale when the reminder time
  changes. Revisit `pgmq` when a job has more than one step or more than one
  consumer.
- **The Go server sends the reminders, not `pg_cron` + `pg_net`.** `pg_net` gives no
  retry and reports results later in another table; a Go loop is ten lines, easy to
  test, and retries for free. So release 1 needs neither `pg_cron` nor `pgmq`.
  (This changes step "Reminders" of the decision doc's Phase 1, and todo 18802.)

## Architecture

```
iPhone Home Screen app / Mac browser
   │  HTTPS
Cloudflare Access (email login, policy: Gautam) → tunnel
   │
lifeos-admin (Go, 127.0.0.1:8600, one binary)
   ├─ /                 the React app (static files embedded in the binary)
   ├─ /api/...          JSON API (to-dos, lists, areas, projects, checklists, search)
   ├─ /api/events       Server-Sent Events: "something changed" from LISTEN
   └─ reminder loop     every 30 s: due reminders → ntfy
   │  pgx (role lifeos_admin)                 │  HTTP + token
Postgres (supabase-db, 127.0.0.1:5432)      ntfy (127.0.0.1:2586) → ntfy.sh → iPhone
```

- The Go server checks the Access JWT on each request, as canvas does
  (`Cf-Access-Jwt-Assertion`, team `aged-breeze-aafb`, the audience tag of a new
  Access application). Copy `internal/access` from canvas.
- The browser never talks to Supabase, Kong or PostgREST.
- The server connects as a new role `lifeos_admin` with only the rights release 1
  needs (select on `areas`, `projects`; select, insert, update on `todos`,
  `checklist_items`; delete on `checklist_items`). No delete on `todos`.

## Database changes

All in versioned SQL migrations in the repo (goose). The goose version table lives
in a schema `lifeos_admin`, not in `public`, so PostgREST does not expose it.

1. `todos.list text not null default 'inbox'`, check in (`inbox`, `anytime`,
   `someday`). `status` keeps its values `open`, `done`, `canceled`. The default
   keeps the iOS Shortcut working.
2. `todos.sort_order double precision` (fractional, so drag to reorder in release 2
   needs no renumbering).
3. `todos.remind_at timestamptz` and `todos.notified_at timestamptz`. A reminder
   is a time on the to-do's When date, as in Things. Setting `remind_at` sets
   `start_on` to its date (IST). Changing `remind_at` clears `notified_at`.
4. Area and project rule (Gautam, 2026-11-29): a to-do is unlinked, or in a project
   only, or in an area only. A to-do in a project gets its area through the
   project.
   1. Set `area_id = null` on the 694 to-dos that have both. All 694 match their
      project's area (checked 2026-11-29), so no information is lost. Record the
      694 ids in the migration's down step, or in an archive table, so it can be
      undone.
   2. Add `check (area_id is null or project_id is null)`.
   3. A `before insert or update` trigger sets `area_id = null` when both are set
      (builder's call). So a writer with the old rule (the claude.ai copy of the
      `lifeos` skill until Gautam uploads the new zip) is not refused.
   4. Fix the Grafana panel "open by area" in
      `~/pi-infra/dashboards/supabase-data.json`: it reads `todos.area_id`
      directly, so it must take the area through the project.
5. `checklist_items (id, todo_id → todos on delete cascade, title, done, done_at,
   sort_order, created_at, updated_at)`. Copy the JSON column `todos.checklist`
   (423 to-dos; items `{title, done, done_at}`; the order of the array is the
   order) into it. Check that the counts match. Then drop `todos.checklist`.
   Enable RLS on the new table, with no policy, so `anon` gets nothing.
6. A generated `tsvector` column over `title` and `notes` (config `simple`, since
   the text mixes languages), with a GIN index.
7. Views that define the lists, so Claude (through SQL) and the app agree: see
   "Lists". Create them `with (security_invoker = true)`, and revoke all rights on
   them from `anon` and `authenticated`.
8. `NOTIFY` triggers on `todos`, `checklist_items`, `areas`, `projects`: after each
   insert, update or delete, `pg_notify('lifeos_changes', json {table, id, op})`.
   No row data in the payload.
9. Keep `repeat_rule`, `heading`, `tags` as they are (release 2 and the decision
   doc need them; dropping them loses data).

### Backfill from the Things database (one time)

Source: the export of 2026-11-27,
`~/digital-data-for-lifeos/Exports/Things Database.thingsdatabase/main.sqlite`
(read a copy; the folder is read-only). Match on `todos.source = 'things'` and
`todos.source_key = TMTask.uuid`.

- `list` from `TMTask.start` (0 inbox, 1 anytime, 2 someday). Today: 51 / 674 / 63
  open to-dos. Exception (builder's call): the 13 open to-dos with `start = 2` and
  a future `startDate` are "scheduled" in Things, so they get `anytime`; their
  `start_on` puts them in Upcoming, as the rule "When → a date" does.
- `sort_order` from `TMTask."index"`.
- No reminders carry over. All 7 open to-dos with a `reminderTime` are repeat
  templates with no start date (see "Repeat templates"). Gautam sets new reminders
  in the app on the switch day.
- To-dos from other sources (`agent`, `lifeos-core`, `logseq`): unlinked → `inbox`,
  linked to an area or a project → `anytime`.

### Repeat templates (Claude's call)

The 17 rows with `repeat_rule is not null` (14 open, 3 trashed) are Things repeat
templates, not tasks. Every list view and every app query leaves them out, and
the app cannot edit them. Release 2 turns them into `recurrences` rows. Until
then, Gautam adds each next occurrence by hand as an ordinary to-do (his decision:
repeaters in release 2).

## Lists

`today` = the current date in `Asia/Kolkata`. Each list shows open, untrashed
to-dos unless it says otherwise, and never a repeat template
(`repeat_rule is not null`).

| List | Rule | Order |
|---|---|---|
| Inbox | `list = 'inbox'` | `sort_order`, then `created_at` |
| Today | `start_on <= today` or `due_on <= today` | `sort_order`, then `created_at` |
| Upcoming | `start_on > today`, or no `start_on` and `due_on > today`; grouped by that date | date, then `sort_order` |
| Anytime | `list = 'anytime'` and (`start_on` is null or `<= today`) | area/project, then `sort_order` |
| Someday | `list = 'someday'` | `sort_order` |
| Logbook | `status in ('done','canceled')`, not trashed | `done_at` newest first |
| Trash | `trashed` | `updated_at` newest first |
| Area page | the area's own to-dos, then each of its projects with its to-dos | as Anytime |
| Project page | the project's to-dos | `sort_order` |

Counts: the sidebar shows the number of to-dos in Today, as Things does.

What actions do to the fields (the Things rules):

| Action | Effect |
|---|---|
| + in Inbox | `list = 'inbox'` |
| + in Today | `list = 'anytime'`, `start_on = today` |
| + in Anytime / Someday / area / project | that list, or that link with `list = 'anytime'` |
| + anywhere else | Inbox |
| When → Today / a date | `start_on` = that date; `list = 'anytime'` |
| When → Someday | `list = 'someday'`, `start_on = null` |
| When → Add Reminder | `remind_at` = the When date (today if none) + the time |
| When → Clear | `start_on = null`, `remind_at = null`; an Inbox to-do stays in Inbox |
| Deadline (flag) | `due_on` = a date; no time |
| Move → Inbox | links cleared, `list = 'inbox'` |
| Move → area or project | that one link, the other null; an Inbox to-do becomes `anytime` |
| Tick | `status = 'done'`, `done_at = now()`. The row stays, struck through, until the list is left |
| Cancel | `status = 'canceled'`, `done_at = now()` |
| Untick in Logbook | `status = 'open'`, `done_at = null` |
| Trash | `trashed = true`. An Undo bar shows for 5 seconds. Restore from Trash |

## Screens (copy the Things iOS screenshots in the decision doc)

1. **Home:** Quick Find field; Inbox, Today (count), Upcoming, Anytime, Someday,
   Logbook, Trash; then each area (with its emoji) that opens to show its
   projects.
2. **List:** title with its icon; rows with a checkbox, the title (one line), small
   icons for reminder (bell), notes and checklist; in Upcoming, day headings
   ("30 Tomorrow", "1 Tuesday") and the area under each title; a round **+**
   button at the bottom right.
3. **To-do card:** a tap opens the row in place: title (editable), notes
   (editable, multi-line), the When chip ("Today", a date, "🔔 05:00"), the
   checklist, the flag (deadline). Bottom bar: Move, Cancel, Trash. Cancel is
   in the bar, not behind a "…" menu (todo 12456: "Make every built feature
   visible … none hidden behind a journey").
4. **When? panel** (bottom sheet): Today, a month grid with a next-month arrow,
   Someday, Add Reminder (a time wheel in 5-minute steps, Cancel / Set), Clear.
5. **Move panel** (bottom sheet): Inbox, No Project, then each area and its
   projects.
6. **New to-do:** the **+** button opens an empty card at the top of the list, with
   the keyboard up; Enter or Done saves it.

Look: dark, as in the screenshots, with the Things icons and colours of each list.
The wider Mac layout puts the Home sidebar on the left and the list on the right.

## Live updates

- The Go server holds one connection with `LISTEN lifeos_changes`, and keeps a set
  of open SSE streams. Each notification goes to every stream.
- The app refetches the lists that the change touches. It also refetches when it
  comes back to the foreground (iOS stops background connections).
- SSE through Cloudflare: send a comment line every 30 seconds so idle streams are
  not closed; the app reconnects with backoff.
- The app updates the screen before the server answers (optimistic update), and
  rolls back with a short message when the server refuses.

## Reminders

- Every 30 seconds the Go server, in one transaction, selects open, untrashed
  to-dos with `remind_at <= now()` and `notified_at is null`
  (`for update skip locked`), posts each one to ntfy, and sets `notified_at`
  for each one that ntfy accepted. A failed post leaves the row due for the next
  run.
- A reminder more than 12 hours late (the Pi was down) is marked notified without a
  post.
- ntfy: a new topic `lifeos-reminders` on the existing server, with a new ntfy
  user or token that can write to that topic only. Message: the to-do's title;
  click URL `https://lifeos.neoquant.trade/t/<id>`, which iOS opens in Safari.
  Gautam subscribes to the topic in the ntfy iOS app.
- Considered and rejected by Gautam (2026-11-29): Web Push to the Home Screen app
  (a tap opens the app itself, but it needs a service worker, VAPID keys and a
  subscriptions table), and ntfy without a link. (The server already forwards to ntfy.sh for iOS push:
  `NTFY_UPSTREAM_BASE_URL` in `~/pi-infra/docker-compose.yml`.)

## Other writers

- iOS Shortcut: no change. `list` defaults to `inbox`; the Shortcut sends no area
  or project.
- `lifeos` skill: update rule R3 and the schema notes in the same release:
  - set `project_id` only for a to-do in a project; `area_id` only for a to-do
    without a project;
  - set `list` (`inbox` when he gives no date, area or project; `anytime` when he
    names a date, area or project; `someday` when he says someday or later);
  - set `remind_at` for "remind me at …", and `start_on` with it;
  - checklists go to `checklist_items`.
  Then rebuild `lifeos-skill.zip` for claude.ai.

## Deploy

- `~/lifeos-admin/deploy/`: `.env` (mode 600, not in git), a systemd unit copied
  from canvas (`DynamicUser`, `ProtectSystem=strict`, `OnFailure=notify@%n.service`,
  `Restart=on-failure`), `make install` to `/usr/local/bin/lifeos-admin`.
- Cloudflare: a new Access application for `lifeos.neoquant.trade` (email login,
  policy for Gautam's email); a tunnel ingress rule to `127.0.0.1:8600` with
  `access.required: true` and the new audience tag.
- Backups: nothing new. The data is in Supabase Postgres, which `backup.sh`
  already dumps.
- Monitoring: the unit's failure goes to ntfy (`notify@`). Add a log line per sent
  reminder.

## Testing

- Go: tests against `postgres-test` (port 5433), never the real data, as in canvas.
  Cover the list rules (including the IST date edge at midnight), each action's
  field effects, the area/project check, the reminder loop (due, failed post,
  late by 12 hours, edited time), the Access check, and the migrations (up and
  down on a copy of the real schema).
- The backfill and the migrations run first on a copy of the real data, with counts
  checked before and after. The copy goes into a throwaway container of the same
  image as `supabase-db` (`supabase/postgres:17.6.1.136`), not into
  `postgres-test`, which is Postgres 18 (builder's call).
- App: unit tests (Vitest) for the date logic; Playwright end-to-end tests at an
  iPhone viewport for the four daily jobs.

## Risks to test first

1. **The Access login inside a Home Screen app on iOS.** iOS keeps a separate
   cookie store for Home Screen apps; the email-code login of Access must work
   there and last. Test with a blank page behind Access before building the app.
   If it fails, fall back to the Safari tab, and look at the Access session
   length.
2. **A service worker behind Access** must not cache the Access login redirect.
3. **SSE through Cloudflare** must stream (no buffering) and survive idle periods.

## Switch day

1. Deploy, run the backfill, check the counts.
2. Gautam adds the to-dos that he created or changed in Things after 2026-11-27 by
   hand (his decision; changes to older to-dos in Things after that date are not
   carried over).
3. Gautam re-creates the 14 active repeating to-dos by hand until release 2.
4. He deletes Things.

## Left to the builder

- React libraries (router, data fetching, bottom sheet, time wheel, icons), the
  CSS approach, and the PWA setup.
- The JSON API's routes and shapes.
- The exact SQL of the views and queries (sqlc).
- How the 694-row undo is stored.
- Icons and colours, within "copy the screenshots".
