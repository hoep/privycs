package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestGeoGraphSQL_ListAgentPublicIPsRows verifies the shared agent-IP lookup
// (no COALESCE -- nullable columns) hands rows back for scanning.
func TestGeoGraphSQL_ListAgentPublicIPsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id, public_ipv4, public_fqdn FROM agent_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "public_ipv4", "public_fqdn"}).
			AddRow("agentA", "203.0.113.10", nil))

	rows, err := NewGeoGraphSQL(db).ListAgentPublicIPsRows(context.Background())
	if err != nil {
		t.Fatalf("ListAgentPublicIPsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestGeoGraphSQL_ListPeersGeoGraphRows verifies the WireGuard geo-graph query.
func TestGeoGraphSQL_ListPeersGeoGraphRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_interfaces i.+LEFT JOIN wireguard_peers p`).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(1))

	rows, err := NewGeoGraphSQL(db).ListPeersGeoGraphRows(context.Background())
	if err != nil {
		t.Fatalf("ListPeersGeoGraphRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestGeoGraphSQL_ListOpenVPNGeoGraphRows verifies the OpenVPN geo-graph query
// filters active interfaces.
func TestGeoGraphSQL_ListOpenVPNGeoGraphRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_interfaces i.+LEFT JOIN openvpn_clients c.+WHERE i.status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(1))

	rows, err := NewGeoGraphSQL(db).ListOpenVPNGeoGraphRows(context.Background())
	if err != nil {
		t.Fatalf("ListOpenVPNGeoGraphRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestGeoGraphSQL_ListIPSecGeoGraphRows verifies the IPSec geo-graph query
// filters active interfaces.
func TestGeoGraphSQL_ListIPSecGeoGraphRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ipsec_interfaces i.+LEFT JOIN ipsec_connections c.+WHERE i.status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(1))

	rows, err := NewGeoGraphSQL(db).ListIPSecGeoGraphRows(context.Background())
	if err != nil {
		t.Fatalf("ListIPSecGeoGraphRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
