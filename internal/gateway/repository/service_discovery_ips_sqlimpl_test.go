package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestServiceDiscoverySQL_GetSystemAgentPublicIPsRow verifies the public-IPs
// read returns both COALESCEd columns.
func TestServiceDiscoverySQL_GetSystemAgentPublicIPsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(public_ipv4, ''\), COALESCE\(public_ipv6, ''\)\s+FROM agent_configurations\s+WHERE public_ipv4 IS NOT NULL AND public_ipv4 != ''\s+ORDER BY agent_id ASC LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"public_ipv4", "public_ipv6"}).
			AddRow("203.0.113.5", "2001:db8::1"))

	var v4, v6 string
	if err := NewServiceDiscoverySQL(db).GetSystemAgentPublicIPsRow(context.Background()).Scan(&v4, &v6); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if v4 != "203.0.113.5" || v6 != "2001:db8::1" {
		t.Errorf("got v4=%q v6=%q", v4, v6)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
