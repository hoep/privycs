#!/bin/bash
# Pre-flight validator: refuses to start if signing-key sources have drifted.
# Catches the silent-regenerate failure mode that broke v0.9.0.3 rollout.

SECRETS=/etc/privycs/secrets.env
PUB_FILE=/etc/privycs/agent_signing_pub.key
AGENT_BIN=/home/privycs/projects/privycs/bin/agent

echo "[preflight] checking signing-key alignment ..."

# 1) Seed from secrets.env (requires sudo to read mode-0600 file)
SEED=$(sudo grep -oP '(?<=^PRIVYCS_AGENT_SIGNING_KEY=)[0-9a-fA-F]{64}' "$SECRETS")
if [[ -z "$SEED" ]]; then
    echo "[preflight] FATAL: PRIVYCS_AGENT_SIGNING_KEY missing from $SECRETS"
    exit 1
fi

# 2) Pubkey from .key file
PUB_FILE_VAL=$(sudo tr -d '[:space:]' < "$PUB_FILE")
if [[ -z "$PUB_FILE_VAL" ]]; then
    echo "[preflight] FATAL: $PUB_FILE missing or empty"
    exit 2
fi

# 3) Pubkey embedded in local agent binary
AGENT_EMBED=""
if [[ -f "$AGENT_BIN" ]]; then
    AGENT_EMBED=$(strings "$AGENT_BIN" | grep -E '^[0-9a-fA-F]{64}$' | head -1)
fi

# 4) Derive expected pubkey from seed via a one-shot go program in a tempdir
TMPDIR=$(mktemp -d)
trap "rm -rf $TMPDIR" EXIT
cat > "$TMPDIR/derive.go" <<GOEOF
package main
import ("crypto/ed25519"; "encoding/hex"; "fmt")
func main() {
    seed, _ := hex.DecodeString("$SEED")
    if len(seed) != ed25519.SeedSize { return }
    pub := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
    fmt.Print(hex.EncodeToString(pub))
}
GOEOF
DERIVED=$(cd "$TMPDIR" && go run derive.go 2>/dev/null)
if [[ -z "$DERIVED" ]]; then
    echo "[preflight] FATAL: could not derive pubkey from seed (bad hex/length?)"
    exit 3
fi

echo "[preflight]   seed         : ${SEED:0:8}...${SEED: -8}"
echo "[preflight]   pub (file)   : $PUB_FILE_VAL"
echo "[preflight]   pub (derived): $DERIVED"
echo "[preflight]   pub (embed)  : ${AGENT_EMBED:-<empty>}"

if [[ "$DERIVED" != "$PUB_FILE_VAL" ]]; then
    echo "[preflight] FATAL: derived pubkey != pub file"
    echo "[preflight]   secrets.env and agent_signing_pub.key are out of sync."
    echo "[preflight]   Refusing to start -- fix manually before continuing."
    exit 4
fi
if [[ -n "$AGENT_EMBED" && "$AGENT_EMBED" != "$DERIVED" ]]; then
    echo "[preflight] FATAL: local agent binary has a different embedded pubkey"
    echo "[preflight]   Embedded:  $AGENT_EMBED"
    echo "[preflight]   Required:  $DERIVED"
    echo "[preflight]   Run: make agent  to rebuild with the current pubkey."
    exit 5
fi

echo "[preflight] OK -- all three are consistent. Safe to start."
exit 0
