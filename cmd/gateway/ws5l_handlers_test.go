package main

// WS5 (batch L) coverage for additional SIMPLE read-only HTTP handlers, in the
// same style as the earlier WS5/WS5b..WS5k batches: httptest + a sqlmock-backed
// Gateway (newReadHandlerGateway from simple_read_handlers_coverage_test.go) for
// the DB-driven handlers. Each test asserts the documented status code and
// response-body shape on happy / empty / DB-error / guard branches.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   APIHandlers.HandleStatus                                 (gateway_handlers.go)
//   APIHandlers.HandleAgentList                              (gateway_handlers.go)
//   APIHandlers.HandleDashboardStats                         (gateway_handlers.go)
//   Gateway.HandleExportAuditLog                             (audit_log_api.go)
//   Gateway.handleAdaptiveMetricsHistory (DB-error branch)   (security_metrics_api.go)
//   Gateway.handleGetPeerClientConfig (not-found + DB-error) (wireguard_client_config.go)
//   DataRetentionAPIHandler.handleGetAggregationConfigHistory(data_retention_routes.go)
//
// SKIPPED (and why), encountered while sweeping the remaining 0% GET handlers:
//   Gateway.HandleCrossProtocolHealthCheck -- launches
//       ProcessCrossProtocolHealthRerouting in a background goroutine that keeps
//       touching the sqlmock DB after the handler returns, racing the t.Cleanup
//       db.Close() (data race / use-after-close), out of scope.
//   Gateway.handleCheckGeolocationUpdate / handleDownloadGeolocationUpdate --
//       call fetchLatestRelease() which makes a live GitHub HTTP request;
//       network I/O is out of scope for this sweep.
//   PostureReportHandler.getActiveRules / SuricataRateLimiter.GetStats --
//       not HTTP handlers (no http.ResponseWriter/*http.Request signature).
//   SystemUpdatesAPIHandler.HandleCheckUpdates -- shells out to the host package
//       manager (apt/pacman/dnf/...), i.e. exec, out of scope.
//   Gateway.HandleGetBackupMount / HandleListRemoteBackups -- their happy path
//       runs checkMountStatus (`mountpoint -q /mnt/privycs-backup`) + os.ReadDir,
//       which reads live host state (the dev host actually has that path mounted
//       with real backups); the result is environment-dependent, so these are
//       left to integration coverage.
//   handleAdaptiveMetricsHistory happy-with-rows -- the table selector + raw
//       metrics query need a populated retention config + metrics table; only the
//       DB-error (table-selection-failed -> 500) branch is exercised here.
//   handleGetPeerClientConfig happy-with-row -- decrypts the peer/preshared keys
//       (encryption round-trip + AWG merge); only the not-found and DB-error
//       branches are exercised here.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// --- APIHandlers.HandleStatus / HandleAgentList / HandleDashboardStats -------
//
// These read the in-memory connected-agents map (empty in newReadHandlerGateway)
// and, for status/dashboard, dbManager.HealthCheck() which pings the sqlmock DB.
// With no ExpectPing registered the ping returns an error -> HealthCheck() ==
// false, but the handlers still respond 200 with a well-formed envelope.

func TestWS5L_HandleStatus_OK(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	h := NewAPIHandlers(g)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	w := httptest.NewRecorder()
	h.HandleStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		GatewayStatus string        `json:"gateway_status"`
		AgentsCount   int           `json:"agents_count"`
		Agents        []interface{} `json:"agents"`
		Database      bool          `json:"database"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (%s)", err, w.Body.String())
	}
	if resp.GatewayStatus != "operational" || resp.AgentsCount != 0 || len(resp.Agents) != 0 {
		t.Errorf("unexpected status body: %+v", resp)
	}
}

func TestWS5L_HandleAgentList_Empty(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	h := NewAPIHandlers(g)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents", nil)
	w := httptest.NewRecorder()
	h.HandleAgentList(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var agents []interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &agents); err != nil {
		t.Fatalf("decode: %v (%s)", err, w.Body.String())
	}
	if len(agents) != 0 {
		t.Errorf("expected empty agent list, got %d", len(agents))
	}
}

func TestWS5L_HandleDashboardStats_OK(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	h := NewAPIHandlers(g)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
	w := httptest.NewRecorder()
	h.HandleDashboardStats(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		ActiveAgents   int    `json:"active_agents"`
		GatewayStatus  string `json:"gateway_status"`
		DatabaseStatus bool   `json:"database_status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (%s)", err, w.Body.String())
	}
	if resp.ActiveAgents != 0 || resp.GatewayStatus != "operational" {
		t.Errorf("unexpected dashboard stats: %+v", resp)
	}
}

// --- Gateway.HandleExportAuditLog -------------------------------------------
//
// One QueryContext over the auditEventsSource UNION subquery (FROM
// auth_audit_log ... UNION ALL ... FROM system_activity_events). A successful
// query streams a CSV; a query error surfaces as 500. With zero rows the
// handler still writes the CSV header line (status defaults to 200).

func TestWS5L_HandleExportAuditLog_Empty_CSVHeader(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM auth_audit_log").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "email", "action",
			"event_type", "ip_address",
			"success", "error_message", "created_at",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/audit-log/export", nil)
	w := httptest.NewRecorder()
	g.HandleExportAuditLog(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/csv" {
		t.Errorf("want text/csv, got %q", ct)
	}
	if w.Body.Len() == 0 {
		t.Error("expected CSV header line in body")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5L_HandleExportAuditLog_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM auth_audit_log").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleExportAuditLog(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- Gateway.handleAdaptiveMetricsHistory (DB-error branch) ------------------
//
// The handler builds an adaptive-metrics repository and calls
// GetSecurityMetricsCommon, whose first DB touch is the table selector's
// retention-config lookup (FROM data_retention_config WHERE enabled = true). A
// query error there bubbles up as "table selection failed" -> the handler
// responds 500. The happy path additionally needs a populated config + metrics
// table and is left to integration coverage.

func TestWS5L_HandleAdaptiveMetricsHistory_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM data_retention_config").WillReturnError(sql.ErrConnDone)

	w := httptest.NewRecorder()
	req := AdaptiveMetricsRequest{
		Ctx:      context.Background(),
		AgentID:  "all",
		Source:   "",
		From:     time.Now().Add(-time.Hour),
		To:       time.Now(),
		Response: w,
		Request:  httptest.NewRequest(http.MethodGet, "/x", nil),
	}
	g.handleAdaptiveMetricsHistory(req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- Gateway.handleGetPeerClientConfig (guard / error branches) -------------
//
// One QueryRowContext (FROM wireguard_peers p JOIN wireguard_interfaces ...)
// keyed by the {peer_id} path var. ErrNoRows -> 404 (peer not found); any other
// error -> 404 as well (handler maps every scan error to "peer not found").
// The happy path decrypts keys and is left to integration coverage.

func TestWS5L_HandleGetPeerClientConfig_NotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_peers p").WithArgs("42").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wireguard/peers/42/client-config", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "42"})
	w := httptest.NewRecorder()
	g.handleGetPeerClientConfig(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestWS5L_HandleGetPeerClientConfig_DBError_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM wireguard_peers p").WithArgs("42").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "42"})
	w := httptest.NewRecorder()
	g.handleGetPeerClientConfig(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- DataRetentionAPIHandler.handleGetAggregationConfigHistory --------------
//
// Thin wrapper delegating to Gateway.GetAggregationConfigHistory, which runs one
// QueryContext (FROM data_retention_aggregation_config ORDER BY created_at DESC
// LIMIT 50). Zero rows -> 200 with {history:[]}; a query error -> 500. Only the
// gateway field of the handler is needed (storageHandler is untouched on this
// path).

func TestWS5L_HandleGetAggregationConfigHistory_Empty(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &DataRetentionAPIHandler{gateway: g}
	mock.ExpectQuery("FROM data_retention_aggregation_config").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "enabled",
			"timeseries_1min_interval_minutes",
			"one_min_5min_interval_minutes",
			"five_min_hourly_interval_minutes",
			"created_at", "updated_at", "updated_by", "change_reason",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/aggregation/history", nil)
	w := httptest.NewRecorder()
	h.handleGetAggregationConfigHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		History []interface{} `json:"history"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (%s)", err, w.Body.String())
	}
	if len(resp.History) != 0 {
		t.Errorf("expected empty history, got %d", len(resp.History))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5L_HandleGetAggregationConfigHistory_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	h := &DataRetentionAPIHandler{gateway: g}
	mock.ExpectQuery("FROM data_retention_aggregation_config").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleGetAggregationConfigHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}
