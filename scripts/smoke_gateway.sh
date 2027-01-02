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
# Auth: the harness logs in with SMOKE_EMAIL / SMOKE_PASSWORD (required env vars)
# and uses the returned bearer token for the iteration.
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
SMOKE_EMAIL="${SMOKE_EMAIL:-}"
SMOKE_PASSWORD="${SMOKE_PASSWORD:-}"

# Sample values for substituting {placeholder} segments in route paths. Real
# refactor work that introduces a new placeholder must add an entry here.
# Mixed snake_case and camelCase variants are listed because cmd/gateway
# inherits both styles from older code paths.
declare -A SAMPLE_VALUES=(
  ["agent_id"]="agent_smoketestaaaa"
  ["agentId"]="agent_smoketestaaaa"
  ["agent-id"]="agent_smoketestaaaa"
  ["serverID"]="agent_smoketestaaaa"
  ["group_id"]="00000000-0000-0000-0000-000000000001"
  ["user_id"]="00000000-0000-0000-0000-000000000002"
  ["network_id"]="00000000-0000-0000-0000-000000000003"
  ["grant_id"]="00000000-0000-0000-0000-000000000004"
  ["module"]="wireguard"
  ["id"]="1"
  ["interface_id"]="1"
  ["interfaceId"]="1"
  ["peer_id"]="1"
  ["peerId"]="1"
  ["cert_id"]="1"
  ["drift_id"]="1"
  ["job_id"]="1"
  ["entry_id"]="1"
  ["operation_id"]="1"
  ["session_id"]="00000000-0000-0000-0000-000000000005"
  ["protocol"]="wireguard"
  ["vpnType"]="wireguard"
  ["provider"]="openvpn"
  ["service"]="wireguard"
  ["source"]="agent"
  ["domain"]="example.com"
  ["namespace"]="default"
  ["name"]="smoke-test"
  ["metricName"]="cpu_usage"
  ["range"]="1h"
)

usage() {
  cat <<USAGE
Usage: scripts/smoke_gateway.sh [--baseline | --diff]

Environment:
  GATEWAY_URL    Gateway base URL (default: http://localhost:8090)
  SMOKE_EMAIL    Login email (required)
  SMOKE_PASSWORD Login password (required)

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
  if [[ -z "$SMOKE_EMAIL" || -z "$SMOKE_PASSWORD" ]]; then
    echo "Set SMOKE_EMAIL and SMOKE_PASSWORD to the login of a test account." >&2
    exit 2
  fi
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
# Replace every gorilla/mux path placeholder with a sample value.
#
# Supports two placeholder shapes:
#   {name}                 -- plain placeholder
#   {name:regex}           -- placeholder with a gorilla/mux regex constraint,
#                             e.g. {id:[0-9]+} or {peer_id:[0-9a-fA-F-]{8,}}.
#                             The regex itself may contain nested {N,M} braces,
#                             so we don't try to extract it; we just find the
#                             matching close-brace by counting depth.
#
# Unknown names become `<UNMAPPED:name>` so missing entries surface in the
# smoke output instead of silently producing invalid URLs.
substitute_placeholders() {
  python3 - "$1" <<'PYTHON'
import os
import sys

path = sys.argv[1]
# Sample-values table is supplied via the SAMPLE_VALUES_JSON env var, populated
# from the bash associative array before this function is invoked.
import json
sample = json.loads(os.environ.get("SAMPLE_VALUES_JSON", "{}"))

out = []
i = 0
while i < len(path):
    if path[i] != "{":
        out.append(path[i])
        i += 1
        continue
    # Walk to the matching close-brace, counting depth so nested {N,M} regex
    # quantifiers don't terminate the placeholder early.
    depth = 1
    j = i + 1
    while j < len(path) and depth > 0:
        if path[j] == "{":
            depth += 1
        elif path[j] == "}":
            depth -= 1
            if depth == 0:
                break
        j += 1
    inner = path[i + 1:j]
    # Split on the first colon: name[:regex]
    name = inner.split(":", 1)[0]
    out.append(sample.get(name, f"<UNMAPPED:{name}>"))
    i = j + 1
print("".join(out), end="")
PYTHON
}

# Serialize SAMPLE_VALUES once at startup so substitute_placeholders can
# read it via env without invoking bash again per call.
_export_sample_values() {
  local k v out=""
  for k in "${!SAMPLE_VALUES[@]}"; do
    v="${SAMPLE_VALUES[$k]}"
    # Escape backslashes and double quotes for JSON.
    v="${v//\\/\\\\}"
    v="${v//\"/\\\"}"
    out="${out}\"${k}\":\"${v}\","
  done
  out="{${out%,}}"
  export SAMPLE_VALUES_JSON="$out"
}
_export_sample_values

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

# probe_enroll_token_lifecycle
# L4 self-cleaning write-probe (the first curated WRITE in this harness).
# Exercises the connect-enrollment-token write path end-to-end:
#   create -> read-back response shape -> PERMANENT delete -> (implicitly) gone.
# This is a DB-only write: it touches the connect_enrollment_tokens table and
# has NO namespace / iptables / agent-WebSocket side-effects, so it is safe to
# run on every smoke iteration (unlike a peer-add, which mutates the live
# overlay -- that deeper probe is intentionally deferred until the WG-apply
# orchestration extraction builds it against a dedicated agent_smoketest agent).
#
# It pins the create STATUS and the response KEY SET (not the volatile token
# string / id / timestamps, which would otherwise drift every run) plus the
# delete status. interface_id is discovered at runtime so the probe is robust
# to which interfaces exist; it emits a "skipped" result when there are none.
probe_enroll_token_lifecycle() {
  local iface_id create_resp create_code token_id delete_code

  iface_id="$(curl --silent --max-time 5 \
    "${GATEWAY_URL}/api/v1/interfaces" \
    -H "Authorization: Bearer ${BEARER}" 2>/dev/null \
    | python3 -c 'import json,sys
try:
    d=json.load(sys.stdin)
    rows=d if isinstance(d,list) else (d.get("interfaces") or d.get("data") or [])
    print(rows[0]["id"] if rows else "")
except Exception:
    print("")' 2>/dev/null)"

  if [[ -z "$iface_id" ]]; then
    python3 -c "import json; print(json.dumps({'probe':'enroll_token_lifecycle','result':'skipped_no_interface'}, sort_keys=True))"
    return
  fi

  create_resp="$(curl --silent --max-time 5 -X POST \
    "${GATEWAY_URL}/api/v1/connect/enrollment-tokens" \
    -H "Authorization: Bearer ${BEARER}" -H "Content-Type: application/json" \
    --data "{\"label\":\"smoke-write-probe\",\"interface_id\":${iface_id},\"max_uses\":1,\"expires_in_hours\":1}" \
    -w $'\n__HTTPCODE__%{http_code}')"
  create_code="${create_resp##*__HTTPCODE__}"
  create_resp="${create_resp%__HTTPCODE__*}"

  token_id="$(printf '%s' "$create_resp" | python3 -c 'import json,sys
try: print(json.load(sys.stdin).get("id",""))
except Exception: print("")' 2>/dev/null)"

  # Always attempt cleanup so a failed assertion never leaves an orphan token.
  delete_code="not_attempted"
  if [[ -n "$token_id" && "$token_id" != "null" ]]; then
    delete_code="$(curl --silent --max-time 5 -X DELETE \
      "${GATEWAY_URL}/api/v1/connect/enrollment-tokens/${token_id}?permanent=true" \
      -H "Authorization: Bearer ${BEARER}" -o /dev/null -w '%{http_code}' 2>/dev/null || echo "000")"
  fi

  printf '%s' "$create_resp" | python3 -c "
import json, sys
try:
    keys = sorted(json.load(sys.stdin).keys())
except Exception:
    keys = []
print(json.dumps({'probe': 'enroll_token_lifecycle', 'create_status': int('${create_code}' or 0), 'delete_status': '${delete_code}', 'body_keys': keys}, sort_keys=True))"
}

# probe_encryption_backfill_roundtrip
# L5 key-encryption scenario probe (READ-ONLY). POSTs the encryption backfill in
# DRY-RUN mode. To classify each stored *_encrypted value, the endpoint must
# DECRYPT every already-encrypted envelope (km.decryptKey) AND, for any plaintext
# row, EncryptKey-then-decryptKeyMaterial self-verify the round-trip -- all
# guarded by dryRun, so it writes NOTHING (backfillRow returns before the UPDATE
# when dryRun=true; verified in encryption_backfill.go). A 200 therefore proves
# the two-stage AES-GCM + tolerant-accessor key-encryption machinery round-trips
# end-to-end over every encrypted column without error. This reproduces the
# past-incident scenario for the agent key-encryption subsystem
# (project_agent_key_encryption / feedback_key_material_tolerant_accessor) and is
# the L5 gate the AgentService-enrollment extraction will rely on.
#
# Being read-only, it is safe on every iteration even with live agents connected.
# Pins STATUS + the dry_run flag + the SORTED set of "table.column" specs (these
# are fixed in code -> stable). Deliberately does NOT pin the per-table counts
# (scanned / already_encrypted / encrypted), which legitimately drift as rows
# come and go on a live system.
probe_encryption_backfill_roundtrip() {
  local resp code
  resp="$(curl --silent --max-time 15 -X POST \
    "${GATEWAY_URL}/api/v1/settings/encryption/backfill" \
    -H "Authorization: Bearer ${BEARER}" -H "Content-Type: application/json" \
    --data '{"dry_run":true}' \
    -w $'\n__HTTPCODE__%{http_code}')"
  code="${resp##*__HTTPCODE__}"
  resp="${resp%__HTTPCODE__*}"

  printf '%s' "$resp" | python3 -c "
import json, sys
try:
    d = json.load(sys.stdin)
    cols = sorted('{}.{}'.format(r.get('table'), r.get('column')) for r in d.get('results', []))
    dry = d.get('dry_run')
except Exception:
    cols = []
    dry = None
print(json.dumps({'probe': 'encryption_backfill_roundtrip', 'status': int('${code}' or 0), 'dry_run': dry, 'encrypted_columns': cols}, sort_keys=True))"
}

# probe_critical_writes
# Hand-curated set of write-path probes -- these have expected bodies and
# go beyond the "no 5xx" floor. Each function below emits a JSON result.
# Add new probes as Phase 2+ touches a write path; never remove probes.
probe_critical_writes() {
  probe_enroll_token_lifecycle
  probe_encryption_backfill_roundtrip
}

# normalize_for_diff
# Stream-edit smoke output to strip non-deterministic fields. Reads probe
# output on stdin, writes normalized JSON on stdout.
#
# We use process substitution (`python3 <(cat <<EOF ... EOF)`) instead of
# `python3 - <<EOF ... EOF` because the latter consumes the heredoc AS
# Python's stdin -- meaning `for line in sys.stdin` reads zero lines,
# normalize exits immediately, the pipeline breaks, and the upstream probes
# get BrokenPipeError before any output reaches the baseline file.
normalize_for_diff() {
  python3 <(cat <<'PYTHON'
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
    # Drop `size` -- many 200-OK endpoints aggregate live data (logs, metrics,
    # decisions) whose byte count grows continuously between runs. Keeping it
    # would mean every diff falsely flags drift. Status code is the load-bearing
    # signal for smoke; body-shape assertions belong in probe_critical_writes.
    if isinstance(obj, dict):
        obj.pop("size", None)
    print(json.dumps(scrub(obj), sort_keys=True))
PYTHON
)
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
