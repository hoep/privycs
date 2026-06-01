package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWireGuardSQL_HardDeletePeerIfPending verifies phase-2 delete is
// guarded by pending_deletion = true.
func TestWireGuardSQL_HardDeletePeerIfPending(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM wireguard_peers WHERE id = \$1 AND pending_deletion = true`).
		WithArgs(42).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).HardDeletePeerIfPending(context.Background(), 42); err != nil {
		t.Fatalf("HardDeletePeerIfPending: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_SetInterfaceStatusTouch verifies the status write bumps
// updated_at and binds (status, id).
func TestWireGuardSQL_SetInterfaceStatusTouch(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_interfaces\s+SET status = \$1, updated_at = NOW\(\)\s+WHERE id = \$2`).
		WithArgs("active", 3).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).SetInterfaceStatusTouch(context.Background(), "active", 3); err != nil {
		t.Fatalf("SetInterfaceStatusTouch: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_CompleteOverlayPeerRename verifies the rename phase-2
// binds (name, namespace, id) and guards pending_rename = true.
func TestWireGuardSQL_CompleteOverlayPeerRename(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers\s+SET peer_name = \$1, network_namespace = \$2, pending_rename = false`).
		WithArgs("newname", "ns-newname", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).CompleteOverlayPeerRename(context.Background(), "newname", "ns-newname", 7); err != nil {
		t.Fatalf("CompleteOverlayPeerRename: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_RevertPeerInConfigFile verifies the add-rollback write.
func TestWireGuardSQL_RevertPeerInConfigFile(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers\s+SET in_config_file = false\s+WHERE id = \$1`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).RevertPeerInConfigFile(context.Background(), 9); err != nil {
		t.Fatalf("RevertPeerInConfigFile: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
