package main

// Coverage tests for database_metrics_writer.go (Phase F-115).
//
// Targets the pure helpers that don't need a DB:
//   NewDatabaseMetricsWriter            -- constructor (nil ConnectionPool
//                                          OK because every load* helper
//                                          short-circuits on nil)
//   isOverlayInterface                  -- map lookup
//   isOverlayProviderPeer               -- map lookup
//   SetExitHealthChangeCallback         -- field setter
//   SetFragStatsCallback                -- field setter
//   SetPeerStatusManager                -- field setter
//   calculateRates                      -- the rx/tx rate maths
//                                          (first-call baseline, counter
//                                          reset handling, time-progression
//                                          guard)

import (
	"testing"
	"time"
)

// =========================================================================
// NewDatabaseMetricsWriter
// =========================================================================

// REGRESSION GUARD: the constructor MUST tolerate a nil ConnectionPool --
// every load* / ensure* helper it invokes is documented to short-circuit
// when the pool is nil. Pinned because tests + edge-case startup paths
// would otherwise NPE.
func TestNewDatabaseMetricsWriter_NilPoolDoesNotPanic(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	if dmw == nil {
		t.Fatal("constructor returned nil")
	}
	if dmw.previousMetrics == nil {
		t.Error("previousMetrics map not initialised")
	}
	if dmw.overlayInterfaceNames == nil {
		t.Error("overlayInterfaceNames map not initialised")
	}
}

// =========================================================================
// isOverlayInterface / isOverlayProviderPeer
// =========================================================================

func TestIsOverlayInterface(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	dmw.overlayInterfaceMutex.Lock()
	dmw.overlayInterfaceNames["wgVPNProviders1"] = true
	dmw.overlayInterfaceMutex.Unlock()
	if !dmw.isOverlayInterface("wgVPNProviders1") {
		t.Error("expected match for wgVPNProviders1")
	}
	if dmw.isOverlayInterface("wg0") {
		t.Error("expected NO match for wg0")
	}
}

func TestIsOverlayProviderPeer(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	dmw.overlayPubKeyMutex.Lock()
	dmw.overlayProviderPubKeys["abc123pubkey="] = true
	dmw.overlayPubKeyMutex.Unlock()
	if !dmw.isOverlayProviderPeer("abc123pubkey=") {
		t.Error("expected match")
	}
	if dmw.isOverlayProviderPeer("otherkey=") {
		t.Error("expected NO match")
	}
}

// =========================================================================
// SetExitHealthChangeCallback / SetFragStatsCallback / SetPeerStatusManager
// =========================================================================

func TestSetExitHealthChangeCallback(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	called := false
	dmw.SetExitHealthChangeCallback(func(event ExitHealthChangeEvent) {
		called = true
	})
	if dmw.onExitHealthChange == nil {
		t.Fatal("callback not set")
	}
	dmw.onExitHealthChange(ExitHealthChangeEvent{})
	if !called {
		t.Error("callback was not invoked")
	}
}

func TestSetFragStatsCallback(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	dmw.SetFragStatsCallback(func(agentID string, stats *AgentFragStats) {})
	if dmw.onFragStatsUpdate == nil {
		t.Error("callback not set")
	}
}

func TestSetPeerStatusManager(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	psm := &PeerStatusManager{}
	dmw.SetPeerStatusManager(psm)
	if dmw.peerStatusManager != psm {
		t.Error("psm not set")
	}
}

// =========================================================================
// calculateRates
// =========================================================================

// REGRESSION GUARD: first observation for a key is a BASELINE -- returns
// rates (0, 0) and shouldStore=true. Without this, the very first metric
// would record a huge spike against epoch (1970-01-01).
func TestCalculateRates_FirstCallIsBaseline(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	rx, tx, store := dmw.calculateRates("iface-1", time.Now(), 1_000_000, 2_000_000)
	if rx != 0 || tx != 0 {
		t.Errorf("baseline rates should be 0/0, got %d/%d", rx, tx)
	}
	if !store {
		t.Error("baseline should be stored (shouldStore=true)")
	}
}

// REGRESSION GUARD: zero/negative time progression returns (0, 0, false)
// -- shouldStore=false so the cache isn't poisoned with a backdated entry.
func TestCalculateRates_ZeroTimeProgressionRejected(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	now := time.Now()
	// Seed baseline.
	dmw.calculateRates("iface-1", now, 1_000_000, 2_000_000)
	// Repeat at the SAME timestamp -- time delta is 0 seconds.
	rx, tx, store := dmw.calculateRates("iface-1", now, 5_000_000, 9_000_000)
	if rx != 0 || tx != 0 {
		t.Errorf("expected 0/0 rates on non-positive time delta, got %d/%d", rx, tx)
	}
	if store {
		t.Error("shouldStore must be false on non-positive time delta")
	}
}

// REGRESSION GUARD: a counter reset (current < previous) is clamped to 0
// rather than producing a negative rate. Pinned because pre-clamp
// negative rates would render as huge unsigned numbers downstream.
func TestCalculateRates_CounterResetClampedToZero(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	t0 := time.Now()
	dmw.calculateRates("iface-1", t0, 5_000_000, 5_000_000)
	// Reset (interface flap; counter starts over).
	rx, tx, store := dmw.calculateRates("iface-1", t0.Add(time.Second), 100, 100)
	if rx != 0 || tx != 0 {
		t.Errorf("counter reset should clamp to 0/0, got %d/%d", rx, tx)
	}
	if !store {
		t.Error("shouldStore should remain true on reset (we still update cache)")
	}
}

func TestCalculateRates_NormalDelta(t *testing.T) {
	t.Parallel()
	dmw := NewDatabaseMetricsWriter(nil)
	t0 := time.Now()
	dmw.calculateRates("iface-1", t0, 1_000_000, 2_000_000)
	// 1 second later: +1MB rx, +2MB tx -- expect 1MB/s and 2MB/s.
	rx, tx, store := dmw.calculateRates("iface-1", t0.Add(time.Second), 2_000_000, 4_000_000)
	if rx != 1_000_000 {
		t.Errorf("rx: got %d want 1_000_000", rx)
	}
	if tx != 2_000_000 {
		t.Errorf("tx: got %d want 2_000_000", tx)
	}
	if !store {
		t.Error("shouldStore should be true on a valid delta")
	}
}
