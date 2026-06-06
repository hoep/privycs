package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPeerEventSQL_InsertPeerActivityEvent verifies the 11-arg activity
// insert issues the bound statement.
func TestPeerEventSQL_InsertPeerActivityEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	vals := make([]interface{}, 11)
	for i := range vals {
		vals[i] = i
	}
	mock.ExpectExec(`INSERT INTO peer_activity_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewPeerEventSQL(db).InsertPeerActivityEvent(context.Background(), vals...); err != nil {
		t.Fatalf("InsertPeerActivityEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerEventSQL_UpsertPeerConnectionState verifies the state upsert
// binds (key, iface, connected, endpoint, handshake).
func TestPeerEventSQL_UpsertPeerConnectionState(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO peer_connection_state`).
		WithArgs("PUB=", "wg0", true, "1.2.3.4:51820", nil).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerEventSQL(db).UpsertPeerConnectionState(context.Background(), "PUB=", "wg0", true, "1.2.3.4:51820", nil); err != nil {
		t.Fatalf("UpsertPeerConnectionState: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerEventSQL_GetPeerConnectionStateRow verifies the debounce state
// read.
func TestPeerEventSQL_GetPeerConnectionStateRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT is_connected FROM peer_connection_state\s+WHERE peer_public_key = \$1 AND interface_name = \$2`).
		WithArgs("PUB=", "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"is_connected"}).AddRow(true))

	var connected bool
	if err := NewPeerEventSQL(db).GetPeerConnectionStateRow(context.Background(), "PUB=", "wg0").Scan(&connected); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !connected {
		t.Error("expected is_connected=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerEventSQL_InsertWireGuardPeerEvent verifies the 10-arg audit
// insert.
func TestPeerEventSQL_InsertWireGuardPeerEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	vals := make([]interface{}, 10)
	for i := range vals {
		vals[i] = i
	}
	mock.ExpectExec(`INSERT INTO wireguard_peer_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewPeerEventSQL(db).InsertWireGuardPeerEvent(context.Background(), vals...); err != nil {
		t.Fatalf("InsertWireGuardPeerEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
