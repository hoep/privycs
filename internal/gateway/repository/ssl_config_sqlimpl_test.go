package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSSLConfigSQL_GetSSLConfigByDomainRow verifies the by-domain read.
func TestSSLConfigSQL_GetSSLConfigByDomainRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ssl_configurations\s+WHERE domain = \$1 AND is_active = true`).
		WithArgs("example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "domain"}).AddRow(1, "example.com"))

	rows := NewSSLConfigSQL(db).GetSSLConfigByDomainRow(context.Background(), "example.com")
	var id int
	var domain string
	if err := rows.Scan(&id, &domain); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if domain != "example.com" {
		t.Errorf("got %q", domain)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSSLConfigSQL_GetDefaultSSLConfigRow verifies the most-recent read
// projects apiToken/accountId from the JSON column.
func TestSSLConfigSQL_GetDefaultSSLConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	// apiToken/accountId are no longer projected out of the JSON in SQL: the
	// value is ciphertext now and SQL cannot read into it. The query returns
	// the stored credentials whole and the caller decodes them, so this row has
	// 8 columns rather than 9.
	mock.ExpectQuery(`COALESCE\(dns_credentials_encrypted, dns_credentials::text, ''\).*ORDER BY updated_at DESC\s+LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"domain", "email", "dns_provider", "credentials", "auto_renewal", "wildcard", "certificate_type", "key_size"}).
			AddRow("example.com", "a@b.c", "cloudflare", `{"apiToken":"tok"}`, true, false, "letsencrypt", 2048))

	rows := NewSSLConfigSQL(db).GetDefaultSSLConfigRow(context.Background())
	var domain, email, provider, credentials, certType string
	var autoRenew, wildcard bool
	var keySize int
	if err := rows.Scan(&domain, &email, &provider, &credentials, &autoRenew, &wildcard, &certType, &keySize); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if credentials != `{"apiToken":"tok"}` {
		t.Errorf("credentials = %q", credentials)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSSLConfigSQL_UpsertSSLConfigRow verifies the 8-param upsert returns the
// id.
func TestSSLConfigSQL_UpsertSSLConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO ssl_configurations.*ON CONFLICT \(domain\) DO UPDATE`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))

	args := []interface{}{"example.com", "a@b.c", "letsencrypt", "cloudflare", `{"apiToken":"x"}`, true, false, 2048}
	var id int
	if err := NewSSLConfigSQL(db).UpsertSSLConfigRow(context.Background(), args...).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 5 {
		t.Errorf("got %d, want 5", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSSLConfigSQL_GetCloudflareCredentialsByDomainRow verifies the
// active-Cloudflare-domain credential lookup binds the domain.
func TestSSLConfigSQL_GetCloudflareCredentialsByDomainRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT COALESCE\(dns_credentials_encrypted, dns_credentials::text, ''\), email FROM ssl_configurations.+dns_provider = 'cloudflare'`).
		WithArgs("example.com").
		WillReturnRows(sqlmock.NewRows([]string{"credentials", "email"}).AddRow([]byte(`{}`), "a@b.c"))

	var cred []byte
	var email string
	if err := NewSSLConfigSQL(db).GetCloudflareCredentialsByDomainRow(context.Background(), "example.com").Scan(&cred, &email); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if email != "a@b.c" {
		t.Errorf("email = %q", email)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
