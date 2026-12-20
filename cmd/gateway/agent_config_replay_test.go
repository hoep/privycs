package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// Revert now re-sends the module's saved configuration: the module is looked
// up and its desired state read for the push.
func TestResolveDrift_RevertResendsModule(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)
	mock.ExpectExec("UPDATE agent_config_drift").
		WithArgs("reverted", "unknown", "", 7, "a1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT module_name FROM agent_config_drift`).WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"module_name"}).AddRow("firewall_config"))
	mock.ExpectQuery(`SELECT desired_state, module_version, auto_apply`).WithArgs("a1", "firewall_config").
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version", "auto_apply"}).AddRow([]byte(`{}`), 3, true))

	body, _ := json.Marshal(ResolveDriftRequest{Resolution: "reverted"})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "drift_id": "7"})
	w := httptest.NewRecorder()
	g.handleResolveDrift(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// On connect, stored in-memory modules are re-sent and modules the agent has
// none of are skipped.
func TestReplayAgentConfigOnConnect(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)
	mock.ExpectQuery(`SELECT module_version FROM agent_config_modules`).WithArgs("a1", "security_metrics_config").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(1))
	mock.ExpectQuery(`SELECT desired_state, module_version, auto_apply`).WithArgs("a1", "security_metrics_config").
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version", "auto_apply"}).AddRow([]byte(`{"enabled":true,"interval_sec":10}`), 1, true))
	mock.ExpectQuery(`SELECT module_version FROM agent_config_modules`).WithArgs("a1", "firewall_config").
		WillReturnError(errors.New("no rows"))
	mock.ExpectQuery(`FROM tcp_tunnels`).WillReturnRows(sqlmock.NewRows(ntCovTunnelColumns))

	g.ReplayAgentConfigOnConnect("a1")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
