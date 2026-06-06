package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestMTUFixSQL_ListAgentWGInterfacesForMTURows verifies the WG enumeration.
func TestMTUFixSQL_ListAgentWGInterfacesForMTURows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_interfaces WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role", "mtu"}).
			AddRow("wg0", "server", 1420))

	rows, err := NewMTUFixSQL(db).ListAgentWGInterfacesForMTURows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentWGInterfacesForMTURows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMTUFixSQL_UpdateInterfaceMTU verifies the MTU update binds (mtu, agent,
// name) and returns a result.
func TestMTUFixSQL_UpdateInterfaceMTU(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_interfaces SET mtu = \$1, updated_at = NOW\(\)\s+WHERE agent_id = \$2 AND interface_name = \$3`).
		WithArgs(1380, "agent-1", "wg0").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewMTUFixSQL(db).UpdateInterfaceMTU(context.Background(), 1380, "agent-1", "wg0")
	if err != nil {
		t.Fatalf("UpdateInterfaceMTU: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("rows affected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
