package main

// Coverage tests for agent_metrics_agent_specific.go validation
// branches (Phase F-308).

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleAgentClientBreakdown_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	h := &AgentMetricsAPIHandler{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	h.handleAgentClientBreakdown(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleAgentClientHistory_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	h := &AgentMetricsAPIHandler{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	h.handleAgentClientHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
