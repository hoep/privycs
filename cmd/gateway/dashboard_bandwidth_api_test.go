package main

// Coverage tests for dashboard_bandwidth_api.go (Phase F-124).
//
// Covers:
//   HandleBandwidthHistory -- query-param routing, table/interval
//                             selection, row scanning, JSON envelope.
//
// The handler picks one of four aggregation tables based on the
// `range` param. Each branch must be exercised; mis-routing the
// table would silently return empty data for the wrong window.

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// gwWithBandwidthPool builds a Gateway whose g.connectionPool.GetDB()
// returns an sqlmock-backed *sql.DB. HandleBandwidthHistory reaches
// the DB via g.connectionPool (NOT g.dbManager), so the helper must
// wire the pool directly.
func gwWithBandwidthPool(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	gw := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
	return gw, mock
}

// ============================================================================
// Range routing: 1h, 24h (default), 7d, 30d, default-empty, invalid
// ============================================================================

// CONTRACT PIN: each range value MUST select the corresponding
// aggregation table. Mis-routing (e.g. picking the 5min table for a
// 30d query) would either flood Postgres with millions of rows or
// silently return empty for older windows.
func TestHandleBandwidthHistory_RangeSelectsAggregationTable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		rng       string
		wantTable string
	}{
		{"1h", "network_metrics_1min"},
		{"24h", "network_metrics_5min"},
		{"7d", "network_metrics_hourly"},
		{"30d", "network_metrics_daily"},
	}
	for _, c := range cases {
		t.Run(c.rng, func(t *testing.T) {
			gw, mock := gwWithBandwidthPool(t)
			mock.ExpectQuery("FROM " + c.wantTable).
				WillReturnRows(sqlmock.NewRows([]string{"bucket", "rx", "tx"}))

			req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/bandwidth?range="+c.rng, nil)
			w := httptest.NewRecorder()
			gw.HandleBandwidthHistory(w, req)
			if w.Code != http.StatusOK {
				t.Errorf("range=%s: want 200, got %d (body=%s)", c.rng, w.Code, w.Body.String())
			}
		})
	}
}

// CONTRACT PIN: empty range param defaults to 24h. This is the
// dashboard's cold-start fetch -- a default switch to anything else
// (or to 400) would brick the bandwidth chart on first load.
func TestHandleBandwidthHistory_EmptyRangeDefaultsTo24h(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithBandwidthPool(t)
	mock.ExpectQuery("FROM network_metrics_5min").
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "rx", "tx"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/bandwidth", nil)
	w := httptest.NewRecorder()
	gw.HandleBandwidthHistory(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200 on empty range, got %d", w.Code)
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["range"] != "24h" {
		t.Errorf("default range echoed: got %v want 24h", resp["range"])
	}
}

// REGRESSION GUARD: an unrecognised range must produce 400. Without
// this guard, the switch's default arm would silently substitute a
// table name, which would either match a non-existent table (DB
// error) or worse, pick a stale aggregation accidentally.
func TestHandleBandwidthHistory_InvalidRangeReturns400(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithBandwidthPool(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/bandwidth?range=2y", nil)
	w := httptest.NewRecorder()
	gw.HandleBandwidthHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for unknown range, got %d", w.Code)
	}
}

// ============================================================================
// Result envelope
// ============================================================================

// CONTRACT PIN: when no rows come back, "data" MUST be an empty JSON
// array, not null. The frontend chart code does .map() on it; null
// would throw a runtime error in the browser.
func TestHandleBandwidthHistory_EmptyResultReturnsEmptyArray(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithBandwidthPool(t)
	mock.ExpectQuery("FROM network_metrics_5min").
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "rx", "tx"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/bandwidth", nil)
	w := httptest.NewRecorder()
	gw.HandleBandwidthHistory(w, req)

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	data, ok := resp["data"].([]interface{})
	if !ok {
		t.Fatalf("data field must be a JSON array, got %T", resp["data"])
	}
	if len(data) != 0 {
		t.Errorf("want empty array, got %d entries", len(data))
	}
}

func TestHandleBandwidthHistory_HappyRowDeserialization(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithBandwidthPool(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{"bucket", "rx", "tx"}).
		AddRow(now.Add(-2*time.Hour), int64(1024), int64(2048)).
		AddRow(now.Add(-1*time.Hour), int64(4096), int64(8192))
	mock.ExpectQuery("FROM network_metrics_5min").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/bandwidth", nil)
	w := httptest.NewRecorder()
	gw.HandleBandwidthHistory(w, req)

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	data, _ := resp["data"].([]interface{})
	if len(data) != 2 {
		t.Fatalf("want 2 buckets, got %d", len(data))
	}
	bp := data[0].(map[string]interface{})
	if _, ok := bp["time"].(string); !ok {
		t.Errorf("time field must be a string, got %T", bp["time"])
	}
	if bp["rx"].(float64) != 1024 {
		t.Errorf("rx: got %v want 1024", bp["rx"])
	}
	if bp["tx"].(float64) != 2048 {
		t.Errorf("tx: got %v want 2048", bp["tx"])
	}
}

func TestHandleBandwidthHistory_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithBandwidthPool(t)
	mock.ExpectQuery("FROM network_metrics_5min").
		WillReturnError(errors.New("connection refused"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/bandwidth", nil)
	w := httptest.NewRecorder()
	gw.HandleBandwidthHistory(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on DB error, got %d", w.Code)
	}
}
