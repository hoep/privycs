package main

// Coverage tests for the DNS configuration HTTP handlers in dns_api.go.
//
// These exercise the self-contained validation (400), not-found (404),
// no-DB error (500), and happy-path (200/201) branches of the DNSAPIHandler
// CRUD/metrics/audit endpoints with httptest + sqlmock. They never touch a
// real database or network. The sync handler is deliberately driven only down
// its early-return branches (missing/invalid agent_id, config-not-found) to
// avoid any WebSocket push to a real agent.
//
// Unique names: dnsCov* helpers, TestDNSCov* tests. Distinct from the
// handler_coverage_dns_settings_test.go file (which tests dns_sync_api.go).

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// dnsCovHandler builds a DNSAPIHandler whose repo + getDB are backed by the
// supplied sqlmock *sql.DB. NewDNSAPIHandler calls getDB() once in the
// constructor, so the closure must return a non-nil DB.
func dnsCovHandler(db *sql.DB) *DNSAPIHandler {
	return NewDNSAPIHandler(func() *sql.DB { return db }, nil)
}

// dnsCovMock returns a fresh sqlmock DB + mock with no registered
// expectations, so the first query the handler runs fails -> documented 500.
func dnsCovMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// dnsCovConfigCols mirrors the 24-column dns_configurations SELECT.
var dnsCovConfigCols = []string{
	"id", "agent_id", "upstream_servers", "cache_enabled", "cache_ttl_seconds",
	"cache_max_size", "dnssec_enabled", "logging_enabled", "log_queries",
	"custom_zones", "search_domains", "coredns_port", "coredns_prometheus_port",
	"coredns_health_port", "bind_mode", "is_active", "sync_status", "last_sync_at",
	"last_sync_error", "config_version", "created_at", "updated_at", "created_by", "updated_by",
}

func dnsCovConfigRow(id int, agentID string) *sqlmock.Rows {
	now := time.Date(2026, 6, 25, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows(dnsCovConfigCols).AddRow(
		id, agentID, []byte(`["8.8.8.8","1.1.1.1"]`), true, 300,
		1000, true, true, false,
		[]byte(`[]`), []byte(`["internal.local"]`), 53, 9153,
		8080, "all", true, "synced", now,
		"", 1, now, now, "admin", "admin",
	)
}

// ============================================================================
// HandleGetDNSConfig
// ============================================================================

func TestDNSCovGetConfig_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	h.HandleGetDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovGetConfig_InvalidAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	// '$' is not a valid agent-id char.
	req = mux.SetURLVars(req, map[string]string{"agent_id": "bad$id"})
	w := httptest.NewRecorder()
	h.HandleGetDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "invalid agent_id") {
		t.Errorf("body must explain invalid agent id: %s", w.Body.String())
	}
}

func TestDNSCovGetConfig_DBError_500(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`FROM dns_configurations`).WillReturnError(errors.New("boom"))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleGetDNSConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovGetConfig_NotFound_404(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	// Empty rows -> ErrNoRows -> repo returns (nil, nil) -> handler 404.
	mock.ExpectQuery(`FROM dns_configurations`).
		WillReturnRows(sqlmock.NewRows(dnsCovConfigCols))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-missing"})
	w := httptest.NewRecorder()
	h.HandleGetDNSConfig(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovGetConfig_Happy_200(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`FROM dns_configurations`).
		WillReturnRows(dnsCovConfigRow(7, "agent-1"))
	// The second query (agent_configurations) errors -> handler falls back to
	// dns_server_mode="custom" (not fatal). No expectation registered for it.
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleGetDNSConfig(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"success":true`) {
		t.Errorf("body should report success: %s", body)
	}
	if !strings.Contains(body, `"dns_server_mode":"custom"`) {
		t.Errorf("fallback mode should be custom: %s", body)
	}
}

// ============================================================================
// HandleCreateDNSConfig
// ============================================================================

func TestDNSCovCreateConfig_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	h.HandleCreateDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovCreateConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleCreateDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: at least one upstream server is mandatory.
func TestDNSCovCreateConfig_NoUpstream_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"upstream_servers":[]}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleCreateDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "upstream server") {
		t.Errorf("body must mention the upstream-server requirement: %s", w.Body.String())
	}
}

func TestDNSCovCreateConfig_DBError_500(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`INSERT INTO dns_configurations`).WillReturnError(errors.New("boom"))
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"upstream_servers":["8.8.8.8"]}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleCreateDNSConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovCreateConfig_Happy_201(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`INSERT INTO dns_configurations`).
		WillReturnRows(dnsCovConfigRow(11, "agent-1"))
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"upstream_servers":["8.8.8.8"]}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleCreateDNSConfig(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleUpdateDNSConfig
// ============================================================================

func TestDNSCovUpdateConfig_InvalidAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "bad$id"})
	w := httptest.NewRecorder()
	h.HandleUpdateDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovUpdateConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleUpdateDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovUpdateConfig_UpdateFails_500(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	// EnsureDNSConfigExists runs an INSERT ... ON CONFLICT first.
	mock.ExpectExec(`INSERT INTO dns_configurations`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	// Then UpdateDNSConfig's UPDATE ... RETURNING errors -> 500.
	mock.ExpectQuery(`UPDATE dns_configurations`).WillReturnError(errors.New("boom"))
	req := httptest.NewRequest(http.MethodPut, "/x",
		strings.NewReader(`{"cache_enabled":false}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleUpdateDNSConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovUpdateConfig_OnlyServerMode_200(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	// Body carries only dns_server_mode-family fields, so after the deletes the
	// CoreDNS map is empty -> no UpdateDNSConfig; instead GetDNSConfigByAgentID
	// runs for the response, then SetAgentDNSMode updates agent_configurations.
	mock.ExpectExec(`INSERT INTO dns_configurations`).
		WillReturnResult(sqlmock.NewResult(0, 0)) // EnsureDNSConfigExists
	mock.ExpectQuery(`FROM dns_configurations`).
		WillReturnRows(dnsCovConfigRow(7, "agent-1")) // GetDNSConfigByAgentID
	mock.ExpectExec(`UPDATE agent_configurations`).
		WillReturnResult(sqlmock.NewResult(0, 1)) // SetAgentDNSMode (custom)
	req := httptest.NewRequest(http.MethodPut, "/x",
		strings.NewReader(`{"dns_server_mode":"custom","custom_dns_primary":"10.0.0.1"}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleUpdateDNSConfig(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "DNS configuration updated") {
		t.Errorf("expected updated message: %s", w.Body.String())
	}
}

// ============================================================================
// HandleDeleteDNSConfig
// ============================================================================

func TestDNSCovDeleteConfig_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	h.HandleDeleteDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovDeleteConfig_DBError_500(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectExec(`DELETE FROM dns_configurations`).WillReturnError(errors.New("boom"))
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleDeleteDNSConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovDeleteConfig_Happy_200(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectExec(`DELETE FROM dns_configurations`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleDeleteDNSConfig(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "DNS configuration deleted") {
		t.Errorf("expected deleted message: %s", w.Body.String())
	}
}

// ============================================================================
// HandleListDNSConfigs
// ============================================================================

func TestDNSCovListConfigs_DBError_500(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`FROM dns_configurations`).WillReturnError(errors.New("boom"))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleListDNSConfigs(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovListConfigs_Happy_200(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`FROM dns_configurations`).
		WillReturnRows(dnsCovConfigRow(1, "agent-a").AddRow(
			2, "agent-b", []byte(`["8.8.8.8"]`), true, 300,
			1000, true, true, false,
			[]byte(`[]`), []byte(`[]`), 53, 9153,
			8080, "all", true, "synced", time.Now(),
			"", 1, time.Now(), time.Now(), "admin", "admin"))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleListDNSConfigs(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":2`) {
		t.Errorf("expected total of 2: %s", w.Body.String())
	}
}

// ============================================================================
// HandleSyncDNSConfig (only early-return branches; no real agent push)
// ============================================================================

func TestDNSCovSyncConfig_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	h.HandleSyncDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovSyncConfig_InvalidAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "bad$id"})
	w := httptest.NewRecorder()
	h.HandleSyncDNSConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovSyncConfig_ConfigNotFound_404(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	// GetDNSConfigByAgentID returns (nil,nil) on empty rows -> handler 404.
	mock.ExpectQuery(`FROM dns_configurations`).
		WillReturnRows(sqlmock.NewRows(dnsCovConfigCols))
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleSyncDNSConfig(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// Metrics + audit handlers
// ============================================================================

func TestDNSCovAllMetrics_DBError_500(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`FROM dns_metrics`).WillReturnError(errors.New("boom"))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetAllDNSMetrics(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovAllMetrics_Happy_200(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	// Empty rows -> empty metrics list, total 0, success true.
	mock.ExpectQuery(`FROM dns_metrics`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetAllDNSMetrics(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":0`) {
		t.Errorf("expected total 0: %s", w.Body.String())
	}
}

func TestDNSCovAgentMetrics_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	h.HandleGetAgentDNSMetrics(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovAgentMetrics_Happy_200(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	// scanSingleMetrics maps a query error to (nil,nil); empty rows triggers
	// ErrNoRows -> nil metrics -> empty list -> 200 total 0.
	mock.ExpectQuery(`FROM dns_metrics`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleGetAgentDNSMetrics(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":0`) {
		t.Errorf("expected total 0: %s", w.Body.String())
	}
}

func TestDNSCovAgentAudit_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	h.HandleGetAgentDNSAudit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovAgentAudit_DBError_500(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`FROM dns_config_audit`).WillReturnError(errors.New("boom"))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleGetAgentDNSAudit(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDNSCovAgentAudit_Happy_200(t *testing.T) {
	t.Parallel()
	db, mock := dnsCovMock(t)
	h := dnsCovHandler(db)
	mock.ExpectQuery(`FROM dns_config_audit`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "agent_id", "config_id", "action", "old_values", "new_values",
			"sync_duration_ms", "sync_error", "performed_by", "performed_at",
			"ip_address", "user_agent",
		})) // zero rows -> empty audit list, total 0
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleGetAgentDNSAudit(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":0`) {
		t.Errorf("expected total 0: %s", w.Body.String())
	}
}

// ============================================================================
// HandleDNSTest (early-return validation; no real agent call)
// ============================================================================

func TestDNSCovDNSTest_InvalidAgentID_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "bad$id"})
	w := httptest.NewRecorder()
	h.HandleDNSTest(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovDNSTest_BadJSON_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleDNSTest(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDNSCovDNSTest_MissingServer_400(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db)
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"dns_server":""}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleDNSTest(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "dns_server is required") {
		t.Errorf("body must explain dns_server requirement: %s", w.Body.String())
	}
}

func TestDNSCovDNSTest_NoGateway_503(t *testing.T) {
	t.Parallel()
	db, _ := dnsCovMock(t)
	h := dnsCovHandler(db) // gateway is nil
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader(`{"dns_server":"1.1.1.1"}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleDNSTest(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// getDNSUserFromContext helper
// ============================================================================

func TestDNSCovUserFromContext(t *testing.T) {
	t.Parallel()
	base := httptest.NewRequest(http.MethodGet, "/x", nil)

	// No user -> nil.
	if got := getDNSUserFromContext(base); got != nil {
		t.Errorf("no user should yield nil, got %v", *got)
	}

	// "user" key wins.
	r1 := base.WithContext(context.WithValue(base.Context(), ctxKeyUser, "alice")) //nolint:staticcheck // mirrors production context key
	if got := getDNSUserFromContext(r1); got == nil || *got != "alice" {
		t.Errorf("want alice, got %v", got)
	}

	// "user_id" fallback when "user" absent.
	r2 := base.WithContext(context.WithValue(base.Context(), ctxKeyUserID, "uid-9")) //nolint:staticcheck // mirrors production context key
	if got := getDNSUserFromContext(r2); got == nil || *got != "uid-9" {
		t.Errorf("want uid-9, got %v", got)
	}
}
