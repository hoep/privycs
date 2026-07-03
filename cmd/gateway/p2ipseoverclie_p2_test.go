package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p2IpseOverClieGateway builds a Gateway backed by a sqlmock DatabaseManager
// with no expectations registered, so repository queries fail and the
// handlers return their documented error status instead of panicking.
func p2IpseOverClieGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
}

func TestP2IpseOverClieSendBypassNetworksNoneConfigured(t *testing.T) {
	g := p2IpseOverClieGateway(t)
	// getIPSecNetworksByType fails on the mock DB for both bypass and
	// excluded types, so both slices end up empty and the function returns
	// early without attempting to reach an agent.
	g.sendIPSecBypassNetworksToAgent(context.Background(), 1, "10.50.0.2", "", "agent-1")
}

func TestP2IpseOverClieGetExcludedNetworkStringsDBError(t *testing.T) {
	g := p2IpseOverClieGateway(t)
	_, err := g.getIPSecExcludedNetworkStrings(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error when underlying query fails")
	}
}

func TestP2IpseOverClieAssignRoutingBadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("{}"))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for bad ID, got %d", rec.Code)
	}
}

func TestP2IpseOverClieAssignRoutingBadJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("{bad"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for invalid JSON, got %d", rec.Code)
	}
}

func TestP2IpseOverClieAssignRoutingMissingExitID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"exit_id":0}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for missing exit_id, got %d", rec.Code)
	}
}

func TestP2IpseOverClieAssignRoutingDBError(t *testing.T) {
	g := p2IpseOverClieGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"exit_id":5}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(rec, req)
	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("want 500/404 on connection lookup failure, got %d", rec.Code)
	}
}

func TestP2IpseOverClieRemoveRoutingBadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "notanumber"})
	rec := httptest.NewRecorder()
	g.HandleRemoveIPSecConnectionRouting(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for bad ID, got %d", rec.Code)
	}
}

func TestP2IpseOverClieRemoveRoutingDBError(t *testing.T) {
	g := p2IpseOverClieGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleRemoveIPSecConnectionRouting(rec, req)
	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("want 500/404 on connection lookup failure, got %d", rec.Code)
	}
}
