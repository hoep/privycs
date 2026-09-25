package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSSLHealthSQL_ListActiveCertsRows verifies the active-cert sweep reads the
// certificate's real expiry.
//
// It used to pin "SELECT domain, updated_at ... AND certificate_path IS NOT NULL",
// which is what the query was: the config row's last-modified timestamp, scanned by
// the caller as the certificate's expiry date. Measured on a live installation,
// updated_at was 2026-08-04 against an actual expiry of 2026-11-02 -- the monitor read
// a valid certificate as 52 days lapsed. The certificate_path condition is subsumed by
// the join: a row in ssl_certificates exists only because a certificate was read from
// disk.
func TestSSLHealthSQL_ListActiveCertsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT c.domain, cert.expires_at\s+FROM ssl_configurations c\s+JOIN ssl_certificates cert ON cert.domain = c.domain\s+WHERE c.is_active = true\s+AND cert.expires_at IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"domain", "expires_at"}).
			AddRow("a.example", time.Unix(1_700_000_000, 0)))

	rows, err := NewSSLHealthSQL(db).ListActiveCertsRows(context.Background())
	if err != nil {
		t.Fatalf("ListActiveCertsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
