package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestInterfaceControlSQL_InsertInterfaceControlEvent verifies the 9-param
// audit insert.
func TestInterfaceControlSQL_InsertInterfaceControlEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO interface_control_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := make([]interface{}, 9)
	for i := range args {
		args[i] = i
	}
	if err := NewInterfaceControlSQL(db).InsertInterfaceControlEvent(context.Background(), args...); err != nil {
		t.Fatalf("InsertInterfaceControlEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestInterfaceControlSQL_GetInterfaceControlDetailsRow verifies the
// start/stop detail lookup.
func TestInterfaceControlSQL_GetInterfaceControlDetailsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_interfaces`).
		WithArgs("5").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "interface_role"}).
			AddRow(5, "agent-1", "wg0", "server"))

	var id int
	var agentID, name, role string
	err = NewInterfaceControlSQL(db).GetInterfaceControlDetailsRow(context.Background(), "5").
		Scan(&id, &agentID, &name, &role)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 5 || role != "server" {
		t.Errorf("got id=%d role=%s", id, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestInterfaceControlSQL_ListInterfacePeersAndNamespaceRows verifies the
// restart-path peer reader returns the namespace column.
func TestInterfaceControlSQL_ListInterfacePeersAndNamespaceRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id, peer_name, network_namespace FROM wireguard_peers`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "network_namespace"}).
			AddRow(1, "peer", "ns-overlay-peer1"))

	rows, err := NewInterfaceControlSQL(db).ListInterfacePeersAndNamespaceRows(context.Background(), 5)
	if err != nil {
		t.Fatalf("ListInterfacePeersAndNamespaceRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
