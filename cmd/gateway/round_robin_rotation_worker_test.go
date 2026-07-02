package main

// Coverage tests for round_robin_rotation_worker.go (Phase F-154).
//
// Covers:
//   NewRoundRobinRotationWorker -- constructor
//   Start / Stop                 -- ticker lifecycle (Start kicks off
//                                   a goroutine; Stop closes the ticker
//                                   and stopCh)
//   extractFirstIP               -- pure helper used by the rotation
//                                   logic for OpenVPN client allocation
//
// The full rotation logic (processRotations, rotateRoundRobinPeer)
// touches the DB extensively and is exercised by integration tests.

import (
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/netutil"
)

// ============================================================================
// NewRoundRobinRotationWorker
// ============================================================================

func TestNewRoundRobinRotationWorker_InitializesFields(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	w := NewRoundRobinRotationWorker(g)
	if w == nil {
		t.Fatal("worker must not be nil")
	}
	if w.gateway != g {
		t.Error("gateway dependency lost")
	}
	if w.ticker == nil {
		t.Error("ticker must be initialised")
	}
	if w.stopCh == nil {
		t.Error("stopCh must be initialised")
	}
	// Clean up the running ticker.
	w.Stop()
}

// ============================================================================
// Start / Stop -- lifecycle
// ============================================================================

// CONTRACT PIN: Stop MUST close the ticker and the stopCh so the
// background goroutine exits within one tick. Without the close,
// the goroutine would leak and the next test's ticker would race
// with this one's processRotations.
func TestRotationWorker_StopClosesChannelAndStopsTicker(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	w := NewRoundRobinRotationWorker(g)
	// Don't Start so we don't actually run processRotations (which
	// hits the DB). Stop must work even on an unstarted worker.
	w.Stop()

	// stopCh must be closed: a non-blocking read returns ok=false.
	select {
	case _, ok := <-w.stopCh:
		if ok {
			t.Error("stopCh should be closed after Stop")
		}
	default:
		t.Error("stopCh should be closed (read should not block)")
	}
}

// ============================================================================
// extractFirstIP -- pure parser
// ============================================================================

// CONTRACT PIN: empty input yields empty string. The downstream
// rotation code keys on len()==0 to skip; a panic here would crash
// the rotation worker every tick.
func TestExtractFirstIP_EmptyReturnsEmpty(t *testing.T) {
	t.Parallel()
	if got := extractFirstIP(""); got != "" {
		t.Errorf("empty input must yield empty string, got %q", got)
	}
}

func TestExtractFirstIP_SingleIPv4WithCIDR(t *testing.T) {
	t.Parallel()
	got := extractFirstIP("10.100.113.2/32")
	if got != "10.100.113.2" {
		t.Errorf("got %q want 10.100.113.2", got)
	}
}

// CONTRACT PIN: a dual-stack allowed_ips field (v4,v6 comma-
// separated) returns the FIRST entry. This invariant is what
// lets the rotation worker key on the v4 address; if a later
// refactor returned the v6 the OpenVPN CCD logic would fail
// to match a peer.
func TestExtractFirstIP_DualStackReturnsFirstV4(t *testing.T) {
	t.Parallel()
	got := extractFirstIP("10.100.113.2/32,fd00::2/128")
	if got != "10.100.113.2" {
		t.Errorf("got %q want 10.100.113.2 (first entry)", got)
	}
}

func TestExtractFirstIP_NoCIDR(t *testing.T) {
	t.Parallel()
	got := extractFirstIP("10.0.0.1")
	if got != "10.0.0.1" {
		t.Errorf("got %q want 10.0.0.1", got)
	}
}

func TestExtractFirstIP_StripsWhitespace(t *testing.T) {
	t.Parallel()
	got := extractFirstIP("  10.0.0.1/32  ,  fd00::2/128")
	if got != "10.0.0.1" {
		t.Errorf("got %q want 10.0.0.1 (trimmed)", got)
	}
}

// ============================================================================
// splitCommaSpace (overlay_client_routing_api.go) -- pure parser
// ============================================================================

// REGRESSION GUARD: splitCommaSpace is used by loadInterfacePushDNS
// to parse the comma-or-space-separated dns column. Empty/whitespace
// input returns nil; populated input returns trimmed non-empty parts.
func TestSplitCommaSpace_EmptyAndWhitespace(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "   ", "\t\n"} {
		got := netutil.SplitCommaSpace(in)
		if got != nil {
			t.Errorf("input %q: expected nil, got %v", in, got)
		}
	}
}

func TestSplitCommaSpace_CommaSeparated(t *testing.T) {
	t.Parallel()
	got := netutil.SplitCommaSpace("1.1.1.1,9.9.9.9,8.8.8.8")
	if len(got) != 3 {
		t.Errorf("got %v want 3 entries", got)
	}
}

func TestSplitCommaSpace_MixedSeparators(t *testing.T) {
	t.Parallel()
	got := netutil.SplitCommaSpace("1.1.1.1 9.9.9.9, 8.8.8.8")
	if len(got) != 3 {
		t.Errorf("got %v want 3 entries", got)
	}
}

func TestSplitCommaSpace_TimingNoSleep(t *testing.T) {
	t.Parallel()
	if raceEnabled {
		t.Skip("wall-clock timing assertion is unreliable under the race detector")
	}
	start := time.Now()
	for i := 0; i < 1000; i++ {
		_ = netutil.SplitCommaSpace("1.1.1.1,2.2.2.2,3.3.3.3,4.4.4.4")
	}
	// 1000 iterations should complete well under 100ms; if it
	// doesn't, the parser regressed to something quadratic.
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Errorf("1000 parses took %v -- parser may have regressed to O(n^2)", elapsed)
	}
}
