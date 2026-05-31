package main

// Coverage tests for agent_metrics_history.go validation branches
// (Phase F-292).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newMetricsHandler() *AgentMetricsAPIHandler {
	// gateway field is dereferenced in the limit-check branch only if
	// limit is in range; we hit the range-fail branch first.
	return &AgentMetricsAPIHandler{}
}

// CONTRACT PIN: limit bounded [1, 200]. Above 200 -> 400. This is
// a query budget guard -- DB query without LIMIT would scan the
// full TimescaleDB hypertable.
func TestHandleServerMetricsHistory_LimitTooHigh_400(t *testing.T) {
	t.Parallel()
	h := newMetricsHandler()
	req := httptest.NewRequest(http.MethodGet,
		"/x?limit=500", nil)
	w := httptest.NewRecorder()
	h.handleServerMetricsHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "1 and 200") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleServerMetricsHistory_LimitZero_400(t *testing.T) {
	t.Parallel()
	h := newMetricsHandler()
	req := httptest.NewRequest(http.MethodGet, "/x?limit=0", nil)
	w := httptest.NewRecorder()
	h.handleServerMetricsHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleVPNMetricsHistory_LimitTooHigh_400(t *testing.T) {
	t.Parallel()
	h := newMetricsHandler()
	req := httptest.NewRequest(http.MethodGet, "/x?limit=500", nil)
	w := httptest.NewRecorder()
	h.handleVPNMetricsHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleBandwidthHistory_LimitTooHigh_400(t *testing.T) {
	t.Parallel()
	h := newMetricsHandler()
	req := httptest.NewRequest(http.MethodGet, "/x?limit=500", nil)
	w := httptest.NewRecorder()
	h.handleBandwidthHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
