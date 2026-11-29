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
  `CF_ACCESS_TEAM` and `LIFEOS_AUD` in the environment.
- `make migrate` applies the migrations to `LIFEOS_MIGRATE_DATABASE_URL`.
- `make install` copies the binary to `/usr/local/bin/lifeos-admin`.
