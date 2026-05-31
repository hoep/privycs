package main

// Coverage tests for site_gateway_latency_api.go validation
// branches (Phase F-278).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// handleGetLatestSiteGatewayLatency
// ---------------------------------------------------------------------------

func TestHandleGetLatestSiteGatewayLatency_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetLatestSiteGatewayLatency(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleGetSiteGatewayLatencyHistory
// ---------------------------------------------------------------------------

func TestHandleGetSiteGatewayLatencyHistory_MissingParams_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetSiteGatewayLatencyHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: time_range allow-list is {1h, 6h, 1d, 1w, 1m, 1y}.
// Each one maps to a specific aggregate table; unknown values would
// silently fall through to no data. Reject up front.
func TestHandleGetSiteGatewayLatencyHistory_InvalidTimeRange_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?agent_id=a&gateway_id=g&time_range=10y", nil)
	w := httptest.NewRecorder()
	g.handleGetSiteGatewayLatencyHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "1h, 6h") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleGetSiteGatewayLatencyHistory_BadFrom_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?agent_id=a&gateway_id=g&from=garbage&to=2026-01-01T00:00:00Z", nil)
	w := httptest.NewRecorder()
	g.handleGetSiteGatewayLatencyHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetSiteGatewayLatencyHistory_BadTo_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?agent_id=a&gateway_id=g&from=2026-01-01T00:00:00Z&to=garbage", nil)
	w := httptest.NewRecorder()
	g.handleGetSiteGatewayLatencyHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: to must be after from. Inverted range -> 400 with
// clear message; would otherwise silently return zero rows.
func TestHandleGetSiteGatewayLatencyHistory_ToBeforeFrom_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?agent_id=a&gateway_id=g&from=2026-02-01T00:00:00Z&to=2026-01-01T00:00:00Z", nil)
	w := httptest.NewRecorder()
	g.handleGetSiteGatewayLatencyHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "after") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleGetServerHealthRanking
// ---------------------------------------------------------------------------

func TestHandleGetServerHealthRanking_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleGetServerHealthRanking(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
