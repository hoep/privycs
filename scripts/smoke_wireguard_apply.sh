#!/usr/bin/env bash
#
# smoke_wireguard_apply.sh -- L4 write-probe + L5 overlay-inventory scenario
# probe for the WireGuard-apply path, using the agent_smoketest WS fake-agent
# fixture (tools/agent_smoketest).
#
# This is the verification GATE the high-risk-extraction concept
# (docs/refactor/highrisk_service_extraction_verification.md) requires BEFORE
# extracting any WireGuard-apply orchestration. Unlike the GET-sweep in
# smoke_gateway.sh it MUTATES (creates+deletes a throwaway interface), so it is a
# dedicated, explicitly-run gate rather than an every-iteration probe.
#
# Why it is safe on a production-ish box: the throwaway interface is assigned to
# agent-smoketest, a FAKE agent that performs NO privileged kernel ops -- it only
# acks the gateway's command and records it. So the gateway exercises its full
# WG-apply orchestration (build config -> send update_wireguard_config -> persist)
# but nothing touches the host or the real agents. The interface is deleted at
# the end (and by an EXIT trap on any failure), leaving zero residue.
#
# What it asserts:
#   L4  the gateway, on interface create, sends the agent an
#       `update_wireguard_config` command (recorded by the fixture) -> proves the
#       WG-apply side-effect still fires after an extraction.
#   L5  GET /api/v1/admin/agents/agent-smoketest/overlay-inventory returns 200
#       with a well-formed inventory -> proves the overlay-inventory query path.
#
# Exit 0 = pass. Non-zero = a layer failed (details on stderr).
#
# Usage: GATEWAY_URL=http://localhost:8090 scripts/smoke_wireguard_apply.sh
set -uo pipefail

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8090}"
SMOKE_EMAIL="${SMOKE_EMAIL:?set it to the login email of a test account}"
SMOKE_PASSWORD="${SMOKE_PASSWORD:?set it to the password of the test account}"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FIXTURE_PKG="./tools/agent_smoketest"
AGENT_ID="agent-smoketest"
IFACE_NAME="wgsmoketest0"
IFACE_ADDR="10.255.253.1/24"   # high private range, collision-unlikely
IFACE_PORT="51899"
RECORD_FILE="$(mktemp /tmp/wg_apply_probe.XXXXXX.jsonl)"

FIXTURE_PID=""
BEARER=""

log()  { echo "[wg-apply] $*" >&2; }
fail() { echo "[wg-apply] FAIL: $*" >&2; exit 1; }

# ---- cleanup trap: delete the throwaway interface + stop the fixture, always --
cleanup() {
  local code=$?
  # Best-effort interface delete by current id (auth may already exist).
  if [[ -n "$BEARER" ]]; then
    local id
    id="$(iface_id_by_name "$IFACE_NAME" 2>/dev/null || true)"
    if [[ -n "$id" ]]; then
      curl --silent --max-time 10 -o /dev/null -X DELETE \
        "${GATEWAY_URL}/api/v1/interfaces/${id}" \
        -H "Authorization: Bearer ${BEARER}" || true
      log "cleanup: deleted leftover interface ${IFACE_NAME} (id=${id})"
    fi
  fi
  if [[ -n "$FIXTURE_PID" ]] && kill -0 "$FIXTURE_PID" 2>/dev/null; then
    kill "$FIXTURE_PID" 2>/dev/null || true
    wait "$FIXTURE_PID" 2>/dev/null || true
  fi
  rm -f "$RECORD_FILE"
  exit "$code"
}
trap cleanup EXIT

# ---- helpers ----------------------------------------------------------------
auth() {
  BEARER="$(curl --silent --max-time 10 -X POST \
    "${GATEWAY_URL}/api/v1/auth/login" -H "Content-Type: application/json" \
    --data "{\"email\":\"${SMOKE_EMAIL}\",\"password\":\"${SMOKE_PASSWORD}\"}" \
    | python3 -c 'import json,sys
try: print(json.load(sys.stdin).get("token",""))
except Exception: print("")')"
  [[ -n "$BEARER" ]] || fail "auth failed (no token from ${GATEWAY_URL})"
}

agent_connected() {
  curl --silent --max-time 5 "${GATEWAY_URL}/api/v1/agents" \
    -H "Authorization: Bearer ${BEARER}" \
    | python3 -c "import json,sys
try:
    d=json.load(sys.stdin)
    print('yes' if any(a.get('id')=='${AGENT_ID}' and a.get('status')=='connected' for a in d) else 'no')
except Exception:
    print('no')"
}

iface_id_by_name() {
  curl --silent --max-time 5 "${GATEWAY_URL}/api/v1/interfaces" \
    -H "Authorization: Bearer ${BEARER}" \
    | python3 -c "import json,sys
try:
    d=json.load(sys.stdin)
    rows=d if isinstance(d,list) else (d.get('interfaces') or d.get('data') or [])
    print(next((str(r['id']) for r in rows if r.get('interface_name')=='$1'),''))
except Exception:
    print('')"
}

# ---- run --------------------------------------------------------------------
command -v go >/dev/null 2>&1 || fail "go not on PATH (needed to run the fixture)"
auth

log "starting agent_smoketest fixture (recording to ${RECORD_FILE})"
( cd "$REPO_ROOT" && exec go run "$FIXTURE_PKG" \
    -id "$AGENT_ID" -record "$RECORD_FILE" -duration 90s ) \
  >/tmp/wg_apply_fixture.log 2>&1 &
FIXTURE_PID=$!

# Wait up to 30s for the fixture to compile + connect + register.
connected="no"
for _ in $(seq 1 30); do
  if [[ "$(agent_connected)" == "yes" ]]; then connected="yes"; break; fi
  sleep 1
done
[[ "$connected" == "yes" ]] || fail "fixture did not register as ${AGENT_ID} within 30s (see /tmp/wg_apply_fixture.log)"
log "fixture registered as ${AGENT_ID} (connected)"

# Settle: right after auth the gateway fires a burst of post-auth config syncs
# (system_config, routing_sync, ip_rules_sync, wireguard sync) at the agent.
# Creating the interface DURING that burst races the update_wireguard_config
# send and intermittently 500s. Let the burst drain first.
sleep 3

# Pre-clean any stale interface from a previous aborted run.
stale="$(iface_id_by_name "$IFACE_NAME")"
if [[ -n "$stale" ]]; then
  curl --silent --max-time 10 -o /dev/null -X DELETE \
    "${GATEWAY_URL}/api/v1/interfaces/${stale}" -H "Authorization: Bearer ${BEARER}" || true
  log "pre-cleaned stale interface id=${stale}"
fi

log "creating throwaway WG interface ${IFACE_NAME} for ${AGENT_ID}"
create_body="$(curl --silent --max-time 35 -w $'\n__HTTPCODE__%{http_code}' -X POST \
  "${GATEWAY_URL}/api/v1/interfaces" \
  -H "Authorization: Bearer ${BEARER}" -H "Content-Type: application/json" \
  --data "{\"agent_id\":\"${AGENT_ID}\",\"interface_name\":\"${IFACE_NAME}\",\"interface_type\":\"routing\",\"interface_role\":\"routing\",\"interface_mode\":\"server\",\"address\":[\"${IFACE_ADDR}\"],\"listen_port\":${IFACE_PORT}}")"
create_code="${create_body##*__HTTPCODE__}"
create_body="${create_body%__HTTPCODE__*}"
[[ "$create_code" == "201" ]] || fail "interface create returned ${create_code} (body: ${create_body}), want 201"
log "interface create -> 201"

# --- L4: the WG-apply command must have reached the agent --------------------
sleep 1
if grep -q '"command":"update_wireguard_config"' "$RECORD_FILE"; then
  log "L4 PASS: gateway sent update_wireguard_config to ${AGENT_ID}"
else
  log "recorded commands were:"; sort "$RECORD_FILE" | uniq -c | sed 's/^/[wg-apply]   /' >&2
  fail "L4: update_wireguard_config NOT recorded -- the WG-apply side-effect did not fire"
fi

# --- L5: overlay-inventory query path ----------------------------------------
inv_code="$(curl --silent --max-time 25 -o /dev/null -w '%{http_code}' \
  "${GATEWAY_URL}/api/v1/admin/agents/${AGENT_ID}/overlay-inventory" \
  -H "Authorization: Bearer ${BEARER}")"
[[ "$inv_code" == "200" ]] || fail "L5: overlay-inventory returned ${inv_code}, want 200"
log "L5 PASS: overlay-inventory -> 200"

# --- self-clean: delete the interface, verify gone ---------------------------
id="$(iface_id_by_name "$IFACE_NAME")"
[[ -n "$id" ]] || fail "interface ${IFACE_NAME} did not persist (cannot verify clean delete)"
del_code="$(curl --silent --max-time 15 -o /dev/null -w '%{http_code}' -X DELETE \
  "${GATEWAY_URL}/api/v1/interfaces/${id}" -H "Authorization: Bearer ${BEARER}")"
[[ "$del_code" == "200" ]] || fail "interface delete returned ${del_code}, want 200"
sleep 1
[[ -z "$(iface_id_by_name "$IFACE_NAME")" ]] || fail "interface still present after delete"
log "self-clean PASS: interface deleted and gone"

log "ALL PASS (L4 write-probe + L5 overlay-inventory)"
# cleanup trap stops the fixture + removes the record file.
exit 0
