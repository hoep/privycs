package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestServerSettingsSQL_UpdateCleanupSettings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewServerSettingsSQL(db)
	five, on := 5, true

	mock.ExpectExec(`UPDATE server_settings SET\s+cleanup_suricata_days\s+= COALESCE\(\$1, cleanup_suricata_days\)`).
		WithArgs(5, nil, nil, nil, nil, nil, nil, nil, nil, true, nil).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateCleanupSettings(context.Background(), CleanupSettingsUpdate{SuricataDays: &five, AutoEnabled: &on}); err != nil {
		t.Fatalf("update: %v", err)
	}

	mock.ExpectExec(`UPDATE server_settings SET`).WillReturnResult(sqlmock.NewResult(0, 0))
	if err := repo.UpdateCleanupSettings(context.Background(), CleanupSettingsUpdate{}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing row: got %v, want sql.ErrNoRows", err)
	}

	mock.ExpectExec(`UPDATE server_settings SET`).WillReturnError(errors.New("db down"))
	if err := repo.UpdateCleanupSettings(context.Background(), CleanupSettingsUpdate{}); err == nil {
		t.Fatal("exec error: want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestServerSettingsSQL_GetCleanupScheduleRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery(`SELECT COALESCE\(cleanup_auto_enabled, true\), COALESCE\(cleanup_auto_hour, 4\), cleanup_last_run`).
		WillReturnRows(sqlmock.NewRows([]string{"e", "h", "l"}).AddRow(true, 4, nil))
	var enabled bool
	var hour int
	var last sql.NullTime
	if err := NewServerSettingsSQL(db).GetCleanupScheduleRow(context.Background()).Scan(&enabled, &hour, &last); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || hour != 4 || last.Valid {
		t.Fatalf("got %v %d %v", enabled, hour, last)
	}
}
