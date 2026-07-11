package main

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// D1DataMetrWrit tests cover the DB-backed functions in
// database_metrics_writer_vpn.go via Strategy 1 (DB-error path): a
// sqlmock-backed DatabaseMetricsWriter with no expectations registered
// means every query/transaction fails, so we assert the documented
// error-handling behaviour.

func d1DataMetrWritNewWriter(t *testing.T) *DatabaseMetricsWriter {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return NewDatabaseMetricsWriter(pool)
}

func TestD1DataMetrWritWriteAgentMetricsVPNData(t *testing.T) {
	dmw := d1DataMetrWritNewWriter(t)

	metric := GatewayMessage{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type": "agent_metrics",
			"vpn": map[string]interface{}{
				"interfaces": []interface{}{},
			},
		},
	}

	// Empty interfaces list means no timeseries rows: the batch writer
	// (WriteWireGuardTimeseriesBatch) returns early without touching the DB, and
	// the peer-status loop has nothing to update, so the function is a no-op and
	// returns nil (no db.Begin() is issued anymore).
	err := dmw.writeAgentMetricsVPNData("agent-1", metric)
	if err != nil {
		t.Errorf("expected nil error for empty VPN interfaces, got %v", err)
	}
}

func TestD1DataMetrWritWriteAgentMetricsVPNDataNoVPNData(t *testing.T) {
	dmw := d1DataMetrWritNewWriter(t)

	metric := GatewayMessage{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "agent_metrics"},
	}

	// No "vpn" key at all -> returns nil early, before touching the DB.
	err := dmw.writeAgentMetricsVPNData("agent-1", metric)
	if err != nil {
		t.Errorf("expected nil error when vpn data is absent, got %v", err)
	}
}

func TestD1DataMetrWritReconcileSiteToSiteStatus(t *testing.T) {
	dmw := d1DataMetrWritNewWriter(t)
	// Void method; both ExecContext calls fail against the mock DB and are
	// logged/ignored. Assert only that it does not panic.
	dmw.reconcileSiteToSiteStatus("agent-1")
}

func TestD1DataMetrWritWriteVPNComprehensiveData(t *testing.T) {
	dmw := d1DataMetrWritNewWriter(t)

	metric := GatewayMessage{
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type": "vpn_comprehensive",
			"interfaces": []interface{}{
				map[string]interface{}{
					"name": "wg0",
				},
			},
		},
	}

	// The per-interface INSERT fails against the mock DB and is logged,
	// but writeVPNComprehensiveData always returns nil at the end.
	err := dmw.writeVPNComprehensiveData("agent-1", metric)
	if err != nil {
		t.Errorf("expected nil error (per-interface errors are logged, not returned), got %v", err)
	}
}

func TestD1DataMetrWritWriteVPNComprehensiveDataNoInterfaces(t *testing.T) {
	dmw := d1DataMetrWritNewWriter(t)

	metric := GatewayMessage{
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"metric_type": "vpn_comprehensive"},
	}

	err := dmw.writeVPNComprehensiveData("agent-1", metric)
	if err != nil {
		t.Errorf("expected nil error when interfaces key is absent, got %v", err)
	}
}
