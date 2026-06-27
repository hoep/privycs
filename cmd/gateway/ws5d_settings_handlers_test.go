package main

// WS5 (batch D) coverage for additional SIMPLE read-only HTTP handlers in the
// settings / monitoring / analytics / data-retention area. Same approach as the
// earlier WS5 batches (simple_read_handlers_coverage_test.go,
// simple_read_handlers_ws5b_coverage_test.go): httptest + a sqlmock-backed
// Gateway (via the shared newReadHandlerGateway helper), asserting the
// documented status code and response-body shape on happy / empty / DB-error
// paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure rather than
// silently passing.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   Gateway.HandleDashboardGeo                      (dashboard_geo_api.go)
//   Gateway.HandleGetOpenVPNMetrics                 (openvpn_analytics_api.go)
//   RetentionPolicyAPIHandler.HandleGetStorageOverview (retention_api.go)
//   DataRetentionAPIHandler.handleGetJobHistory     (data_retention_routes.go)
//   Gateway.handleGetLatestMetrics                  (security_metrics_api.go)
//   Gateway.handleGetMetricsHistory                 (security_metrics_api.go)
//
// SKIPPED (and why), encountered while sweeping GET handlers in this area:
//   HandleDashboardGeo happy-with-rows -- a non-empty public_ipv4 triggers
//                                         lookupGeoIP() which makes a live
//                                         ip-api.com HTTP request (network /
//                                         non-deterministic). Covered instead via
//                                         the empty-IP path (rows present but
//                                         ipv4 == "" -> skipped) plus DB-error.
//   handleGetMetricsHistory adaptive    -- the default ?adaptive path reaches
//                                         the retention-config repository; tests
//                                         force ?adaptive=false to exercise the
//                                         raw-table branch deterministically.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// --- Gateway.HandleDashboardGeo ---------------------------------------------
//
// One SELECT (DashboardSQL.ListAgentGeoRows) over (agent_id, public_ipv4,
// public_fqdn). Rows whose public_ipv4 is empty are skipped, so a row with an
// empty IP exercises the row-scan loop without triggering the external GeoIP
// HTTP lookup. Always 200 on a successful query.

func TestWS5DSet_HandleDashboardGeo_EmptyIP_NoGeoLookup(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{"agent_id", "public_ipv4", "public_fqdn"}).
		AddRow("agent-1", "", "agent-1.example.com")
	mock.ExpectQuery("FROM agent_configurations").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/geo", nil)
	w := httptest.NewRecorder()
	g.HandleDashboardGeo(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Sites   []struct {
			ID string `json:"id"`
		} `json:"sites"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// Empty IP -> agent skipped -> no sites, but still success:true.
	if !resp.Success || len(resp.Sites) != 0 {
		t.Errorf("expected success with no sites (empty IP skipped), got %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5DSet_HandleDashboardGeo_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM agent_configurations").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleDashboardGeo(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetOpenVPNMetrics ----------------------------------------
//
// OpenVPNInterfacesRepository.GetAll first runs a COUNT, then a SELECT. With no
// filters and zero interfaces, the handler returns 200 with an empty interfaces
// list and a zeroed summary. A failed COUNT propagates as 500.

func TestWS5DSet_HandleGetOpenVPNMetrics_Empty_ReturnsZeroSummary(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM openvpn_interfaces oi").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM openvpn_interfaces oi").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/metrics", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNMetrics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Interfaces []json.RawMessage `json:"interfaces"`
		Summary    struct {
			TotalInterfaces int `json:"total_interfaces"`
			TotalClients    int `json:"total_clients"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Interfaces) != 0 || resp.Summary.TotalInterfaces != 0 || resp.Summary.TotalClients != 0 {
		t.Errorf("expected empty metrics with zeroed summary, got %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5DSet_HandleGetOpenVPNMetrics_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM openvpn_interfaces oi").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNMetrics(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- RetentionPolicyAPIHandler.HandleGetStorageOverview ---------------------
//
// Runs four queries in sequence (db size, table counts, top tables, retention
// compliance). EVERY query error is swallowed, so the handler always returns
// 200: the happy path registers all four; the all-fail path still asserts 200
// with zeroed totals.

func TestWS5DSet_HandleGetStorageOverview_Happy_ComputesOverview(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	// 1. database size
	mock.ExpectQuery("pg_database_size").
		WillReturnRows(sqlmock.NewRows([]string{"size", "bytes"}).AddRow("100 MB", int64(104857600)))
	// 2. table counts (FILTER clause distinguishes it from the top-tables query)
	mock.ExpectQuery("FILTER \\(WHERE tablename LIKE").
		WillReturnRows(sqlmock.NewRows([]string{"total", "timeseries"}).AddRow(42, 7))
	// 3. top tables by size
	mock.ExpectQuery("ORDER BY pg_total_relation_size").
		WillReturnRows(sqlmock.NewRows([]string{
			"schemaname", "tablename", "total_size", "total_bytes",
			"table_size", "table_bytes", "indexes_size", "indexes_bytes",
		}).AddRow("public", "agents", "1 MB", int64(1048576), "512 kB", int64(524288), "512 kB", int64(524288)))
	// 4. retention compliance
	mock.ExpectQuery("v_retention_policy_compliance").
		WillReturnRows(sqlmock.NewRows([]string{
			"table_name", "retention_days", "aggregation_tier", "total_rows",
			"rows_to_cleanup", "cleanup_percentage", "oldest_record",
			"newest_record", "last_cleanup_at", "enabled",
		}).AddRow("metrics", 30, "raw", int64(1000), int64(200), 20.0, nil, nil, nil, true))

	h := NewRetentionPolicyAPIHandler(g.connectionPool.GetDB)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/retention/overview", nil)
	w := httptest.NewRecorder()
	h.HandleGetStorageOverview(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp StorageOverview
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TotalDatabaseSize != "100 MB" || resp.TotalTables != 42 || resp.TimeSeriesTables != 7 ||
		len(resp.TopTablesBySize) != 1 || resp.TopTablesBySize[0].TableName != "agents" ||
		len(resp.RetentionCompliance) != 1 || resp.CleanupOpportunityRows != 200 {
		t.Errorf("unexpected storage overview: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5DSet_HandleGetStorageOverview_AllQueriesFail_StillOKZeroed(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("pg_database_size").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("FILTER \\(WHERE tablename LIKE").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("ORDER BY pg_total_relation_size").WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery("v_retention_policy_compliance").WillReturnError(sql.ErrConnDone)

	h := NewRetentionPolicyAPIHandler(g.connectionPool.GetDB)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetStorageOverview(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200 even when queries fail, got %d", w.Code)
	}
	var resp StorageOverview
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TotalTables != 0 || resp.CleanupOpportunityRows != 0 || len(resp.TopTablesBySize) != 0 {
		t.Errorf("expected zeroed overview when all queries fail, got %+v", resp)
	}
}

// --- DataRetentionAPIHandler.handleGetJobHistory ----------------------------
//
// One SELECT FROM data_retention_job_log (13 projected columns), encoded as a
// JSON array. Empty result encodes as null (the slice is left nil). A failed
// query yields 500.

func dataRetentionHandler(g *Gateway) *DataRetentionAPIHandler {
	// handleGetJobHistory only touches h.gateway.dbManager.GetDB(); the
	// storageHandler field is not exercised by this endpoint.
	return &DataRetentionAPIHandler{gateway: g}
}

func jobLogCols() []string {
	return []string{
		"id", "job_name", "job_type", "tier", "start_time", "end_time",
		"duration_ms", "status", "rows_deleted", "rows_processed",
		"triggered_by", "is_dry_run", "error_message",
	}
}

func TestWS5DSet_HandleGetJobHistory_Happy_ReturnsJobs(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(jobLogCols()).AddRow(
		int64(1), "nightly-cleanup", "cleanup", "raw", "2026-06-25T00:00:00Z", nil,
		nil, "success", 100, 1000,
		"scheduler", false, nil,
	)
	mock.ExpectQuery("FROM data_retention_job_log").WillReturnRows(rows)

	h := dataRetentionHandler(g)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/retention/jobs", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var jobs []struct {
		JobName string `json:"job_name"`
		Status  string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &jobs); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(jobs) != 1 || jobs[0].JobName != "nightly-cleanup" || jobs[0].Status != "success" {
		t.Errorf("unexpected job history: %+v", jobs)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5DSet_HandleGetJobHistory_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM data_retention_job_log").WillReturnError(sql.ErrConnDone)

	h := dataRetentionHandler(g)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.handleGetLatestMetrics -----------------------------------------
//
// SecurityMetricsRepository.GetLatestCommonMetrics runs a single SELECT ... LIMIT
// 1 (15 columns). sql.ErrNoRows -> nil metrics -> 404; any other error -> 500;
// a row -> 200 with the metrics JSON. agent_id comes from the mux var.

func securityMetricsCommonCols() []string {
	return []string{
		"id", "timestamp", "agent_id", "source",
		"alerts_generated", "events_processed_total", "events_processed_ok",
		"events_processed_failed", "processing_success_rate",
		"memory_usage_mb", "cpu_usage_percent",
		"active_threats", "block_decisions_total",
		"collection_duration_ms", "created_at",
	}
}

func TestWS5DSet_HandleGetLatestMetrics_Happy_ReturnsMetrics(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows(securityMetricsCommonCols()).AddRow(
		int64(5), now, "agent-1", "crowdsec",
		3, int64(1000), int64(990),
		int64(10), 99.0,
		128, 4.5,
		2, 7,
		15, now,
	)
	mock.ExpectQuery("FROM security_metrics_common").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/security/metrics", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetLatestMetrics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		AgentID string `json:"agent_id"`
		Source  string `json:"source"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.AgentID != "agent-1" || resp.Source != "crowdsec" {
		t.Errorf("unexpected latest metrics: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5DSet_HandleGetLatestMetrics_NoRows_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM security_metrics_common").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetLatestMetrics(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("no rows should be 404, got %d", w.Code)
	}
}

func TestWS5DSet_HandleGetLatestMetrics_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM security_metrics_common").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetLatestMetrics(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.handleGetMetricsHistory ----------------------------------------
//
// With ?adaptive=false the handler takes the raw-table branch deterministically
// (shouldUseAdaptive short-circuits to false), running
// GetCommonMetricsHistory's single SELECT over the same 15 columns. Missing
// from/to -> 400; a successful query -> 200 with count + metrics; a query error
// -> 500.

func metricsHistoryURL(adaptiveFalse bool) string {
	from := "2026-06-25T00:00:00Z"
	to := "2026-06-25T23:59:59Z"
	u := "/api/v1/agents/agent-1/security/metrics/history?from=" + from + "&to=" + to + "&source=crowdsec"
	if adaptiveFalse {
		u += "&adaptive=false"
	}
	return u
}

func TestWS5DSet_HandleGetMetricsHistory_MissingRange_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/security/metrics/history", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetMetricsHistory(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("missing from/to should be 400, got %d", w.Code)
	}
}

func TestWS5DSet_HandleGetMetricsHistory_Raw_Happy(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows(securityMetricsCommonCols()).AddRow(
		int64(1), now, "agent-1", "crowdsec",
		1, int64(100), int64(100),
		int64(0), 100.0,
		64, 1.0,
		0, 0,
		5, now,
	)
	mock.ExpectQuery("FROM security_metrics_common").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, metricsHistoryURL(true), nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetMetricsHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		AgentID string `json:"agent_id"`
		Count   int    `json:"count"`
		Metrics []struct {
			Source string `json:"source"`
		} `json:"metrics"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.AgentID != "agent-1" || resp.Count != 1 || len(resp.Metrics) != 1 || resp.Metrics[0].Source != "crowdsec" {
		t.Errorf("unexpected metrics history: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWS5DSet_HandleGetMetricsHistory_Raw_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM security_metrics_common").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, metricsHistoryURL(true), nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.handleGetMetricsHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}
