package main

// Tests for ipsec_ppk_helpers.go -- both funcs 0%% -> 100%%.
//
// generateIPSecPPK mints a fresh 256-bit RFC 8784 PPK + identifier.
// Cryptographically sensitive: the format ("ppk-" + 24-char hex
// identifier, 64-char hex secret) is wire-protocol load-bearing (the
// agent stores the raw hex and emits it via PPK_IDENTITY in the IKE
// exchange).
//
// encryptForAgent is a tiny wrapper around AgentKeyManager.EncryptKey
// with a nil-guard. The agentID parameter is intentionally unused
// today (master-key envelope) but kept for forward-compat -- the test
// pins that the parameter is silently swallowed today so a future
// per-agent envelope refactor is structurally a drop-in change rather
// than a signature break.

import (
	"encoding/hex"
	"strings"
	"testing"
)

// ============================================================================
// generateIPSecPPK -- crypto contract
// ============================================================================

// REGRESSION GUARD -- identifier format is "ppk-" + 24 hex chars
// (12 bytes * 2). Wire-protocol contract; the agent expects this
// exact prefix to route the PPK_IDENTITY notify. A refactor that
// changed the prefix or length would silently break PPK negotiation
// against existing peers.
func TestGenerateIPSecPPK_IdentifierFormat(t *testing.T) {
	t.Parallel()
	id, _, err := generateIPSecPPK()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(id, "ppk-") {
		t.Errorf("identifier %q missing 'ppk-' prefix", id)
	}
	hexBody := strings.TrimPrefix(id, "ppk-")
	if len(hexBody) != 24 {
		t.Errorf("identifier hex body = %d chars, want 24 (= 12 bytes)", len(hexBody))
	}
	if _, decodeErr := hex.DecodeString(hexBody); decodeErr != nil {
		t.Errorf("identifier hex body is not valid hex: %v", decodeErr)
	}
}

// REGRESSION GUARD -- secret is exactly 64 hex chars (= 256 bits).
// RFC 8784 doesn't fix a length but our deployment standardised on
// 256-bit. Catches a future bump-to-128/512 that would break
// agent-side parsers expecting the fixed width.
func TestGenerateIPSecPPK_SecretFormat(t *testing.T) {
	t.Parallel()
	_, secret, err := generateIPSecPPK()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(secret) != 64 {
		t.Errorf("secret = %d hex chars, want 64 (= 256 bits)", len(secret))
	}
	if _, decodeErr := hex.DecodeString(secret); decodeErr != nil {
		t.Errorf("secret is not valid hex: %v", decodeErr)
	}
	if strings.HasPrefix(secret, "0x") || strings.HasPrefix(secret, "0X") {
		t.Errorf("secret must not carry 0x prefix (caller adds it): %q", secret)
	}
}

// Entropy smoke -- 50 invocations all produce distinct identifiers
// AND distinct secrets. Cheap insurance against a future broken
// rand-source.
func TestGenerateIPSecPPK_EntropyAcrossCalls(t *testing.T) {
	t.Parallel()
	seenIDs := make(map[string]struct{}, 50)
	seenSecrets := make(map[string]struct{}, 50)
	for i := 0; i < 50; i++ {
		id, secret, err := generateIPSecPPK()
		if err != nil {
			t.Fatalf("iter %d: unexpected error: %v", i, err)
		}
		if _, dup := seenIDs[id]; dup {
			t.Fatalf("iter %d: duplicate identifier %q -- entropy broken", i, id)
		}
		if _, dup := seenSecrets[secret]; dup {
			t.Fatalf("iter %d: duplicate secret %q -- entropy broken", i, secret)
		}
		seenIDs[id] = struct{}{}
		seenSecrets[secret] = struct{}{}
	}
}

// ============================================================================
// encryptForAgent -- nil-guard + happy path
// ============================================================================

// REGRESSION GUARD -- when agentKeyManager is nil (e.g. gateway
// boot-up race where a handler fires before key-manager init
// completes), the function MUST return a clear error rather than
// panicking. Pins the nil-check that protects against initialization
// races at startup.
func TestGateway_encryptForAgent_NilKeyManager(t *testing.T) {
	t.Parallel()
	gw := &Gateway{} // agentKeyManager left nil
	out, err := gw.encryptForAgent("agent-A", "plaintext")
	if err == nil {
		t.Fatal("expected error when agentKeyManager is nil, got nil")
	}
	if out != "" {
		t.Errorf("expected empty output on nil-km error, got %q", out)
	}
	if !strings.Contains(err.Error(), "agent key manager not initialized") {
		t.Errorf("error message should mention key manager init, got: %v", err)
	}
}

// REGRESSION GUARD -- agentID parameter is currently unused (master
// key encryption). Pin that calling with two different agentIDs +
// the same plaintext does NOT produce different ciphertexts today.
// When per-agent envelope encryption lands, this test should be
// updated to assert the OPPOSITE -- which is the explicit signal
// that the refactor changed semantics.
func TestGateway_encryptForAgent_AgentIDIgnoredToday(t *testing.T) {
	t.Parallel()
	km := NewAgentKeyManager(nil, "test-pw-for-ppk")
	gw := &Gateway{agentKeyManager: km}

	const plain = "ppk-secret-blob"
	encA, errA := gw.encryptForAgent("agent-A", plain)
	if errA != nil {
		t.Fatalf("encrypt for agent-A: %v", errA)
	}
	encB, errB := gw.encryptForAgent("agent-B", plain)
	if errB != nil {
		t.Fatalf("encrypt for agent-B: %v", errB)
	}
	if encA == "" || encB == "" {
		t.Fatal("expected non-empty ciphertexts")
	}
	// Two encryptions of the same plaintext yield DIFFERENT ciphertexts
	// because of nonce uniqueness, NOT because of agentID. Round-trip
	// both via the same km to prove agentID had no effect on the keying.
	gotA, err := km.decryptKey(encA)
	if err != nil {
		t.Fatalf("decrypt encA: %v", err)
	}
	gotB, err := km.decryptKey(encB)
	if err != nil {
		t.Fatalf("decrypt encB: %v", err)
	}
	if gotA != plain || gotB != plain {
		t.Errorf("round-trip mismatch: gotA=%q gotB=%q want %q", gotA, gotB, plain)
	}
}
