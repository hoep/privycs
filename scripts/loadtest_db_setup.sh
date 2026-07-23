#!/usr/bin/env bash
#
# loadtest_db_setup.sh   --   OPERATOR-RUN SCRIPT
#
# This script contains the createdb / migrate / psql commands that build the
# throwaway load-test database (load_test_plan.md section 9, "Operator-Runbook").
# The guard hook blocks the AGENT from running these (they look like live-DB
# schema changes), so a HUMAN OPERATOR runs this script directly.
#
# It builds the isolated `privycs_loadtest` DB, applies the single-baseline
# migrations, pins the search_path, and (per the user's decision) turns the
# data-retention aggregation worker ON to match the realistic prod write load.
#
# Usage:
#   export DATABASE_URL='postgres://privycs:<scratch>@127.0.0.1:5432/privycs_loadtest?sslmode=disable'
#   ./scripts/loadtest_db_setup.sh

set -euo pipefail

REPO_ROOT="${PRIVYCS_REPO_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")/.." && pwd)}"
MIGRATIONS_DIR="${REPO_ROOT}/migrations"

DB="${DB:-privycs_loadtest}"
DATABASE_URL="${DATABASE_URL:-postgres://privycs:scratch@127.0.0.1:5432/privycs_loadtest?sslmode=disable}"

# ---------------------------------------------------------------------------
# HARD GUARD: never touch the production database.
# The prod DB is named exactly "privycs". The load-test DB is "privycs_loadtest".
# Reject anything whose DB name is exactly "privycs", or whose DATABASE_URL points
# at a database named exactly "privycs" (path segment / dbname param).
# ---------------------------------------------------------------------------
if [ "$DB" = "privycs" ]; then
    echo "FATAL: DB is the production database name 'privycs'. Refusing to run." >&2
    exit 1
fi

# Extract the database name from the URL: strip query string, take the last path segment.
_url_no_query="${DATABASE_URL%%\?*}"
_url_dbname="${_url_no_query##*/}"
if [ "$_url_dbname" = "privycs" ]; then
    echo "FATAL: DATABASE_URL points at the production database 'privycs'. Refusing to run." >&2
    echo "       DATABASE_URL=$DATABASE_URL" >&2
    exit 1
fi

# Belt-and-suspenders: also reject a dbname=privycs query parameter form.
case "$DATABASE_URL" in
    *dbname=privycs|*dbname=privycs\&*|*"dbname=privycs "*)
        echo "FATAL: DATABASE_URL dbname parameter is the production database 'privycs'. Refusing." >&2
        exit 1
        ;;
esac

echo "Guard passed. Target DB: $DB"
echo "DATABASE_URL: $DATABASE_URL"
echo

# ---------------------------------------------------------------------------
# 1. Create the throwaway database (as the postgres role / a role that may createdb).
# ---------------------------------------------------------------------------
echo "==> createdb $DB"
createdb "$DB"

# ---------------------------------------------------------------------------
# 2. Apply the schema from the single golang-migrate baseline.
# ---------------------------------------------------------------------------
if command -v migrate >/dev/null 2>&1; then
    echo "==> migrate up"
    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" up
else
    # CLI-free fallback (load_test_plan.md section 9): apply every *.up.sql in sorted
    # order, mirroring internal/test/containers/postgres.go. Requires psql.
    echo "==> migrate CLI missing; applying migrations/*.up.sql in sorted order via psql"
    for f in $(ls "$MIGRATIONS_DIR"/*.up.sql | sort); do
        echo "    psql -f $f"
        psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$f"
    done
fi

# ---------------------------------------------------------------------------
# 3. Pin the search_path. The baseline pins search_path='' at the session level,
#    so without this every unqualified relation resolves to "does not exist".
# ---------------------------------------------------------------------------
echo "==> pin search_path"
psql "$DATABASE_URL" -c 'ALTER DATABASE privycs_loadtest SET search_path TO "$user", public;'

# ---------------------------------------------------------------------------
# 4. AGGREGATION ON (user decision): ensure exactly one ENABLED row in
#    data_retention_aggregation_config so the AggregationWorker runs and the
#    rollup/read-write contention is exercised under load (prod-realistic).
#
#    Column names verified against migrations/000_baseline_2026_06_24.up.sql:15681:
#      enabled                          boolean
#      timeseries_1min_interval_minutes integer   (2)
#      one_min_5min_interval_minutes    integer   (5)
#      five_min_hourly_interval_minutes integer   (60)
#      updated_by                       varchar
#      change_reason                    text
#
#    A partial UNIQUE index (unique_active_aggregation_config) allows only ONE
#    enabled=true row, so we INSERT-when-empty and otherwise UPDATE the existing
#    row to enabled=true with the prod-default intervals (2,5,60).
# ---------------------------------------------------------------------------
echo "==> enable data-retention aggregation (intervals 2/5/60)"
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 <<'SQL'
-- Insert an enabled row only if the table is completely empty.
INSERT INTO data_retention_aggregation_config
    (enabled, timeseries_1min_interval_minutes, one_min_5min_interval_minutes,
     five_min_hourly_interval_minutes, updated_by, change_reason)
SELECT true, 2, 5, 60, 'loadtest',
       'aggregation ON for load test (loadtest_db_setup.sh)'
WHERE NOT EXISTS (SELECT 1 FROM data_retention_aggregation_config);

-- If rows already exist, force the most recent one enabled with prod-default intervals.
UPDATE data_retention_aggregation_config
SET enabled = true,
    timeseries_1min_interval_minutes = 2,
    one_min_5min_interval_minutes    = 5,
    five_min_hourly_interval_minutes = 60,
    updated_by  = 'loadtest',
    change_reason = 'aggregation ON for load test (loadtest_db_setup.sh)',
    updated_at  = now()
WHERE id = (SELECT id FROM data_retention_aggregation_config ORDER BY created_at DESC LIMIT 1);
SQL

echo
echo "Load-test DB '$DB' is ready. Aggregation worker: ENABLED."
echo "Tear down after the run with: dropdb $DB   (see loadtest_teardown.sh)"
