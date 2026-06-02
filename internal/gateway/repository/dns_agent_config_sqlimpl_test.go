package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDNSAgentConfigSQL_GetAgentDNSModeAndServersRow verifies the mode+servers
// read.
func TestDNSAgentConfigSQL_GetAgentDNSModeAndServersRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT dns_server_mode, dns_ipv4_primary, dns_ipv4_secondary`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"mode", "p", "s"}).AddRow("privycs", "10.0.0.8", "10.0.0.9"))

	var mode, p, s string
	if err := NewDNSAgentConfigSQL(db).GetAgentDNSModeAndServersRow(context.Background(), "agent-1").Scan(&mode, &p, &s); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if mode != "privycs" {
		t.Errorf("got %q", mode)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDNSAgentConfigSQL_SetAgentDNSMode verifies the 4-param mode write.
func TestDNSAgentConfigSQL_SetAgentDNSMode(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE agent_configurations\s+SET dns_server_mode = \$1`).
		WithArgs("privycs", "10.0.0.8", "", "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewDNSAgentConfigSQL(db).SetAgentDNSMode(context.Background(), "privycs", "10.0.0.8", "", "agent-1")
	if err != nil {
		t.Fatalf("SetAgentDNSMode: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDNSAgentConfigSQL_GetActiveInterfaceAddressRow verifies the self-DNS
// fallback lookup.
func TestDNSAgentConfigSQL_GetActiveInterfaceAddressRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT address FROM wireguard_interfaces\s+WHERE agent_id = \$1 AND status = 'active'`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"address"}).AddRow("10.100.10.150/24"))

	var addr string
	if err := NewDNSAgentConfigSQL(db).GetActiveInterfaceAddressRow(context.Background(), "agent-1").Scan(&addr); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if addr != "10.100.10.150/24" {
		t.Errorf("got %q", addr)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
