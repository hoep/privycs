package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// Coverage tests for cmd/gateway/web_pki_crypto.go
//
// The pure-crypto functions are exercised with valid inputs and asserted by
// parsing the emitted PEM back with crypto/x509. The DB-backed functions are
// driven with go-sqlmock so no real database is required. All helper and test
// names are prefixed with "wpcov" to avoid collisions with existing
// cmd/gateway test helpers.
// ============================================================================

// wpcovParseCert decodes a PEM certificate block and parses it.
func wpcovParseCert(t *testing.T, certPEM string) *x509.Certificate {
	t.Helper()
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		t.Fatalf("expected a PEM block, decode returned nil")
	}
	if block.Type != "CERTIFICATE" {
		t.Fatalf("expected CERTIFICATE block, got %q", block.Type)
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("failed to parse certificate: %v", err)
	}
	return cert
}

// wpcovParseECKey decodes and parses an EC PRIVATE KEY PEM block.
func wpcovParseECKey(t *testing.T, keyPEM string) *ecdsa.PrivateKey {
	t.Helper()
	block, _ := pem.Decode([]byte(keyPEM))
	if block == nil {
		t.Fatalf("expected a PEM block, decode returned nil")
	}
	if block.Type != "EC PRIVATE KEY" {
		t.Fatalf("expected EC PRIVATE KEY block, got %q", block.Type)
	}
	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("failed to parse EC private key: %v", err)
	}
	return key
}

func TestWpcovGenerateWebCACertKeyPair(t *testing.T) {
	certPEM, keyPEM, expiresAt, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("generateWebCACertKeyPair returned error: %v", err)
	}

	cert := wpcovParseCert(t, certPEM)

	if cert.Subject.CommonName != "Privycs Web CA" {
		t.Errorf("CommonName = %q, want %q", cert.Subject.CommonName, "Privycs Web CA")
	}
	if len(cert.Subject.Organization) != 1 || cert.Subject.Organization[0] != "Privycs" {
		t.Errorf("Organization = %v, want [Privycs]", cert.Subject.Organization)
	}
	if !cert.IsCA {
		t.Error("expected IsCA = true")
	}
	if !cert.BasicConstraintsValid {
		t.Error("expected BasicConstraintsValid = true")
	}
	if cert.MaxPathLen != 1 {
		t.Errorf("MaxPathLen = %d, want 1", cert.MaxPathLen)
	}
	if cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		t.Error("expected KeyUsageCertSign to be set")
	}
	if cert.KeyUsage&x509.KeyUsageCRLSign == 0 {
		t.Error("expected KeyUsageCRLSign to be set")
	}

	// Self-signed: subject must equal issuer and signature must verify.
	if cert.Subject.String() != cert.Issuer.String() {
		t.Errorf("self-signed cert subject %q != issuer %q", cert.Subject, cert.Issuer)
	}
	if err := cert.CheckSignatureFrom(cert); err != nil {
		t.Errorf("self-signature did not verify: %v", err)
	}

	// Key must be ECDSA P-384.
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatalf("public key type = %T, want *ecdsa.PublicKey", cert.PublicKey)
	}
	if pub.Curve != elliptic.P384() {
		t.Errorf("CA curve = %v, want P-384", pub.Curve.Params().Name)
	}

	// Private key parses, is P-384, and matches the cert public key.
	key := wpcovParseECKey(t, keyPEM)
	if key.Curve != elliptic.P384() {
		t.Errorf("private key curve = %v, want P-384", key.Curve.Params().Name)
	}
	if key.PublicKey.X.Cmp(pub.X) != 0 || key.PublicKey.Y.Cmp(pub.Y) != 0 {
		t.Error("private key does not match certificate public key")
	}

	// Validity: ~10 years.
	wantNotAfter := cert.NotBefore.AddDate(10, 0, 0)
	if cert.NotAfter.Sub(wantNotAfter) > time.Minute || wantNotAfter.Sub(cert.NotAfter) > time.Minute {
		t.Errorf("NotAfter = %v, want ~%v (10 years after NotBefore)", cert.NotAfter, wantNotAfter)
	}
	// Returned expiresAt equals the template NotAfter; the cert truncates to
	// whole seconds, so compare with a sub-second tolerance.
	if d := expiresAt.Sub(cert.NotAfter); d < -time.Second || d > time.Second {
		t.Errorf("returned expiresAt %v not within 1s of cert NotAfter %v", expiresAt, cert.NotAfter)
	}

	// Serial numbers are random; two CAs must differ.
	certPEM2, _, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("second generateWebCACertKeyPair returned error: %v", err)
	}
	cert2 := wpcovParseCert(t, certPEM2)
	if cert.SerialNumber.Cmp(cert2.SerialNumber) == 0 {
		t.Error("expected distinct serial numbers across CA generations")
	}
}

func TestWpcovGenerateWebServerCert(t *testing.T) {
	caCertPEM, caKeyPEM, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("failed to generate CA: %v", err)
	}
	caCert := wpcovParseCert(t, caCertPEM)

	const serial int64 = 4242
	// Mixed-case + surrounding whitespace exercises the normalization branch.
	certPEM, keyPEM, expiresAt, err := generateWebServerCert(caCertPEM, caKeyPEM, "  ExAmple.VPN  ", serial)
	if err != nil {
		t.Fatalf("generateWebServerCert returned error: %v", err)
	}

	cert := wpcovParseCert(t, certPEM)

	if cert.Subject.CommonName != "*.example.vpn" {
		t.Errorf("CommonName = %q, want %q", cert.Subject.CommonName, "*.example.vpn")
	}
	wantSANs := []string{"*.example.vpn", "example.vpn"}
	if len(cert.DNSNames) != len(wantSANs) {
		t.Fatalf("DNSNames = %v, want %v", cert.DNSNames, wantSANs)
	}
	for i, want := range wantSANs {
		if cert.DNSNames[i] != want {
			t.Errorf("DNSNames[%d] = %q, want %q", i, cert.DNSNames[i], want)
		}
	}
	if cert.IsCA {
		t.Error("server cert must not be a CA")
	}
	if cert.SerialNumber.Int64() != serial {
		t.Errorf("SerialNumber = %d, want %d", cert.SerialNumber.Int64(), serial)
	}
	if cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		t.Error("expected KeyUsageDigitalSignature to be set")
	}
	if cert.KeyUsage&x509.KeyUsageKeyEncipherment == 0 {
		t.Error("expected KeyUsageKeyEncipherment to be set")
	}
	if len(cert.ExtKeyUsage) != 1 || cert.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth {
		t.Errorf("ExtKeyUsage = %v, want [ServerAuth]", cert.ExtKeyUsage)
	}

	// Server key is ECDSA P-256.
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatalf("public key type = %T, want *ecdsa.PublicKey", cert.PublicKey)
	}
	if pub.Curve != elliptic.P256() {
		t.Errorf("server curve = %v, want P-256", pub.Curve.Params().Name)
	}
	key := wpcovParseECKey(t, keyPEM)
	if key.Curve != elliptic.P256() {
		t.Errorf("server private key curve = %v, want P-256", key.Curve.Params().Name)
	}

	// Issuer must match the CA subject and the CA must verify the signature.
	if cert.Issuer.String() != caCert.Subject.String() {
		t.Errorf("issuer %q != CA subject %q", cert.Issuer, caCert.Subject)
	}
	if err := cert.CheckSignatureFrom(caCert); err != nil {
		t.Errorf("server cert signature did not verify against CA: %v", err)
	}

	// Validity ~1 year and clamped within the CA validity window.
	wantNotAfter := cert.NotBefore.AddDate(1, 0, 0)
	if cert.NotAfter.Sub(wantNotAfter) > time.Minute || wantNotAfter.Sub(cert.NotAfter) > time.Minute {
		t.Errorf("NotAfter = %v, want ~%v (1 year)", cert.NotAfter, wantNotAfter)
	}
	if cert.NotAfter.After(caCert.NotAfter) {
		t.Errorf("server NotAfter %v exceeds CA NotAfter %v", cert.NotAfter, caCert.NotAfter)
	}
	if d := expiresAt.Sub(cert.NotAfter); d < -time.Second || d > time.Second {
		t.Errorf("returned expiresAt %v not within 1s of cert NotAfter %v", expiresAt, cert.NotAfter)
	}
}

func TestWpcovGenerateWebServerCertClampsToCAExpiry(t *testing.T) {
	// Build a CA whose validity is far in the past so that a fresh 1-year
	// server cert would normally outlive it; the code must clamp NotAfter to
	// the CA's NotAfter.
	caKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatalf("failed to generate CA key: %v", err)
	}
	caNotAfter := time.Now().Add(48 * time.Hour) // expires well within 1 year
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Privycs Web CA Clamp", Organization: []string{"Privycs"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              caNotAfter,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("failed to create short-lived CA: %v", err)
	}
	caCertPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}))
	caDERKey, err := x509.MarshalECPrivateKey(caKey)
	if err != nil {
		t.Fatalf("failed to marshal CA key: %v", err)
	}
	caKeyPEM := string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: caDERKey}))

	parsedCA := wpcovParseCert(t, caCertPEM)

	certPEM, _, expiresAt, err := generateWebServerCert(caCertPEM, caKeyPEM, "clamp.vpn", 7)
	if err != nil {
		t.Fatalf("generateWebServerCert returned error: %v", err)
	}
	cert := wpcovParseCert(t, certPEM)
	// The server cert NotAfter must be clamped to the CA's NotAfter (the
	// parsed CA value is already truncated to whole seconds).
	if !cert.NotAfter.Equal(parsedCA.NotAfter) {
		t.Errorf("server NotAfter = %v, want clamped to CA NotAfter %v", cert.NotAfter, parsedCA.NotAfter)
	}
	if d := expiresAt.Sub(parsedCA.NotAfter); d < -time.Second || d > time.Second {
		t.Errorf("returned expiresAt %v not within 1s of CA NotAfter %v", expiresAt, parsedCA.NotAfter)
	}
}

func TestWpcovGenerateWebServerCertErrors(t *testing.T) {
	// Establish a valid CA pair for the "one side bad" cases.
	caCertPEM, caKeyPEM, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("failed to generate CA: %v", err)
	}

	t.Run("bad CA cert PEM", func(t *testing.T) {
		_, _, _, err := generateWebServerCert("not a pem", caKeyPEM, "x.vpn", 1)
		if err == nil {
			t.Fatal("expected error for invalid CA cert PEM")
		}
		if !strings.Contains(err.Error(), "failed to parse CA cert") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("bad CA key PEM", func(t *testing.T) {
		_, _, _, err := generateWebServerCert(caCertPEM, "not a pem", "x.vpn", 1)
		if err == nil {
			t.Fatal("expected error for invalid CA key PEM")
		}
		if !strings.Contains(err.Error(), "failed to parse CA key") {
			t.Errorf("unexpected error message: %v", err)
		}
	})
}

func TestWpcovCertFingerprint(t *testing.T) {
	certPEM, _, _, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("failed to generate CA: %v", err)
	}

	fp := certFingerprint(certPEM)
	// SHA-256 -> 32 bytes -> 32 hex pairs joined by 31 colons -> length 95.
	if len(fp) != 95 {
		t.Errorf("fingerprint length = %d, want 95 (%q)", len(fp), fp)
	}
	parts := strings.Split(fp, ":")
	if len(parts) != 32 {
		t.Fatalf("fingerprint has %d byte groups, want 32", len(parts))
	}
	for _, p := range parts {
		if len(p) != 2 {
			t.Errorf("byte group %q is not two hex chars", p)
		}
		if p != strings.ToUpper(p) {
			t.Errorf("byte group %q is not upper-case hex", p)
		}
	}

	// Determinism: same input -> same fingerprint.
	if certFingerprint(certPEM) != fp {
		t.Error("fingerprint is not deterministic for the same input")
	}

	// Invalid PEM -> empty string.
	if got := certFingerprint("garbage not pem"); got != "" {
		t.Errorf("certFingerprint(invalid) = %q, want empty string", got)
	}
	if got := certFingerprint(""); got != "" {
		t.Errorf("certFingerprint(empty) = %q, want empty string", got)
	}
}

// ----------------------------------------------------------------------------
// DB-backed functions via go-sqlmock
// ----------------------------------------------------------------------------

func wpcovNewMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

const wpcovGetWebCAQuery = `
			SELECT id, common_name, ca_cert_pem, ca_key_pem, key_type,
			       serial_counter, created_at, expires_at, fingerprint_sha256
			FROM web_pki_ca ORDER BY id DESC LIMIT 1
		`

func TestWpcovGetWebCANoRows(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	mock.ExpectQuery(wpcovGetWebCAQuery).WillReturnError(sql.ErrNoRows)

	ca, err := GetWebCA(context.Background(), db)
	if err != nil {
		t.Fatalf("GetWebCA returned error: %v", err)
	}
	if ca != nil {
		t.Errorf("expected nil CA when no rows, got %+v", ca)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetWebCAFound(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows([]string{
		"id", "common_name", "ca_cert_pem", "ca_key_pem", "key_type",
		"serial_counter", "created_at", "expires_at", "fingerprint_sha256",
	}).AddRow(7, "Privycs Web CA", "CERTPEM", "KEYPEM", "ecdsa", int64(3), now, now.AddDate(10, 0, 0), "AB:CD")
	mock.ExpectQuery(wpcovGetWebCAQuery).WillReturnRows(rows)

	ca, err := GetWebCA(context.Background(), db)
	if err != nil {
		t.Fatalf("GetWebCA returned error: %v", err)
	}
	if ca == nil {
		t.Fatal("expected a CA, got nil")
	}
	if ca.ID != 7 || ca.CommonName != "Privycs Web CA" || ca.KeyType != "ecdsa" {
		t.Errorf("unexpected CA scan: %+v", ca)
	}
	if ca.SerialCounter != 3 || ca.FingerprintSHA256 != "AB:CD" {
		t.Errorf("unexpected CA fields: %+v", ca)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetWebCAQueryError(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	mock.ExpectQuery(wpcovGetWebCAQuery).WillReturnError(sql.ErrConnDone)

	ca, err := GetWebCA(context.Background(), db)
	if err == nil {
		t.Fatal("expected an error from GetWebCA")
	}
	if ca != nil {
		t.Errorf("expected nil CA on error, got %+v", ca)
	}
	if !strings.Contains(err.Error(), "failed to query web CA") {
		t.Errorf("unexpected error message: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetOrCreateWebCAExisting(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows([]string{
		"id", "common_name", "ca_cert_pem", "ca_key_pem", "key_type",
		"serial_counter", "created_at", "expires_at", "fingerprint_sha256",
	}).AddRow(11, "Privycs Web CA", "C", "K", "ecdsa", int64(5), now, now, "FF")
	mock.ExpectQuery(wpcovGetWebCAQuery).WillReturnRows(rows)

	ca, err := GetOrCreateWebCA(context.Background(), db)
	if err != nil {
		t.Fatalf("GetOrCreateWebCA returned error: %v", err)
	}
	if ca == nil || ca.ID != 11 {
		t.Fatalf("expected existing CA ID 11, got %+v", ca)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetOrCreateWebCACreatesNew(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	// First lookup: no CA exists.
	mock.ExpectQuery(wpcovGetWebCAQuery).WillReturnError(sql.ErrNoRows)
	// Then insert returns a new id. Args are generated (cert/key/fingerprint),
	// so accept any arguments.
	mock.ExpectQuery(`
			INSERT INTO web_pki_ca (common_name, ca_cert_pem, ca_key_pem, key_type, serial_counter, expires_at, fingerprint_sha256)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`).WithArgs(
		sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
		sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
	).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	ca, err := GetOrCreateWebCA(context.Background(), db)
	if err != nil {
		t.Fatalf("GetOrCreateWebCA returned error: %v", err)
	}
	if ca == nil || ca.ID != 99 {
		t.Fatalf("expected new CA ID 99, got %+v", ca)
	}
	if ca.CommonName != "Privycs Web CA" || ca.KeyType != "ecdsa" || ca.SerialCounter != 1 {
		t.Errorf("unexpected new CA fields: %+v", ca)
	}
	// The freshly generated CA cert must be a parseable, self-signed CA.
	cert := wpcovParseCert(t, ca.CACertPEM)
	if !cert.IsCA {
		t.Error("generated CA cert is not marked as CA")
	}
	if ca.FingerprintSHA256 != certFingerprint(ca.CACertPEM) {
		t.Error("stored fingerprint does not match cert fingerprint")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetOrCreateWebCAInsertError(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	mock.ExpectQuery(wpcovGetWebCAQuery).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`
			INSERT INTO web_pki_ca (common_name, ca_cert_pem, ca_key_pem, key_type, serial_counter, expires_at, fingerprint_sha256)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`).WillReturnError(sql.ErrConnDone)

	ca, err := GetOrCreateWebCA(context.Background(), db)
	if err == nil {
		t.Fatal("expected an error when insert fails")
	}
	if ca != nil {
		t.Errorf("expected nil CA on insert error, got %+v", ca)
	}
	if !strings.Contains(err.Error(), "failed to store Web CA") {
		t.Errorf("unexpected error message: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

const wpcovGetCertBySuffixQuery = `
			SELECT id, ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, created_at, expires_at
			FROM web_pki_certificates WHERE domain_suffix = $1
		`

func wpcovTestCA(t *testing.T) *WebCA {
	t.Helper()
	certPEM, keyPEM, expiresAt, err := generateWebCACertKeyPair()
	if err != nil {
		t.Fatalf("failed to build test CA: %v", err)
	}
	return &WebCA{
		ID:         3,
		CommonName: "Privycs Web CA",
		CACertPEM:  certPEM,
		CAKeyPEM:   keyPEM,
		KeyType:    "ecdsa",
		ExpiresAt:  expiresAt,
	}
}

func TestWpcovGetOrCreateWebCertExistingValid(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	ca := wpcovTestCA(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "ca_id", "domain_suffix", "cert_pem", "key_pem", "is_wildcard", "created_at", "expires_at",
	}).AddRow(42, ca.ID, "example.vpn", "CERT", "KEY", true, now, now.AddDate(1, 0, 0))
	mock.ExpectQuery(wpcovGetCertBySuffixQuery).WithArgs("example.vpn").WillReturnRows(rows)

	cert, err := GetOrCreateWebCertForSuffix(context.Background(), db, ca, "  EXAMPLE.vpn ")
	if err != nil {
		t.Fatalf("GetOrCreateWebCertForSuffix returned error: %v", err)
	}
	if cert == nil || cert.ID != 42 || cert.DomainSuffix != "example.vpn" {
		t.Fatalf("expected reused cert ID 42, got %+v", cert)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetOrCreateWebCertExpiringRegenerates(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	ca := wpcovTestCA(t)
	now := time.Now()
	// Existing cert expires in 10 days (< 30 day threshold) -> regenerate.
	rows := sqlmock.NewRows([]string{
		"id", "ca_id", "domain_suffix", "cert_pem", "key_pem", "is_wildcard", "created_at", "expires_at",
	}).AddRow(8, ca.ID, "soon.vpn", "OLDCERT", "OLDKEY", true, now, now.Add(10*24*time.Hour))
	mock.ExpectQuery(wpcovGetCertBySuffixQuery).WithArgs("soon.vpn").WillReturnRows(rows)
	mock.ExpectExec(`DELETE FROM web_pki_certificates WHERE id = $1`).
		WithArgs(8).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`
			UPDATE web_pki_ca SET serial_counter = serial_counter + 1
			WHERE id = $1 RETURNING serial_counter
		`).WithArgs(ca.ID).WillReturnRows(sqlmock.NewRows([]string{"serial_counter"}).AddRow(int64(15)))
	mock.ExpectQuery(`
			INSERT INTO web_pki_certificates (ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`).WithArgs(ca.ID, "soon.vpn", sqlmock.AnyArg(), sqlmock.AnyArg(), true, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(77))

	cert, err := GetOrCreateWebCertForSuffix(context.Background(), db, ca, "soon.vpn")
	if err != nil {
		t.Fatalf("GetOrCreateWebCertForSuffix returned error: %v", err)
	}
	if cert == nil || cert.ID != 77 || !cert.IsWildcard {
		t.Fatalf("expected freshly generated cert ID 77, got %+v", cert)
	}
	// Regenerated cert must be a real wildcard server cert for the suffix.
	parsed := wpcovParseCert(t, cert.CertPEM)
	if parsed.Subject.CommonName != "*.soon.vpn" {
		t.Errorf("regenerated CN = %q, want *.soon.vpn", parsed.Subject.CommonName)
	}
	if parsed.SerialNumber.Int64() != 15 {
		t.Errorf("regenerated serial = %d, want 15", parsed.SerialNumber.Int64())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetOrCreateWebCertNewSuffix(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	ca := wpcovTestCA(t)
	// No existing cert.
	mock.ExpectQuery(wpcovGetCertBySuffixQuery).WithArgs("fresh.vpn").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`
			UPDATE web_pki_ca SET serial_counter = serial_counter + 1
			WHERE id = $1 RETURNING serial_counter
		`).WithArgs(ca.ID).WillReturnRows(sqlmock.NewRows([]string{"serial_counter"}).AddRow(int64(2)))
	mock.ExpectQuery(`
			INSERT INTO web_pki_certificates (ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`).WithArgs(ca.ID, "fresh.vpn", sqlmock.AnyArg(), sqlmock.AnyArg(), true, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))

	cert, err := GetOrCreateWebCertForSuffix(context.Background(), db, ca, "fresh.vpn")
	if err != nil {
		t.Fatalf("GetOrCreateWebCertForSuffix returned error: %v", err)
	}
	if cert == nil || cert.ID != 5 || cert.CAID != ca.ID {
		t.Fatalf("expected new cert ID 5, got %+v", cert)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetOrCreateWebCertLookupError(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	ca := wpcovTestCA(t)
	mock.ExpectQuery(wpcovGetCertBySuffixQuery).WithArgs("bad.vpn").WillReturnError(sql.ErrConnDone)

	cert, err := GetOrCreateWebCertForSuffix(context.Background(), db, ca, "bad.vpn")
	if err == nil {
		t.Fatal("expected an error from the lookup query")
	}
	if cert != nil {
		t.Errorf("expected nil cert on lookup error, got %+v", cert)
	}
	if !strings.Contains(err.Error(), "failed to query web cert") {
		t.Errorf("unexpected error message: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetOrCreateWebCertSerialError(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	ca := wpcovTestCA(t)
	mock.ExpectQuery(wpcovGetCertBySuffixQuery).WithArgs("serr.vpn").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`
			UPDATE web_pki_ca SET serial_counter = serial_counter + 1
			WHERE id = $1 RETURNING serial_counter
		`).WithArgs(ca.ID).WillReturnError(sql.ErrConnDone)

	cert, err := GetOrCreateWebCertForSuffix(context.Background(), db, ca, "serr.vpn")
	if err == nil {
		t.Fatal("expected an error when serial increment fails")
	}
	if cert != nil {
		t.Errorf("expected nil cert on serial error, got %+v", cert)
	}
	if !strings.Contains(err.Error(), "failed to increment serial") {
		t.Errorf("unexpected error message: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetOrCreateWebCertInsertError(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	ca := wpcovTestCA(t)
	mock.ExpectQuery(wpcovGetCertBySuffixQuery).WithArgs("ierr.vpn").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`
			UPDATE web_pki_ca SET serial_counter = serial_counter + 1
			WHERE id = $1 RETURNING serial_counter
		`).WithArgs(ca.ID).WillReturnRows(sqlmock.NewRows([]string{"serial_counter"}).AddRow(int64(1)))
	mock.ExpectQuery(`
			INSERT INTO web_pki_certificates (ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`).WillReturnError(sql.ErrConnDone)

	cert, err := GetOrCreateWebCertForSuffix(context.Background(), db, ca, "ierr.vpn")
	if err == nil {
		t.Fatal("expected an error when insert fails")
	}
	if cert != nil {
		t.Errorf("expected nil cert on insert error, got %+v", cert)
	}
	if !strings.Contains(err.Error(), "failed to store cert") {
		t.Errorf("unexpected error message: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

const wpcovListCertsQuery = `
			SELECT id, ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, created_at, expires_at
			FROM web_pki_certificates ORDER BY domain_suffix
		`

func TestWpcovGetAllWebCertificates(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "ca_id", "domain_suffix", "cert_pem", "key_pem", "is_wildcard", "created_at", "expires_at",
	}).
		AddRow(1, 3, "a.vpn", "C1", "K1", true, now, now.AddDate(1, 0, 0)).
		AddRow(2, 3, "b.vpn", "C2", "K2", false, now, now.AddDate(1, 0, 0))
	mock.ExpectQuery(wpcovListCertsQuery).WillReturnRows(rows)

	certs, err := GetAllWebCertificates(context.Background(), db)
	if err != nil {
		t.Fatalf("GetAllWebCertificates returned error: %v", err)
	}
	if len(certs) != 2 {
		t.Fatalf("expected 2 certs, got %d", len(certs))
	}
	if certs[0].DomainSuffix != "a.vpn" || certs[1].DomainSuffix != "b.vpn" {
		t.Errorf("unexpected suffixes: %q, %q", certs[0].DomainSuffix, certs[1].DomainSuffix)
	}
	if !certs[0].IsWildcard || certs[1].IsWildcard {
		t.Errorf("unexpected wildcard flags: %v, %v", certs[0].IsWildcard, certs[1].IsWildcard)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetAllWebCertificatesQueryError(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	mock.ExpectQuery(wpcovListCertsQuery).WillReturnError(sql.ErrConnDone)

	certs, err := GetAllWebCertificates(context.Background(), db)
	if err == nil {
		t.Fatal("expected an error from the list query")
	}
	if certs != nil {
		t.Errorf("expected nil certs on query error, got %+v", certs)
	}
	if !strings.Contains(err.Error(), "failed to query web certs") {
		t.Errorf("unexpected error message: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWpcovGetAllWebCertificatesScanError(t *testing.T) {
	db, mock := wpcovNewMockDB(t)
	// is_wildcard expects a bool; feeding a non-coercible string forces a
	// scan error inside the row loop.
	rows := sqlmock.NewRows([]string{
		"id", "ca_id", "domain_suffix", "cert_pem", "key_pem", "is_wildcard", "created_at", "expires_at",
	}).AddRow(1, 3, "a.vpn", "C1", "K1", "not-a-bool", time.Now(), time.Now())
	mock.ExpectQuery(wpcovListCertsQuery).WillReturnRows(rows)

	certs, err := GetAllWebCertificates(context.Background(), db)
	if err == nil {
		t.Fatal("expected a scan error")
	}
	if certs != nil {
		t.Errorf("expected nil certs on scan error, got %+v", certs)
	}
	if !strings.Contains(err.Error(), "failed to scan web cert") {
		t.Errorf("unexpected error message: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
