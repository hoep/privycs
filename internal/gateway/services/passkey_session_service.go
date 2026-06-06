package services

import (
	"crypto/rand"
	"encoding/base64"
)

// GeneratePasskeySession generates a cryptographically secure, URL-safe random
// string of exactly the requested length, for passkey session/challenge IDs.
// Extracted from cmd/gateway's passkey_utils.go.
func GeneratePasskeySession(length int) string {
	bytes := make([]byte, length)
	_, _ = rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)[:length]
}
