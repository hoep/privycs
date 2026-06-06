package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestNotificationDispatcherSQL_InsertSystemAlertHistoryFull verifies the
// 9-value full alert insert reaches system_alerts_history.
func TestNotificationDispatcherSQL_InsertSystemAlertHistoryFull(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO system_alerts_history \(\s+alert_id, alert_type, severity, category, title, message,\s+server_id, hostname, metadata, created_at\s+\)`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	vals := make([]interface{}, 9)
	for i := range vals {
		vals[i] = i
	}
	if err := NewNotificationDispatcherSQL(db).InsertSystemAlertHistoryFull(context.Background(), vals...); err != nil {
		t.Fatalf("InsertSystemAlertHistoryFull: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
