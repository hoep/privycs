package main

// Coverage tests for agent_ip_rules_api.go validation branches NOT
// already covered by agent_ip_rules_api_handlers_test.go (Phase F-240).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// handleCreateAgentIPRule -- missing rule_name (validateIPRule branch)
// ---------------------------------------------------------------------------

// CONTRACT PIN: validateIPRule returns "rule_name is required" on
// empty body. The wording is asserted because the frontend renders
// it verbatim in the rule-editor form.
func TestHandleCreateAgentIPRule_MissingRuleName_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "a-1"})
	w := httptest.NewRecorder()
	handleCreateAgentIPRule(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "rule_name") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleUpdateAgentIPRule
// ---------------------------------------------------------------------------

func TestHandleUpdateAgentIPRule_BadRuleUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{
		"agentId": "a-1",
		"ruleId":  "not-a-uuid",
	})
	w := httptest.NewRecorder()
	handleUpdateAgentIPRule(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateAgentIPRule_BadJSON_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{
		"agentId": "a-1",
		"ruleId":  "11111111-1111-1111-1111-111111111111",
	})
	w := httptest.NewRecorder()
	handleUpdateAgentIPRule(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateAgentIPRule_MissingRuleName_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{
		"agentId": "a-1",
		"ruleId":  "11111111-1111-1111-1111-111111111111",
	})
	w := httptest.NewRecorder()
	handleUpdateAgentIPRule(w, req, nil, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleSetAgentIPRuleEnabled
// ---------------------------------------------------------------------------

func TestHandleSetAgentIPRuleEnabled_BadRuleUUID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"agentId": "a-1",
		"ruleId":  "not-a-uuid",
	})
	w := httptest.NewRecorder()
	handleSetAgentIPRuleEnabled(w, req, nil, nil, true)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleTriggerAgentIPRulesSync
// ---------------------------------------------------------------------------

func TestHandleTriggerAgentIPRulesSync_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "   "})
	w := httptest.NewRecorder()
	handleTriggerAgentIPRulesSync(w, req, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
