package main

// Characterization tests for agent_config_report.go. These pin the
// CURRENT observable behavior (HTTP status + key response-body facts)
// of the DB-touching branches that the existing
// agent_config_report_test.go does NOT cover:
//
//   - happy path (UPDATE ok + INSERT ok)            -> 200 success body
//   - updateAgentActualState DB error               -> 500
//   - logAgentApplyAction DB error (update ok)      -> STILL 200 (logging
//     is intentionally best-effort / secondary)
//   - apply_status != "success" path through both
//     updateAgentActualState (status message branch) and
//     logAgentApplyAction (error_message extraction branch)
//   - UPDATE affects 0 rows (module not found)      -> STILL 200 (warning
//     logged, no error returned)
//
// They are intended as a refactor safety net; they assert behavior as it
// is today, NOT as it "should" be.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// newConfigReportTestGateway builds a Gateway whose dbManager is backed by
// a sqlmock connection so the handler's ExecContext calls can be driven.
func newConfigReportTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
		agents: map[string]*AgentConnection{},
	}, mock
}

// configReportRequest issues the handler with the given request body and
// the supplied URL agent_id, returning the recorder.
func configReportRequest(t *testing.T, gw *Gateway, urlAgentID string, req ReportActualStateRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	r := httptest.NewRequest(http.MethodPost,
		"/api/v1/agents/"+urlAgentID+"/config/report", bytes.NewReader(body))
	r = withAgentID(t, r, urlAgentID)
	w := httptest.NewRecorder()
	gw.handleAgentConfigReport(w, r)
	return w
}

// ============================================================================
// handleAgentConfigReport -- DB-touching branches
// ============================================================================

// Happy path: both the UPDATE (agent_config_modules) and the INSERT
// (agent_apply_actions) succeed -> 200 with success=true body.
func TestGateway_handleAgentConfigReport_Char_HappyPathReturns200(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_modules").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := ReportActualStateRequest{
		AgentID:         "agent-x",
		ModuleName:      "wireguard",
		ApplyStatus:     "success",
		ActualState:     json.RawMessage(`{"k":"v"}`),
		ChangesApplied:  json.RawMessage(`{"changed":true}`),
		ApplyDurationMS: 42,
	}
	w := configReportRequest(t, gw, "agent-x", req)

	if w.Code != http.StatusOK {
		t.Fatalf("happy path should return 200, got %d (body=%s)", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response body: %v (raw=%s)", err, w.Body.String())
	}
	if resp["success"] != true {
		t.Errorf("expected success=true, got %v", resp["success"])
	}
	if resp["message"] != "Actual state report received and processed" {
		t.Errorf("unexpected message: %v", resp["message"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// Non-success apply_status drives the "Failed to apply" status-message
// branch in updateAgentActualState AND the error_message-extraction branch
// in logAgentApplyAction. Both DB ops still succeed -> 200.
func TestGateway_handleAgentConfigReport_Char_FailedApplyStatusStillReturns200(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_modules").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := ReportActualStateRequest{
		AgentID:        "agent-x",
		ModuleName:     "wireguard",
		ApplyStatus:    "failed", // != "success"
		ActualState:    json.RawMessage(`{}`),
		ChangesApplied: json.RawMessage(`{"error_message":"boom"}`),
	}
	w := configReportRequest(t, gw, "agent-x", req)

	if w.Code != http.StatusOK {
		t.Fatalf("failed-apply-status path should still return 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if resp["success"] != true {
		t.Errorf("expected success=true, got %v", resp["success"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// UPDATE affecting 0 rows (module not found for this agent) is treated as
// a non-error: a warning is logged but the handler proceeds and returns
// 200. This pins the rowsAffected==0 branch of updateAgentActualState.
func TestGateway_handleAgentConfigReport_Char_NoRowsUpdatedStillReturns200(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_modules").
		WillReturnResult(sqlmock.NewResult(0, 0)) // 0 rows affected
	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := ReportActualStateRequest{
		AgentID:        "agent-x",
		ModuleName:     "nonexistent-module",
		ApplyStatus:    "success",
		ActualState:    json.RawMessage(`{}`),
		ChangesApplied: json.RawMessage(`{}`),
	}
	w := configReportRequest(t, gw, "agent-x", req)

	if w.Code != http.StatusOK {
		t.Fatalf("0-rows-updated path should still return 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// updateAgentActualState DB error -> handler returns 500 and does NOT
// proceed to the INSERT.
func TestGateway_handleAgentConfigReport_Char_UpdateDBErrorReturns500(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_modules").
		WillReturnError(errors.New("update boom"))
	// No INSERT expectation: the handler must bail out before logging.

	req := ReportActualStateRequest{
		AgentID:        "agent-x",
		ModuleName:     "wireguard",
		ApplyStatus:    "success",
		ActualState:    json.RawMessage(`{}`),
		ChangesApplied: json.RawMessage(`{}`),
	}
	w := configReportRequest(t, gw, "agent-x", req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("update DB error should return 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// logAgentApplyAction DB error after a successful UPDATE is intentionally
// swallowed ("logging is secondary") -> handler STILL returns 200 with the
// success body. This pins the best-effort logging contract.
func TestGateway_handleAgentConfigReport_Char_LogActionDBErrorStillReturns200(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	mock.ExpectExec("UPDATE agent_config_modules").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WillReturnError(errors.New("insert boom"))

	req := ReportActualStateRequest{
		AgentID:        "agent-x",
		ModuleName:     "wireguard",
		ApplyStatus:    "success",
		ActualState:    json.RawMessage(`{}`),
		ChangesApplied: json.RawMessage(`{}`),
	}
	w := configReportRequest(t, gw, "agent-x", req)

	if w.Code != http.StatusOK {
		t.Fatalf("log-action DB error should still return 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if resp["success"] != true {
		t.Errorf("expected success=true even when apply-action logging fails, got %v", resp["success"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// ============================================================================
// updateAgentActualState -- direct unit-level pin of the status-message
// branch + error propagation (independent of the HTTP handler).
// ============================================================================

func TestGateway_updateAgentActualState_Char_SuccessStatusMessage(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	// apply_status_message ($3) must be "Successfully applied" for a
	// "success" status.
	mock.ExpectExec("UPDATE agent_config_modules").
		WithArgs(
			sqlmock.AnyArg(), // applied_state
			"success",        // status
			"Successfully applied",
			sqlmock.AnyArg(), // last_applied_at
			sqlmock.AnyArg(), // updated_at
			"agent-x",        // agent_id
			"wireguard",      // module_name
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := &ReportActualStateRequest{
		AgentID:     "agent-x",
		ModuleName:  "wireguard",
		ApplyStatus: "success",
		ActualState: json.RawMessage(`{}`),
	}
	if err := gw.updateAgentActualState(req); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

func TestGateway_updateAgentActualState_Char_FailureStatusMessage(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	// Non-"success" status -> apply_status_message must be "Failed to apply".
	mock.ExpectExec("UPDATE agent_config_modules").
		WithArgs(
			sqlmock.AnyArg(),
			"error",
			"Failed to apply",
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			"agent-x",
			"wireguard",
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := &ReportActualStateRequest{
		AgentID:     "agent-x",
		ModuleName:  "wireguard",
		ApplyStatus: "error",
		ActualState: json.RawMessage(`{}`),
	}
	if err := gw.updateAgentActualState(req); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

func TestGateway_updateAgentActualState_Char_DBErrorPropagates(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	wantErr := errors.New("db down")
	mock.ExpectExec("UPDATE agent_config_modules").WillReturnError(wantErr)

	req := &ReportActualStateRequest{
		AgentID:     "agent-x",
		ModuleName:  "wireguard",
		ApplyStatus: "success",
		ActualState: json.RawMessage(`{}`),
	}
	err := gw.updateAgentActualState(req)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected propagated db error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// ============================================================================
// logAgentApplyAction -- direct pin of the error_message defaulting branch.
// ============================================================================

// When apply_status != "success" and changes_made carries no
// "error_message", the code defaults error_message ($7) to
// "Apply failed - see agent logs".
func TestGateway_logAgentApplyAction_Char_DefaultErrorMessageWhenNoneProvided(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WithArgs(
			"agent-x",                       // agent_id
			"wireguard",                     // module_name
			"apply_config",                  // action_type
			"error",                         // action_status
			sqlmock.AnyArg(),                // changes_applied
			0,                               // execution_time_ms
			"Apply failed - see agent logs", // error_message default
			"gateway",                       // triggered_by
			sqlmock.AnyArg(),                // started_at
			sqlmock.AnyArg(),                // completed_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := &ReportActualStateRequest{
		AgentID:        "agent-x",
		ModuleName:     "wireguard",
		ApplyStatus:    "error",
		ChangesApplied: json.RawMessage(`{}`), // no error_message key
	}
	if err := gw.logAgentApplyAction(req); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// When apply_status != "success" and changes_made DOES carry an
// "error_message" string, that value is used verbatim for $7.
func TestGateway_logAgentApplyAction_Char_ExtractedErrorMessage(t *testing.T) {
	gw, mock := newConfigReportTestGateway(t)

	mock.ExpectExec("INSERT INTO agent_apply_actions").
		WithArgs(
			"agent-x",
			"wireguard",
			"apply_config",
			"error",
			sqlmock.AnyArg(),
			0,
			"explicit failure detail", // extracted from changes_made
			"gateway",
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := &ReportActualStateRequest{
		AgentID:        "agent-x",
		ModuleName:     "wireguard",
		ApplyStatus:    "error",
		ChangesApplied: json.RawMessage(`{"error_message":"explicit failure detail"}`),
	}
	if err := gw.logAgentApplyAction(req); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// ensure the database/sql import is referenced even if future edits drop
// the only current consumer (keeps the file self-documenting about the
// driver it targets).
var _ = sql.ErrNoRows
