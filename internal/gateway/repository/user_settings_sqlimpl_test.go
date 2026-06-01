package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestUserSettingsSQL_EnsureUserSettings verifies the idempotent
// ON CONFLICT DO NOTHING insert.
func TestUserSettingsSQL_EnsureUserSettings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO user_settings \(user_id\)\s+VALUES \(\$1\)\s+ON CONFLICT \(user_id\) DO NOTHING`).
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := NewUserSettingsSQL(db).EnsureUserSettings(context.Background(), "u1"); err != nil {
		t.Fatalf("EnsureUserSettings: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSettingsSQL_SetUserSessionTimeout verifies the users-table
// mirror binds (timeout, id) in that order.
func TestUserSettingsSQL_SetUserSessionTimeout(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users SET session_timeout = \$1 WHERE id = \$2`).
		WithArgs(10080, "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewUserSettingsSQL(db).SetUserSessionTimeout(context.Background(), "u1", 10080); err != nil {
		t.Fatalf("SetUserSessionTimeout: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSettingsSQL_CallUpdateUserSettingsFunc verifies the DB-function
// call returns its boolean result.
func TestUserSettingsSQL_CallUpdateUserSettingsFunc(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT update_user_settings\(\$1, \$2\)`).
		WithArgs("u1", []byte(`{"theme":"dark"}`)).
		WillReturnRows(sqlmock.NewRows([]string{"update_user_settings"}).AddRow(true))

	ok, err := NewUserSettingsSQL(db).CallUpdateUserSettingsFunc(context.Background(), "u1", []byte(`{"theme":"dark"}`))
	if err != nil {
		t.Fatalf("CallUpdateUserSettingsFunc: %v", err)
	}
	if !ok {
		t.Error("expected success=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSettingsSQL_InsertDefaultUserSettingsRow verifies the default
// insert returns the generated id/timestamps for caller scanning.
func TestUserSettingsSQL_InsertDefaultUserSettingsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO user_settings \(user_id\)\s+VALUES \(\$1\)\s+RETURNING id, created_at, updated_at`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow("s1", "t1", "t2"))

	var id, c, u string
	if err := NewUserSettingsSQL(db).InsertDefaultUserSettingsRow(context.Background(), "u1").Scan(&id, &c, &u); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "s1" {
		t.Errorf("got id %q, want s1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
