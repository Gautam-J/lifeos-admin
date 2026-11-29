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
  `CF_ACCESS_TEAM`, `LIFEOS_AUD` and `LIFEOS_NTFY_TOKEN` in the environment.
- `make migrate` applies the migrations to `LIFEOS_MIGRATE_DATABASE_URL`.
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
6. In `/etc/cloudflared/config.yml`, before the 404 rule:

   ```yaml
     - hostname: lifeos.neoquant.trade
       service: http://127.0.0.1:8600
       originRequest:
         access:
           required: true
           teamName: aged-breeze-aafb
           audTag:
             - <AUD>
   ```

7. `sudo systemctl restart cloudflared`.
8. Check from the Pi:
   - `curl -s -o /dev/null -w '%{http_code}' https://lifeos.neoquant.trade/`
     gives `302` or `401`: Access answers, not the app.
   - `curl -s -o /dev/null -w '%{http_code}' -H 'Cf-Access-Jwt-Assertion: x' http://127.0.0.1:8600/`
     gives `403`.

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
