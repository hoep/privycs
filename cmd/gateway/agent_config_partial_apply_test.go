package main

import (
	"encoding/json"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// A partial apply (agent success + per-key error message) must persist the
// error list as apply_status_message, which the System Settings page parses
// to mark the failed sysctl keys. A clean apply keeps storing the status.
func TestCommitConfigToDatabase_StatusMessage(t *testing.T) {
	cases := []struct {
		name    string
		errMsg  string
		wantMsg string
	}{
		{"partial", "failed to apply some parameters: vm.swappiness: denied", "failed to apply some parameters: vm.swappiness: denied"},
		{"clean", "", "success"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, mock := newAdminMutateTestGateway(t)
			desired := json.RawMessage(`{"sysctl":{"vm.swappiness":"10"}}`)
			mock.ExpectBegin()
			mock.ExpectQuery(`SELECT module_version, desired_state\s+FROM agent_config_modules`).
				WithArgs("a1", "system_config").
				WillReturnRows(sqlmock.NewRows([]string{"module_version", "desired_state"}).AddRow(1, []byte(`{}`)))
			mock.ExpectExec(`UPDATE agent_config_modules`).
				WithArgs(2, desired, desired, "applied", tc.wantMsg, "a1", "system_config").
				WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec(`INSERT INTO agent_config_history`).
				WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit()

			ctx := &ConfigUpdateContext{AgentID: "a1", ModuleName: "system_config", ModuleVersion: 2, DesiredState: desired, UserEmail: "admin"}
			resp := &ConfigUpdateResponse{Success: true, ApplyStatus: "success", Error: tc.errMsg, ActualState: desired}
			if err := g.commitConfigToDatabase(ctx, resp); err != nil {
				t.Fatalf("commitConfigToDatabase: %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("expectations: %v", err)
			}
		})
	}
}
