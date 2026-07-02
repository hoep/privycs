package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestServerSettingsSQL_GetBackupSchedulerConfigRow verifies the 11-col
// scheduler config read off the id=1 singleton.
func TestServerSettingsSQL_GetBackupSchedulerConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT backup_automatic_backups,.*FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}).
			AddRow(true, "30", "30", "30", "/var/backups/privycs", 3, 0, true, true, true, "standard"))

	var enabled, inclDB, inclGW, inclAgent bool
	var retDB, retGW, retAgent, location, dbScope string
	var hour, minute int
	err = NewServerSettingsSQL(db).GetBackupSchedulerConfigRow(context.Background()).
		Scan(&enabled, &retDB, &retGW, &retAgent, &location, &hour, &minute, &inclDB, &inclGW, &inclAgent, &dbScope)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || hour != 3 || location != "/var/backups/privycs" || dbScope != "standard" {
		t.Errorf("got enabled=%v hour=%d location=%q scope=%q", enabled, hour, location, dbScope)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestServerSettingsSQL_SetBackupLastRunStatus verifies the last-run UPDATE
// binds status + error.
func TestServerSettingsSQL_SetBackupLastRunStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE server_settings SET backup_last_run = NOW\(\), backup_last_status = \$1, backup_last_error = \$2 WHERE id = 1`).
		WithArgs("success", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewServerSettingsSQL(db).SetBackupLastRunStatus(context.Background(), "success", ""); err != nil {
		t.Fatalf("SetBackupLastRunStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestServerSettingsSQL_GetServerSettingsRow verifies the 14-col settings read.
func TestServerSettingsSQL_GetServerSettingsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT id, system_hostname.+FROM server_settings\s+WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	var id int
	if err := NewServerSettingsSQL(db).GetServerSettingsRow(context.Background()).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 1 {
		t.Errorf("id = %d, want 1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
