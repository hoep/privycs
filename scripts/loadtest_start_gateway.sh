#!/usr/bin/env bash
#
# loadtest_start_gateway.sh
#
# Launches a SECOND, isolated bin/gateway instance for the load test, driven by the
# scratch config (load_test_plan.md section 6). It never touches the systemd prod
# instance on :8090 -- it runs on :8095 against the privycs_loadtest DB.
#
# Throwaway secrets are generated per run (JWT secret, 64-hex master key); the DB
# password comes from PRIVYCS_DB_PASSWORD in the environment. The DB pool is widened
# to 100 open connections so pool exhaustion becomes a measured result.
#
# A hard guard parses the scratch config and REFUSES to start if it points at the
# prod port (8090) or the prod DB name ("privycs"), preventing accidental prod load.
#
# NOTE: intended for later manual use; run it when the isolated DB is ready.

set -euo pipefail

REPO_ROOT="${PRIVYCS_REPO_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")/.." && pwd)}"
GATEWAY_BIN="${REPO_ROOT}/bin/gateway"
SCRATCH_CONFIG="${PRIVYCS_CONFIG:-/tmp/scratch-privycs.json}"
PIDFILE="${PRIVYCS_LOADTEST_PIDFILE:-/tmp/loadtest-gateway.pid}"

if [ ! -x "$GATEWAY_BIN" ]; then
    echo "ERROR: gateway binary not found or not executable: $GATEWAY_BIN" >&2
    echo "       Build it first with: PRIVYCS_OPERATOR=1 make gateway" >&2
    exit 1
fi

if [ ! -f "$SCRATCH_CONFIG" ]; then
    echo "ERROR: scratch config not found: $SCRATCH_CONFIG" >&2
    echo "       Generate it first with: ./scripts/loadtest_scratch_config.sh" >&2
    exit 1
fi

# ---------------------------------------------------------------------------
# HARD GUARD: parse the scratch config; refuse to start against prod.
# ---------------------------------------------------------------------------
if command -v jq >/dev/null 2>&1; then
    GW_PORT="$(jq -r '.gateway.port' "$SCRATCH_CONFIG")"
    DB_NAME="$(jq -r '.database.name' "$SCRATCH_CONFIG")"
else
    echo "ERROR: jq is required to safely parse the scratch config guard. Install jq." >&2
    exit 1
fi

if [ "$GW_PORT" = "8090" ]; then
    echo "FATAL: scratch config gateway.port is 8090 (production port). Refusing to start." >&2
    exit 1
fi
if [ "$DB_NAME" = "privycs" ]; then
    echo "FATAL: scratch config database.name is 'privycs' (production DB). Refusing to start." >&2
    exit 1
fi

# ---------------------------------------------------------------------------
# Refuse to double-start if a live pidfile process already exists.
# ---------------------------------------------------------------------------
if [ -f "$PIDFILE" ]; then
    OLD_PID="$(cat "$PIDFILE" 2>/dev/null || true)"
    if [ -n "${OLD_PID:-}" ] && kill -0 "$OLD_PID" 2>/dev/null; then
        echo "ERROR: a load-test gateway is already running (pid $OLD_PID, $PIDFILE)." >&2
        echo "       Stop it with ./scripts/loadtest_teardown.sh first." >&2
        exit 1
    fi
    echo "Removing stale pidfile $PIDFILE (pid not running)."
    rm -f "$PIDFILE"
fi

# ---------------------------------------------------------------------------
# Throwaway secrets. The DB password must come from the environment.
# ---------------------------------------------------------------------------
if [ -z "${PRIVYCS_DB_PASSWORD:-}" ]; then
    echo "ERROR: PRIVYCS_DB_PASSWORD is not set. Export the scratch DB password before starting." >&2
    exit 1
fi

gen_hex() {
    # 64 hex chars (32 bytes).
    if command -v openssl >/dev/null 2>&1; then
        openssl rand -hex 32
    else
        head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n'
    fi
}

THROWAWAY_JWT="${PRIVYCS_JWT_SECRET:-$(gen_hex)}"
THROWAWAY_MASTER_KEY="${PRIVYCS_MASTER_KEY:-$(gen_hex)}"

echo "Starting isolated load-test gateway:"
echo "  config : $SCRATCH_CONFIG"
echo "  port   : $GW_PORT"
echo "  db     : $DB_NAME"
echo "  pidfile: $PIDFILE"

PRIVYCS_CONFIG="$SCRATCH_CONFIG" \
PRIVYCS_JWT_SECRET="$THROWAWAY_JWT" \
PRIVYCS_MASTER_KEY="$THROWAWAY_MASTER_KEY" \
PRIVYCS_DB_PASSWORD="$PRIVYCS_DB_PASSWORD" \
PRIVYCS_DB_MAX_OPEN_CONNS=100 \
    "$GATEWAY_BIN" &

GW_PID=$!
echo "$GW_PID" > "$PIDFILE"
echo "Load-test gateway started (pid $GW_PID). Metrics: curl http://127.0.0.1:${GW_PORT}/metrics"
