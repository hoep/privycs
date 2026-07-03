package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// handleTriggerAgentBinaryUpdate reads mux.Vars(r)["agentId"]; with no mux
// route context set, mux.Vars returns a nil map and the lookup yields "",
// which is guaranteed not to be a connected agent -- exercising the
// "Agent not connected" 404 branch without needing a router or DB.
func TestP3AgenSelfUpdaHandleTriggerAgentBinaryUpdate_AgentNotConnected(t *testing.T) {
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agents/unknown-agent/binary-update", nil)
	w := httptest.NewRecorder()

	gw.handleTriggerAgentBinaryUpdate(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d, body=%s", w.Code, w.Body.String())
	}
}

// With zero connected agents, the bulk update handler must short-circuit to
// the "all agents are up to date" response without touching the DB or
// sending any WebSocket commands.
func TestP3AgenSelfUpdaHandleTriggerBulkAgentBinaryUpdate_NoAgents(t *testing.T) {
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agents/binary-update", nil)
	w := httptest.NewRecorder()

	gw.handleTriggerBulkAgentBinaryUpdate(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if msg, _ := resp["message"].(string); msg != "all agents are up to date" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

// With zero connected agents, the status handler must return an empty agent
// list without touching the DB.
func TestP3AgenSelfUpdaHandleAllAgentsBinaryUpdateStatus_NoAgents(t *testing.T) {
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agents/binary-update/status", nil)
	w := httptest.NewRecorder()

	gw.handleAllAgentsBinaryUpdateStatus(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	agents, ok := resp["agents"].([]interface{})
	if !ok {
		t.Fatalf("expected 'agents' array in response, got %+v", resp)
	}
	if len(agents) != 0 {
		t.Errorf("expected empty agents list, got %d entries", len(agents))
	}
}
