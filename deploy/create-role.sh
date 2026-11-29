#!/bin/bash
# Makes the Postgres role lifeos_admin in the Postgres container of Supabase
# (supabase-db), or sets its password again, and lets it connect to the
# database postgres. Run it one time before the first migration. It can run
# again at any time. Needs LIFEOS_DB_PASSWORD in deploy/.env.
#
# The role gets no other right here: the migrations grant the table rights.
set -euo pipefail

cd "$(dirname "$0")"
set -a; . ./.env; set +a
: "${LIFEOS_DB_PASSWORD:?set LIFEOS_DB_PASSWORD in deploy/.env}"

# The password reaches psql as the variable pw (\getenv is the same as
# psql -v pw=...), and the SQL uses :'pw'. The value is in no SQL text
# (Postgres logs a failed statement) and in no command line (ps shows it).
docker exec -i -e LIFEOS_DB_PASSWORD supabase-db \
    psql -U supabase_admin -d postgres -v ON_ERROR_STOP=1 -q <<'SQL'
\getenv pw LIFEOS_DB_PASSWORD
SELECT 'CREATE ROLE lifeos_admin LOGIN'
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'lifeos_admin') \gexec
ALTER ROLE lifeos_admin PASSWORD :'pw';
GRANT CONNECT ON DATABASE postgres TO lifeos_admin;
SQL
echo "the role lifeos_admin is ready"
