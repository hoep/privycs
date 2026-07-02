package main

// WS5 (batch F) coverage for SIMPLE read-only handlers and DB-backed read
// helpers in the system / backup / maintenance / database / disk area. Same
// approach as the earlier WS5 batches: httptest + a sqlmock-backed Gateway
// (newReadHandlerGateway) or a directly-constructed handler/reader, asserting
// the documented status code and response-body shape on happy / empty /
// DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Covered here (all previously 0% in cmd/gateway):
//   Gateway.HandleGetBackupSchedule              (backup_schedule_api.go)
//   Gateway.HandleTriggerBackupNow               (backup_schedule_api.go, nil-scheduler guard)
//   Gateway.HandleRunRetentionNow                (backup_schedule_api.go, nil-scheduler guard)
//   Gateway.HandleGetWorkerStatus                (maintenance_handlers.go, method guard + DB-error)
//   Gateway.HandleGetAggregationCompleteness     (maintenance_handlers.go, method guard)
//   Gateway.HandleGetDiskCleanup                 (disk_cleanup_api.go, DB-error path)
//   GatewayBackupHandler.getActiveBackupDir      (gateway_backup_api.go)
//   DatabaseMetricsReader.GetLatestMetrics       (database_metrics_reader.go)
//   DatabaseMetricsReader.GetAgentStatusBreakdown(database_metrics_reader.go)
//
// SKIPPED (and why), encountered while sweeping the area:
//   HandleCheckUpdates / HandleUpgrade (system_updates_api.go) -- detect and
//                                        exec the host package manager (apt /
//                                        dnf / pacman ...); not DB-backed.
//   HandleListGatewayBackups (gateway_backup_api.go) -- os.ReadDir over the
//                                        backup directories; file IO, not a
//                                        single SELECT.
//   HandleGetScheduledConfig / GetConfig (db_maintenance_api.go) -- read a
//                                        process-global singleton
//                                        (GetScheduledMaintenanceWorker) whose
//                                        lazy init runs loadConfig() against a
//                                        shared DB; testing it would mutate
//                                        global state shared with the rest of
//                                        the package.
//   HandleGetDiskCleanup (happy path) -- after the config SELECT it calls
//                                        getDiskUsage(), which execs `df`; only
//                                        the DB-error branch (returns 500 before
//                                        the exec) is exercised here.
//   GetAgentSummary (database_metrics_reader.go) -- issues ~9 sequential
//                                        SELECTs (WG/OpenVPN/IPSec/provider/user
//                                        breakdowns); not a single simple read.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// --- Gateway.HandleGetBackupSchedule ----------------------------------------
//
// One SELECT (13-col COALESCE projection) FROM server_settings WHERE id = 1,
// scanned into a config struct and wrapped as {"success":true,"config":{...}}.

func ws5fBackupScheduleCols() []string {
	return []string{
		"backup_automatic_backups", "backup_retention_db", "backup_retention_gateway",
		"backup_retention_agents", "backup_location", "backup_schedule_hour",
		"backup_schedule_minute", "backup_include_db", "backup_include_gateway",
		"backup_include_agents", "backup_last_run", "backup_last_status", "backup_last_error",
		"backup_db_scope",
	}
}

func TestWS5FSys_HandleGetBackupSchedule_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(ws5fBackupScheduleCols()).AddRow(
		true, "30", "30", "30", "/var/backups/privycs", 3, 0,
		true, true, true, nil, nil, nil, "full",
	)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/schedule", nil)
	w := httptest.NewRecorder()
	g.HandleGetBackupSchedule(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Config  struct {
			Enabled      bool   `json:"enabled"`
			Location     string `json:"location"`
			ScheduleHour int    `json:"schedule_hour"`
		} `json:"config"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || !resp.Config.Enabled ||
		resp.Config.Location != "/var/backups/privycs" || resp.Config.ScheduleHour != 3 {
		t.Errorf("unexpected backup-schedule body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FSys_HandleGetBackupSchedule_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetBackupSchedule(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// A missing row (sql.ErrNoRows) is the "no settings yet" case; the handler does
// not special-case it, so it surfaces as a 500 like any other scan error.
func TestWS5FSys_HandleGetBackupSchedule_NoRows_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(sqlmock.NewRows(ws5fBackupScheduleCols()))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetBackupSchedule(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("empty result set should scan-error to 500, got %d", w.Code)
	}
}

// --- Gateway.HandleTriggerBackupNow / HandleRunRetentionNow -----------------
//
// Both return 503 when the backup scheduler is not wired (the only branch that
// is unit-testable without a live scheduler goroutine; the success branch
// spawns a background backup/retention run).

func TestWS5FSys_HandleTriggerBackupNow_NoScheduler_503(t *testing.T) {
	g, _ := newReadHandlerGateway(t) // backupScheduler is nil
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/trigger", nil)
	w := httptest.NewRecorder()
	g.HandleTriggerBackupNow(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("nil scheduler should be 503, got %d", w.Code)
	}
}

func TestWS5FSys_HandleRunRetentionNow_NoScheduler_503(t *testing.T) {
	g, _ := newReadHandlerGateway(t) // backupScheduler is nil
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/retention", nil)
	w := httptest.NewRecorder()
	g.HandleRunRetentionNow(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("nil scheduler should be 503, got %d", w.Code)
	}
}

// --- Gateway.HandleGetWorkerStatus ------------------------------------------
//
// GET-only. The success path runs the aggregation-config SELECT and then a
// per-tier set of follow-up queries; only the method guard (405) and the
// config-query DB-error (500, returns before the tier checks) are simple
// enough to assert deterministically.

func TestWS5FSys_HandleGetWorkerStatus_MethodNotAllowed_405(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/worker-status", nil)
	w := httptest.NewRecorder()
	g.HandleGetWorkerStatus(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST should be 405, got %d", w.Code)
	}
}

func TestWS5FSys_HandleGetWorkerStatus_ConfigDBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	// GetAggregationConfigRow is the first (and here, only) query reached.
	mock.ExpectQuery("aggregation_config").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetWorkerStatus(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("config query failure should be 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetAggregationCompleteness -------------------------------
//
// GET-only. The success path fans out a per-table analysis (analyzeAllTables),
// i.e. many queries; only the method guard (405) is deterministic here.

func TestWS5FSys_HandleGetAggregationCompleteness_MethodNotAllowed_405(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/maintenance/completeness", nil)
	w := httptest.NewRecorder()
	g.HandleGetAggregationCompleteness(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE should be 405, got %d", w.Code)
	}
}

// --- Gateway.HandleGetDiskCleanup (DB-error path) ---------------------------
//
// The config SELECT runs first; on failure the handler returns 500 before
// getDiskUsage() (which execs `df`). Only that branch is exercised.

func TestWS5FSys_HandleGetDiskCleanup_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/disk/cleanup", nil)
	w := httptest.NewRecorder()
	g.HandleGetDiskCleanup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("config query failure should be 500, got %d", w.Code)
	}
}

// --- GatewayBackupHandler.getActiveBackupDir --------------------------------
//
// One SELECT (COALESCE(backup_location, default)) FROM server_settings. A row
// is returned verbatim; on error or empty string the function falls back to
// the gatewayBackupDir constant.

func TestWS5FSys_GetActiveBackupDir_FromDB(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").
		WillReturnRows(sqlmock.NewRows([]string{"backup_location"}).AddRow("/mnt/nas/backups"))

	h := NewGatewayBackupHandler(g)
	got := h.getActiveBackupDir(context.Background())
	if got != "/mnt/nas/backups" {
		t.Errorf("want /mnt/nas/backups, got %q", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FSys_GetActiveBackupDir_DBError_FallsBackToDefault(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").WillReturnError(sql.ErrConnDone)

	h := NewGatewayBackupHandler(g)
	got := h.getActiveBackupDir(context.Background())
	if got != gatewayBackupDir {
		t.Errorf("on DB error want default %q, got %q", gatewayBackupDir, got)
	}
}

// --- DatabaseMetricsReader.GetLatestMetrics ---------------------------------
//
// One SELECT (10-col projection) FROM system_metrics_timeseries, each row
// flattened into a map[string]interface{}.

func ws5fNewMetricsReader(db *sql.DB) *DatabaseMetricsReader {
	return NewDatabaseMetricsReader(&ConnectionPoolManager{currentDB: db})
}

func ws5fLatestMetricsCols() []string {
	return []string{
		"timestamp", "server_id", "cpu_usage", "memory_usage", "memory_total",
		"disk_usage", "disk_total", "load_average", "process_count", "uptime_seconds",
	}
}

func TestWS5FSys_GetLatestMetrics_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	now := time.Now()
	rows := sqlmock.NewRows(ws5fLatestMetricsCols()).AddRow(
		now, "agent-1", 12.5, 40.0, int64(8000000000),
		33.0, int64(500000000000), 0.75, 142, int64(123456),
	)
	mock.ExpectQuery("FROM system_metrics_timeseries").WillReturnRows(rows)

	r := ws5fNewMetricsReader(db)
	out, err := r.GetLatestMetrics(context.Background(), "agent-1", 10)
	if err != nil {
		t.Fatalf("GetLatestMetrics: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("want 1 metric, got %d", len(out))
	}
	if out[0]["server_id"] != "agent-1" || out[0]["cpu_usage"] != 12.5 || out[0]["process_count"] != 142 {
		t.Errorf("unexpected metric row: %+v", out[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FSys_GetLatestMetrics_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM system_metrics_timeseries").
		WillReturnRows(sqlmock.NewRows(ws5fLatestMetricsCols()))

	r := ws5fNewMetricsReader(db)
	out, err := r.GetLatestMetrics(context.Background(), "", 10)
	if err != nil {
		t.Fatalf("GetLatestMetrics: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("want empty slice, got %d rows", len(out))
	}
}

func TestWS5FSys_GetLatestMetrics_DBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM system_metrics_timeseries").WillReturnError(sql.ErrConnDone)

	r := ws5fNewMetricsReader(db)
	if _, err := r.GetLatestMetrics(context.Background(), "", 10); err == nil {
		t.Error("expected error on DB failure, got nil")
	}
}

// --- DatabaseMetricsReader.GetAgentStatusBreakdown --------------------------
//
// One (CTE-heavy) SELECT producing per-agent rows: agent_id, status,
// vpn_endpoints, connected_clients, bandwidth_mbps, traffic_bytes, last_seen.

func ws5fAgentBreakdownCols() []string {
	return []string{
		"agent_id", "status", "vpn_endpoints", "connected_clients",
		"bandwidth_mbps", "traffic_bytes", "last_seen",
	}
}

func TestWS5FSys_GetAgentStatusBreakdown_Happy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	now := time.Now()
	rows := sqlmock.NewRows(ws5fAgentBreakdownCols()).
		AddRow("agent-1", "online", 3, 12, 45.5, int64(1073741824), now)
	mock.ExpectQuery("FROM system_metrics_timeseries").WillReturnRows(rows)

	r := ws5fNewMetricsReader(db)
	out, err := r.GetAgentStatusBreakdown(context.Background())
	if err != nil {
		t.Fatalf("GetAgentStatusBreakdown: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("want 1 agent, got %d", len(out))
	}
	if out[0].AgentID != "agent-1" || out[0].Status != "online" ||
		out[0].VPNEndpoints != 3 || out[0].ConnectedClients != 12 {
		t.Errorf("unexpected agent breakdown row: %+v", out[0])
	}
	if out[0].TrafficFormatted == "" {
		t.Error("expected TrafficFormatted to be populated")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5FSys_GetAgentStatusBreakdown_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM system_metrics_timeseries").
		WillReturnRows(sqlmock.NewRows(ws5fAgentBreakdownCols()))

	r := ws5fNewMetricsReader(db)
	out, err := r.GetAgentStatusBreakdown(context.Background())
	if err != nil {
		t.Fatalf("GetAgentStatusBreakdown: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("want no agents, got %d", len(out))
	}
}

func TestWS5FSys_GetAgentStatusBreakdown_DBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM system_metrics_timeseries").WillReturnError(sql.ErrConnDone)

	r := ws5fNewMetricsReader(db)
	if _, err := r.GetAgentStatusBreakdown(context.Background()); err == nil {
		t.Error("expected error on DB failure, got nil")
	}
}
