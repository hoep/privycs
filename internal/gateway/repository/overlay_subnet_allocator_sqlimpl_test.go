package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOverlaySubnetAllocatorSQL_GetOverlayConfigForAgentRow verifies the
// per-agent config reader returns base subnet + prefix.
func TestOverlaySubnetAllocatorSQL_GetOverlayConfigForAgentRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM agent_configurations`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"base", "prefix"}).AddRow("10.200.0.0/16", 28))

	var base string
	var prefix int
	if err := NewOverlaySubnetAllocatorSQL(db).GetOverlayConfigForAgentRow(context.Background(), "agent-1").Scan(&base, &prefix); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if base != "10.200.0.0/16" || prefix != 28 {
		t.Errorf("got %s /%d", base, prefix)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlaySubnetAllocatorSQL_SetPeerOverlaySubnet verifies the subnet
// store write.
func TestOverlaySubnetAllocatorSQL_SetPeerOverlaySubnet(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers`).
		WithArgs("10.200.16.0/28", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOverlaySubnetAllocatorSQL(db).SetPeerOverlaySubnet(context.Background(), "10.200.16.0/28", 7); err != nil {
		t.Fatalf("SetPeerOverlaySubnet: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlaySubnetAllocatorSQL_CountPeersWithOverlaySubnetRow verifies the
// collision-check reader.
func TestOverlaySubnetAllocatorSQL_CountPeersWithOverlaySubnetRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_peers`).
		WithArgs("10.200.16.0/28").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	var n int
	if err := NewOverlaySubnetAllocatorSQL(db).CountPeersWithOverlaySubnetRow(context.Background(), "10.200.16.0/28").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 0 {
		t.Errorf("got %d, want 0", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
