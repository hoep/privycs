package main

import (
	"regexp"
	"strings"
	"testing"
)

// ============================================================================
// REGRESSION: today's traffic must never be computed as MAX(counter) - MIN(counter).
//
// The byte columns are CUMULATIVE counters that restart at zero whenever a peer
// reconnects. Over a reset, MIN is a value from AFTER the restart and MAX one from
// BEFORE it, so the difference reports the entire pre-reset history as "today".
// Measured on this deployment: 190 of 446 peer groups (42.6%) reset within a single
// day, and the endpoint over-reported WireGuard traffic by 6.5x fleet-wide
// (286.8 GB reported vs 44.2 GB actually transferred).
//
// Two correct shapes replace it, one per data source:
//   - a rollup that already stores per-window DELTAS -> plain SUM
//   - a raw cumulative table -> SUM of POSITIVE increments, via
//     GREATEST(col - LAG(col) OVER w, 0), which yields 0 across a reset instead of
//     a negative and never carries pre-reset totals into today.
//
// These tests pin the QUERY SHAPE, because the defect is in the arithmetic, not in
// the plumbing the coverage tests already exercise with mocked rows.
// ============================================================================

// ttcrNoMaxMinusMin is the whole point: this exact pattern is what over-reported by
// 6.5x. It must not come back for any counter column, in any of the three protocols.
func TestTtcrTodayIsNeverMaxMinusMin(t *testing.T) {
	// Matches "MAX(anything) - MIN(anything)" with any spacing.
	maxMinusMin := regexp.MustCompile(`(?i)MAX\s*\([^)]*\)\s*-\s*MIN\s*\(`)

	if loc := maxMinusMin.FindString(topTalkersCTE); loc != "" {
		t.Fatalf("the top-talkers CTE computes today's transfer as %q -- that is wrong across a counter "+
			"reset and over-reported traffic by 6.5x. Use a delta rollup or SUM of positive increments.", loc)
	}
}

// WireGuard must read the rollup, not the raw table: the rollup stores deltas (no
// reset handling needed, verified at 99.3% of truth) and is ~756 rows/day/client
// instead of millions -- the raw scan alone cost ~9s per cache miss.
func TestTtcrWireGuardReadsTheDeltaRollup(t *testing.T) {
	if !strings.Contains(topTalkersCTE, "FROM peer_traffic_metrics_5min") {
		t.Error("WireGuard must aggregate peer_traffic_metrics_5min (per-window deltas), not the raw table")
	}
	// The raw table must not be scanned for the WireGuard totals any more. Guard on
	// the exact FROM to avoid tripping over the rollup's own name.
	if regexp.MustCompile(`FROM\s+peer_traffic_metrics\s`).MatchString(topTalkersCTE) {
		t.Error("the raw peer_traffic_metrics table is scanned again: that is the ~9s cache miss returning")
	}
}

// OpenVPN and IPSec keep their raw cumulative tables -- their rollups are broken
// (measured 0% and 538% of truth) -- so each MUST sum positive increments.
func TestTtcrRawCumulativeSourcesSumPositiveIncrements(t *testing.T) {
	for _, want := range []string{
		"GREATEST(bytes_received - LAG(bytes_received) OVER w, 0)",
		"GREATEST(bytes_sent     - LAG(bytes_sent)     OVER w, 0)",
		"GREATEST(bytes_in  - LAG(bytes_in)  OVER w, 0)",
		"GREATEST(bytes_out - LAG(bytes_out) OVER w, 0)",
	} {
		if !strings.Contains(topTalkersCTE, want) {
			t.Errorf("missing reset-safe increment for a raw cumulative column: %s", want)
		}
	}
	// GREATEST(..., 0) is what turns a reset into "no traffic this step" rather than
	// a negative that would silently subtract from the day's total.
	if strings.Count(topTalkersCTE, "GREATEST(") != 4 {
		t.Errorf("expected exactly 4 clamped increments (rx+tx for OpenVPN and IPSec), got %d",
			strings.Count(topTalkersCTE, "GREATEST("))
	}
}

// Each counter series must be partitioned per client AND per interface: one client
// on two interfaces has two independent counters, and mixing them would produce
// bogus jumps that look exactly like resets.
func TestTtcrIncrementWindowsPartitionPerClientAndInterface(t *testing.T) {
	for _, want := range []string{
		"WINDOW w AS (PARTITION BY common_name, interface_name ORDER BY time)",
		"WINDOW w AS (PARTITION BY connection_name, interface_name ORDER BY time)",
	} {
		if !strings.Contains(topTalkersCTE, want) {
			t.Errorf("counter series is not partitioned per client+interface: missing %q", want)
		}
	}
}
