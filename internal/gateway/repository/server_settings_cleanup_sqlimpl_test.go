package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newServerSettingsMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// TestServerSettingsSQL_GetCleanupAutoEnabled covers happy path and query error.
func TestServerSettingsSQL_GetCleanupAutoEnabled(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`cleanup_auto_enabled.*FROM server_settings WHERE id = 1`).
			WillReturnRows(sqlmock.NewRows([]string{"cleanup_auto_enabled"}).AddRow(true))

		enabled, err := NewServerSettingsSQL(db).GetCleanupAutoEnabled(context.Background())
		if err != nil {
			t.Fatalf("GetCleanupAutoEnabled: %v", err)
		}
		if !enabled {
			t.Errorf("enabled = false, want true")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM server_settings WHERE id = 1`).
			WillReturnError(errors.New("boom"))

		if _, err := NewServerSettingsSQL(db).GetCleanupAutoEnabled(context.Background()); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestServerSettingsSQL_IntSetters drives every single-int cleanup setter
// through a shared happy/error body.
func TestServerSettingsSQL_IntSetters(t *testing.T) {
	cases := []struct {
		name   string
		column string
		call   func(*ServerSettingsSQL, int) error
	}{
		{"SetCleanupSuricataDays", `cleanup_suricata_days`, func(r *ServerSettingsSQL, v int) error { return r.SetCleanupSuricataDays(context.Background(), v) }},
		{"SetCleanupOpenVPNDays", `cleanup_openvpn_days`, func(r *ServerSettingsSQL, v int) error { return r.SetCleanupOpenVPNDays(context.Background(), v) }},
		{"SetCleanupPostgreSQLDays", `cleanup_postgresql_days`, func(r *ServerSettingsSQL, v int) error { return r.SetCleanupPostgreSQLDays(context.Background(), v) }},
		{"SetCleanupWebBackupsKeep", `cleanup_web_backups_keep`, func(r *ServerSettingsSQL, v int) error { return r.SetCleanupWebBackupsKeep(context.Background(), v) }},
		{"SetCleanupSuricataStatsMaxMB", `cleanup_suricata_stats_max_mb`, func(r *ServerSettingsSQL, v int) error {
			return r.SetCleanupSuricataStatsMaxMB(context.Background(), v)
		}},
		{"SetCleanupDiskWarningPercent", `cleanup_disk_warning_percent`, func(r *ServerSettingsSQL, v int) error {
			return r.SetCleanupDiskWarningPercent(context.Background(), v)
		}},
		{"SetCleanupAutoHour", `cleanup_auto_hour`, func(r *ServerSettingsSQL, v int) error { return r.SetCleanupAutoHour(context.Background(), v) }},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name+"/happy", func(t *testing.T) {
			db, mock := newServerSettingsMock(t)
			defer func() { _ = db.Close() }()

			mock.ExpectExec(`UPDATE server_settings SET ` + c.column + ` = \$1 WHERE id = 1`).
				WithArgs(5).
				WillReturnResult(sqlmock.NewResult(0, 1))

			if err := c.call(NewServerSettingsSQL(db), 5); err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("expectations: %v", err)
			}
		})

		t.Run(c.name+"/error", func(t *testing.T) {
			db, mock := newServerSettingsMock(t)
			defer func() { _ = db.Close() }()

			mock.ExpectExec(`UPDATE server_settings SET ` + c.column).
				WithArgs(5).
				WillReturnError(errors.New("boom"))

			if err := c.call(NewServerSettingsSQL(db), 5); err == nil {
				t.Fatalf("%s: expected error, got nil", c.name)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("expectations: %v", err)
			}
		})
	}
}

// TestServerSettingsSQL_SetCleanupAutoEnabled covers happy path and exec error.
func TestServerSettingsSQL_SetCleanupAutoEnabled(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET cleanup_auto_enabled = \$1 WHERE id = 1`).
			WithArgs(true).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewServerSettingsSQL(db).SetCleanupAutoEnabled(context.Background(), true); err != nil {
			t.Fatalf("SetCleanupAutoEnabled: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET cleanup_auto_enabled`).
			WithArgs(false).
			WillReturnError(errors.New("boom"))

		if err := NewServerSettingsSQL(db).SetCleanupAutoEnabled(context.Background(), false); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestServerSettingsSQL_SetCleanupLastResultNow covers happy path and error.
func TestServerSettingsSQL_SetCleanupLastResultNow(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET cleanup_last_run = NOW`).
			WithArgs("done").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewServerSettingsSQL(db).SetCleanupLastResultNow(context.Background(), "done"); err != nil {
			t.Fatalf("SetCleanupLastResultNow: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET cleanup_last_run = NOW`).
			WithArgs("done").
			WillReturnError(errors.New("boom"))

		if err := NewServerSettingsSQL(db).SetCleanupLastResultNow(context.Background(), "done"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestServerSettingsSQL_SetCleanupLastRunAndResult covers happy path and error.
func TestServerSettingsSQL_SetCleanupLastRunAndResult(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET cleanup_last_run = \$1`).
			WithArgs("2026-06-25", "done").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewServerSettingsSQL(db).SetCleanupLastRunAndResult(context.Background(), "2026-06-25", "done"); err != nil {
			t.Fatalf("SetCleanupLastRunAndResult: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE server_settings SET cleanup_last_run = \$1`).
			WithArgs("2026-06-25", "done").
			WillReturnError(errors.New("boom"))

		if err := NewServerSettingsSQL(db).SetCleanupLastRunAndResult(context.Background(), "2026-06-25", "done"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// ---- AgentConfigEndpointsSQL uncovered ----

// TestAgentConfigEndpointsSQL_EnsureAgentConfiguration covers happy + error.
func TestAgentConfigEndpointsSQL_EnsureAgentConfiguration(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO agent_configurations`).
			WithArgs("agent-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAgentConfigEndpointsSQL(db).EnsureAgentConfiguration(context.Background(), "agent-1"); err != nil {
			t.Fatalf("EnsureAgentConfiguration: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO agent_configurations`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if err := NewAgentConfigEndpointsSQL(db).EnsureAgentConfiguration(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentConfigEndpointsSQL_UpsertEndpointConfigModule covers happy + error.
func TestAgentConfigEndpointsSQL_UpsertEndpointConfigModule(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO agent_config_modules`).
			WithArgs("agent-1", "{}").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAgentConfigEndpointsSQL(db).UpsertEndpointConfigModule(context.Background(), "agent-1", "{}"); err != nil {
			t.Fatalf("UpsertEndpointConfigModule: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newServerSettingsMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO agent_config_modules`).
			WithArgs("agent-1", "{}").
			WillReturnError(errors.New("boom"))

		if err := NewAgentConfigEndpointsSQL(db).UpsertEndpointConfigModule(context.Background(), "agent-1", "{}"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}
