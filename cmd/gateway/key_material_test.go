package main

import "testing"

// These tests verify the key-material crypto used by Production-Readiness
// Plan 0.1c: gateway-encrypted key material is written with EncryptKey and
// read back through decryptKeyMaterial. NewAgentKeyManager(nil, ...) gives a
// DB-free manager — EncryptKey/decryptKey use only the master key, and the
// hardened decryptKeyMaterial skips the agent-key (DB) path when getDB is
// nil. The agent-key (cloned-row) path is exercised separately with a DB.

func TestDecryptKeyMaterialMasterKeyRoundTrip(t *testing.T) {
	km := NewAgentKeyManager(nil, "key-material-unit-test-master-key")
	for _, plain := range []string{
		"x",
		"a-pre-shared-key-value",
		"-----BEGIN PRIVATE KEY-----\nMIIBVAIBADANBgkq\n-----END PRIVATE KEY-----",
	} {
		env, err := km.EncryptKey(plain)
		if err != nil {
			t.Fatalf("EncryptKey(%q): %v", plain, err)
		}
		if env == plain {
			t.Fatalf("EncryptKey did not transform %q", plain)
		}
		if got := km.decryptKeyMaterial("", env); got != plain {
			t.Fatalf("master-key round-trip mismatch: got %q, want %q", got, plain)
		}
	}
}

func TestDecryptKeyMaterialTolerance(t *testing.T) {
	km := NewAgentKeyManager(nil, "key-material-unit-test-master-key")

	// Legacy plaintext PEM passes through unchanged.
	pem := "-----BEGIN CERTIFICATE-----\nMIICdummycertdata\n-----END CERTIFICATE-----"
	if got := km.decryptKeyMaterial("", pem); got != pem {
		t.Fatalf("plaintext PEM not passed through: got %q", got)
	}

	// Legacy plaintext (non-PEM, non-envelope) passes through unchanged.
	for _, legacy := range []string{"plain-psk-7", "literal#secret", "no-envelope-here"} {
		if got := km.decryptKeyMaterial("", legacy); got != legacy {
			t.Fatalf("legacy plaintext not preserved: got %q, want %q", got, legacy)
		}
	}

	// Empty passes through.
	if got := km.decryptKeyMaterial("", ""); got != "" {
		t.Fatalf("empty not preserved: %q", got)
	}

	// Valid base64 that is NOT a real GCM envelope must come back verbatim:
	// GCM authentication fails, the tolerant fallback returns the input
	// unchanged -- a legacy value is never decrypted into garbage.
	notCipher := "YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXoxMjM0NTY3ODkw"
	if got := km.decryptKeyMaterial("", notCipher); got != notCipher {
		t.Fatalf("non-ciphertext base64 not preserved: got %q, want %q", got, notCipher)
	}
}

func TestDecryptKeyMaterialNilAndDBSafe(t *testing.T) {
	// Nil manager: pass through, no panic.
	var nilKM *AgentKeyManager
	if got := nilKM.decryptKeyMaterial("", "value"); got != "value" {
		t.Fatalf("nil manager should pass through: got %q", got)
	}

	// Manager without a DB handle: an undecryptable value must not panic on
	// the agent-key path -- it is skipped, the value passes through.
	km := NewAgentKeyManager(nil, "key-material-unit-test-master-key")
	if got := km.decryptKeyMaterial("agent-1", "YWJjZGVmZ2hpamtsbW5v"); got != "YWJjZGVmZ2hpamtsbW5v" {
		t.Fatalf("DB-less manager should pass through undecryptable input: got %q", got)
	}
}
