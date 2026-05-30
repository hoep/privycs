package main

// Coverage tests for direct_health_checker.go (Phase F-152).
//
// Covers the pure helpers + state-machine setters:
//   NewDirectHealthChecker      -- constructor
//   SetHealthChangeCallback     -- trivial setter
//   SetRecoveryCallback         -- trivial setter
//   parsePingLatency            -- pure ms parser (no strings import,
//                                  hand-rolled to keep the binary tiny)
//   splitLines                  -- pure newline splitter
//   containsString              -- pure substring check
//
// The hand-rolled splitLines/containsString helpers exist
// specifically to avoid importing the "strings" package; pin their
// semantics so a future "simplification" doesn't accidentally lose
// the no-imports invariant.

import (
	"testing"
	"time"
)

// ============================================================================
// NewDirectHealthChecker
// ============================================================================

func TestNewDirectHealthChecker_StoresFields(t *testing.T) {
	t.Parallel()
	dhc := NewDirectHealthChecker(nil, 30*time.Second)
	if dhc == nil {
		t.Fatal("constructor returned nil")
	}
	if dhc.interval != 30*time.Second {
		t.Errorf("interval: got %v want 30s", dhc.interval)
	}
	if dhc.stopChan == nil {
		t.Error("stopChan must be initialised")
	}
}

// ============================================================================
// Callback setters
// ============================================================================

func TestSetHealthChangeCallback_StoresCallback(t *testing.T) {
	t.Parallel()
	dhc := NewDirectHealthChecker(nil, time.Second)
	called := false
	dhc.SetHealthChangeCallback(func(_, _, _ string, _ float64) {
		called = true
	})
	// Verify the callback was stored by invoking it directly.
	dhc.onHealthChange("peer", "old", "new", 1.0)
	if !called {
		t.Error("callback not stored / not invoked")
	}
}

func TestSetRecoveryCallback_StoresCallback(t *testing.T) {
	t.Parallel()
	dhc := NewDirectHealthChecker(nil, time.Second)
	called := false
	dhc.SetRecoveryCallback(func(_, _, _ string) {
		called = true
	})
	dhc.onRecoveryNeeded("wg", "peer", "ns")
	if !called {
		t.Error("callback not stored / not invoked")
	}
}

// ============================================================================
// parsePingLatency
// ============================================================================

// CONTRACT PIN: standard "time=12.3 ms" parses to 12.3. A regression
// that lost the decimal handling would silently truncate latencies
// to integer ms, which would skew alert thresholds.
func TestParsePingLatency_StandardFormat(t *testing.T) {
	t.Parallel()
	dhc := NewDirectHealthChecker(nil, time.Second)
	got := dhc.parsePingLatency("64 bytes from 1.1.1.1: time=12.3 ms\n", 0)
	if got < 12.29 || got > 12.31 {
		t.Errorf("got %v want ~12.3", got)
	}
}

// CONTRACT PIN: when the "time=" marker is absent, the function
// returns the supplied fallback. This is the unreachable-host path;
// the fallback signals "use existing baseline" rather than 0.
func TestParsePingLatency_NoTimeReturnsFallback(t *testing.T) {
	t.Parallel()
	dhc := NewDirectHealthChecker(nil, time.Second)
	got := dhc.parsePingLatency("Destination unreachable\n", 99.9)
	if got != 99.9 {
		t.Errorf("got %v want 99.9 (fallback)", got)
	}
}

func TestParsePingLatency_IntegerLatency(t *testing.T) {
	t.Parallel()
	dhc := NewDirectHealthChecker(nil, time.Second)
	got := dhc.parsePingLatency("time=42 ms", 0)
	if got != 42 {
		t.Errorf("got %v want 42", got)
	}
}

// ============================================================================
// splitLines -- hand-rolled, must match strings.Split semantics
// ============================================================================

// CONTRACT PIN: empty input yields nil slice (matches strings.Split
// where a missing trailing newline is treated correctly).
func TestSplitLines_EmptyYieldsNil(t *testing.T) {
	t.Parallel()
	got := splitLines("")
	if got != nil && len(got) != 0 {
		t.Errorf("expected nil/empty, got %v", got)
	}
}

// CONTRACT PIN: single line with no newline yields a 1-elem slice.
func TestSplitLines_SingleLineNoNewline(t *testing.T) {
	t.Parallel()
	got := splitLines("hello")
	if len(got) != 1 || got[0] != "hello" {
		t.Errorf("got %v want [hello]", got)
	}
}

func TestSplitLines_MultipleLines(t *testing.T) {
	t.Parallel()
	got := splitLines("alpha\nbeta\ngamma")
	if len(got) != 3 || got[0] != "alpha" || got[1] != "beta" || got[2] != "gamma" {
		t.Errorf("got %v want [alpha beta gamma]", got)
	}
}

// CONTRACT PIN: trailing newline does NOT produce an empty trailing
// element (the if start < len(s) guard). This matches the typical
// ping output which always ends with a newline.
func TestSplitLines_TrailingNewlineNoEmpty(t *testing.T) {
	t.Parallel()
	got := splitLines("alpha\nbeta\n")
	if len(got) != 2 {
		t.Errorf("got %d lines want 2 (no empty trailing)", len(got))
	}
}

// ============================================================================
// containsString -- hand-rolled, must match strings.Contains semantics
// ============================================================================

func TestContainsString_HappyHit(t *testing.T) {
	t.Parallel()
	if !containsString("foobar", "oba") {
		t.Error("'oba' should be in 'foobar'")
	}
}

func TestContainsString_NoHit(t *testing.T) {
	t.Parallel()
	if containsString("foobar", "xyz") {
		t.Error("'xyz' should NOT be in 'foobar'")
	}
}

// CONTRACT PIN: containsString with substr longer than s must return
// false without panicking. Without the i <= len(s)-len(substr) guard
// the loop bound underflows on this case.
func TestContainsString_SubstrLongerThanS(t *testing.T) {
	t.Parallel()
	if containsString("ab", "abcdefg") {
		t.Error("longer substr cannot match")
	}
}

func TestContainsString_PrefixHit(t *testing.T) {
	t.Parallel()
	if !containsString("hello world", "hello") {
		t.Error("prefix match failed")
	}
}
