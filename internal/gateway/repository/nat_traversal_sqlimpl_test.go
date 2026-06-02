package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestNATTraversalSQL_GetInterfaceNameAndPort verifies the interface lookup
// binds id + agent and returns the COALESCEd listen port.
func TestNATTraversalSQL_GetInterfaceNameAndPort(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT interface_name, COALESCE\(listen_port, 51820\)\s+FROM wireguard_interfaces\s+WHERE id = \$1 AND agent_id = \$2`).
		WithArgs(3, "agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "listen_port"}).
			AddRow("wg0", 51821))

	name, port, err := NewNATTraversalSQL(db).GetInterfaceNameAndPort(context.Background(), 3, "agent-x")
	if err != nil {
		t.Fatalf("GetInterfaceNameAndPort: %v", err)
	}
	if name != "wg0" || port != 51821 {
		t.Errorf("got (%q, %d), want (wg0, 51821)", name, port)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
