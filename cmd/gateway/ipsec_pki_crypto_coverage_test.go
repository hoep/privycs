package main

import (
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	gopkcs12 "software.sslmate.com/src/go-pkcs12"
)

// strPtrPKICov returns a pointer to s, used to populate optional request fields.
func strPtrPKICov(s string) *string { return &s }

// TestGenerateIPSecCACertKeyPairRSACov verifies the RSA path of CA generation:
// the produced PEM parses back, is a CA with the right subject and key usage,
// and the key is a 4096-bit RSA key by default.
func TestGenerateIPSecCACertKeyPairRSACov(t *testing.T) {
	req := &CreateIPSecCARequest{
		CommonName:         "Privycs Test CA",
		Organization:       strPtrPKICov("Privycs"),
		OrganizationalUnit: strPtrPKICov("Security"),
		Country:            strPtrPKICov("AT"),
		State:              strPtrPKICov("Tyrol"),
		Locality:           strPtrPKICov("Innsbruck"),
		KeyType:            "rsa",
		// KeySize left 0 on purpose -> code defaults to 4096
		ValidityDays:          0, // defaults to 3650
		CRLDistributionPoints: []string{"http://crl.example.test/ca.crl"},
	}

	certPEM, keyPEM, err := generateIPSecCACertKeyPair(req)
	if err != nil {
		t.Fatalf("generateIPSecCACertKeyPair returned error: %v", err)
	}

	cert, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("CA cert PEM did not parse: %v", err)
	}

	if !cert.IsCA {
		t.Errorf("expected IsCA=true")
	}
	if !cert.BasicConstraintsValid {
		t.Errorf("expected BasicConstraintsValid=true")
	}
	if cert.MaxPathLen != 1 {
		t.Errorf("expected MaxPathLen=1, got %d", cert.MaxPathLen)
	}
	if cert.Subject.CommonName != "Privycs Test CA" {
		t.Errorf("unexpected CommonName: %q", cert.Subject.CommonName)
	}
	if len(cert.Subject.Organization) != 1 || cert.Subject.Organization[0] != "Privycs" {
		t.Errorf("unexpected Organization: %v", cert.Subject.Organization)
	}
	if len(cert.Subject.OrganizationalUnit) != 1 || cert.Subject.OrganizationalUnit[0] != "Security" {
		t.Errorf("unexpected OrganizationalUnit: %v", cert.Subject.OrganizationalUnit)
	}
	if len(cert.Subject.Country) != 1 || cert.Subject.Country[0] != "AT" {
		t.Errorf("unexpected Country: %v", cert.Subject.Country)
	}
	if len(cert.Subject.Province) != 1 || cert.Subject.Province[0] != "Tyrol" {
		t.Errorf("unexpected Province: %v", cert.Subject.Province)
	}
	if len(cert.Subject.Locality) != 1 || cert.Subject.Locality[0] != "Innsbruck" {
		t.Errorf("unexpected Locality: %v", cert.Subject.Locality)
	}
	wantUsage := x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature
	if cert.KeyUsage != wantUsage {
		t.Errorf("unexpected KeyUsage: got %d want %d", cert.KeyUsage, wantUsage)
	}
	if len(cert.CRLDistributionPoints) != 1 || cert.CRLDistributionPoints[0] != "http://crl.example.test/ca.crl" {
		t.Errorf("unexpected CRLDistributionPoints: %v", cert.CRLDistributionPoints)
	}

	// Default validity ~3650 days; allow generous slack.
	wantExpiry := time.Now().AddDate(0, 0, 3650)
	if cert.NotAfter.Before(wantExpiry.AddDate(0, 0, -2)) || cert.NotAfter.After(wantExpiry.AddDate(0, 0, 2)) {
		t.Errorf("NotAfter not ~3650 days out: %v", cert.NotAfter)
	}

	rsaPub, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		t.Fatalf("expected RSA public key, got %T", cert.PublicKey)
	}
	if rsaPub.N.BitLen() != 4096 {
		t.Errorf("expected 4096-bit RSA key, got %d", rsaPub.N.BitLen())
	}

	key, err := parsePEMPrivateKey(keyPEM)
	if err != nil {
		t.Fatalf("CA key PEM did not parse: %v", err)
	}
	if _, ok := key.(*rsa.PrivateKey); !ok {
		t.Errorf("expected *rsa.PrivateKey, got %T", key)
	}
}

// TestGenerateIPSecCACertKeyPairECDSACov verifies the ECDSA path produces a
// P-384 key and an EC PRIVATE KEY PEM block.
func TestGenerateIPSecCACertKeyPairECDSACov(t *testing.T) {
	req := &CreateIPSecCARequest{
		CommonName:   "Privycs EC CA",
		KeyType:      "ecdsa",
		ValidityDays: 30,
	}

	certPEM, keyPEM, err := generateIPSecCACertKeyPair(req)
	if err != nil {
		t.Fatalf("generateIPSecCACertKeyPair (ecdsa) error: %v", err)
	}

	cert, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("EC CA cert PEM did not parse: %v", err)
	}
	ecPub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatalf("expected ECDSA public key, got %T", cert.PublicKey)
	}
	if ecPub.Curve.Params().BitSize != 384 {
		t.Errorf("expected P-384 curve, got %d", ecPub.Curve.Params().BitSize)
	}

	key, err := parsePEMPrivateKey(keyPEM)
	if err != nil {
		t.Fatalf("EC CA key PEM did not parse: %v", err)
	}
	if _, ok := key.(*ecdsa.PrivateKey); !ok {
		t.Errorf("expected *ecdsa.PrivateKey, got %T", key)
	}

	// PEM block type should be EC PRIVATE KEY for ECDSA.
	block, _ := pem.Decode([]byte(keyPEM))
	if block == nil || block.Type != "EC PRIVATE KEY" {
		t.Errorf("expected EC PRIVATE KEY block, got %+v", block)
	}
}

// TestGenerateIPSecCACertKeyPairSmallKeySizeDefaultsCov verifies that a key
// size below 2048 is clamped to the 4096-bit default.
func TestGenerateIPSecCACertKeyPairSmallKeySizeDefaultsCov(t *testing.T) {
	req := &CreateIPSecCARequest{
		CommonName: "Privycs Small Key CA",
		KeyType:    "rsa",
		KeySize:    512, // below 2048 -> clamped to 4096
	}
	certPEM, _, err := generateIPSecCACertKeyPair(req)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	cert, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("cert parse: %v", err)
	}
	rsaPub := cert.PublicKey.(*rsa.PublicKey)
	if rsaPub.N.BitLen() != 4096 {
		t.Errorf("expected clamp to 4096-bit, got %d", rsaPub.N.BitLen())
	}
}

// newTestCACov is a helper that produces a fresh RSA CA for cert-signing tests.
func newTestCACov(t *testing.T) (caCertPEM, caKeyPEM string) {
	t.Helper()
	req := &CreateIPSecCARequest{
		CommonName:   "Privycs Signing CA",
		Organization: strPtrPKICov("PrivycsOrg"),
		KeyType:      "rsa",
		KeySize:      2048, // smallest allowed without clamping, faster
		ValidityDays: 3650,
	}
	c, k, err := generateIPSecCACertKeyPair(req)
	if err != nil {
		t.Fatalf("newTestCACov failed: %v", err)
	}
	return c, k
}

// TestGenerateIPSecCertKeyPairServerCov verifies a server certificate signed by
// the CA: correct EKU (ServerAuth), key usage, SAN handling, org inheritance.
func TestGenerateIPSecCertKeyPairServerCov(t *testing.T) {
	caCertPEM, caKeyPEM := newTestCACov(t)
	caCert, _ := parsePEMCertificate(caCertPEM)

	req := &CreateIPSecCertificateRequest{
		CommonName:      "vpn.example.test",
		CertificateType: "server",
		ValidityDays:    365,
		SubjectAltNames: []string{
			"dns:vpn.example.test",
			"ip:203.0.113.10",
			"email:admin@example.test",
			"plain.example.test",
			"   ", // whitespace-only -> skipped
		},
		CRLDistributionPoints: []string{"http://crl.example.test/leaf.crl"},
	}

	certPEM, keyPEM, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, req, 42)
	if err != nil {
		t.Fatalf("generateIPSecCertKeyPair (server) error: %v", err)
	}

	cert, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("server cert PEM did not parse: %v", err)
	}

	if cert.IsCA {
		t.Errorf("server cert must not be a CA")
	}
	if cert.Subject.CommonName != "vpn.example.test" {
		t.Errorf("unexpected CN: %q", cert.Subject.CommonName)
	}
	if cert.SerialNumber.Cmp(big.NewInt(42)) != 0 {
		t.Errorf("unexpected serial: %v", cert.SerialNumber)
	}
	// Org inherited from CA.
	if len(cert.Subject.Organization) != 1 || cert.Subject.Organization[0] != "PrivycsOrg" {
		t.Errorf("expected inherited Organization PrivycsOrg, got %v", cert.Subject.Organization)
	}
	wantUsage := x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
	if cert.KeyUsage != wantUsage {
		t.Errorf("unexpected KeyUsage: %d", cert.KeyUsage)
	}
	hasServerAuth := false
	for _, eku := range cert.ExtKeyUsage {
		if eku == x509.ExtKeyUsageServerAuth {
			hasServerAuth = true
		}
	}
	if !hasServerAuth {
		t.Errorf("expected ExtKeyUsageServerAuth, got %v", cert.ExtKeyUsage)
	}

	// SAN parsing: dns + plain -> DNSNames; ip -> IPAddresses; email -> EmailAddresses.
	if len(cert.DNSNames) != 2 {
		t.Errorf("expected 2 DNS SANs, got %v", cert.DNSNames)
	}
	if len(cert.IPAddresses) != 1 || cert.IPAddresses[0].String() != "203.0.113.10" {
		t.Errorf("expected IP SAN 203.0.113.10, got %v", cert.IPAddresses)
	}
	if len(cert.EmailAddresses) != 1 || cert.EmailAddresses[0] != "admin@example.test" {
		t.Errorf("expected email SAN, got %v", cert.EmailAddresses)
	}
	// Request CDP overrides CA CDP.
	if len(cert.CRLDistributionPoints) != 1 || cert.CRLDistributionPoints[0] != "http://crl.example.test/leaf.crl" {
		t.Errorf("unexpected CDP: %v", cert.CRLDistributionPoints)
	}

	// Cert must verify against the CA.
	roots := x509.NewCertPool()
	roots.AddCert(caCert)
	if _, verr := cert.Verify(x509.VerifyOptions{
		Roots:     roots,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSName:   "vpn.example.test",
	}); verr != nil {
		t.Errorf("server cert failed to verify against CA: %v", verr)
	}

	if _, err := parsePEMPrivateKey(keyPEM); err != nil {
		t.Errorf("server key PEM did not parse: %v", err)
	}
}

// TestGenerateIPSecCertKeyPairClientCov verifies the client EKU path.
func TestGenerateIPSecCertKeyPairClientCov(t *testing.T) {
	caCertPEM, caKeyPEM := newTestCACov(t)

	req := &CreateIPSecCertificateRequest{
		CommonName:      "client-01",
		CertificateType: "CLIENT", // exercises ToLower
		ValidityDays:    90,
	}

	certPEM, _, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, req, 7)
	if err != nil {
		t.Fatalf("generateIPSecCertKeyPair (client) error: %v", err)
	}
	cert, err := parsePEMCertificate(certPEM)
	if err != nil {
		t.Fatalf("client cert PEM did not parse: %v", err)
	}
	hasClientAuth := false
	for _, eku := range cert.ExtKeyUsage {
		if eku == x509.ExtKeyUsageClientAuth {
			hasClientAuth = true
		}
	}
	if !hasClientAuth {
		t.Errorf("expected ExtKeyUsageClientAuth, got %v", cert.ExtKeyUsage)
	}
}

// TestGenerateIPSecCertKeyPairDefaultTypeCov verifies the default branch
// (unspecified type) grants both server and client auth EKUs.
func TestGenerateIPSecCertKeyPairDefaultTypeCov(t *testing.T) {
	caCertPEM, caKeyPEM := newTestCACov(t)

	req := &CreateIPSecCertificateRequest{
		CommonName:      "dual-use",
		CertificateType: "gateway", // not server/client -> default branch
	}

	certPEM, _, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, req, 8)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	cert, _ := parsePEMCertificate(certPEM)
	var server, client bool
	for _, eku := range cert.ExtKeyUsage {
		switch eku {
		case x509.ExtKeyUsageServerAuth:
			server = true
		case x509.ExtKeyUsageClientAuth:
			client = true
		}
	}
	if !server || !client {
		t.Errorf("expected both server and client EKU, got %v", cert.ExtKeyUsage)
	}
	// Default validity 365 days when ValidityDays<=0.
	wantExpiry := time.Now().AddDate(0, 0, 365)
	if cert.NotAfter.Before(wantExpiry.AddDate(0, 0, -2)) || cert.NotAfter.After(wantExpiry.AddDate(0, 0, 2)) {
		t.Errorf("expected ~365 day validity, got %v", cert.NotAfter)
	}
}

// TestGenerateIPSecCertKeyPairValidityClampedToCACov verifies that a leaf cert
// cannot outlive its CA.
func TestGenerateIPSecCertKeyPairValidityClampedToCACov(t *testing.T) {
	// Short-lived CA.
	caReq := &CreateIPSecCARequest{
		CommonName:   "Short CA",
		KeyType:      "rsa",
		KeySize:      2048,
		ValidityDays: 10,
	}
	caCertPEM, caKeyPEM, err := generateIPSecCACertKeyPair(caReq)
	if err != nil {
		t.Fatalf("CA gen: %v", err)
	}
	caCert, _ := parsePEMCertificate(caCertPEM)

	req := &CreateIPSecCertificateRequest{
		CommonName:      "long-lived-leaf",
		CertificateType: "server",
		ValidityDays:    3650, // far beyond CA
	}
	certPEM, _, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, req, 9)
	if err != nil {
		t.Fatalf("cert gen: %v", err)
	}
	cert, _ := parsePEMCertificate(certPEM)
	if cert.NotAfter.After(caCert.NotAfter) {
		t.Errorf("leaf NotAfter %v must not exceed CA NotAfter %v", cert.NotAfter, caCert.NotAfter)
	}
}

// TestGenerateIPSecCertKeyPairECDSAMatchesCACov verifies that when the CA uses
// ECDSA, the issued leaf key is ECDSA too.
func TestGenerateIPSecCertKeyPairECDSAMatchesCACov(t *testing.T) {
	caReq := &CreateIPSecCARequest{
		CommonName:   "EC Signing CA",
		KeyType:      "ec",
		ValidityDays: 3650,
	}
	caCertPEM, caKeyPEM, err := generateIPSecCACertKeyPair(caReq)
	if err != nil {
		t.Fatalf("EC CA gen: %v", err)
	}
	req := &CreateIPSecCertificateRequest{
		CommonName:      "ec-leaf",
		CertificateType: "client",
	}
	_, keyPEM, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, req, 11)
	if err != nil {
		t.Fatalf("EC leaf gen: %v", err)
	}
	key, err := parsePEMPrivateKey(keyPEM)
	if err != nil {
		t.Fatalf("key parse: %v", err)
	}
	if _, ok := key.(*ecdsa.PrivateKey); !ok {
		t.Errorf("expected ECDSA leaf key, got %T", key)
	}
}

// TestGenerateIPSecCertKeyPairBadCAInputsCov covers the two CA-parse error paths.
func TestGenerateIPSecCertKeyPairBadCAInputsCov(t *testing.T) {
	_, validKeyPEM := newTestCACov(t)
	req := &CreateIPSecCertificateRequest{CommonName: "x", CertificateType: "server"}

	if _, _, err := generateIPSecCertKeyPair("not a pem", validKeyPEM, req, 1); err == nil {
		t.Errorf("expected error for invalid CA certificate PEM")
	}

	validCertPEM, _ := newTestCACov(t)
	if _, _, err := generateIPSecCertKeyPair(validCertPEM, "not a pem", req, 1); err == nil {
		t.Errorf("expected error for invalid CA key PEM")
	}
}

// TestParsePEMCertificateErrorsCov covers all error branches of parsePEMCertificate.
func TestParsePEMCertificateErrorsCov(t *testing.T) {
	if _, err := parsePEMCertificate("garbage no pem"); err == nil {
		t.Errorf("expected error for non-PEM input")
	}

	wrongType := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: []byte{1, 2, 3}}))
	if _, err := parsePEMCertificate(wrongType); err == nil {
		t.Errorf("expected error for wrong PEM type")
	}

	badBody := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{1, 2, 3}}))
	if _, err := parsePEMCertificate(badBody); err == nil {
		t.Errorf("expected error for undecodable certificate body")
	}
}

// TestParsePEMPrivateKeyVariantsCov covers RSA (PKCS1), EC, PKCS8, and error branches.
func TestParsePEMPrivateKeyVariantsCov(t *testing.T) {
	// RSA PKCS1 path via CA generation.
	_, rsaKeyPEM := newTestCACov(t)
	if k, err := parsePEMPrivateKey(rsaKeyPEM); err != nil {
		t.Errorf("RSA key parse failed: %v", err)
	} else if _, ok := k.(*rsa.PrivateKey); !ok {
		t.Errorf("expected *rsa.PrivateKey, got %T", k)
	}

	// EC path.
	ecReq := &CreateIPSecCARequest{CommonName: "ec", KeyType: "ecdsa"}
	_, ecKeyPEM, err := generateIPSecCACertKeyPair(ecReq)
	if err != nil {
		t.Fatalf("ec gen: %v", err)
	}
	if k, err := parsePEMPrivateKey(ecKeyPEM); err != nil {
		t.Errorf("EC key parse failed: %v", err)
	} else if _, ok := k.(*ecdsa.PrivateKey); !ok {
		t.Errorf("expected *ecdsa.PrivateKey, got %T", k)
	}

	// PKCS8 path: marshal the RSA key into PKCS8 and parse.
	rsaKey := parseRSAKeyHelperCov(t, rsaKeyPEM)
	pkcs8Bytes, err := x509.MarshalPKCS8PrivateKey(rsaKey)
	if err != nil {
		t.Fatalf("marshal pkcs8: %v", err)
	}
	pkcs8PEM := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8Bytes}))
	if k, err := parsePEMPrivateKey(pkcs8PEM); err != nil {
		t.Errorf("PKCS8 key parse failed: %v", err)
	} else if _, ok := k.(*rsa.PrivateKey); !ok {
		t.Errorf("expected *rsa.PrivateKey from PKCS8, got %T", k)
	}

	// Error: non-PEM.
	if _, err := parsePEMPrivateKey("not a pem"); err == nil {
		t.Errorf("expected error for non-PEM private key input")
	}

	// Error: unsupported block type.
	unsupported := string(pem.EncodeToMemory(&pem.Block{Type: "DSA PRIVATE KEY", Bytes: []byte{1, 2, 3}}))
	if _, err := parsePEMPrivateKey(unsupported); err == nil {
		t.Errorf("expected error for unsupported key type")
	}
}

// parseRSAKeyHelperCov extracts the *rsa.PrivateKey from a PEM produced by the code.
func parseRSAKeyHelperCov(t *testing.T, keyPEM string) *rsa.PrivateKey {
	t.Helper()
	k, err := parsePEMPrivateKey(keyPEM)
	if err != nil {
		t.Fatalf("parseRSAKeyHelperCov: %v", err)
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		t.Fatalf("parseRSAKeyHelperCov: not RSA: %T", k)
	}
	return rk
}

// TestGenerateSerialNumberCov verifies serial numbers are positive and within
// the 128-bit limit, and that two calls differ.
func TestGenerateSerialNumberCov(t *testing.T) {
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	s1, err := generateSerialNumber()
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	s2, err := generateSerialNumber()
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if s1.Sign() < 0 || s2.Sign() < 0 {
		t.Errorf("serial numbers must be non-negative")
	}
	if s1.Cmp(limit) >= 0 || s2.Cmp(limit) >= 0 {
		t.Errorf("serial numbers must be below 2^128")
	}
	if s1.Cmp(s2) == 0 {
		t.Errorf("two random serials should differ")
	}
}

// TestEncodePrivateKeyToPEMCov covers RSA, ECDSA, and unsupported-type branches.
func TestEncodePrivateKeyToPEMCov(t *testing.T) {
	rsaKey := parseRSAKeyHelperCov(t, func() string {
		_, k := newTestCACov(t)
		return k
	}())
	rsaPEM, err := encodePrivateKeyToPEM(rsaKey)
	if err != nil {
		t.Fatalf("RSA encode error: %v", err)
	}
	if !strings.Contains(rsaPEM, "RSA PRIVATE KEY") {
		t.Errorf("expected RSA PRIVATE KEY block, got: %q", rsaPEM)
	}

	ecReq := &CreateIPSecCARequest{CommonName: "ec", KeyType: "ecdsa"}
	_, ecKeyPEM, err := generateIPSecCACertKeyPair(ecReq)
	if err != nil {
		t.Fatalf("ec gen: %v", err)
	}
	ecKeyIface, _ := parsePEMPrivateKey(ecKeyPEM)
	ecKey := ecKeyIface.(*ecdsa.PrivateKey)
	ecPEM, err := encodePrivateKeyToPEM(ecKey)
	if err != nil {
		t.Fatalf("EC encode error: %v", err)
	}
	if !strings.Contains(ecPEM, "EC PRIVATE KEY") {
		t.Errorf("expected EC PRIVATE KEY block, got: %q", ecPEM)
	}

	if _, err := encodePrivateKeyToPEM("not a key"); err == nil {
		t.Errorf("expected error for unsupported key type")
	}
}

// buildClientBundleCov produces a CA + client cert/key triple for PKCS12 tests.
func buildClientBundleCov(t *testing.T) (caCertPEM, clientCertPEM, clientKeyPEM string) {
	t.Helper()
	caCertPEM, caKeyPEM := newTestCACov(t)
	req := &CreateIPSecCertificateRequest{
		CommonName:      "p12-client",
		CertificateType: "client",
	}
	clientCertPEM, clientKeyPEM, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, req, 100)
	if err != nil {
		t.Fatalf("client cert gen: %v", err)
	}
	return caCertPEM, clientCertPEM, clientKeyPEM
}

// TestGeneratePKCS12BundleModernCov verifies a Modern-encoded bundle decodes
// back to the same client cert and includes the CA chain.
func TestGeneratePKCS12BundleModernCov(t *testing.T) {
	caCertPEM, clientCertPEM, clientKeyPEM := buildClientBundleCov(t)
	const pw = "testpass123"

	pfx, err := generatePKCS12Bundle(caCertPEM, clientCertPEM, clientKeyPEM, pw, PKCS12Modern)
	if err != nil {
		t.Fatalf("generatePKCS12Bundle error: %v", err)
	}
	if len(pfx) == 0 {
		t.Fatalf("empty PKCS12 bundle")
	}

	priv, leaf, caCerts, err := gopkcs12.DecodeChain(pfx, pw)
	if err != nil {
		t.Fatalf("DecodeChain error: %v", err)
	}
	if priv == nil {
		t.Errorf("expected a private key in bundle")
	}
	if leaf == nil || leaf.Subject.CommonName != "p12-client" {
		t.Errorf("unexpected leaf cert in bundle: %+v", leaf)
	}
	if len(caCerts) != 1 {
		t.Errorf("expected 1 CA cert in chain, got %d", len(caCerts))
	}
}

// TestGeneratePKCS12BundleLegacyDESCov verifies the LegacyDES encoder path.
func TestGeneratePKCS12BundleLegacyDESCov(t *testing.T) {
	caCertPEM, clientCertPEM, clientKeyPEM := buildClientBundleCov(t)
	const pw = "legacypass"

	pfx, err := generatePKCS12Bundle(caCertPEM, clientCertPEM, clientKeyPEM, pw, PKCS12LegacyDES)
	if err != nil {
		t.Fatalf("LegacyDES bundle error: %v", err)
	}
	if _, _, _, err := gopkcs12.DecodeChain(pfx, pw); err != nil {
		t.Fatalf("LegacyDES DecodeChain error: %v", err)
	}
}

// TestGeneratePKCS12BundleWithOptionsNoCACov verifies includeCA=false produces a
// bundle with an empty CA chain.
func TestGeneratePKCS12BundleWithOptionsNoCACov(t *testing.T) {
	caCertPEM, clientCertPEM, clientKeyPEM := buildClientBundleCov(t)
	const pw = "nocapass"

	pfx, err := generatePKCS12BundleWithOptions(caCertPEM, clientCertPEM, clientKeyPEM, pw, PKCS12Modern, false)
	if err != nil {
		t.Fatalf("no-CA bundle error: %v", err)
	}
	_, leaf, caCerts, err := gopkcs12.DecodeChain(pfx, pw)
	if err != nil {
		t.Fatalf("DecodeChain error: %v", err)
	}
	if leaf == nil {
		t.Errorf("expected leaf cert present")
	}
	if len(caCerts) != 0 {
		t.Errorf("expected no CA certs when includeCA=false, got %d", len(caCerts))
	}
}

// TestGeneratePKCS12BundleErrorPathsCov covers the parse-error branches.
func TestGeneratePKCS12BundleErrorPathsCov(t *testing.T) {
	caCertPEM, clientCertPEM, clientKeyPEM := buildClientBundleCov(t)

	if _, err := generatePKCS12Bundle(caCertPEM, "bad cert", clientKeyPEM, "pw", PKCS12Modern); err == nil {
		t.Errorf("expected error for bad client certificate")
	}
	if _, err := generatePKCS12Bundle(caCertPEM, clientCertPEM, "bad key", "pw", PKCS12Modern); err == nil {
		t.Errorf("expected error for bad client key")
	}
	// includeCA=true but CA PEM has no certificate -> error.
	if _, err := generatePKCS12BundleWithOptions("no certs here", clientCertPEM, clientKeyPEM, "pw", PKCS12Modern, true); err == nil {
		t.Errorf("expected error for empty CA chain when includeCA=true")
	}
}
