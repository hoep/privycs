package services

import (
	"encoding/hex"
	"strings"
	"testing"
)

// GenerateIPSecPPK is non-deterministic (crypto/rand), so the test pins its
// INVARIANTS rather than a golden value: id shape ("ppk-" + 24 hex chars),
// secret shape (64 hex chars / 256 bits), both valid hex, and uniqueness
// across calls (the collision-impossible guarantee the PPK identity relies on).
func TestGenerateIPSecPPK(t *testing.T) {
	id, secret, err := GenerateIPSecPPK()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasPrefix(id, "ppk-") {
		t.Errorf("id %q missing ppk- prefix", id)
	}
	idHex := strings.TrimPrefix(id, "ppk-")
	if len(idHex) != 24 { // 12 bytes -> 24 hex chars
		t.Errorf("id hex length = %d, want 24", len(idHex))
	}
	if _, err := hex.DecodeString(idHex); err != nil {
		t.Errorf("id hex not decodable: %v", err)
	}

	if len(secret) != 64 { // 32 bytes -> 64 hex chars
		t.Errorf("secret length = %d, want 64", len(secret))
	}
	if _, err := hex.DecodeString(secret); err != nil {
		t.Errorf("secret hex not decodable: %v", err)
	}

	// Uniqueness across calls.
	seenID := map[string]struct{}{id: {}}
	seenSecret := map[string]struct{}{secret: {}}
	for i := 0; i < 50; i++ {
		id2, secret2, err := GenerateIPSecPPK()
		if err != nil {
			t.Fatalf("iteration %d: %v", i, err)
		}
		if _, dup := seenID[id2]; dup {
			t.Errorf("duplicate id generated: %q", id2)
		}
		if _, dup := seenSecret[secret2]; dup {
			t.Errorf("duplicate secret generated: %q", secret2)
		}
		seenID[id2] = struct{}{}
		seenSecret[secret2] = struct{}{}
	}
}
