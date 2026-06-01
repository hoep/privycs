package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWireGuardSQL_GetPeerRenameDetailsRow verifies the rename pre-check
// lookup returns the joined interface columns.
func TestWireGuardSQL_GetPeerRenameDetailsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p\s+INNER JOIN wireguard_interfaces i`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"peer_name", "peer_type", "id", "agent_id", "network_namespace"}).
			AddRow("old", "vpn_exit", 3, "agent-1", "ns-x"))

	var name, ptype, agentID, ns string
	var ifaceID int
	err = NewWireGuardSQL(db).GetPeerRenameDetailsRow(context.Background(), 7).
		Scan(&name, &ptype, &ifaceID, &agentID, &ns)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ptype != "vpn_exit" || ifaceID != 3 {
		t.Errorf("got ptype=%s ifaceID=%d", ptype, ifaceID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_FindPeerIDByNameRow verifies the name-collision lookup.
func TestWireGuardSQL_FindPeerIDByNameRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id FROM wireguard_peers WHERE peer_name = \$1`).
		WithArgs("taken").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	var id int
	if err := NewWireGuardSQL(db).FindPeerIDByNameRow(context.Background(), "taken").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 42 {
		t.Errorf("got %d, want 42", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_MarkPeerPendingRename verifies the phase-1 mark write.
func TestWireGuardSQL_MarkPeerPendingRename(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers\s+SET pending_rename = true, is_active = false`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).MarkPeerPendingRename(context.Background(), 7); err != nil {
		t.Fatalf("MarkPeerPendingRename: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
