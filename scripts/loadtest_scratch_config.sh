#!/usr/bin/env bash
#
# loadtest_scratch_config.sh
#
# Generates an ISOLATED scratch gateway config for the load test (load_test_plan.md
# section 6, "Baustein C — Isolierte Umgebung"). It reads the production config
# (config/privycs.json), applies the load-test overrides, and writes the result to
# /tmp/scratch-privycs.json. The production config is NEVER modified.
#
# Overrides:
#   gateway.host            -> 127.0.0.1
#   gateway.port            -> 8095       (prod is 8090; keeps the systemd instance untouched)
#   database.name           -> privycs_loadtest   (throwaway DB, never prod "privycs")
#   database.ssl_mode       -> disable
#   database.max_connections-> 100        (measure real pool exhaustion, not a low artifact)
#
# The gateway ignores GATEWAY_PORT/DATABASE_URL once a config file loads (config.go:80),
# so the scratch JSON is the single source of truth for the isolated instance.

set -euo pipefail

REPO_ROOT="${PRIVYCS_REPO_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")/.." && pwd)}"
SRC="${PRIVYCS_SRC_CONFIG:-${REPO_ROOT}/config/privycs.json}"
OUT="${PRIVYCS_SCRATCH_CONFIG:-/tmp/scratch-privycs.json}"

if [ ! -f "$SRC" ]; then
    echo "ERROR: source config not found: $SRC" >&2
    exit 1
fi

if command -v jq >/dev/null 2>&1; then
    # Preferred path: structural override with jq (no textual fragility).
    jq '
        .gateway.host            = "127.0.0.1"
      | .gateway.port            = 8095
      | .database.name           = "privycs_loadtest"
      | .database.ssl_mode       = "disable"
      | .database.max_connections = 100
    ' "$SRC" > "$OUT"
else
    # Fallback path (documented): jq is unavailable. sed rewrites the specific keys.
    # This assumes the prod key/value layout of config/privycs.json (one key per line,
    # standard indentation) and is intentionally narrow. Install jq for robustness.
    echo "WARNING: jq not found, using sed fallback (assumes standard config layout)" >&2
    sed \
        -e 's/"host": *"127.0.0.1"/"host": "127.0.0.1"/' \
        -e 's/"port": *8090/"port": 8095/' \
        -e 's/"name": *"privycs"/"name": "privycs_loadtest"/' \
        -e 's/"ssl_mode": *"require"/"ssl_mode": "disable"/' \
        -e 's/"max_connections": *25/"max_connections": 100/' \
        "$SRC" > "$OUT"
    # sed cannot reliably distinguish gateway.host from frontend.host; the value is
    # already 127.0.0.1 for the gateway in prod, so the host override is a no-op here.
fi

echo "Scratch load-test config written to: $OUT"
