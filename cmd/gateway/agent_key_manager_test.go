package main

// Tests for AgentKeyManager's pure-crypto surface (plan D-Encryption).
//
// The methods covered here are master-key-only -- they don't touch the
// database, so we can construct a manager with `getDB=nil` and exercise the
// AES-256-GCM round-trip directly:
//
//   - NewAgentKeyManager           (SHA-256 derivation of the 32-byte key)
//   - EncryptKey / decryptKey      (master-key AES-GCM round-trip)
//   - Tamper detection             (any ciphertext-byte mutation must fail
//                                   the GCM auth tag)
//
// The agent-key-backed methods (DecryptWithAgentKey, EncryptWithAgentKey,
// ReEncryptForAgent, RotateAgentKey...) all read or write rows from
// agent_encryption_keys; those are covered in a sqlmock-driven follow-up
// (Phase F) when we have the repository interface in place.

import (
	"encoding/base64"
	"strings"
	"testing"
)

const testMasterKey = "test-master-key-for-encryption-tests-only"

func newTestKeyManager(_ *testing.T) *AgentKeyManager {
	// getDB is nil; all tests in this file avoid DB-touching methods.
	return NewAgentKeyManager(nil, testMasterKey)
}

func TestNewAgentKeyManager_DerivesShortKey(t *testing.T) {
	t.Parallel()
	km := NewAgentKeyManager(nil, "x")
	// SHA-256 always produces 32 bytes regardless of input length.
	if got := len(km.masterKey); got != 32 {
		t.Errorf("masterKey length = %d, want 32 (SHA-256 output)", got)
	}
}

func TestNewAgentKeyManager_DerivesLongKey(t *testing.T) {
	t.Parallel()
	km := NewAgentKeyManager(nil, strings.Repeat("p", 1024))
	if got := len(km.masterKey); got != 32 {
		t.Errorf("masterKey length = %d, want 32 (SHA-256 output)", got)
	}
}

func TestNewAgentKeyManager_DeterministicDerivation(t *testing.T) {
	t.Parallel()
	a := NewAgentKeyManager(nil, "same-input")
	b := NewAgentKeyManager(nil, "same-input")
	for i := 0; i < 32; i++ {
		if a.masterKey[i] != b.masterKey[i] {
			t.Errorf("derivation not deterministic at byte %d", i)
			return
		}
	}
}

func TestEncryptKey_DecryptKey_RoundTrip(t *testing.T) {
	t.Parallel()
	km := newTestKeyManager(t)
	plain := "wg-private-key-base64-blob-yEi9...=="

	enc, err := km.EncryptKey(plain)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if enc == "" {
		t.Fatal("encrypted output is empty")
	}
	if enc == plain {
		t.Errorf("encrypted output equals plaintext")
	}

	dec, err := km.decryptKey(enc)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if dec != plain {
		t.Errorf("round-trip mismatch: got %q, want %q", dec, plain)
	}
}

func TestEncryptKey_NonceUniqueness(t *testing.T) {
	t.Parallel()
	km := newTestKeyManager(t)
	plain := "same-plaintext"

	// Encrypting the same plaintext twice must produce different
	// ciphertexts (random nonce). Otherwise the construction would leak
	// plaintext equality across rows.
	a, err := km.EncryptKey(plain)
	if err != nil {
		t.Fatalf("a: %v", err)
	}
	b, err := km.EncryptKey(plain)
	if err != nil {
		t.Fatalf("b: %v", err)
	}
	if a == b {
		t.Errorf("two encryptions of the same plaintext produced identical output; nonce is not random")
	}
}

func TestEncryptKey_EmptyPlaintext(t *testing.T) {
	t.Parallel()
	km := newTestKeyManager(t)
	enc, err := km.EncryptKey("")
	if err != nil {
		t.Fatalf("Encrypt(empty): %v", err)
	}
	dec, err := km.decryptKey(enc)
	if err != nil {
		t.Fatalf("Decrypt(empty): %v", err)
	}
	if dec != "" {
		t.Errorf("decrypt of empty plaintext returned %q", dec)
	}
}

func TestDecryptKey_TamperDetection(t *testing.T) {
	t.Parallel()
	km := newTestKeyManager(t)

	enc, err := km.EncryptKey("genuine-secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	// Decode, flip a single byte mid-ciphertext, re-encode.
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(raw) < 16 {
		t.Fatalf("ciphertext too short to mutate: %d bytes", len(raw))
	}
	raw[len(raw)-1] ^= 0x01 // mutate the auth tag
	tampered := base64.StdEncoding.EncodeToString(raw)

	if _, err := km.decryptKey(tampered); err == nil {
		t.Fatal("tampered ciphertext should fail GCM auth, got nil error")
	}
}

func TestDecryptKey_InvalidBase64(t *testing.T) {
	t.Parallel()
	km := newTestKeyManager(t)
	if _, err := km.decryptKey("!!!not base64!!!"); err == nil {
		t.Fatal("expected error on invalid base64")
	}
}

func TestDecryptKey_TooShortForNonce(t *testing.T) {
	t.Parallel()
	km := newTestKeyManager(t)
	// 4 bytes of base64-decoded data -- GCM nonce is 12 bytes so this is too short.
	short := base64.StdEncoding.EncodeToString([]byte{0x01, 0x02, 0x03, 0x04})
	_, err := km.decryptKey(short)
	if err == nil {
		t.Fatal("expected error for ciphertext shorter than nonce")
	}
	if !strings.Contains(err.Error(), "too short") {
		t.Errorf("error should describe short-ciphertext condition, got %q", err)
	}
}

func TestDecryptKey_WrongMasterKey(t *testing.T) {
	t.Parallel()
	// Encrypt with one master key, decrypt with another. Must fail.
	encrypter := NewAgentKeyManager(nil, "master-key-A")
	enc, err := encrypter.EncryptKey("payload")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	decrypter := NewAgentKeyManager(nil, "master-key-B")
	if _, err := decrypter.decryptKey(enc); err == nil {
		t.Fatal("decrypt with wrong master key should fail GCM auth")
	}
}

func TestEncryptKey_LargePayload(t *testing.T) {
	t.Parallel()
	km := newTestKeyManager(t)
	// 1 MiB of payload to confirm the implementation isn't accidentally
	// length-bounded somewhere.
	big := strings.Repeat("x", 1024*1024)
	enc, err := km.EncryptKey(big)
	if err != nil {
		t.Fatalf("Encrypt large: %v", err)
	}
	dec, err := km.decryptKey(enc)
	if err != nil {
		t.Fatalf("Decrypt large: %v", err)
	}
	if dec != big {
		t.Errorf("large round-trip mismatch (len got=%d want=%d)", len(dec), len(big))
	}
}
