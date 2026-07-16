package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ocmbCert mints a self-signed certificate with the given validity window and
// returns its PEM plus the fingerprint/dates the backfill must derive.
func ocmbCert(t *testing.T, notBefore, notAfter time.Time) (string, openvpnCertMetadata) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(42),
		Subject:      pkix.Name{CommonName: "Alice-Android-Shielded"},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("CreateCertificate: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	meta, ok := parseOpenVPNCertMetadata(string(pemBytes))
	if !ok {
		t.Fatal("could not derive metadata from the certificate just minted")
	}
	return string(pemBytes), meta
}

// The metadata is a property OF the certificate, so a clone that copied the
// certificate verbatim must derive byte-identical metadata to its source. This is
// what makes the backfill exact rather than a guess.
func TestOcmbDerivedMetadataMatchesTheSourceOfACopiedCertificate(t *testing.T) {
	nb := time.Date(2026, 4, 19, 7, 18, 10, 0, time.UTC)
	na := time.Date(2027, 4, 19, 7, 18, 10, 0, time.UTC)
	certPEM, sourceMeta := ocmbCert(t, nb, na)

	// The clone stores the very same PEM.
	cloneMeta, ok := parseOpenVPNCertMetadata(certPEM)
	if !ok {
		t.Fatal("clone PEM did not parse")
	}
	if cloneMeta.fingerprint != sourceMeta.fingerprint {
		t.Fatalf("fingerprint drifted: clone=%s source=%s", cloneMeta.fingerprint, sourceMeta.fingerprint)
	}
	if !cloneMeta.issuedAt.Equal(nb) || !cloneMeta.expiresAt.Equal(na) {
		t.Fatalf("dates wrong: issued=%v expires=%v, want %v / %v", cloneMeta.issuedAt, cloneMeta.expiresAt, nb, na)
	}
	if len(cloneMeta.fingerprint) != 64 {
		t.Errorf("fingerprint must be lowercase hex SHA-256 (64 chars), got %d: %s", len(cloneMeta.fingerprint), cloneMeta.fingerprint)
	}
}

// A row with a certificate but no metadata is repaired with values taken from that
// certificate; the UPDATE keeps its NULL guard so a concurrent writer cannot lose.
func TestOcmbBackfillRepairsRowsFromTheirOwnCertificate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	certPEM, meta := ocmbCert(t, time.Date(2026, 4, 19, 7, 18, 10, 0, time.UTC),
		time.Date(2027, 4, 19, 7, 18, 10, 0, time.UTC))

	mock.ExpectQuery(`SELECT id, certificate_pem\s+FROM openvpn_clients`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "certificate_pem"}).AddRow(104, certPEM))
	mock.ExpectExec(`UPDATE openvpn_clients`).
		WithArgs(meta.fingerprint, meta.issuedAt, meta.expiresAt, 104).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ensureOpenVPNClientCertMetadataBackfill(db)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("backfill did not repair the row from its own certificate: %v", err)
	}
}

// An unparsable certificate is a different defect. It must be left alone rather
// than papered over with invented metadata -- and it must not abort the run.
func TestOcmbBackfillSkipsUnparsableCertificateAndContinues(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	goodPEM, goodMeta := ocmbCert(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))

	mock.ExpectQuery(`SELECT id, certificate_pem\s+FROM openvpn_clients`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "certificate_pem"}).
			AddRow(1, "-----BEGIN CERTIFICATE-----\nnot base64 at all\n-----END CERTIFICATE-----\n").
			AddRow(2, goodPEM))
	// Only the parsable row is updated -- exactly one Exec.
	mock.ExpectExec(`UPDATE openvpn_clients`).
		WithArgs(goodMeta.fingerprint, goodMeta.issuedAt, goodMeta.expiresAt, 2).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ensureOpenVPNClientCertMetadataBackfill(db)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected the bad row skipped and the good one repaired: %v", err)
	}
}

// Nothing to repair must touch nothing: the backfill runs on every boot.
func TestOcmbBackfillIsANoOpWhenNothingIsMissing(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT id, certificate_pem\s+FROM openvpn_clients`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "certificate_pem"}))

	ensureOpenVPNClientCertMetadataBackfill(db)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a clean database must produce no UPDATE: %v", err)
	}
}
