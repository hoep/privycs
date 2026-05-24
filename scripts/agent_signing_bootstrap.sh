#!/bin/bash
# scripts/agent_signing_bootstrap.sh
#
# Explicit, deliberate rotation of the gateway's agent-update signing key.
# Replaces the silent regenerate that used to live in agent_signing.go::load()
# -- silent regeneration was the root cause of the v0.9.0.3 fleet-update
# outage because it orphaned every deployed agent's pinned pubkey.
#
# This target:
#   1. Refuses to run if a valid seed already exists (use --force to override).
#   2. Backs up /etc/privycs/secrets.env to .bak.YYYYMMDD_HHMMSS.
#   3. Generates a fresh Ed25519 keypair.
#   4. Writes the seed to PRIVYCS_AGENT_SIGNING_KEY in secrets.env, preserving
#      every other key in the file.
#   5. Writes the derived pubkey to /etc/privycs/agent_signing_pub.key (0644).
#   6. Prints the rollout checklist (the list of agents that need to be
#      manually re-deployed because their pinned pubkey just became invalid).

set -euo pipefail

SECRETS=/etc/privycs/secrets.env
PUB_FILE=/etc/privycs/agent_signing_pub.key
FORCE=0
[[ "${1:-}" == "--force" ]] && FORCE=1

RED='\033[0;31m'
YELLOW='\033[1;33m'
GREEN='\033[0;32m'
NC='\033[0m'

# Refuse if a valid seed already exists, unless --force.
if [ -r "$SECRETS" ]; then
    existing=$(sudo grep -oP '(?<=^PRIVYCS_AGENT_SIGNING_KEY=)[0-9a-fA-F]{64}' "$SECRETS" 2>/dev/null || true)
    if [ -n "$existing" ] && [ "$FORCE" -ne 1 ]; then
        echo -e "${RED}REFUSING:${NC} a valid signing seed already exists in $SECRETS"
        echo
        echo "Rotating the gateway signing key will INVALIDATE every deployed agent's"
        echo "auto-update path -- they pinned the OLD pubkey at build time and will reject"
        echo "the next agent_binary_update with signature-verify failure."
        echo
        echo "If you really mean to rotate, re-run with --force, then plan to manually"
        echo "re-deploy the new agent binary to every agent host (the rollout checklist"
        echo "will be printed after rotation)."
        exit 1
    fi
fi

# Backup
TS=$(date +%Y%m%d_%H%M%S)
BACKUP="${SECRETS}.bak.${TS}"
if [ -r "$SECRETS" ]; then
    sudo cp -p "$SECRETS" "$BACKUP"
    echo "Backed up current secrets.env -> $BACKUP"
fi

# Generate fresh Ed25519 keypair via Go (avoids dependency on openssl version
# specifics, and uses the same crypto/ed25519 the gateway uses).
TMPDIR=$(mktemp -d)
trap "rm -rf $TMPDIR" EXIT
cat > "$TMPDIR/gen.go" <<'GOEOF'
package main
import (
    "crypto/ed25519"
    "crypto/rand"
    "encoding/hex"
    "fmt"
)
func main() {
    pub, priv, err := ed25519.GenerateKey(rand.Reader)
    if err != nil { panic(err) }
    fmt.Printf("%s %s\n", hex.EncodeToString(priv.Seed()), hex.EncodeToString(pub))
}
GOEOF
read -r SEED PUB < <(cd "$TMPDIR" && go run gen.go)
if [ -z "$SEED" ] || [ -z "$PUB" ]; then
    echo -e "${RED}FATAL:${NC} key generation failed"
    exit 2
fi

# Write seed to secrets.env, preserving every other line.
TMPSECRETS=$(mktemp)
if [ -r "$SECRETS" ]; then
    sudo cat "$SECRETS" > "$TMPSECRETS"
else
    : > "$TMPSECRETS"
fi
if grep -q "^PRIVYCS_AGENT_SIGNING_KEY=" "$TMPSECRETS"; then
    sed -i "s|^PRIVYCS_AGENT_SIGNING_KEY=.*|PRIVYCS_AGENT_SIGNING_KEY=${SEED}|" "$TMPSECRETS"
else
    echo "PRIVYCS_AGENT_SIGNING_KEY=${SEED}" >> "$TMPSECRETS"
fi
sudo install -m 0600 -o privycs -g privycs "$TMPSECRETS" "$SECRETS"
rm -f "$TMPSECRETS"

# Write pubkey file
echo "$PUB" | sudo tee "$PUB_FILE" >/dev/null
sudo chown privycs:privycs "$PUB_FILE"
sudo chmod 0644 "$PUB_FILE"

echo
echo -e "${GREEN}Rotation complete.${NC}"
echo "  New seed   : ${SEED:0:8}...${SEED: -8}  (full value in $SECRETS)"
echo "  New pubkey : $PUB"
echo "  Backup     : $BACKUP"
echo

# Rollout checklist
echo -e "${YELLOW}=========================================================================${NC}"
echo -e "${YELLOW} ROLLOUT REQUIRED -- the rotation orphans every deployed agent's pinned${NC}"
echo -e "${YELLOW} pubkey. Until the steps below are done, agent_binary_update WILL fail${NC}"
echo -e "${YELLOW} signature-verify on every agent that still has the old pubkey embedded.${NC}"
echo -e "${YELLOW}=========================================================================${NC}"
echo
echo "  Step 1) Rebuild the local agent + gateway with the NEW pubkey embedded:"
echo "             make agent && make gateway"
echo
echo "  Step 2) Restart the gateway so it loads the new seed:"
echo "             ./privycs-stop.sh && ./privycs-start.sh"
echo
echo "  Step 3) Manually deploy the new agent binary to EVERY remote host."
echo "          The list of currently-connected agents pinned to the OLD pubkey:"
if command -v psql >/dev/null 2>&1 && sudo -u postgres psql -d privycs -tAc \
    "SELECT 1" >/dev/null 2>&1; then
    sudo -u postgres psql -d privycs -tAc "
        SELECT '             - ' || agent_id || '  (last seen ' || last_seen::text || ')'
        FROM agent_configurations
        WHERE last_seen > NOW() - INTERVAL '7 days'
        ORDER BY agent_id;" 2>/dev/null
else
    echo "             (could not list agents -- privycs DB not reachable from here)"
fi
echo
echo "          One-liner per host (via SSH):"
echo "             curl -fsSLo /opt/privycs/bin/privycs-agent.new https://app.privycs.com/downloads/privycs-agent-linux-amd64"
echo "             chmod +x /opt/privycs/bin/privycs-agent.new"
echo "             mv /opt/privycs/bin/privycs-agent.new /opt/privycs/bin/privycs-agent"
echo "             systemctl restart privycs-agent"
echo
echo "  Step 4) Watch the gateway log for [AgentSign] DRIFT warnings; the warning"
echo "          appears once per agent that re-authenticates with the OLD pubkey"
echo "          still embedded -- the list above should drain to empty."
echo
