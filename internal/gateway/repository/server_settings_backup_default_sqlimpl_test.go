package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestServerSettingsSQL_GetBackupLocationOrDefault verifies the COALESCEd
// backup-dir read.
func TestServerSettingsSQL_GetBackupLocationOrDefault(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(backup_location, '/var/backups/privycs'\) FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"coalesce"}).AddRow("/srv/backups"))

	got, err := NewServerSettingsSQL(db).GetBackupLocationOrDefault(context.Background())
	if err != nil {
		t.Fatalf("GetBackupLocationOrDefault: %v", err)
	}
	if got != "/srv/backups" {
		t.Errorf("got %q, want /srv/backups", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestServerSettingsSQL_GetBackupMountConfigRow verifies the 11-col backup-mount
// config read.
func TestServerSettingsSQL_GetBackupMountConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)backup_mount_enabled.+FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"a"}).AddRow(true))

	var enabled bool
	if err := NewServerSettingsSQL(db).GetBackupMountConfigRow(context.Background()).Scan(&enabled); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled {
		t.Errorf("enabled = false, want true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
