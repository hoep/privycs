package main

// Coverage tests for unified_routing_api.go.
//
// Strategy: httptest + shared no-expectations sqlmock DB manager. Only the
// pre-DB validation branches and the immediate DB-error branches are
// exercised; the underlying repository queries are not mocked so any real
// query naturally errors out via sqlmock.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p2unifroutapiGateway(t *testing.T) *Gateway {
	return &Gateway{dbManager: newSQLMockDBManager(t), agents: map[string]*AgentConnection{}}
}

// ---------------------------------------------------------------------
// HandleGetUnifiedExits
// ---------------------------------------------------------------------

func TestP2UnifRoutApiGetUnifiedExits_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	g := p2unifroutapiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//exits", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()
	g.HandleGetUnifiedExits(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleGetUnifiedExitsForUI
// ---------------------------------------------------------------------

func TestP2UnifRoutApiGetUnifiedExitsForUI_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	g := p2unifroutapiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//exits-ui", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()
	g.HandleGetUnifiedExitsForUI(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleGetExitSummary
// ---------------------------------------------------------------------

func TestP2UnifRoutApiGetExitSummary_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	g := p2unifroutapiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//summary", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()
	g.HandleGetExitSummary(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleApplyUnifiedRouting
// ---------------------------------------------------------------------

func TestP2UnifRoutApiApplyUnifiedRouting_InvalidPeerIDReturns400(t *testing.T) {
	t.Parallel()
	g := p2unifroutapiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/peers/abc/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleApplyUnifiedRouting(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestP2UnifRoutApiApplyUnifiedRouting_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	g := p2unifroutapiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/peers/42/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "42"})
	rec := httptest.NewRecorder()
	g.HandleApplyUnifiedRouting(rec, req)
	// getAgentIDForPeer fails against the mock DB (no expectations set)
	// before any agent-lookup or SendMessage is attempted.
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", rec.Code, rec.Body.String())
	}
}
