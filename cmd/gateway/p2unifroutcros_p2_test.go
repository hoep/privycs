package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p2UnifRoutCrosNewGateway builds a *Gateway with a sqlmock-backed dbManager
// (no expectations registered) so handler code exercises its DB-error path
// deterministically without hitting a real database.
func p2UnifRoutCrosNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

// --- HandleCrossProtocolSelectExit ---

func TestP2UnifRoutCrosHandleCrossProtocolSelectExit_InvalidProtocol(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/unified-routing/clients/bogus/1/select", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "bogus", "id": "1"})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolSelectExit(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid protocol, got %d", rec.Code)
	}
}

func TestP2UnifRoutCrosHandleCrossProtocolSelectExit_InvalidClientID(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/unified-routing/clients/wireguard/abc/select", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolSelectExit(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid client ID, got %d", rec.Code)
	}
}

// --- HandleCrossProtocolApplyRouting ---

func TestP2UnifRoutCrosHandleCrossProtocolApplyRouting_InvalidProtocol(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/unified-routing/clients/bogus/1/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "bogus", "id": "1"})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolApplyRouting(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid protocol, got %d", rec.Code)
	}
}

func TestP2UnifRoutCrosHandleCrossProtocolApplyRouting_InvalidClientID(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/unified-routing/clients/wireguard/abc/apply", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolApplyRouting(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid client ID, got %d", rec.Code)
	}
}

func TestP2UnifRoutCrosHandleCrossProtocolApplyRouting_InvalidBody(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	body := strings.NewReader("{not json")
	req := httptest.NewRequest("POST", "/api/v1/unified-routing/clients/wireguard/1/apply", body)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "1"})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolApplyRouting(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP2UnifRoutCrosHandleCrossProtocolApplyRouting_MissingRequiredFields(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	body := strings.NewReader(`{}`)
	req := httptest.NewRequest("POST", "/api/v1/unified-routing/clients/wireguard/1/apply", body)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "1"})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolApplyRouting(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for missing exit_id/exit_protocol, got %d", rec.Code)
	}
}

func TestP2UnifRoutCrosHandleCrossProtocolApplyRouting_DBError(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	body := strings.NewReader(`{"exit_id":5,"exit_protocol":"wireguard"}`)
	req := httptest.NewRequest("POST", "/api/v1/unified-routing/clients/wireguard/1/apply", body)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "1"})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolApplyRouting(rec, req)

	if rec.Code != 404 && rec.Code != 500 {
		t.Errorf("expected 404 or 500 from unmocked DB error path, got %d", rec.Code)
	}
}

// --- HandleCrossProtocolAgentStats ---

func TestP2UnifRoutCrosHandleCrossProtocolAgentStats_MissingAgentID(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/unified-routing/stats/", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolAgentStats(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for missing agent_id, got %d", rec.Code)
	}
}

func TestP2UnifRoutCrosHandleCrossProtocolAgentStats_DBError(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/unified-routing/stats/agent-1", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolAgentStats(rec, req)

	if rec.Code != 500 {
		t.Errorf("expected 500 from unmocked DB error path, got %d", rec.Code)
	}
}

// --- HandleCrossProtocolHealthCheck ---

func TestP2UnifRoutCrosHandleCrossProtocolHealthCheck_Returns200(t *testing.T) {
	g := p2UnifRoutCrosNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/unified-routing/health-check", nil)
	rec := httptest.NewRecorder()

	g.HandleCrossProtocolHealthCheck(rec, req)

	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}
