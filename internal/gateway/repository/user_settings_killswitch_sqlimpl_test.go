package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestUserSettingsSQL_GetKillSwitch verifies the COALESCEd kill_switch read.
func TestUserSettingsSQL_GetKillSwitch(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(kill_switch, false\) FROM user_settings WHERE user_id = \$1`).
		WithArgs("u-1").
		WillReturnRows(sqlmock.NewRows([]string{"kill_switch"}).AddRow(true))

	got, err := NewUserSettingsSQL(db).GetKillSwitch(context.Background(), "u-1")
	if err != nil {
		t.Fatalf("GetKillSwitch: %v", err)
	}
	if !got {
		t.Error("expected kill_switch=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSettingsSQL_SetKillSwitch verifies the kill_switch UPDATE binds the
// flag and user id.
func TestUserSettingsSQL_SetKillSwitch(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE user_settings SET kill_switch = \$1, updated_at = NOW\(\) WHERE user_id = \$2`).
		WithArgs(true, "u-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewUserSettingsSQL(db).SetKillSwitch(context.Background(), "u-1", true); err != nil {
		t.Fatalf("SetKillSwitch: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
