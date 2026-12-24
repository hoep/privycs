package main

// Coverage for cmd/gateway/agent_ip_rules_api.go
// Prefix: P1AgenIpRule

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// P1AgenIpRuleRepo builds an *AgentIPRulesRepository backed by a sqlmock DB
// whose queries error out (no expectations configured), driving each
// handler's internal-error branch after request-shape validation passes.
func P1AgenIpRuleRepo(t *testing.T) *AgentIPRulesRepository {
	dbm := newSQLMockDBManager(t)
	return &AgentIPRulesRepository{connectionPool: &ConnectionPoolManager{currentDB: dbm.GetDB()}}
}

func TestP1AgenIpRuleHandleListAgentIPRulesMissingAgentID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/agents//rules", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	rec := httptest.NewRecorder()

	handleListAgentIPRules(rec, req, nil, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing agentId, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleListAgentIPRulesDBError(t *testing.T) {
	repo := P1AgenIpRuleRepo(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/agents/agent-1/rules", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	rec := httptest.NewRecorder()

	handleListAgentIPRules(rec, req, repo, nil)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleGetAgentIPRuleInvalidRuleID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/agents/agent-1/rules/not-a-uuid", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "ruleId": "not-a-uuid"})
	rec := httptest.NewRecorder()

	handleGetAgentIPRule(rec, req, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid rule ID, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleGetAgentIPRuleDBError(t *testing.T) {
	repo := P1AgenIpRuleRepo(t)
	ruleID := "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/agents/agent-1/rules/"+ruleID, nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "ruleId": ruleID})
	rec := httptest.NewRecorder()

	handleGetAgentIPRule(rec, req, repo)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleDeleteAgentIPRuleInvalidRuleID(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/routing/agents/agent-1/rules/not-a-uuid", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "ruleId": "not-a-uuid"})
	rec := httptest.NewRecorder()

	handleDeleteAgentIPRule(rec, req, nil, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid rule ID, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleDeleteAgentIPRuleDBError(t *testing.T) {
	repo := P1AgenIpRuleRepo(t)
	ruleID := "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/routing/agents/agent-1/rules/"+ruleID, nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "ruleId": ruleID})
	rec := httptest.NewRecorder()

	handleDeleteAgentIPRule(rec, req, repo, nil)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleSetAgentIPRuleEnabledInvalidRuleID(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routing/agents/agent-1/rules/not-a-uuid/enable", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "ruleId": "not-a-uuid"})
	rec := httptest.NewRecorder()

	handleSetAgentIPRuleEnabled(rec, req, nil, nil, true)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid rule ID, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleSetAgentIPRuleEnabledDBError(t *testing.T) {
	repo := P1AgenIpRuleRepo(t)
	ruleID := "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routing/agents/agent-1/rules/"+ruleID+"/disable", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "ruleId": ruleID})
	rec := httptest.NewRecorder()

	handleSetAgentIPRuleEnabled(rec, req, repo, nil, false)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleTriggerAgentIPRulesSyncMissingAgentID(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routing/agents//rules/sync", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	rec := httptest.NewRecorder()

	handleTriggerAgentIPRulesSync(rec, req, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing agentId, got %d", rec.Code)
	}
}

func TestP1AgenIpRuleHandleTriggerAgentIPRulesSyncAgentNotConnected(t *testing.T) {
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routing/agents/agent-1/rules/sync", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	rec := httptest.NewRecorder()

	handleTriggerAgentIPRulesSync(rec, req, gw)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected 409 for a disconnected/unknown agent, got %d", rec.Code)
	}
}
