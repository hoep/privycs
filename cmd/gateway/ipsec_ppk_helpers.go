package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// generateIPSecPPK creates a fresh 256-bit RFC 8784 Postquantum Preshared Key
// plus a unique identifier. The identifier is sent over the wire in the
// PPK_IDENTITY notify; the secret is mixed into the IKE_AUTH key derivation
// alongside the classical (EC)DH agreement.
//
// Returns the PPK identifier and the secret as a 64-character hex string
// (no `0x` prefix — the caller adds it when emitting swanctl.conf, and the
// agent stores raw hex on the wire). The identifier is short, URL-safe, and
// unique enough that collisions are statistically impossible.
func generateIPSecPPK() (id, secretHex string, err error) {
	idBytes := make([]byte, 12) // 96 bits of identifier entropy
	if _, err := rand.Read(idBytes); err != nil {
		return "", "", fmt.Errorf("read PPK id entropy: %w", err)
	}
	id = "ppk-" + hex.EncodeToString(idBytes)

	secretBytes := make([]byte, 32) // 256-bit secret
	if _, err := rand.Read(secretBytes); err != nil {
		return "", "", fmt.Errorf("read PPK secret entropy: %w", err)
	}
	secretHex = hex.EncodeToString(secretBytes)

	return id, secretHex, nil
}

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
