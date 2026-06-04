package main

// Characterization tests for cmd/gateway/agent_config_admin_mutate.go.
//
// These tests pin the CURRENT observable behavior (HTTP status code + key
// response-body facts) of every handler/branch in the target file, to act as a
// safety net before a future refactor. They intentionally do NOT assert any
// "desired" behavior -- only what the code does today.
//
// Notes on un-triggerable / convergent branches:
//   - handleUpdateAgentConfig: with an empty g.agents map,
//     notifyAgentConfigUpdatedPending always returns "agent not connected", so
//     BOTH the ErrNoRows path and the found-version path converge on the
//     500 "Failed to send config to agent" branch. The WS-confirmation happy
//     path (2xx) is therefore unreachable here and is documented, not asserted.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// newAdminMutateTestGateway builds a Gateway backed by sqlmock. Uniquely named
// to avoid collisions with other test helpers in package main.
func newAdminMutateTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager:            &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:               map[string]*AgentConnection{},
		pendingConfigUpdates: map[string]*ConfigUpdateContext{},
	}, mock
}

// bodyContains reports whether the recorded response body contains substr.
func bodyContains(w *httptest.ResponseRecorder, substr string) bool {
	return bytes.Contains(w.Body.Bytes(), []byte(substr))
}

// ---------------------------------------------------------------------------
// handleUpdateAgentConfig
// ---------------------------------------------------------------------------

func TestAgentConfigAdminMutate_UpdateAgentConfig_BadJSON(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/a1/config/wireguard", bytes.NewReader([]byte("{not-json")))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "wireguard"})
	w := httptest.NewRecorder()

	g.handleUpdateAgentConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Invalid request body") {
		t.Errorf("expected body to mention 'Invalid request body', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unexpected DB interaction on bad-JSON path: %v", err)
	}
}

// Version query returns a real DB error (not ErrNoRows) -> 500.
func TestAgentConfigAdminMutate_UpdateAgentConfig_VersionQueryError(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "wireguard").
		WillReturnError(sql.ErrConnDone)

	body, _ := json.Marshal(UpdateConfigRequest{DesiredState: json.RawMessage(`{"k":"v"}`)})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/a1/config/wireguard", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "wireguard"})
	w := httptest.NewRecorder()

	g.handleUpdateAgentConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to query module version") {
		t.Errorf("expected 'Failed to query module version', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Version found, but agent not connected (empty agents map) -> the WS push
// fails and the handler returns 500 "Failed to send config to agent".
func TestAgentConfigAdminMutate_UpdateAgentConfig_AgentNotConnected(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(5))

	body, _ := json.Marshal(UpdateConfigRequest{DesiredState: json.RawMessage(`{"k":"v"}`)})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/a1/config/wireguard", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "wireguard"})
	w := httptest.NewRecorder()

	g.handleUpdateAgentConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to send config to agent") {
		t.Errorf("expected 'Failed to send config to agent', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// ErrNoRows on the version query (new module, newVersion=1) also converges on
// the agent-not-connected 500 with an empty agents map.
func TestAgentConfigAdminMutate_UpdateAgentConfig_NoRowsThenAgentNotConnected(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "newmod").
		WillReturnError(sql.ErrNoRows)

	body, _ := json.Marshal(UpdateConfigRequest{DesiredState: json.RawMessage(`{"k":"v"}`)})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/a1/config/newmod", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "newmod"})
	w := httptest.NewRecorder()

	g.handleUpdateAgentConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to send config to agent") {
		t.Errorf("expected 'Failed to send config to agent', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleResolveDrift
// ---------------------------------------------------------------------------

func TestAgentConfigAdminMutate_ResolveDrift_InvalidDriftID(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/drift/abc/resolve", bytes.NewReader([]byte(`{}`)))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "drift_id": "abc"})
	w := httptest.NewRecorder()

	g.handleResolveDrift(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Invalid drift ID") {
		t.Errorf("expected 'Invalid drift ID', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unexpected DB interaction: %v", err)
	}
}

func TestAgentConfigAdminMutate_ResolveDrift_BadJSON(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/drift/7/resolve", bytes.NewReader([]byte("{bad")))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "drift_id": "7"})
	w := httptest.NewRecorder()

	g.handleResolveDrift(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Invalid request body") {
		t.Errorf("expected 'Invalid request body', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unexpected DB interaction: %v", err)
	}
}

func TestAgentConfigAdminMutate_ResolveDrift_UpdateError(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_drift").
		WithArgs("noted", "admin", "", 7, "a1").
		WillReturnError(sql.ErrConnDone)

	body, _ := json.Marshal(ResolveDriftRequest{Resolution: "noted"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/drift/7/resolve", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "drift_id": "7"})
	w := httptest.NewRecorder()

	g.handleResolveDrift(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to resolve drift") {
		t.Errorf("expected 'Failed to resolve drift', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Happy path with a resolution other than accepted_update_desired -> single
// UPDATE, 200, success message.
func TestAgentConfigAdminMutate_ResolveDrift_HappyPlain(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_drift").
		WithArgs("ignored", "admin", "some notes", 7, "a1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	body, _ := json.Marshal(ResolveDriftRequest{Resolution: "ignored", Notes: "some notes"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/drift/7/resolve", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "drift_id": "7"})
	w := httptest.NewRecorder()

	g.handleResolveDrift(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Drift resolved successfully") {
		t.Errorf("expected 'Drift resolved successfully', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Happy path with resolution == accepted_update_desired -> UPDATE then a
// follow-up SELECT for drift details. The follow-up SELECT result is only
// logged; status stays 200 regardless. Here the SELECT succeeds.
func TestAgentConfigAdminMutate_ResolveDrift_HappyAcceptedUpdateDesired(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_drift").
		WithArgs("accepted_update_desired", "admin", "", 7, "a1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("FROM agent_config_drift").
		WithArgs(7).
		WillReturnRows(
			sqlmock.NewRows([]string{"agent_id", "module_name", "actual_value"}).
				AddRow("a1", "wireguard", []byte(`{"x":1}`)),
		)
	// accepted_update_desired now merges actual_value into the module's
	// desired_state.
	mock.ExpectExec("UPDATE agent_config_modules").
		WithArgs([]byte(`{"x":1}`), "a1", "wireguard").
		WillReturnResult(sqlmock.NewResult(0, 1))

	body, _ := json.Marshal(ResolveDriftRequest{Resolution: "accepted_update_desired"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/drift/7/resolve", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "drift_id": "7"})
	w := httptest.NewRecorder()

	g.handleResolveDrift(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Drift resolved successfully") {
		t.Errorf("expected 'Drift resolved successfully', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// A resolve against a non-existent drift id+agent updates 0 rows and now
// returns 404 (previously returned a misleading 200 success).
func TestAgentConfigAdminMutate_ResolveDrift_NotFound_404(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_drift").
		WithArgs("ignored", "admin", "", 9999, "a1").
		WillReturnResult(sqlmock.NewResult(0, 0)) // no row matched

	body, _ := json.Marshal(ResolveDriftRequest{Resolution: "ignored"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/drift/9999/resolve", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "drift_id": "9999"})
	w := httptest.NewRecorder()

	g.handleResolveDrift(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown drift, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Drift not found") {
		t.Errorf("expected 'Drift not found', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// accepted_update_desired but the follow-up SELECT errors: handler only logs
// the error and still returns 200.
func TestAgentConfigAdminMutate_ResolveDrift_AcceptedDetailQueryError(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_drift").
		WithArgs("accepted_update_desired", "admin", "", 7, "a1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("FROM agent_config_drift").
		WithArgs(7).
		WillReturnError(sql.ErrConnDone)

	body, _ := json.Marshal(ResolveDriftRequest{Resolution: "accepted_update_desired"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/drift/7/resolve", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "drift_id": "7"})
	w := httptest.NewRecorder()

	g.handleResolveDrift(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 (detail-query error only logged), got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Drift resolved successfully") {
		t.Errorf("expected 'Drift resolved successfully', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleRollbackConfig
// ---------------------------------------------------------------------------

func TestAgentConfigAdminMutate_RollbackConfig_BadJSON(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/rollback", bytes.NewReader([]byte("{nope")))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleRollbackConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Invalid request body") {
		t.Errorf("expected 'Invalid request body', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unexpected DB interaction: %v", err)
	}
}

// Historical version not found -> 404.
func TestAgentConfigAdminMutate_RollbackConfig_HistoricalNotFound(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_history").
		WithArgs("a1", "wireguard", 3).
		WillReturnError(sql.ErrNoRows)

	body, _ := json.Marshal(RollbackConfigRequest{ModuleName: "wireguard", TargetVersion: 3})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/rollback", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleRollbackConfig(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Historical version not found") {
		t.Errorf("expected 'Historical version not found', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Historical version query errors (non-ErrNoRows) -> 500.
func TestAgentConfigAdminMutate_RollbackConfig_HistoricalQueryError(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_history").
		WithArgs("a1", "wireguard", 3).
		WillReturnError(sql.ErrConnDone)

	body, _ := json.Marshal(RollbackConfigRequest{ModuleName: "wireguard", TargetVersion: 3})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/rollback", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleRollbackConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to query historical state") {
		t.Errorf("expected 'Failed to query historical state', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Historical found, then the current-version query (inside tx) errors -> 500.
func TestAgentConfigAdminMutate_RollbackConfig_CurrentVersionError(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_history").
		WithArgs("a1", "wireguard", 3).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow([]byte(`{"old":true}`)))
	mock.ExpectBegin()
	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "wireguard").
		WillReturnError(sql.ErrConnDone)
	mock.ExpectRollback()

	body, _ := json.Marshal(RollbackConfigRequest{ModuleName: "wireguard", TargetVersion: 3})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/rollback", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleRollbackConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to query current version") {
		t.Errorf("expected 'Failed to query current version', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Insert-history exec errors -> 500.
func TestAgentConfigAdminMutate_RollbackConfig_InsertHistoryError(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_history").
		WithArgs("a1", "wireguard", 3).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow([]byte(`{"old":true}`)))
	mock.ExpectBegin()
	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(4))
	mock.ExpectExec("INSERT INTO agent_config_history").
		WillReturnError(sql.ErrConnDone)
	mock.ExpectRollback()

	body, _ := json.Marshal(RollbackConfigRequest{ModuleName: "wireguard", TargetVersion: 3})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/rollback", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleRollbackConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to insert rollback history") {
		t.Errorf("expected 'Failed to insert rollback history', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Update-module exec errors -> 500.
func TestAgentConfigAdminMutate_RollbackConfig_UpdateModuleError(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_history").
		WithArgs("a1", "wireguard", 3).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow([]byte(`{"old":true}`)))
	mock.ExpectBegin()
	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(4))
	mock.ExpectExec("INSERT INTO agent_config_history").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE agent_config_modules").
		WillReturnError(sql.ErrConnDone)
	mock.ExpectRollback()

	body, _ := json.Marshal(RollbackConfigRequest{ModuleName: "wireguard", TargetVersion: 3})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/rollback", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleRollbackConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to update module for rollback") {
		t.Errorf("expected 'Failed to update module for rollback', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Commit errors -> 500.
func TestAgentConfigAdminMutate_RollbackConfig_CommitError(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_history").
		WithArgs("a1", "wireguard", 3).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow([]byte(`{"old":true}`)))
	mock.ExpectBegin()
	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(4))
	mock.ExpectExec("INSERT INTO agent_config_history").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE agent_config_modules").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit().WillReturnError(sql.ErrConnDone)

	body, _ := json.Marshal(RollbackConfigRequest{ModuleName: "wireguard", TargetVersion: 3})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/rollback", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleRollbackConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bodyContains(w, "Failed to commit rollback") {
		t.Errorf("expected 'Failed to commit rollback', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// Full happy path: historical found, tx succeeds and commits, then
// notifyAgentConfigUpdated runs a follow-up SELECT on agent_config_modules
// (with an empty agents map the WS push is a no-op). Expect 200 + new version.
func TestAgentConfigAdminMutate_RollbackConfig_Happy(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)

	mock.ExpectQuery("FROM agent_config_history").
		WithArgs("a1", "wireguard", 3).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow([]byte(`{"old":true}`)))
	mock.ExpectBegin()
	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(4))
	mock.ExpectExec("INSERT INTO agent_config_history").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE agent_config_modules").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	// notifyAgentConfigUpdated follow-up read (result only used to build the
	// WS message; with no connected agents nothing is sent).
	mock.ExpectQuery("FROM agent_config_modules").
		WithArgs("a1", "wireguard").
		WillReturnRows(
			sqlmock.NewRows([]string{"desired_state", "module_version", "auto_apply"}).
				AddRow([]byte(`{"old":true}`), 5, false),
		)

	body, _ := json.Marshal(RollbackConfigRequest{ModuleName: "wireguard", TargetVersion: 3, Reason: "revert"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/a1/rollback", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleRollbackConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v (body=%s)", err, w.Body.String())
	}
	if resp["success"] != true {
		t.Errorf("expected success=true, got %v", resp["success"])
	}
	// newVersion = currentVersion(4) + 1 = 5
	if mv, ok := resp["module_version"].(float64); !ok || mv != 5 {
		t.Errorf("expected module_version=5, got %v", resp["module_version"])
	}
	if !bodyContains(w, "Rolled back to version 3") {
		t.Errorf("expected 'Rolled back to version 3', got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}
