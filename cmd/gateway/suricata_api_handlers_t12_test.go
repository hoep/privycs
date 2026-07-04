package main

// Coverage tests for suricata_api_handlers.go (HandleGetStatus happy/defaults
// path, HandleInstall). Prefix: TestT12SAH. Reuses t12SvcNewGateway /
// t12SvcWithClaims (suricata_api_service_handlers_t12_test.go) and
// gw3AgentWSPair (pure_misc_gw3_test.go), all in the same package.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ===========================================================================
// HandleGetStatus
// ===========================================================================

// With zero sqlmock expectations queued, GetLatestStatus, GetConfig and all
// four severity-filtered GetAlerts calls fail -> the handler falls back to
// its "no status found" defaults and zero alert counts, still returning 200.
func TestT12SAHGetStatus_DefaultsNoRecords_200(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/status?agent_id=agent-1", nil)
	w := httptest.NewRecorder()
	g.HandleGetStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"installed":false`) {
		t.Errorf("expected installed:false default, got %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"alerts_critical":0`) {
		t.Errorf("expected zero alert counts, got %s", w.Body.String())
	}
}

// ===========================================================================
// HandleInstall
// ===========================================================================

func TestT12SAHInstall_BadJSON_400(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/install",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleInstall(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12SAHInstall_ValidationFail_400(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	// Missing home_net -> validateInstallRequest fails.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/install",
		bytes.NewBufferString(`{"agent_id":"agent-1","interface":"eth0"}`))
	w := httptest.NewRecorder()
	g.HandleInstall(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12SAHInstall_NoClaims_401(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/install",
		bytes.NewBufferString(`{"agent_id":"agent-1","interface":"eth0","home_net":"10.0.0.0/8"}`))
	w := httptest.NewRecorder()
	g.HandleInstall(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12SAHInstall_AgentOffline_404(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/install",
		bytes.NewBufferString(`{"agent_id":"agent-1","interface":"eth0","home_net":"10.0.0.0/8"}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleInstall(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12SAHInstall_WebSocketError_500(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1"} // nil Conn -> SendMessage fails

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/install",
		bytes.NewBufferString(`{"agent_id":"agent-1","interface":"eth0","home_net":"10.0.0.0/8"}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleInstall(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "WEBSOCKET_ERROR") {
		t.Errorf("expected WEBSOCKET_ERROR, got %s", w.Body.String())
	}
}

func TestT12SAHInstall_Success_200(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)
	agent, _ := gw3AgentWSPair(t)
	g.agents["agent-1"] = agent

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/install",
		bytes.NewBufferString(`{"agent_id":"agent-1","interface":"eth0","home_net":"10.0.0.0/8"}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleInstall(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "session_id") {
		t.Errorf("expected session_id in response, got %s", w.Body.String())
	}
}
