package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestInterfaceAutostartSQL_GetInterfaceAutostartDetailsRow verifies the
// per-interface lookup binds the id and returns the systemd-unit selector.
func TestInterfaceAutostartSQL_GetInterfaceAutostartDetailsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_interfaces`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "interface_role", "obfuscation_enabled"}).
			AddRow("agent-1", "wg0", "server", true))

	var agentID, name, role string
	var obf bool
	err = NewInterfaceAutostartSQL(db).GetInterfaceAutostartDetailsRow(context.Background(), 5).
		Scan(&agentID, &name, &role, &obf)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !obf {
		t.Errorf("expected obfuscation_enabled=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestInterfaceAutostartSQL_SetInterfaceAutostart verifies the interface
// flag update binds all three params.
func TestInterfaceAutostartSQL_SetInterfaceAutostart(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_interfaces`).
		WithArgs(true, true, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewInterfaceAutostartSQL(db).SetInterfaceAutostart(context.Background(), true, true, 5); err != nil {
		t.Fatalf("SetInterfaceAutostart: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestInterfaceAutostartSQL_SetPeersOverlayAutostart verifies the peer flag
// update.
func TestInterfaceAutostartSQL_SetPeersOverlayAutostart(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers`).
		WithArgs(false, 5).
		WillReturnResult(sqlmock.NewResult(0, 4))

	if err := NewInterfaceAutostartSQL(db).SetPeersOverlayAutostart(context.Background(), false, 5); err != nil {
		t.Fatalf("SetPeersOverlayAutostart: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestInterfaceAutostartSQL_ListAutostartOverlayPeerConfigsRows verifies the
// full-config reader executes (encrypted blobs pass through opaquely).
func TestInterfaceAutostartSQL_ListAutostartOverlayPeerConfigsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(1, "peer"))

	rows, err := NewInterfaceAutostartSQL(db).ListAutostartOverlayPeerConfigsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAutostartOverlayPeerConfigsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
