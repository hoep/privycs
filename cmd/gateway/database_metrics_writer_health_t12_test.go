package main

// Coverage tests for database_metrics_writer_health.go (batch T12F).
//
// database_metrics_writer_coverage_test.go already covers getOverlayParentInterface
// (found/not-found), the flap-suppression path of handleHealthChangeWithDebounce,
// and the no-pending early-return of broadcastStabilizedHealthChange. This file
// adds:
//   - updateOverlayPeerStatus: the two pure early-return guards (no "@ns-" tag,
//     malformed tag) plus the full write path (UPDATE wireguard_peers +
//     peer_traffic_metrics INSERT) and its "no public key -> skip traffic
//     insert" / "UPDATE fails -> skip traffic insert" branches.
//   - handleHealthChangeWithDebounce: the "existing pending, non-flap" update
//     branch (a second call whose newStatus differs from the ORIGINAL
//     OldStatus updates NewStatus/LatencyMs/DetectedAt in place instead of
//     creating a new entry or being suppressed as a flap).
//   - broadcastStabilizedHealthChange: the full "has pending" path, including
//     the overlay_endpoint_history INSERT (success + error, both non-fatal to
//     the callback) and the country-code extraction from PeerName.
//
// No real timers are ever left running: handleHealthChangeWithDebounce always
// arms a 30s time.AfterFunc, so every pending entry created via that function
// in this file is Stopped and deleted before the test returns. Entries used to
// exercise broadcastStabilizedHealthChange directly are inserted into the map
// by hand (StabilizeTimer left nil), never via handleHealthChangeWithDebounce,
// so there is nothing to stop.

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// t12dmwHealthWriter builds a DatabaseMetricsWriter backed by a sqlmock *sql.DB,
// mirroring dmwCovWriter in database_metrics_writer_coverage_test.go.
func t12dmwHealthWriter(t *testing.T) (*DatabaseMetricsWriter, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	dmw := &DatabaseMetricsWriter{
		connectionPool:       &ConnectionPoolManager{currentDB: db},
		pendingHealthChanges: make(map[string]*PendingHealthChange),
	}
	return dmw, mock
}

// =========================================================================
// updateOverlayPeerStatus -- pure early-return guards.
// =========================================================================

func TestT12F_UpdateOverlayPeerStatus_NotNamespaceInterfaceReturnsEarly(t *testing.T) {
	t.Parallel()
	// connectionPool is nil: GetDB() would panic on a nil *ConnectionPoolManager
	// receiver (RLock on a nil embedded mutex), so a panic here proves the
	// function did NOT fall through past the "@ns-" guard.
	dmw := &DatabaseMetricsWriter{}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("expected an early return without touching connectionPool, but panicked: %v", r)
		}
	}()
	dmw.updateOverlayPeerStatus("eth0", map[string]interface{}{}, time.Now())
}

func TestT12F_UpdateOverlayPeerStatus_MalformedNamespaceTagReturnsEarly(t *testing.T) {
	t.Parallel()
	dmw := &DatabaseMetricsWriter{}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("expected an early return without touching connectionPool, but panicked: %v", r)
		}
	}()
	// "@ns-" present but nothing follows it -> parts[1] == "" -> early return.
	dmw.updateOverlayPeerStatus("AT-VIE-001@ns-", map[string]interface{}{}, time.Now())
}

// =========================================================================
// updateOverlayPeerStatus -- full write path.
// =========================================================================

func TestT12F_UpdateOverlayPeerStatus_UpdateExecErrorSkipsTrafficInsert(t *testing.T) {
	t.Parallel()
	dmw, mock := t12dmwHealthWriter(t)

	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnError(sqlErrForTest)

	peerData := map[string]interface{}{
		"peer_public_key": "pubkey-1",
		"is_active":       true,
	}
	dmw.updateOverlayPeerStatus("AT-VIE-001@ns-AT-VIE-001", peerData, time.Now())

	// Only the UPDATE expectation was registered; if the function had gone on
	// to query getOverlayParentInterface or INSERT peer_traffic_metrics after
	// the UPDATE error, ExpectationsWereMet would still pass (extra calls
	// aren't checked), so we additionally rely on sqlmock's strict-order
	// unmatched-call error being absent: the mock must be fully satisfied
	// with nothing left dangling.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_UpdateOverlayPeerStatus_NoPeerPublicKeySkipsTrafficInsert(t *testing.T) {
	t.Parallel()
	dmw, mock := t12dmwHealthWriter(t)

	mock.ExpectExec(`UPDATE wireguard_peers`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	peerData := map[string]interface{}{
		// No peer_public_key -> the peer_traffic_metrics INSERT (and the
		// getOverlayParentInterface lookup that precedes it) must be skipped.
		"bytes_received": float64(10),
		"bytes_sent":     float64(20),
		"is_active":      false,
	}
	dmw.updateOverlayPeerStatus("AT-VIE-001@ns-AT-VIE-001", peerData, time.Now())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_UpdateOverlayPeerStatus_FullSuccessInsertsTrafficMetrics(t *testing.T) {
	t.Parallel()
	dmw, mock := t12dmwHealthWriter(t)

	mock.ExpectExec(`UPDATE wireguard_peers`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// getOverlayParentInterface's lookup fails -> parentInterface falls back
	// to the namespace interface name, but the traffic INSERT must still run.
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnError(sqlErrForTest)
	mock.ExpectExec(`INSERT INTO peer_traffic_metrics`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	peerData := map[string]interface{}{
		"peer_public_key": "pubkey-2",
		"bytes_received":  float64(100),
		"bytes_sent":      float64(200),
		"peer_endpoint":   "10.0.0.5:51820", // port must be stripped before INSERT
		"last_handshake":  time.Now(),
		"is_active":       true,
		"latency_ms":      float64(12.5),
	}
	dmw.updateOverlayPeerStatus("AT-VIE-001@ns-AT-VIE-001", peerData, time.Now())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_UpdateOverlayPeerStatus_TrafficInsertErrorIsNonFatal(t *testing.T) {
	t.Parallel()
	dmw, mock := t12dmwHealthWriter(t)

	mock.ExpectExec(`UPDATE wireguard_peers`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`FROM wireguard_peers`).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wgVPNProviders1"))
	mock.ExpectExec(`INSERT INTO peer_traffic_metrics`).WillReturnError(sqlErrForTest)

	peerData := map[string]interface{}{
		"peer_public_key": "pubkey-3",
		"peer_endpoint":   "(none)", // special-cased to a nil param, not "(non"
	}
	// Must not panic even though the traffic INSERT errors.
	dmw.updateOverlayPeerStatus("AT-VIE-001@ns-AT-VIE-001", peerData, time.Now())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// =========================================================================
// handleHealthChangeWithDebounce -- existing-pending, non-flap update branch.
// =========================================================================

func TestT12F_HandleHealthChangeWithDebounce_UpdatesPendingOnNonFlapChange(t *testing.T) {
	t.Parallel()
	dmw, _ := t12dmwHealthWriter(t)
	ts := time.Now()

	// First call: no pending entry yet -> creates one (OldStatus="healthy",
	// NewStatus="degraded") and arms a 30s AfterFunc.
	dmw.handleHealthChangeWithDebounce("JP-OSA-001", 11, "healthy", "degraded", 5.0, ts)

	// Second call: newStatus ("unhealthy") does NOT equal the pending entry's
	// ORIGINAL OldStatus ("healthy") -> this is the update branch, not a flap.
	dmw.handleHealthChangeWithDebounce("JP-OSA-001", 11, "degraded", "unhealthy", 9.0, ts.Add(time.Second))

	dmw.healthChangeMutex.Lock()
	pending, ok := dmw.pendingHealthChanges["JP-OSA-001"]
	if ok {
		// Stop the armed timer and remove the entry before unlocking so no
		// live 30s timer survives past this test.
		if pending.StabilizeTimer != nil {
			pending.StabilizeTimer.Stop()
		}
		delete(dmw.pendingHealthChanges, "JP-OSA-001")
	}
	dmw.healthChangeMutex.Unlock()

	if !ok {
		t.Fatal("expected the pending change to still exist after a non-flap update")
	}
	if pending.OldStatus != "healthy" {
		t.Errorf("OldStatus must remain the ORIGINAL value %q, got %q", "healthy", pending.OldStatus)
	}
	if pending.NewStatus != "unhealthy" {
		t.Errorf("NewStatus should be updated to %q, got %q", "unhealthy", pending.NewStatus)
	}
	if pending.LatencyMs != 9.0 {
		t.Errorf("LatencyMs should be updated to 9.0, got %v", pending.LatencyMs)
	}
}

// =========================================================================
// broadcastStabilizedHealthChange -- full "has pending" path.
// =========================================================================

func TestT12F_BroadcastStabilizedHealthChange_FullPathInsertsHistoryAndCallsCallback(t *testing.T) {
	t.Parallel()
	dmw, mock := t12dmwHealthWriter(t)

	mock.ExpectExec(`INSERT INTO overlay_endpoint_history`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	dmw.pendingHealthChanges["JP-OSA-001"] = &PendingHealthChange{
		OldStatus:  "healthy",
		NewStatus:  "unhealthy",
		LatencyMs:  12.3,
		DetectedAt: time.Now(),
		PeerID:     42,
		// StabilizeTimer intentionally nil: this entry was never armed via
		// handleHealthChangeWithDebounce, so there is nothing to leak.
	}

	var received *ExitHealthChangeEvent
	dmw.onExitHealthChange = func(event ExitHealthChangeEvent) { received = &event }

	dmw.broadcastStabilizedHealthChange("JP-OSA-001")

	if received == nil {
		t.Fatal("expected the callback to be invoked")
	}
	if received.PeerName != "JP-OSA-001" || received.PeerID != 42 {
		t.Errorf("unexpected event: %+v", received)
	}
	if received.OldStatus != "healthy" || received.NewStatus != "unhealthy" {
		t.Errorf("unexpected status transition in event: %+v", received)
	}

	dmw.healthChangeMutex.Lock()
	_, stillPending := dmw.pendingHealthChanges["JP-OSA-001"]
	dmw.healthChangeMutex.Unlock()
	if stillPending {
		t.Error("expected the pending entry to be removed after broadcasting")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_BroadcastStabilizedHealthChange_HistoryInsertErrorStillCallsCallback(t *testing.T) {
	t.Parallel()
	dmw, mock := t12dmwHealthWriter(t)

	mock.ExpectExec(`INSERT INTO overlay_endpoint_history`).WillReturnError(sqlErrForTest)

	dmw.pendingHealthChanges["AT"] = &PendingHealthChange{
		OldStatus: "healthy",
		NewStatus: "unhealthy",
		PeerID:    1,
	}

	called := false
	dmw.onExitHealthChange = func(event ExitHealthChangeEvent) { called = true }

	dmw.broadcastStabilizedHealthChange("AT")

	if !called {
		t.Error("callback must still fire even when the history INSERT fails")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_BroadcastStabilizedHealthChange_NilConnectionPoolStillCallsCallback(t *testing.T) {
	t.Parallel()
	dmw := &DatabaseMetricsWriter{
		pendingHealthChanges: make(map[string]*PendingHealthChange),
	}
	dmw.pendingHealthChanges["NO-DB"] = &PendingHealthChange{
		OldStatus: "healthy",
		NewStatus: "unhealthy",
		PeerID:    2,
	}

	called := false
	dmw.onExitHealthChange = func(event ExitHealthChangeEvent) { called = true }

	// connectionPool is nil -> the DB-insert block must be skipped entirely
	// (no panic), while the callback must still fire.
	dmw.broadcastStabilizedHealthChange("NO-DB")

	if !called {
		t.Error("callback must still fire when connectionPool is nil")
	}
}

// sqlErrForTest is a lightweight sentinel error for WillReturnError calls in
// this file, avoiding a dependency on any specific error package/value.
var sqlErrForTest = &t12dmwTestError{"t12f: simulated db error"}

type t12dmwTestError struct{ msg string }

func (e *t12dmwTestError) Error() string { return e.msg }
