package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// withCertbotDirs points the certbot directories at a temp tree with one
// renewed lineage (with certificate) and one live/ leftover without a
// renewal file.
func withCertbotDirs(t *testing.T, renewed string, leftover string, notAfter time.Time) {
	t.Helper()
	root := t.TempDir()
	renewal := filepath.Join(root, "renewal")
	live := filepath.Join(root, "live")
	for _, d := range []string{renewal, filepath.Join(live, renewed), filepath.Join(live, leftover)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(renewal, renewed+".conf"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(42),
		Subject:      pkix.Name{CommonName: renewed},
		DNSNames:     []string{renewed},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(filepath.Join(live, renewed, "cert.pem"), pemBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	prevR, prevL := certbotRenewalDir, certbotLiveDir
	certbotRenewalDir, certbotLiveDir = renewal, live
	t.Cleanup(func() { certbotRenewalDir, certbotLiveDir = prevR, prevL })
}

func TestListCertbotLineages_OnlyRenewed(t *testing.T) {
	withCertbotDirs(t, "ike.example.test", "old-leftover", time.Now().Add(24*time.Hour))
	got, err := listCertbotLineages()
	if err != nil || len(got) != 1 || got[0] != "ike.example.test" {
		t.Fatalf("got %v, %v; want only the renewed lineage", got, err)
	}
}

// A renewed lineage without configuration is recorded with its real expiry;
// rows of lineages that are gone are pruned.
func TestRecordLineageCertificates(t *testing.T) {
	expiry := time.Now().Add(5 * 24 * time.Hour).Truncate(time.Second)
	withCertbotDirs(t, "ike.example.test", "old-leftover", expiry)
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectExec(`INSERT INTO ssl_certificates`).
		WithArgs(nil, "ike.example.test", true, sqlmock.AnyArg(), sqlmock.AnyArg(), "42",
			false, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), "ike.example.test").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`DELETE FROM ssl_certificates\s+WHERE configuration_id IS NULL`).
		WillReturnResult(sqlmock.NewResult(0, 5))

	recordLineageCertificates(context.Background(), db, &SSLCertificateHelper{}, map[string]bool{})
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// A lineage the configuration pass already recorded is not recorded twice.
func TestRecordLineageCertificates_SkipsCovered(t *testing.T) {
	withCertbotDirs(t, "privycs.example.test", "x", time.Now().Add(time.Hour))
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectExec(`DELETE FROM ssl_certificates`).WillReturnResult(sqlmock.NewResult(0, 0))
	recordLineageCertificates(context.Background(), db, &SSLCertificateHelper{}, map[string]bool{"privycs.example.test": true})
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
