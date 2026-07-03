package main

// Coverage for cmd/gateway/unified_routing_api.go (Phase P4 batch).
// Prefix: P4UnifRoutApi
//
// HandleGetUnifiedExits / HandleGetUnifiedExitsForUI / HandleGetExitSummary
// all delegate to UnifiedRoutingEngine methods that intentionally swallow
// per-protocol lookup errors (logging a warning) and always return a nil
// error, so with agent_id present but a no-expectations sqlmock DB they
// deterministically respond 200 with an empty/zeroed result rather than
// erroring. HandleApplyUnifiedRouting is exercised on its invalid peer_id
// fast-fail branch and its first genuine DB-touching branch (agent lookup
// failure for a syntactically valid peer_id).

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p4UnifRoutApiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t), agents: map[string]*AgentConnection{}}
}

// ---------------------------------------------------------------------
// HandleGetUnifiedExits
// ---------------------------------------------------------------------

func TestP4UnifRoutApiGetUnifiedExits_AgentIDPresent_Returns200(t *testing.T) {
	gw := p4UnifRoutApiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents/agent-1/exits", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()

	gw.HandleGetUnifiedExits(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleGetUnifiedExitsForUI
// ---------------------------------------------------------------------

func TestP4UnifRoutApiGetUnifiedExitsForUI_AgentIDPresent_Returns200(t *testing.T) {
	gw := p4UnifRoutApiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents/agent-1/exits-ui", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()

	gw.HandleGetUnifiedExitsForUI(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP4UnifRoutApiGetUnifiedExitsForUI_MissingAgentID_Returns400(t *testing.T) {
	gw := p4UnifRoutApiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//exits-ui", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()

	gw.HandleGetUnifiedExitsForUI(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleGetExitSummary
// ---------------------------------------------------------------------

func TestP4UnifRoutApiGetExitSummary_AgentIDPresent_Returns200(t *testing.T) {
	gw := p4UnifRoutApiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents/agent-1/summary", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()

	gw.HandleGetExitSummary(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleApplyUnifiedRouting
// ---------------------------------------------------------------------

func TestP4UnifRoutApiApplyUnifiedRouting_InvalidPeerID_Returns400(t *testing.T) {
	gw := p4UnifRoutApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/peers/abc/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	w := httptest.NewRecorder()

	gw.HandleApplyUnifiedRouting(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP4UnifRoutApiApplyUnifiedRouting_AgentLookupFails_Returns500(t *testing.T) {
	gw := p4UnifRoutApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/peers/42/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "42"})
	w := httptest.NewRecorder()

	gw.HandleApplyUnifiedRouting(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}
