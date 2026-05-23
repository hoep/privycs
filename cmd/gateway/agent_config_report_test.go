package main

// Tests for agent_config_report.go validation paths. The full happy
// path needs sqlmock through gw.dbManager.GetDB() for both
// updateAgentActualState and logAgentApplyAction -- out of scope for
// this commit; pinning the 2 validation branches (bad JSON + agent
// ID mismatch).

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ============================================================================
// handleAgentConfigReport -- validation branches
// ============================================================================

func TestGateway_handleAgentConfigReport_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/agents/agent-x/config/report",
		strings.NewReader("not-json"))
	r = withAgentID(t, r, "agent-x")
	w := httptest.NewRecorder()
	gw.handleAgentConfigReport(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("bad JSON should return 400, got %d", w.Code)
	}
}

// CONTRACT PIN: the URL agent_id MUST match the body's agent_id. This
// is a defence-in-depth check -- if they differ, return 400 even
// though the URL value would otherwise be authoritative. A regression
// that skipped this check would let a compromised agent report state
// changes on behalf of a different agent.
func TestGateway_handleAgentConfigReport_AgentIDMismatchReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := ReportActualStateRequest{
		AgentID:     "DIFFERENT-AGENT", // mismatch
		ModuleName:  "wireguard",
		ApplyStatus: "ok",
	}
	body, _ := json.Marshal(req)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/agents/agent-x/config/report",
		bytes.NewReader(body))
	r = withAgentID(t, r, "agent-x")
	w := httptest.NewRecorder()
	gw.handleAgentConfigReport(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("agent_id mismatch should return 400, got %d", w.Code)
	}
}
