package main

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// p1DataOperNewManager builds a *DatabaseManager whose metricsWriter/metricsReader
// are real (non-nil) but backed by a sqlmock *sql.DB with no expectations
// registered, so any query/exec against it errors out instead of panicking on
// a nil metricsWriter/metricsReader field.
func p1DataOperNewManager(t *testing.T) *DatabaseManager {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &DatabaseManager{
		connectionPool: pool,
		metricsWriter:  NewDatabaseMetricsWriter(pool),
		metricsReader:  NewDatabaseMetricsReader(pool),
	}
}

func TestP1DataOperWriteNetworkMetrics_Empty(t *testing.T) {
	dm := p1DataOperNewManager(t)
	if err := dm.WriteNetworkMetrics("agent-1", nil); err != nil {
		t.Fatalf("expected nil error for empty metrics, got %v", err)
	}
}

func TestP1DataOperWriteNetworkMetrics_DBError(t *testing.T) {
	dm := p1DataOperNewManager(t)
	metrics := []GatewayMessage{
		{
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"metric_type": "network",
			},
		},
	}
	if err := dm.WriteNetworkMetrics("agent-1", metrics); err == nil {
		t.Fatalf("expected error from unmocked DB call, got nil")
	}
}

func TestP1DataOperWriteSystemMetrics_Empty(t *testing.T) {
	dm := p1DataOperNewManager(t)
	if err := dm.WriteSystemMetrics("agent-1", nil); err != nil {
		t.Fatalf("expected nil error for empty metrics, got %v", err)
	}
}

func TestP1DataOperWriteSystemMetrics_DBError(t *testing.T) {
	dm := p1DataOperNewManager(t)
	metrics := []GatewayMessage{
		{
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"metric_type": "system",
				"cpu_usage":   50.0,
			},
		},
	}
	if err := dm.WriteSystemMetrics("agent-1", metrics); err == nil {
		t.Fatalf("expected error from unmocked DB call, got nil")
	}
}

func TestP1DataOperWriteVPNMetrics_Empty(t *testing.T) {
	dm := p1DataOperNewManager(t)
	if err := dm.WriteVPNMetrics("agent-1", nil); err != nil {
		t.Fatalf("expected nil error for empty metrics, got %v", err)
	}
}

func TestP1DataOperWriteVPNMetrics_ErrorsSwallowed(t *testing.T) {
	dm := p1DataOperNewManager(t)
	// WriteVPNMetrics logs internal errors but always returns nil itself.
	metrics := []GatewayMessage{
		{
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"metric_type": "vpn",
			},
		},
	}
	if err := dm.WriteVPNMetrics("agent-1", metrics); err != nil {
		t.Fatalf("expected nil error (internal errors are swallowed/logged), got %v", err)
	}
}

func TestP1DataOperWriteHealthStatus_Empty(t *testing.T) {
	dm := p1DataOperNewManager(t)
	if err := dm.WriteHealthStatus("agent-1", nil); err != nil {
		t.Fatalf("expected nil error for empty metrics, got %v", err)
	}
}

func TestP1DataOperWriteHealthStatus_DBError(t *testing.T) {
	dm := p1DataOperNewManager(t)
	metrics := []GatewayMessage{
		{
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"metric_type": "health_status",
			},
		},
	}
	if err := dm.WriteHealthStatus("agent-1", metrics); err == nil {
		t.Fatalf("expected error from unmocked DB call, got nil")
	}
}

func TestP1DataOperGetLatestMetrics_DBError(t *testing.T) {
	dm := p1DataOperNewManager(t)
	metrics, err := dm.GetLatestMetrics("agent-1", 10)
	if err == nil {
		t.Fatalf("expected error from unmocked DB call, got nil (metrics=%v)", metrics)
	}
}

func TestP1DataOperStoreAgentLog_DBError(t *testing.T) {
	dm := p1DataOperNewManager(t)
	if err := dm.StoreAgentLog("agent-1", "info", "test message"); err == nil {
		t.Fatalf("expected error from unmocked DB call, got nil")
	}
}

func TestP1DataOperStorePeerTrafficMetrics_DBError(t *testing.T) {
	dm := p1DataOperNewManager(t)
	err := dm.StorePeerTrafficMetrics(
		"agent-1", "wg0", "pubkey-abc",
		100, 200, "10.0.0.2", nil, true, time.Now(),
	)
	if err == nil {
		t.Fatalf("expected error from unmocked DB call, got nil")
	}
}

func TestP1DataOperSetPeerStatusManager_NilSafe(t *testing.T) {
	dm := p1DataOperNewManager(t)
	// Should not panic with a nil manager, and should also not panic
	// when metricsWriter is nil.
	dm.SetPeerStatusManager(nil)

	dmNilWriter := &DatabaseManager{}
	dmNilWriter.SetPeerStatusManager(nil)
}

func TestP1DataOperGetAgentSummary_DBError(t *testing.T) {
	dm := p1DataOperNewManager(t)
	summary, err := dm.GetAgentSummary()
	if err == nil {
		t.Fatalf("expected error from unmocked DB call, got nil (summary=%v)", summary)
	}
}

func TestP1DataOperGetAgentStatusBreakdown_DBError(t *testing.T) {
	dm := p1DataOperNewManager(t)
	breakdown, err := dm.GetAgentStatusBreakdown()
	if err == nil {
		t.Fatalf("expected error from unmocked DB call, got nil (breakdown=%v)", breakdown)
	}
}
