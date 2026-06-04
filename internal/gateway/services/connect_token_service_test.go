package services

import (
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

const testConnectSecret = "test-connect-secret-0123456789"

// Round-trip: a token issued with a secret verifies with that secret and its
// peer_id extracts back out.
func TestConnectJWT_IssueVerifyExtract_RoundTrip(t *testing.T) {
	tok, err := IssueConnectJWT(4242, "agent-x", testConnectSecret)
	if err != nil {
		t.Fatalf("IssueConnectJWT: %v", err)
	}
	if err := VerifyConnectJWT(tok, testConnectSecret); err != nil {
		t.Errorf("VerifyConnectJWT on a freshly-issued token must pass, got %v", err)
	}
	peerID, err := ExtractPeerIDFromJWT(tok)
	if err != nil {
		t.Fatalf("ExtractPeerIDFromJWT: %v", err)
	}
	if peerID != 4242 {
		t.Errorf("peer_id = %d, want 4242", peerID)
	}
}

// A token verified with the WRONG secret must fail.
func TestConnectJWT_WrongSecret_Fails(t *testing.T) {
	tok, _ := IssueConnectJWT(1, "agent-x", testConnectSecret)
	if err := VerifyConnectJWT(tok, "a-different-secret"); err == nil {
		t.Error("verification with the wrong secret must fail")
	}
}

// A tampered token body must fail signature verification.
func TestConnectJWT_Tampered_Fails(t *testing.T) {
	tok, _ := IssueConnectJWT(1, "agent-x", testConnectSecret)
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("expected 3 JWT parts, got %d", len(parts))
	}
	// Corrupt the payload segment.
	tampered := parts[0] + "." + parts[1] + "x." + parts[2]
	if err := VerifyConnectJWT(tampered, testConnectSecret); err == nil {
		t.Error("verification of a tampered token must fail")
	}
}

// CONTRACT PIN: a token signed with a non-HMAC method ("none") must be rejected
// by the signing-method guard.
func TestConnectJWT_NonHMACMethod_Rejected(t *testing.T) {
	claims := jwt.MapClaims{"peer_id": 1.0, "agent_id": "a"}
	unsigned := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	tokStr, err := unsigned.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("build none-signed token: %v", err)
	}
	if err := VerifyConnectJWT(tokStr, testConnectSecret); err == nil {
		t.Error("a 'none'-signed token must be rejected by the signing-method guard")
	}
}

// ExtractPeerIDFromJWT works WITHOUT the secret (unverified parse) -- pin that,
// since callers rely on extract-then-verify ordering.
func TestConnectJWT_ExtractWithoutSecret(t *testing.T) {
	tok, _ := IssueConnectJWT(77, "agent-y", testConnectSecret)
	peerID, err := ExtractPeerIDFromJWT(tok)
	if err != nil || peerID != 77 {
		t.Errorf("unverified extract = (%d,%v), want (77,nil)", peerID, err)
	}
}

func TestConnectJWT_ExtractMalformed_Errors(t *testing.T) {
	if _, err := ExtractPeerIDFromJWT("not-a-jwt"); err == nil {
		t.Error("malformed token must return a parse error")
	}
}

// A token without a peer_id claim must surface the missing-claim error.
func TestConnectJWT_ExtractMissingPeerID_Errors(t *testing.T) {
	claims := jwt.MapClaims{"agent_id": "a"} // no peer_id
	tok, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testConnectSecret))
	if _, err := ExtractPeerIDFromJWT(tok); err == nil {
		t.Error("missing peer_id claim must error")
	}
}
