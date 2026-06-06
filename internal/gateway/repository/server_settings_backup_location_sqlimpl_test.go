package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestServerSettingsSQL_GetBackupLocationRow verifies the raw backup_location
// read off the id=1 singleton.
func TestServerSettingsSQL_GetBackupLocationRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT backup_location FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"backup_location"}).AddRow("/mnt/backups"))

	var location sql.NullString
	if err := NewServerSettingsSQL(db).GetBackupLocationRow(context.Background()).Scan(&location); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !location.Valid || location.String != "/mnt/backups" {
		t.Errorf("got %q (valid=%v)", location.String, location.Valid)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
