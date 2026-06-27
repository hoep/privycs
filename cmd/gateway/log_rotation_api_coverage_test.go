package main

// Coverage tests for the log-rotation HTTP handlers in log_rotation_api.go.
//
// All tests drive the LogRotationAPIHandler via httptest + sqlmock only; no
// real database, network, agent WebSocket, or shell-out is touched. The
// handler is constructed with a nil gateway so the WebSocket sync goroutine
// (`go h.syncConfigToAgent(...)`) is never spawned -- only the reachable
// validation, DB-error and happy-path branches are exercised.
//
// Helper/test names use the unique "lrac" prefix to avoid clashing with the
// shared helpers (newHandlerCovGateway, covWithClaims, newSQLMockDBManager).

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// lracNewHandler builds a LogRotationAPIHandler backed by a mocked *sql.DB.
// gateway is nil on purpose: every handler guards the WebSocket sync with
// `if h.gateway != nil`, so no goroutine/ticker is started.
func lracNewHandler(t *testing.T) (*LogRotationAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	getDB := func() *sql.DB { return db }
	return &LogRotationAPIHandler{
		getDB:   getDB,
		repo:    NewLogRotationRepository(db),
		gateway: nil,
	}, mock
}

func lracDecode(t *testing.T, rr *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("response body not JSON: %v (body=%q)", err, rr.Body.String())
	}
	return body
}

func lracReq(method, agentID string, body []byte) *http.Request {
	// Use a constant, always-valid path; the agent_id (which may contain
	// characters invalid in a URL) is supplied via mux vars only.
	var r *http.Request
	if body == nil {
		r = httptest.NewRequest(method, "/api/v1/sites/x/log-rotation", nil)
	} else {
		r = httptest.NewRequest(method, "/api/v1/sites/x/log-rotation", bytes.NewBuffer(body))
	}
	return mux.SetURLVars(r, map[string]string{"agent_id": agentID})
}

// ---------------------------------------------------------------------------
// HandleGetLogRotationConfig
// ---------------------------------------------------------------------------

func TestLRACGetMissingAgentID(t *testing.T) {
	h, _ := lracNewHandler(t)
	rr := httptest.NewRecorder()
	h.HandleGetLogRotationConfig(rr, lracReq(http.MethodGet, "", nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	if lracDecode(t, rr)["success"] != false {
		t.Fatalf("expected success=false")
	}
}

func TestLRACGetInvalidAgentID(t *testing.T) {
	h, _ := lracNewHandler(t)
	rr := httptest.NewRecorder()
	// space is not a valid agent-id char
	h.HandleGetLogRotationConfig(rr, lracReq(http.MethodGet, "bad id!", nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestLRACGetDBError(t *testing.T) {
	h, mock := lracNewHandler(t)
	mock.ExpectQuery(`SELECT desired_state, module_version`).
		WithArgs("agent-1", logRotationModuleName).
		WillReturnError(sqlmock.ErrCancelled)

	rr := httptest.NewRecorder()
	h.HandleGetLogRotationConfig(rr, lracReq(http.MethodGet, "agent-1", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestLRACGetReturnsDefaultWhenNoConfig(t *testing.T) {
	h, mock := lracNewHandler(t)
	// GetLogRotationConfig -> ErrNoRows => returns (nil, nil) => default used
	mock.ExpectQuery(`SELECT desired_state, module_version`).
		WithArgs("agent-2", logRotationModuleName).
		WillReturnError(sql.ErrNoRows)
	// GetSyncStatus -> ErrNoRows => returns ("", nil)
	mock.ExpectQuery(`SELECT status FROM agent_config_modules`).
		WithArgs("agent-2", logRotationModuleName).
		WillReturnError(sql.ErrNoRows)

	rr := httptest.NewRecorder()
	h.HandleGetLogRotationConfig(rr, lracReq(http.MethodGet, "agent-2", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rr.Code, rr.Body.String())
	}
	body := lracDecode(t, rr)
	if body["success"] != true {
		t.Fatalf("expected success=true")
	}
	if body["config"] == nil {
		t.Fatalf("expected default config in response")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestLRACGetSuccessWithStoredConfig(t *testing.T) {
	h, mock := lracNewHandler(t)
	desired, _ := json.Marshal(DefaultLogRotationConfig())
	mock.ExpectQuery(`SELECT desired_state, module_version`).
		WithArgs("agent-3", logRotationModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow(desired, 5))
	mock.ExpectQuery(`SELECT status FROM agent_config_modules`).
		WithArgs("agent-3", logRotationModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("applied"))

	rr := httptest.NewRecorder()
	h.HandleGetLogRotationConfig(rr, lracReq(http.MethodGet, "agent-3", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rr.Code, rr.Body.String())
	}
	body := lracDecode(t, rr)
	if body["sync_status"] != "synced" {
		t.Fatalf("expected sync_status=synced, got %v", body["sync_status"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateLogRotationConfig
// ---------------------------------------------------------------------------

func TestLRACUpdateMissingAgentID(t *testing.T) {
	h, _ := lracNewHandler(t)
	rr := httptest.NewRecorder()
	h.HandleUpdateLogRotationConfig(rr, lracReq(http.MethodPut, "", []byte(`{}`)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestLRACUpdateBadBody(t *testing.T) {
	h, _ := lracNewHandler(t)
	rr := httptest.NewRecorder()
	h.HandleUpdateLogRotationConfig(rr, lracReq(http.MethodPut, "agent-1", []byte("{not json")))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestLRACUpdateInvalidServiceConfig(t *testing.T) {
	h, _ := lracNewHandler(t)
	// enabled crowdsec config with an invalid frequency fails Validate()
	body := []byte(`{"crowdsec":{"enabled":true,"frequency":"hourly","retention_days":30}}`)
	rr := httptest.NewRecorder()
	h.HandleUpdateLogRotationConfig(rr, lracReq(http.MethodPut, "agent-1", body))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", rr.Code, rr.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteLogRotationConfig
// ---------------------------------------------------------------------------

func TestLRACDeleteInvalidAgentID(t *testing.T) {
	h, _ := lracNewHandler(t)
	rr := httptest.NewRecorder()
	h.HandleDeleteLogRotationConfig(rr, lracReq(http.MethodDelete, "bad id!", nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestLRACDeleteNotFound(t *testing.T) {
	h, mock := lracNewHandler(t)
	// DELETE affects 0 rows => repo returns "not found" error => handler 500
	mock.ExpectExec(`DELETE FROM agent_config_modules`).
		WithArgs("agent-1", logRotationModuleName).
		WillReturnResult(sqlmock.NewResult(0, 0))

	rr := httptest.NewRecorder()
	h.HandleDeleteLogRotationConfig(rr, lracReq(http.MethodDelete, "agent-1", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestLRACDeleteSuccess(t *testing.T) {
	h, mock := lracNewHandler(t)
	mock.ExpectExec(`DELETE FROM agent_config_modules`).
		WithArgs("agent-1", logRotationModuleName).
		WillReturnResult(sqlmock.NewResult(0, 1))

	rr := httptest.NewRecorder()
	h.HandleDeleteLogRotationConfig(rr, lracReq(http.MethodDelete, "agent-1", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rr.Code, rr.Body.String())
	}
	if lracDecode(t, rr)["success"] != true {
		t.Fatalf("expected success=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleSyncLogRotationConfig
// ---------------------------------------------------------------------------

func TestLRACSyncMissingAgentID(t *testing.T) {
	h, _ := lracNewHandler(t)
	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/sites//log-rotation/sync", nil)
	r = mux.SetURLVars(r, map[string]string{"agent_id": ""})
	h.HandleSyncLogRotationConfig(rr, r)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestLRACSyncConfigNotFound(t *testing.T) {
	h, mock := lracNewHandler(t)
	// GetLogRotationConfig -> ErrNoRows => (nil, nil) => handler 404
	mock.ExpectQuery(`SELECT desired_state, module_version`).
		WithArgs("agent-9", logRotationModuleName).
		WillReturnError(sql.ErrNoRows)

	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/sites/agent-9/log-rotation/sync", nil)
	r = mux.SetURLVars(r, map[string]string{"agent_id": "agent-9"})
	h.HandleSyncLogRotationConfig(rr, r)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleGetLogRotationStatus
// ---------------------------------------------------------------------------

func TestLRACStatusInvalidAgentID(t *testing.T) {
	h, _ := lracNewHandler(t)
	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/sites/x/log-rotation/status", nil)
	r = mux.SetURLVars(r, map[string]string{"agent_id": "bad id"})
	h.HandleGetLogRotationStatus(rr, r)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestLRACStatusConfigDBError(t *testing.T) {
	h, mock := lracNewHandler(t)
	mock.ExpectQuery(`SELECT desired_state, module_version`).
		WithArgs("agent-7", logRotationModuleName).
		WillReturnError(sqlmock.ErrCancelled)

	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/sites/agent-7/log-rotation/status", nil)
	r = mux.SetURLVars(r, map[string]string{"agent_id": "agent-7"})
	h.HandleGetLogRotationStatus(rr, r)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestLRACStatusSuccess(t *testing.T) {
	h, mock := lracNewHandler(t)
	desired, _ := json.Marshal(DefaultLogRotationConfig())
	mock.ExpectQuery(`SELECT desired_state, module_version`).
		WithArgs("agent-8", logRotationModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow(desired, 2))
	// GetAppliedLogRotationConfig -> ErrNoRows => (nil, nil)
	mock.ExpectQuery(`SELECT applied_state, module_version`).
		WithArgs("agent-8", logRotationModuleName).
		WillReturnError(sql.ErrNoRows)

	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/sites/agent-8/log-rotation/status", nil)
	r = mux.SetURLVars(r, map[string]string{"agent_id": "agent-8"})
	h.HandleGetLogRotationStatus(rr, r)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rr.Code, rr.Body.String())
	}
	if lracDecode(t, rr)["success"] != true {
		t.Fatalf("expected success=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}
