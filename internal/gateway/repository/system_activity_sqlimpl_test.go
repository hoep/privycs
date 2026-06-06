package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSystemActivitySQL_InsertEvent verifies the 18-column audit insert binds
// its values.
func TestSystemActivitySQL_InsertEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO system_activity_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	vals := make([]interface{}, 18)
	for i := range vals {
		vals[i] = i
	}
	if err := NewSystemActivitySQL(db).InsertEvent(context.Background(), vals...); err != nil {
		t.Fatalf("InsertEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSystemActivitySQL_InsertEventIgnoreConflict verifies the 12-value
// WebSocket-handler insert variant issues the ON CONFLICT DO NOTHING statement.
func TestSystemActivitySQL_InsertEventIgnoreConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO system_activity_events.+ON CONFLICT \(event_id\) DO NOTHING`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	vals := make([]interface{}, 12)
	for i := range vals {
		vals[i] = i
	}
	if err := NewSystemActivitySQL(db).InsertEventIgnoreConflict(context.Background(), vals...); err != nil {
		t.Fatalf("InsertEventIgnoreConflict: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
