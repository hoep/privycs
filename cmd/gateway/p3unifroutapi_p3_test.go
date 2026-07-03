package main

// Coverage tests for unified_routing_api.go (P3 batch).
//
// Covers the pre-DB / first-DB-call branches of:
//   HandleGetUnifiedExits
//   HandleGetUnifiedExitsForUI
//   HandleGetExitSummary
//   HandleApplyUnifiedRouting

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// CONTRACT PIN: missing agent_id path variable must 400 before any DB call.
func TestP3UnifRoutApiHandleGetUnifiedExitsMissingAgentID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//exits", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on empty agent_id, got %d", w.Code)
	}
}

// CONTRACT PIN: missing agent_id must 400 for the UI-oriented exits listing too.
func TestP3UnifRoutApiHandleGetUnifiedExitsForUIMissingAgentID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//exits-ui", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedExitsForUI(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on empty agent_id, got %d", w.Code)
	}
}

// CONTRACT PIN: missing agent_id must 400 for the exit summary endpoint.
func TestP3UnifRoutApiHandleGetExitSummaryMissingAgentID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/agents//summary", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.HandleGetExitSummary(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on empty agent_id, got %d", w.Code)
	}
}

// CONTRACT PIN: a non-numeric peer_id must 400 before touching the DB or
// any agent lookup.
func TestP3UnifRoutApiHandleApplyUnifiedRoutingInvalidPeerID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/peers/notanumber/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "notanumber"})
	w := httptest.NewRecorder()
	g.HandleApplyUnifiedRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid peer_id, got %d", w.Code)
	}
}
