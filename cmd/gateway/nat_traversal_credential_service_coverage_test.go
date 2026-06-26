package main

// Coverage tests for nat_traversal_credential_service.go (WS5 monolith grind).
//
// Scope: the pure RFC-5766 TURN credential logic -- the constructor,
// the HMAC-SHA1 credential computation, and ValidateCredential's parse +
// expiry + HMAC-match branches. The DB-backed methods (GenerateCredential,
// GetSharedSecret, generateAndStoreSharedSecret) reach Gateway config
// getters/setters that hit the live config table and are NOT exercised
// here -- they are covered indirectly only via the pure helpers they call.
//
// All names are prefixed natcredCov / TestNatcredCov to avoid collisions.

import (
	"crypto/hmac"
	"crypto/sha1" // #nosec G505 -- matches production: RFC 5766 mandates HMAC-SHA1 for TURN
	"encoding/base64"
	"fmt"
	"testing"
	"time"
)

// natcredCovExpected recomputes the production HMAC-SHA1 base64 credential
// independently so the assertion is not just "equals itself".
func natcredCovExpected(username, secret string) string {
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(username))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// ----------------------------------------------------------------------------
// NewNATTraversalCredentialService
// ----------------------------------------------------------------------------

func TestNatcredCovNewService(t *testing.T) {
	g := &Gateway{}
	s := NewNATTraversalCredentialService(g)
	if s == nil {
		t.Fatal("expected non-nil service")
	}
	if s.gateway != g {
		t.Fatal("service gateway not wired to the passed gateway")
	}
}

// ----------------------------------------------------------------------------
// computeTURNCredential
// ----------------------------------------------------------------------------

func TestNatcredCovComputeTURNCredential_KnownVector(t *testing.T) {
	// Pre-computed independently: HMAC-SHA1("1999999999:user-1:agent-9", "secret123")
	const want = "9AbaMW09Nc+qH7N83ucZk42MGE0="
	got := computeTURNCredential("1999999999:user-1:agent-9", "secret123")
	if got != want {
		t.Fatalf("computeTURNCredential = %q, want %q", got, want)
	}
}

func TestNatcredCovComputeTURNCredential_DeterministicAndKeyed(t *testing.T) {
	a := computeTURNCredential("u", "k1")
	b := computeTURNCredential("u", "k1")
	if a != b {
		t.Fatal("HMAC must be deterministic for the same inputs")
	}
	c := computeTURNCredential("u", "k2")
	if a == c {
		t.Fatal("different shared secret must yield a different credential")
	}
	if a != natcredCovExpected("u", "k1") {
		t.Fatal("credential does not match independent recomputation")
	}
}

// ----------------------------------------------------------------------------
// ValidateCredential
// ----------------------------------------------------------------------------

func TestNatcredCovValidateCredential_Valid(t *testing.T) {
	s := NewNATTraversalCredentialService(&Gateway{})
	secret := "topsecret"
	expiry := time.Now().Add(1 * time.Hour).Unix()
	username := fmt.Sprintf("%d:user-1:agent-1", expiry)

	key, ok := s.ValidateCredential(username, "realm", secret)
	if !ok {
		t.Fatal("expected valid credential")
	}
	if key != natcredCovExpected(username, secret) {
		t.Fatalf("returned key %q does not match expected HMAC", key)
	}
}

func TestNatcredCovValidateCredential_Expired(t *testing.T) {
	s := NewNATTraversalCredentialService(&Gateway{})
	expiry := time.Now().Add(-1 * time.Minute).Unix()
	username := fmt.Sprintf("%d:user-1:agent-1", expiry)

	key, ok := s.ValidateCredential(username, "realm", "secret")
	if ok {
		t.Fatal("expected expired credential to be rejected")
	}
	if key != "" {
		t.Fatalf("expected empty key on rejection, got %q", key)
	}
}

func TestNatcredCovValidateCredential_UnparseableUsername(t *testing.T) {
	s := NewNATTraversalCredentialService(&Gateway{})
	// No leading integer -> Sscanf fails -> rejected.
	key, ok := s.ValidateCredential("not-a-number:user:agent", "realm", "secret")
	if ok {
		t.Fatal("expected unparseable username to be rejected")
	}
	if key != "" {
		t.Fatalf("expected empty key, got %q", key)
	}
}
