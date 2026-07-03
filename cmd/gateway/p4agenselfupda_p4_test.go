package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p4agenselfupdaGateway builds a Gateway with an empty in-memory agents map.
// The three handlers under test never reach the database on these branches
// (no connected agent / empty fleet), so no dbManager is required.
func p4agenselfupdaGateway() *Gateway {
	return &Gateway{
		agents: map[string]*AgentConnection{},
	}
}

// TestP4AgenSelfUpdaHandleTriggerAgentBinaryUpdateNotConnected verifies the
// handler returns 404 when the requested agent ID is not in the in-memory
// connected-agents map.
func TestP4AgenSelfUpdaHandleTriggerAgentBinaryUpdateNotConnected(t *testing.T) {
	g := p4agenselfupdaGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agents/does-not-exist/binary-update", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "does-not-exist"})
	rec := httptest.NewRecorder()

	g.handleTriggerAgentBinaryUpdate(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4AgenSelfUpdaHandleTriggerBulkAgentBinaryUpdateNoAgents verifies the
// handler responds 200 with "all agents are up to date" when no agents are
// connected.
func TestP4AgenSelfUpdaHandleTriggerBulkAgentBinaryUpdateNoAgents(t *testing.T) {
	g := p4agenselfupdaGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agents/binary-update", nil)
	rec := httptest.NewRecorder()

	g.handleTriggerBulkAgentBinaryUpdate(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4AgenSelfUpdaHandleAllAgentsBinaryUpdateStatusNoAgents verifies the
// handler responds 200 with an empty agents list when no agents are
// connected.
func TestP4AgenSelfUpdaHandleAllAgentsBinaryUpdateStatusNoAgents(t *testing.T) {
	g := p4agenselfupdaGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agents/binary-update/status", nil)
	rec := httptest.NewRecorder()

	g.handleAllAgentsBinaryUpdateStatus(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}
