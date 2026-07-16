package main

// Coverage tests for suricata_api_handlers.go (HandleGetStatus happy/defaults
// path, HandleInstall). Prefix: TestT12SAH. Reuses t12SvcNewGateway /
// t12SvcWithClaims (suricata_api_service_handlers_t12_test.go) and
// gw3AgentWSPair (pure_misc_gw3_test.go), all in the same package.

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// errT12PersistBoom simulates the commands INSERT failing so HandleInstall's
// tracked dispatch returns a persistence error (the sole synchronous 500 path).
var errT12PersistBoom = errors.New("t12: simulated commands INSERT failure")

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

// After the tracked-path migration the ONLY synchronous 500 from HandleInstall is
// a persistence failure: the command must be recorded before it leaves the gateway,
// so if the `INSERT INTO commands` fails the operator is told the install could not
// be dispatched (WEBSOCKET_ERROR) rather than being handed a session for work with
// no tracked row. (The old "nil Conn -> synchronous SendMessage error" 500 no longer
// exists: broadcastToAgent is non-blocking and never errors; an unreachable but
// connected agent now yields a persisted command whose delivery failure is resolved
// asynchronously by the tracker's timeout, not a synchronous 500.)
func TestT12SAHInstall_PersistError_500(t *testing.T) {
	t.Parallel()
	g, mock := t12SvcNewGateway(t)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1"}
	// No matching INSERT expectation -> SendCommand's persist fails.
	mock.ExpectExec(`INSERT INTO commands`).WillReturnError(errT12PersistBoom)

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
	g, mock := t12SvcNewGateway(t)
	agent, _ := gw3AgentWSPair(t)
	// dispatchCommandToAgent resolves the target via GetAgentByID, which matches on
	// the agent's ID field (not the map key), so it must equal req.AgentID.
	agent.ID = "agent-1"
	g.agents["agent-1"] = agent
	// Tracked dispatch persists the command before returning; the connected agent
	// makes dispatchCommandToAgent succeed -> 200 with the progress session id.
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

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
