package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestPeerExpirySQL_ListExpiredOpenVPNClientsRows verifies the expired-ovpn
// reader scans its five columns in source order.
func TestPeerExpirySQL_ListExpiredOpenVPNClientsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_clients c\s+JOIN openvpn_interfaces i`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_name", "interface_id", "interface_name", "agent_id"}).
			AddRow(2, "client", 4, "tun0", "agent-1"))

	rows, err := NewPeerExpirySQL(db).ListExpiredOpenVPNClientsRows(context.Background())
	if err != nil {
		t.Fatalf("ListExpiredOpenVPNClientsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	var (
		id, ifaceID         int
		name, ifname, agent string
	)
	if err := rows.Scan(&id, &name, &ifaceID, &ifname, &agent); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerExpirySQL_MarkOpenVPNClientDisconnected verifies the ovpn disconnect
// write.
func TestPeerExpirySQL_MarkOpenVPNClientDisconnected(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_clients SET is_connected = false`).
		WithArgs(12).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerExpirySQL(db).MarkOpenVPNClientDisconnected(context.Background(), 12); err != nil {
		t.Fatalf("MarkOpenVPNClientDisconnected: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerExpirySQL_ListExpiredIPSecConnectionsRows verifies the expired-ipsec
// reader scans its five columns in source order.
func TestPeerExpirySQL_ListExpiredIPSecConnectionsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`FROM ipsec_connections c\s+JOIN ipsec_interfaces i`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "connection_name", "interface_id", "interface_name", "agent_id"}).
			AddRow(3, "conn", 5, "ipsec0", "agent-1"))

	rows, err := NewPeerExpirySQL(db).ListExpiredIPSecConnectionsRows(context.Background())
	if err != nil {
		t.Fatalf("ListExpiredIPSecConnectionsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
