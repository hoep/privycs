package main

// Coverage tests for agent_ip_rules_api.go handler validation
// branches (Phase F-225).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleListAgentIPRules_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	handleListAgentIPRules(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetAgentIPRule_BadRuleID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"ruleId": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleGetAgentIPRule(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateAgentIPRule_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	handleCreateAgentIPRule(w, req, nil, g)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateAgentIPRule_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	handleCreateAgentIPRule(w, req, nil, g)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteAgentIPRule_BadRuleID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"agentId": "agent-1", "ruleId": "not-a-uuid",
	})
	w := httptest.NewRecorder()
	handleDeleteAgentIPRule(w, req, nil, g)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
