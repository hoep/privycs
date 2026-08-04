package repository

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSSLConfigSQL_GetSSLDNSConfigByDomainRow verifies the 3-column DNS config
// read binds the domain and filters is_active.
func TestSSLConfigSQL_GetSSLDNSConfigByDomainRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT email, dns_provider, COALESCE\(dns_credentials_encrypted, dns_credentials::text, ''\)\s+FROM ssl_configurations\s+WHERE domain = \$1 AND is_active = true`).
		WithArgs("a.example").
		WillReturnRows(sqlmock.NewRows([]string{"email", "dns_provider", "credentials"}).
			AddRow("a@b.c", "cloudflare", []byte(`{"apiToken":"x"}`)))

	var email, provider string
	var creds json.RawMessage
	err = NewSSLConfigSQL(db).GetSSLDNSConfigByDomainRow(context.Background(), "a.example").
		Scan(&email, &provider, &creds)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if email != "a@b.c" || provider != "cloudflare" {
		t.Errorf("got email=%q provider=%q", email, provider)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
