package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentSQL_CountActiveAgentConfigs verifies the active-agent count query
// used by the dashboard server-count broadcast.
func TestAgentSQL_CountActiveAgentConfigs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM agent_configurations WHERE status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))

	got, err := NewAgentSQL(db).CountActiveAgentConfigs(context.Background())
	if err != nil {
		t.Fatalf("CountActiveAgentConfigs: %v", err)
	}
	if got != 4 {
		t.Errorf("got %d, want 4", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
