package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWireGuardSQL_UpdateInterfaceCrudPartial verifies the 12-arg partial
// interface update issues the bound statement.
func TestWireGuardSQL_UpdateInterfaceCrudPartial(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	vals := make([]interface{}, 12)
	for i := range vals {
		vals[i] = i
	}
	mock.ExpectExec(`UPDATE wireguard_interfaces SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).UpdateInterfaceCrudPartial(context.Background(), vals...); err != nil {
		t.Fatalf("UpdateInterfaceCrudPartial: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_UpdateInterfaceCrudFull verifies the 21-arg full
// interface update issues the bound statement.
func TestWireGuardSQL_UpdateInterfaceCrudFull(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	vals := make([]interface{}, 21)
	for i := range vals {
		vals[i] = i
	}
	mock.ExpectExec(`UPDATE wireguard_interfaces SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).UpdateInterfaceCrudFull(context.Background(), vals...); err != nil {
		t.Fatalf("UpdateInterfaceCrudFull: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_CountPeersWithEndpointRow verifies the endpoint-guard
// count projection.
func TestWireGuardSQL_CountPeersWithEndpointRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_peers WHERE interface_id = \$1 AND endpoint IS NOT NULL AND endpoint != ''`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	var n int
	if err := NewWireGuardSQL(db).CountPeersWithEndpointRow(context.Background(), 5).Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 3 {
		t.Errorf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_GetInterfaceAgentNameRoleRow verifies the delete-cleanup
// projection returns (agent, name, role).
func TestWireGuardSQL_GetInterfaceAgentNameRoleRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id, interface_name, COALESCE\(interface_role, interface_type\) FROM wireguard_interfaces WHERE id = \$1`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "role"}).AddRow("agentA", "wg0", "overlay"))

	var a, n, role string
	if err := NewWireGuardSQL(db).GetInterfaceAgentNameRoleRow(context.Background(), 11).Scan(&a, &n, &role); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if a != "agentA" || n != "wg0" || role != "overlay" {
		t.Errorf("got (%q,%q,%q)", a, n, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_DeleteOverlayInterfaceByName verifies the overlay-cleanup
// delete binds the name and reports RowsAffected.
func TestWireGuardSQL_DeleteOverlayInterfaceByName(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM wireguard_interfaces WHERE interface_name = \$1 AND interface_role = 'overlay'`).
		WithArgs("exitA").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewWireGuardSQL(db).DeleteOverlayInterfaceByName(context.Background(), "exitA")
	if err != nil {
		t.Fatalf("DeleteOverlayInterfaceByName: %v", err)
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		t.Errorf("RowsAffected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
