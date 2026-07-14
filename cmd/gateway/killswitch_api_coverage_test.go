package main

// Coverage tests for the kill-switch HTTP handlers in killswitch_api.go.
//
// All handlers are driven via httptest + sqlmock; no real agent dispatch,
// network, or exec occurs. SendCommandToAgent is exercised only on its
// agent-not-found path (empty agents map -> ErrAgentNotFound), which is a pure
// in-memory map lookup -- it never reaches a live WebSocket. The DB-backed
// status read is mocked via the gateway connectionPool's sqlmock *sql.DB.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// ksCovGateway builds a Gateway whose connectionPool resolves to a mocked
// *sql.DB and whose agents map is empty (so SendCommandToAgent returns
// ErrAgentNotFound without touching a real connection).
func ksCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// ksCovBody marshals v to a JSON request body buffer.
func ksCovBody(t *testing.T, v interface{}) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return bytes.NewBuffer(b)
}

// ---------------------------------------------------------------------------
// HandleEnableKillSwitch
// ---------------------------------------------------------------------------

func TestKSCov_EnableKillSwitch_BadJSON(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable", bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestKSCov_EnableKillSwitch_MissingAgentID(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	body := ksCovBody(t, KillSwitchRequest{UserID: "u1"})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable", body)
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["message"] != "agent_id is required" {
		t.Fatalf("want agent_id message, got %v", resp["message"])
	}
}

func TestKSCov_EnableKillSwitch_AgentNotConnected(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	// Valid agent_id but no connected agent -> SendCommandToAgent returns
	// ErrAgentNotFound -> 500.
	body := ksCovBody(t, KillSwitchRequest{AgentID: "agent-x", ServerIP: "1.2.3.4"})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable", body)
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDisableKillSwitch
// ---------------------------------------------------------------------------

func TestKSCov_DisableKillSwitch_BadJSON(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/disable", bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestKSCov_DisableKillSwitch_MissingAgentID(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	body := ksCovBody(t, KillSwitchRequest{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/disable", body)
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestKSCov_DisableKillSwitch_AgentNotConnected(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	body := ksCovBody(t, KillSwitchRequest{AgentID: "agent-x"})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/disable", body)
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleGetKillSwitchStatus
// ---------------------------------------------------------------------------

func TestKSCov_GetKillSwitchStatus_MissingUserID(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/killswitch/status/", nil)
	r = mux.SetURLVars(r, map[string]string{"user_id": ""})
	w := httptest.NewRecorder()
	h.HandleGetKillSwitchStatus(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestKSCov_GetKillSwitchStatus_NoDB(t *testing.T) {
	t.Parallel()
	// connectionPool returns nil DB -> 500.
	g := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	h := NewKillSwitchHandler(g)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/killswitch/status/u1", nil)
	r = mux.SetURLVars(r, map[string]string{"user_id": "u1"})
	w := httptest.NewRecorder()
	h.HandleGetKillSwitchStatus(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestKSCov_GetKillSwitchStatus_OK(t *testing.T) {
	t.Parallel()
	g, mock := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	mock.ExpectQuery("SELECT COALESCE\\(kill_switch").
		WillReturnRows(sqlmock.NewRows([]string{"kill_switch"}).AddRow(true))

	r := httptest.NewRequest(http.MethodGet, "/api/v1/killswitch/status/u1", nil)
	r = mux.SetURLVars(r, map[string]string{"user_id": "u1"})
	w := httptest.NewRecorder()
	h.HandleGetKillSwitchStatus(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["success"] != true {
		t.Fatalf("want success=true, got %v", resp["success"])
	}
}

// TestKSCov_GetKillSwitchStatus_QueryError_Returns500 pins that an UNREADABLE
// kill-switch setting is reported as unknown, not as "off".
//
// This test previously asserted the opposite: a failed query defaulted
// killSwitch to false and still answered 200. That told the operator "this
// device is unprotected" when the gateway did not know that -- and, on the other
// side of the same coin, would have reported a protected device as unprotected.
// An error reading the state is not a reading of the state.
func TestKSCov_GetKillSwitchStatus_QueryError_Returns500(t *testing.T) {
	t.Parallel()
	g, mock := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	mock.ExpectQuery("SELECT COALESCE\\(kill_switch").
		WillReturnError(sqlmock.ErrCancelled)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/killswitch/status/u1", nil)
	r = mux.SetURLVars(r, map[string]string{"user_id": "u1"})
	w := httptest.NewRecorder()
	h.HandleGetKillSwitchStatus(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 for an unreadable setting, got %d (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), `"kill_switch":false`) {
		t.Errorf("an unreadable setting must not be reported as kill_switch=false: %s", w.Body.String())
	}
}

// TestKSCov_GetKillSwitchStatus_NoRows_ReportsFalse pins the other half: a user
// with no user_settings row genuinely HAS no kill switch, so false is the true
// answer and must NOT be escalated to an error. Trading the silent failure above
// for a false alarm here would be its own kind of lie.
func TestKSCov_GetKillSwitchStatus_NoRows_ReportsFalse(t *testing.T) {
	t.Parallel()
	g, mock := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	mock.ExpectQuery("SELECT COALESCE\\(kill_switch").
		WillReturnError(sql.ErrNoRows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/killswitch/status/u1", nil)
	r = mux.SetURLVars(r, map[string]string{"user_id": "u1"})
	w := httptest.NewRecorder()
	h.HandleGetKillSwitchStatus(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 for a user with no settings row, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"kill_switch":false`) {
		t.Errorf("expected kill_switch=false for a user with no settings row: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleToggleKillSwitch
// ---------------------------------------------------------------------------

func TestKSCov_ToggleKillSwitch_BadJSON(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/toggle", bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestKSCov_ToggleKillSwitch_MissingUserID(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	body := ksCovBody(t, KillSwitchToggleRequest{Enabled: true})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/toggle", body)
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestKSCov_ToggleKillSwitch_NoAgentConnected(t *testing.T) {
	t.Parallel()
	g, _ := ksCovGateway(t)
	h := NewKillSwitchHandler(g)
	// No connected agent -> GetFirstConnectedAgentID returns "" -> 503.
	body := ksCovBody(t, KillSwitchToggleRequest{UserID: "u1", Enabled: true})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/toggle", body)
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (%s)", w.Code, w.Body.String())
	}
}
