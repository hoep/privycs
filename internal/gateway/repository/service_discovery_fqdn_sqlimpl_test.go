package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestServiceDiscoverySQL_GetSystemAgentPublicFQDNRow verifies the public-FQDN
// fallback read filters non-empty values.
func TestServiceDiscoverySQL_GetSystemAgentPublicFQDNRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT public_fqdn FROM agent_configurations\s+WHERE public_fqdn IS NOT NULL AND public_fqdn != ''\s+ORDER BY agent_id ASC LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"public_fqdn"}).AddRow("zerotrust.example.com"))

	var fqdn string
	if err := NewServiceDiscoverySQL(db).GetSystemAgentPublicFQDNRow(context.Background()).Scan(&fqdn); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if fqdn != "zerotrust.example.com" {
		t.Errorf("got %q", fqdn)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
