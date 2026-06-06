package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestServiceDiscoverySQL_GetSystemAgentDNSIPv4Row verifies the gateway-IP
// fallback read filters non-empty dns_ipv4_primary.
func TestServiceDiscoverySQL_GetSystemAgentDNSIPv4Row(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT dns_ipv4_primary FROM agent_configurations\s+WHERE dns_ipv4_primary IS NOT NULL AND dns_ipv4_primary != ''\s+ORDER BY agent_id ASC LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary"}).AddRow("10.0.0.8"))

	var ip string
	if err := NewServiceDiscoverySQL(db).GetSystemAgentDNSIPv4Row(context.Background()).Scan(&ip); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ip != "10.0.0.8" {
		t.Errorf("got %q, want 10.0.0.8", ip)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
