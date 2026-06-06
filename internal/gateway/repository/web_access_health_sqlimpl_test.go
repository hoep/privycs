package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWebAccessHealthSQL_InsertHealthHistory verifies the health-history
// insert binds its four values.
func TestWebAccessHealthSQL_InsertHealthHistory(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO web_access_health_history \(resource_id, status, response_ms, error_message\)\s+VALUES \(\$1, \$2, \$3, \$4\)`).
		WithArgs(7, "healthy", 42, "").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewWebAccessHealthSQL(db).InsertHealthHistory(context.Background(), 7, "healthy", 42, ""); err != nil {
		t.Fatalf("InsertHealthHistory: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWebAccessHealthSQL_ListHealthHistoryRows verifies the history list binds
// resource id + limit.
func TestWebAccessHealthSQL_ListHealthHistoryRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM web_access_health_history\s+WHERE resource_id = \$1\s+ORDER BY checked_at DESC\s+LIMIT \$2`).
		WithArgs(5, 20).
		WillReturnRows(sqlmock.NewRows([]string{"status", "response_ms", "error_message", "checked_at"}).
			AddRow("up", 12, "", "2026-01-01"))

	rows, err := NewWebAccessHealthSQL(db).ListHealthHistoryRows(context.Background(), 5, 20)
	if err != nil {
		t.Fatalf("ListHealthHistoryRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
