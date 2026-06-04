package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// GenerateIPSecPPK creates a fresh 256-bit RFC 8784 Postquantum Preshared Key
// plus a unique identifier. The identifier is sent over the wire in the
// PPK_IDENTITY notify; the secret is mixed into the IKE_AUTH key derivation
// alongside the classical (EC)DH agreement.
//
// Returns the PPK identifier ("ppk-" + 24 hex chars / 96 bits of entropy) and
// the secret as a 64-character hex string (256 bits, no "0x" prefix -- the
// caller adds it when emitting swanctl.conf, and the agent stores raw hex on
// the wire). Extracted verbatim from cmd/gateway/ipsec_ppk_helpers.go.
func GenerateIPSecPPK() (id, secretHex string, err error) {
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
