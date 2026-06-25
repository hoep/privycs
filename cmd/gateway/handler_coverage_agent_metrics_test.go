package main

// Handler-level coverage tests for the aggregated agent-metrics HTTP handlers in
// agent_metrics_api.go (HandleAgentSummary / HandleVPNAggregated /
// HandleAgentStatus and the respondJSON helper), which were previously at 0%
// statement coverage.
//
// These exercise the nil-dbManager fallback branch of each handler: with no
// database wired the handlers must return their documented "fallback" /
// "database_unavailable" JSON payload at HTTP 200 instead of dereferencing a nil
// *sql.DB. An empty agents map keeps GetConnectedAgents() from touching the DB.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func newAgentMetricsHandlerNoDB() *AgentMetricsAPIHandler {
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
		dbManager:   nil,
	}
	return NewAgentMetricsAPIHandler(g)
}

func TestHandleAgentSummary_NoDB_Fallback200(t *testing.T) {
	t.Parallel()
	h := newAgentMetricsHandlerNoDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/summary", nil)
	w := httptest.NewRecorder()
	h.HandleAgentSummary(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"source":"live_agents_fallback"`) {
		t.Errorf("expected fallback source: %s", body)
	}
	if !strings.Contains(body, `"total_agents":0`) {
		t.Errorf("expected zero agents: %s", body)
	}
}

func TestHandleVPNAggregated_NoDB_Fallback200(t *testing.T) {
	t.Parallel()
	h := newAgentMetricsHandlerNoDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/vpn/aggregated", nil)
	w := httptest.NewRecorder()
	h.HandleVPNAggregated(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"source":"database_unavailable"`) {
		t.Errorf("expected database_unavailable source: %s", body)
	}
	if !strings.Contains(body, `"status":"disconnected"`) {
		t.Errorf("expected disconnected metrics flow: %s", body)
	}
}

func TestHandleAgentStatus_NoDB_Fallback200(t *testing.T) {
	t.Parallel()
	h := newAgentMetricsHandlerNoDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/status", nil)
	w := httptest.NewRecorder()
	h.HandleAgentStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"source":"live_agents_fallback"`) {
		t.Errorf("expected fallback source: %s", body)
	}
	if !strings.Contains(body, `"agents":[]`) {
		t.Errorf("expected empty agents array: %s", body)
	}
}

func TestAgentMetricsRespondJSON_EncodesPayload(t *testing.T) {
	t.Parallel()
	h := newAgentMetricsHandlerNoDB()
	w := httptest.NewRecorder()
	h.respondJSON(w, map[string]string{"hello": "world"})

	if !strings.Contains(w.Body.String(), `"hello":"world"`) {
		t.Errorf("respondJSON did not encode payload: %s", w.Body.String())
	}
}
