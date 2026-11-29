#!/usr/bin/env bash
# Dry run of the four migrations and the Things backfill on a COPY of the live
# database, in a throwaway container on 127.0.0.1:5499.
#
# Usage: scripts/dryrun.sh <copy of Things main.sqlite>
#
# The live server (container supabase-db, port 5432) is only read, with
# pg_dump. Nothing here reads deploy/.env: the database URL is set below, and
# the Go commands refuse port 5432 anyway. The container is removed on exit.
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

# A snapshot of the copy to compare with after 3x Down, and the checklist
# normalised for R12 (done_at has up to 7 decimals and comes back rounded to
# the microsecond, so both sides round to 6).
sql <<'SQL' >/dev/null
create schema dryrun;
create function dryrun.norm(c jsonb) returns jsonb language sql immutable as $$
  select coalesce(jsonb_agg(
    jsonb_set(e.item, '{done_at}', case when jsonb_typeof(e.item->'done_at') = 'number'
      then to_jsonb(trim_scale(round((e.item->>'done_at')::numeric, 6))) else 'null'::jsonb end)
    order by e.pos), '[]'::jsonb)
  from jsonb_array_elements(c) with ordinality as e(item, pos) $$;
create table dryrun.snap as select * from public.todos;
SQL

say "before"
B_TODOS=$(sql -c 'select count(*) from todos')
B_ITEMS=$(sql -c 'select coalesce(sum(jsonb_array_length(checklist)), 0) from todos')
B_ITEMS_TODOS=$(sql -c 'select count(*) from todos where jsonb_array_length(checklist) > 0')
B_BOTH=$(sql -c 'select count(*) from todos where area_id is not null and project_id is not null')
printf 'todos %s | checklist items %s in %s to-dos | both links %s\n' "$B_TODOS" "$B_ITEMS" "$B_ITEMS_TODOS" "$B_BOTH"

say "migrate up"
lifeos migrate
say "things export"
python3 -I "$ROOT/scripts/things_export.py" "$SQLITE" > "$WORK/things.csv"
printf 'csv rows: %s\n' "$(($(wc -l < "$WORK/things.csv") - 1))"
say "backfill"
lifeos backfill-things "$WORK/things.csv"
say "backfill again (must give the same numbers)"
lifeos backfill-things "$WORK/things.csv"

say "after up + backfill"
expect "todos unchanged" "$(sql -c 'select count(*) from todos')" "$B_TODOS"
expect "checklist_items = items before" "$(sql -c 'select count(*) from checklist_items')" "$B_ITEMS"
expect "to-dos with checklist items" "$(sql -c 'select count(distinct todo_id) from checklist_items')" "$B_ITEMS_TODOS"
expect "area_fix_20261129 rows = both links before" "$(sql -c 'select count(*) from lifeos_admin.area_fix_20261129')" "$B_BOTH"
expect "rows with both links" "$(sql -c 'select count(*) from todos where area_id is not null and project_id is not null')" 0
expect "updated_at unchanged on every to-do" "$(sql -c 'select count(*) from dryrun.snap s join todos t using (id) where s.updated_at is distinct from t.updated_at')" 0
expect "checklist_items.done_at between 2015 and now" "$(sql -c "select count(*) from checklist_items where done_at is not null and (done_at < '2015-01-01' or done_at > now())")" 0
printf 'checklist_items with done_at: %s of %s\n' "$(sql -c 'select count(*) from checklist_items where done_at is not null')" "$B_ITEMS"
echo "v_today rows: $(sql -c 'select count(*) from v_today')"
echo "things to-dos with no CSV row (stay inbox, no sort_order): $(sql -c "select count(*) from todos where source = 'things' and sort_order is null")"
echo "open untrashed Things to-dos by list, repeat templates left out (spec: 51 / 674+13 / 63-13):"
sql -F ' ' -c "select list, count(*) from todos where source = 'things' and status = 'open' and not trashed and repeat_rule is null group by list order by list"
echo "same, repeat templates included:"
sql -F ' ' -c "select list, count(*) from todos where source = 'things' and status = 'open' and not trashed group by list order by list"
echo "scheduled (anytime with start_on after today in IST): $(sql -c "select count(*) from todos where source = 'things' and status = 'open' and not trashed and repeat_rule is null and list = 'anytime' and start_on > (now() at time zone 'Asia/Kolkata')::date")"
echo "all to-dos by source and list:"
sql -F ' ' -c 'select source, list, count(*) from todos group by 1, 2 order by 1, 2'

say "migrate down x3"
for _ in 1 2 3; do lifeos migrate down; done
say "after 3x down"
expect "todos unchanged" "$(sql -c 'select count(*) from todos')" "$B_TODOS"
expect "checklist items in JSON" "$(sql -c 'select coalesce(sum(jsonb_array_length(checklist)), 0) from todos')" "$B_ITEMS"
expect "to-dos with checklist JSON" "$(sql -c 'select count(*) from todos where jsonb_array_length(checklist) > 0')" "$B_ITEMS_TODOS"
expect "rows with both links (area ids back)" "$(sql -c 'select count(*) from todos where area_id is not null and project_id is not null')" "$B_BOTH"
expect "checklist_items table gone" "$(sql -c "select to_regclass('public.checklist_items') is null")" t
expect "migrations left applied (00001)" "$(sql -c 'select count(*) from lifeos_admin.goose_db_version where is_applied and version_id > 0')" 1
expect "other columns identical to the copy (all rows)" "$(sql -c "select count(*) from dryrun.snap s join todos t using (id) where to_jsonb(s) - 'checklist' is distinct from to_jsonb(t) - 'checklist'")" 0
expect "checklist JSON equal, done_at rounded to 6 (R12)" "$(sql -c 'select count(*) from dryrun.snap s join todos t using (id) where dryrun.norm(s.checklist) is distinct from dryrun.norm(t.checklist)')" 0
echo "info: checklist md5 differs in raw form (done_at beyond 6 decimals): $(sql -c 'select count(*) from dryrun.snap s join todos t using (id) where md5(s.checklist::text) <> md5(t.checklist::text)')"

say "DRY RUN PASSED"
