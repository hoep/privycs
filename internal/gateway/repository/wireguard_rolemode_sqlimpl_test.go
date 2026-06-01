package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWireGuardSQL_GetInterfaceRoleModeDetailsRow verifies the mode-detection
// lookup binds the (string) interface id.
func TestWireGuardSQL_GetInterfaceRoleModeDetailsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id, interface_name, listen_port\s+FROM wireguard_interfaces`).
		WithArgs("5").
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "listen_port"}).
			AddRow("agent-1", "wg0", 51820))

	var agentID, name string
	var port int
	err = NewWireGuardSQL(db).GetInterfaceRoleModeDetailsRow(context.Background(), "5").
		Scan(&agentID, &name, &port)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if port != 51820 {
		t.Errorf("got port %d", port)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_ListInterfacesMissingRoleModeRows verifies the backfill
// candidate reader.
func TestWireGuardSQL_ListInterfacesMissingRoleModeRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE interface_role IS NULL OR interface_mode IS NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_type", "listen_port"}).
			AddRow(1, "server", 51820))

	rows, err := NewWireGuardSQL(db).ListInterfacesMissingRoleModeRows(context.Background())
	if err != nil {
		t.Fatalf("ListInterfacesMissingRoleModeRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_SetInterfaceRoleMode verifies the role/mode backfill write.
func TestWireGuardSQL_SetInterfaceRoleMode(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_interfaces\s+SET interface_role = \$1, interface_mode = \$2`).
		WithArgs("server", "hub", 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).SetInterfaceRoleMode(context.Background(), "server", "hub", 5); err != nil {
		t.Fatalf("SetInterfaceRoleMode: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
