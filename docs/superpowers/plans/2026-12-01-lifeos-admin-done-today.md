# Done today counter Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** "N done today" line at the top of Today, linking to the Logbook.

**Spec:** `docs/superpowers/specs/2026-12-01-lifeos-admin-done-today-design.md`

## Global Constraints

- Count: status `done`, not trashed, `(done_at at time zone 'Asia/Kolkata')::date = today`. Hidden at 0.
- No migration. Never commit `deploy/.env`, `web/dist`, `internal/store`, `.reference/`, `e2e/.token`.

## Review Focus

1. Done yesterday 23:59 IST (18:29 UTC): not counted. → Go test.
2. Canceled, trashed-done: not counted. → Go test.

### Task 1: Go

**Files:** `queries/sidebar.sql` (`CountDoneToday`), `internal/todos/model.go` (`Sidebar.DoneToday int json:"done_today"`),
`service.go` (Sidebar fills it), test `internal/todos/done_today_test.go`.

- [ ] Test FAIL → implement → `make generate` → `go test ./internal/...` PASS. Commit `feat(api): done today count in the sidebar`.

### Task 2: Web

**Files:** `api.ts` (`done_today?: number`), `components/DoneBar.tsx` (+test), `screens/ListScreen.tsx` (Today only).

- [ ] Test: hidden at 0 or missing; "3 done today" links to `/logbook`. Implement; `npm --prefix web test` PASS.
  Commit `feat(ui): done today counter in Today`.

### Task 3: Deploy

- [ ] `make test`; copy binary to `~/backups/lifeos-admin-bulk-when`; `make build && make install && sudo systemctl restart lifeos-admin`;
  smoke (local 403, public 302, hook 404); fast-forward main (no push without Gautam's ask).
