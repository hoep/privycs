package main

// Coverage tests for database_operations.go DatabaseManager facade.
//
// These exercise the pure guard paths (nil pool / nil repository) and the
// sqlmock-able query/insert delegations. The DatabaseManager is built as a
// struct literal so we never run the real NewDatabaseManager constructor
// (which pings a live DB and creates tables). All DB access is sqlmock; no
// real network, exec, or goroutines are involved.

import (
	"database/sql"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// dbopsCovMockPool returns a ConnectionPoolManager backed by a sqlmock *sql.DB.
func dbopsCovMockPool(t *testing.T) (*ConnectionPoolManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &ConnectionPoolManager{currentDB: db}, mock
}

// dbopsCovValidMetric returns a server metric that passes Validate().
func dbopsCovValidMetric() *repository.ServerMetric {
	return &repository.ServerMetric{
		Timestamp:          time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		ServerID:           "srv-1",
		Hostname:           "host-1",
		AgentID:            "agent-1",
		CPUUsagePercent:    12.5,
		MemoryUsagePercent: 30.0,
		DiskUsagePercent:   40.0,
		CollectionSource:   "gateway",
		DataQualityScore:   1.0,
	}
}

// --- NewDatabaseManager guard paths --------------------------------------

func TestDBOpsCovNewDatabaseManagerNilPool(t *testing.T) {
	dm, err := NewDatabaseManager(nil)
	if err == nil {
		t.Fatalf("expected error for nil connection pool")
	}
	if dm != nil {
		t.Fatalf("expected nil DatabaseManager, got %v", dm)
	}
}

func TestDBOpsCovNewDatabaseManagerNilDB(t *testing.T) {
	// Pool present but its currentDB is nil -> GetDB() returns nil.
	dm, err := NewDatabaseManager(&ConnectionPoolManager{currentDB: nil})
	if err == nil {
		t.Fatalf("expected error when pool has no DB")
	}
	if dm != nil {
		t.Fatalf("expected nil DatabaseManager, got %v", dm)
	}
}

// --- GetDB / HealthCheck / Close -----------------------------------------

func TestDBOpsCovGetDBNilPool(t *testing.T) {
	dm := &DatabaseManager{connectionPool: nil}
	if got := dm.GetDB(); got != nil {
		t.Fatalf("expected nil DB for nil pool, got %v", got)
	}
}

func TestDBOpsCovGetDBPresent(t *testing.T) {
	pool, _ := dbopsCovMockPool(t)
	dm := &DatabaseManager{connectionPool: pool}
	if got := dm.GetDB(); got == nil {
		t.Fatalf("expected non-nil DB from pool")
	}
}

func TestDBOpsCovHealthCheckNilPool(t *testing.T) {
	dm := &DatabaseManager{connectionPool: nil}
	if dm.HealthCheck() {
		t.Fatalf("expected HealthCheck false for nil pool")
	}
}

func TestDBOpsCovHealthCheckNilDB(t *testing.T) {
	dm := &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if dm.HealthCheck() {
		t.Fatalf("expected HealthCheck false for nil DB")
	}
}

func TestDBOpsCovHealthCheckPingOK(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectPing()
	dm := &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}
	if !dm.HealthCheck() {
		t.Fatalf("expected HealthCheck true when ping succeeds")
	}
}

func TestDBOpsCovCloseNilPool(t *testing.T) {
	dm := &DatabaseManager{connectionPool: nil}
	if err := dm.Close(); err != nil {
		t.Fatalf("expected nil error closing nil pool, got %v", err)
	}
}

// --- WriteServerMetrics ---------------------------------------------------

func TestDBOpsCovWriteServerMetricsNilRepo(t *testing.T) {
	dm := &DatabaseManager{serverMetricsRepository: nil}
	err := dm.WriteServerMetrics([]*repository.ServerMetric{dbopsCovValidMetric()})
	if err == nil {
		t.Fatalf("expected error when repository not initialized")
	}
}

func TestDBOpsCovWriteServerMetricsEmpty(t *testing.T) {
	pool, _ := dbopsCovMockPool(t)
	repo := repository.NewServerMetricsRepository(func() *sql.DB { return pool.GetDB() })
	dm := &DatabaseManager{serverMetricsRepository: repo}
	if err := dm.WriteServerMetrics(nil); err != nil {
		t.Fatalf("expected nil error for empty slice, got %v", err)
	}
}

func TestDBOpsCovWriteServerMetricsSingleInsert(t *testing.T) {
	pool, mock := dbopsCovMockPool(t)
	repo := repository.NewServerMetricsRepository(func() *sql.DB { return pool.GetDB() })
	dm := &DatabaseManager{serverMetricsRepository: repo}

	mock.ExpectExec(`INSERT INTO server_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := dm.WriteServerMetrics([]*repository.ServerMetric{dbopsCovValidMetric()}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDBOpsCovWriteServerMetricsBatchInsert(t *testing.T) {
	pool, mock := dbopsCovMockPool(t)
	repo := repository.NewServerMetricsRepository(func() *sql.DB { return pool.GetDB() })
	dm := &DatabaseManager{serverMetricsRepository: repo}

	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO server_metrics_timeseries`)
	mock.ExpectExec(`INSERT INTO server_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO server_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	metrics := []*repository.ServerMetric{dbopsCovValidMetric(), dbopsCovValidMetric()}
	if err := dm.WriteServerMetrics(metrics); err != nil {
		t.Fatalf("unexpected batch error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDBOpsCovWriteServerMetricsValidationError(t *testing.T) {
	pool, _ := dbopsCovMockPool(t)
	repo := repository.NewServerMetricsRepository(func() *sql.DB { return pool.GetDB() })
	dm := &DatabaseManager{serverMetricsRepository: repo}

	bad := dbopsCovValidMetric()
	bad.ServerID = "" // triggers validation failure inside Insert
	err := dm.WriteServerMetrics([]*repository.ServerMetric{bad})
	if err == nil {
		t.Fatalf("expected validation error for empty server_id")
	}
}

// --- nil-repository guards for read helpers -------------------------------

func TestDBOpsCovServerMetricsHistoryNilRepo(t *testing.T) {
	dm := &DatabaseManager{serverMetricsRepository: nil}
	cpu, mem, err := dm.GetServerMetricsHistory("srv-1", time.Hour)
	if err == nil {
		t.Fatalf("expected error for nil repository")
	}
	if cpu != nil || mem != nil {
		t.Fatalf("expected nil slices on error")
	}
}

func TestDBOpsCovLatestServerMetricNilRepo(t *testing.T) {
	dm := &DatabaseManager{serverMetricsRepository: nil}
	m, err := dm.GetLatestServerMetric("srv-1")
	if err == nil || m != nil {
		t.Fatalf("expected error and nil metric for nil repository")
	}
}

func TestDBOpsCovServerMetricTimeSeriesNilRepo(t *testing.T) {
	dm := &DatabaseManager{serverMetricsRepository: nil}
	s, err := dm.GetServerMetricTimeSeries("srv-1", "cpu_usage_percent", time.Now(), time.Now())
	if err == nil || s != nil {
		t.Fatalf("expected error and nil series for nil repository")
	}
}

// --- GetVPNProviderPeerStats ---------------------------------------------

func TestDBOpsCovGetVPNProviderPeerStatsSuccess(t *testing.T) {
	pool, mock := dbopsCovMockPool(t)
	dm := &DatabaseManager{connectionPool: pool}

	rows := sqlmock.NewRows([]string{"connected_peers", "healthy_peers"}).
		AddRow(4, 4)
	mock.ExpectQuery(`overlay_provider_interfaces`).WillReturnRows(rows)

	stats, err := dm.GetVPNProviderPeerStats()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.Connected != 4 || stats.Healthy != 4 {
		t.Fatalf("expected 4/4, got %d/%d", stats.Connected, stats.Healthy)
	}
}

func TestDBOpsCovGetVPNProviderPeerStatsError(t *testing.T) {
	pool, mock := dbopsCovMockPool(t)
	dm := &DatabaseManager{connectionPool: pool}

	mock.ExpectQuery(`overlay_provider_interfaces`).
		WillReturnError(sql.ErrConnDone)

	stats, err := dm.GetVPNProviderPeerStats()
	if err == nil {
		t.Fatalf("expected error from failing query")
	}
	if stats != nil {
		t.Fatalf("expected nil stats on error, got %v", stats)
	}
}
