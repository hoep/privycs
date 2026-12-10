package main

// Agent-update Ed25519 signature verification (plan 0.4).
//
// The agent's auto-update path verifies a signature from the gateway in
// verify-and-log-only TRANSITION mode -- the install never blocks. A later,
// deliberate flip moves this to enforcement once the entire fleet runs a
// signing-capable build.
//
// The agent's pinned public key is embedded at build time via ldflags:
//
//	-X main.agentSigningPubKeyHex=<hex-of-Ed25519-pubkey>
//
// The Makefile reads /etc/privycs/agent_signing_pub.key (written by the
// gateway when its signing key is created) and passes it through. Agents
// built without that file simply log "no embedded pubkey" and install
// unchanged -- this is the natural rolling deployment: the first signed
// agent that lands also embeds the pubkey, and subsequent updates verify.

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/hoep/privycs/pkg/logger"
)

// agentSigningPubKeyHex is the gateway's Ed25519 public key (hex), pinned at
// build time. Empty for agents built before signing was wired up -- those
// behave exactly as today.
var agentSigningPubKeyHex string

// verifyAgentBinarySignature checks the gateway's Ed25519 signature against
// the downloaded binary at binaryPath. Plan 0.4 ENFORCE mode (since v0.9.0.2):
//
//   - Agents built WITHOUT an embedded pubkey (legacy v0.9.0.0 and earlier)
//     skip verification with an info log. Enforcement cannot apply -- they
//     have no key to verify against. These agents continue to install via
//     SHA-256 only, exactly as before signing was wired up.
//
//   - Agents WITH an embedded pubkey require a valid signature on every
//     update. Missing, malformed, or non-verifying signature -> the
//     function returns an error and the caller aborts the install. The
//     gateway must sign every published binary (which it does: see
//     cmd/gateway/agent_signing.go lazy-init + cached signing).
//
//   - Agents without an embedded key (public GitHub release builds) enforce
//     the same way once they have pinned their gateway's key on first use
//     (agent_signing_tofu.go). Before that first pin there is no key, and the
//     legacy SHA-256-only path above applies.
func verifyAgentBinarySignature(binaryPath, sigB64 string) error {
	pubKeyHex, source := effectiveSigningPubKeyHex()

	// No embedded and no pinned key: no enforcement possible.
	if pubKeyHex == "" {
		if sigB64 == "" {
			logger.Info("[AgentSign] no signature and no signing key (neither embedded nor pinned) -- skipping verification (SHA-256 still applies)")
		} else {
			logger.Info("[AgentSign] signature provided but this agent has no signing key (neither embedded nor pinned) -- skipping verification")
		}
		return nil
	}

	// Signing-capable agent: enforce.
	if sigB64 == "" {
		logger.Error("[AgentSign] update has NO signature but this agent enforces signing (%s key) -- rejecting install", source)
		return fmt.Errorf("agent-update lacks an Ed25519 signature (this agent enforces signing; gateway misconfigured?)")
	}
	pub, err := hex.DecodeString(pubKeyHex)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		logger.Error("[AgentSign] %s pubkey is invalid (%d bytes, err=%v) -- rejecting for safety", source, len(pub), err)
		return fmt.Errorf("%s agent-signing pubkey is invalid (%d bytes)", source, len(pub))
	}
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil || len(sig) != ed25519.SignatureSize {
		logger.Error("[AgentSign] update signature is malformed (%d bytes, err=%v) -- rejecting", len(sig), err)
		return fmt.Errorf("update signature is malformed (%d bytes)", len(sig))
	}
	// #nosec G304 -- binaryPath is the just-downloaded agent-update temp file managed by this process
	data, err := os.ReadFile(binaryPath)
	if err != nil {
		logger.Error("[AgentSign] read binary for verification failed: %v -- rejecting", err)
		return fmt.Errorf("read update binary for signature verification: %w", err)
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), data, sig) {
		logger.Error("[AgentSign] SIGNATURE INVALID against the pinned gateway pubkey -- rejecting install")
		return fmt.Errorf("update signature does not verify against the pinned gateway pubkey")
	}
	logger.Info("[AgentSign] Ed25519 signature verified against the pinned gateway pubkey")
	return nil
}
