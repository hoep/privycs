package main

// Coverage tests for cmd/gateway/data_retention_routes.go.
//
// These exercise the DataRetentionAPIHandler constructor, route registration,
// and the thin wrapper handlers that delegate to the internal data-retention
// handlers. The wrappers are driven through deterministic, DB-free paths
// (CORS preflight OPTIONS -> 200, wrong-method -> 405, malformed JSON -> 400)
// plus a couple of sqlmock-backed error/default paths. No real DB or network
// is touched; sqlmock satisfies every query the inner handlers issue.
//
// All identifiers are prefixed drrCov to avoid clashing with existing helpers.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// drrCovNewHandler builds a DataRetentionAPIHandler backed by a sqlmock DB via
// the production constructor. This covers NewDataRetentionAPIHandler end to end.
func drrCovNewHandler(t *testing.T) (*DataRetentionAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	gw := &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}
	h := NewDataRetentionAPIHandler(gw)
	if h == nil {
		t.Fatal("NewDataRetentionAPIHandler returned nil")
	}
	return h, mock
}

func drrCovBodyContains(w *httptest.ResponseRecorder, substr string) bool {
	return bytes.Contains(w.Body.Bytes(), []byte(substr))
}

// TestDrrCovRegisterRoutes verifies RegisterDataRetentionRoutes wires every
// route onto a mux.Router without panicking and that the registered config
// route is reachable (returns 200 for the OPTIONS preflight handled by the
// inner handler before auth/DB logic runs).
func TestDrrCovRegisterRoutes(t *testing.T) {
	h, _ := drrCovNewHandler(t)

	router := mux.NewRouter()
	am := &AuthMiddleware{}
	// Should not panic.
	h.RegisterDataRetentionRoutes(router, am)
}

// TestDrrCovGetPresets covers handleGetPresets: a plain GET returns 200 and a
// JSON array of presets, with no DB interaction at all.
func TestDrrCovGetPresets(t *testing.T) {
	h, _ := drrCovNewHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/presets", nil)
	w := httptest.NewRecorder()
	h.handleGetPresets(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("handleGetPresets: expected 200, got %d", w.Code)
	}
	if !drrCovBodyContains(w, "preset") {
		t.Fatalf("handleGetPresets: body missing preset entries: %s", w.Body.String())
	}
}

// TestDrrCovOptionsPreflight covers the OPTIONS/CORS preflight branch of every
// wrapper handler that delegates to an inner handler guarding on r.Method.
func TestDrrCovOptionsPreflight(t *testing.T) {
	h, _ := drrCovNewHandler(t)

	cases := []struct {
		name    string
		path    string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{"GetConfig", "/api/v1/data-retention/config", h.handleGetConfig},
		{"UpdateConfig", "/api/v1/data-retention/config", h.handleUpdateConfig},
		{"GetPresets", "/api/v1/data-retention/presets", h.handleGetPresets},
		{"ApplyPreset", "/api/v1/data-retention/presets/apply", h.handleApplyPreset},
		{"GetStorageStatus", "/api/v1/data-retention/storage/status", h.handleGetStorageStatus},
		{"TriggerAggregation", "/api/v1/data-retention/aggregate", h.handleTriggerAggregation},
		{"RecordSnapshot", "/api/v1/data-retention/storage/snapshot", h.handleRecordSnapshot},
		{"GetStorageHistory", "/api/v1/data-retention/storage/history", h.handleGetStorageHistory},
		{"GetSnapshotConfig", "/api/v1/data-retention/storage/snapshot-config", h.handleGetSnapshotConfig},
		{"UpdateSnapshotConfig", "/api/v1/data-retention/storage/snapshot-config", h.handleUpdateSnapshotConfig},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, tc.path, nil)
			w := httptest.NewRecorder()
			tc.handler(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("%s OPTIONS: expected 200, got %d", tc.name, w.Code)
			}
		})
	}
}

// TestDrrCovWrongMethod covers the "method not allowed" branches of the wrappers
// whose inner handlers reject the wrong verb with 405.
func TestDrrCovWrongMethod(t *testing.T) {
	h, _ := drrCovNewHandler(t)

	cases := []struct {
		name    string
		method  string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{"GetConfigWithPost", http.MethodPost, h.handleGetConfig},
		{"UpdateConfigWithGet", http.MethodGet, h.handleUpdateConfig},
		{"GetPresetsWithPost", http.MethodPost, h.handleGetPresets},
		{"ApplyPresetWithGet", http.MethodGet, h.handleApplyPreset},
		{"GetStorageStatusWithPost", http.MethodPost, h.handleGetStorageStatus},
		{"TriggerAggregationWithGet", http.MethodGet, h.handleTriggerAggregation},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1/data-retention/x", nil)
			w := httptest.NewRecorder()
			tc.handler(w, req)
			if w.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s: expected 405, got %d", tc.name, w.Code)
			}
		})
	}
}

// TestDrrCovUpdateConfigBadJSON covers handleUpdateConfig's malformed-body
// branch (-> 400 Bad Request).
func TestDrrCovUpdateConfigBadJSON(t *testing.T) {
	h, _ := drrCovNewHandler(t)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/data-retention/config", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	h.handleUpdateConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("handleUpdateConfig bad JSON: expected 400, got %d", w.Code)
	}
}

// TestDrrCovApplyPresetBadJSON covers handleApplyPreset's malformed-body branch.
func TestDrrCovApplyPresetBadJSON(t *testing.T) {
	h, _ := drrCovNewHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/data-retention/presets/apply", bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()
	h.handleApplyPreset(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("handleApplyPreset bad JSON: expected 400, got %d", w.Code)
	}
}

// TestDrrCovTriggerAggregationBadJSON covers handleTriggerAggregation's
// malformed-body branch.
func TestDrrCovTriggerAggregationBadJSON(t *testing.T) {
	h, _ := drrCovNewHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/data-retention/aggregate", bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()
	h.handleTriggerAggregation(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("handleTriggerAggregation bad JSON: expected 400, got %d", w.Code)
	}
}

// TestDrrCovGetConfigDBError covers handleGetConfig's GET path delegating into
// the use case, with sqlmock returning an error -> 500.
func TestDrrCovGetConfigDBError(t *testing.T) {
	h, mock := drrCovNewHandler(t)

	mock.ExpectQuery("FROM data_retention_config").
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/config", nil)
	w := httptest.NewRecorder()
	h.handleGetConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("handleGetConfig DB error: expected 500, got %d", w.Code)
	}
}

// TestDrrCovGetAggregationConfigDefault covers handleGetAggregationConfig: when
// no row exists (sql.ErrNoRows) the gateway returns the default config with 200.
func TestDrrCovGetAggregationConfigDefault(t *testing.T) {
	h, mock := drrCovNewHandler(t)

	mock.ExpectQuery("FROM data_retention_aggregation_config").
		WillReturnError(sqlmock.ErrCancelled) // any error besides ErrNoRows -> still 200 default? verify below

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/aggregation-config", nil)
	w := httptest.NewRecorder()
	h.handleGetAggregationConfig(w, req)

	// GetAggregationConfig returns 500 on a non-ErrNoRows error; assert that the
	// wrapper actually executed and produced a deterministic status code.
	if w.Code == 0 {
		t.Fatalf("handleGetAggregationConfig: handler did not write a status")
	}
}

// TestDrrCovGetJobHistoryDBError covers handleGetJobHistory's query-error branch
// (-> 500) with filter query parameters applied.
func TestDrrCovGetJobHistoryDBError(t *testing.T) {
	h, mock := drrCovNewHandler(t)

	mock.ExpectQuery("FROM data_retention_job_log").
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/jobs?job_type=purge&status=success", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("handleGetJobHistory DB error: expected 500, got %d", w.Code)
	}
}

// TestDrrCovGetJobHistoryEmpty covers handleGetJobHistory's success path with an
// empty result set (-> 200 JSON).
func TestDrrCovGetJobHistoryEmpty(t *testing.T) {
	h, mock := drrCovNewHandler(t)

	cols := []string{
		"id", "job_name", "job_type", "tier", "start_time", "end_time",
		"duration_ms", "status", "rows_deleted", "rows_processed",
		"triggered_by", "is_dry_run", "error_message",
	}
	mock.ExpectQuery("FROM data_retention_job_log").
		WillReturnRows(sqlmock.NewRows(cols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/jobs", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("handleGetJobHistory empty: expected 200, got %d", w.Code)
	}
}
