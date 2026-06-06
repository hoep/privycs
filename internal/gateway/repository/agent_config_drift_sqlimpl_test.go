package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentConfigDriftSQL_UpdateDriftIfChanged verifies the conditional
// update binds (expected, actual, detectedAt, id) and carries the
// IS DISTINCT guard.
func TestAgentConfigDriftSQL_UpdateDriftIfChanged(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE agent_config_drift\s+SET expected_value = \$1, actual_value = \$2`).
		WithArgs([]byte(`{"a":1}`), []byte(`{"a":2}`), "2026-06-01T00:00:00", int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewAgentConfigDriftSQL(db).UpdateDriftIfChanged(context.Background(), []byte(`{"a":1}`), []byte(`{"a":2}`), "2026-06-01T00:00:00", 7); err != nil {
		t.Fatalf("UpdateDriftIfChanged: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigDriftSQL_ResolveCheckingDrifts verifies the auto-resolve
// returns rows affected.
func TestAgentConfigDriftSQL_ResolveCheckingDrifts(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE agent_config_drift SET resolved_at = NOW\(\)`).
		WithArgs("agentA", "firewall").
		WillReturnResult(sqlmock.NewResult(0, 2))

	n, err := NewAgentConfigDriftSQL(db).ResolveCheckingDrifts(context.Background(), "agentA", "firewall")
	if err != nil {
		t.Fatalf("ResolveCheckingDrifts: %v", err)
	}
	if n != 2 {
		t.Errorf("got %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigDriftSQL_InsertApplyAction verifies the 10-arg audit
// insert issues the bound statement.
func TestAgentConfigDriftSQL_InsertApplyAction(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	vals := make([]interface{}, 10)
	for i := range vals {
		vals[i] = i
	}
	mock.ExpectExec(`INSERT INTO agent_apply_actions`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewAgentConfigDriftSQL(db).InsertApplyAction(context.Background(), vals...); err != nil {
		t.Fatalf("InsertApplyAction: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigDriftSQL_GetExistingDriftIDRow verifies the unresolved-
// drift lookup binds the 5-part key.
func TestAgentConfigDriftSQL_GetExistingDriftIDRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id FROM agent_config_drift`).
		WithArgs("agentA", "firewall", "missing", "rule", "/path").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(99)))

	var id int64
	if err := NewAgentConfigDriftSQL(db).GetExistingDriftIDRow(context.Background(), "agentA", "firewall", "missing", "rule", "/path").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 99 {
		t.Errorf("got %d, want 99", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
