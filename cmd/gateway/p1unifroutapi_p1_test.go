package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p1UnifRoutApiNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

// --- HandleGetUnifiedExits ---

func TestP1UnifRoutApiHandleGetUnifiedExits_MissingAgentID(t *testing.T) {
	g := p1UnifRoutApiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//exits", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()
	g.HandleGetUnifiedExits(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- HandleGetUnifiedExitsForUI ---

func TestP1UnifRoutApiHandleGetUnifiedExitsForUI_MissingAgentID(t *testing.T) {
	g := p1UnifRoutApiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//exits-ui", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()
	g.HandleGetUnifiedExitsForUI(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- HandleGetExitSummary ---

func TestP1UnifRoutApiHandleGetExitSummary_MissingAgentID(t *testing.T) {
	g := p1UnifRoutApiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//summary", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()
	g.HandleGetExitSummary(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- HandleGetUnifiedRoutingAssignment ---

func TestP1UnifRoutApiHandleGetUnifiedRoutingAssignment_InvalidPeerID(t *testing.T) {
	g := p1UnifRoutApiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/peers/abc/assignment", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleGetUnifiedRoutingAssignment(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1UnifRoutApiHandleGetUnifiedRoutingAssignment_DBErrorFallsBackToDefault(t *testing.T) {
	g := p1UnifRoutApiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/peers/1/assignment", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "1"})
	rec := httptest.NewRecorder()
	g.HandleGetUnifiedRoutingAssignment(rec, req)
	// When the routing-rule row lookup fails against the mock DB, the
	// handler falls back to a default 200 response with has_rule=false
	// rather than an error status.
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 (default fallback), got %d", rec.Code)
	}
}

// --- HandleApplyUnifiedRouting ---

func TestP1UnifRoutApiHandleApplyUnifiedRouting_InvalidPeerID(t *testing.T) {
	g := p1UnifRoutApiNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/peers/abc/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleApplyUnifiedRouting(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1UnifRoutApiHandleApplyUnifiedRouting_AgentLookupDBError(t *testing.T) {
	g := p1UnifRoutApiNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/peers/1/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "1"})
	rec := httptest.NewRecorder()
	g.HandleApplyUnifiedRouting(rec, req)
	// getAgentIDForPeer fails against the mock DB before any further work.
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}
