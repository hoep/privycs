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

// TestPeerExpirySQL_ListExpiredIPSecConnectionsRows verifies that only
// connected clients whose access ran out are listed.
func TestPeerExpirySQL_ListExpiredIPSecConnectionsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT c\.id, .*FROM ipsec_connections c\s+WHERE .*c\.expires_at < NOW\(\).*o\.is_active = false.*c\.is_connected = true`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))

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

// TestPeerExpirySQL_Restore verifies which devices come back once their access
// is valid: only those the gateway took off itself.
func TestPeerExpirySQL_Restore(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	repo := NewPeerExpirySQL(db)

	mock.ExpectQuery(`FROM wireguard_peers p\s+WHERE p\.access_suspended AND NOT .*pending_deletion`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
	mock.ExpectExec(`UPDATE wireguard_peers SET in_config_file = true, access_suspended = false`).WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM openvpn_clients c.*WHERE c\.access_suspended AND NOT `).WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id"}).AddRow(4, "a"))
	mock.ExpectExec(`UPDATE openvpn_clients SET access_suspended = false`).WithArgs(4).WillReturnResult(sqlmock.NewResult(0, 1))

	rows, err := repo.ListRestorableWireGuardPeersRows(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	if err := repo.MarkWireGuardPeerRestored(context.Background(), 3); err != nil {
		t.Error(err)
	}
	if rows, err = repo.ListRestorableOpenVPNClientsRows(context.Background()); err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	if err := repo.MarkOpenVPNClientRestored(context.Background(), 4); err != nil {
		t.Error(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
