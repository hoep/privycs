package main

import (
	"errors"
	"strings"
	"testing"
)

// connectTokenMatchRe matches the WHERE condition of the connect token lookup
// (enrollmentTokenMatchSQL with the t. alias): $1 is the digest, $2 the token
// as sent.
const connectTokenMatchRe = `WHERE \(t\.token = \$1 OR \(t\.token = \$2 AND t\.token NOT LIKE 'sha256:%'\)\)`

// A stored JWT secret is opened only as a master-key envelope or as a legacy
// plain hex secret; anything else is refused instead of becoming an HMAC key.
func TestCredentialSecret_OpenRefusesNonHexNonEnvelope(t *testing.T) {
	km := NewAgentKeyManager(nil, "test-master-key")
	const secret = "0123456789abcdef0123456789abcdef"

	sealed, err := sealCredentialSecret(km, secret)
	if err != nil {
		t.Fatalf("sealCredentialSecret: %v", err)
	}
	if sealed == secret || strings.Contains(sealed, secret) {
		t.Fatalf("SECURITY: sealed value carries the plain secret: %q", sealed)
	}
	if got, err := openCredentialSecret(km, sealed); err != nil || got != secret {
		t.Fatalf("envelope: got (%q, %v), want (%q, nil)", got, err, secret)
	}

	// Legacy rows: plain hex stays readable, with and without a key manager.
	if got, err := openCredentialSecret(km, secret); err != nil || got != secret {
		t.Fatalf("legacy hex: got (%q, %v), want (%q, nil)", got, err, secret)
	}
	if got, err := openCredentialSecret(nil, secret); err != nil || got != secret {
		t.Fatalf("legacy hex without km: got (%q, %v), want (%q, nil)", got, err, secret)
	}

	// Neither hex nor an envelope of this master key: refused.
	other, err := NewAgentKeyManager(nil, "another-master-key").EncryptKey(secret)
	if err != nil {
		t.Fatalf("EncryptKey: %v", err)
	}
	for _, stored := range []string{"per-agent-secret-not-hex", "", other} {
		if got, err := openCredentialSecret(km, stored); err == nil || got != "" {
			t.Errorf("SECURITY: %q opened as (%q, %v), want refusal", stored, got, err)
		}
	}
	if _, err := openCredentialSecret(nil, sealed); !errors.Is(err, errFieldEncryptionUnavailable) {
		t.Errorf("envelope without km: err = %v, want errFieldEncryptionUnavailable", err)
	}
	if _, err := sealCredentialSecret(nil, secret); !errors.Is(err, errFieldEncryptionUnavailable) {
		t.Errorf("seal without km: err = %v, want errFieldEncryptionUnavailable", err)
	}
}

// The digest a database dump shows is not a token: presenting it matches
// nothing, and no hint is ever cut from a digest.
func TestEnrollmentToken_StoredDigestIsNotAToken(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	digest := hashEnrollmentToken(token)
	if !strings.HasPrefix(digest, enrollmentTokenHashPrefix) || strings.Contains(digest, token) {
		t.Fatalf("digest %q has the wrong form", digest)
	}

	stored := &EnrollmentToken{storedToken: digest}
	if stored.matchesPresented(digest) {
		t.Fatal("SECURITY: the stored digest was accepted as the token")
	}
	if !stored.matchesPresented(token) {
		t.Fatal("the real token was not accepted")
	}
	if stored.matchesPresented("") || (&EnrollmentToken{}).matchesPresented(token) {
		t.Fatal("SECURITY: an empty presented or stored token matched")
	}

	// Legacy plaintext row: compared as it is.
	legacy := &EnrollmentToken{storedToken: token}
	if !legacy.matchesPresented(token) || legacy.matchesPresented(hashEnrollmentToken(token)) {
		t.Fatal("legacy plaintext row compared wrongly")
	}

	// The SQL lookup only falls back to plaintext for rows that are not digests.
	if !strings.Contains(enrollmentTokenMatchSQL, "NOT LIKE 'sha256:%'") {
		t.Fatalf("SECURITY: plaintext branch of the lookup is not limited to non-digest rows: %s", enrollmentTokenMatchSQL)
	}

	if hint := storedTokenHint(digest, ""); hint != "" {
		t.Fatalf("SECURITY: hint %q cut from a digest", hint)
	}
	if hint := storedTokenHint(digest, enrollmentTokenHint(token)); hint != "..."+token[len(token)-4:] {
		t.Fatalf("hint = %q, want the stored hint", hint)
	}
}
