package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newAdminCfgMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// TestAdminConfigSQL_SetLDAPSyncRunning covers happy path and exec error.
func TestAdminConfigSQL_SetLDAPSyncRunning(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE ldap_configurations SET sync_running = \$1`).
			WithArgs(true).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAdminConfigSQL(db).SetLDAPSyncRunning(context.Background(), true); err != nil {
			t.Fatalf("SetLDAPSyncRunning: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE ldap_configurations`).
			WithArgs(false).
			WillReturnError(errors.New("boom"))

		if err := NewAdminConfigSQL(db).SetLDAPSyncRunning(context.Background(), false); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAdminConfigSQL_SetBackupMountStatus covers happy path and exec error.
func TestAdminConfigSQL_SetBackupMountStatus(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET backup_mount_status = \$1`).
			WithArgs("mounted", "").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAdminConfigSQL(db).SetBackupMountStatus(context.Background(), "mounted", ""); err != nil {
			t.Fatalf("SetBackupMountStatus: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET backup_mount_status`).
			WithArgs("error", "mount failed").
			WillReturnError(errors.New("boom"))

		if err := NewAdminConfigSQL(db).SetBackupMountStatus(context.Background(), "error", "mount failed"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAdminConfigSQL_SetBackupLocation covers happy path and exec error.
func TestAdminConfigSQL_SetBackupLocation(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET backup_location = \$1`).
			WithArgs("/mnt/backup").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAdminConfigSQL(db).SetBackupLocation(context.Background(), "/mnt/backup"); err != nil {
			t.Fatalf("SetBackupLocation: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET backup_location`).
			WithArgs("/mnt/backup").
			WillReturnError(errors.New("boom"))

		if err := NewAdminConfigSQL(db).SetBackupLocation(context.Background(), "/mnt/backup"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAdminConfigSQL_DeleteSMTPConfiguration covers happy path and exec error.
func TestAdminConfigSQL_DeleteSMTPConfiguration(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM smtp_configurations WHERE id = \$1`).
			WithArgs("cfg-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		res, err := NewAdminConfigSQL(db).DeleteSMTPConfiguration(context.Background(), "cfg-1")
		if err != nil {
			t.Fatalf("DeleteSMTPConfiguration: %v", err)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			t.Errorf("rows = %d, want 1", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM smtp_configurations`).
			WithArgs("cfg-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewAdminConfigSQL(db).DeleteSMTPConfiguration(context.Background(), "cfg-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAdminConfigSQL_GetSMTPConfigurationRow verifies the single-config read.
func TestAdminConfigSQL_GetSMTPConfigurationRow(t *testing.T) {
	db, mock := newAdminCfgMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM smtp_configurations\s+WHERE id = \$1`).
		WithArgs("cfg-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow("cfg-1", "primary"))

	var id, name string
	if err := NewAdminConfigSQL(db).GetSMTPConfigurationRow(context.Background(), "cfg-1").Scan(&id, &name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "cfg-1" || name != "primary" {
		t.Errorf("got id=%q name=%q, want cfg-1/primary", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAdminConfigSQL_UpdateSMTPConfigurationWithoutPassword covers happy path
// and exec error.
func TestAdminConfigSQL_UpdateSMTPConfigurationWithoutPassword(t *testing.T) {
	args := make([]interface{}, 20)
	for i := range args {
		args[i] = i
	}

	t.Run("happy", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE smtp_configurations SET`).
			WillReturnResult(sqlmock.NewResult(0, 1))

		res, err := NewAdminConfigSQL(db).UpdateSMTPConfigurationWithoutPassword(context.Background(), args...)
		if err != nil {
			t.Fatalf("UpdateSMTPConfigurationWithoutPassword: %v", err)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			t.Errorf("rows = %d, want 1", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE smtp_configurations SET`).
			WillReturnError(errors.New("boom"))

		if _, err := NewAdminConfigSQL(db).UpdateSMTPConfigurationWithoutPassword(context.Background(), args...); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAdminConfigSQL_SetSMTPTestStatus covers happy path and exec error.
func TestAdminConfigSQL_SetSMTPTestStatus(t *testing.T) {
	args := []interface{}{"t1", "ok", "", "cfg-1"}

	t.Run("happy", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE smtp_configurations SET last_tested_at = \$1`).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAdminConfigSQL(db).SetSMTPTestStatus(context.Background(), args...); err != nil {
			t.Fatalf("SetSMTPTestStatus: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAdminCfgMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE smtp_configurations SET last_tested_at`).
			WillReturnError(errors.New("boom"))

		if err := NewAdminConfigSQL(db).SetSMTPTestStatus(context.Background(), args...); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}
