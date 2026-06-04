package main

// Tests for ipsec_ppk_helpers.go's encryptForAgent.
//
// (generateIPSecPPK moved to internal/gateway/services -- its crypto-contract
// tests moved with it to services/ipsec_ppk_service_test.go.)
//
// encryptForAgent is a tiny wrapper around AgentKeyManager.EncryptKey
// with a nil-guard. The agentID parameter is intentionally unused
// today (master-key envelope) but kept for forward-compat -- the test
// pins that the parameter is silently swallowed today so a future
// per-agent envelope refactor is structurally a drop-in change rather
// than a signature break.

import (
	"strings"
	"testing"
)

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
