#!/usr/bin/env bash
# Read-only checks of release 2 (migrations 00005-00007 and import-repeats),
# for the dry run (scripts/dryrun-r2.sh) and the go-live (README).
#
#   LIFEOS_CHECK_DATABASE_URL=<url> scripts/checks-r2.sh before <dir>
#   LIFEOS_CHECK_DATABASE_URL=<url> scripts/checks-r2.sh after <dir>
#   LIFEOS_CHECK_DATABASE_URL=<url> scripts/checks-r2.sh after --down <dir>
#
# before   records counts (counts.txt) and a snapshot (to_jsonb per row) of
#          todos, areas, projects and checklist_items in <dir>. Run it at
#          version 4, before the migrations.
# after    after migrate and import-repeats; <dir>/repeats.json is the JSON
#          that was imported. Counts unchanged; every row equal to its
#          snapshot (updated_at too) apart from the new columns: todos
#          today_order null and repeat_of on exactly the Things copies of the
#          JSON; areas and projects sort_order set and trashed false (F26).
#          recurrences = the templates of the JSON, as many reminder times as
#          the JSON, every next_on >= today (IST); sort_order within +-1e15;
#          v_today and v_repeats read as role postgres; new_on_top.
# after --down  after `migrate down` three times: every row of the snapshot
#          is back and equal; rows added since (repeat copies, new to-dos)
#          are counted on the line "added ...", not failed; no recurrences,
#          no new columns.
#
# The URL is read from the environment, not from an argument, so that the
# password is not in the process list. <dir> holds a copy of all to-dos: keep
# it private (it is created with mode 700) and never commit it.
#
# Why this cannot write to the target: every session starts with
# default_transaction_read_only=on (PGOPTIONS), the script checks that it is
# on, and it only sends select, set role and COPY ... TO STDOUT. It never
# reads deploy/.env. It runs psql from the supabase image with --network
# host, because this machine has no psql of its own.
set -euo pipefail

IMAGE=${CHECKS_PSQL_IMAGE:-supabase/postgres:17.6.1.136}
: "${LIFEOS_CHECK_DATABASE_URL:?set LIFEOS_CHECK_DATABASE_URL to the database to check}"
export LIFEOS_CHECK_DATABASE_URL

MODE=${1:-}; shift || true
DOWN=0
if [ "$MODE" = after ] && [ "${1:-}" = --down ]; then DOWN=1; shift; fi
DIR=${1:-}
if [ $# -ne 1 ] || { [ "$MODE" != before ] && [ "$MODE" != after ]; }; then sed -n 2,8p "$0" >&2; exit 2; fi
umask 077
[ "$MODE" = before ] && mkdir -p "$DIR"

TABLES="todos areas projects checklist_items"
die() { printf 'CHECK FAILED: %s\n' "$*" >&2; exit 1; }
psql_url() {
  docker run --rm -i --network host -e LIFEOS_CHECK_DATABASE_URL \
    -e PGOPTIONS='-c default_transaction_read_only=on' --entrypoint sh "$IMAGE" \
    -c 'exec psql "$LIFEOS_CHECK_DATABASE_URL" -X -At -v ON_ERROR_STOP=1'
}
expect() { [ "$2" = "$3" ] && printf 'ok    %-52s %s\n' "$1" "$2" || die "$1: got $2, want $3"; }
# snapshot <suffix>: one CSV per table, <id>,<row as JSON>.
snapshot() {
  for t in $TABLES; do
    echo "copy (select id, to_jsonb(t) from public.$t t order by id) to stdout with csv" | psql_url > "$DIR/$t$1.csv"
  done
}
declare -A C
load() { C=(); while IFS== read -r k v; do [ -n "$k" ] && C[$k]=$v; done; }

[ "$(echo "select current_setting('transaction_read_only')" | psql_url)" = on ] || die "the session is not read-only"

COUNTS="
select 'todos=' || count(*) from public.todos;
select 'items=' || count(*) from public.checklist_items;
select 'areas=' || count(*) from public.areas;
select 'projects=' || count(*) from public.projects;
select 'templates=' || count(*) from public.todos where repeat_rule is not null and status = 'open' and not trashed;
select 'sort_out=' || count(*) from public.todos where sort_order not between -1e15 and 1e15;
select 'migrations=' || count(*) from lifeos_admin.goose_db_version where is_applied and version_id > 0;
"

if [ "$MODE" = before ]; then
  psql_url <<<"$COUNTS" > "$DIR/counts.txt"
  load < "$DIR/counts.txt"
  expect "migrations applied (release 1)" "${C[migrations]}" 4
  # 00006 adds this range as a check; a row outside it would stop the migration.
  expect "to-dos with sort_order outside +-1e15" "${C[sort_out]}" 0
  snapshot ""
  printf 'before: %s | snapshot in %s\n' "$(paste -sd' ' "$DIR/counts.txt")" "$DIR"
  exit 0
fi

for t in $TABLES; do [ -s "$DIR/$t.csv" ] || die "run 'before' first: $DIR has no snapshot of $t"; done
declare -A B
while IFS== read -r k v; do B[$k]=$v; done < "$DIR/counts.txt"

if [ "$DOWN" = 0 ]; then
  echo "== after Up + import-repeats"
  [ -s "$DIR/repeats.json" ] || die "put the JSON that was imported at $DIR/repeats.json"
  read -r JT JR < <(python3 -I -c 'import json, sys
d = json.load(open(sys.argv[1]))
print(len(d["templates"]), sum(t["reminder"] is not None for t in d["templates"]))' "$DIR/repeats.json")
  OUT=$(psql_url <<SQL
$COUNTS
select 'recurrences=' || count(*) from public.recurrences;
select 'remind=' || count(remind_time) from public.recurrences;
select 'next_past=' || count(*) from public.recurrences where next_on < (now() at time zone 'Asia/Kolkata')::date;
select 'places_unsorted=' || (select count(*) from public.areas where sort_order is null) + (select count(*) from public.projects where sort_order is null);
select 'new_on_top=' || pg_get_userbyid(proowner) || ' ' || prosecdef || ' ' || array_to_string(proconfig, ',') from pg_proc where proname = 'new_on_top';
select 'v_today=' || count(*) from public.v_today;
set role postgres;
select 'pg_v_today=' || count(*) from public.v_today;
select 'pg_v_repeats=' || count(*) from public.v_repeats;
reset role;
SQL
  )
  load <<<"$OUT"
  for k in todos items areas projects templates; do expect "$k unchanged" "${C[$k]}" "${B[$k]}"; done
  expect "migrations applied" "${C[migrations]}" 7
  expect "to-dos with sort_order outside +-1e15" "${C[sort_out]}" 0
  expect "recurrences = templates of the JSON" "${C[recurrences]}" "$JT"
  expect "recurrences with remind_time = reminders of the JSON" "${C[remind]}" "$JR"
  expect "recurrences with next_on before today (IST)" "${C[next_past]}" 0
  expect "areas and projects without sort_order" "${C[places_unsorted]}" 0
  # Ruling R2-6: read-only; the owner bypasses row security, so the trigger sees every row.
  expect "new_on_top: owner, security definer, config" "${C[new_on_top]}" 'supabase_admin true search_path=""'
  expect "v_today as role postgres = as this user" "${C[pg_v_today]}" "${C[v_today]}"
  expect "v_repeats as role postgres = templates of the JSON" "${C[pg_v_repeats]}" "$JT"
  echo "copy (select todo_id from public.recurrences order by 1) to stdout" | psql_url > "$DIR/recurrences_after.csv"
else
  echo "== after 3x Down"
  OUT=$(psql_url <<SQL
$COUNTS
select 'recurrences_gone=' || (to_regclass('public.recurrences') is null and to_regclass('public.v_repeats') is null);
select 'functions_gone=' || not exists (select 1 from pg_proc where proname in ('new_on_top', 'keep_area_of_project', 'notify_recurrence'));
select 'new_columns=' || count(*) from information_schema.columns where table_schema = 'public'
  and ((table_name = 'todos' and column_name in ('today_order', 'repeat_of'))
    or (table_name in ('areas', 'projects') and column_name in ('sort_order', 'trashed')));
SQL
  )
  load <<<"$OUT"
  for k in areas projects templates; do expect "$k unchanged" "${C[$k]}" "${B[$k]}"; done
  expect "migrations left applied (release 1)" "${C[migrations]}" 4
  expect "recurrences and v_repeats gone" "${C[recurrences_gone]}" true
  expect "new_on_top, keep_area_of_project, notify_recurrence gone" "${C[functions_gone]}" true
  expect "new columns left" "${C[new_columns]}" 0
fi

# The snapshot of now against the one of before, row by row.
snapshot _after
python3 -I - "$DIR" "$DOWN" <<'PY' || die "the rows differ from the snapshot"
import csv, json, sys
from decimal import Decimal

csv.field_size_limit(10**9)
d, down = sys.argv[1], sys.argv[2] == "1"

def load(name):
    with open(f"{d}/{name}.csv", newline="") as f:
        return {int(i): json.loads(j, parse_float=Decimal) for i, j in csv.reader(f)}

# The columns of 00005-00007 (F26: sort_order and trashed of areas and projects).
NEW = {"todos": {"today_order", "repeat_of"}, "areas": {"sort_order", "trashed"},
       "projects": {"sort_order", "trashed"}, "checklist_items": set()}
bad, rows, added = [], {}, {}
for t, new in NEW.items():
    before, after = load(t), load(t + "_after")
    rows[t] = after
    lost = before.keys() - after.keys()
    if lost:
        bad.append((t, "lost", sorted(lost)[:5]))
    added[t] = len(after.keys() - before.keys())
    if added[t] and not down:
        bad.append((t, "added", sorted(after.keys() - before.keys())[:5]))
    for i in sorted(before.keys() & after.keys()):
        b, a = before[i], after[i]
        if down:
            if a != b:
                bad.append((t, i, sorted(k for k in a.keys() | b.keys() if a.get(k) != b.get(k))))
        elif set(a) - set(b) != new or set(b) - set(a) or any(a[k] != b[k] for k in b):
            bad.append((t, i, sorted(k for k in a.keys() | b.keys() if k not in new and a.get(k) != b.get(k))))

if not down:
    todos = rows["todos"]
    bad += [("todos", i, "today_order") for i, r in todos.items() if r["today_order"] is not None]
    bad += [(t, i, "sort_order/trashed") for t in ("areas", "projects")
            for i, r in rows[t].items() if r["sort_order"] is None or r["trashed"] is not False]
    with open(f"{d}/repeats.json") as f:
        export = json.load(f)
    things = {r["source_key"]: i for i, r in todos.items() if r["source"] == "things"}
    tpl = {u: i for u, i in things.items() if u in {t["uuid"] for t in export["templates"]}
           and todos[i]["repeat_rule"] is not None}
    if len(tpl) != len(export["templates"]):
        bad.append(("templates of the JSON in todos", len(tpl), len(export["templates"])))
    with open(f"{d}/recurrences_after.csv") as f:
        rec = {int(x) for x in f.read().split()}
    if rec != set(tpl.values()):
        bad.append(("recurrences are not the templates of the JSON", sorted(rec ^ set(tpl.values()))[:5]))
    want = {things[c["uuid"]]: tpl.get(c["template"]) for c in export["instances"] if c["uuid"] in things}
    got = {i: r["repeat_of"] for i, r in todos.items() if r["repeat_of"] is not None}
    if got != want:
        bad.append(("repeat_of is not on exactly the Things copies of the JSON", got, want))
    print(f"info: repeat_of on {len(got)} Things copies: {sorted(got.items())}")

for item in bad[:10]:
    print("  differs:", item)
n = ", ".join(f"{len(r)} {t}" for t, r in rows.items())
if down:
    print(f"{'ok   ' if not bad else 'FAIL '} {n}: every row of the snapshot back, all columns equal")
    print("added " + " ".join(f"{t}={k}" for t, k in added.items()))
else:
    print(f"{'ok   ' if not bad else 'FAIL '} {n} against the snapshot: updated_at and every other column"
          " unchanged; only today_order, repeat_of (todos) and sort_order, trashed (areas, projects) new")
sys.exit(1 if bad else 0)
PY
echo "CHECKS PASSED ($MODE$([ "$DOWN" = 1 ] && echo ' --down'))"
