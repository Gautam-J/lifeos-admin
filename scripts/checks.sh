#!/usr/bin/env bash
# Read-only checks of the migrations and the Things backfill, for the dry run
# and for the live switch (Task 17).
#
#   LIFEOS_CHECK_DATABASE_URL=<url> scripts/checks.sh before <dir>
#   LIFEOS_CHECK_DATABASE_URL=<url> scripts/checks.sh after [--csv <things.csv>] <dir>
#   LIFEOS_CHECK_DATABASE_URL=<url> scripts/checks.sh after --down <dir>
#
# before   records counts (counts.txt) and a snapshot of every to-do
#          (todos.csv) in <dir>. Run it before the migrations.
# after    checks the database after the migrations and the backfill, against
#          the snapshot: counts, the area fix, updated_at and every other
#          column unchanged, done_at in range, v_today runs.
# after --down  checks it after `migrate down` three times: the original data is back.
#
# The URL is read from the environment, not from an argument, so that the
# password is not in the process list. <dir> holds a copy of all to-dos: keep
# it private (it is created with mode 700) and never commit it.
#
# Why this cannot write to the target: every session starts with
# default_transaction_read_only=on (PGOPTIONS), the script checks that it is
# on, and it only sends select and COPY ... TO STDOUT. The snapshots are
# files on this machine: no snapshot table, so not even schema dryrun is
# written. It never reads deploy/.env. It runs psql from the supabase image
# with --network host, because this machine has no psql of its own.
set -euo pipefail

IMAGE=${CHECKS_PSQL_IMAGE:-supabase/postgres:17.6.1.136}
: "${LIFEOS_CHECK_DATABASE_URL:?set LIFEOS_CHECK_DATABASE_URL to the database to check}"
export LIFEOS_CHECK_DATABASE_URL

MODE=${1:-}; shift || true
DOWN=0; CSV=""
while [ $# -gt 1 ]; do
  case $1 in
    --down) DOWN=1; shift ;;
    --csv) CSV=${2:?--csv needs a file}; shift 2 ;;
    *) break ;;
  esac
done
DIR=${1:-}
[ -n "$DIR" ] && { [ "$MODE" = before ] || [ "$MODE" = after ]; } || { sed -n 2,12p "$0" >&2; exit 2; }
[ "$MODE" = after ] || { [ "$DOWN" = 0 ] && [ -z "$CSV" ]; } || { echo "--down and --csv are for the mode after" >&2; exit 2; }
umask 077
[ "$MODE" = before ] && mkdir -p "$DIR"

die() { printf 'CHECK FAILED: %s\n' "$*" >&2; exit 1; }
psql_url() {
  docker run --rm -i --network host -e LIFEOS_CHECK_DATABASE_URL \
    -e PGOPTIONS='-c default_transaction_read_only=on' --entrypoint sh "$IMAGE" \
    -c 'exec psql "$LIFEOS_CHECK_DATABASE_URL" -X -At -v ON_ERROR_STOP=1'
}
expect() { [ "$2" = "$3" ] && printf 'ok    %-52s %s\n' "$1" "$2" || die "$1: got $2, want $3"; }
snapshot() { echo 'copy (select id, to_jsonb(t) from public.todos t order by id) to stdout with csv' | psql_url > "$1"; }
# counts <sql file content> prints key=value lines into the array C.
declare -A C
load() { C=(); while IFS== read -r k v; do [ -n "$k" ] && C[$k]=$v; done; }

[ "$(echo "select current_setting('transaction_read_only')" | psql_url)" = on ] || die "the session is not read-only"

if [ "$MODE" = before ]; then
  psql_url <<'SQL' > "$DIR/counts.txt"
select 'todos=' || count(*) from public.todos;
select 'items=' || coalesce(sum(jsonb_array_length(checklist)), 0) from public.todos;
select 'items_todos=' || count(*) from public.todos where jsonb_array_length(checklist) > 0;
select 'both=' || count(*) from public.todos where area_id is not null and project_id is not null;
SQL
  snapshot "$DIR/todos.csv"
  printf 'before: %s | snapshot of %s to-dos in %s\n' "$(paste -sd' ' "$DIR/counts.txt")" "$(wc -l < "$DIR/todos.csv")" "$DIR"
  exit 0
fi

[ -s "$DIR/counts.txt" ] && [ -s "$DIR/todos.csv" ] || die "run 'before' first: $DIR has no snapshot"
declare -A B
while IFS== read -r k v; do B[$k]=$v; done < "$DIR/counts.txt"

if [ "$DOWN" = 0 ]; then
  echo "== after Up + backfill"
  OUT=$(psql_url <<'SQL'
select 'todos=' || count(*) from public.todos;
select 'items=' || count(*) from public.checklist_items;
select 'items_todos=' || count(distinct todo_id) from public.checklist_items;
select 'area_fix=' || count(*) from lifeos_admin.area_fix_20261129;
select 'both=' || count(*) from public.todos where area_id is not null and project_id is not null;
select 'bad_done_at=' || count(*) from public.checklist_items where done_at is not null and (done_at < '2015-01-01' or done_at > now());
select 'done_at_n=' || count(*) from public.checklist_items where done_at is not null;
select 'v_today=' || count(*) from public.v_today;
select 'things_unsorted=' || count(*) from public.todos where source = 'things' and sort_order is null;
select 'things_sorted=' || count(*) from public.todos where source = 'things' and sort_order is not null;
select 'migrations=' || count(*) from lifeos_admin.goose_db_version where is_applied and version_id > 0;
SQL
  )
  load <<<"$OUT"
  expect "todos unchanged" "${C[todos]}" "${B[todos]}"
  expect "checklist_items = items before" "${C[items]}" "${B[items]}"
  expect "to-dos with checklist items" "${C[items_todos]}" "${B[items_todos]}"
  expect "area_fix_20261129 rows = both links before" "${C[area_fix]}" "${B[both]}"
  expect "rows with both links" "${C[both]}" 0
  expect "checklist_items.done_at between 2015 and now" "${C[bad_done_at]}" 0
  expect "migrations applied" "${C[migrations]}" 4
  expect "Things to-dos without a CSV row (no sort_order)" "${C[things_unsorted]}" 0
  if [ -n "$CSV" ]; then
    expect "Things to-dos sorted = rows of the CSV" "${C[things_sorted]}" "$(($(wc -l < "$CSV") - 1))"
  fi
  echo "info: checklist_items with done_at ${C[done_at_n]}; v_today rows ${C[v_today]}"
  echo "info: to-dos by source and list:"
  echo "select source || ' ' || list || ' ' || count(*) from public.todos group by source, list order by source, list" | psql_url | sed 's/^/        /'
  echo "info: open, untrashed to-dos of source things by list (repeat templates left out):"
  echo "select list || ' ' || count(*) from public.todos where source = 'things' and status = 'open' and not trashed and repeat_rule is null group by list order by list" | psql_url | sed 's/^/        /'
  echo "info: with repeat templates (open ones are someday):"
  echo "select list || ' ' || count(*) from public.todos where source = 'things' and status = 'open' and not trashed group by list order by list" | psql_url | sed 's/^/        /'
else
  echo "== after 3x Down"
  OUT=$(psql_url <<'SQL'
select 'todos=' || count(*) from public.todos;
select 'items=' || coalesce(sum(jsonb_array_length(checklist)), 0) from public.todos;
select 'items_todos=' || count(*) from public.todos where jsonb_array_length(checklist) > 0;
select 'both=' || count(*) from public.todos where area_id is not null and project_id is not null;
select 'items_table_gone=' || (to_regclass('public.checklist_items') is null);
select 'area_fix_gone=' || (to_regclass('lifeos_admin.area_fix_20261129') is null);
select 'list_gone=' || not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'todos' and column_name = 'list');
select 'migrations=' || count(*) from lifeos_admin.goose_db_version where is_applied and version_id > 0;
SQL
  )
  load <<<"$OUT"
  expect "todos unchanged" "${C[todos]}" "${B[todos]}"
  expect "checklist items in JSON" "${C[items]}" "${B[items]}"
  expect "to-dos with checklist JSON" "${C[items_todos]}" "${B[items_todos]}"
  expect "rows with both links (area ids back)" "${C[both]}" "${B[both]}"
  expect "checklist_items table gone" "${C[items_table_gone]}" true
  expect "area_fix_20261129 table gone" "${C[area_fix_gone]}" true
  expect "todos.list column gone" "${C[list_gone]}" true
  expect "migrations left applied (00001)" "${C[migrations]}" 1
fi

# The snapshot of now against the one of before, row by row.
snapshot "$DIR/todos_after.csv"
python3 -I - "$DIR/todos.csv" "$DIR/todos_after.csv" "$DOWN" <<'PY' || die "the to-dos differ from the snapshot"
import csv, json, sys
from decimal import Decimal, ROUND_HALF_UP

csv.field_size_limit(10**9)
before_path, after_path, down = sys.argv[1], sys.argv[2], sys.argv[3] == "1"

def load(path):
    with open(path, newline="") as f:
        return {int(i): json.loads(j, parse_float=Decimal) for i, j in csv.reader(f)}

def norm(items):
    # R12: done_at has up to 7 decimals and comes back from Down rounded to
    # the microsecond, so both sides round to 6.
    out = []
    for it in items:
        it = dict(it)
        if it.get("done_at") is not None:
            it["done_at"] = Decimal(str(it["done_at"])).quantize(Decimal("0.000001"), ROUND_HALF_UP)
        out.append(it)
    return out

before, after = load(before_path), load(after_path)
bad = []
if before.keys() != after.keys():
    bad.append(("ids", sorted(before.keys() ^ after.keys())[:5]))
raw_diff = 0
for i in sorted(before.keys() & after.keys()):
    b, a = before[i], after[i]
    skip = {"checklist", "area_id"} if not down else {"checklist"}
    if down and set(a) != set(b):
        bad.append((i, "columns", sorted(set(a) ^ set(b))))
    for k in b:
        if k not in skip and a.get(k) != b[k]:
            bad.append((i, k))
    if not down:
        # Both links: the project wins and the area is cleared; all others keep theirs.
        want = None if b["area_id"] is not None and b["project_id"] is not None else b["area_id"]
        if a["area_id"] != want:
            bad.append((i, "area_id"))
    else:
        if norm(a["checklist"]) != norm(b["checklist"]):
            bad.append((i, "checklist"))
        if a["checklist"] != b["checklist"]:
            raw_diff += 1
for item in bad[:5]:
    print("  differs:", item)
n = len(before)
print(f"{'ok   ' if not bad else 'FAIL '} {n} to-dos against the snapshot: "
      + ("updated_at and every other column unchanged, area_id cleared only where both links" if not down
         else "every column equal, checklist equal with done_at rounded to 6 decimals"))
if down:
    print(f"info: checklist JSON differs in raw form (done_at beyond 6 decimals) in {raw_diff} to-dos")
sys.exit(1 if bad else 0)
PY
echo "CHECKS PASSED ($MODE${CSV:+ with csv}$([ "$DOWN" = 1 ] && echo ' --down'))"
