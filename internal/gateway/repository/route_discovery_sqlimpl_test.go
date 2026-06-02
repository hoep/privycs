package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestRouteDiscoverySQL_ListAgentRouteCIDRsRows verifies the stale-route
// reconciliation reader.
func TestRouteDiscoverySQL_ListAgentRouteCIDRsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT destination_cidr FROM routing_agent_routes WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"destination_cidr"}).AddRow("10.0.0.0/24"))

	rows, err := NewRouteDiscoverySQL(db).ListAgentRouteCIDRsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentRouteCIDRsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRouteDiscoverySQL_DeleteAgentRoute verifies the stale-route delete.
func TestRouteDiscoverySQL_DeleteAgentRoute(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM routing_agent_routes WHERE agent_id = \$1 AND destination_cidr = \$2`).
		WithArgs("agent-1", "10.0.0.0/24").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewRouteDiscoverySQL(db).DeleteAgentRoute(context.Background(), "agent-1", "10.0.0.0/24"); err != nil {
		t.Fatalf("DeleteAgentRoute: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRouteDiscoverySQL_UpsertAgentRoute verifies the 7-param route upsert.
func TestRouteDiscoverySQL_UpsertAgentRoute(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO routing_agent_routes.*ON CONFLICT`).
		WithArgs("agent-1", "10.0.0.0/24", "10.0.0.1", "eth0", 100, 254, true).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewRouteDiscoverySQL(db).UpsertAgentRoute(context.Background(),
		"agent-1", "10.0.0.0/24", "10.0.0.1", "eth0", 100, 254, true)
	if err != nil {
		t.Fatalf("UpsertAgentRoute: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNetworksSQL_InsertDiscoveredNetworkRow verifies the 6-param discovered-
// network insert returns the new id.
func TestNetworksSQL_InsertDiscoveredNetworkRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO networks`).
		WithArgs("lan", "10.0.0.0/24", "discovered", "Auto-discovered", true, "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("net-1"))

	var id string
	err = NewNetworksSQL(db).InsertDiscoveredNetworkRow(context.Background(),
		"lan", "10.0.0.0/24", "discovered", "Auto-discovered", true, "agent-1").Scan(&id)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "net-1" {
		t.Errorf("got %q", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
