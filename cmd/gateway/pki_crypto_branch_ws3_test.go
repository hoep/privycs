package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"testing"
	"time"

	gopkcs12 "software.sslmate.com/src/go-pkcs12"
)

// ============================================================================
// WS3 security-first coverage: PKI cert generation / signing / PKCS12 chain.
//
// These tests cover the still-uncovered *reachable* branches of the pure
// crypto transforms in ipsec_pki_crypto.go and web_pki_crypto.go. Every
// assertion parses the emitted PEM/DER back with crypto/x509 and checks
// byte-faithful, source-defined behaviour. No DB, file, network, or root.
//
// Unreachable branches (error returns from rand.Reader, x509.MarshalEC...,
// x509.CreateCertificate on well-formed templates) are intentionally NOT
// targeted -- they cannot be triggered deterministically in-process.
// ============================================================================

// TestGenerateIPSecCertKeyPairInheritsCDPFromCAWS3 hits the branch at
// ipsec_pki_crypto.go:236 where the leaf certificate inherits the CA's CRL
// distribution points because the issue request supplies none of its own.
func TestGenerateIPSecCertKeyPairInheritsCDPFromCAWS3(t *testing.T) {
	const cdpURL = "http://crl.example.test/ipsec-ca.crl"

	caReq := &CreateIPSecCARequest{
		CommonName:            "CDP Inherit CA",
		KeyType:               "rsa",
		KeySize:               2048,
		ValidityDays:          3650,
		CRLDistributionPoints: []string{cdpURL},
	}
	caCertPEM, caKeyPEM, err := generateIPSecCACertKeyPair(caReq)
	if err != nil {
		t.Fatalf("CA gen: %v", err)
	}

	// Sanity: the CA itself carries the CDP.
	caCert, err := parsePEMCertificate(caCertPEM)
	if err != nil {
		t.Fatalf("parse CA: %v", err)
	}
	if len(caCert.CRLDistributionPoints) != 1 || caCert.CRLDistributionPoints[0] != cdpURL {
		t.Fatalf("CA CDP = %v, want [%s]", caCert.CRLDistributionPoints, cdpURL)
	}

	// Request WITHOUT its own CDP -> leaf must inherit the CA's CDP.
	req := &CreateIPSecCertificateRequest{
		CommonName:      "inherits-cdp-leaf",
		CertificateType: "server",
		ValidityDays:    365,
	}
	certPEM, _, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, req, 4242)
	if err != nil {
		t.Fatalf("cert gen: %v", err)
	}
	leaf, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("parse leaf: %v", err)
	}
	if len(leaf.CRLDistributionPoints) != 1 || leaf.CRLDistributionPoints[0] != cdpURL {
		t.Errorf("leaf inherited CDP = %v, want [%s]", leaf.CRLDistributionPoints, cdpURL)
	}
}

// TestGenerateIPSecCertKeyPairRequestCDPOverridesCAWS3 documents the override
// path: a request CDP wins over the CA CDP (lines 239-241).
func TestGenerateIPSecCertKeyPairRequestCDPOverridesCAWS3(t *testing.T) {
	caReq := &CreateIPSecCARequest{
		CommonName:            "CDP Override CA",
		KeyType:               "rsa",
		KeySize:               2048,
		ValidityDays:          3650,
		CRLDistributionPoints: []string{"http://crl.example.test/ca.crl"},
	}
	caCertPEM, caKeyPEM, err := generateIPSecCACertKeyPair(caReq)
	if err != nil {
		t.Fatalf("CA gen: %v", err)
	}

	const reqCDP = "http://crl.example.test/override.crl"
	req := &CreateIPSecCertificateRequest{
		CommonName:            "override-cdp-leaf",
		CertificateType:       "client",
		CRLDistributionPoints: []string{reqCDP},
	}
	certPEM, _, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, req, 4243)
	if err != nil {
		t.Fatalf("cert gen: %v", err)
	}
	leaf, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("parse leaf: %v", err)
	}
	if len(leaf.CRLDistributionPoints) != 1 || leaf.CRLDistributionPoints[0] != reqCDP {
		t.Errorf("leaf CDP = %v, want request override [%s]", leaf.CRLDistributionPoints, reqCDP)
	}
}

// TestGeneratePKCS12BundleSkipsNonCertBlocksWS3 hits the `continue` at
// ipsec_pki_crypto.go:429-430: a non-CERTIFICATE PEM block embedded in the
// CA-chain argument must be silently skipped while real certs are included.
func TestGeneratePKCS12BundleSkipsNonCertBlocksWS3(t *testing.T) {
	caCertPEM, caKeyPEM := newTestCACov(t)

	clientReq := &CreateIPSecCertificateRequest{
		CommonName:      "p12-skip-noncert-client",
		CertificateType: "client",
	}
	clientCertPEM, clientKeyPEM, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, clientReq, 7001)
	if err != nil {
		t.Fatalf("client cert gen: %v", err)
	}

	// Prepend a non-CERTIFICATE PEM block to the CA chain bundle. The parser
	// must skip it (continue) and still pick up the trailing CA certificate.
	junkBlock := string(pem.EncodeToMemory(&pem.Block{
		Type:  "EC PARAMETERS",
		Bytes: []byte{0x06, 0x05, 0x2b, 0x81, 0x04, 0x00, 0x22},
	}))
	bundle := junkBlock + caCertPEM

	pfx, err := generatePKCS12Bundle(bundle, clientCertPEM, clientKeyPEM, "p12pass", PKCS12Modern)
	if err != nil {
		t.Fatalf("p12 encode with junk-prefixed chain: %v", err)
	}
	if len(pfx) == 0 {
		t.Fatal("expected non-empty PKCS#12 output")
	}

	// Decode it back and confirm exactly the one CA cert ended up in the chain.
	_, leaf, caChain, derr := gopkcs12.DecodeChain(pfx, "p12pass")
	if derr != nil {
		t.Fatalf("decode p12: %v", derr)
	}
	if leaf == nil || leaf.Subject.CommonName != "p12-skip-noncert-client" {
		t.Errorf("unexpected leaf in p12: %+v", leaf)
	}
	if len(caChain) != 1 {
		t.Fatalf("expected exactly 1 CA in chain (junk skipped), got %d", len(caChain))
	}
}

// TestGeneratePKCS12BundleMalformedCertBlockWS3 hits the parse-error branch at
// ipsec_pki_crypto.go:433-435: a PEM block typed CERTIFICATE but with an
// undecodable body must abort with an error.
func TestGeneratePKCS12BundleMalformedCertBlockWS3(t *testing.T) {
	caCertPEM, caKeyPEM := newTestCACov(t)
	clientReq := &CreateIPSecCertificateRequest{
		CommonName:      "p12-bad-chain-client",
		CertificateType: "client",
	}
	clientCertPEM, clientKeyPEM, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, clientReq, 7002)
	if err != nil {
		t.Fatalf("client cert gen: %v", err)
	}

	badCA := string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: []byte{0x01, 0x02, 0x03},
	}))

	if _, err := generatePKCS12Bundle(badCA, clientCertPEM, clientKeyPEM, "x", PKCS12Modern); err == nil {
		t.Error("expected error for malformed CERTIFICATE block in CA chain, got nil")
	}
}

// TestGeneratePKCS12BundleEmptyChainErrorWS3 hits the len(chain)==0 guard at
// ipsec_pki_crypto.go:438-440 when includeCA is true but the CA argument holds
// no CERTIFICATE blocks at all.
func TestGeneratePKCS12BundleEmptyChainErrorWS3(t *testing.T) {
	caCertPEM, caKeyPEM := newTestCACov(t)
	clientReq := &CreateIPSecCertificateRequest{
		CommonName:      "p12-empty-chain-client",
		CertificateType: "client",
	}
	clientCertPEM, clientKeyPEM, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, clientReq, 7003)
	if err != nil {
		t.Fatalf("client cert gen: %v", err)
	}

	// Only a non-cert block -> chain stays empty -> guard fires.
	onlyJunk := string(pem.EncodeToMemory(&pem.Block{
		Type:  "EC PARAMETERS",
		Bytes: []byte{0x06, 0x05, 0x2b, 0x81, 0x04, 0x00, 0x22},
	}))
	if _, err := generatePKCS12Bundle(onlyJunk, clientCertPEM, clientKeyPEM, "x", PKCS12Modern); err == nil {
		t.Error("expected error for CA chain with no certificate, got nil")
	}
}

// TestGenerateWebServerCertClampedToCAWS3 hits the clamp branch at
// web_pki_crypto.go:128-130 where a freshly-issued (1-year) server cert is
// shortened because the signing CA expires sooner. We build a short-lived CA
// in-test and sign with it directly so the leaf would otherwise outlive it.
func TestGenerateWebServerCertClampedToCAWS3(t *testing.T) {
	caCertPEM, caKeyPEM, caExpiry := newShortLivedWebCAWS3(t, 5*24*time.Hour)

	certPEM, keyPEM, leafExpiry, err := generateWebServerCert(caCertPEM, caKeyPEM, "ws3clamp.vpn", 555)
	if err != nil {
		t.Fatalf("generateWebServerCert: %v", err)
	}

	// Returned expiry must equal the CA expiry (clamped), not now+1y.
	if !leafExpiry.Equal(caExpiry) {
		t.Errorf("leaf expiry = %v, want clamped to CA expiry %v", leafExpiry, caExpiry)
	}

	leaf, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("parse leaf: %v", err)
	}
	if leaf.NotAfter.After(caExpiry) {
		t.Errorf("leaf NotAfter %v exceeds CA NotAfter %v", leaf.NotAfter, caExpiry)
	}
	// SANs follow the wildcard pattern documented in the source.
	wantSANs := map[string]bool{"*.ws3clamp.vpn": false, "ws3clamp.vpn": false}
	for _, n := range leaf.DNSNames {
		if _, ok := wantSANs[n]; ok {
			wantSANs[n] = true
		}
	}
	for san, seen := range wantSANs {
		if !seen {
			t.Errorf("missing expected SAN %q (got %v)", san, leaf.DNSNames)
		}
	}
	// Key parses back as an ECDSA key.
	k, err := parsePEMPrivateKey(keyPEM)
	if err != nil {
		t.Fatalf("parse leaf key: %v", err)
	}
	if _, ok := k.(*ecdsa.PrivateKey); !ok {
		t.Errorf("expected *ecdsa.PrivateKey leaf key, got %T", k)
	}
}

// newShortLivedWebCAWS3 builds an ECDSA P-384 self-signed CA whose NotAfter is
// now+ttl, mirroring generateWebCACertKeyPair but with a configurable lifetime
// so the leaf-clamp branch becomes reachable. Returns PEM cert, PEM key and the
// CA's NotAfter (truncated to whole seconds, matching x509 ASN.1 encoding).
func newShortLivedWebCAWS3(t *testing.T, ttl time.Duration) (certPEM, keyPEM string, notAfter time.Time) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatalf("gen CA key: %v", err)
	}
	serial, err := generateSerialNumber()
	if err != nil {
		t.Fatalf("gen serial: %v", err)
	}
	notAfter = time.Now().Add(ttl).UTC().Truncate(time.Second)
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   "Privycs Web CA (WS3 short)",
			Organization: []string{"Privycs"},
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("create CA cert: %v", err)
	}
	certPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	ecDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatalf("marshal CA key: %v", err)
	}
	keyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: ecDER}))
	// Re-parse to obtain the exact NotAfter the x509 encoder stored, so the
	// equality assertion in the caller is byte-faithful.
	parsed, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("reparse CA: %v", err)
	}
	return certPEM, keyPEM, parsed.NotAfter
}
