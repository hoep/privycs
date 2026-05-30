package main

// Coverage tests for admin_agent_overlay_diag_api.go (Phase F-125).
//
// Covers:
//   HandleGetAgentOverlayInventory -- read-only observability endpoint
//                                     that proxies a WebSocket query.
//
// The endpoint has three branches:
//   1. missing agent_id        -> 400
//   2. agent not connected     -> 502 (SendCommandAndWait fails)
//   3. happy path              -> 200 (would need a wired WS agent)
//
// We exercise (1) and (2); (3) needs an integration fixture.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/mux"
)

// CONTRACT PIN: an empty agent_id path variable must return 400 with
// a human-friendly "agent_id required" message. Without this guard,
// the WS dispatch would later 500-bomb on a missing agent connection.
func TestHandleGetAgentOverlayInventory_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}

	// Use mux.SetURLVars to inject empty agent_id explicitly so the
	// handler sees the same shape it would in production routing.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agents//overlay-inventory", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.HandleGetAgentOverlayInventory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on empty agent_id, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id required") {
		t.Errorf("error message wording is part of the contract: %s", w.Body.String())
	}
}

// CONTRACT PIN: when the agent isn't connected, the proxy must
// return 502 Bad Gateway (NOT 500). 502 signals "the upstream is
// the problem, not us" -- monitoring distinguishes the two so
// alerting can target the right team.
func TestHandleGetAgentOverlayInventory_AgentNotConnectedReturns502(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agents/agent-missing/overlay-inventory", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-missing"})
	w := httptest.NewRecorder()
	g.HandleGetAgentOverlayInventory(w, req)
	if w.Code != http.StatusBadGateway {
		t.Errorf("want 502 on missing agent, got %d", w.Code)
	}
	// Verify the error envelope mentions list_overlay_client_routing
	// so the caller knows WHICH WS command failed.
	var got map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	body := w.Body.String()
	if !strings.Contains(body, "list_overlay_client_routing") {
		t.Errorf("error must name the failed WS command, got %s", body)
	}
}
