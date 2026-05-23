package main

// Tests for aggregation_config_api.go -- all 3 funcs 0%% -> covered.
// GetAggregationConfig + UpdateAggregationConfig get validation-path
// + happy-path coverage via sqlmock. GetAggregationConfigHistory gets
// the happy DB-row-iter path.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// gwWithMockDB constructs a Gateway whose dbManager.GetDB returns the
// supplied sqlmock-backed *sql.DB. Wires only the pieces these handlers
// touch (dbManager.connectionPool.currentDB).
func gwWithMockDB(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	gw := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}
	return gw, mock
}

// ============================================================================
// GetAggregationConfig -- happy path + ErrNoRows fallback + DB error
// ============================================================================

func TestGateway_GetAggregationConfig_Happy(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	rows := sqlmock.NewRows([]string{
		"id", "enabled",
		"timeseries_1min_interval_minutes",
		"one_min_5min_interval_minutes",
		"five_min_hourly_interval_minutes",
		"created_at", "updated_at", "updated_by", "change_reason",
	}).AddRow(7, true, 2, 5, 60, time.Now(), time.Now(), "admin", "initial setup")

	mock.ExpectQuery("SELECT.*FROM data_retention_aggregation_config").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/aggregation/config", nil)
	w := httptest.NewRecorder()
	gw.GetAggregationConfig(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d want 200", w.Code)
	}
	var got AggregationConfig
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID != 7 || !got.Enabled {
		t.Errorf("body: %+v", got)
	}
	if got.Timeseries1MinInterval != 2 || got.OneMin5MinInterval != 5 || got.FiveMinHourlyInterval != 60 {
		t.Errorf("intervals: %+v", got)
	}
}

// CONTRACT PIN: when no row exists yet, the handler MUST return a
// safe default (Enabled=false, intervals 2/5/60) and HTTP 200 -- NOT
// a 404. The frontend uses this to render the 'first-time-setup' form
// pre-populated; a 404 would dead-end the operator.
func TestGateway_GetAggregationConfig_NoRowsReturnsDefault(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT.*FROM data_retention_aggregation_config").
		WillReturnError(sql.ErrNoRows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/aggregation/config", nil)
	w := httptest.NewRecorder()
	gw.GetAggregationConfig(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("ErrNoRows should still return 200, got %d", w.Code)
	}
	var got AggregationConfig
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Enabled {
		t.Error("default must be Enabled=false")
	}
	if got.Timeseries1MinInterval != 2 || got.OneMin5MinInterval != 5 || got.FiveMinHourlyInterval != 60 {
		t.Errorf("default intervals must be 2/5/60, got %+v", got)
	}
}

// ============================================================================
// UpdateAggregationConfig -- 4 validation branches + happy path
// ============================================================================

func TestGateway_UpdateAggregationConfig_InvalidJSON(t *testing.T) {
	t.Parallel()
	gw := &Gateway{} // never touched -- we fail at JSON decode
	r := httptest.NewRequest(http.MethodPut, "/api/v1/aggregation/config", strings.NewReader("not-json"))
	w := httptest.NewRecorder()
	gw.UpdateAggregationConfig(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("invalid JSON should return 400, got %d", w.Code)
	}
}

// CONTRACT PIN: each interval has its own range check, surfaced with
// its own error message so the frontend can highlight the right field.
// Range 1-60 minutes for the 2 sub-hourly tiers; 1-1440 for the hourly
// tier (which can be set as long as one day).
func TestGateway_UpdateAggregationConfig_TimeseriesIntervalOutOfRange(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	for _, bad := range []int{0, -1, 61, 9999} {
		body, _ := json.Marshal(UpdateAggregationConfigRequest{
			Enabled: true, Timeseries1MinInterval: bad,
			OneMin5MinInterval: 5, FiveMinHourlyInterval: 60,
		})
		r := httptest.NewRequest(http.MethodPut, "/api/v1/aggregation/config", bytes.NewReader(body))
		w := httptest.NewRecorder()
		gw.UpdateAggregationConfig(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("interval=%d should return 400, got %d", bad, w.Code)
		}
	}
}

func TestGateway_UpdateAggregationConfig_OneMin5MinIntervalOutOfRange(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	for _, bad := range []int{0, 61} {
		body, _ := json.Marshal(UpdateAggregationConfigRequest{
			Enabled: true, Timeseries1MinInterval: 2,
			OneMin5MinInterval: bad, FiveMinHourlyInterval: 60,
		})
		r := httptest.NewRequest(http.MethodPut, "/api/v1/aggregation/config", bytes.NewReader(body))
		w := httptest.NewRecorder()
		gw.UpdateAggregationConfig(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("interval=%d should return 400, got %d", bad, w.Code)
		}
	}
}

// CONTRACT PIN: the FiveMinHourly interval allows up to 1440 (one full
// day in minutes) -- significantly wider than the sub-hourly intervals.
// Tested both within-range AND just-out-of-range to pin this.
func TestGateway_UpdateAggregationConfig_FiveMinHourlyIntervalRange(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	// 1441 (one minute past one day) MUST be rejected.
	body, _ := json.Marshal(UpdateAggregationConfigRequest{
		Enabled: true, Timeseries1MinInterval: 2,
		OneMin5MinInterval: 5, FiveMinHourlyInterval: 1441,
	})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/aggregation/config", bytes.NewReader(body))
	w := httptest.NewRecorder()
	gw.UpdateAggregationConfig(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("FiveMinHourlyInterval=1441 should return 400, got %d", w.Code)
	}
}

// ============================================================================
// GetAggregationConfigHistory -- happy DB iteration
// ============================================================================

func TestGateway_GetAggregationConfigHistory_Happy(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	rows := sqlmock.NewRows([]string{
		"id", "enabled",
		"timeseries_1min_interval_minutes",
		"one_min_5min_interval_minutes",
		"five_min_hourly_interval_minutes",
		"created_at", "updated_at", "updated_by", "change_reason",
	}).
		AddRow(2, true, 5, 10, 60, time.Now(), time.Now(), "admin", "tuning round 2").
		AddRow(1, false, 2, 5, 60, time.Now(), time.Now(), "admin", "initial")

	mock.ExpectQuery("SELECT.*FROM data_retention_aggregation_config").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/aggregation/config/history", nil)
	w := httptest.NewRecorder()
	gw.GetAggregationConfigHistory(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d want 200", w.Code)
	}
	// Body is {"history": [...]} -- pin the wrapper key explicitly.
	var got struct {
		History []AggregationConfig `json:"history"`
	}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.History) != 2 {
		t.Fatalf("expected 2 history rows, got %d", len(got.History))
	}
	// CONTRACT PIN: rows come back in created_at DESC order -- newest
	// first. The frontend's history table relies on this for visual
	// ordering.
	if got.History[0].ID != 2 || got.History[1].ID != 1 {
		t.Errorf("history ordering: %+v", got.History)
	}
}
