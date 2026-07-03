package main

// Coverage for cmd/gateway/analytics_api_handlers.go
// Prefix: P1AnalApiHand

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// P1AnalApiHandGateway builds a *Gateway with a sqlmock-backed DatabaseManager
// (queries error out, driving each handler's 500 branch after parameter
// validation passes).
func P1AnalApiHandGateway(t *testing.T) *Gateway {
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func p1AnalApiHandValidQueryURL(path string) string {
	return path + "?agent_id=agent-1&from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z"
}

func TestP1AnalApiHandGetNetworkMetricsMissingParams(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/network/metrics", nil)
	rec := httptest.NewRecorder()

	g.handleGetNetworkMetrics(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing params, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetNetworkMetricsDBError(t *testing.T) {
	g := P1AnalApiHandGateway(t)
	req := httptest.NewRequest(http.MethodGet, p1AnalApiHandValidQueryURL("/api/v1/analytics/network/metrics"), nil)
	rec := httptest.NewRecorder()

	g.handleGetNetworkMetrics(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetNetworkTrafficMissingParams(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/network/traffic?agent_id=agent-1", nil)
	rec := httptest.NewRecorder()

	g.handleGetNetworkTraffic(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing from/to, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetNetworkTrafficDBError(t *testing.T) {
	g := P1AnalApiHandGateway(t)
	req := httptest.NewRequest(http.MethodGet, p1AnalApiHandValidQueryURL("/api/v1/analytics/network/traffic"), nil)
	rec := httptest.NewRecorder()

	g.handleGetNetworkTraffic(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetNetworkInterfacesInvalidTimestamp(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/network/interfaces?agent_id=agent-1&from=not-a-timestamp&to=2026-01-02T00:00:00Z", nil)
	rec := httptest.NewRecorder()

	g.handleGetNetworkInterfaces(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid 'from' timestamp, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetNetworkInterfacesDBError(t *testing.T) {
	g := P1AnalApiHandGateway(t)
	req := httptest.NewRequest(http.MethodGet, p1AnalApiHandValidQueryURL("/api/v1/analytics/network/interfaces"), nil)
	rec := httptest.NewRecorder()

	g.handleGetNetworkInterfaces(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetVPNMetricsToBeforeFrom(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/vpn/metrics?agent_id=agent-1&from=2026-01-02T00:00:00Z&to=2026-01-01T00:00:00Z", nil)
	rec := httptest.NewRecorder()

	g.handleGetVPNMetrics(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 when 'to' precedes 'from', got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetVPNMetricsDBError(t *testing.T) {
	g := P1AnalApiHandGateway(t)
	req := httptest.NewRequest(http.MethodGet, p1AnalApiHandValidQueryURL("/api/v1/analytics/vpn/metrics"), nil)
	rec := httptest.NewRecorder()

	g.handleGetVPNMetrics(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetVPNTrafficMissingAgentID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/vpn/traffic?from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z", nil)
	rec := httptest.NewRecorder()

	g.handleGetVPNTraffic(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing agent_id, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetVPNTrafficDBError(t *testing.T) {
	g := P1AnalApiHandGateway(t)
	req := httptest.NewRequest(http.MethodGet, p1AnalApiHandValidQueryURL("/api/v1/analytics/vpn/traffic"), nil)
	rec := httptest.NewRecorder()

	g.handleGetVPNTraffic(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetVPNPeersMissingParams(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/vpn/peers", nil)
	rec := httptest.NewRecorder()

	g.handleGetVPNPeers(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing params, got %d", rec.Code)
	}
}

func TestP1AnalApiHandGetVPNPeersDBError(t *testing.T) {
	g := P1AnalApiHandGateway(t)
	req := httptest.NewRequest(http.MethodGet, p1AnalApiHandValidQueryURL("/api/v1/analytics/vpn/peers"), nil)
	rec := httptest.NewRecorder()

	g.handleGetVPNPeers(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}
