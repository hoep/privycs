package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentConfigDriftSQL_UpdateModuleAppliedStateResult verifies the
// result-returning module-state update reaches agent_config_modules.
func TestAgentConfigDriftSQL_UpdateModuleAppliedStateResult(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE agent_config_modules\s+SET.*applied_state = \$1.*WHERE agent_id = \$6 AND module_name = \$7`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	vals := make([]interface{}, 7)
	for i := range vals {
		vals[i] = i
	}
	res, err := NewAgentConfigDriftSQL(db).UpdateModuleAppliedStateResult(context.Background(), vals...)
	if err != nil {
		t.Fatalf("UpdateModuleAppliedStateResult: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got %d rows", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
