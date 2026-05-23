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
	"os"

	"github.com/hoep/privycs/pkg/logger"
)

// agentSigningPubKeyHex is the gateway's Ed25519 public key (hex), pinned at
// build time. Empty for agents built before signing was wired up -- those
// behave exactly as today.
var agentSigningPubKeyHex string

// verifyAgentBinarySignature checks the gateway's Ed25519 signature against
// the downloaded binary at binaryPath. Result is logged; the function never
// returns an error and never blocks the update (transition mode).
func verifyAgentBinarySignature(binaryPath, sigB64 string) {
	switch {
	case sigB64 == "" && agentSigningPubKeyHex == "":
		logger.Info("[AgentSign] no signature in update message and no embedded pubkey -- transition mode, accepting")
		return
	case sigB64 == "":
		logger.Warning("[AgentSign] no signature in update message (gateway not signing yet?) -- transition mode, accepting")
		return
	case agentSigningPubKeyHex == "":
		logger.Info("[AgentSign] signature provided but this agent build has no embedded pubkey -- transition mode, skipping verification")
		return
	}

	pub, err := hex.DecodeString(agentSigningPubKeyHex)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		logger.Warning("[AgentSign] embedded pubkey is not a valid Ed25519 key (%d bytes, err=%v) -- transition mode, skipping verification", len(pub), err)
		return
	}
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil || len(sig) != ed25519.SignatureSize {
		logger.Warning("[AgentSign] update message carries an invalid Ed25519 signature (%d bytes, err=%v) -- transition mode, accepting (would block in enforce mode)", len(sig), err)
		return
	}
	// #nosec G304 -- binaryPath is the just-downloaded agent-update temp file managed by this process
	data, err := os.ReadFile(binaryPath)
	if err != nil {
		logger.Warning("[AgentSign] read binary for signature verification failed: %v -- transition mode, accepting", err)
		return
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), data, sig) {
		logger.Warning("[AgentSign] SIGNATURE INVALID -- transition mode, accepting (would block in enforce mode); investigate the gateway's signing key configuration")
		return
	}
	logger.Info("[AgentSign] Ed25519 signature verified against the pinned gateway pubkey")
}
