package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPeerExpirySQL_ListExpiredWireGuardPeersRows verifies the expired-peer
// reader executes.
func TestPeerExpirySQL_ListExpiredWireGuardPeersRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "public_key", "interface_id", "interface_name", "agent_id"}).
			AddRow(1, "peer", "PUB", 3, "wg0", "agent-1"))

	rows, err := NewPeerExpirySQL(db).ListExpiredWireGuardPeersRows(context.Background())
	if err != nil {
		t.Fatalf("ListExpiredWireGuardPeersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerExpirySQL_MarkWireGuardPeerDisconnected verifies the WG disconnect
// write (no delete).
func TestPeerExpirySQL_MarkWireGuardPeerDisconnected(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers SET is_connected = false`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerExpirySQL(db).MarkWireGuardPeerDisconnected(context.Background(), 7); err != nil {
		t.Fatalf("MarkWireGuardPeerDisconnected: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerExpirySQL_MarkIPSecConnectionDisconnected verifies the IPSec
// disconnect write.
func TestPeerExpirySQL_MarkIPSecConnectionDisconnected(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_connections SET is_connected = false`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerExpirySQL(db).MarkIPSecConnectionDisconnected(context.Background(), 9); err != nil {
		t.Fatalf("MarkIPSecConnectionDisconnected: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
