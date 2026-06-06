package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestNotificationDispatcherSQL_ListAdminNotificationPrefsRows verifies the
// admin-prefs reader filters on role.
func TestNotificationDispatcherSQL_ListAdminNotificationPrefsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM users u\s+LEFT JOIN user_settings us.*WHERE u.role IN \('admin', 'superadmin'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email"}).AddRow("u1", "a@b.c"))

	rows, err := NewNotificationDispatcherSQL(db).ListAdminNotificationPrefsRows(context.Background())
	if err != nil {
		t.Fatalf("ListAdminNotificationPrefsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationDispatcherSQL_QueueEmail verifies the 5-param email enqueue.
func TestNotificationDispatcherSQL_QueueEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO email_queue`).
		WithArgs("a@b.c", "", "Subject", "<p>body</p>", 5).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewNotificationDispatcherSQL(db).QueueEmail(context.Background(), "a@b.c", "", "Subject", "<p>body</p>", 5)
	if err != nil {
		t.Fatalf("QueueEmail: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationDispatcherSQL_InsertSystemAlertHistory verifies the 7-param
// audit insert.
func TestNotificationDispatcherSQL_InsertSystemAlertHistory(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO system_alerts_history`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := []interface{}{"agent_down", "warning", "vpn", "Agent down", "msg", []byte(`{}`), "2026-06-02"}
	if err := NewNotificationDispatcherSQL(db).InsertSystemAlertHistory(context.Background(), args...); err != nil {
		t.Fatalf("InsertSystemAlertHistory: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
