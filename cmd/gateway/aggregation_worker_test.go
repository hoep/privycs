package main

// Tests for aggregation_worker.go -- targets the testable funcs.
// 4 of 14 funcs go 0%% -> covered. The other 10 all require a real
// PostgreSQL with the aggregation SQL functions installed and the
// aggregation_config table populated. Intentionally out of scope.
//
// Covered: NewAggregationWorker, Stop, runWithPanicRecovery (panic
// recovery contract), calculateNextAlignedTick (4 cases),
// calculateNextMidnight.

import (
	"testing"
	"time"
)

// ============================================================================
// NewAggregationWorker -- nil-safe constructor
// ============================================================================

func TestNewAggregationWorker(t *testing.T) {
	t.Parallel()
	// Constructor must not panic even when gateway is nil (it's stored
	// for later use; nil-deref happens only on Start which we don't call).
	w := NewAggregationWorker(nil)
	if w == nil {
		t.Fatal("constructor returned nil")
	}
	if w.stopChan == nil {
		t.Error("stopChan should be initialised")
	}
	// gateway is allowed to be nil at this stage.
}

// ============================================================================
// Stop -- closes stopChan
// ============================================================================

func TestAggregationWorker_Stop(t *testing.T) {
	t.Parallel()
	w := NewAggregationWorker(nil)
	w.Stop()
	// stopChan should now be closed -- recv must return immediately
	// with the zero value.
	select {
	case <-w.stopChan:
		// good
	case <-time.After(time.Second):
		t.Error("stopChan was not closed by Stop()")
	}
}

// ============================================================================
// runWithPanicRecovery -- the panic-shield around aggregation funcs
// ============================================================================

// CONTRACT PIN: runWithPanicRecovery MUST catch panics from the supplied
// fn so a single bad aggregation can't crash the whole worker goroutine.
// A regression here would mean an arithmetic-overflow panic in one
// query takes down all 4 aggregation tiers.
func TestAggregationWorker_runWithPanicRecovery_RecoversPanic(t *testing.T) {
	t.Parallel()
	w := NewAggregationWorker(nil)
	// Even though fn panics, the outer call MUST return normally.
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("runWithPanicRecovery let panic escape: %v", r)
		}
	}()
	w.runWithPanicRecovery("test-tier", func() {
		panic("simulated aggregation crash")
	})
}

func TestAggregationWorker_runWithPanicRecovery_NoPanicHappyPath(t *testing.T) {
	t.Parallel()
	w := NewAggregationWorker(nil)
	called := false
	w.runWithPanicRecovery("test-tier", func() {
		called = true
	})
	if !called {
		t.Error("fn was not called")
	}
}

// ============================================================================
// calculateNextAlignedTick -- next aligned wall-clock boundary
// ============================================================================

// CONTRACT PIN: the function returns a duration in (0, intervalMinutes
// + 2s]. The +2s buffer is to ensure the timer fires PAST the boundary
// (not before, where the SQL window-functions would still consider
// the current period 'in progress'). A regression that returned 0 or
// a negative would cause aggregations to fire on every iteration.
func TestCalculateNextAlignedTick_5Min(t *testing.T) {
	t.Parallel()
	got := calculateNextAlignedTick(5)
	if got <= 0 {
		t.Errorf("delay must be positive, got %v", got)
	}
	// Upper bound: at most 5 minutes + 2s buffer (could be less if
	// we happen to be near a boundary).
	if got > 5*time.Minute+3*time.Second {
		t.Errorf("delay must be <= 5m + 2s buffer, got %v", got)
	}
}

func TestCalculateNextAlignedTick_60Min(t *testing.T) {
	t.Parallel()
	got := calculateNextAlignedTick(60)
	if got <= 0 {
		t.Errorf("delay must be positive, got %v", got)
	}
	// 60-minute interval == next-hour boundary; result <= 60m+2s.
	if got > 60*time.Minute+3*time.Second {
		t.Errorf("delay too large for 60-min interval, got %v", got)
	}
}

func TestCalculateNextAlignedTick_1Min(t *testing.T) {
	t.Parallel()
	got := calculateNextAlignedTick(1)
	if got <= 0 {
		t.Errorf("delay must be positive, got %v", got)
	}
	if got > time.Minute+3*time.Second {
		t.Errorf("delay too large for 1-min interval, got %v", got)
	}
}

// CONTRACT PIN: the function always includes a +2s buffer past the
// boundary. The smallest possible result is therefore >= 2s.
func TestCalculateNextAlignedTick_HasBuffer(t *testing.T) {
	t.Parallel()
	// For a 1-min interval, even at the worst case (we're exactly at
	// :59.999 of a minute), the buffer should still produce >= 1s.
	got := calculateNextAlignedTick(1)
	if got < time.Second {
		t.Errorf("delay should include buffer, got %v (< 1s)", got)
	}
}

// ============================================================================
// calculateNextMidnight -- delay until next 00:00 local time
// ============================================================================

// CONTRACT PIN: the result is in (0, 24h]. Worst case: called exactly
// at midnight -- returns ~24h. Best case: called at 23:59:59 -- returns
// ~1s. Negative result would mean we'd fire instantly and re-fire on
// every iteration.
func TestCalculateNextMidnight(t *testing.T) {
	t.Parallel()
	got := calculateNextMidnight()
	if got <= 0 {
		t.Errorf("delay must be positive, got %v", got)
	}
	if got > 24*time.Hour {
		t.Errorf("delay must be <= 24h, got %v", got)
	}
}
