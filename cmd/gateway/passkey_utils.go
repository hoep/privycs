package main

import (
	"crypto/rand"
	"encoding/base64"
)

// generatePasskeySession generates a cryptographically secure random string for passkey sessions
func generatePasskeySession(length int) string {
	bytes := make([]byte, length)
	_, _ = rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)[:length]
}
