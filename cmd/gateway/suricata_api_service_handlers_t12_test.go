package main

// Coverage tests for suricata_api_service_handlers.go (HandleServiceControl,
// HandleUpdateConfig). Prefix: TestT12SVC.
//
// Strategy: httptest + sqlmock-backed Gateway (mirrors bksNewGateway in
// handler_coverage_backup_suricata_test.go); real in-process websocket pair
// (gw3AgentWSPair, defined in pure_misc_gw3_test.go, same package) for the
// SendMessage success branch.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// t12SvcNewGateway builds a Gateway whose dbManager/connectionPool both
// resolve to the same sqlmock-backed *sql.DB, with an empty agents map ready
// for population by individual tests.
func t12SvcNewGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:              &DatabaseManager{connectionPool: pool},
		connectionPool:         pool,
		agents:                 map[string]*AgentConnection{},
		suricataSessionManager: NewSuricataSessionManager(),
		// HandleInstall now dispatches suricata.install on the tracked path
		// (DispatchTrackedCommand -> commandTracker.SendCommand), so the fixture
		// must supply a commandTracker or the persist step nil-panics. Minimal,
		// monitor NOT started (mirrors ctdGateway); tests that dispatch set the
		// INSERT INTO commands expectation on the returned mock.
		commandTracker: &CommandTracker{
			db:          db,
			commands:    make(map[uuid.UUID]*Command),
			agentIndex:  make(map[string][]uuid.UUID),
			stopMonitor: make(chan struct{}),
		},
	}, mock
}

// t12SvcWithClaims attaches a minimal authenticated admin JWTClaims to the
// request context so handlers gated on ctxKeyUserClaims proceed past 401.
func t12SvcWithClaims(r *http.Request) *http.Request {
	claims := &JWTClaims{Role: "admin", Email: "t12@test.com"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// ===========================================================================
// HandleServiceControl
// ===========================================================================

func TestT12SVCServiceControl_InvalidAction_400(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	// No /start, /stop, /restart suffix -> action stays empty -> invalid.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/bogus",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleServiceControl(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "VALIDATION_ERROR") {
		t.Errorf("expected VALIDATION_ERROR, got %s", w.Body.String())
	}
}

func TestT12SVCServiceControl_ValidationFail_400(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	// Valid action via URL suffix, but empty agent_id fails validation.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/start",
		bytes.NewBufferString(`{"agent_id":""}`))
	w := httptest.NewRecorder()
	g.HandleServiceControl(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12SVCServiceControl_NoClaims_401(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/start",
		bytes.NewBufferString(`{"agent_id":"agent-1"}`))
	w := httptest.NewRecorder()
	g.HandleServiceControl(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12SVCServiceControl_AgentOffline_404(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/stop",
		bytes.NewBufferString(`{"agent_id":"agent-1"}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleServiceControl(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "AGENT_OFFLINE") {
		t.Errorf("expected AGENT_OFFLINE, got %s", w.Body.String())
	}
}

func TestT12SVCServiceControl_WebSocketError_500(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)
	// Agent present but with a nil Conn -> SendMessage returns ErrAgentNotFound.
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1"}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/restart",
		bytes.NewBufferString(`{"agent_id":"agent-1"}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleServiceControl(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "WEBSOCKET_ERROR") {
		t.Errorf("expected WEBSOCKET_ERROR, got %s", w.Body.String())
	}
}

func TestT12SVCServiceControl_Success_200(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)
	agent, _ := gw3AgentWSPair(t)
	g.agents["agent-1"] = agent

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/start",
		bytes.NewBufferString(`{"agent_id":"agent-1"}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleServiceControl(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"success"`) {
		t.Errorf("expected success status, got %s", w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateConfig
// ===========================================================================

func TestT12SVCUpdateConfig_ValidationFail_400(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/config",
		bytes.NewBufferString(`{"agent_id":"agent-1","ban_duration_critical":"not-a-duration"}`))
	w := httptest.NewRecorder()
	g.HandleUpdateConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12SVCUpdateConfig_NoClaims_401(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/config",
		bytes.NewBufferString(`{"agent_id":"agent-1"}`))
	w := httptest.NewRecorder()
	g.HandleUpdateConfig(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

// With zero sqlmock expectations queued, GetConfig, GetLatestStatus and
// UpsertConfig all fail in sequence -> the handler's UpsertConfig error
// branch returns 500 INTERNAL_ERROR. This exercises the "no existing
// config, not installed, use placeholder defaults" branch plus the upsert
// failure branch in one pass.
func TestT12SVCUpdateConfig_UpsertError_500(t *testing.T) {
	t.Parallel()
	g, _ := t12SvcNewGateway(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/config",
		bytes.NewBufferString(`{"agent_id":"agent-1","auto_ban_enabled":true}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleUpdateConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "INTERNAL_ERROR") {
		t.Errorf("expected INTERNAL_ERROR, got %s", w.Body.String())
	}
}

// Upsert succeeds (single ExpectExec matches the INSERT ... suricata_config
// query, regardless of the earlier failed GetConfig/GetLatestStatus reads),
// and the agent is offline -> 200 success with the "will apply on
// reconnect" branch.
func TestT12SVCUpdateConfig_Success_AgentOffline_200(t *testing.T) {
	t.Parallel()
	g, mock := t12SvcNewGateway(t)
	mock.ExpectExec(`INSERT INTO suricata_config`).WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/config",
		bytes.NewBufferString(`{"agent_id":"agent-1","threshold_count":5}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleUpdateConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"success"`) {
		t.Errorf("expected success status, got %s", w.Body.String())
	}
}

// Same as above but the agent IS connected -> exercises the "send live
// update" branch via a real websocket pair.
func TestT12SVCUpdateConfig_Success_AgentConnected_200(t *testing.T) {
	t.Parallel()
	g, mock := t12SvcNewGateway(t)
	mock.ExpectExec(`INSERT INTO suricata_config`).WillReturnResult(sqlmock.NewResult(1, 1))
	agent, _ := gw3AgentWSPair(t)
	g.agents["agent-1"] = agent

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/suricata/config",
		bytes.NewBufferString(`{"agent_id":"agent-1","respect_crowdsec_whitelist":true}`))
	req = t12SvcWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleUpdateConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}
