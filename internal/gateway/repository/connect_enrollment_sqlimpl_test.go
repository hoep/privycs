package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestConnectEnrollmentSQL_GetInterfaceForEnrollmentRow verifies the
// enrollment interface lookup.
func TestConnectEnrollmentSQL_GetInterfaceForEnrollmentRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE id = \$1`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "address", "listen_port", "public_key"}).
			AddRow("agent-1", "wg0", "10.100.110.1/24", 51820, "PUB"))

	var agentID, name, addr, pub string
	var port int
	err = NewConnectEnrollmentSQL(db).GetInterfaceForEnrollmentRow(context.Background(), 3).
		Scan(&agentID, &name, &addr, &port, &pub)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if port != 51820 {
		t.Errorf("got port %d", port)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestConnectEnrollmentSQL_InsertEnrollmentPeerRow verifies the 9-param peer
// insert returns the new id (encrypted key blobs pass through opaquely).
func TestConnectEnrollmentSQL_InsertEnrollmentPeerRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO wireguard_peers`).
		WithArgs(3, "PUB", "connect-host", "PSK_ENC", "10.100.110.5/32", 25, "vpn_exit", "PRIV_ENC", "aes-256-gcm").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(55))

	var id int
	err = NewConnectEnrollmentSQL(db).InsertEnrollmentPeerRow(context.Background(),
		3, "PUB", "connect-host", "PSK_ENC", "10.100.110.5/32", 25, "vpn_exit", "PRIV_ENC", "aes-256-gcm").Scan(&id)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 55 {
		t.Errorf("got %d, want 55", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestConnectEnrollmentSQL_GetAgentDNSRow verifies the client-config DNS read.
func TestConnectEnrollmentSQL_GetAgentDNSRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`dns_ipv4_primary.*FROM agent_configurations WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"primary", "secondary"}).AddRow("10.0.0.8", "10.0.0.9"))

	var p, s string
	if err := NewConnectEnrollmentSQL(db).GetAgentDNSRow(context.Background(), "agent-1").Scan(&p, &s); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if p != "10.0.0.8" {
		t.Errorf("got %q", p)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
