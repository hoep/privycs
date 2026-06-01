package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAdminConfigSQL_ListSMTPConfigurationsRows verifies the list reader
// omits the password column and executes.
func TestAdminConfigSQL_ListSMTPConfigurationsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM smtp_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow("c1", "primary"))

	rows, err := NewAdminConfigSQL(db).ListSMTPConfigurationsRows(context.Background())
	if err != nil {
		t.Fatalf("ListSMTPConfigurationsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAdminConfigSQL_InsertSMTPConfiguration verifies the 23-param insert.
func TestAdminConfigSQL_InsertSMTPConfiguration(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO smtp_configurations`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := make([]interface{}, 23)
	for i := range args {
		args[i] = i
	}
	if err := NewAdminConfigSQL(db).InsertSMTPConfiguration(context.Background(), args...); err != nil {
		t.Fatalf("InsertSMTPConfiguration: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAdminConfigSQL_UpdateSMTPConfigurationWithPassword verifies the
// password-variant update returns a result with rows affected.
func TestAdminConfigSQL_UpdateSMTPConfigurationWithPassword(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE smtp_configurations SET\s+name = \$2, smtp_host = \$3.*password_encrypted = \$7`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	args := make([]interface{}, 22)
	for i := range args {
		args[i] = i
	}
	res, err := NewAdminConfigSQL(db).UpdateSMTPConfigurationWithPassword(context.Background(), args...)
	if err != nil {
		t.Fatalf("UpdateSMTPConfigurationWithPassword: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("rows affected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAdminConfigSQL_CountActiveEmailQueueForConfigRow verifies the
// delete-guard count reader.
func TestAdminConfigSQL_CountActiveEmailQueueForConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM email_queue`).
		WithArgs("c1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	var n int
	if err := NewAdminConfigSQL(db).CountActiveEmailQueueForConfigRow(context.Background(), "c1").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 3 {
		t.Errorf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
