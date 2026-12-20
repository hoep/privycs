package main

// Tests for web_access_nginx.go -- the testable (non-shell-out) parts:
//   - readCertExpiry: parses a PEM cert's NotAfter, with a 90-day default
//     fallback for missing/corrupt files.
//   - loadCloudflareCredentials: walks the domain hierarchy querying the
//     ssl_configurations table for a usable Cloudflare API token.
//
// generateNginxWebAccessConfig / removeNginxWebAccessConfig /
// generateWildcardCertWithGateway all shell out via `sudo` to certbot and
// nginx, so they are intentionally not unit-tested here.

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeTestCert writes a self-signed cert with the given NotAfter to a
// temp file and returns its path.
func writeTestCert(t *testing.T, notAfter time.Time) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test.example.com"},
		NotBefore:    notAfter.Add(-24 * time.Hour),
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "cert.pem")
	f, err := os.Create(path)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()
	require.NoError(t, pem.Encode(f, &pem.Block{Type: "CERTIFICATE", Bytes: der}))
	return path
}

// ---------------------------------------------------------------------------
// readCertExpiry
// ---------------------------------------------------------------------------

func TestReadCertExpiry_ValidCert(t *testing.T) {
	want := time.Now().Add(60 * 24 * time.Hour).Truncate(time.Second)
	path := writeTestCert(t, want)

	got, err := readCertExpiry(path)
	require.NoError(t, err)
	// x509 stores seconds precision; compare within a small window.
	assert.WithinDuration(t, want, got, time.Minute)
}

// CONTRACT PIN: an unreadable or missing file is an ERROR. It used to return
// "now + 90 days", and that invented date was stored and shown as the
// certificate's expiry (production showed June 2026 for certificates valid
// until March 2027).
func TestReadCertExpiry_MissingFileErrors(t *testing.T) {
	_, err := readCertExpiry(filepath.Join(t.TempDir(), "nope.pem"))
	assert.Error(t, err)
}

func TestReadCertExpiry_GarbagePEMErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.pem")
	require.NoError(t, os.WriteFile(path, []byte("not a pem at all"), 0600))
	_, err := readCertExpiry(path)
	assert.Error(t, err)
}

// ---------------------------------------------------------------------------
// loadCloudflareCredentials
// ---------------------------------------------------------------------------

// sslCredExprRe matches the credentials expression every ssl_configurations
// projection now uses. It is a regexp fragment, so the parentheses and the
// quotes are escaped. Shared by the SSL, web-access and IPSec provisioner tests
// -- a single place to change if the expression ever moves again.
const sslCredExprRe = `COALESCE\(dns_credentials_encrypted, dns_credentials::text, ''\)`

const sslCredQueryRe = `SELECT ` + sslCredExprRe + `, email FROM ssl_configurations`

// CONTRACT PIN: the domain hierarchy is walked outwards. For
// "vpn.privycs.com" the exact domain is tried first; when it has no row
// the parent "privycs.com" is consulted and its token is used.
func TestLoadCloudflareCredentials_WalksUpHierarchy(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	// Exact domain: no row.
	mock.ExpectQuery(sslCredQueryRe).
		WithArgs("vpn.privycs.com").
		WillReturnError(sql.ErrNoRows)
	// Parent domain: valid Cloudflare creds.
	mock.ExpectQuery(sslCredQueryRe).
		WithArgs("privycs.com").
		WillReturnRows(sqlmock.NewRows([]string{"credentials", "email"}).
			AddRow([]byte(`{"apiToken":"cf-token-123"}`), "ops@privycs.com"))

	token, email, err := loadCloudflareCredentials(db, "vpn.privycs.com")
	require.NoError(t, err)
	assert.Equal(t, "cf-token-123", token)
	assert.Equal(t, "ops@privycs.com", email)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// CONTRACT PIN: when no candidate domain yields a usable token an explicit
// "configure SSL first" error is returned (never empty creds + nil error).
func TestLoadCloudflareCredentials_NoneFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(sslCredQueryRe).
		WithArgs("privycs.com").
		WillReturnError(sql.ErrNoRows)

	_, _, err := loadCloudflareCredentials(db, "privycs.com")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no Cloudflare credentials found")
}

// A row whose JSON has an empty apiToken is treated as "not usable" and
// the walk continues / ultimately errors.
func TestLoadCloudflareCredentials_EmptyTokenIgnored(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(sslCredQueryRe).
		WithArgs("privycs.com").
		WillReturnRows(sqlmock.NewRows([]string{"credentials", "email"}).
			AddRow([]byte(`{"apiToken":""}`), "ops@privycs.com"))

	_, _, err := loadCloudflareCredentials(db, "privycs.com")
	require.Error(t, err, "empty token must not be accepted")
}
