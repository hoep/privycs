package main

// Coverage tests for cmd/gateway/storage_snapshot_worker.go driven purely
// through go-sqlmock -- no real PostgreSQL, no goroutine/timer loops, no agent
// dispatch. The Start()/monitorConfiguration() methods run infinite timer loops
// and are intentionally left out of scope; everything else is covered here:
//   - NewStorageSnapshotWorker (constructor wiring + default interval)
//   - getInterval / setInterval (thread-safe accessors)
//   - Stop (closes stopChan)
//   - loadIntervalFromDatabase (happy + error-keeps-default)
//   - checkAndRecordInitialSnapshot (config error, recent snapshot, query
//     error, and the no-rows path that records an initial snapshot)
//   - recordSnapshot (error path is swallowed, exercised indirectly + directly)
//
// All top-level identifiers use the collision-free "UcStorSnap" prefix.

import (
	"context"
	"errors"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ucStorSnapColumns are the columns GetActive scans for the snapshot config.
var ucStorSnapColumns = []string{
	"id", "interval_minutes", "enabled", "created_at", "updated_at", "updated_by", "change_reason",
}

// ucStorSnapConfigRow builds a snapshot-config row with the given interval.
func ucStorSnapConfigRow(intervalMinutes int) *sqlmock.Rows {
	return sqlmock.NewRows(ucStorSnapColumns).
		AddRow(int64(1), intervalMinutes, true, time.Now(), time.Now(), "admin", "")
}

// ucStorSnapWorker constructs a StorageSnapshotWorker whose gateway resolves to
// a mocked *sql.DB, returning the mock so tests can register expectations. The
// constructor itself (NewStorageSnapshotWorker) is exercised here.
func ucStorSnapWorker(t *testing.T) (*StorageSnapshotWorker, sqlmock.Sqlmock) {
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
	return NewStorageSnapshotWorker(g, 5*time.Minute), mock
}

// ---------------------------------------------------------------------------
// Constructor + accessors
// ---------------------------------------------------------------------------

func TestUcStorSnapNewWorkerDefaults(t *testing.T) {
	w, _ := ucStorSnapWorker(t)
	if w == nil {
		t.Fatal("expected non-nil worker")
	}
	// The initial interval param is ignored; default fallback is 60 minutes.
	if got := w.getInterval(); got != 60*time.Minute {
		t.Errorf("expected default 60m interval, got %v", got)
	}
	if w.stopChan == nil {
		t.Error("stopChan must be initialized")
	}
	if w.reconfigChan == nil {
		t.Error("reconfigChan must be initialized")
	}
	if cap(w.reconfigChan) != 1 {
		t.Errorf("expected reconfigChan buffer 1, got %d", cap(w.reconfigChan))
	}
	if w.snapshotConfigRepo == nil {
		t.Error("snapshotConfigRepo must be wired")
	}
}

func TestUcStorSnapGetSetInterval(t *testing.T) {
	w, _ := ucStorSnapWorker(t)
	w.setInterval(17 * time.Minute)
	if got := w.getInterval(); got != 17*time.Minute {
		t.Errorf("expected 17m after setInterval, got %v", got)
	}
}

func TestUcStorSnapStopClosesChannel(t *testing.T) {
	w, _ := ucStorSnapWorker(t)
	w.Stop()
	select {
	case <-w.stopChan:
		// closed channel yields immediately -- expected
	default:
		t.Error("expected stopChan to be closed after Stop()")
	}
}

// ---------------------------------------------------------------------------
// loadIntervalFromDatabase
// ---------------------------------------------------------------------------

func TestUcStorSnapLoadIntervalSuccess(t *testing.T) {
	w, mock := ucStorSnapWorker(t)
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(ucStorSnapConfigRow(15))

	w.loadIntervalFromDatabase()

	if got := w.getInterval(); got != 15*time.Minute {
		t.Errorf("expected 15m loaded from DB, got %v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestUcStorSnapLoadIntervalErrorKeepsDefault(t *testing.T) {
	w, mock := ucStorSnapWorker(t)
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnError(errors.New("no active config"))

	w.loadIntervalFromDatabase()

	// On error the worker keeps its current (default 60m) interval.
	if got := w.getInterval(); got != 60*time.Minute {
		t.Errorf("expected default 60m to be retained on error, got %v", got)
	}
}

// ---------------------------------------------------------------------------
// checkAndRecordInitialSnapshot
// ---------------------------------------------------------------------------

func TestUcStorSnapCheckInitialConfigError(t *testing.T) {
	w, mock := ucStorSnapWorker(t)
	// Config lookup fails -> returns the worker's current interval, no snapshot.
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnError(errors.New("boom"))

	got := w.checkAndRecordInitialSnapshot()
	if got != w.getInterval() {
		t.Errorf("expected fallback to current interval %v, got %v", w.getInterval(), got)
	}
}

func TestUcStorSnapCheckInitialRecentSnapshot(t *testing.T) {
	w, mock := ucStorSnapWorker(t)
	// Config interval = 60 minutes.
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(ucStorSnapConfigRow(60))
	// Last snapshot was 1 minute ago -> below interval -> schedule remainder.
	mock.ExpectQuery("FROM data_retention_storage_history").
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}).
			AddRow(time.Now().Add(-1 * time.Minute)))

	got := w.checkAndRecordInitialSnapshot()
	if got <= 0 || got > 60*time.Minute {
		t.Errorf("expected 0 < next <= 60m, got %v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestUcStorSnapCheckInitialQueryError(t *testing.T) {
	w, mock := ucStorSnapWorker(t)
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(ucStorSnapConfigRow(45))
	// A non "no rows" error -> falls back to the config interval (45m).
	mock.ExpectQuery("FROM data_retention_storage_history").
		WillReturnError(errors.New("connection reset"))

	got := w.checkAndRecordInitialSnapshot()
	if got != 45*time.Minute {
		t.Errorf("expected config interval 45m on query error, got %v", got)
	}
}

func TestUcStorSnapCheckInitialNoRowsRecords(t *testing.T) {
	w, mock := ucStorSnapWorker(t)
	// Non-strict ordering: recordSnapshot fires extra queries whose exact
	// shape/order we do not assert; they simply fail and are swallowed.
	mock.MatchExpectationsInOrder(false)
	mock.ExpectQuery("FROM data_retention_snapshot_config").
		WillReturnRows(ucStorSnapConfigRow(30))
	// No previous snapshot -> records an initial snapshot, returns full interval.
	mock.ExpectQuery("FROM data_retention_storage_history").
		WillReturnError(errors.New("sql: no rows in result set"))

	got := w.checkAndRecordInitialSnapshot()
	if got != 30*time.Minute {
		t.Errorf("expected full config interval 30m after initial record, got %v", got)
	}
}

// ---------------------------------------------------------------------------
// recordSnapshot (error path swallowed -- must not panic)
// ---------------------------------------------------------------------------

func TestUcStorSnapRecordSnapshotErrorSwallowed(t *testing.T) {
	w, mock := ucStorSnapWorker(t)
	// No matching expectations -> the use case's queries error out; recordSnapshot
	// logs the failure and returns without panicking.
	mock.MatchExpectationsInOrder(false)

	// Should not panic even though every underlying query fails.
	w.recordSnapshot()
	_ = context.Background()
}
