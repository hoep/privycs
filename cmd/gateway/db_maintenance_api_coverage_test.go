package main

// Handler-level coverage tests for db_maintenance_api.go. The DBMaintenanceAPI
// handlers take a `getDB func() *sql.DB` accessor; we supply either a nil-DB
// accessor (driving the "Database connection not available" 500 branch that
// returns before any goroutine is spawned) or a sqlmock-backed accessor for the
// synchronous query branches. The asynchronous operations (VACUUM/REINDEX/
// ANALYZE/REPACK) are exercised only via branches that return *before* spawning
// their background goroutine (nil DB, bad JSON, invalid table name), so no real
// command execution, network or DB write happens off-thread and the tests stay
// race-free.
//
// All helpers/tests are prefixed `dbmCov` to avoid collision with existing
// helpers (newSQLMockDBManager, covWithClaims, newHandlerCovGateway, bks*, um*).

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// dbmCovNilHandler returns a handler whose getDB accessor yields nil, hitting the
// "Database connection not available" 500 branch in every handler.
func dbmCovNilHandler() *DBMaintenanceAPIHandler {
	return NewDBMaintenanceAPIHandler(func() *sql.DB { return nil })
}

// dbmCovMockHandler returns a handler backed by a sqlmock *sql.DB plus its mock.
func dbmCovMockHandler(t *testing.T) (*DBMaintenanceAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewDBMaintenanceAPIHandler(func() *sql.DB { return db }), mock
}

// ===========================================================================
// Nil-DB 500 branch for every handler that checks getDB() first
// ===========================================================================

func TestDbmCovHandlers_NilDB_500(t *testing.T) {
	t.Parallel()
	h := dbmCovNilHandler()

	cases := []struct {
		name   string
		method string
		body   string
		fn     func(http.ResponseWriter, *http.Request)
	}{
		{"DBHealth", http.MethodGet, "", h.HandleGetDBHealth},
		{"AutovacuumConfig", http.MethodGet, "", h.HandleGetAutovacuumConfig},
		{"UpdateAutovacuumConfig", http.MethodPost, `{}`, h.HandleUpdateAutovacuumConfig},
		{"RunVacuum", http.MethodPost, `{}`, h.HandleRunVacuum},
		{"RunRepack", http.MethodPost, `{}`, h.HandleRunRepack},
		{"RunReindex", http.MethodPost, "", h.HandleRunReindex},
		{"RunAnalyze", http.MethodPost, "", h.HandleRunAnalyze},
		{"PgRepackStatus", http.MethodGet, "", h.HandleGetPgRepackStatus},
		{"InstallPgRepack", http.MethodPost, "", h.HandleInstallPgRepack},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var body *bytes.Buffer = bytes.NewBufferString(tc.body)
			req := httptest.NewRequest(tc.method, "/api/v1/maintenance/db/"+tc.name, body)
			w := httptest.NewRecorder()
			tc.fn(w, req)
			if w.Code != http.StatusInternalServerError {
				t.Fatalf("%s: want 500, got %d (%s)", tc.name, w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), "Database connection not available") {
				t.Errorf("%s: expected nil-DB message: %s", tc.name, w.Body.String())
			}
		})
	}
}

// ===========================================================================
// HandleGetDBHealth
// ===========================================================================

func TestDbmCovGetDBHealth_DBInfoError_500(t *testing.T) {
	t.Parallel()
	h, mock := dbmCovMockHandler(t)
	mock.ExpectQuery(`current_database\(\)`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/maintenance/db/health", nil)
	w := httptest.NewRecorder()
	h.HandleGetDBHealth(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to get database info") {
		t.Errorf("expected db-info failure message: %s", w.Body.String())
	}
}

func TestDbmCovGetDBHealth_Happy_200(t *testing.T) {
	t.Parallel()
	h, mock := dbmCovMockHandler(t)
	// 1) database name + size
	mock.ExpectQuery(`current_database\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"current_database", "pg_database_size"}).AddRow("privycs", int64(1024)))
	// 2) version()
	mock.ExpectQuery(`version\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow("PostgreSQL 17.0 on x86_64"))
	// 3) pg_repack extension count
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// 4) pgstattuple extension count
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// 5) per-table stats (empty result set is fine)
	mock.ExpectQuery(`FROM pg_stat_user_tables`).
		WillReturnRows(sqlmock.NewRows([]string{
			"schemaname", "relname", "total_size", "table_size", "index_size",
			"live_tuples", "dead_tuples", "last_vacuum", "last_autovacuum",
			"last_analyze", "last_autoanalyze", "vacuum_count", "autovacuum_count",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/maintenance/db/health", nil)
	w := httptest.NewRecorder()
	h.HandleGetDBHealth(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"database_name":"privycs"`) {
		t.Errorf("expected database_name: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleGetAutovacuumConfig
// ===========================================================================

func TestDbmCovGetAutovacuumConfig_QueryError_500(t *testing.T) {
	t.Parallel()
	h, mock := dbmCovMockHandler(t)
	mock.ExpectQuery(`FROM pg_settings`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/maintenance/db/autovacuum", nil)
	w := httptest.NewRecorder()
	h.HandleGetAutovacuumConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestDbmCovGetAutovacuumConfig_Happy_200(t *testing.T) {
	t.Parallel()
	h, mock := dbmCovMockHandler(t)
	rows := sqlmock.NewRows([]string{"name", "setting"}).
		AddRow("autovacuum", "on").
		AddRow("autovacuum_vacuum_threshold", "50").
		AddRow("autovacuum_vacuum_scale_factor", "0.2").
		AddRow("autovacuum_naptime", "60").
		AddRow("maintenance_work_mem", "65536")
	mock.ExpectQuery(`FROM pg_settings`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/maintenance/db/autovacuum", nil)
	w := httptest.NewRecorder()
	h.HandleGetAutovacuumConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"enabled":true`) {
		t.Errorf("expected enabled flag: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateAutovacuumConfig (validation branches; no goroutine)
// ===========================================================================

func TestDbmCovUpdateAutovacuumConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/autovacuum", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleUpdateAutovacuumConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDbmCovUpdateAutovacuumConfig_NegativeThreshold_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/autovacuum",
		bytes.NewBufferString(`{"autovacuum_vacuum_threshold":-1}`))
	w := httptest.NewRecorder()
	h.HandleUpdateAutovacuumConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "autovacuum_vacuum_threshold must be") {
		t.Errorf("expected threshold validation: %s", w.Body.String())
	}
}

func TestDbmCovUpdateAutovacuumConfig_ScaleFactorOutOfRange_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/autovacuum",
		bytes.NewBufferString(`{"autovacuum_vacuum_scale_factor":2.0,"autovacuum_naptime":60}`))
	w := httptest.NewRecorder()
	h.HandleUpdateAutovacuumConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "scale_factor must be between 0 and 1") {
		t.Errorf("expected scale-factor validation: %s", w.Body.String())
	}
}

func TestDbmCovUpdateAutovacuumConfig_NaptimeTooLow_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/autovacuum",
		bytes.NewBufferString(`{"autovacuum_naptime":0}`))
	w := httptest.NewRecorder()
	h.HandleUpdateAutovacuumConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "autovacuum_naptime must be") {
		t.Errorf("expected naptime validation: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleRunVacuum / HandleRunRepack (synchronous pre-goroutine branches)
// ===========================================================================

func TestDbmCovRunVacuum_BadJSON_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/vacuum", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleRunVacuum(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDbmCovRunVacuum_InvalidTable_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	// Invalid table name -> rejected before the async goroutine is spawned.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/vacuum",
		bytes.NewBufferString(`{"table_name":"bad;name"}`))
	w := httptest.NewRecorder()
	h.HandleRunVacuum(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid table name") {
		t.Errorf("expected invalid-table message: %s", w.Body.String())
	}
}

func TestDbmCovRunRepack_NotInstalled_400(t *testing.T) {
	t.Parallel()
	h, mock := dbmCovMockHandler(t)
	// pg_repack extension count = 0 -> "not installed" 400, returns before
	// spawning the async exec goroutine.
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/repack", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleRunRepack(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "pg_repack extension not installed") {
		t.Errorf("expected not-installed message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleRunReindex / HandleRunAnalyze invalid-table (pre-goroutine 400)
// ===========================================================================

func TestDbmCovRunReindex_InvalidTable_400(t *testing.T) {
	t.Parallel()
	h, mock := dbmCovMockHandler(t)
	// current_database() query runs first; return a row so we reach the table
	// validation. Invalid table name -> 400 before the async goroutine.
	mock.ExpectQuery(`current_database\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"current_database"}).AddRow("privycs"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/reindex?table=bad%20name", nil)
	w := httptest.NewRecorder()
	h.HandleRunReindex(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid table name") {
		t.Errorf("expected invalid-table message: %s", w.Body.String())
	}
}

func TestDbmCovRunAnalyze_InvalidTable_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/analyze?table=bad%20name", nil)
	w := httptest.NewRecorder()
	h.HandleRunAnalyze(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid table name") {
		t.Errorf("expected invalid-table message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleInstallPgRepack (already-installed short-circuit; no exec)
// ===========================================================================

func TestDbmCovInstallPgRepack_AlreadyInstalled_200(t *testing.T) {
	t.Parallel()
	h, mock := dbmCovMockHandler(t)
	// extension count > 0 -> "already installed", returns before any exec.
	mock.ExpectQuery(`pg_extension`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/repack/install", nil)
	w := httptest.NewRecorder()
	h.HandleInstallPgRepack(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already installed") {
		t.Errorf("expected already-installed message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateScheduledConfig (validation branches only; no worker state)
// ===========================================================================

func TestDbmCovUpdateScheduledConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/scheduled", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleUpdateScheduledConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDbmCovUpdateScheduledConfig_BadInterval_400(t *testing.T) {
	t.Parallel()
	h, _ := dbmCovMockHandler(t)

	// interval_hours outside [1,168] -> 400 before touching the worker singleton.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/db/scheduled",
		bytes.NewBufferString(`{"interval_hours":999}`))
	w := httptest.NewRecorder()
	h.HandleUpdateScheduledConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "interval_hours must be between 1 and 168") {
		t.Errorf("expected interval validation: %s", w.Body.String())
	}
}
