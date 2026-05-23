package main

// Tests for agent_overlay_config_api.go -- all 3 funcs 0%% -> covered.
// Uses the gwWithMockDB helper from aggregation_config_api_test.go.
//
// sendOverlayConfigToAgent gets only the not-connected branch (the
// connected branch needs a real *websocket.Conn).

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// withAgentID wraps an http.Request with a mux route variable so the
// vars["agent_id"] lookup in the handler resolves to the supplied value.
func withAgentID(t *testing.T, r *http.Request, agentID string) *http.Request {
	t.Helper()
	r = mux.SetURLVars(r, map[string]string{"agent_id": agentID})
	return r
}

// ============================================================================
// handleGetAgentOverlayConfig
// ============================================================================

func TestGateway_handleGetAgentOverlayConfig_MissingAgentID(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/agents//overlay-config", nil)
	r = withAgentID(t, r, "") // explicit empty
	w := httptest.NewRecorder()
	gw.handleGetAgentOverlayConfig(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("missing agent_id should return 400, got %d", w.Code)
	}
}

func TestGateway_handleGetAgentOverlayConfig_Happy(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	rows := sqlmock.NewRows([]string{"overlay_veth_base_subnet", "overlay_veth_prefix_length"}).
		AddRow("10.150.0.0/16", 28)
	mock.ExpectQuery(`SELECT.*FROM agent_configurations.*WHERE agent_id`).
		WithArgs("agent-xyz").
		WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-xyz/overlay-config", nil)
	r = withAgentID(t, r, "agent-xyz")
	w := httptest.NewRecorder()
	gw.handleGetAgentOverlayConfig(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d", w.Code)
	}
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["success"] != true {
		t.Errorf("success = %v", got["success"])
	}
	cfg, ok := got["overlay_config"].(map[string]interface{})
	if !ok {
		t.Fatalf("overlay_config = %T", got["overlay_config"])
	}
	if cfg["overlay_veth_base_subnet"] != "10.150.0.0/16" {
		t.Errorf("subnet = %v", cfg["overlay_veth_base_subnet"])
	}
}

// CONTRACT PIN: when no row exists for the agent, the handler returns
// safe DEFAULTS (10.200.0.0/16, prefix=30) with success=true -- NOT a
// 404. The frontend uses this to render the overlay-config form
// pre-populated for fresh agents.
func TestGateway_handleGetAgentOverlayConfig_NoRowsReturnsDefaults(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery(`SELECT.*FROM agent_configurations`).
		WithArgs("agent-new").
		WillReturnError(sql.ErrNoRows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-new/overlay-config", nil)
	r = withAgentID(t, r, "agent-new")
	w := httptest.NewRecorder()
	gw.handleGetAgentOverlayConfig(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("ErrNoRows should still return 200, got %d", w.Code)
	}
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	cfg := got["overlay_config"].(map[string]interface{})
	if cfg["overlay_veth_base_subnet"] != "10.200.0.0/16" {
		t.Errorf("default subnet should be 10.200.0.0/16, got %v", cfg["overlay_veth_base_subnet"])
	}
	// 30 round-trips as a float64 through JSON decode.
	if cfg["overlay_veth_prefix_length"] != float64(30) {
		t.Errorf("default prefix should be 30, got %v", cfg["overlay_veth_prefix_length"])
	}
}

// ============================================================================
// handleUpdateAgentOverlayConfig
// ============================================================================

func TestGateway_handleUpdateAgentOverlayConfig_MissingAgentID(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	r := httptest.NewRequest(http.MethodPut, "/api/v1/agents//overlay-config", nil)
	r = withAgentID(t, r, "")
	w := httptest.NewRecorder()
	gw.handleUpdateAgentOverlayConfig(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("missing agent_id should return 400, got %d", w.Code)
	}
}

func TestGateway_handleUpdateAgentOverlayConfig_InvalidJSON(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	r := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-x/overlay-config",
		strings.NewReader("garbage"))
	r = withAgentID(t, r, "agent-x")
	w := httptest.NewRecorder()
	gw.handleUpdateAgentOverlayConfig(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("invalid JSON should return 400, got %d", w.Code)
	}
}

// CONTRACT PIN: invalid prefix length (outside [24, 32]) is SANITISED
// to 30 -- the handler does NOT reject. The frontend can post freely
// without strict validation; the server normalises to safe defaults
// before the DB write. A regression that rejected instead would break
// the existing UI flow where the slider can momentarily show a
// transient value during dragging.
func TestGateway_handleUpdateAgentOverlayConfig_SanitisesInvalidPrefix(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	// Expect the UPDATE to use the SANITISED value (30) -- not the
	// 99 the client posted.
	mock.ExpectExec(`UPDATE agent_configurations`).
		WithArgs("10.50.0.0/16", 30, "agent-x").
		WillReturnResult(sqlmock.NewResult(0, 1))

	body, _ := json.Marshal(AgentOverlayConfig{
		OverlayVethBaseSubnet:   "10.50.0.0/16",
		OverlayVethPrefixLength: 99, // bad
	})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-x/overlay-config", bytes.NewReader(body))
	r = withAgentID(t, r, "agent-x")
	w := httptest.NewRecorder()
	// gw doesn't have an initialised agents map -> sendOverlayConfigToAgent
	// at the end hits the "not connected" branch which still requires the
	// map to be non-nil. Initialise it explicitly.
	gw.agents = map[string]*AgentConnection{}
	gw.handleUpdateAgentOverlayConfig(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d", w.Code)
	}
}

// CONTRACT PIN: empty OverlayVethBaseSubnet is SANITISED to the
// 10.200.0.0/16 default (same as the GET-with-no-row default).
func TestGateway_handleUpdateAgentOverlayConfig_SanitisesEmptySubnet(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectExec(`UPDATE agent_configurations`).
		WithArgs("10.200.0.0/16", 28, "agent-x").
		WillReturnResult(sqlmock.NewResult(0, 1))

	body, _ := json.Marshal(AgentOverlayConfig{
		OverlayVethBaseSubnet:   "", // empty
		OverlayVethPrefixLength: 28,
	})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-x/overlay-config", bytes.NewReader(body))
	r = withAgentID(t, r, "agent-x")
	w := httptest.NewRecorder()
	gw.agents = map[string]*AgentConnection{}
	gw.handleUpdateAgentOverlayConfig(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d", w.Code)
	}
}

// CONTRACT PIN: when the UPDATE affects 0 rows (agent doesn't exist in
// agent_configurations), the handler returns 404 -- distinct from the
// GET path's silent-default behaviour. The PUT semantics here are
// "edit existing", not "create or replace".
func TestGateway_handleUpdateAgentOverlayConfig_ZeroRowsReturns404(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectExec(`UPDATE agent_configurations`).
		WithArgs("10.0.0.0/16", 30, "ghost-agent").
		WillReturnResult(sqlmock.NewResult(0, 0)) // 0 rows

	body, _ := json.Marshal(AgentOverlayConfig{
		OverlayVethBaseSubnet:   "10.0.0.0/16",
		OverlayVethPrefixLength: 30,
	})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/agents/ghost-agent/overlay-config", bytes.NewReader(body))
	r = withAgentID(t, r, "ghost-agent")
	w := httptest.NewRecorder()
	gw.handleUpdateAgentOverlayConfig(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("0-rows-affected should return 404, got %d", w.Code)
	}
}

// ============================================================================
// sendOverlayConfigToAgent -- not-connected branch only
// ============================================================================

// CONTRACT PIN: when the agent isn't connected, the function MUST
// silently return (with a Warning log). It does NOT error out -- the
// update will be applied next time the agent reconnects (the DB row
// is already persisted by handleUpdateAgentOverlayConfig).
func TestGateway_sendOverlayConfigToAgent_NotConnectedSilentlyReturns(t *testing.T) {
	t.Parallel()
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	cfg := AgentOverlayConfig{OverlayVethBaseSubnet: "10.0.0.0/16", OverlayVethPrefixLength: 30}
	// Must not panic.
	gw.sendOverlayConfigToAgent("ghost", cfg)
}

func TestGateway_sendOverlayConfigToAgent_NilConnSilentlyReturns(t *testing.T) {
	t.Parallel()
	gw := &Gateway{agents: map[string]*AgentConnection{
		"x": {ID: "x", Conn: nil},
	}}
	cfg := AgentOverlayConfig{OverlayVethBaseSubnet: "10.0.0.0/16", OverlayVethPrefixLength: 30}
	// Agent exists but Conn is nil -- 'exists && Conn != nil' fails.
	gw.sendOverlayConfigToAgent("x", cfg)
}
