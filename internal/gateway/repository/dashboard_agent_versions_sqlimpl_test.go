package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDashboardSQL_ListAgentVersionsRows verifies the agent version-table read.
func TestDashboardSQL_ListAgentVersionsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT agent_id, COALESCE\(agent_hostname, agent_id\) as display_name,.*FROM agent_configurations ORDER BY agent_id`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "display_name", "agent_version"}).
			AddRow("a1", "host-1", "1.0.0"))

	rows, err := NewDashboardSQL(db).ListAgentVersionsRows(context.Background())
	if err != nil {
		t.Fatalf("ListAgentVersionsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDashboardSQL_GetAgentDisplayNameRow verifies the display-name read binds
// the agent id.
func TestDashboardSQL_GetAgentDisplayNameRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(agent_hostname, \$1\) FROM agent_configurations WHERE agent_id = \$1`).
		WithArgs("a1").
		WillReturnRows(sqlmock.NewRows([]string{"coalesce"}).AddRow("host-1"))

	var name string
	if err := NewDashboardSQL(db).GetAgentDisplayNameRow(context.Background(), "a1").Scan(&name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "host-1" {
		t.Errorf("got %q", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
