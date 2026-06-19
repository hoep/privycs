package main

import (
	"math"
	"testing"
	"time"
)

// ============================================================================
// SYSTEM METRICS CHECKER UNIT TESTS
// ============================================================================
//
// Tests for the PURE decision logic in system_metrics_checker.go:
// - saturateUint64ToInt64 overflow/saturation behavior
// - NewSystemMetricsChecker constructor configuration
// - UpdateConnectedAgents mutex setter
// - getCPUUsagePercent cached-path, first-sample, and clamping logic
//
// SKIPPED (DB / live-system dependent, not unit-testable without /proc or DB):
// - collectAndSendMetrics      (reads /proc, disk, net; writes DB; broadcasts)
// - GetCurrentMetrics          (reads /proc, disk, net, hostname)
// - getGatewayMemoryFromProc   (reads /proc/meminfo of the live host)
// - getCPUStatsFromProc        (reads /proc/stat of the live host)
// - getActiveNetworkConnections / updateExternalLatency (live network)

// TestSaturateUint64ToInt64 covers the saturation boundary at MaxInt64.
func TestSaturateUint64ToInt64(t *testing.T) {
	tests := []struct {
		name string
		in   uint64
		want int64
	}{
		{"zero", 0, 0},
		{"small", 42, 42},
		{"max_int64_exact", uint64(math.MaxInt64), math.MaxInt64},
		// One above MaxInt64 must saturate, not wrap to a negative value.
		{"one_above_max_int64", uint64(math.MaxInt64) + 1, math.MaxInt64},
		{"max_uint64", math.MaxUint64, math.MaxInt64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := saturateUint64ToInt64(tt.in)
			if got != tt.want {
				t.Errorf("saturateUint64ToInt64(%d) = %d, want %d", tt.in, got, tt.want)
			}
			// A saturated value must never be negative.
			if got < 0 {
				t.Errorf("saturateUint64ToInt64(%d) produced negative %d", tt.in, got)
			}
		})
	}
}

// TestNewSystemMetricsChecker verifies the constructor wires the gateway,
// allocates the stop channel, and configures the three latency providers.
func TestNewSystemMetricsChecker(t *testing.T) {
	smc := NewSystemMetricsChecker(nil)

	if smc == nil {
		t.Fatal("NewSystemMetricsChecker returned nil")
	}
	if smc.stopCh == nil {
		t.Error("expected stopCh to be allocated")
	}
	if len(smc.latencyProviders) != 3 {
		t.Fatalf("expected 3 latency providers, got %d", len(smc.latencyProviders))
	}

	wantProviders := []LatencyProvider{
		{Name: "Microsoft Azure", Host: "azure.microsoft.com", Icon: "microsoft"},
		{Name: "Google Cloud", Host: "cloud.google.com", Icon: "google"},
		{Name: "Cloudflare", Host: "1.1.1.1", Icon: "cloudflare"},
	}
	for i, want := range wantProviders {
		got := smc.latencyProviders[i]
		if got.Name != want.Name || got.Host != want.Host || got.Icon != want.Icon {
			t.Errorf("provider[%d] = %+v, want %+v", i, got, want)
		}
		// Latency should default to zero (not yet measured).
		if got.Latency != 0 {
			t.Errorf("provider[%d] Latency = %v, want 0", i, got.Latency)
		}
	}
}

// TestUpdateConnectedAgents verifies the setter stores the value behind its mutex.
func TestUpdateConnectedAgents(t *testing.T) {
	tests := []struct {
		name  string
		count int
	}{
		{"zero", 0},
		{"positive", 17},
		{"large", 100000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			smc := NewSystemMetricsChecker(nil)
			smc.UpdateConnectedAgents(tt.count)

			smc.connectedAgentsMu.RLock()
			got := smc.connectedAgents
			smc.connectedAgentsMu.RUnlock()

			if got != tt.count {
				t.Errorf("connectedAgents = %d, want %d", got, tt.count)
			}
		})
	}
}

// TestGetCPUUsagePercentCachedPath verifies that a call within
// minCPUSampleInterval of the previous sample returns the cached value
// WITHOUT recomputing (so it never touches /proc/stat in the test).
func TestGetCPUUsagePercentCachedPath(t *testing.T) {
	tests := []struct {
		name     string
		cached   float64
		sampleAt time.Time
		want     float64
	}{
		{"recent_sample_returns_cache", 42.5, time.Now(), 42.5},
		{"recent_zero_cache", 0, time.Now(), 0},
		{"just_under_interval", 88.8, time.Now().Add(-(minCPUSampleInterval - 100*time.Millisecond)), 88.8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			smc := &SystemMetricsChecker{
				cachedCPUPercent: tt.cached,
				lastCPUSampleAt:  tt.sampleAt,
				// Non-zero total so the first-sample branch is not taken if
				// the cache check were (incorrectly) skipped.
				lastCPUStats: cpuStats{total: 1000, busy: 100},
			}
			got := smc.getCPUUsagePercent()
			if got != tt.want {
				t.Errorf("getCPUUsagePercent() = %v, want cached %v", got, tt.want)
			}
		})
	}
}

// TestGetCPUUsagePercentFirstSample verifies that the very first sample
// (lastCPUStats.total == 0 and a stale/zero lastCPUSampleAt) records a
// baseline and reports 0% regardless of the live /proc/stat contents.
func TestGetCPUUsagePercentFirstSample(t *testing.T) {
	smc := &SystemMetricsChecker{
		// Zero value: lastCPUSampleAt is the zero time, so the cache
		// guard (which requires !IsZero) is bypassed and a real sample
		// is taken; lastCPUStats.total == 0 triggers the baseline branch.
	}

	got := smc.getCPUUsagePercent()
	if got != 0 {
		t.Errorf("first-sample getCPUUsagePercent() = %v, want 0", got)
	}

	// Baseline must now be recorded so a subsequent (cached) call is stable.
	if smc.lastCPUSampleAt.IsZero() {
		t.Error("expected lastCPUSampleAt to be set after first sample")
	}

	// Immediately calling again is within minCPUSampleInterval, so it must
	// return the cached value (still 0) without panicking.
	got2 := smc.getCPUUsagePercent()
	if got2 != 0 {
		t.Errorf("cached follow-up getCPUUsagePercent() = %v, want 0", got2)
	}
}

// TestGetCPUUsagePercentClampingInvariant documents the clamping contract of
// the percentage calculation: values are bounded to [0, 100]. We cannot inject
// arbitrary /proc/stat deltas, so this asserts the invariant on the live
// computed result of a fresh (non-cached) sample.
func TestGetCPUUsagePercentClampingInvariant(t *testing.T) {
	smc := &SystemMetricsChecker{
		// Seed a non-zero baseline far in the past so the cache guard is
		// bypassed and a fresh delta is computed against live /proc/stat.
		lastCPUStats:    cpuStats{user: 1, total: 1000, busy: 1},
		lastCPUSampleAt: time.Now().Add(-2 * minCPUSampleInterval),
	}

	got := smc.getCPUUsagePercent()
	if got < 0 || got > 100 {
		t.Errorf("getCPUUsagePercent() = %v, must be within [0, 100]", got)
	}
}

// TestMinCPUSampleIntervalConstant pins the documented sample interval so an
// accidental change to the noise-suppression window is caught.
func TestMinCPUSampleIntervalConstant(t *testing.T) {
	if minCPUSampleInterval != 1*time.Second {
		t.Errorf("minCPUSampleInterval = %v, want 1s", minCPUSampleInterval)
	}
}
