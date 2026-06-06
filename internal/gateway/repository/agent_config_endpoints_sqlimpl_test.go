package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentConfigEndpointsSQL_GetEndpointModuleDesiredStateRow verifies the
// shared desired-state lookup.
func TestAgentConfigEndpointsSQL_GetEndpointModuleDesiredStateRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM agent_config_modules\s+WHERE agent_id = \$1 AND module_name = 'endpoint'`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow(`{"managed_by_gateway":true}`))

	var state string
	if err := NewAgentConfigEndpointsSQL(db).GetEndpointModuleDesiredStateRow(context.Background(), "agent-1").Scan(&state); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if state == "" {
		t.Errorf("empty state")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigEndpointsSQL_UpdateAgentEndpoints verifies the 9-param
// endpoint/DNS write.
func TestAgentConfigEndpointsSQL_UpdateAgentEndpoints(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE agent_configurations\s+SET public_ipv4 = \$1`).
		WithArgs("1.2.3.4", "", "host.example", "ipv4", "10.0.0.8", "", "", "", "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewAgentConfigEndpointsSQL(db).UpdateAgentEndpoints(context.Background(),
		"1.2.3.4", "", "host.example", "ipv4", "10.0.0.8", "", "", "", "agent-1")
	if err != nil {
		t.Fatalf("UpdateAgentEndpoints: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigEndpointsSQL_InsertSystemActivityEvent verifies the 11-arg
// audit insert (12th column is NOW()).
func TestAgentConfigEndpointsSQL_InsertSystemActivityEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO system_activity_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := []interface{}{"evt-1", "endpoint_config_updated", "admin", "system", "Admin",
		"agent", "agent-1", "agent-1", "IPv4: 1.2.3.4", "info", true}
	if err := NewAgentConfigEndpointsSQL(db).InsertSystemActivityEvent(context.Background(), args...); err != nil {
		t.Fatalf("InsertSystemActivityEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentConfigEndpointsSQL_ListConfigModulesWithAppliedStateRows verifies the
// applied-state baseline list binds the agent id.
func TestAgentConfigEndpointsSQL_ListConfigModulesWithAppliedStateRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT module_name, applied_state\s+FROM agent_config_modules\s+WHERE agent_id = \$1 AND applied_state IS NOT NULL`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"module_name", "applied_state"}).AddRow("dns", []byte(`{}`)))

	rows, err := NewAgentConfigEndpointsSQL(db).ListConfigModulesWithAppliedStateRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("ListConfigModulesWithAppliedStateRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
