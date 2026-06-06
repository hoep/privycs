package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOverlayCleanupSQL_ListAgentWGPeerBypassIPsRows verifies the WG bypass
// address reader.
func TestOverlayCleanupSQL_ListAgentWGPeerBypassIPsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"wg_interface_ip", "allowed_ips"}).
			AddRow("10.0.0.2", "10.0.0.2/32"))

	rows, err := NewOverlayCleanupSQL(db).ListAgentWGPeerBypassIPsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentWGPeerBypassIPsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayCleanupSQL_ListAgentLiveWGPeerIDsRows verifies the live-peer id
// reader binds both the agent id and the grace cutoff.
func TestOverlayCleanupSQL_ListAgentLiveWGPeerIDsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	cutoff := time.Unix(1700000000, 0)
	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs("agent-1", cutoff).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	rows, err := NewOverlayCleanupSQL(db).ListAgentLiveWGPeerIDsRows(context.Background(), "agent-1", cutoff)
	if err != nil {
		t.Fatalf("ListAgentLiveWGPeerIDsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayCleanupSQL_ListAgentIPSecConnIDsRows verifies the IPSec
// connection-id reader.
func TestOverlayCleanupSQL_ListAgentIPSecConnIDsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_connections ic`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	rows, err := NewOverlayCleanupSQL(db).ListAgentIPSecConnIDsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentIPSecConnIDsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
