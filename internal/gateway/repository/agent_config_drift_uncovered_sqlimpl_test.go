package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newDriftMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// TestAgentConfigDriftSQL_InsertDrift covers happy path and exec error.
func TestAgentConfigDriftSQL_InsertDrift(t *testing.T) {
	args := make([]interface{}, 8)
	for i := range args {
		args[i] = i
	}

	t.Run("happy", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO agent_config_drift`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := NewAgentConfigDriftSQL(db).InsertDrift(context.Background(), args...); err != nil {
			t.Fatalf("InsertDrift: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO agent_config_drift`).
			WillReturnError(errors.New("boom"))

		if err := NewAgentConfigDriftSQL(db).InsertDrift(context.Background(), args...); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentConfigDriftSQL_MarkDriftsChecking covers happy path and exec error.
func TestAgentConfigDriftSQL_MarkDriftsChecking(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_config_drift SET status = 'checking'`).
			WithArgs("agent-1", "wireguard").
			WillReturnResult(sqlmock.NewResult(0, 2))

		if err := NewAgentConfigDriftSQL(db).MarkDriftsChecking(context.Background(), "agent-1", "wireguard"); err != nil {
			t.Fatalf("MarkDriftsChecking: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_config_drift SET status = 'checking'`).
			WithArgs("agent-1", "wireguard").
			WillReturnError(errors.New("boom"))

		if err := NewAgentConfigDriftSQL(db).MarkDriftsChecking(context.Background(), "agent-1", "wireguard"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentConfigDriftSQL_MarkModuleDriftDetected covers happy path and error.
func TestAgentConfigDriftSQL_MarkModuleDriftDetected(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_config_modules SET status = 'drift_detected'`).
			WithArgs("agent-1", "wireguard").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAgentConfigDriftSQL(db).MarkModuleDriftDetected(context.Background(), "agent-1", "wireguard"); err != nil {
			t.Fatalf("MarkModuleDriftDetected: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_config_modules SET status = 'drift_detected'`).
			WithArgs("agent-1", "wireguard").
			WillReturnError(errors.New("boom"))

		if err := NewAgentConfigDriftSQL(db).MarkModuleDriftDetected(context.Background(), "agent-1", "wireguard"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentConfigDriftSQL_UpdateModuleAppliedState covers happy path and error.
func TestAgentConfigDriftSQL_UpdateModuleAppliedState(t *testing.T) {
	args := make([]interface{}, 7)
	for i := range args {
		args[i] = i
	}

	t.Run("happy", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_config_modules SET applied_state = \$1`).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAgentConfigDriftSQL(db).UpdateModuleAppliedState(context.Background(), args...); err != nil {
			t.Fatalf("UpdateModuleAppliedState: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_config_modules SET applied_state`).
			WillReturnError(errors.New("boom"))

		if err := NewAgentConfigDriftSQL(db).UpdateModuleAppliedState(context.Background(), args...); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentConfigDriftSQL_GetModuleVersion covers happy path and query error.
func TestAgentConfigDriftSQL_GetModuleVersion(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`SELECT module_version FROM agent_config_modules WHERE agent_id = \$1`).
			WithArgs("agent-1", "wireguard").
			WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(3))

		v, err := NewAgentConfigDriftSQL(db).GetModuleVersion(context.Background(), "agent-1", "wireguard")
		if err != nil {
			t.Fatalf("GetModuleVersion: %v", err)
		}
		if v != 3 {
			t.Errorf("v = %d, want 3", v)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newDriftMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`SELECT module_version FROM agent_config_modules`).
			WithArgs("agent-1", "wireguard").
			WillReturnError(sql.ErrNoRows)

		if _, err := NewAgentConfigDriftSQL(db).GetModuleVersion(context.Background(), "agent-1", "wireguard"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}
