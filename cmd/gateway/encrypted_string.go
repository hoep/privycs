package main

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

// ============================================================================
// EncryptedString — transparent field encryption at rest
// ============================================================================
//
// EncryptedString is a string that is transparently encrypted in the
// database: driver.Valuer encrypts on write, sql.Scanner decrypts on read.
// It is backed by the master key of the live AgentKeyManager (the same
// AES-256-GCM crypto as the agent-key envelopes) — no separate key store
// is introduced.
//
// Purpose: several "*_encrypted" columns historically stored PLAINTEXT
// because encryption was a per-call manual step that was easy to forget
// (Production-Readiness Plan §0.1). Routing such a column through this type
// makes encryption automatic at the DB boundary — forgetting becomes
// structurally impossible.
//
// The read path is deliberately TOLERANT: a stored value that is not a
// decryptable envelope is returned verbatim. This is mandatory for a safe,
// non-breaking rollout — existing plaintext rows keep working unchanged,
// and only new writes produce envelopes. GCM's authentication tag makes a
// false-positive decryption of non-ciphertext effectively impossible, so a
// legacy plaintext value is never silently corrupted. Same principle as
// cmd/gateway/key_material.go.
//
// Scope: use EncryptedString for gateway-global config secrets (master-key
// decryptable by the gateway). Agent-bound key material that needs per-agent
// key isolation must keep using AgentKeyManager.EncryptWithAgentKey
// explicitly — a Scanner has no agent context.

// fieldEncryptionManager backs EncryptedString. It is set once at gateway
// startup via InitFieldEncryption. Until then (early boot, unit tests)
// EncryptedString passes values through unchanged, so it degrades safely.
var fieldEncryptionManager *AgentKeyManager

// InitFieldEncryption wires the master-key crypto into EncryptedString.
// Called once from the gateway constructor after the AgentKeyManager exists.
func InitFieldEncryption(km *AgentKeyManager) {
	fieldEncryptionManager = km
}

// EncryptedString transparently encrypts its value at rest. See file header.
type EncryptedString string

// Value implements driver.Valuer: it encrypts the string for storage.
// An empty string is stored as-is; if encryption is not initialised the
// value passes through unchanged (safe degradation).
func (e EncryptedString) Value() (driver.Value, error) {
	s := string(e)
	if s == "" || fieldEncryptionManager == nil {
		return s, nil
	}
	enc, err := fieldEncryptionManager.EncryptKey(s)
	if err != nil {
		return nil, fmt.Errorf("EncryptedString: field encryption failed: %w", err)
	}
	return enc, nil
}

// Scan implements sql.Scanner: it decrypts a stored value, tolerating
// legacy plaintext. A genuine master-key envelope is decrypted; anything
// else (legacy plaintext, including PEM, which can never be valid base64)
// is returned verbatim. It never errors on undecryptable input.
func (e *EncryptedString) Scan(src any) error {
	if src == nil {
		*e = ""
		return nil
	}
	var raw string
	switch v := src.(type) {
	case string:
		raw = v
	case []byte:
		raw = string(v)
	default:
		return fmt.Errorf("EncryptedString: cannot scan %T", src)
	}
	if raw == "" || fieldEncryptionManager == nil {
		*e = EncryptedString(raw)
		return nil
	}
	// Tolerant decrypt: PEM key material can never be a valid envelope, so
	// skip it outright; for everything else try to decrypt and, on failure,
	// treat the value as already-plaintext.
	if !strings.HasPrefix(strings.TrimSpace(raw), "-----BEGIN") {
		if dec, err := fieldEncryptionManager.decryptKey(raw); err == nil {
			*e = EncryptedString(dec)
			return nil
		}
	}
	*e = EncryptedString(raw)
	return nil
}

// String returns the plaintext value.
func (e EncryptedString) String() string { return string(e) }
