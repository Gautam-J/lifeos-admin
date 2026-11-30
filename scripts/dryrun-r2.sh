#!/usr/bin/env bash
# Dry run of release 2 (migrations 00005-00007, import-repeats, the first copy
# pass) on a COPY of the live database, in a throwaway container on
# 127.0.0.1:5499.
#
# Usage: scripts/dryrun-r2.sh <copy of Things main.sqlite>
#
# The live server (container supabase-db) is only read: pg_dump and one
# select, in read-only sessions. Nothing here reads deploy/.env: the database
# URL is set below, and the Go commands refuse the live ports anyway. The
# container is removed on exit, also on a failure.
set -euo pipefail

SQLITE=${1:?usage: scripts/dryrun-r2.sh <copy of Things main.sqlite>}
ROOT=$(cd "$(dirname "$0")/.." && pwd)
NAME=lifeos-dryrun
PORT=5499
IMAGE=supabase/postgres:17.6.1.136
# shortcut: dated for the go-live of 30 Nov 2026 (the four templates of the
# 1st are due at the first pass after midnight); change both for a later run.
COPY_AT=2026-12-01T00:05:00+05:30
COPY_DAY=2026-12-01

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
live() { docker exec -i -e PGOPTIONS='-c default_transaction_read_only=on' supabase-db "$@"; }
# lifeos <args>: run the binary against the dry-run container, never live.
lifeos() { LIFEOS_MIGRATE_DATABASE_URL=$DRYRUN_URL "$ROOT/bin/lifeos-admin" "$@"; }
copypass() { LIFEOS_DRYRUN_URL=$DRYRUN_URL "$WORK/copypass" "$@"; }
# expect <label> <got> <want>
expect() { [ "$2" = "$3" ] && printf 'ok    %-52s %s\n' "$1" "$2" || die "$1: got $2, want $3"; }
# The schema of public and lifeos_admin; \restrict lines carry a random key.
schema() { "$@" pg_dump -U supabase_admin -d postgres -n public -n lifeos_admin --no-owner -s | grep -v '^\\\(un\)\?restrict '; }

say "build"
(cd "$ROOT" && go build -o bin/lifeos-admin ./cmd/lifeos-admin && go build -o "$WORK/copypass" ./scripts/copypass)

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

say "restore a copy of live public and lifeos_admin"
sql -c 'drop schema public cascade' >/dev/null  # the dump creates it again
# The roles of live that the image lacks, so that the restore has no error at all.
missing=$(comm -23 <(live psql -U supabase_admin -d postgres -X -At -c 'select rolname from pg_roles' | sort) \
                   <(sql -c 'select rolname from pg_roles' | sort))
for role in $missing; do sql -c "create role \"$role\" nologin" >/dev/null; done
printf 'roles made for the restore: %s\n' "$(echo $missing)"
schema live > "$WORK/live-schema.sql"
if ! live pg_dump -U supabase_admin -d postgres -n public -n lifeos_admin --no-owner \
  | sql -q 2>"$WORK/restore.err" >/dev/null; then
  cat "$WORK/restore.err" >&2; die "pg_dump or restore failed"
fi
! grep -q 'ERROR:' "$WORK/restore.err" || { cat "$WORK/restore.err" >&2; die "errors while restoring"; }
# The dump creates public as a new schema, without the usage that public has by default.
sql -c 'grant usage on schema public to public' >/dev/null
diff -u "$WORK/live-schema.sql" <(schema docker exec "$NAME") || die "the restored schema differs from live"
echo "ok    restored schema = live (pg_dump -s), no restore error"

# The marker that migrate and import-repeats look for: without schema dryrun
# in the database they refuse to write, whatever the port.
sql -c 'create schema dryrun' >/dev/null

# The checks are read-only and the same ones as for the live switch.
export LIFEOS_CHECK_DATABASE_URL=$DRYRUN_URL
CHECKS=$ROOT/scripts/checks-r2.sh
SNAP=$WORK/snap

say "before"
"$CHECKS" before "$SNAP"

say "migrate up"
OUT=$(lifeos migrate); printf '%s\n' "$OUT"
expect "versions applied" "$(sed -n 's/^applied \([0-9]*\) .*/\1/p' <<<"$OUT" | paste -sd,)" 5,6,7

say "things repeats JSON"
python3 -I "$ROOT/scripts/things_repeats.py" "$SQLITE" > "$SNAP/repeats.json"
read -r JT JI < <(python3 -I -c 'import json, sys
d = json.load(open(sys.argv[1]))
print(len(d["templates"]), len(d["instances"]))' "$SNAP/repeats.json")
printf 'templates %s, copies %s\n' "$JT" "$JI"

fingerprint() { sql -c "select md5(string_agg(x, ',' order by x)) from (
  select to_jsonb(t)::text x from public.todos t union all
  select to_jsonb(r)::text from public.recurrences r union all
  select to_jsonb(c)::text from public.checklist_items c) s"; }

say "import-repeats, run 1"
OUT=$(lifeos import-repeats "$SNAP/repeats.json"); printf '%s\n' "$OUT"
expect "import result" "$(tail -n 1 <<<"$OUT")" "{Inserted:$JT Skipped:0 Linked:$JI}"

say "checks after"
"$CHECKS" after "$SNAP"
FP=$(fingerprint)

say "import-repeats, run 2 (must change nothing)"
OUT=$(lifeos import-repeats "$SNAP/repeats.json"); printf '%s\n' "$OUT"
expect "import result" "$(tail -n 1 <<<"$OUT")" "{Inserted:0 Skipped:$JT Linked:0}"
expect "todos, recurrences, checklist_items unchanged" "$(fingerprint)" "$FP"

say "copy pass at $COPY_AT"
due() { sql -c "select count(*) from public.recurrences where next_on <= '$COPY_DAY'"; }
copies() { sql -c "select coalesce(string_agg(repeat_of::text, ',' order by repeat_of), '') from public.todos where source = 'lifeos-admin' and repeat_of is not null"; }
DUE=$(sql -c "select string_agg(todo_id::text, ',' order by todo_id) from public.recurrences where next_on <= '$COPY_DAY'")
expect "templates due by $COPY_DAY" "$(due)" 4
expect "of them monthly on the 1st" "$(sql -c "select count(*) from public.recurrences where next_on <= '$COPY_DAY' and unit = 'month' and month_day = 1 and every = 1")" 4
expect "pass 1" "$(copypass "$COPY_AT")" "made 4, skipped 0"
expect "copies made = templates due (their ids)" "$(copies)" "$DUE"
expect "copies on $COPY_DAY" "$(sql -c "select count(*) from public.todos where repeat_of is not null and source = 'lifeos-admin' and start_on = '$COPY_DAY'")" 4
expect "templates still due by $COPY_DAY" "$(due)" 0
echo "info: the copies (id, template, start_on, remind_at, sort_order):"
sql -c "select id || ' ' || repeat_of || ' ' || start_on || ' ' || coalesce(remind_at::text, '-') || ' ' || sort_order from public.todos where repeat_of is not null and source = 'lifeos-admin' order by id" | sed 's/^/        /'
ITEMS=$(sql -c "select count(*) from public.checklist_items c join public.todos t on t.id = c.todo_id where t.source = 'lifeos-admin' and t.repeat_of is not null")
printf 'info: checklist items copied: %s\n' "$ITEMS"
FP=$(fingerprint)
expect "pass 2" "$(copypass "$COPY_AT")" "made 0, skipped 0"
expect "todos, recurrences, checklist_items unchanged" "$(fingerprint)" "$FP"

say "migrate down x3"
OUT=$(for _ in 1 2 3; do lifeos migrate down; done); printf '%s\n' "$OUT"
expect "versions reverted" "$(sed -n 's/^reverted \([0-9]*\) .*/\1/p' <<<"$OUT" | paste -sd,)" 7,6,5
"$CHECKS" after --down "$SNAP" | tee "$WORK/down.out"
expect "rows added since before = the copies" "$(grep '^added ' "$WORK/down.out")" \
  "added todos=4 areas=0 projects=0 checklist_items=$ITEMS"
diff -u "$WORK/live-schema.sql" <(schema docker exec "$NAME") || die "the schema after down differs from live"
echo "ok    schema after down = live (pg_dump -s of public and lifeos_admin)"

say "DRY RUN PASSED"
