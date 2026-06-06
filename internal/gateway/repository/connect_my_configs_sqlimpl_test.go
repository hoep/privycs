package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestConnectMyConfigsSQL_ListWireGuardConfigsByUserRows verifies the per-user
// WireGuard branch binds the user id and hands the rows back for scanning.
func TestConnectMyConfigsSQL_ListWireGuardConfigsByUserRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_peers wp.+JOIN wireguard_interfaces wi.+WHERE wp.user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "interface_name", "agent_id", "ip", "last_handshake", "obfuscation_enabled"}).
			AddRow(7, "peerA", "wg0", "agentA", "10.0.0.2", "", true))

	rows, err := NewConnectMyConfigsSQL(db).ListWireGuardConfigsByUserRows(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("ListWireGuardConfigsByUserRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		t.Fatal("expected one row")
	}
	var (
		id                                          int
		name, ifaceName, agentID, ip, lastHandshake string
		obf                                         bool
	)
	if err := rows.Scan(&id, &name, &ifaceName, &agentID, &ip, &lastHandshake, &obf); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 || name != "peerA" || !obf {
		t.Errorf("unexpected row: id=%d name=%q obf=%v", id, name, obf)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestConnectMyConfigsSQL_ListOpenVPNConfigsByUserRows verifies the OpenVPN
// branch binds the user id and filters revoked certs.
func TestConnectMyConfigsSQL_ListOpenVPNConfigsByUserRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_clients oc.+JOIN openvpn_interfaces oi.+WHERE oc.user_id = \$1.+certificate_revoked = false`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_name", "interface_name", "agent_id", "ip"}).
			AddRow(3, "clientA", "tun0", "agentA", "10.8.0.2"))

	rows, err := NewConnectMyConfigsSQL(db).ListOpenVPNConfigsByUserRows(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("ListOpenVPNConfigsByUserRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestConnectMyConfigsSQL_ListIPSecConfigsByUserRows verifies the IPSec branch
// binds the user id.
func TestConnectMyConfigsSQL_ListIPSecConfigsByUserRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ipsec_connections ic.+JOIN ipsec_interfaces ii.+WHERE ic.user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "connection_name", "interface_name", "agent_id", "virtual_ip"}).
			AddRow(5, "connA", "ipsec0", "agentA", "10.100.126.2"))

	rows, err := NewConnectMyConfigsSQL(db).ListIPSecConfigsByUserRows(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("ListIPSecConfigsByUserRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
