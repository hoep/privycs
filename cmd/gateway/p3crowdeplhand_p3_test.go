package main

// Coverage tests for cmd/gateway/crowdsec_deploy_handler.go (Phase P3 batch).
// Prefix: P3CrowDeplHand
//
// handleCrowdSecInstallStream (WebSocket upgrade) and RegisterCrowdSecDeployRoutes
// are out of scope (real network/websocket state). We cover:
//   - NewCrowdSecDeploySessionManager: trivial constructor
//   - handleCrowdSecInstallProgress: pure branch logic (invalid step early
//     return; valid step with a nil crowdsecSessionManager, no panic)
//   - handleCrowdSecDeployWithSession: validation branches that return before
//     any DB/agent-dispatch call (bad JSON, missing agent_id, agent not
//     connected)

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ============================================================================
// NewCrowdSecDeploySessionManager -- trivial constructor
// ============================================================================

func TestP3CrowDeplHand_NewCrowdSecDeploySessionManager_NotNil(t *testing.T) {
	t.Parallel()
	sm := NewCrowdSecDeploySessionManager()
	if sm == nil {
		t.Fatal("constructor returned nil")
	}
	if sm.SuricataSessionManager == nil {
		t.Fatal("embedded SuricataSessionManager must be initialized")
	}
}

// ============================================================================
// handleCrowdSecInstallProgress -- pure branch logic, no network
// ============================================================================

func TestP3CrowDeplHand_HandleCrowdSecInstallProgress_InvalidStepReturnsEarly(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"step":     "not-a-real-step",
			"progress": 50.0,
			"status":   "running",
		},
	}
	// Should return without touching crowdsecSessionManager (nil) and without panic.
	g.handleCrowdSecInstallProgress(agent, msg)
}

func TestP3CrowDeplHand_HandleCrowdSecInstallProgress_ValidStepNilSessionManagerNoPanic(t *testing.T) {
	t.Parallel()
	g := &Gateway{} // crowdsecSessionManager is nil
	agent := &AgentConnection{ID: "agent-2"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"step":     "packages",
			"progress": 42.0,
			"status":   "running",
			"log":      "installing packages",
		},
	}
	g.handleCrowdSecInstallProgress(agent, msg)
}

func TestP3CrowDeplHand_HandleCrowdSecInstallProgress_ErrorStatusNilSessionManagerNoPanic(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-3"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"step":     "verify",
			"progress": 90.0,
			"status":   "error",
			"error":    "verification failed",
		},
	}
	g.handleCrowdSecInstallProgress(agent, msg)
}

// ============================================================================
// handleCrowdSecDeployWithSession -- validation branches only
// ============================================================================

func TestP3CrowDeplHand_HandleCrowdSecDeployWithSession_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/crowdsec/deploy",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	g.handleCrowdSecDeployWithSession(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3CrowDeplHand_HandleCrowdSecDeployWithSession_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/crowdsec/deploy",
		bytes.NewBufferString(`{"configure_ipset":true}`))
	w := httptest.NewRecorder()
	g.handleCrowdSecDeployWithSession(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3CrowDeplHand_HandleCrowdSecDeployWithSession_AgentNotConnected_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/crowdsec/deploy",
		bytes.NewBufferString(`{"agent_id":"agent-does-not-exist"}`))
	w := httptest.NewRecorder()
	g.handleCrowdSecDeployWithSession(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}
