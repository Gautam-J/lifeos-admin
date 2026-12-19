# lifeos-admin

A to-do web app in the style of Things 3, for one user. A Go server (chi,
pgx) serves a React app (Vite, TypeScript) and a JSON API over Postgres.
It listens on `127.0.0.1:8600` behind Cloudflare Access.

Design: `docs/superpowers/specs/2026-11-29-lifeos-admin-design.md`.

## Commands

- `make test` runs `go vet`, the Go tests and the web tests. It needs
  `deploy/.env` with `TEST_PG_PASSWORD` for the tests that use a database.
- `make build` builds the web app, then `bin/lifeos-admin`.
- `make run` serves the app. It needs `LIFEOS_DATABASE_URL`,
  `CF_ACCESS_TEAM`, `LIFEOS_AUD`, `LIFEOS_NTFY_TOKEN` and `LIFEOS_HOOK_KEY` in
  the environment.
- `make migrate` applies the migrations to `LIFEOS_MIGRATE_DATABASE_URL`. It
  refuses the live database (ports 5432, 5435, 6543) and any database
  without a schema `dryrun`; see the go-live runbook for the live run.
- `scripts/dryrun.sh <copy of main.sqlite>` runs the migrations and the Things
  backfill on a copy of live in a throwaway container, with the checks of
  `scripts/checks.sh`, and removes the container. It only reads live.
- `make install` copies the binary to `/usr/local/bin/lifeos-admin`.
- `make e2e-server` serves the app on `127.0.0.1:8601` over a fresh test
  database with made-up data, and writes a token to `e2e/.token`. Run
  `make web` first after a change to `web/`. With it running, in `e2e/`
  (one time: `npm ci`), `npx playwright test` runs the browser tests at an
  iPhone 15 viewport in Chromium.

## First deploy

The Access application "LifeOS admin" (session 730h) and the DNS record
`lifeos.neoquant.trade` exist since 2026-11-29; the Cloudflare API made
them. Its audience tag is on the page of the application.

1. ntfy (container `infra-ntfy-1`): `ntfy user add lifeos` (the password is
   `NTFY_PASSWORD`), `ntfy access lifeos lifeos-reminders write-only`,
   `ntfy token add lifeos` (the token is `LIFEOS_NTFY_TOKEN`).
2. `cp deploy/.env.example deploy/.env && chmod 600 deploy/.env`, then fill
   in every value.
3. `deploy/create-role.sh` makes the Postgres role `lifeos_admin`.
4. `make install` builds the binary and copies it to `/usr/local/bin`.
5. `sudo cp deploy/lifeos-admin.service /etc/systemd/system/`, then
   `sudo systemctl daemon-reload && sudo systemctl enable --now lifeos-admin`.
6. In the Cloudflare dashboard, add the Access application "LifeOS hook":
   path `lifeos.neoquant.trade/hook/r`, policy Bypass, Everyone. The ntfy
   buttons POST to `/hook/r/{id}/{action}?n=…&s=…` from the phone, which has
   no Access login; the app checks the signature (`LIFEOS_HOOK_KEY`) itself.
   `LIFEOS_HOOK_KEY` is 32 random bytes in hex (`openssl rand -hex 32`),
   in `deploy/.env` and in Supabase Vault as `lifeos/hook_key`.
7. In `/etc/cloudflared/config.yml`, before the 404 rule, and with the hook
   rule (no `access`) before the app rule:

   ```yaml
     - hostname: lifeos.neoquant.trade
       path: ^/hook/r/
       service: http://127.0.0.1:8600
     - hostname: lifeos.neoquant.trade
       service: http://127.0.0.1:8600
       originRequest:
         access:
           required: true
           teamName: aged-breeze-aafb
           audTag:
             - <AUD>
   ```

8. `sudo systemctl restart cloudflared`.
9. Check from the Pi:
   - `curl -s -o /dev/null -w '%{http_code}' https://lifeos.neoquant.trade/`
     gives `302` or `401`: Access answers, not the app.
   - `curl -s -o /dev/null -w '%{http_code}' -H 'Cf-Access-Jwt-Assertion: x' http://127.0.0.1:8600/`
     gives `403`.
   - `curl -s -o /dev/null -w '%{http_code}' -X POST 'https://lifeos.neoquant.trade/hook/r/1/done?n=1&s=x'`
     gives `403`: the app answers (bad signature), not Access. `/` still
     gives `302`.
   - `curl -s -o /dev/null -w '%{http_code}' -X POST 'https://lifeos.neoquant.trade/hook/r/1/snooze?n=1&s=x'`
     must give `404`: only the new handler answers 404 (the Access check
     answers 403).

## Go-live runbook (Task 17)

Do this in one sitting, after a dry run of the same day passes
(`scripts/dryrun.sh`), and before the new skill zip of Task 16 is uploaded.
The old skill does not keep working in the meantime: migration 00003 drops
`todos.checklist`, so the claude.ai copy of the old skill fails on checklists
until the new zip is uploaded (the area trigger covers only the both-links
case, not checklists or `list`). Use a fresh copy of the Things export (the export
folder is read-only; never write there). Keep `<dir>` and the CSV out of git:
they hold your to-dos.

1. **Backup.** `docker exec supabase-db pg_dump -U supabase_admin -d postgres -n public --no-owner -Fc > ~/backups/lifeos-before-release1-$(date +%F).dump`
   (a folder outside the repo). Check that the file is not empty.
2. **Checks before.** `( set -a; . deploy/.env; set +a; export LIFEOS_CHECK_DATABASE_URL="$LIFEOS_MIGRATE_DATABASE_URL"; scripts/checks.sh before <dir> )`.
   Never type the URL: it holds the password and would land in your shell
   history. It is read-only (every session is `default_transaction_read_only=on`) and it
   keeps the snapshot as a local file. Compare its numbers with the dry run of
   the same day: they must be the same unless you changed to-dos in between.
3. **Migrate.** `( set -a; . deploy/.env; set +a; bin/lifeos-admin migrate --live )`.
   The URL comes from `deploy/.env` inside the subshell, for this one command
   only; never type it. `make migrate` refuses live on purpose. `--live` is the only way to
   unlock live: no environment variable does.
4. **Export and backfill.** `python3 -I scripts/things_export.py <copy of main.sqlite> > <csv>`,
   then `( set -a; . deploy/.env; set +a; bin/lifeos-admin backfill-things <csv> --live )`.
   It runs once: a second run is refused and changes nothing; `--again` (a
   separate flag from `--live`) runs it one more time.
5. **Checks after.** `( set -a; . deploy/.env; set +a; export LIFEOS_CHECK_DATABASE_URL="$LIFEOS_MIGRATE_DATABASE_URL"; scripts/checks.sh after --csv <csv> <dir> )`.
   Every line must say `ok`. Compare the counts with the dry run of the same
   day: to-dos, checklist items, area-fix rows, to-dos by list. The open
   to-dos by list may differ by the to-dos you finished since the export.
6. **Deploy.** `make install`, then `sudo systemctl restart lifeos-admin`, and
   the checks of "First deploy".

To go back (no new writes yet): `migrate down --live` three times, then
`scripts/checks.sh after --down <dir>` (same subshell as step 2). The table
`lifeos_admin.backfill_runs` survives `migrate down`, so after a rollback the
backfill refuses to run: to redo it, run `backfill-things <csv> --again --live`.
`migrate down` also drops `list`, `sort_order`, `remind_at` and `notified_at`,
so lists, orders and reminders set since go-live are lost on a rollback; if
that matters, restore from the backup of step 1 instead.

## Release 2 go-live runbook

Migrations 00005-00007 and the import of the 14 Things repeat templates. Do
it in one sitting, before midnight IST (the four templates of the 1st get
their December copy from the first pass after midnight), after `make test`,
`make e2e` and a dry run of the same day pass on `feat/release-2`:
`scripts/dryrun-r2.sh <fresh copy of main.sqlite>` must end with `DRY RUN
PASSED` (it also builds `bin/lifeos-admin`). The dry run of 30 Nov 2026 gave
6297 to-dos, 2479 checklist items, 17 areas, 39 projects, 14 templates and
`{Inserted:14 Skipped:0 Linked:3}`.

Run every command from the repository. Each command that needs the live URL
reads it from `deploy/.env` in a subshell, for that one command: never type
the URL (it holds the password and would land in your shell history). `<dir>`
(mode 700, made by `checks-r2.sh before`) holds a copy of your to-dos: keep it
out of git.

1. **Stop the app.** `sudo systemctl stop lifeos-admin`. It stays stopped until
   step 8, so that no reminder or repeat pass writes between the checks
   (preflight F27).
2. **Backup.** `docker exec supabase-db pg_dump -U supabase_admin -d postgres -n public -n lifeos_admin --no-owner -Fc > ~/backups/lifeos-before-release2-$(date +%F).dump`,
   then `docker exec -i supabase-db pg_restore -l < ~/backups/lifeos-before-release2-$(date +%F).dump | grep -E 'TABLE public todos|FUNCTION lifeos_admin'`
   lists the table and the functions. Keep the release 1 binary:
   `cp /usr/local/bin/lifeos-admin ~/backups/lifeos-admin-release1`.
3. **Checks before.** `( set -a; . deploy/.env; set +a; export LIFEOS_CHECK_DATABASE_URL="$LIFEOS_MIGRATE_DATABASE_URL"; scripts/checks-r2.sh before <dir> )`.
   Read-only. The counts must be the dry run's, apart from to-dos changed
   since.
4. **Migrate.** `( set -a; . deploy/.env; set +a; bin/lifeos-admin migrate --live )`
   prints `applied 5`, `applied 6`, `applied 7`.
5. **Import the repeats.** `python3 -I scripts/things_repeats.py <fresh copy of main.sqlite> > <dir>/repeats.json`,
   then `( set -a; . deploy/.env; set +a; bin/lifeos-admin import-repeats <dir>/repeats.json --live )`.
   Its last line must be `{Inserted:14 Skipped:0 Linked:3}` (the dry run's
   line). A second run would print `{Inserted:0 Skipped:14 Linked:0}` and
   change nothing.
6. **Checks after.** `( set -a; . deploy/.env; set +a; export LIFEOS_CHECK_DATABASE_URL="$LIFEOS_MIGRATE_DATABASE_URL"; scripts/checks-r2.sh after <dir> )`.
   Every line `ok`, then `CHECKS PASSED (after)`; together with the import
   line of step 5 that is the go. The read-only check of ruling R2-6 is among
   them; by hand it is
   `docker exec -e PGOPTIONS='-c default_transaction_read_only=on' supabase-db psql -U supabase_admin -d postgres -X -At -c "select pg_get_userbyid(proowner), prosecdef, proconfig from pg_proc where proname = 'new_on_top'"`
   → `supabase_admin|t|{"search_path=\"\""}`.
7. **Install.** `make install` (it builds the web app and the binary).
8. **Start the app.** `sudo systemctl start lifeos-admin`.
9. **Smoke checks** (no iPhone needed):
   - `curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8600/` → `403`
     (no Access token).
   - `curl -s -o /dev/null -w '%{http_code}' https://lifeos.neoquant.trade/` → `302`.
   - `journalctl -u lifeos-admin -n 50 --no-pager` shows `lifeos-admin is listening`
     with `addr=127.0.0.1:8600` and `repeats: loop started`, and no `ERROR`.
     After midnight IST it shows four `repeats: copy` lines with
     `date=2026-12-01`.

To go back (only if a step above fails): `sudo systemctl stop lifeos-admin`;
if step 4 ran, `( set -a; . deploy/.env; set +a; bin/lifeos-admin migrate down --live )`
three times (prints `reverted 7`, `6`, `5`; the release 2 build, which knows
00005-00007) and `scripts/checks-r2.sh after --down <dir>` (same subshell as
step 3): every row of the snapshot comes back equal, rows added since are
counted on its `added` line; then `sudo install -m 0755 ~/backups/lifeos-admin-release1 /usr/local/bin/lifeos-admin`
and `sudo systemctl start lifeos-admin`. `migrate down` loses what lives
only in the new columns: the Today order (`today_order`), the links of copies
to their template (`repeat_of`), every repeat rule (`recurrences`), and the
order (`sort_order`) and trash (`trashed`) of areas and projects, so an area or
project trashed since go-live is back in the lists. Copies made since stay as
plain to-dos. If that matters, restore from the backup of step 2 instead.

## Release 3b go-live runbook

Migrations 00009 and 00010: sent reminders lose `remind_at` and keep
`notified_at`; areas and projects get `icon` and `icon_color`, the emoji
leave the names and `areas.emoji` is dropped. Do "First deploy" steps 6 to 8
for the hook route first (add `LIFEOS_HOOK_KEY` to `deploy/.env`), then, from
the repository, with the same subshell pattern as release 2 (never type the
live URL):

1. **Stop the app.** `sudo systemctl stop lifeos-admin`. The old binary must
   not run while the migration drops `areas.emoji`.
2. **Backup.** `docker exec supabase-db pg_dump -U supabase_admin -d postgres -n public -n lifeos_admin --no-owner -Fc > ~/backups/lifeos-before-release3b-$(date +%F).dump`,
   and `cp /usr/local/bin/lifeos-admin ~/backups/lifeos-admin-release3a`.
3. **Migrate.** `( set -a; . deploy/.env; set +a; bin/lifeos-admin migrate --live )`
   prints `applied 9`, `applied 10`.
4. **Install and start.** `make install`, then `sudo systemctl start lifeos-admin`.
5. **Smoke checks.** The `curl` checks of "First deploy" step 9, including
   the `snooze` one that must give `404`, and
   `journalctl -u lifeos-admin -n 50 --no-pager` shows `lifeos-admin is
   listening` and no `ERROR`.
6. **Phone.** A reminder shows 3 buttons (Done, In 1 hour, Tomorrow 9:00);
   each acts, and a second tap does nothing.

To go back: stop the app, `migrate down --live` twice, put the release 3a
binary back and start it. `migrate down` restores an empty `areas.emoji`
column; it does not bring back the emoji in the names or the cleared reminder
times: restore from the backup of step 2 for those.

## Habits go-live runbook

Migration 00018 and the Habits screens. From the repository, after `make test`
passes on the branch, with the same subshell pattern as release 2 (never type
the live URL):

1. **Backup.** `docker exec supabase-db pg_dump -U supabase_admin -d postgres -n public -n lifeos_admin --no-owner -Fc > ~/backups/lifeos-before-habits-$(date +%F).dump`,
   and `cp /usr/local/bin/lifeos-admin ~/backups/lifeos-admin-before-habits`.
2. **Build.** `make build`.
3. **Migrate.** `( set -a; . deploy/.env; set +a; bin/lifeos-admin migrate --live )`
   prints `applied 18`. The old binary keeps working after it: the migration
   only adds rights, policies and triggers.
4. **Install and restart.** `make install`, then `sudo systemctl restart lifeos-admin`.
5. **Smoke checks.** `journalctl -u lifeos-admin -n 50 --no-pager` shows
   `lifeos-admin is listening` and no `ERROR`; on the phone, Home shows
   Habits, and ticking one there shows up in
   `select * from habit_logs where source = 'lifeos-admin'`.

To go back: `migrate down --live` once, put the old binary back and restart.
Logs the app wrote stay in `habit_logs`.

## Spike (2026-11-29)

Gautam runs these on his iPhone.

1. Safari to `https://lifeos.neoquant.trade`, email code: the page shows
   "LifeOS" and the ping count grows every 30 s for 5 minutes.
   result: pass. The count grew by 1 every 30 s.
2. Share, Add to Home Screen, open the icon: does it ask for the email code?
   Does the page load and the ping count grow?
   result: pass. No new email code; the page loads and the count grows.
3. Close the app, open it again after 1 hour: still logged in?
   result: pass. Still logged in.
4. Subscribe to `lifeos-reminders` in the ntfy iOS app, send a test with
   `Click: https://lifeos.neoquant.trade/t/1`, tap it: Safari opens; does it
   ask for the email code?
   result: pass. The tap opens Safari with no email code.
