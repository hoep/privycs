package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// --- writeAgentMetrics ---

func TestP2PromMetrWriteAgentMetrics_NoDBManager(t *testing.T) {
	h := &PrometheusMetricsHandler{gateway: &Gateway{}}
	var b strings.Builder

	// dbManager is nil -> writes only the agent-connected-count gauge and
	// returns before any database access.
	h.writeAgentMetrics(&b)

	out := b.String()
	if !strings.Contains(out, "privycs_agents_connected 0") {
		t.Errorf("expected agents_connected gauge in output, got: %s", out)
	}
	if strings.Contains(out, "privycs_agents_total") {
		t.Errorf("did not expect agents_total without a dbManager, got: %s", out)
	}
}

// --- writeVPNMetrics ---

func TestP2PromMetrWriteVPNMetrics_NoDBManager(t *testing.T) {
	h := &PrometheusMetricsHandler{gateway: &Gateway{}}
	var b strings.Builder

	// dbManager is nil -> the function returns immediately without writing
	// anything.
	h.writeVPNMetrics(&b)

	if b.String() != "" {
		t.Errorf("expected no output without a dbManager, got: %s", b.String())
	}
}

// --- HandleMetrics ---

func TestP2PromMetrHandleMetrics_ReturnsPlainTextMetrics(t *testing.T) {
	h := NewPrometheusMetricsHandler(&Gateway{startupTime: time.Now()})
	req := httptest.NewRequest("GET", "/metrics", nil)
	rec := httptest.NewRecorder()

	h.HandleMetrics(rec, req)

	if rec.Code != 200 {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/plain") {
		t.Errorf("expected text/plain content type, got %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "privycs_gateway_up 1") {
		t.Errorf("expected privycs_gateway_up metric in body, got: %s", rec.Body.String())
	}
}
