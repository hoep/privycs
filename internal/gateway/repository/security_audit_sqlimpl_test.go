package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSecurityAuditSQL_InsertAuditLog verifies the audit insert binds the four
// positional values.
func TestSecurityAuditSQL_InsertAuditLog(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO security_audit_log \(\s+timestamp, operation, user_id, details, created_at\s+\) VALUES \(\$1, \$2, \$3, \$4, NOW\(\)\)`).
		WithArgs("2026-01-01T00:00:00Z", "rotate", "u1", `{"k":"v"}`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewSecurityAuditSQL(db).InsertAuditLog(context.Background(),
		"2026-01-01T00:00:00Z", "rotate", "u1", `{"k":"v"}`)
	if err != nil {
		t.Fatalf("InsertAuditLog: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
