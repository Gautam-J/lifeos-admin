#!/usr/bin/env bash
# Dry run of the four migrations and the Things backfill on a COPY of the live
# database, in a throwaway container on 127.0.0.1:5499.
#
# Usage: scripts/dryrun.sh <copy of Things main.sqlite>
#
# The live server (container supabase-db, port 5432) is only read, with
# pg_dump. Nothing here reads deploy/.env: the database URL is set below, and
# the Go commands refuse the live ports anyway. The container is removed on exit.
set -euo pipefail

SQLITE=${1:?usage: scripts/dryrun.sh <copy of Things main.sqlite>}
ROOT=$(cd "$(dirname "$0")/.." && pwd)
NAME=lifeos-dryrun
PORT=5499
IMAGE=supabase/postgres:17.6.1.136

WORK=$(mktemp -d)
cleanup() {
  docker rm -f "$NAME" >/dev/null 2>&1 || true
  rm -rf "$WORK"
}
trap cleanup EXIT

# Random password, only in this shell's environment: never in an argument.
POSTGRES_PASSWORD=$(python3 -I -c 'import secrets; print(secrets.token_hex(16))')
export POSTGRES_PASSWORD
DRYRUN_URL="postgres://supabase_admin:${POSTGRES_PASSWORD}@127.0.0.1:${PORT}/postgres?sslmode=disable"

say() { printf '\n== %s\n' "$*"; }
die() { printf 'DRY RUN FAILED: %s\n' "$*" >&2; exit 1; }
sql() { docker exec -i "$NAME" psql -U supabase_admin -d postgres -X -At -v ON_ERROR_STOP=1 "$@"; }
# lifeos <args>: run the binary against the dry-run container, never live.
lifeos() { LIFEOS_MIGRATE_DATABASE_URL=$DRYRUN_URL "$ROOT/bin/lifeos-admin" "$@"; }
# expect <label> <got> <want>
expect() { [ "$2" = "$3" ] && printf 'ok    %-52s %s\n' "$1" "$2" || die "$1: got $2, want $3"; }

say "build"
(cd "$ROOT" && go build -o bin/lifeos-admin ./cmd/lifeos-admin)

say "start $NAME on 127.0.0.1:$PORT"
docker rm -f "$NAME" >/dev/null 2>&1 || true
docker run -d --rm --name "$NAME" -e POSTGRES_PASSWORD -p "127.0.0.1:$PORT:5432" "$IMAGE" >/dev/null
# The first server of the image listens on the socket only; TCP means the final one.
ok=0
for _ in $(seq 1 90); do
  if docker exec "$NAME" psql -h 127.0.0.1 -U supabase_admin -d postgres -Atc 'select 1' >/dev/null 2>&1; then
    ok=$((ok + 1)); [ "$ok" -ge 3 ] && break
  else
    ok=0
  fi
  sleep 2
done
[ "$ok" -ge 3 ] || die "the container did not become ready"

say "restore a copy of live public"
sql -c 'drop schema public cascade' >/dev/null  # the dump creates it again
sql -c 'create role lifeos_admin nologin' >/dev/null
if ! docker exec -e PGOPTIONS='-c default_transaction_read_only=on' supabase-db \
    pg_dump -U supabase_admin -d postgres -n public --no-owner \
  | docker exec -i "$NAME" psql -U supabase_admin -d postgres -X -q 2>"$WORK/restore.err" >/dev/null; then
  die "pg_dump or restore failed"
fi
# Only the two roles that the dry-run container does not have may be missing.
unexpected=$(grep 'ERROR:' "$WORK/restore.err" | grep -vE 'role "(grafana_reader|dbeaver_ro)" does not exist' || true)
[ -z "$unexpected" ] || { printf '%s\n' "$unexpected" >&2; die "unexpected errors while restoring"; }
printf 'restore errors, all expected (missing roles): %s\n' "$(grep -c 'ERROR:' "$WORK/restore.err" || true)"

# The marker that migrate and backfill-things look for: without schema dryrun
# in the database they refuse to write, whatever the port.
sql -c 'create schema dryrun' >/dev/null

# The checks are read-only and the same ones as for the live switch.
export LIFEOS_CHECK_DATABASE_URL=$DRYRUN_URL
CHECKS=$ROOT/scripts/checks.sh

say "before"
"$CHECKS" before "$WORK/snap"

say "migrate up"
lifeos migrate

say "things export"
python3 -I "$ROOT/scripts/things_export.py" "$SQLITE" > "$WORK/things.csv"
CSV_ROWS=$(($(wc -l < "$WORK/things.csv") - 1))
printf 'csv rows: %s\n' "$CSV_ROWS"

fingerprint() { sql -c "select md5(string_agg(id || '/' || list || '/' || coalesce(sort_order::text, '-') || '/' || updated_at::text, ',' order by id)) from todos"; }
runs() { sql -c 'select count(*) from lifeos_admin.backfill_runs'; }

say "backfill, run 1"
RUN1=$(lifeos backfill-things "$WORK/things.csv")
printf '%s\n' "$RUN1"
FP1=$(fingerprint)
expect "Matched = rows of the CSV" "$(sed -n 's/.*Matched:\([0-9]*\).*/\1/p' <<<"$RUN1")" "$CSV_ROWS"
expect "backfill_runs rows" "$(runs)" 1

say "backfill, run 2 (must be refused and change nothing)"
if RUN2=$(lifeos backfill-things "$WORK/things.csv" 2>&1); then die "run 2 did not fail"; fi
printf '%s\n' "$RUN2"
grep -q -- '--again' <<<"$RUN2" || die "run 2 did not say --again"
expect "to-dos unchanged by the refused run" "$(fingerprint)" "$FP1"
expect "backfill_runs rows" "$(runs)" 1

say "backfill, run 3 with --again (same result as run 1)"
RUN3=$(lifeos backfill-things --again "$WORK/things.csv")
printf '%s\n' "$RUN3"
expect "run 3 = run 1" "$RUN3" "$RUN1"
expect "to-dos unchanged by run 3" "$(fingerprint)" "$FP1"
expect "backfill_runs rows" "$(runs)" 2

"$CHECKS" after --csv "$WORK/things.csv" "$WORK/snap"

say "migrate down x3"
for _ in 1 2 3; do lifeos migrate down; done
"$CHECKS" after --down "$WORK/snap"

say "DRY RUN PASSED"
