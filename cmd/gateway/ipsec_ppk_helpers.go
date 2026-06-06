package main

import (
	"fmt"
)

// generateIPSecPPK moved to internal/gateway/services (services.GenerateIPSecPPK).

// encryptForAgent wraps AgentKeyManager.EncryptKey with a small piece of
// boilerplate so call sites can stay readable. The agentID is unused at
// the moment because EncryptKey uses the master key, but we keep the
// parameter so future per-agent envelope encryption is a drop-in change.
func (g *Gateway) encryptForAgent(agentID, plaintext string) (string, error) {
	if g.agentKeyManager == nil {
		return "", fmt.Errorf("agent key manager not initialized")
	}
	_ = agentID
	return g.agentKeyManager.EncryptKey(plaintext)
}
