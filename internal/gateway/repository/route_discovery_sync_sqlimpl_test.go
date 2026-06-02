package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestRouteDiscoverySQL_ListAgentsInGroupRows verifies the agent-group reader.
func TestRouteDiscoverySQL_ListAgentsInGroupRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id FROM agent_group_members\s+WHERE agent_group_id = \$1`).
		WithArgs("grp-1").
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))

	rows, err := NewRouteDiscoverySQL(db).ListAgentsInGroupRows(context.Background(), "grp-1")
	if err != nil {
		t.Fatalf("ListAgentsInGroupRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRouteDiscoverySQL_ListStaleRoutingSyncAgentsRows verifies the stale-sync
// reader uses the 30-minute HAVING window.
func TestRouteDiscoverySQL_ListStaleRoutingSyncAgentsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`HAVING MAX\(sync_timestamp\) < NOW\(\) - INTERVAL '30 minutes'`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))

	rows, err := NewRouteDiscoverySQL(db).ListStaleRoutingSyncAgentsRows(context.Background())
	if err != nil {
		t.Fatalf("ListStaleRoutingSyncAgentsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
