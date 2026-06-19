package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// WEB PKI CRYPTO — real cryptographic-property tests for web_pki_crypto.go
//
// These tests assert genuine X.509 / ECDSA security properties (key/cert
// correspondence, real signature verification against the CA, SAN/CN/usage/
// expiry semantics, PEM round-trip, serial randomness) rather than merely
// "no error". Test prefix: TestWebPKIProp*
// ============================================================================

// helpers ---------------------------------------------------------------------

func wpDecodeCert(t *testing.T, certPEM string) *x509.Certificate {
	t.Helper()
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		t.Fatalf("PEM decode of certificate returned nil block")
	}
	if block.Type != "CERTIFICATE" {
		t.Fatalf("expected PEM type CERTIFICATE, got %q", block.Type)
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("ParseCertificate failed: %v", err)
	}
	return cert
}

func wpDecodeECKey(t *testing.T, keyPEM string) *ecdsa.PrivateKey {
	t.Helper()
	block, _ := pem.Decode([]byte(keyPEM))
	if block == nil {
		t.Fatalf("PEM decode of key returned nil block")
	}
	if block.Type != "EC PRIVATE KEY" {
		t.Fatalf("expected PEM type EC PRIVATE KEY, got %q", block.Type)
	}
	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("ParseECPrivateKey failed: %v", err)
	}
	return key
}

// wpAssertKeyMatchesCert verifies the public key inside the certificate
// actually corresponds to the supplied private key (real correspondence,
// not just both being valid ECDSA objects).
func wpAssertKeyMatchesCert(t *testing.T, cert *x509.Certificate, key *ecdsa.PrivateKey) {
	t.Helper()
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatalf("certificate public key is not ECDSA: %T", cert.PublicKey)
	}
	if pub.Curve != key.Curve {
		t.Fatalf("curve mismatch: cert=%v key=%v", pub.Curve, key.Curve)
	}
	if pub.X.Cmp(key.PublicKey.X) != 0 || pub.Y.Cmp(key.PublicKey.Y) != 0 {
		t.Fatalf("public key in cert does not match private key's public key")
	}
}

// ----------------------------------------------------------------------------
// CA generation
// ----------------------------------------------------------------------------

func TestWebPKIPropCAGeneration(t *testing.T) {
	certPEM, keyPEM, expiresAt, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("generateWebCACertKeyPair: %v", err)
	}

	cert := wpDecodeCert(t, certPEM)
	key := wpDecodeECKey(t, keyPEM)

	// Key/cert correspondence — public key in cert MUST match the private key.
	wpAssertKeyMatchesCert(t, cert, key)

	// Must be a P-384 key per the documented intent.
	if cert.PublicKey.(*ecdsa.PublicKey).Curve != elliptic.P384() {
		t.Errorf("CA key is not P-384, got %v", cert.PublicKey.(*ecdsa.PublicKey).Curve)
	}

	// CA semantics.
	if !cert.IsCA {
		t.Errorf("CA cert IsCA = false, must be true")
	}
	if !cert.BasicConstraintsValid {
		t.Errorf("CA cert BasicConstraintsValid = false")
	}
	if cert.MaxPathLen != 1 {
		t.Errorf("CA MaxPathLen = %d, want 1", cert.MaxPathLen)
	}
	if cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		t.Errorf("CA cert missing KeyUsageCertSign")
	}
	if cert.KeyUsage&x509.KeyUsageCRLSign == 0 {
		t.Errorf("CA cert missing KeyUsageCRLSign")
	}

	// Subject.
	if cert.Subject.CommonName != "Privycs Web CA" {
		t.Errorf("CA CN = %q, want %q", cert.Subject.CommonName, "Privycs Web CA")
	}

	// Self-signed: must verify against itself.
	if err := cert.CheckSignatureFrom(cert); err != nil {
		t.Errorf("self-signed CA failed CheckSignatureFrom(self): %v", err)
	}

	// Expiry: ~10 years out. The returned expiresAt and cert.NotAfter denote the
	// same instant; x509 truncates NotAfter to whole seconds, so compare with a
	// 1s tolerance rather than exact equality.
	if d := expiresAt.Sub(cert.NotAfter); d < -time.Second || d > time.Second {
		t.Errorf("returned expiresAt %v not within 1s of cert.NotAfter %v", expiresAt, cert.NotAfter)
	}
	years := cert.NotAfter.Sub(cert.NotBefore).Hours() / 24 / 365
	if years < 9.5 || years > 10.5 {
		t.Errorf("CA validity ~%.1f years, want ~10", years)
	}

	// Serial: non-zero and large (random 128-bit, not a tiny counter).
	if cert.SerialNumber.Sign() <= 0 {
		t.Errorf("CA serial must be positive, got %v", cert.SerialNumber)
	}
	if cert.SerialNumber.BitLen() < 32 {
		t.Errorf("CA serial only %d bits — suspiciously small for a random 128-bit serial", cert.SerialNumber.BitLen())
	}
}

// Two CAs generated back-to-back must have distinct serials (randomness).
func TestWebPKIPropCASerialsDiffer(t *testing.T) {
	c1, _, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("ca1: %v", err)
	}
	c2, _, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("ca2: %v", err)
	}
	s1 := wpDecodeCert(t, c1).SerialNumber
	s2 := wpDecodeCert(t, c2).SerialNumber
	if s1.Cmp(s2) == 0 {
		t.Errorf("two independently generated CAs share serial %v — randomness broken", s1)
	}
}

// ----------------------------------------------------------------------------
// Server cert generation + real signature verification
// ----------------------------------------------------------------------------

func TestWebPKIPropServerCertVerifiesAgainstCA(t *testing.T) {
	caCertPEM, caKeyPEM, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("CA: %v", err)
	}
	caCert := wpDecodeCert(t, caCertPEM)

	const suffix = "branchsite.vpn"
	certPEM, keyPEM, expiresAt, err := generateWebServerCert(caCertPEM, caKeyPEM, suffix, 42)
	if err != nil {
		t.Fatalf("generateWebServerCert: %v", err)
	}

	srvCert := wpDecodeCert(t, certPEM)
	srvKey := wpDecodeECKey(t, keyPEM)

	// Key/cert correspondence.
	wpAssertKeyMatchesCert(t, srvCert, srvKey)

	// Server key is P-256 per documented intent.
	if srvCert.PublicKey.(*ecdsa.PublicKey).Curve != elliptic.P256() {
		t.Errorf("server key not P-256, got %v", srvCert.PublicKey.(*ecdsa.PublicKey).Curve)
	}

	// REAL signature check: server cert must be signed by the CA.
	if err := srvCert.CheckSignatureFrom(caCert); err != nil {
		t.Errorf("server cert NOT verifiable against its CA: %v", err)
	}

	// Full chain build + verify against a roots pool containing only this CA.
	roots := x509.NewCertPool()
	roots.AddCert(caCert)
	if _, err := srvCert.Verify(x509.VerifyOptions{
		Roots:       roots,
		DNSName:     "host." + suffix,
		KeyUsages:   []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		CurrentTime: time.Now(),
	}); err != nil {
		t.Errorf("x509.Verify of server cert against CA failed: %v", err)
	}

	// Serial: code passes serial straight through to big.NewInt(serial).
	if srvCert.SerialNumber.Cmp(big.NewInt(42)) != 0 {
		t.Errorf("server serial = %v, want 42", srvCert.SerialNumber)
	}

	// SAN: wildcard + bare suffix.
	wantSANs := map[string]bool{"*." + suffix: false, suffix: false}
	for _, n := range srvCert.DNSNames {
		if _, ok := wantSANs[n]; ok {
			wantSANs[n] = true
		}
	}
	for name, seen := range wantSANs {
		if !seen {
			t.Errorf("server cert missing expected SAN %q (got %v)", name, srvCert.DNSNames)
		}
	}

	// CN.
	if srvCert.Subject.CommonName != "*."+suffix {
		t.Errorf("server CN = %q, want %q", srvCert.Subject.CommonName, "*."+suffix)
	}

	// Key usage / ExtKeyUsage.
	if srvCert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		t.Errorf("server cert missing KeyUsageDigitalSignature")
	}
	if srvCert.KeyUsage&x509.KeyUsageKeyEncipherment == 0 {
		t.Errorf("server cert missing KeyUsageKeyEncipherment")
	}
	hasServerAuth := false
	for _, eku := range srvCert.ExtKeyUsage {
		if eku == x509.ExtKeyUsageServerAuth {
			hasServerAuth = true
		}
	}
	if !hasServerAuth {
		t.Errorf("server cert missing ExtKeyUsageServerAuth")
	}
	// Server cert must NOT be a CA.
	if srvCert.IsCA {
		t.Errorf("server (leaf) cert has IsCA = true — must be false")
	}

	// Expiry: ~1 year, returned expiresAt matches NotAfter (1s tolerance for
	// x509 second-truncation), and within the CA window.
	if d := expiresAt.Sub(srvCert.NotAfter); d < -time.Second || d > time.Second {
		t.Errorf("returned expiresAt %v not within 1s of cert.NotAfter %v", expiresAt, srvCert.NotAfter)
	}
	if srvCert.NotAfter.After(caCert.NotAfter) {
		t.Errorf("server NotAfter %v exceeds CA NotAfter %v", srvCert.NotAfter, caCert.NotAfter)
	}
	days := srvCert.NotAfter.Sub(srvCert.NotBefore).Hours() / 24
	if days < 360 || days > 370 {
		t.Errorf("server validity ~%.0f days, want ~365", days)
	}
}

// A cert signed by a DIFFERENT CA must FAIL verification against our CA.
// This is the negative half of "signature is actually checked".
func TestWebPKIPropForeignCertFailsVerification(t *testing.T) {
	// Our legitimate CA.
	caCertPEM, _, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("our CA: %v", err)
	}
	ourCA := wpDecodeCert(t, caCertPEM)

	// A second, independent CA.
	otherCertPEM, otherKeyPEM, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("other CA: %v", err)
	}

	// Leaf signed by the OTHER CA.
	leafPEM, _, _, err := generateWebServerCert(otherCertPEM, otherKeyPEM, "evil.vpn", 7)
	if err != nil {
		t.Fatalf("foreign leaf: %v", err)
	}
	leaf := wpDecodeCert(t, leafPEM)

	// CheckSignatureFrom our CA must fail.
	if err := leaf.CheckSignatureFrom(ourCA); err == nil {
		t.Errorf("SECURITY: leaf signed by a foreign CA verified against our CA — signature not actually checked")
	}

	// Chain verify with only our CA in roots must fail.
	roots := x509.NewCertPool()
	roots.AddCert(ourCA)
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots:     roots,
		DNSName:   "host.evil.vpn",
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}); err == nil {
		t.Errorf("SECURITY: foreign leaf passed x509.Verify against our CA-only root pool")
	}
}

// Tampering with the signature/body must invalidate verification.
func TestWebPKIPropTamperedCertFails(t *testing.T) {
	caCertPEM, caKeyPEM, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("CA: %v", err)
	}
	caCert := wpDecodeCert(t, caCertPEM)

	certPEM, _, _, err := generateWebServerCert(caCertPEM, caKeyPEM, "tamper.vpn", 9)
	if err != nil {
		t.Fatalf("leaf: %v", err)
	}
	block, _ := pem.Decode([]byte(certPEM))
	der := append([]byte(nil), block.Bytes...)
	// Flip a byte near the end (signature region).
	der[len(der)-1] ^= 0xFF
	tampered, err := x509.ParseCertificate(der)
	if err != nil {
		// Mangling may make it unparseable — that is also a rejection.
		return
	}
	if err := tampered.CheckSignatureFrom(caCert); err == nil {
		t.Errorf("SECURITY: tampered certificate still verified against CA")
	}
}

// ----------------------------------------------------------------------------
// Suffix normalization
// ----------------------------------------------------------------------------

func TestWebPKIPropSuffixNormalized(t *testing.T) {
	caCertPEM, caKeyPEM, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("CA: %v", err)
	}
	certPEM, _, _, err := generateWebServerCert(caCertPEM, caKeyPEM, "  EXAMPLE.VPN  ", 3)
	if err != nil {
		t.Fatalf("leaf: %v", err)
	}
	cert := wpDecodeCert(t, certPEM)
	if cert.Subject.CommonName != "*.example.vpn" {
		t.Errorf("suffix not trimmed/lowercased: CN = %q", cert.Subject.CommonName)
	}
	found := false
	for _, n := range cert.DNSNames {
		if n == "example.vpn" {
			found = true
		}
		if strings.ContainsAny(n, " ") || n != strings.ToLower(n) {
			t.Errorf("SAN %q not normalized", n)
		}
	}
	if !found {
		t.Errorf("normalized bare suffix SAN missing, got %v", cert.DNSNames)
	}
}

// ----------------------------------------------------------------------------
// PEM round-trip
// ----------------------------------------------------------------------------

func TestWebPKIPropPEMRoundTrip(t *testing.T) {
	certPEM, keyPEM, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("CA: %v", err)
	}

	// Cert round-trip via the production parser.
	cert, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("parsePEMCertificate: %v", err)
	}
	reEncoded := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}))
	if strings.TrimSpace(reEncoded) != strings.TrimSpace(certPEM) {
		t.Errorf("cert PEM did not round-trip identically")
	}

	// Key round-trip: parse, re-marshal, re-parse, compare D.
	raw, err := parsePEMPrivateKey(keyPEM)
	if err != nil {
		t.Fatalf("parsePEMPrivateKey: %v", err)
	}
	k1, ok := raw.(*ecdsa.PrivateKey)
	if !ok {
		t.Fatalf("parsed key is %T, want *ecdsa.PrivateKey", raw)
	}
	der, err := x509.MarshalECPrivateKey(k1)
	if err != nil {
		t.Fatalf("MarshalECPrivateKey: %v", err)
	}
	k2, err := x509.ParseECPrivateKey(der)
	if err != nil {
		t.Fatalf("re-parse: %v", err)
	}
	if k1.D.Cmp(k2.D) != 0 {
		t.Errorf("private scalar D changed across round-trip")
	}
}

// ----------------------------------------------------------------------------
// Error handling — malformed inputs must NOT silently succeed
// ----------------------------------------------------------------------------

func TestWebPKIPropMalformedInputsRejected(t *testing.T) {
	caCertPEM, caKeyPEM, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("CA: %v", err)
	}

	t.Run("garbage CA cert PEM", func(t *testing.T) {
		if _, _, _, err := generateWebServerCert("not a pem", caKeyPEM, "x.vpn", 1); err == nil {
			t.Errorf("expected error for garbage CA cert PEM")
		}
	})
	t.Run("garbage CA key PEM", func(t *testing.T) {
		if _, _, _, err := generateWebServerCert(caCertPEM, "-----BEGIN EC PRIVATE KEY-----\nZZZZ\n-----END EC PRIVATE KEY-----", "x.vpn", 1); err == nil {
			t.Errorf("expected error for garbage CA key PEM")
		}
	})
	t.Run("empty inputs", func(t *testing.T) {
		if _, _, _, err := generateWebServerCert("", "", "x.vpn", 1); err == nil {
			t.Errorf("expected error for empty CA cert/key")
		}
	})
	t.Run("parsePEMCertificate on key PEM", func(t *testing.T) {
		// Feeding a key into the cert parser must be rejected (wrong PEM type).
		if _, err := parsePEMCertificate(caKeyPEM); err == nil {
			t.Errorf("parsePEMCertificate accepted a private-key PEM")
		}
	})
	t.Run("parsePEMPrivateKey on cert PEM", func(t *testing.T) {
		if _, err := parsePEMPrivateKey(caCertPEM); err == nil {
			t.Errorf("parsePEMPrivateKey accepted a certificate PEM")
		}
	})
}

// ----------------------------------------------------------------------------
// certFingerprint
// ----------------------------------------------------------------------------

func TestWebPKIPropFingerprint(t *testing.T) {
	certPEM, _, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("CA: %v", err)
	}
	fp := certFingerprint(certPEM)

	// Format: 32 colon-separated uppercase hex byte pairs (SHA-256).
	parts := strings.Split(fp, ":")
	if len(parts) != 32 {
		t.Fatalf("fingerprint has %d byte groups, want 32: %q", len(parts), fp)
	}
	for _, p := range parts {
		if len(p) != 2 {
			t.Errorf("fingerprint group %q not 2 hex chars", p)
		}
		if p != strings.ToUpper(p) {
			t.Errorf("fingerprint group %q not uppercase", p)
		}
		if _, ok := new(big.Int).SetString(p, 16); !ok {
			t.Errorf("fingerprint group %q not valid hex", p)
		}
	}

	// Deterministic: same input -> same fingerprint.
	if certFingerprint(certPEM) != fp {
		t.Errorf("fingerprint not deterministic")
	}

	// Different cert -> different fingerprint.
	other, _, _, _ := generateWebCACertKeyPair()
	if certFingerprint(other) == fp {
		t.Errorf("distinct certs produced identical fingerprints")
	}

	// Malformed input -> empty string (documented behavior), not a panic.
	if got := certFingerprint("garbage"); got != "" {
		t.Errorf("certFingerprint(garbage) = %q, want empty", got)
	}
}

// Sanity: confirm certFingerprint hashes the DER (block.Bytes), not the PEM
// wrapper, by re-encoding identical DER and comparing fingerprints.
func TestWebPKIPropFingerprintHashesDER(t *testing.T) {
	certPEM, _, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("CA: %v", err)
	}
	block, _ := pem.Decode([]byte(certPEM))
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	reEncoded := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}))
	if certFingerprint(reEncoded) != certFingerprint(certPEM) {
		t.Errorf("fingerprint differs between original and re-encoded identical DER")
	}
}

// Compile-time touch so the pkix import stays referenced if assertions change.
var _ = pkix.Name{}
