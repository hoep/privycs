package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentConfigDriftSQL_InsertApplyActionWithError verifies the error_message
// variant insert reaches agent_apply_actions.
func TestAgentConfigDriftSQL_InsertApplyActionWithError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO agent_apply_actions \(\s+agent_id, module_name, action_type, action_status,\s+changes_applied, execution_time_ms, error_message,`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	vals := make([]interface{}, 10)
	for i := range vals {
		vals[i] = i
	}
	if err := NewAgentConfigDriftSQL(db).InsertApplyActionWithError(context.Background(), vals...); err != nil {
		t.Fatalf("InsertApplyActionWithError: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
