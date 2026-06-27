package main

// Coverage tests for cleanup_worker.go.
//
// All DB access is driven through go-sqlmock (no real database, network,
// agent dispatch, or process execution). The worker's Start() method runs an
// infinite ticker loop and is intentionally NOT exercised here; instead the
// individual DB-backed helpers and the pure constructor/Stop are tested
// directly by constructing the worker as a struct literal.
//
// Distinct test/helper prefix `cwCov` (cleanup-worker coverage) to avoid
// collisions with existing helpers (newSQLMockDBManager, ipCov*, etc.).

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// errNoRowsCw returns the canonical sql.ErrNoRows so the worker's no-rows
// branches (which return defaults / zero time) are exercised.
func errNoRowsCw() error { return sql.ErrNoRows }

// cwCovRepo builds the CleanupWorkerSQL repo over the worker's mocked DB so
// callCleanupFunction can be invoked directly.
func cwCovRepo(w *CleanupWorker) *repository.CleanupWorkerSQL {
	return repository.NewCleanupWorkerSQL(w.gateway.dbManager.GetDB())
}

// cwCovWorker builds a CleanupWorker whose gateway dbManager/connectionPool
// resolve to the same mocked *sql.DB and returns the mock for expectations.
func cwCovWorker(t *testing.T) (*CleanupWorker, sqlmock.Sqlmock) {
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
	return &CleanupWorker{gateway: g, stopChan: make(chan struct{})}, mock
}

// ---------------------------------------------------------------------------
// NewCleanupWorker / Stop
// ---------------------------------------------------------------------------

func TestCwCovNewCleanupWorker(t *testing.T) {
	t.Parallel()
	w := NewCleanupWorker(nil)
	if w == nil {
		t.Fatal("constructor returned nil")
	}
	if w.stopChan == nil {
		t.Error("stopChan should be initialised")
	}
	if w.gateway != nil {
		t.Error("gateway should be the (nil) value passed in")
	}
}

func TestCwCovStop(t *testing.T) {
	t.Parallel()
	w := NewCleanupWorker(nil)
	w.Stop()
	select {
	case <-w.stopChan:
		// closed as expected
	case <-time.After(time.Second):
		t.Error("Stop() did not close stopChan")
	}
}

// ---------------------------------------------------------------------------
// loadConfigFromDatabase
// ---------------------------------------------------------------------------

func TestCwCovLoadConfig_Happy(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	rows := sqlmock.NewRows([]string{"cleanup_enabled", "cleanup_interval_hours"}).
		AddRow(true, 12)
	mock.ExpectQuery("FROM data_retention_config").WillReturnRows(rows)

	enabled, interval := w.loadConfigFromDatabase()
	if !enabled {
		t.Error("expected enabled=true")
	}
	if interval != 12 {
		t.Errorf("expected interval 12, got %d", interval)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestCwCovLoadConfig_NoRowsReturnsDefault(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	mock.ExpectQuery("FROM data_retention_config").WillReturnError(errNoRowsCw())

	enabled, interval := w.loadConfigFromDatabase()
	if enabled {
		t.Error("expected disabled default on no rows")
	}
	if interval != 6 {
		t.Errorf("expected default interval 6, got %d", interval)
	}
}

func TestCwCovLoadConfig_QueryErrorReturnsDefault(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	mock.ExpectQuery("FROM data_retention_config").
		WillReturnError(errors.New("connection reset"))

	enabled, interval := w.loadConfigFromDatabase()
	if enabled {
		t.Error("expected disabled on query error")
	}
	if interval != 6 {
		t.Errorf("expected default interval 6 on error, got %d", interval)
	}
}

// ---------------------------------------------------------------------------
// getLastCleanupJobTime
// ---------------------------------------------------------------------------

func TestCwCovGetLastCleanupJobTime_Happy(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	want := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"start_time"}).AddRow(want)
	mock.ExpectQuery("FROM data_retention_job_log").WillReturnRows(rows)

	got := w.getLastCleanupJobTime()
	if !got.Equal(want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestCwCovGetLastCleanupJobTime_NoRowsZero(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	mock.ExpectQuery("FROM data_retention_job_log").WillReturnError(errNoRowsCw())

	got := w.getLastCleanupJobTime()
	if !got.IsZero() {
		t.Errorf("expected zero time on no rows, got %v", got)
	}
}

func TestCwCovGetLastCleanupJobTime_ErrorZero(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	mock.ExpectQuery("FROM data_retention_job_log").
		WillReturnError(errors.New("boom"))

	got := w.getLastCleanupJobTime()
	if !got.IsZero() {
		t.Errorf("expected zero time on error, got %v", got)
	}
}

// ---------------------------------------------------------------------------
// isDryRunEnabled
// ---------------------------------------------------------------------------

func TestCwCovIsDryRunEnabled_True(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	rows := sqlmock.NewRows([]string{"dry_run"}).AddRow(true)
	mock.ExpectQuery("FROM data_retention_config").WillReturnRows(rows)

	if !w.isDryRunEnabled() {
		t.Error("expected dry-run true")
	}
}

func TestCwCovIsDryRunEnabled_ErrorFalse(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	mock.ExpectQuery("FROM data_retention_config").
		WillReturnError(errors.New("no config"))

	if w.isDryRunEnabled() {
		t.Error("expected dry-run false on error")
	}
}

// ---------------------------------------------------------------------------
// callCleanupFunction
// ---------------------------------------------------------------------------

func TestCwCovCallCleanupFunction_TableReturn(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	repo := cwCovRepo(w)
	// cleanup_peer_traffic_raw is in the tableFunctions allowlist -> 2-col scan.
	rows := sqlmock.NewRows([]string{"rows_deleted", "time_taken"}).
		AddRow(42, "00:00:01")
	mock.ExpectQuery("SELECT \\* FROM cleanup_peer_traffic_raw\\(\\)").
		WillReturnRows(rows)

	got := w.callCleanupFunction(context.Background(), repo, "cleanup_peer_traffic_raw")
	if got != 42 {
		t.Errorf("expected 42 rows deleted, got %d", got)
	}
}

func TestCwCovCallCleanupFunction_IntegerReturn(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	repo := cwCovRepo(w)
	// cleanup_expired_audit_events is NOT in tableFunctions -> single int scan.
	rows := sqlmock.NewRows([]string{"rows_deleted"}).AddRow(7)
	mock.ExpectQuery("SELECT \\* FROM cleanup_expired_audit_events\\(\\)").
		WillReturnRows(rows)

	got := w.callCleanupFunction(context.Background(), repo, "cleanup_expired_audit_events")
	if got != 7 {
		t.Errorf("expected 7 rows deleted, got %d", got)
	}
}

func TestCwCovCallCleanupFunction_ErrorReturnsZero(t *testing.T) {
	t.Parallel()
	w, mock := cwCovWorker(t)
	repo := cwCovRepo(w)
	mock.ExpectQuery("SELECT \\* FROM cleanup_agent_logs\\(\\)").
		WillReturnError(errors.New("function does not exist"))

	got := w.callCleanupFunction(context.Background(), repo, "cleanup_agent_logs")
	if got != 0 {
		t.Errorf("expected 0 on error, got %d", got)
	}
}
