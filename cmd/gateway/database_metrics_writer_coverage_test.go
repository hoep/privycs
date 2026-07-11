package main

// Coverage tests for database_metrics_writer.go DB-write methods (WS5 grind).
//
// The existing database_metrics_writer_test.go covers the pure helpers
// (calculateRates, map lookups, setters, parseFragStats). This file adds the
// sqlmock-driven write paths: StoreAgentLog, WriteHealthStatus,
// WriteNetworkMetrics, WriteSystemMetrics, writeFlatVPNMetric, WriteVPNMetrics
// (early-return branches), StorePeerTrafficMetrics, getOverlayParentInterface,
// and the health-change debounce flap-suppression logic.
//
// All names are prefixed dmwCov / TestDMWCov to stay unique. No real DB,
// network, exec, or long-running timers are used. The single AfterFunc that
// handleHealthChangeWithDebounce would arm is deliberately cancelled within the
// same test (the revert/flap path) so nothing fires after the test returns.

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// dmwCovWriter builds a DatabaseMetricsWriter backed by a sqlmock *sql.DB.
// The constructor is bypassed (it would run load* queries); we build the struct
// directly with the maps initialised, mirroring NewDatabaseMetricsWriter.
func dmwCovWriter(t *testing.T) (*DatabaseMetricsWriter, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	dmw := &DatabaseMetricsWriter{
		connectionPool:         &ConnectionPoolManager{currentDB: db},
		previousMetrics:        make(map[string]*WireGuardMetricSnapshot),
		pendingHealthChanges:   make(map[string]*PendingHealthChange),
		overlayInterfaceNames:  make(map[string]bool),
		overlayProviderPubKeys: make(map[string]bool),
	}
	return dmw, mock
}

// =========================================================================
// StoreAgentLog
// =========================================================================

func TestDMWCovStoreAgentLogSuccess(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectExec(`INSERT INTO agent_logs`).
		WithArgs("agent-1", "info", "hello").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := dmw.StoreAgentLog("agent-1", "info", "hello"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDMWCovStoreAgentLogError(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectExec(`INSERT INTO agent_logs`).
		WillReturnError(context.DeadlineExceeded)

	if err := dmw.StoreAgentLog("agent-1", "error", "boom"); err == nil {
		t.Error("expected error to propagate")
	}
}

// =========================================================================
// WriteHealthStatus
// =========================================================================

// Empty metrics slice -> nil, no DB call.
func TestDMWCovWriteHealthStatusEmpty(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	if err := dmw.WriteHealthStatus("agent-1", nil); err != nil {
		t.Errorf("expected nil for empty metrics, got %v", err)
	}
}

// A non-health metric_type is skipped (no INSERT).
func TestDMWCovWriteHealthStatusSkipsNonHealth(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "system"},
	}}
	if err := dmw.WriteHealthStatus("agent-1", metrics); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestDMWCovWriteHealthStatusInsert(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectBegin()
	mock.ExpectExec(`SET LOCAL synchronous_commit`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO agent_health_status`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type":       "health_status",
			"healthy_services":  float64(5),
			"total_services":    float64(6),
			"health_percentage": 83.3,
			"deployment_state":  "deployed",
			// Empty unhealthy_services -> unhealthyServicesArray stays nil,
			// avoiding the pq []string array path sqlmock cannot convert.
			"unhealthy_services": []interface{}{},
		},
	}}
	if err := dmw.WriteHealthStatus("agent-1", metrics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDMWCovWriteHealthStatusInsertError(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectExec(`INSERT INTO agent_health_status`).
		WillReturnError(context.DeadlineExceeded)

	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "health_status"},
	}}
	if err := dmw.WriteHealthStatus("agent-1", metrics); err == nil {
		t.Error("expected error to propagate")
	}
}

// =========================================================================
// WriteNetworkMetrics
// =========================================================================

func TestDMWCovWriteNetworkMetricsEmpty(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	if err := dmw.WriteNetworkMetrics("agent-1", nil); err != nil {
		t.Errorf("expected nil for empty, got %v", err)
	}
}

// Legacy flat "network" metric -> single INSERT.
func TestDMWCovWriteNetworkMetricsLegacyInsert(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectBegin()
	mock.ExpectExec(`SET LOCAL synchronous_commit`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO network_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type":      "network",
			"interface_name":   "eth0",
			"bytes_received":   float64(1000),
			"bytes_sent":       float64(2000),
			"interface_status": "up",
		},
	}}
	if err := dmw.WriteNetworkMetrics("agent-1", metrics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDMWCovWriteNetworkMetricsLegacyInsertError(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectExec(`INSERT INTO network_metrics_timeseries`).
		WillReturnError(context.DeadlineExceeded)

	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "network", "interface_name": "eth0"},
	}}
	if err := dmw.WriteNetworkMetrics("agent-1", metrics); err == nil {
		t.Error("expected error to propagate")
	}
}

// Non-network metric_type is skipped (no DB call, returns nil).
func TestDMWCovWriteNetworkMetricsSkipsUnknown(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "irrelevant"},
	}}
	if err := dmw.WriteNetworkMetrics("agent-1", metrics); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// =========================================================================
// WriteSystemMetrics -- includes the memory-percent clamp/recalc logic.
// =========================================================================

func TestDMWCovWriteSystemMetricsEmpty(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	if err := dmw.WriteSystemMetrics("agent-1", nil); err != nil {
		t.Errorf("expected nil for empty, got %v", err)
	}
}

// memory_usage > 100 is treated as bytes and recalculated from totals; the
// INSERT must still happen with the derived percent.
func TestDMWCovWriteSystemMetricsLegacyInsertWithMemoryRecalc(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectBegin()
	mock.ExpectExec(`SET LOCAL synchronous_commit`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO system_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type":  "system",
			"cpu_usage":    12.5,
			"memory_usage": float64(500), // > 100 -> recalc from totals
			"memory_total": float64(1000),
			"memory_used":  float64(250),
		},
	}}
	if err := dmw.WriteSystemMetrics("agent-1", metrics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDMWCovWriteSystemMetricsInsertError(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectExec(`INSERT INTO system_metrics_timeseries`).
		WillReturnError(context.DeadlineExceeded)

	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "system", "memory_usage": 50.0},
	}}
	if err := dmw.WriteSystemMetrics("agent-1", metrics); err == nil {
		t.Error("expected error to propagate")
	}
}

// =========================================================================
// WriteVPNMetrics -- early-return branches.
// =========================================================================

func TestDMWCovWriteVPNMetricsEmpty(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	if err := dmw.WriteVPNMetrics("agent-1", nil); err != nil {
		t.Errorf("expected nil for empty, got %v", err)
	}
}

// A metric_type that is none of vpn/vpn_comprehensive/agent_metrics/"" is
// skipped without any DB interaction.
func TestDMWCovWriteVPNMetricsSkipsUnknownType(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "network"},
	}}
	if err := dmw.WriteVPNMetrics("agent-1", metrics); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// agent_metrics with no "vpn" sub-object returns nil from
// writeAgentMetricsVPNData (the missing-vpn early return) and no DB call.
func TestDMWCovWriteVPNMetricsAgentMetricsNoVPN(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "agent_metrics"},
	}}
	if err := dmw.WriteVPNMetrics("agent-1", metrics); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// vpn_comprehensive with no "interfaces" array returns nil (early return).
func TestDMWCovWriteVPNMetricsComprehensiveNoInterfaces(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "vpn_comprehensive"},
	}}
	if err := dmw.WriteVPNMetrics("agent-1", metrics); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// Legacy flat structure (empty metric_type) routes to writeFlatVPNMetric,
// which issues a single INSERT.
func TestDMWCovWriteVPNMetricsLegacyFlatInsert(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectBegin()
	mock.ExpectExec(`SET LOCAL synchronous_commit`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO wireguard_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	metrics := []GatewayMessage{{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type":    "",
			"interface_name": "wg0",
			"total_rx":       float64(100),
			"total_tx":       float64(200),
		},
	}}
	if err := dmw.WriteVPNMetrics("agent-1", metrics); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// =========================================================================
// writeFlatVPNMetric (direct) -- happy + error.
// =========================================================================

func TestDMWCovWriteFlatVPNMetricInsertError(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectExec(`INSERT INTO wireguard_metrics_timeseries`).
		WillReturnError(context.DeadlineExceeded)

	metric := GatewayMessage{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"interface_name": "wg0"},
	}
	if err := dmw.writeFlatVPNMetric("agent-1", metric); err == nil {
		t.Error("expected error to propagate")
	}
}

// =========================================================================
// StorePeerTrafficMetrics -- peerStatusManager nil -> legacy direct UPDATE.
// =========================================================================

func TestDMWCovStorePeerTrafficMetricsLegacyPath(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	// First INSERT into peer_traffic_metrics.
	mock.ExpectExec(`INSERT INTO peer_traffic_metrics`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// peerStatusManager is nil AND interface is not overlay -> the function
	// takes the else branch (isOverlayProvider == false but psm nil) which is
	// the legacy direct UPDATE of wireguard_peers.
	mock.ExpectExec(`UPDATE wireguard_peers`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	now := time.Now()
	err := dmw.StorePeerTrafficMetrics(
		"agent-1", "wg0", "pubkey=", 100, 200, "10.0.0.5", &now, true, now,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// INSERT failure into peer_traffic_metrics is surfaced as an error.
func TestDMWCovStorePeerTrafficMetricsInsertError(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectExec(`INSERT INTO peer_traffic_metrics`).
		WillReturnError(context.DeadlineExceeded)

	now := time.Now()
	err := dmw.StorePeerTrafficMetrics(
		"agent-1", "wg0", "pubkey=", 1, 1, "", &now, false, now,
	)
	if err == nil {
		t.Error("expected error to propagate")
	}
}

// =========================================================================
// getOverlayParentInterface
// =========================================================================

func TestDMWCovGetOverlayParentInterfaceFound(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectQuery(`FROM wireguard_peers`).
		WithArgs("AT-VIE-001").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wgVPNProviders1"))

	got := dmw.getOverlayParentInterface("AT-VIE-001")
	if got != "wgVPNProviders1" {
		t.Errorf("expected wgVPNProviders1, got %q", got)
	}
}

// No row -> empty string (error swallowed).
func TestDMWCovGetOverlayParentInterfaceNotFound(t *testing.T) {
	t.Parallel()
	dmw, mock := dmwCovWriter(t)
	mock.ExpectQuery(`FROM wireguard_peers`).
		WillReturnError(context.DeadlineExceeded)

	if got := dmw.getOverlayParentInterface("missing"); got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}

// =========================================================================
// handleHealthChangeWithDebounce -- flap suppression.
//
// First call schedules a pending change (and arms a 30s AfterFunc). A second
// call whose newStatus equals the original OldStatus is recognised as a flap:
// the timer is Stopped and the pending entry deleted. By the time the test
// returns no live timer remains, so this is -race safe.
// =========================================================================

func TestDMWCovHandleHealthChangeFlapSuppression(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	ts := time.Now()

	// healthy -> unhealthy : new pending change armed.
	dmw.handleHealthChangeWithDebounce("AT-VIE-001", 7, "healthy", "unhealthy", 5.0, ts)

	dmw.healthChangeMutex.Lock()
	_, pending := dmw.pendingHealthChanges["AT-VIE-001"]
	dmw.healthChangeMutex.Unlock()
	if !pending {
		t.Fatal("expected a pending health change after first call")
	}

	// unhealthy -> healthy (reverts to original OldStatus) : flap, suppressed.
	dmw.handleHealthChangeWithDebounce("AT-VIE-001", 7, "unhealthy", "healthy", 5.0, ts)

	dmw.healthChangeMutex.Lock()
	_, stillPending := dmw.pendingHealthChanges["AT-VIE-001"]
	dmw.healthChangeMutex.Unlock()
	if stillPending {
		t.Error("flap should have deleted the pending change and stopped the timer")
	}
}

// broadcastStabilizedHealthChange with no pending entry returns immediately
// (the not-exists early return). Safe: no DB, no callback.
func TestDMWCovBroadcastStabilizedNoPending(t *testing.T) {
	t.Parallel()
	dmw, _ := dmwCovWriter(t)
	// Must not panic and must not invoke any callback.
	called := false
	dmw.onExitHealthChange = func(event ExitHealthChangeEvent) { called = true }
	dmw.broadcastStabilizedHealthChange("does-not-exist")
	if called {
		t.Error("callback must not fire when there is no pending change")
	}
}
