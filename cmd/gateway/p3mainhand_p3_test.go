package main

// Coverage tests for maintenance_handlers.go (P3 batch).
//
// Covers the pre-DB branches (method guard, body validation, allowlist
// checks) of:
//   HandleGetAggregationCompleteness
//   HandleBackfillAggregations
//   HandleBackfillGap
//
// The success paths of these handlers fan out dozens of concurrent
// aggregation queries across goroutines (see maintenance_helpers.go
// analyzeAllTables / the per-table-function loops in
// HandleBackfillAggregations) -- exercising those against a shared sqlmock
// instance is fragile and out of scope here. We stick to branches that
// return before any such fan-out begins.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// CONTRACT PIN: HandleGetAggregationCompleteness only accepts GET.
func TestP3MainHandGetAggregationCompletenessWrongMethod(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/aggregation-completeness", nil)
	w := httptest.NewRecorder()
	g.HandleGetAggregationCompleteness(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405 for POST, got %d", w.Code)
	}
}

// CONTRACT PIN: HandleBackfillAggregations only accepts POST.
func TestP3MainHandBackfillAggregationsWrongMethod(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/maintenance/backfill", nil)
	w := httptest.NewRecorder()
	g.HandleBackfillAggregations(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405 for GET, got %d", w.Code)
	}
}

func TestP3MainHandBackfillAggregationsInvalidBody(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/backfill", bytes.NewBufferString(`{not-json`))
	w := httptest.NewRecorder()
	g.HandleBackfillAggregations(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid JSON body, got %d", w.Code)
	}
}

func TestP3MainHandBackfillAggregationsMissingTableName(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/backfill", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleBackfillAggregations(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 when table_name is missing, got %d", w.Code)
	}
}

// CONTRACT PIN: an unsupported table_name value hits the switch's default
// case and 400s before any aggregation function runs.
func TestP3MainHandBackfillAggregationsUnsupportedTable(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/backfill", bytes.NewBufferString(`{"table_name":"not_a_real_table"}`))
	w := httptest.NewRecorder()
	g.HandleBackfillAggregations(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for unsupported table_name, got %d body=%s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: HandleBackfillGap only accepts POST.
func TestP3MainHandBackfillGapWrongMethod(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/maintenance/backfill-gap", nil)
	w := httptest.NewRecorder()
	g.HandleBackfillGap(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405 for GET, got %d", w.Code)
	}
}

func TestP3MainHandBackfillGapInvalidBody(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/backfill-gap", bytes.NewBufferString(`{not-json`))
	w := httptest.NewRecorder()
	g.HandleBackfillGap(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid JSON body, got %d", w.Code)
	}
}

func TestP3MainHandBackfillGapMissingTableName(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/backfill-gap", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleBackfillGap(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 when table_name is missing, got %d", w.Code)
	}
}

func TestP3MainHandBackfillGapMissingTimeRange(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/backfill-gap", bytes.NewBufferString(`{"table_name":"network_metrics_1min"}`))
	w := httptest.NewRecorder()
	g.HandleBackfillGap(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 when start_time/end_time are missing, got %d", w.Code)
	}
}

func TestP3MainHandBackfillGapEndBeforeStart(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := `{"table_name":"network_metrics_1min","start_time":"2026-01-02T00:00:00Z","end_time":"2026-01-01T00:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/backfill-gap", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleBackfillGap(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 when end_time is before start_time, got %d", w.Code)
	}
}

// CONTRACT PIN: table_name is validated against a fixed allowlist before
// being interpolated into the backfill_gap_<table_name> function name
// (function-name-injection guard).
func TestP3MainHandBackfillGapUnsupportedTable(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := `{"table_name":"not_allowed; drop table x","start_time":"2026-01-01T00:00:00Z","end_time":"2026-01-02T00:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/maintenance/backfill-gap", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleBackfillGap(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for unsupported table_name, got %d body=%s", w.Code, w.Body.String())
	}
}
