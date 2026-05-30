package main

// Coverage tests for data_retention_routes.go (Phase F-181).
//
// Covers:
//   handleGetJobHistory -- pure query-building handler with DB call.
//   handle*  delegation methods -- pass-through to internal handlers.
//
// The constructor NewDataRetentionAPIHandler needs a live DB; we
// build a handler manually with sqlmock-backed fields for the
// query-building tests.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// handleGetJobHistory
// ============================================================================

func TestHandleGetJobHistory_HappyDefaults(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	h := &DataRetentionAPIHandler{gateway: gw}

	mock.ExpectQuery("FROM data_retention_job_log").
		WithArgs(50). // default limit
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "job_name", "job_type", "tier", "start_time",
			"end_time", "duration_ms", "status", "rows_deleted",
			"rows_processed", "triggered_by", "is_dry_run", "error_message",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/jobs", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
}

func TestHandleGetJobHistory_WithJobTypeFilter(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	h := &DataRetentionAPIHandler{gateway: gw}

	mock.ExpectQuery("FROM data_retention_job_log").
		WithArgs("vacuum", 50).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "job_name", "job_type", "tier", "start_time",
			"end_time", "duration_ms", "status", "rows_deleted",
			"rows_processed", "triggered_by", "is_dry_run", "error_message",
		}))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/data-retention/jobs?job_type=vacuum", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
}

func TestHandleGetJobHistory_WithBothFilters(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	h := &DataRetentionAPIHandler{gateway: gw}

	mock.ExpectQuery("FROM data_retention_job_log").
		WithArgs("vacuum", "completed", 50).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "job_name", "job_type", "tier", "start_time",
			"end_time", "duration_ms", "status", "rows_deleted",
			"rows_processed", "triggered_by", "is_dry_run", "error_message",
		}))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/data-retention/jobs?job_type=vacuum&status=completed", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
}

func TestHandleGetJobHistory_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	h := &DataRetentionAPIHandler{gateway: gw}
	mock.ExpectQuery("FROM data_retention_job_log").
		WillReturnError(errors.New("connection refused"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/jobs", nil)
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// CONTRACT PIN: handleGetJobHistory returns a bare JSON array
// (not a wrapped envelope). The dashboard expects this exact
// shape for charting.
func TestHandleGetJobHistory_ResponseIsJSONArray(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	gw := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}
	h := &DataRetentionAPIHandler{gateway: gw}
	mock.ExpectQuery("FROM data_retention_job_log").
		WithArgs(50).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "job_name", "job_type", "tier", "start_time",
			"end_time", "duration_ms", "status", "rows_deleted",
			"rows_processed", "triggered_by", "is_dry_run", "error_message",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/data-retention/jobs", nil)
	req = req.WithContext(context.Background())
	w := httptest.NewRecorder()
	h.handleGetJobHistory(w, req)

	// Response body must parse as []JobLog (bare array).
	var arr []map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &arr); err != nil {
		t.Errorf("response must be a JSON array, got error %v body=%s",
			err, w.Body.String())
	}
}
