package main

// Coverage tests for previously-untested MTU/fragmentation HTTP handlers in
// mtu_fragmentation_api.go.
//
// All tests drive the handlers via httptest + sqlmock; no real database,
// network, or exec is touched. Each handler is exercised on its happy path
// plus reachable error branches (400 bad/missing param, 404 not found,
// 500 DB error). The frag-stats cache accessors (UpdateFragStats/GetFragStats)
// are exercised directly because they are pure in-memory helpers.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// mtuCovGateway builds a Gateway whose connectionPool resolves to the mocked
// *sql.DB and whose mtuFragHandler is wired to that same Gateway.
func mtuCovGateway(t *testing.T) (*Gateway, *MTUFragmentationHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}
	h := NewMTUFragmentationHandler(g)
	g.mtuFragHandler = h
	return g, h, mock
}

// mtuVPNConnColumns mirrors the 9-column SELECT in ListVPNConnectionsForMTURows.
var mtuVPNConnColumns = []string{
	"id", "conn_name", "is_connected", "interface_id", "interface_name",
	"interface_role", "interface_mtu", "agent_id", "protocol",
}

// ===========================================================================
// UpdateFragStats / GetFragStats -- pure in-memory cache accessors
// ===========================================================================

func TestMtuCov_UpdateAndGetFragStats(t *testing.T) {
	_, h, _ := mtuCovGateway(t)

	if got := h.GetFragStats("missing-agent"); got != nil {
		t.Fatalf("expected nil for unknown agent, got %+v", got)
	}

	stats := &AgentFragStats{
		IPFragFails: 5,
		PerInterface: map[string]*InterfaceFragStat{
			"wg0": {InterfaceName: "wg0", TxErrors: 1, MTU: 1420},
		},
	}
	h.UpdateFragStats("agent-1", stats)

	got := h.GetFragStats("agent-1")
	if got == nil {
		t.Fatal("expected stats for agent-1, got nil")
	}
	if got.AgentID != "agent-1" {
		t.Errorf("expected AgentID to be set to agent-1, got %q", got.AgentID)
	}
	if got.Timestamp.IsZero() {
		t.Error("expected Timestamp to be set by UpdateFragStats")
	}
	if got.IPFragFails != 5 {
		t.Errorf("expected IPFragFails=5, got %d", got.IPFragFails)
	}
}

// ===========================================================================
// HandleGetMTUWarnings
// ===========================================================================

func TestMtuCov_GetMTUWarnings_DBError(t *testing.T) {
	g, _, mock := mtuCovGateway(t)
	mock.ExpectQuery("FROM \\(").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/mtu/warnings", nil)
	rr := httptest.NewRecorder()
	g.mtuFragHandler.HandleGetMTUWarnings(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on DB error, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestMtuCov_GetMTUWarnings_EmptyNoFragmentation(t *testing.T) {
	g, _, mock := mtuCovGateway(t)
	// One WireGuard peer with MTU above recommended but NO frag stats reported
	// -> handler must skip it (warning only on actual fragmentation evidence).
	rows := sqlmock.NewRows(mtuVPNConnColumns).
		AddRow(1, "peer-a", true, 10, "wg0", "server", 1500, "agent-1", "wireguard")
	mock.ExpectQuery("FROM \\(").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/mtu/warnings", nil)
	rr := httptest.NewRecorder()
	g.mtuFragHandler.HandleGetMTUWarnings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var resp struct {
		Success      bool             `json:"success"`
		Warnings     []PeerMTUWarning `json:"warnings"`
		WarningCount int              `json:"warning_count"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.WarningCount != 0 || len(resp.Warnings) != 0 {
		t.Errorf("expected zero warnings without fragmentation evidence, got %d", resp.WarningCount)
	}
}

func TestMtuCov_GetMTUWarnings_CriticalWithFragmentation(t *testing.T) {
	g, h, mock := mtuCovGateway(t)
	// Report fragmentation evidence for the interface so the warning fires.
	h.UpdateFragStats("agent-1", &AgentFragStats{
		PerInterface: map[string]*InterfaceFragStat{
			"wg0": {InterfaceName: "wg0", TxErrors: 7, MTU: 1500},
		},
	})
	// interface_mtu 1500, recommended for wireguard server is well below, delta>60 -> critical
	rows := sqlmock.NewRows(mtuVPNConnColumns).
		AddRow(1, "peer-a", true, 10, "wg0", "server", 1500, "agent-1", "wireguard").
		// overlay_providers must be skipped entirely
		AddRow(2, "peer-b", true, 11, "wg1", "overlay_providers", 1500, "agent-1", "wireguard")
	mock.ExpectQuery("FROM \\(").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/mtu/warnings", nil)
	rr := httptest.NewRecorder()
	g.mtuFragHandler.HandleGetMTUWarnings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var resp struct {
		Warnings []PeerMTUWarning `json:"warnings"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Warnings) != 1 {
		t.Fatalf("expected exactly one warning (overlay_providers skipped), got %d", len(resp.Warnings))
	}
	if resp.Warnings[0].Severity != "critical" {
		t.Errorf("expected critical severity for large MTU delta, got %q", resp.Warnings[0].Severity)
	}
}

// ===========================================================================
// HandleGetPeerMTUStatus
// ===========================================================================

func TestMtuCov_GetPeerMTUStatus_MissingParam(t *testing.T) {
	g, _, _ := mtuCovGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/mtu/peer", nil)
	rr := httptest.NewRecorder()
	g.mtuFragHandler.HandleGetPeerMTUStatus(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing peer_id, got %d", rr.Code)
	}
}

func TestMtuCov_GetPeerMTUStatus_NotFound(t *testing.T) {
	g, _, mock := mtuCovGateway(t)
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs("999").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/mtu/peer?peer_id=999", nil)
	rr := httptest.NewRecorder()
	g.mtuFragHandler.HandleGetPeerMTUStatus(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown peer, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestMtuCov_GetPeerMTUStatus_DBError(t *testing.T) {
	g, _, mock := mtuCovGateway(t)
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs("5").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/mtu/peer?peer_id=5", nil)
	rr := httptest.NewRecorder()
	g.mtuFragHandler.HandleGetPeerMTUStatus(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on DB error, got %d", rr.Code)
	}
}

func TestMtuCov_GetPeerMTUStatus_OK(t *testing.T) {
	g, h, mock := mtuCovGateway(t)
	h.UpdateFragStats("agent-9", &AgentFragStats{
		IPFragFails: 3,
		PerInterface: map[string]*InterfaceFragStat{
			"wg0": {InterfaceName: "wg0", TxDropped: 2, MTU: 1500},
		},
	})
	cols := []string{"interface_role", "mtu", "agent_id", "interface_name"}
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs("7").
		WillReturnRows(sqlmock.NewRows(cols).AddRow("server", 1500, "agent-9", "wg0"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/mtu/peer?peer_id=7", nil)
	rr := httptest.NewRecorder()
	g.mtuFragHandler.HandleGetPeerMTUStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var resp struct {
		Success bool   `json:"success"`
		Status  string `json:"status"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.Status != "critical" {
		t.Errorf("expected critical status for 1500 MTU, got %q", resp.Status)
	}
}

// ===========================================================================
// handleGetFragmentationAnalytics
// ===========================================================================

func TestMtuCov_FragAnalytics_DBError(t *testing.T) {
	g, _, mock := mtuCovGateway(t)
	mock.ExpectQuery("FROM fragmentation_metrics_5min").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/fragmentation", nil)
	rr := httptest.NewRecorder()
	g.handleGetFragmentationAnalytics(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on DB error, got %d", rr.Code)
	}
}

func TestMtuCov_FragAnalytics_OKDefaultRange(t *testing.T) {
	g, _, mock := mtuCovGateway(t)
	// No time_range -> defaults to 1d -> fragmentation_metrics_5min (aggregate cols).
	cols := []string{
		"time", "agent_id", "interface_name", "ip_frag_fails", "ip_frag_creates",
		"tx_errors", "tx_dropped", "rx_errors", "mtu",
	}
	rows := sqlmock.NewRows(cols).
		AddRow(time.Now(), "agent-1", "wg0", int64(2), int64(4), int64(1), int64(0), int64(0), 1420)
	mock.ExpectQuery("FROM fragmentation_metrics_5min").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/fragmentation?agent_id=agent-1", nil)
	rr := httptest.NewRecorder()
	g.handleGetFragmentationAnalytics(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var resp struct {
		Success    bool   `json:"success"`
		DataPoints int    `json:"data_points"`
		TimeRange  string `json:"time_range"`
		Table      string `json:"table"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.DataPoints != 1 {
		t.Errorf("expected 1 data point, got %d", resp.DataPoints)
	}
	if resp.TimeRange != "1d" || resp.Table != "fragmentation_metrics_5min" {
		t.Errorf("unexpected range/table: %q / %q", resp.TimeRange, resp.Table)
	}
}

func TestMtuCov_FragAnalytics_HourlyRange(t *testing.T) {
	g, _, mock := mtuCovGateway(t)
	cols := []string{
		"time", "agent_id", "interface_name", "ip_frag_fails", "ip_frag_creates",
		"tx_errors", "tx_dropped", "rx_errors", "mtu",
	}
	mock.ExpectQuery("FROM fragmentation_metrics_hourly").
		WillReturnRows(sqlmock.NewRows(cols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/fragmentation?time_range=1w", nil)
	rr := httptest.NewRecorder()
	g.handleGetFragmentationAnalytics(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var resp struct {
		Table string `json:"table"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Table != "fragmentation_metrics_hourly" {
		t.Errorf("expected hourly table for 1w range, got %q", resp.Table)
	}
}
