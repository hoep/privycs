package main

// Coverage tests for the DB-backed helpers in aggregation_worker.go that the
// pre-existing aggregation_worker_test.go intentionally left out ("require a
// real PostgreSQL"). These are driven through go-sqlmock instead -- no real
// database, network, agent dispatch, or process execution.
//
// Start() runs an infinite timer loop and the run*Aggregations chains issue
// 13+ queries each; those remain out of scope. Covered here:
// loadConfigFromDatabase (happy + error), runAggregation (4-col, 2-col
// fallback, error), runSiteLatencyAggregation (with suffix, no suffix, error).
//
// Distinct test/helper prefix `awCov` (aggregation-worker coverage) to avoid
// collisions with TestAggregationWorker_* in aggregation_worker_test.go.

import (
	"context"
	"errors"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// nowAwCov is a fixed timestamp for window_start/window_end scan columns.
func nowAwCov() time.Time { return time.Date(2026, 6, 26, 12, 0, 0, 0, time.UTC) }

// awCovWorker builds an AggregationWorker whose gateway resolves to a mocked
// *sql.DB and returns the mock for registering expectations.
func awCovWorker(t *testing.T) (*AggregationWorker, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
	}
	return &AggregationWorker{gateway: g, stopChan: make(chan struct{})}, mock
}

// ---------------------------------------------------------------------------
// loadConfigFromDatabase
// ---------------------------------------------------------------------------

func TestAwCovLoadConfig_Happy(t *testing.T) {
	t.Parallel()
	w, mock := awCovWorker(t)
	rows := sqlmock.NewRows([]string{"enabled", "i1", "i5", "ih"}).
		AddRow(true, 3, 10, 90)
	mock.ExpectQuery("FROM data_retention_aggregation_config").WillReturnRows(rows)

	enabled, intervals := w.loadConfigFromDatabase()
	if !enabled {
		t.Error("expected enabled=true")
	}
	if intervals != [3]int{3, 10, 90} {
		t.Errorf("expected {3,10,90}, got %v", intervals)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAwCovLoadConfig_ErrorReturnsDefaults(t *testing.T) {
	t.Parallel()
	w, mock := awCovWorker(t)
	mock.ExpectQuery("FROM data_retention_aggregation_config").
		WillReturnError(errors.New("no active config"))

	enabled, intervals := w.loadConfigFromDatabase()
	if enabled {
		t.Error("expected disabled on error")
	}
	if intervals != [3]int{2, 5, 60} {
		t.Errorf("expected default {2,5,60}, got %v", intervals)
	}
}

// ---------------------------------------------------------------------------
// runAggregation
// ---------------------------------------------------------------------------

func TestAwCovRunAggregation_FourColumnSuccess(t *testing.T) {
	t.Parallel()
	w, mock := awCovWorker(t)
	db := w.gateway.dbManager.GetDB()
	rows := sqlmock.NewRows([]string{"rows", "window_start", "window_end", "exec_ms"}).
		AddRow(int64(15), nowAwCov(), nowAwCov(), 1.5)
	mock.ExpectQuery("SELECT \\* FROM aggregate_wireguard_to_1min\\(\\)").
		WillReturnRows(rows)

	got := w.runAggregation(context.Background(), db, "WireGuard", "aggregate_wireguard_to_1min()")
	if got != 15 {
		t.Errorf("expected 15 rows, got %d", got)
	}
}

func TestAwCovRunAggregation_TwoColumnFallback(t *testing.T) {
	t.Parallel()
	w, mock := awCovWorker(t)
	db := w.gateway.dbManager.GetDB()
	// First attempt (4-col scan) fails because only 2 columns are returned;
	// the code retries with a fresh query expecting 2 columns.
	mock.ExpectQuery("SELECT \\* FROM aggregate_fragmentation_to_1min\\(\\)").
		WillReturnRows(sqlmock.NewRows([]string{"rows", "time_taken"}).AddRow(int64(9), "00:00:02"))
	mock.ExpectQuery("SELECT \\* FROM aggregate_fragmentation_to_1min\\(\\)").
		WillReturnRows(sqlmock.NewRows([]string{"rows", "time_taken"}).AddRow(int64(9), "00:00:02"))

	got := w.runAggregation(context.Background(), db, "Fragmentation", "aggregate_fragmentation_to_1min()")
	if got != 9 {
		t.Errorf("expected 9 rows from 2-col fallback, got %d", got)
	}
}

func TestAwCovRunAggregation_BothScansFailReturnsZero(t *testing.T) {
	t.Parallel()
	w, mock := awCovWorker(t)
	db := w.gateway.dbManager.GetDB()
	mock.ExpectQuery("SELECT \\* FROM aggregate_system_to_1min\\(\\)").
		WillReturnError(errors.New("relation does not exist"))
	mock.ExpectQuery("SELECT \\* FROM aggregate_system_to_1min\\(\\)").
		WillReturnError(errors.New("relation does not exist"))

	got := w.runAggregation(context.Background(), db, "System", "aggregate_system_to_1min()")
	if got != 0 {
		t.Errorf("expected 0 on failure, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// runSiteLatencyAggregation
// ---------------------------------------------------------------------------

func TestAwCovRunSiteLatency_WithSuffix(t *testing.T) {
	t.Parallel()
	w, mock := awCovWorker(t)
	db := w.gateway.dbManager.GetDB()
	// name "Site Latency" maps to table suffix "_1min" -> COUNT query follows.
	mock.ExpectExec("SELECT aggregate_site_latency_1min\\(\\)").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM site_gateway_latency_1min").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(123)))

	got := w.runSiteLatencyAggregation(context.Background(), db, "Site Latency", "aggregate_site_latency_1min()")
	if got != 123 {
		t.Errorf("expected count 123, got %d", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAwCovRunSiteLatency_NoSuffix(t *testing.T) {
	t.Parallel()
	w, mock := awCovWorker(t)
	db := w.gateway.dbManager.GetDB()
	// An unrecognised name leaves tableSuffix empty -> no COUNT query, returns 0.
	mock.ExpectExec("SELECT aggregate_site_latency_daily\\(\\)").
		WillReturnResult(sqlmock.NewResult(0, 0))

	got := w.runSiteLatencyAggregation(context.Background(), db, "Unknown Latency Name", "aggregate_site_latency_daily()")
	if got != 0 {
		t.Errorf("expected 0 when no table suffix, got %d", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAwCovRunSiteLatency_ExecErrorReturnsZero(t *testing.T) {
	t.Parallel()
	w, mock := awCovWorker(t)
	db := w.gateway.dbManager.GetDB()
	mock.ExpectExec("SELECT aggregate_site_latency_hourly\\(\\)").
		WillReturnError(errors.New("function missing"))

	got := w.runSiteLatencyAggregation(context.Background(), db, "Site Latency 5min→hourly", "aggregate_site_latency_hourly()")
	if got != 0 {
		t.Errorf("expected 0 on exec error, got %d", got)
	}
}
