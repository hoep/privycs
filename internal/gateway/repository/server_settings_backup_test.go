package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestServerSettingsSQL_UpdateBackupMountField_RejectsUnknownColumn
// verifies the backup-mount allowlist guard issues no SQL for an
// unlisted column.
func TestServerSettingsSQL_UpdateBackupMountField_RejectsUnknownColumn(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	r := NewServerSettingsSQL(db)
	if err := r.UpdateBackupMountField(context.Background(), "id = 0; DELETE FROM server_settings; --", "x"); err == nil {
		t.Fatal("expected error for non-allowlisted column, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected no DB interaction for rejected column: %v", err)
	}
}

// TestServerSettingsSQL_UpdateBackupMountField_AllAllowlistedColumnsAccepted
// guards against the allowlist drifting from the handler's column set.
func TestServerSettingsSQL_UpdateBackupMountField_AllAllowlistedColumnsAccepted(t *testing.T) {
	for col := range backupMountUpdatableColumns {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		mock.ExpectExec(`UPDATE server_settings SET ` + col + ` = \$1 WHERE id = 1`).
			WithArgs("v").
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := NewServerSettingsSQL(db).UpdateBackupMountField(context.Background(), col, "v"); err != nil {
			t.Errorf("column %q rejected unexpectedly: %v", col, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("column %q: %v", col, err)
		}
		_ = db.Close()
	}
}

// TestServerSettingsSQL_UpdateBackupScheduleField_RejectsUnknownColumn
// verifies the schedule allowlist guard issues no SQL for an unlisted
// column.
func TestServerSettingsSQL_UpdateBackupScheduleField_RejectsUnknownColumn(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	if err := NewServerSettingsSQL(db).UpdateBackupScheduleField(context.Background(), "is_admin = true; --", "x"); err == nil {
		t.Fatal("expected error for non-allowlisted column, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected no DB interaction for rejected column: %v", err)
	}
}

// TestServerSettingsSQL_UpdateBackupScheduleField_AllAllowlistedColumnsAccepted
// guards the schedule allowlist against drifting from the handler set.
func TestServerSettingsSQL_UpdateBackupScheduleField_AllAllowlistedColumnsAccepted(t *testing.T) {
	for col := range backupScheduleUpdatableColumns {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		mock.ExpectExec(`UPDATE server_settings SET ` + col + ` = \$1 WHERE id = 1`).
			WithArgs("v").
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := NewServerSettingsSQL(db).UpdateBackupScheduleField(context.Background(), col, "v"); err != nil {
			t.Errorf("column %q rejected unexpectedly: %v", col, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("column %q: %v", col, err)
		}
		_ = db.Close()
	}
}

// TestServerSettingsSQL_SetBackupLocation verifies the location write.
func TestServerSettingsSQL_SetBackupLocation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE server_settings SET backup_location = \$1 WHERE id = 1`).
		WithArgs("/mnt/privycs-backup").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewServerSettingsSQL(db).SetBackupLocation(context.Background(), "/mnt/privycs-backup"); err != nil {
		t.Fatalf("SetBackupLocation: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
