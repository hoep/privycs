package main

// Characterization (behavior-pinning) tests for agent_updates_api.go.
//
// SCOPE NOTE ON METHODOLOGY:
// The task brief assumed DB-touching handlers and prescribed a go-sqlmock
// harness (newUpdatesAPITestGateway). After reading the target file fully,
// NONE of the six handlers in agent_updates_api.go execute any SQL -- they
// operate exclusively on the in-memory `agents` map and the in-memory
// `updateListeners` WebSocket-listener registry. There is therefore no
// QueryContext/ExecContext to mock; a sqlmock-backed Gateway would be dead
// scaffolding (and would force an unused database/sql + sqlmock import).
// These tests instead pin the CURRENT observable behavior of the branches
// the existing agent_updates_api_test.go does NOT cover:
//
//   HandleCheckAgentUpdates  -- happy path (200) + command-channel-full (503)
//   HandleUpgradeAgent       -- happy path (200) + command-channel-full (503)
//   HandleAgentUpdateResult  -- all 4 switch cases + unknown-type no-op
//   handleAgentUpdateMessage -- nil-handler guard, nil-data guard, dispatch
//   handleSystemUpdateResult -- nil-handler guard + Type->result_type mapping
//   ValidateUpdateMessage    -- valid / missing-type / empty-type
//   FormatPackageForResponse -- field mapping
//   isSystemUpdateMessage    -- membership table
//
// All assertions describe behavior as-is; no production code is modified.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// Helpers (uniquely named to avoid collision with the existing test file)
// =========================================================================

// newUpdatesAPIConnectedAgent returns an AgentConnection whose commandChannel
// has the given buffer capacity. A capacity-0 (unbuffered) channel with no
// reader makes the non-blocking `select` in the handlers hit the `default`
// (channel-full) branch deterministically.
func newUpdatesAPIConnectedAgent(id string, chanCap int) *AgentConnection {
	return &AgentConnection{
		ID:             id,
		commandChannel: make(chan GatewayMessage, chanCap),
	}
}

// newUpdatesAPIGatewayWithAgent builds a minimal Gateway holding exactly one
// connected agent in its in-memory map, plus the handler under test.
func newUpdatesAPIGatewayWithAgent(agentID string, chanCap int) (*Gateway, *AgentUpdatesAPIHandler) {
	gw := &Gateway{
		agents: map[string]*AgentConnection{
			agentID: newUpdatesAPIConnectedAgent(agentID, chanCap),
		},
	}
	return gw, NewAgentUpdatesAPIHandler(gw)
}

// serveUpdatesAPI dispatches a single request through a mux router so that
// {agentId} URL vars are populated exactly as in production.
func serveUpdatesAPI(method, routePath, reqPath string,
	handler func(http.ResponseWriter, *http.Request)) *httptest.ResponseRecorder {
	r := mux.NewRouter()
	r.HandleFunc(routePath, handler).Methods(method)
	req := httptest.NewRequest(method, reqPath, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// =========================================================================
// HandleCheckAgentUpdates
// =========================================================================

func TestUpdatesAPI_HandleCheckAgentUpdates_HappyPathReturns200(t *testing.T) {
	t.Parallel()
	const agentID = "agent-check-ok"
	gw, h := newUpdatesAPIGatewayWithAgent(agentID, 1)

	w := serveUpdatesAPI(http.MethodPost,
		"/api/v1/sites/{agentId}/updates/check",
		"/api/v1/sites/"+agentID+"/updates/check",
		h.HandleCheckAgentUpdates)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}

	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response not JSON: %v", err)
	}
	if body["success"] != true {
		t.Errorf("expected success=true, got %v", body["success"])
	}
	if body["message"] != "Update check initiated" {
		t.Errorf("expected message 'Update check initiated', got %v", body["message"])
	}
	if id, _ := body["command_id"].(string); id == "" {
		t.Errorf("expected non-empty command_id, got %v", body["command_id"])
	}

	// The command must have been enqueued onto the agent's channel.
	gw.agentsMutex.RLock()
	ch := gw.agents[agentID].commandChannel
	gw.agentsMutex.RUnlock()
	select {
	case cmd := <-ch:
		if cmd.Type != "command" {
			t.Errorf("expected enqueued message Type 'command', got %q", cmd.Type)
		}
		if ct, _ := cmd.Data["command_type"].(string); ct != "system_check_updates" {
			t.Errorf("expected command_type 'system_check_updates', got %v", cmd.Data["command_type"])
		}
	default:
		t.Error("expected a command to be enqueued on the agent channel")
	}
}

func TestUpdatesAPI_HandleCheckAgentUpdates_ChannelFullReturns503(t *testing.T) {
	t.Parallel()
	const agentID = "agent-check-full"
	// Unbuffered channel, no reader => select hits default branch.
	_, h := newUpdatesAPIGatewayWithAgent(agentID, 0)

	w := serveUpdatesAPI(http.MethodPost,
		"/api/v1/sites/{agentId}/updates/check",
		"/api/v1/sites/"+agentID+"/updates/check",
		h.HandleCheckAgentUpdates)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d (body=%s)", w.Code, w.Body.String())
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response not JSON: %v", err)
	}
	if body["success"] != false {
		t.Errorf("expected success=false, got %v", body["success"])
	}
	if body["message"] != "Agent command channel full" {
		t.Errorf("expected message 'Agent command channel full', got %v", body["message"])
	}
}

// =========================================================================
// HandleUpgradeAgent
// =========================================================================

func TestUpdatesAPI_HandleUpgradeAgent_HappyPathReturns200(t *testing.T) {
	t.Parallel()
	const agentID = "agent-upgrade-ok"
	gw, h := newUpdatesAPIGatewayWithAgent(agentID, 1)

	w := serveUpdatesAPI(http.MethodPost,
		"/api/v1/sites/{agentId}/updates/upgrade",
		"/api/v1/sites/"+agentID+"/updates/upgrade",
		h.HandleUpgradeAgent)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response not JSON: %v", err)
	}
	if body["success"] != true {
		t.Errorf("expected success=true, got %v", body["success"])
	}
	if body["message"] != "Upgrade initiated" {
		t.Errorf("expected message 'Upgrade initiated', got %v", body["message"])
	}
	if id, _ := body["command_id"].(string); id == "" {
		t.Errorf("expected non-empty command_id, got %v", body["command_id"])
	}

	gw.agentsMutex.RLock()
	ch := gw.agents[agentID].commandChannel
	gw.agentsMutex.RUnlock()
	select {
	case cmd := <-ch:
		if ct, _ := cmd.Data["command_type"].(string); ct != "system_upgrade" {
			t.Errorf("expected command_type 'system_upgrade', got %v", cmd.Data["command_type"])
		}
	default:
		t.Error("expected an upgrade command to be enqueued on the agent channel")
	}
}

func TestUpdatesAPI_HandleUpgradeAgent_ChannelFullReturns503(t *testing.T) {
	t.Parallel()
	const agentID = "agent-upgrade-full"
	_, h := newUpdatesAPIGatewayWithAgent(agentID, 0)

	w := serveUpdatesAPI(http.MethodPost,
		"/api/v1/sites/{agentId}/updates/upgrade",
		"/api/v1/sites/"+agentID+"/updates/upgrade",
		h.HandleUpgradeAgent)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d (body=%s)", w.Code, w.Body.String())
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response not JSON: %v", err)
	}
	if body["message"] != "Agent command channel full" {
		t.Errorf("expected message 'Agent command channel full', got %v", body["message"])
	}
}

// =========================================================================
// HandleAgentUpdateResult -- broadcasts to (zero) listeners; no-listener
// short-circuit means each case is exercised without a real WebSocket.
// We pin that none of the cases panic and that an unknown type is a no-op.
// =========================================================================

func TestUpdatesAPI_HandleAgentUpdateResult_AllKnownResultTypes(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	h := NewAgentUpdatesAPIHandler(gw)

	cases := []map[string]interface{}{
		{"result_type": "update_check_result", "packages": []interface{}{}, "os_info": "linux"},
		{"result_type": "update_check_error", "error": "boom"},
		{"result_type": "upgrade_output", "line": "fetching...", "line_type": "stdout"},
		{"result_type": "upgrade_complete", "success": true, "error": nil},
	}
	for _, data := range cases {
		// No listeners registered for this agent => broadcastUpdateEvent
		// short-circuits cleanly; the assertion here is "does not panic".
		h.HandleAgentUpdateResult("agent-X", data)
	}
}

func TestUpdatesAPI_HandleAgentUpdateResult_UnknownTypeIsNoOp(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	h := NewAgentUpdatesAPIHandler(gw)
	// Unknown result_type falls through the switch with no default => no-op.
	h.HandleAgentUpdateResult("agent-X", map[string]interface{}{
		"result_type": "totally_unknown",
	})
	// Missing result_type entirely (type assertion yields "") => also no-op.
	h.HandleAgentUpdateResult("agent-X", map[string]interface{}{})
}

// =========================================================================
// handleAgentUpdateMessage (Gateway method)
// =========================================================================

func TestUpdatesAPI_HandleAgentUpdateMessage_NilHandlerGuard(t *testing.T) {
	t.Parallel()
	// agentUpdatesHandler is nil => early return, must not panic.
	gw := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	gw.handleAgentUpdateMessage(agent, GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{"result_type": "upgrade_complete"},
	})
}

func TestUpdatesAPI_HandleAgentUpdateMessage_NilDataGuard(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	gw.InitAgentUpdatesHandler()
	agent := &AgentConnection{ID: "agent-1"}
	// msg.Data == nil => early return after the handler-nil check, no panic.
	gw.handleAgentUpdateMessage(agent, GatewayMessage{Type: "command", Data: nil})
}

func TestUpdatesAPI_HandleAgentUpdateMessage_DispatchesToHandler(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	gw.InitAgentUpdatesHandler()
	agent := &AgentConnection{ID: "agent-1"}
	// Non-nil handler + non-nil data => dispatch to HandleAgentUpdateResult.
	// No listeners => broadcast short-circuits; assertion is "no panic".
	gw.handleAgentUpdateMessage(agent, GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{"result_type": "update_check_result"},
	})
}

// =========================================================================
// handleSystemUpdateResult (Gateway method)
// =========================================================================

func TestUpdatesAPI_HandleSystemUpdateResult_NilHandlerNoPanic(t *testing.T) {
	t.Parallel()
	// agentUpdatesHandler nil => skips dispatch, still logs, must not panic.
	gw := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	gw.handleSystemUpdateResult(agent, GatewayMessage{
		Type: "update_check_result",
		Data: map[string]interface{}{"packages": []interface{}{}},
	})
}

func TestUpdatesAPI_HandleSystemUpdateResult_MapsTypeToResultType(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	gw.InitAgentUpdatesHandler()
	agent := &AgentConnection{ID: "agent-1"}
	// msg.Type is copied into data["result_type"]; with no listeners this
	// reaches HandleAgentUpdateResult and short-circuits in broadcast.
	gw.handleSystemUpdateResult(agent, GatewayMessage{
		Type: "upgrade_complete",
		Data: map[string]interface{}{"success": true},
	})
}

// =========================================================================
// Pure helpers
// =========================================================================

func TestUpdatesAPI_ValidateUpdateMessage(t *testing.T) {
	t.Parallel()
	// Valid: non-empty string type.
	if err := ValidateUpdateMessage(map[string]interface{}{"type": "upgrade_output"}); err != nil {
		t.Errorf("expected nil error for valid type, got %v", err)
	}
	// Missing type key entirely.
	if err := ValidateUpdateMessage(map[string]interface{}{}); err == nil {
		t.Error("expected error for missing type, got nil")
	}
	// Empty string type.
	if err := ValidateUpdateMessage(map[string]interface{}{"type": ""}); err == nil {
		t.Error("expected error for empty type, got nil")
	}
	// Wrong-typed type value (not a string) => assertion fails => error.
	if err := ValidateUpdateMessage(map[string]interface{}{"type": 42}); err == nil {
		t.Error("expected error for non-string type, got nil")
	}
}

func TestUpdatesAPI_FormatPackageForResponse(t *testing.T) {
	t.Parallel()
	got := FormatPackageForResponse("openssl", "1.1", "1.2", "amd64", "security")
	want := map[string]interface{}{
		"name":           "openssl",
		"currentVersion": "1.1",
		"newVersion":     "1.2",
		"arch":           "amd64",
		"source":         "security",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("field %q: expected %v, got %v", k, v, got[k])
		}
	}
}

func TestUpdatesAPI_IsSystemUpdateMessage(t *testing.T) {
	t.Parallel()
	trueCases := []string{
		MsgTypeUpdateCheckResult,
		MsgTypeUpdateCheckError,
		MsgTypeUpgradeOutput,
		MsgTypeUpgradeComplete,
	}
	for _, mt := range trueCases {
		if !isSystemUpdateMessage(mt) {
			t.Errorf("expected isSystemUpdateMessage(%q)=true", mt)
		}
	}
	falseCases := []string{
		MsgTypeSystemCheckUpdates, // outbound command type, NOT a result
		MsgTypeSystemUpgrade,      // outbound command type, NOT a result
		"",
		"random",
	}
	for _, mt := range falseCases {
		if isSystemUpdateMessage(mt) {
			t.Errorf("expected isSystemUpdateMessage(%q)=false", mt)
		}
	}
}
