package main

// Coverage tests for pure helpers in database_metrics_writer.go
// (Phase F-177).
//
// Covers:
//   calculateLastHandshakeTimestamp -- pure time arithmetic
//   parseFragStats                  -- pure map[string]interface{}
//                                      -> AgentFragStats converter

import (
	"testing"
	"time"
)

// ============================================================================
// calculateLastHandshakeTimestamp
// ============================================================================

// CONTRACT PIN: secondsAgo == 0 means "never connected" and yields
// nil. The DB column is nullable -- a non-nil zero-time timestamp
// would mis-render in the UI as "1970-01-01 00:00:00".
func TestCalculateLastHandshakeTimestamp_ZeroReturnsNil(t *testing.T) {
	t.Parallel()
	got := calculateLastHandshakeTimestamp(time.Now(), 0)
	if got != nil {
		t.Errorf("got %v want nil", got)
	}
}

// CONTRACT PIN: subtract secondsAgo from current time to get the
// handshake timestamp. WireGuard reports handshake age as
// seconds-ago; converting to absolute time here pins it before
// it lands in the DB.
func TestCalculateLastHandshakeTimestamp_SubtractsSeconds(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 5, 30, 12, 0, 0, 0, time.UTC)
	got := calculateLastHandshakeTimestamp(now, 60)
	if got == nil {
		t.Fatal("expected non-nil")
	}
	want := now.Add(-60 * time.Second)
	if !got.Equal(want) {
		t.Errorf("got %v want %v", got, want)
	}
}

// ============================================================================
// parseFragStats
// ============================================================================

// CONTRACT PIN: all 3 top-level counters must be parseable from a
// JSON map of float64 values. Misreading would silently zero out
// the MTU-fragmentation alerting metrics.
func TestParseFragStats_TopLevelCounters(t *testing.T) {
	t.Parallel()
	got := parseFragStats(map[string]interface{}{
		"ip_frag_fails":   float64(123),
		"ip_frag_creates": float64(456),
		"ip_reasm_fails":  float64(789),
	})
	if got == nil {
		t.Fatal("expected non-nil stats")
	}
	if got.IPFragFails != 123 {
		t.Errorf("IPFragFails: got %d want 123", got.IPFragFails)
	}
	if got.IPFragCreates != 456 {
		t.Errorf("IPFragCreates: got %d want 456", got.IPFragCreates)
	}
	if got.IPReasmFails != 789 {
		t.Errorf("IPReasmFails: got %d want 789", got.IPReasmFails)
	}
}

// CONTRACT PIN: per-interface stats expose tx_errors, tx_dropped,
// rx_errors, mtu. The downstream MTU-warning code keys off these
// 4 fields; renaming any of them silently breaks the warning UI.
func TestParseFragStats_PerInterfaceFields(t *testing.T) {
	t.Parallel()
	got := parseFragStats(map[string]interface{}{
		"per_interface": map[string]interface{}{
			"eth0": map[string]interface{}{
				"tx_errors":  float64(10),
				"tx_dropped": float64(20),
				"rx_errors":  float64(30),
				"mtu":        float64(1500),
			},
		},
	})
	stat, ok := got.PerInterface["eth0"]
	if !ok {
		t.Fatal("eth0 entry missing")
	}
	if stat.InterfaceName != "eth0" {
		t.Errorf("InterfaceName: got %q want eth0", stat.InterfaceName)
	}
	if stat.TxErrors != 10 || stat.TxDropped != 20 || stat.RxErrors != 30 {
		t.Errorf("counters wrong: %+v", stat)
	}
	if stat.MTU != 1500 {
		t.Errorf("MTU: got %d want 1500", stat.MTU)
	}
}

// CONTRACT PIN: empty input must yield an empty-but-valid
// AgentFragStats (PerInterface map initialised). Otherwise
// downstream range-loops on nil maps would panic.
func TestParseFragStats_EmptyInputYieldsInitialisedMap(t *testing.T) {
	t.Parallel()
	got := parseFragStats(map[string]interface{}{})
	if got == nil {
		t.Fatal("must not be nil")
	}
	if got.PerInterface == nil {
		t.Error("PerInterface map must be initialised")
	}
}

// CONTRACT PIN: a non-map per_interface field is silently ignored.
// Agent payloads have varied across versions; misshapen entries
// should not crash the metrics writer.
func TestParseFragStats_NonMapPerInterfaceIgnored(t *testing.T) {
	t.Parallel()
	got := parseFragStats(map[string]interface{}{
		"per_interface": "not-a-map",
	})
	if got == nil {
		t.Fatal("must not be nil")
	}
	if len(got.PerInterface) != 0 {
		t.Errorf("PerInterface should be empty, got %v", got.PerInterface)
	}
}

// CONTRACT PIN: a per-interface entry whose value isn't a map is
// silently skipped (the inner type assertion fails). Pin no-panic
// on the malformed shape.
func TestParseFragStats_MalformedPerInterfaceEntryIgnored(t *testing.T) {
	t.Parallel()
	got := parseFragStats(map[string]interface{}{
		"per_interface": map[string]interface{}{
			"eth0": "not-a-map",
		},
	})
	if _, ok := got.PerInterface["eth0"]; ok {
		t.Error("malformed entry must be dropped, not stored")
	}
}
