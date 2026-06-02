package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentIntervalsSQL_GetAgentIntervalsRow verifies the six-interval read
// binds the agent id.
func TestAgentIntervalsSQL_GetAgentIntervalsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT.*COALESCE\(metrics_collection_interval, '2s'\).*FROM agent_configurations\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f"}).
			AddRow("2s", "2s", "5m", "30s", "30s", "1m"))

	var a, b, c, d, e, f string
	err = NewAgentIntervalsSQL(db).GetAgentIntervalsRow(context.Background(), "agent-1").
		Scan(&a, &b, &c, &d, &e, &f)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if a != "2s" || f != "1m" {
		t.Errorf("got a=%q f=%q", a, f)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentIntervalsSQL_UpdateAgentIntervals verifies the six-interval UPDATE
// reaches agent_configurations.
func TestAgentIntervalsSQL_UpdateAgentIntervals(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE agent_configurations\s+SET.*metrics_collection_interval = \$1.*WHERE agent_id = \$7`).
		WithArgs("2s", "2s", "5m", "30s", "30s", "1m", "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewAgentIntervalsSQL(db).UpdateAgentIntervals(context.Background(),
		"2s", "2s", "5m", "30s", "30s", "1m", "agent-1")
	if err != nil {
		t.Fatalf("UpdateAgentIntervals: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got %d rows, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
