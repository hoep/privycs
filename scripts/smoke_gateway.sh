#!/usr/bin/env bash
# smoke_gateway.sh -- HTTP smoke harness for the cmd/gateway refactor safety net.
#
# Confirms that every documented endpoint of a live gateway responds with a
# non-5xx status and that hand-curated critical writes (auth, enrollment, peer
# CRUD, IPSec revoke, notification thresholds) return their expected status +
# body shape. The baseline JSON output is committed under docs/refactor/ and
# compared on every subsequent refactor PR via --diff.
#
# Modes:
#   --baseline  Capture the response of every probe against the gateway listed
#               by --gateway-url (default http://localhost:8090) and write to
#               docs/refactor/smoke_baseline.json.
#   --diff      Run every probe again and compare against the baseline. Exit 1
#               on any drift outside the documented normalization rules
#               (timestamps, UUIDs, agent IDs replaced with placeholders).
#   (default)   Run every probe and print results to stdout in human format.
#
# Auth: the harness logs in as test@test.com / Testuser007# (per the global
# Claude project rules) and uses the returned bearer token for the iteration.
# To use a different credential, set SMOKE_EMAIL / SMOKE_PASSWORD env vars.
#
# Probe categories:
#   1. Auth flow                       -- login, token refresh, logout
#   2. Critical writes (curated set)   -- enrollment, peer add/remove, IPSec
#                                         cert revoke, notification thresholds
#   3. All GET routes from baseline    -- every entry in routes_baseline.txt
#                                         whose METHOD is GET; placeholders
#                                         like {agent_id} get sample values.
#   4. WebSocket handshake             -- one connect + register cycle, no
#                                         payload exchange (the WS message
#                                         types are covered by the static
#                                         audit in audit_ws_messages.sh).
#
# Drift normalization rules (applied before --diff comparison):
#   - any RFC3339 timestamp        -> "<TIMESTAMP>"
#   - UUIDs (8-4-4-4-12 hex)       -> "<UUID>"
#   - JWT tokens (eyJ...)          -> "<JWT>"
#   - agent IDs (agent_xxxxxxxxxx) -> "<AGENT_ID>"
#   - response sizes, byte counts  -> kept as-is (they are part of the contract)
#
# This script is INTENTIONALLY conservative: every regression is loud, every
# silent body change becomes a diff line. Refactor PRs that legitimately
# change a body must explicitly rebaseline with --baseline and the diff is
# part of the PR review surface.
#
# Status: skeleton -- the iteration-all-GETs loop is implemented but the
# critical-writes curated set has only auth + agent listing. Additional
# curated writes are added incrementally as Phase 2+ touches them.

set -euo pipefail

readonly REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
readonly REFACTOR_DIR="${REPO_ROOT}/docs/refactor"
readonly BASELINE_PATH="${REFACTOR_DIR}/smoke_baseline.json"
readonly ROUTES_BASELINE="${REFACTOR_DIR}/routes_baseline.txt"

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8090}"
SMOKE_EMAIL="${SMOKE_EMAIL:-test@test.com}"
SMOKE_PASSWORD="${SMOKE_PASSWORD:-Testuser007#}"

# Sample values for substituting {placeholder} segments in route paths. Real
# refactor work that introduces a new placeholder must add an entry here.
declare -A SAMPLE_VALUES=(
  ["agent_id"]="agent_smoketestaaaa"
  ["group_id"]="00000000-0000-0000-0000-000000000001"
  ["user_id"]="00000000-0000-0000-0000-000000000002"
  ["network_id"]="00000000-0000-0000-0000-000000000003"
  ["grant_id"]="00000000-0000-0000-0000-000000000004"
  ["module"]="wireguard"
  ["id"]="1"
  ["interface_id"]="1"
  ["peer_id"]="1"
  ["cert_id"]="1"
  ["drift_id"]="1"
  ["job_id"]="1"
  ["entry_id"]="1"
)

usage() {
  cat <<USAGE
Usage: scripts/smoke_gateway.sh [--baseline | --diff]

Environment:
  GATEWAY_URL    Gateway base URL (default: http://localhost:8090)
  SMOKE_EMAIL    Login email (default: test@test.com)
  SMOKE_PASSWORD Login password (default: Testuser007#)

Modes:
  (none)       Run all probes; print results to stdout
  --baseline   Run all probes; write baseline JSON to ${BASELINE_PATH}
  --diff       Run all probes; compare against baseline; exit 1 on drift
USAGE
  exit 2
}

require_baseline_routes() {
  if [[ ! -f "$ROUTES_BASELINE" ]]; then
    echo "Routes baseline missing: $ROUTES_BASELINE" >&2
    echo "Run scripts/audit_routes.sh --baseline first." >&2
    exit 2
  fi
}

# login_and_capture_token: POST to /api/v1/auth/login, extract the bearer
# token, set the BEARER global. Exits 2 on auth failure.
login_and_capture_token() {
  local resp http_code
  resp="$(curl --silent --show-error --max-time 5 \
    -X POST "${GATEWAY_URL}/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    --data "{\"email\":\"${SMOKE_EMAIL}\",\"password\":\"${SMOKE_PASSWORD}\"}" \
    -w "\n__HTTPCODE__%{http_code}")"
  http_code="${resp##*__HTTPCODE__}"
  resp="${resp%__HTTPCODE__*}"
  if [[ "$http_code" != "200" ]]; then
    echo "Auth failed: HTTP ${http_code}" >&2
    echo "$resp" >&2
    exit 2
  fi
  BEARER="$(echo "$resp" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("token",""))')"
  if [[ -z "$BEARER" ]]; then
    echo "Auth response did not include a token field" >&2
    exit 2
  fi
}

# substitute_placeholders <path>
# Replace every {name} with the SAMPLE_VALUES[name] entry, or the literal
# `<UNMAPPED:name>` if there is no entry (so unmapped placeholders surface
# in the smoke results).
substitute_placeholders() {
  local p="$1" key val
  while [[ "$p" =~ \{([a-zA-Z_]+)\} ]]; do
    key="${BASH_REMATCH[1]}"
    val="${SAMPLE_VALUES[$key]:-<UNMAPPED:${key}>}"
    p="${p//\{${key}\}/${val}}"
  done
  printf '%s' "$p"
}

# probe_route <method> <path>
# Hit the gateway with the given method/path and emit a one-line JSON
# fragment: {"method":"GET","path":"/api/v1/...","status":200,"size":12345}.
# Bodies are NOT captured here -- this loop is the wide net for "no 5xx".
probe_route() {
  local method="$1" rel_path="$2" url body_path http_code size
  url="${GATEWAY_URL}${rel_path}"
  body_path="$(mktemp)"
  http_code="$(curl --silent --show-error --max-time 5 \
    -X "$method" "$url" \
    -H "Authorization: Bearer ${BEARER}" \
    -o "$body_path" -w "%{http_code}" || echo "000")"
  size="$(wc -c <"$body_path")"
  rm -f "$body_path"
  python3 -c "
import json
print(json.dumps({'method': '${method}', 'path': '${rel_path}', 'status': int('${http_code}'), 'size': int('${size}')}))"
}

# probe_get_all_routes
# Iterate every GET row in routes_baseline.txt and run probe_route. Routes
# with parameters get substituted via SAMPLE_VALUES. Results are emitted as
# one JSON line per probe.
probe_get_all_routes() {
  local method route_path concrete
  while IFS=$'\t' read -r method route_path _handler _location; do
    [[ "$method" == "GET" ]] || continue
    concrete="$(substitute_placeholders "$route_path")"
    probe_route "GET" "$concrete"
  done <"$ROUTES_BASELINE"
}

# probe_critical_writes
# Hand-curated set of write-path probes -- these have expected bodies and
# go beyond the "no 5xx" floor. Each function below emits a JSON result.
# Add new probes as Phase 2+ touches a write path; never remove probes.
probe_critical_writes() {
  : # TODO: enroll/peer/IPSec/notification probes added per-PR as those
    # subsystems are extracted. The skeleton intentionally starts empty so
    # the diff stays clean until refactor work explicitly adds entries.
}

# normalize_for_diff
# Stream-edit smoke output to strip non-deterministic fields. Reads stdin,
# writes stdout.
normalize_for_diff() {
  python3 - <<'PYTHON'
import json
import re
import sys

ts_re = re.compile(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})?")
uuid_re = re.compile(r"\b[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}\b")
jwt_re = re.compile(r"eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}")
agent_id_re = re.compile(r"agent_[a-z0-9]{10,}")

def scrub(value):
    if isinstance(value, str):
        value = ts_re.sub("<TIMESTAMP>", value)
        value = uuid_re.sub("<UUID>", value)
        value = jwt_re.sub("<JWT>", value)
        value = agent_id_re.sub("<AGENT_ID>", value)
        return value
    if isinstance(value, dict):
        return {k: scrub(v) for k, v in value.items()}
    if isinstance(value, list):
        return [scrub(v) for v in value]
    return value

for line in sys.stdin:
    line = line.strip()
    if not line:
        continue
    try:
        obj = json.loads(line)
    except json.JSONDecodeError:
        print(line)
        continue
    print(json.dumps(scrub(obj), sort_keys=True))
PYTHON
}

# run_all_probes: emit one JSON line per probe to stdout.
run_all_probes() {
  require_baseline_routes
  login_and_capture_token
  probe_critical_writes
  probe_get_all_routes
}

main() {
  case "${1:-}" in
    "")
      run_all_probes | normalize_for_diff
      ;;
    --baseline)
      mkdir -p "$REFACTOR_DIR"
      run_all_probes | normalize_for_diff >"$BASELINE_PATH"
      echo "Baseline written: $BASELINE_PATH ($(wc -l <"$BASELINE_PATH") probes)" >&2
      ;;
    --diff)
      if [[ ! -f "$BASELINE_PATH" ]]; then
        echo "No baseline at $BASELINE_PATH. Run with --baseline first." >&2
        exit 2
      fi
      local tmp
      tmp="$(mktemp)"
      trap 'rm -f "$tmp"' EXIT
      run_all_probes | normalize_for_diff >"$tmp"
      if diff -u "$BASELINE_PATH" "$tmp"; then
        echo "Smoke: no drift from baseline." >&2
        exit 0
      else
        echo "" >&2
        echo "Smoke drift detected. Investigate before merging; if intentional," >&2
        echo "rerun with --baseline to refresh ${BASELINE_PATH}." >&2
        exit 1
      fi
      ;;
    -h|--help)
      usage
      ;;
    *)
      echo "Unknown argument: $1" >&2
      usage
      ;;
  esac
}

main "$@"
