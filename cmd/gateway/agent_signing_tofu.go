package main

// Gateway side of trust-on-first-use (TOFU) pinning of the agent-update
// signing key. See cmd/agent/agent_signing_tofu.go for the agent side.

import (
	"os"
	"strings"
	"time"
)

// announcedAgentSigningPubKeyHex returns the public key this gateway announces
// to authenticated agents, or "" when no valid signing seed is configured.
//
// It checks the seed BEFORE calling agentSigningSvc.PubKeyHex(): that call
// loads the key and deliberately exits the process when the seed is missing
// or unparseable (FAIL-FAST, see agent_signing.go). An agent login must not
// become a new trigger for that exit; without a seed the gateway simply
// announces nothing and agents keep their current behaviour.
func announcedAgentSigningPubKeyHex() string {
	if _, ok := parseAgentSigningSeed(os.Getenv(agentSigningKeyEnv)); !ok {
		return ""
	}
	return agentSigningSvc.PubKeyHex()
}

// authResponseMessage builds the auth reply. The update-signing public key is
// announced only to an authenticated agent; an agent without an embedded key
// pins it on first use.
func authResponseMessage(agentID string, success bool, message, signingPubKeyHex string) GatewayMessage {
	response := GatewayMessage{
		Type:      MessageTypeAuth,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"authenticated": success,
			"agent_id":      agentID,
			"message":       message,
		},
	}
	if success && signingPubKeyHex != "" {
		response.Data["agent_signing_pub_key_hex"] = signingPubKeyHex
	}
	return response
}

// effectivePinnedAgentKey returns the key an agent verifies updates against
// once this auth exchange completes:
//
//   - the key it reported (embedded at build time or pinned earlier), or
//   - for a TOFU-capable agent that reported none, the key this gateway is
//     announcing right now -- the agent pins it while handling the auth
//     response. Without this, such an agent would count as an unsigned legacy
//     build and be skipped by auto-update rollouts until its next reconnect.
func effectivePinnedAgentKey(reported string, agentDoesTOFU bool, announced string) string {
	if reported = strings.TrimSpace(reported); reported != "" {
		return reported
	}
	if agentDoesTOFU {
		return announced
	}
	return ""
}
