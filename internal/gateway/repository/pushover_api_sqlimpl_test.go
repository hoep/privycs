package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPushoverApiSQL_ListUserNotificationLogsRows verifies the history reader.
func TestPushoverApiSQL_ListUserNotificationLogsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM notification_logs\s+WHERE user_id = \$1\s+ORDER BY created_at DESC\s+LIMIT 50`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "notification_type"}).AddRow(1, "ban"))

	rows, err := NewPushoverApiSQL(db).ListUserNotificationLogsRows(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListUserNotificationLogsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPushoverApiSQL_EnsureUserSettings verifies the existence guard.
func TestPushoverApiSQL_EnsureUserSettings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO user_settings \(user_id\)\s+VALUES \(\$1\)\s+ON CONFLICT \(user_id\) DO NOTHING`).
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := NewPushoverApiSQL(db).EnsureUserSettings(context.Background(), "u1"); err != nil {
		t.Fatalf("EnsureUserSettings: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPushoverApiSQL_SetUserEmailNotificationSettings verifies the JSON
// settings write.
func TestPushoverApiSQL_SetUserEmailNotificationSettings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE user_settings\s+SET email_notifications = \$2, updated_at = NOW\(\)\s+WHERE user_id = \$1`).
		WithArgs("u1", `{"enabled":true}`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewPushoverApiSQL(db).SetUserEmailNotificationSettings(context.Background(), "u1", `{"enabled":true}`)
	if err != nil {
		t.Fatalf("SetUserEmailNotificationSettings: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
