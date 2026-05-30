package main

// Coverage tests for ipsec_pki_crypto.go (Phase F-164).
//
// Covers the pure crypto helpers:
//   generateSerialNumber -- 128-bit random serial per RFC 5280
//   parsePEMCertificate  -- decode + validate PEM-encoded cert
//   parsePEMPrivateKey   -- decode RSA/ECDSA/PKCS8 keys
//   encodePrivateKeyToPEM -- encode RSA/ECDSA back to PEM
//
// The full generateIPSecCACertKeyPair / generateIPSecCertKeyPair
// flows take long-running CA-key generation; they are exercised
// via integration tests.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// generateSerialNumber
// ============================================================================

// CONTRACT PIN: serial numbers MUST fit in 128 bits per RFC 5280.
// Larger values are rejected by some X.509 validators (browser-
// embedded ones in particular).
func TestGenerateSerialNumber_Within128Bits(t *testing.T) {
	t.Parallel()
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	for i := 0; i < 20; i++ {
		got, err := generateSerialNumber()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil {
			t.Fatal("serial must not be nil")
		}
		if got.Cmp(limit) >= 0 {
			t.Errorf("serial %v exceeds 128-bit limit", got)
		}
		if got.Sign() < 0 {
			t.Errorf("serial must be non-negative, got %v", got)
		}
	}
}

// CONTRACT PIN: serials are non-deterministic across calls.
// Reusing the same serial twice violates X.509 uniqueness
// requirements. Confirm two consecutive calls differ.
func TestGenerateSerialNumber_NonDeterministic(t *testing.T) {
	t.Parallel()
	a, _ := generateSerialNumber()
	b, _ := generateSerialNumber()
	if a.Cmp(b) == 0 {
		t.Errorf("two serials collided: %v == %v", a, b)
	}
}

// ============================================================================
// parsePEMCertificate
// ============================================================================

// CONTRACT PIN: bad PEM input MUST surface as "failed to decode PEM
// block", not a panic. The handlers expose this error verbatim.
func TestParsePEMCertificate_GarbageInput(t *testing.T) {
	t.Parallel()
	_, err := parsePEMCertificate("not-a-pem")
	if err == nil {
		t.Fatal("expected error from garbage input")
	}
	if !strings.Contains(err.Error(), "failed to decode PEM block") {
		t.Errorf("wording: %v", err)
	}
}

// CONTRACT PIN: a PEM block of the wrong type (e.g. "PRIVATE KEY"
// instead of "CERTIFICATE") MUST be rejected with the type-mismatch
// wording. Otherwise the downstream ParseCertificate would emit a
// less helpful error.
func TestParsePEMCertificate_WrongType(t *testing.T) {
	t.Parallel()
	pemStr := string(pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY", // wrong type
		Bytes: []byte{0x00},
	}))
	_, err := parsePEMCertificate(pemStr)
	if err == nil {
		t.Fatal("expected error from wrong type")
	}
	if !strings.Contains(err.Error(), "unexpected PEM type") {
		t.Errorf("wording: %v", err)
	}
}

// Round-trip: generate a tiny self-signed cert, encode to PEM,
// parse it back -- happy path.
func TestParsePEMCertificate_HappyRoundTrip(t *testing.T) {
	t.Parallel()
	pemStr := buildTestCertPEM(t)
	cert, err := parsePEMCertificate(pemStr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cert == nil {
		t.Fatal("cert must not be nil")
	}
}

// ============================================================================
// parsePEMPrivateKey
// ============================================================================

func TestParsePEMPrivateKey_GarbageInput(t *testing.T) {
	t.Parallel()
	_, err := parsePEMPrivateKey("not-a-pem")
	if err == nil {
		t.Fatal("expected error from garbage input")
	}
	if !strings.Contains(err.Error(), "failed to decode PEM block") {
		t.Errorf("wording: %v", err)
	}
}

// CONTRACT PIN: unknown PEM types (NEW THING / SSH KEY / etc) are
// rejected with the "unsupported PEM key type" wording. This is
// the only thing between an admin pasting the wrong file and a
// crashing certificate-deploy flow.
func TestParsePEMPrivateKey_UnsupportedType(t *testing.T) {
	t.Parallel()
	pemStr := string(pem.EncodeToMemory(&pem.Block{
		Type:  "DSA PRIVATE KEY",
		Bytes: []byte{0x00},
	}))
	_, err := parsePEMPrivateKey(pemStr)
	if err == nil {
		t.Fatal("expected error from unsupported type")
	}
	if !strings.Contains(err.Error(), "unsupported PEM key type") {
		t.Errorf("wording: %v", err)
	}
}

// Round-trip: encode then decode an ECDSA P-256 key.
func TestParsePEMPrivateKey_ECDSARoundTrip(t *testing.T) {
	t.Parallel()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	pemStr, err := encodePrivateKeyToPEM(priv)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	parsed, err := parsePEMPrivateKey(pemStr)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if _, ok := parsed.(*ecdsa.PrivateKey); !ok {
		t.Errorf("round-trip returned %T, want *ecdsa.PrivateKey", parsed)
	}
}

// ============================================================================
// encodePrivateKeyToPEM
// ============================================================================

func TestEncodePrivateKeyToPEM_RSAYieldsRSALabel(t *testing.T) {
	t.Parallel()
	priv, err := rsa.GenerateKey(rand.Reader, 1024) // small key for test speed
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	got, err := encodePrivateKeyToPEM(priv)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !strings.Contains(got, "RSA PRIVATE KEY") {
		t.Error("RSA key must emit 'RSA PRIVATE KEY' label")
	}
}

// ============================================================================
// Helpers
// ============================================================================

func buildTestCertPEM(t *testing.T) string {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("CreateCertificate: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: der,
	}))
}
