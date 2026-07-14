package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestComplianceMonitorSQL_RecordViolation verifies the violation insert binds
// agent, type, and description.
func TestComplianceMonitorSQL_RecordViolation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO compliance_violations \(agent_id, violation_type, violation_details, detected_at\)\s+VALUES \(\$1, \$2, \$3, NOW\(\)\)`).
		WithArgs("agent-9", "code_compliance", "boom").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewComplianceMonitorSQL(db).RecordViolation(context.Background(), "agent-9", "code_compliance", "boom"); err != nil {
		t.Fatalf("RecordViolation: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
