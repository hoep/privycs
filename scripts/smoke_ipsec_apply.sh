#!/usr/bin/env bash
#
# smoke_ipsec_apply.sh -- L4 cert-deploy write-probe + L5 revoke-route scenario
# probe for the IPSec PKI path, using the agent_smoketest WS fake-agent fixture
# (tools/agent_smoketest).
#
# The verification GATE the high-risk-extraction concept
# (docs/refactor/highrisk_service_extraction_verification.md) requires before
# extracting IPSec PKI / apply orchestration. Owner-scoped (2026-06-05) to
# FIXTURE-ONLY, GATEWAY-SIDE: it asserts the gateway EMITS the right agent
# commands and that the revoke route behaves; the strongSwan split-brain L5
# assertion is intentionally out of scope (it needs real swanctl daemon state the
# fake agent cannot supply, and is agent-side -- which this gateway refactor never
# touches).
#
# Like smoke_wireguard_apply.sh it MUTATES (creates a CA + server cert, revokes
# the cert, deletes the CA), so it is a dedicated, explicitly-run gate, not an
# every-iteration probe. Safe on a production-ish box: everything is scoped to a
# throwaway CA owned by agent-smoketest, a FAKE agent doing NO privileged ops; an
# EXIT trap deletes the CA (cascading its certs) on ANY failure.
#
# What it asserts:
#   L4  issuing a SERVER cert makes the gateway deploy it to the agent via
#       `ipsec_load_cert` + `ipsec_load_key` messages (recorded by the fixture)
#       -> proves the cert-deploy side-effect still fires after an extraction.
#   L5  the REVOKE route is DELETE /api/v1/ipsec/certificates/{id} (NOT POST
#       /revoke -- the documented past-incident) and the revoked serial lands in
#       the CA's CRL.
#
# Exit 0 = pass. Non-zero = a layer failed (details on stderr).
#
# Usage: GATEWAY_URL=http://localhost:8090 scripts/smoke_ipsec_apply.sh
set -uo pipefail

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8090}"
SMOKE_EMAIL="${SMOKE_EMAIL:?set it to the login email of a test account}"
SMOKE_PASSWORD="${SMOKE_PASSWORD:?set it to the password of the test account}"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FIXTURE_PKG="./tools/agent_smoketest"
AGENT_ID="agent-smoketest"
CA_NAME="smoketest-ipsec-ca"
RECORD_FILE="$(mktemp /tmp/ipsec_apply_probe.XXXXXX.jsonl)"

FIXTURE_PID=""
BEARER=""
CA_ID=""

log()  { echo "[ipsec-apply] $*" >&2; }
fail() { echo "[ipsec-apply] FAIL: $*" >&2; exit 1; }

ca_id_by_name() {
  curl --silent --max-time 5 "${GATEWAY_URL}/api/v1/ipsec/ca" \
    -H "Authorization: Bearer ${BEARER}" \
    | python3 -c "import json,sys
try:
    d=json.load(sys.stdin)
    rows=d if isinstance(d,list) else (d.get('cas') or d.get('data') or [])
    print(next((str(r['id']) for r in rows if r.get('name')=='$1'),''))
except Exception:
    print('')"
}

cleanup() {
  local code=$?
  if [[ -n "$BEARER" ]]; then
    local id="${CA_ID:-$(ca_id_by_name "$CA_NAME" 2>/dev/null || true)}"
    if [[ -n "$id" ]]; then
      curl --silent --max-time 10 -o /dev/null -X DELETE \
        "${GATEWAY_URL}/api/v1/ipsec/ca/${id}" -H "Authorization: Bearer ${BEARER}" || true
      log "cleanup: deleted CA ${CA_NAME} (id=${id}, cascades certs)"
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

json_field() { python3 -c "import json,sys
try: print(json.load(sys.stdin).get('$1',''))
except Exception: print('')"; }

# ---- run --------------------------------------------------------------------
command -v go >/dev/null 2>&1 || fail "go not on PATH (needed to run the fixture)"
auth

# Pre-clean a stale CA from an aborted prior run.
stale="$(ca_id_by_name "$CA_NAME")"
if [[ -n "$stale" ]]; then
  curl --silent --max-time 10 -o /dev/null -X DELETE \
    "${GATEWAY_URL}/api/v1/ipsec/ca/${stale}" -H "Authorization: Bearer ${BEARER}" || true
  log "pre-cleaned stale CA id=${stale}"
fi

log "starting agent_smoketest fixture (recording to ${RECORD_FILE})"
( cd "$REPO_ROOT" && exec go run "$FIXTURE_PKG" \
    -id "$AGENT_ID" -record "$RECORD_FILE" -duration 90s ) \
  >/tmp/ipsec_apply_fixture.log 2>&1 &
FIXTURE_PID=$!

connected="no"
for _ in $(seq 1 30); do
  if [[ "$(agent_connected)" == "yes" ]]; then connected="yes"; break; fi
  sleep 1
done
[[ "$connected" == "yes" ]] || fail "fixture did not register as ${AGENT_ID} within 30s (see /tmp/ipsec_apply_fixture.log)"
log "fixture registered as ${AGENT_ID} (connected)"
sleep 3   # let the post-auth config-sync burst drain

# --- create CA ---------------------------------------------------------------
log "creating throwaway IPSec CA ${CA_NAME} for ${AGENT_ID}"
ca_resp="$(curl --silent --max-time 20 -X POST \
  "${GATEWAY_URL}/api/v1/ipsec/ca" \
  -H "Authorization: Bearer ${BEARER}" -H "Content-Type: application/json" \
  --data "{\"agent_id\":\"${AGENT_ID}\",\"name\":\"${CA_NAME}\",\"common_name\":\"${CA_NAME}\"}")"
CA_ID="$(printf '%s' "$ca_resp" | json_field id)"
[[ -n "$CA_ID" && "$CA_ID" != "None" ]] || fail "CA create did not return an id (resp: ${ca_resp})"
log "CA created (id=${CA_ID})"

# --- issue SERVER cert (deploys to the agent) --------------------------------
cert_resp="$(curl --silent --max-time 30 -X POST \
  "${GATEWAY_URL}/api/v1/ipsec/ca/${CA_ID}/certificates" \
  -H "Authorization: Bearer ${BEARER}" -H "Content-Type: application/json" \
  --data '{"common_name":"smoketest-server","certificate_type":"server"}')"
CERT_ID="$(printf '%s' "$cert_resp" | json_field id)"
CERT_SERIAL="$(printf '%s' "$cert_resp" | json_field serial_number)"
[[ -n "$CERT_ID" && "$CERT_ID" != "None" ]] || fail "cert issue did not return an id (resp: ${cert_resp})"
log "server cert issued (id=${CERT_ID}, serial=${CERT_SERIAL})"

# --- L4: cert + key must have been deployed to the agent ---------------------
sleep 1
if grep -q '"type":"ipsec_load_cert"' "$RECORD_FILE" && grep -q '"type":"ipsec_load_key"' "$RECORD_FILE"; then
  log "L4 PASS: gateway deployed ipsec_load_cert + ipsec_load_key to ${AGENT_ID}"
else
  log "recorded frame types were:"; grep -oE '"type":"[a-z_]+"' "$RECORD_FILE" | sort | uniq -c | sed 's/^/[ipsec-apply]   /' >&2
  fail "L4: ipsec_load_cert / ipsec_load_key NOT recorded -- the cert-deploy side-effect did not fire"
fi

# --- L5: revoke route is DELETE .../{id}, and the serial lands in the CRL -----
revoke_code="$(curl --silent --max-time 15 -o /dev/null -w '%{http_code}' -X DELETE \
  "${GATEWAY_URL}/api/v1/ipsec/certificates/${CERT_ID}?reason=cessation" \
  -H "Authorization: Bearer ${BEARER}")"
[[ "$revoke_code" == "200" ]] || fail "L5: revoke DELETE .../certificates/${CERT_ID} returned ${revoke_code}, want 200 (route is DELETE, not POST /revoke)"

crl="$(curl --silent --max-time 15 "${GATEWAY_URL}/api/v1/ipsec/ca/${CA_ID}/crl" \
  -H "Authorization: Bearer ${BEARER}")"
in_crl="$(printf '%s' "$crl" | python3 -c "import json,sys
try:
    d=json.load(sys.stdin)
    print('yes' if '${CERT_SERIAL}' in (d.get('revoked_serials') or []) else 'no')
except Exception:
    print('no')")"
[[ "$in_crl" == "yes" ]] || fail "L5: revoked serial ${CERT_SERIAL} not in CRL (crl: ${crl})"
log "L5 PASS: revoke via DELETE -> 200, serial in CRL"

# --- self-clean: delete the CA (cascades the cert) ---------------------------
del_code="$(curl --silent --max-time 15 -o /dev/null -w '%{http_code}' -X DELETE \
  "${GATEWAY_URL}/api/v1/ipsec/ca/${CA_ID}" -H "Authorization: Bearer ${BEARER}")"
[[ "$del_code" == "204" || "$del_code" == "200" ]] || fail "CA delete returned ${del_code}, want 204/200"
CA_ID=""   # deleted; stop the trap from re-deleting
[[ -z "$(ca_id_by_name "$CA_NAME")" ]] || fail "CA still present after delete"
log "self-clean PASS: CA + cert deleted and gone"

log "ALL PASS (L4 cert-deploy write-probe + L5 revoke-route)"
exit 0
