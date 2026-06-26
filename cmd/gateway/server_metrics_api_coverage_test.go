package main

// Coverage tests for the server-metrics HTTP handlers in server_metrics_api.go.
//
// Each handler is driven through httptest. The Gateway's dbManager is wired with
// a ServerMetricsRepository whose getDB closure returns a sqlmock *sql.DB, so the
// DB-backed read/cleanup paths are exercised against mocked queries -- no real
// database, network, exec or agent dispatch. The nil-dbManager (503), bad-input
// (400), and wrong-method (405) branches need no DB at all.
//
// Unique prefix for this file: smaCov.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/testutil"
)

// smaCovHandler builds a ServerMetricsAPIHandler whose dbManager holds a real
// ServerMetricsRepository bound to the mocked *sql.DB.
func smaCovHandler(t *testing.T) (*ServerMetricsAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	repo := repository.NewServerMetricsRepository(func() *sql.DB { return db })
	gw := &Gateway{dbManager: &DatabaseManager{serverMetricsRepository: repo}}
	return NewServerMetricsAPIHandler(gw), mock
}

// smaCovNilDBHandler builds a handler whose Gateway has a nil dbManager, so every
// DB-backed handler takes the 503 service-unavailable branch.
func smaCovNilDBHandler() *ServerMetricsAPIHandler {
	return NewServerMetricsAPIHandler(&Gateway{})
}

func smaCovReq(t *testing.T, method, target string, vars map[string]string) *http.Request {
	t.Helper()
	r := httptest.NewRequest(method, target, nil)
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

func smaCovDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var out map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response: %v -- body=%q", err, rec.Body.String())
	}
	return out
}

// ===========================================================================
// HandleLatestServerMetrics
// ===========================================================================

func TestSmaCovLatest_NilDB(t *testing.T) {
	h := smaCovNilDBHandler()
	rec := httptest.NewRecorder()
	h.HandleLatestServerMetrics(rec, smaCovReq(t, http.MethodGet, "/", map[string]string{"serverID": "s1"}))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", rec.Code)
	}
}

func TestSmaCovLatest_DBError(t *testing.T) {
	h, mock := smaCovHandler(t)
	mock.ExpectQuery(`FROM server_metrics_timeseries`).
		WithArgs("s1").
		WillReturnError(errors.New("no rows"))

	rec := httptest.NewRecorder()
	h.HandleLatestServerMetrics(rec, smaCovReq(t, http.MethodGet, "/", map[string]string{"serverID": "s1"}))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d -- body=%s", rec.Code, rec.Body.String())
	}
}

// ===========================================================================
// HandleServerMetricsHistory
// ===========================================================================

func TestSmaCovHistory_NilDB(t *testing.T) {
	h := smaCovNilDBHandler()
	rec := httptest.NewRecorder()
	h.HandleServerMetricsHistory(rec, smaCovReq(t, http.MethodGet, "/?duration=2h", map[string]string{"serverID": "s1"}))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", rec.Code)
	}
}

func TestSmaCovHistory_DBError(t *testing.T) {
	h, mock := smaCovHandler(t)
	mock.ExpectQuery(`FROM server_metrics_timeseries`).
		WillReturnError(errors.New("history failed"))

	rec := httptest.NewRecorder()
	// Default duration (no query param) exercises the time.Hour default path.
	h.HandleServerMetricsHistory(rec, smaCovReq(t, http.MethodGet, "/", map[string]string{"serverID": "s1"}))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ===========================================================================
// HandleServerMetricsTimeSeries
// ===========================================================================

func TestSmaCovTimeSeries_BadStart(t *testing.T) {
	h, _ := smaCovHandler(t)
	rec := httptest.NewRecorder()
	h.HandleServerMetricsTimeSeries(rec, smaCovReq(t, http.MethodGet, "/?start=not-a-time",
		map[string]string{"serverID": "s1", "metricName": "cpu"}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestSmaCovTimeSeries_BadEnd(t *testing.T) {
	h, _ := smaCovHandler(t)
	rec := httptest.NewRecorder()
	h.HandleServerMetricsTimeSeries(rec, smaCovReq(t, http.MethodGet,
		"/?start=2026-01-01T00:00:00Z&end=garbage",
		map[string]string{"serverID": "s1", "metricName": "cpu"}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestSmaCovTimeSeries_NilDB(t *testing.T) {
	h := smaCovNilDBHandler()
	rec := httptest.NewRecorder()
	h.HandleServerMetricsTimeSeries(rec, smaCovReq(t, http.MethodGet, "/",
		map[string]string{"serverID": "s1", "metricName": "cpu"}))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", rec.Code)
	}
}

func TestSmaCovTimeSeries_DBError(t *testing.T) {
	h, mock := smaCovHandler(t)
	mock.ExpectQuery(`server_metrics_timeseries`).
		WillReturnError(errors.New("series failed"))

	rec := httptest.NewRecorder()
	h.HandleServerMetricsTimeSeries(rec, smaCovReq(t, http.MethodGet, "/",
		map[string]string{"serverID": "s1", "metricName": "cpu_usage_percent"}))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ===========================================================================
// HandleServersList
// ===========================================================================

func TestSmaCovServersList_NilDBFallback(t *testing.T) {
	h := smaCovNilDBHandler()
	rec := httptest.NewRecorder()
	h.HandleServersList(rec, smaCovReq(t, http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	body := smaCovDecode(t, rec)
	if body["source"] != "connected_agents" {
		t.Fatalf("want connected_agents source, got %v", body["source"])
	}
}

func TestSmaCovServersList_EmptyDB(t *testing.T) {
	h, mock := smaCovHandler(t)
	// GetLatest errors -> handler returns empty list with database_empty source.
	mock.ExpectQuery(`FROM server_metrics_timeseries`).
		WithArgs("privycs-server").
		WillReturnError(errors.New("no rows"))

	rec := httptest.NewRecorder()
	h.HandleServersList(rec, smaCovReq(t, http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", rec.Code, rec.Body.String())
	}
	body := smaCovDecode(t, rec)
	if body["source"] != "database_empty" {
		t.Fatalf("want database_empty source, got %v", body["source"])
	}
}

// ===========================================================================
// HandleServerMetricsCleanup
// ===========================================================================

func TestSmaCovCleanup_WrongMethod(t *testing.T) {
	h, _ := smaCovHandler(t)
	rec := httptest.NewRecorder()
	h.HandleServerMetricsCleanup(rec, smaCovReq(t, http.MethodGet, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("want 405, got %d", rec.Code)
	}
}

func TestSmaCovCleanup_NilDB(t *testing.T) {
	h := smaCovNilDBHandler()
	rec := httptest.NewRecorder()
	h.HandleServerMetricsCleanup(rec, smaCovReq(t, http.MethodPost, "/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", rec.Code)
	}
}

func TestSmaCovCleanup_Success(t *testing.T) {
	h, mock := smaCovHandler(t)
	mock.ExpectExec(`DELETE FROM server_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(0, 42))

	rec := httptest.NewRecorder()
	h.HandleServerMetricsCleanup(rec, smaCovReq(t, http.MethodPost, "/?retention_days=7", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", rec.Code, rec.Body.String())
	}
	body := smaCovDecode(t, rec)
	if body["deleted_count"] != float64(42) || body["retention_days"] != float64(7) {
		t.Fatalf("unexpected cleanup body: %v", body)
	}
}

func TestSmaCovCleanup_DBError(t *testing.T) {
	h, mock := smaCovHandler(t)
	mock.ExpectExec(`DELETE FROM server_metrics_timeseries`).
		WillReturnError(errors.New("delete failed"))

	rec := httptest.NewRecorder()
	h.HandleServerMetricsCleanup(rec, smaCovReq(t, http.MethodPost, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ===========================================================================
// respondJSON helper -- encode-error branch
// ===========================================================================

func TestSmaCovRespondJSON_EncodeError(t *testing.T) {
	h := smaCovNilDBHandler()
	rec := httptest.NewRecorder()
	// channels cannot be JSON-encoded; drives the error-logging branch.
	h.respondJSON(rec, make(chan int))
}
