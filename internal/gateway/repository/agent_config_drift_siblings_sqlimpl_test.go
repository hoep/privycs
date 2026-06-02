package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentConfigDriftSQL_GetAgentConfigModuleRow verifies the agent's
// desired-state poll binds (agent_id, module_name).
func TestAgentConfigDriftSQL_GetAgentConfigModuleRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM agent_config_modules\s+WHERE agent_id = \$1 AND module_name = \$2`).
		WithArgs("agent-1", "endpoint").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	var id int
	if err := NewAgentConfigDriftSQL(db).GetAgentConfigModuleRow(context.Background(), "agent-1", "endpoint").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigDriftSQL_TouchAgentLastSeen verifies the last_seen bump.
func TestAgentConfigDriftSQL_TouchAgentLastSeen(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE agent_configurations SET last_seen = NOW\(\) WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewAgentConfigDriftSQL(db).TouchAgentLastSeen(context.Background(), "agent-1"); err != nil {
		t.Fatalf("TouchAgentLastSeen: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigDriftSQL_InsertDriftItemBasic verifies the 8-column drift
// insert (distinct from InsertDrift).
func TestAgentConfigDriftSQL_InsertDriftItemBasic(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO agent_config_drift\s+\(agent_id, module_name, drift_type, resource_type, resource_path,\s+expected_value, actual_value, detected_at\)\s+VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7, \$8\)`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := []interface{}{"agent-1", "endpoint", "modified", "file", "/etc/x", "a", "b", "2026-06-02"}
	if err := NewAgentConfigDriftSQL(db).InsertDriftItemBasic(context.Background(), args...); err != nil {
		t.Fatalf("InsertDriftItemBasic: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigDriftSQL_SetModuleDriftDetectedAt verifies the drift flag
// uses the agent-reported timestamp ($1, not NOW()).
func TestAgentConfigDriftSQL_SetModuleDriftDetectedAt(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE agent_config_modules\s+SET status = 'drift_detected',\s+last_drift_check = \$1\s+WHERE agent_id = \$2 AND module_name = \$3`).
		WithArgs("2026-06-02", "agent-1", "endpoint").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewAgentConfigDriftSQL(db).SetModuleDriftDetectedAt(context.Background(), "2026-06-02", "agent-1", "endpoint")
	if err != nil {
		t.Fatalf("SetModuleDriftDetectedAt: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
