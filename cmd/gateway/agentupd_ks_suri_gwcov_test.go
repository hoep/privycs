package main

// Additional hermetic coverage tests for:
//   - agent_updates_api.go
//   - killswitch_api.go
//   - suricata_api_query_handlers.go (non-stream handlers only)
//
// The bulk of these three files already has dedicated coverage in
// agent_updates_api_test.go, agent_updates_api_characterization_test.go,
// killswitch_api_coverage_test.go, killswitch_api_validation_test.go and
// handler_coverage_backup_suricata_test.go. This file fills the remaining
// gaps: killswitch happy-path (200) branches that reach a connected agent
// and/or the DB update path, RegisterKillSwitchRoutes route attachment, and
// the suricata alert / alert-statistics happy-path (200, populated rows)
// branches that were previously only exercised via their error paths.
//
// All tests are driven via httptest + sqlmock; no real network, exec, or
// WebSocket upgrade occurs. Helpers from the existing test files in this
// package (bksNewGateway, bksWithClaims, walkRoutes, suricataAlertRow,
// suricataAlertCols) are reused directly since this file lives in the same
// package.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ===========================================================================
// killswitch_api.go -- helpers
// ===========================================================================

// gwcovKSGatewayWithAgent builds a Gateway with one connected agent (buffered
// command channel so SendCommandToAgent succeeds) and a sqlmock-backed DB for
// the optional user_settings update path.
func gwcovKSGatewayWithAgent(t *testing.T, agentID string) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	gw := &Gateway{
		connectionPool: pool,
		agents: map[string]*AgentConnection{
			agentID: {ID: agentID, commandChannel: make(chan GatewayMessage, 1)},
		},
	}
	return gw, mock
}

func gwcovBody(t *testing.T, v interface{}) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return bytes.NewBuffer(b)
}

// ===========================================================================
// HandleEnableKillSwitch -- happy paths
// ===========================================================================

func TestGwcovKS_EnableKillSwitch_Happy_NoUserID_200(t *testing.T) {
	t.Parallel()
	gw, _ := gwcovKSGatewayWithAgent(t, "agent-ok")
	h := NewKillSwitchHandler(gw)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok", ServerIP: "10.0.0.1"}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("expected success flag: %s", w.Body.String())
	}
}

func TestGwcovKS_EnableKillSwitch_Happy_WithUserID_UpdatesDB_200(t *testing.T) {
	t.Parallel()
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	h := NewKillSwitchHandler(gw)

	mock.ExpectExec(`UPDATE user_settings SET kill_switch`).
		WithArgs(true, "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok", UserID: "user-1", AllowedIPs: []string{"1.2.3.4/32"}}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGwcovKS_EnableKillSwitch_WithUserID_DBError_StillReturns200(t *testing.T) {
	t.Parallel()
	// updateKillSwitchSetting only logs on error -- it never affects the
	// HTTP response, so this pins that the enable call still succeeds.
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	h := NewKillSwitchHandler(gw)

	mock.ExpectExec(`UPDATE user_settings SET kill_switch`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/enable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok", UserID: "user-1"}))
	w := httptest.NewRecorder()
	h.HandleEnableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDisableKillSwitch -- happy paths
// ===========================================================================

func TestGwcovKS_DisableKillSwitch_Happy_NoUserID_200(t *testing.T) {
	t.Parallel()
	gw, _ := gwcovKSGatewayWithAgent(t, "agent-ok")
	h := NewKillSwitchHandler(gw)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/disable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok"}))
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("expected success flag: %s", w.Body.String())
	}
}

func TestGwcovKS_DisableKillSwitch_Happy_WithUserID_UpdatesDB_200(t *testing.T) {
	t.Parallel()
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	h := NewKillSwitchHandler(gw)

	mock.ExpectExec(`UPDATE user_settings SET kill_switch`).
		WithArgs(false, "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/disable",
		gwcovBody(t, KillSwitchRequest{AgentID: "agent-ok", UserID: "user-1"}))
	w := httptest.NewRecorder()
	h.HandleDisableKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleToggleKillSwitch -- happy paths (Enabled=true / Enabled=false)
// ===========================================================================

func TestGwcovKS_ToggleKillSwitch_Happy_Enable_200(t *testing.T) {
	t.Parallel()
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	h := NewKillSwitchHandler(gw)

	mock.ExpectExec(`UPDATE user_settings SET kill_switch`).
		WithArgs(true, "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/toggle",
		gwcovBody(t, KillSwitchToggleRequest{UserID: "user-1", Enabled: true}))
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "enabled") {
		t.Errorf("expected 'enabled' in message: %s", w.Body.String())
	}
}

func TestGwcovKS_ToggleKillSwitch_Happy_Disable_200(t *testing.T) {
	t.Parallel()
	gw, mock := gwcovKSGatewayWithAgent(t, "agent-ok")
	h := NewKillSwitchHandler(gw)

	mock.ExpectExec(`UPDATE user_settings SET kill_switch`).
		WithArgs(false, "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/killswitch/toggle",
		gwcovBody(t, KillSwitchToggleRequest{UserID: "user-1", Enabled: false}))
	w := httptest.NewRecorder()
	h.HandleToggleKillSwitch(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "disabled") {
		t.Errorf("expected 'disabled' in message: %s", w.Body.String())
	}
}

// ===========================================================================
// updateKillSwitchSetting -- direct call, DB-nil branch (log-only, no panic)
// ===========================================================================

func TestGwcovKS_UpdateKillSwitchSetting_NilDB_NoPanic(t *testing.T) {
	t.Parallel()
	gw := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	h := NewKillSwitchHandler(gw)
	// Must not panic even though the DB is unavailable.
	h.updateKillSwitchSetting(nil, "", false) //nolint:staticcheck // exercising nil-safety of the guard
}

// ===========================================================================
// GetFirstConnectedAgentID -- direct coverage of the iteration helper
// ===========================================================================

func TestGwcovKS_GetFirstConnectedAgentID_EmptyMap(t *testing.T) {
	t.Parallel()
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	if got := gw.GetFirstConnectedAgentID(); got != "" {
		t.Errorf("want empty string, got %q", got)
	}
}

func TestGwcovKS_GetFirstConnectedAgentID_ReturnsAgent(t *testing.T) {
	t.Parallel()
	gw := &Gateway{agents: map[string]*AgentConnection{
		"agent-only": {ID: "agent-only"},
	}}
	if got := gw.GetFirstConnectedAgentID(); got != "agent-only" {
		t.Errorf("want agent-only, got %q", got)
	}
}

// ===========================================================================
// RegisterKillSwitchRoutes -- route attachment
// ===========================================================================

func TestGwcovKS_RegisterKillSwitchRoutes_Attaches(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	h := NewKillSwitchHandler(gw)
	am := &AuthMiddleware{gateway: gw}
	router := mux.NewRouter()

	h.RegisterKillSwitchRoutes(router, am)

	paths := walkRoutes(t, router)
	if len(paths) == 0 {
		t.Fatal("RegisterKillSwitchRoutes attached zero routes")
	}
	found := false
	for _, p := range paths {
		if strings.Contains(p, "/killswitch/") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected a /killswitch/ route, got %v", paths)
	}
}

// ===========================================================================
// suricata_api_query_handlers.go -- HandleGetAlerts happy path (populated)
// ===========================================================================

func TestGwcovSuri_HandleGetAlerts_Happy_PopulatedRows_200(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)

	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnRows(suricataAlertRow())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alerts?agent_id=agent-1&time_range=24h&severity=high", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlerts(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"success"`) {
		t.Errorf("expected success status: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"count":1`) {
		t.Errorf("expected count=1: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "ET TROJAN Bot") {
		t.Errorf("expected alert signature in body: %s", w.Body.String())
	}
}

func TestGwcovSuri_HandleGetAlerts_Happy_EmptyResult_200(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)

	mock.ExpectQuery(`FROM suricata_alerts`).WillReturnRows(sqlmock.NewRows(suricataAlertCols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alerts?agent_id=agent-1", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlerts(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"count":0`) {
		t.Errorf("expected count=0: %s", w.Body.String())
	}
}

// ===========================================================================
// suricata_api_query_handlers.go -- HandleGetAlertStatistics happy path
// ===========================================================================

func TestGwcovSuri_HandleGetAlertStatistics_Happy_200(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)

	mock.ExpectQuery(`FROM suricata_alerts`).
		WillReturnRows(sqlmock.NewRows([]string{"total_count", "critical_count", "high_count", "medium_count", "low_count"}).
			AddRow(42, 2, 10, 20, 10))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alert-statistics?agent_id=agent-1&time_range=7d", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlertStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"success"`) {
		t.Errorf("expected success status: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total_count":42`) {
		t.Errorf("expected total_count=42: %s", w.Body.String())
	}
}

func TestGwcovSuri_HandleGetAlertStatistics_Happy_NoTimeRange_200(t *testing.T) {
	t.Parallel()
	g, mock := bksNewGateway(t)

	mock.ExpectQuery(`FROM suricata_alerts`).
		WillReturnRows(sqlmock.NewRows([]string{"total_count", "critical_count", "high_count", "medium_count", "low_count"}).
			AddRow(0, 0, 0, 0, 0))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/suricata/alert-statistics?agent_id=agent-1", nil)
	req = bksWithClaims(req)
	w := httptest.NewRecorder()
	g.HandleGetAlertStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}
