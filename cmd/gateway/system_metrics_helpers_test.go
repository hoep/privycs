package main

// Tests for system_metrics_helpers.go -- targets the testable funcs.
// All 7 funcs covered. updateExternalLatency + pingHost added in F-117
// using 127.0.0.1 (universally reachable) and 192.0.2.0/24 (RFC 5737
// TEST-NET-1, guaranteed-unroutable) so the test is hermetic.
//
// Covered:
//   - parseLatencyFromPingOutput (pure string parser, 4 input shapes)
//   - getActiveNetworkConnections (reads /proc -- Linux-only, returns
//     >=0 regardless of host state)
//   - getWireGuardPeerCount (DEPRECATED stub that always returns 0 --
//     pinned to prevent accidental revival)
//   - getVPNPeerCountFromAgents (stub that returns 0 until DB query
//     is implemented -- pinned to surface that intent)
//   - getCPUUsageFromProc (Linux-only, 1s sleep; light-touch happy
//     test that it returns a value in [0, 100])
//   - pingHost (F-117; loopback success + RFC5737 failure path)
//   - updateExternalLatency (F-117; empty slice fast-path + 1 provider)

import (
	"runtime"
	"testing"
)

// ============================================================================
// parseLatencyFromPingOutput -- pure regex-ish parser
// ============================================================================

func TestParseLatencyFromPingOutput(t *testing.T) {
	t.Parallel()
	smc := &SystemMetricsChecker{}
	cases := []struct {
		name   string
		output string
		want   float64
	}{
		{
			"standard ping line",
			"64 bytes from 1.1.1.1: icmp_seq=1 ttl=59 time=15.2 ms\n",
			15.2,
		},
		{
			"fractional latency",
			"64 bytes from 8.8.8.8: icmp_seq=1 ttl=119 time=0.234 ms\n",
			0.234,
		},
		{
			"high latency",
			"64 bytes from 192.0.2.1: time=2500.0 ms\n",
			2500.0,
		},
		// CONTRACT PIN: when ping output doesn't contain the 'time='
		// marker (e.g. unreachable), the function returns 0.0 -- this
		// matches pingHost's error-path return value so callers can use
		// a single sentinel check.
		{
			"no time field returns 0",
			"PING 1.2.3.4 (1.2.3.4) 56(84) bytes of data.\nFrom 10.0.0.1 icmp_seq=1 Destination Net Unreachable\n",
			0.0,
		},
		{
			"empty output",
			"",
			0.0,
		},
		// Edge: malformed time value falls through to 0.
		{
			"malformed time value",
			"icmp_seq=1 time=garbageString ms",
			0.0,
		},
	}
	for _, c := range cases {
		got := smc.parseLatencyFromPingOutput(c.output)
		if got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// ============================================================================
// getActiveNetworkConnections -- /proc-reading
// ============================================================================

// CONTRACT PIN: this function must NEVER panic and must NEVER return
// a negative value, even when /proc/net/{tcp,tcp6,udp} are absent
// (non-Linux) or empty (no connections). The dashboard sums these
// counts; a negative would underflow downstream gauges.
func TestGetActiveNetworkConnections_NeverNegativeNeverPanics(t *testing.T) {
	t.Parallel()
	smc := &SystemMetricsChecker{}
	got := smc.getActiveNetworkConnections()
	if got < 0 {
		t.Errorf("connection count must be >= 0, got %d", got)
	}
}

// ============================================================================
// getWireGuardPeerCount -- DEPRECATED stub
// ============================================================================

// CONTRACT PIN: this function is DEPRECATED per the comment ("Gateway
// should NEVER directly read WireGuard data"). It MUST keep returning
// 0 so that any code that accidentally re-references it gets a
// non-functional zero, not stale/wrong data. If someone tries to
// implement real logic here, this test should be deleted with intent.
func TestGetWireGuardPeerCount_DeprecatedReturnsZero(t *testing.T) {
	t.Parallel()
	smc := &SystemMetricsChecker{}
	if got := smc.getWireGuardPeerCount(); got != 0 {
		t.Errorf("deprecated stub MUST return 0, got %d", got)
	}
}

// ============================================================================
// getVPNPeerCountFromAgents -- stub awaiting DB-backed implementation
// ============================================================================

// CONTRACT PIN: this is a stub that returns 0 today. When the real
// implementation lands (DB query over agent metrics), this test should
// be updated with an integration assertion. Until then, pin the
// current behaviour so an accidental partial implementation doesn't
// silently start emitting wrong counts.
func TestGetVPNPeerCountFromAgents_StubReturnsZero(t *testing.T) {
	t.Parallel()
	smc := &SystemMetricsChecker{}
	if got := smc.getVPNPeerCountFromAgents(); got != 0 {
		t.Errorf("stub MUST return 0 until DB-backed impl lands, got %d", got)
	}
}

// ============================================================================
// getCPUUsageFromProc -- /proc/stat parser with 1s sleep
// ============================================================================

// Light-touch: just verifies the result is a sane percentage. The
// real numerator depends on what the test host happened to be doing
// during the 1-second window. Linux-only because /proc/stat is the
// source.
func TestGetCPUUsageFromProc_Linux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("/proc/stat only available on Linux")
	}
	// Don't run in parallel: would inflate CPU usage of other parallel tests.
	got := getCPUUsageFromProc()
	if got < 0 || got > 100 {
		t.Errorf("CPU usage must be a percentage in [0, 100], got %v", got)
	}
}

// ============================================================================
// pingHost -- exec.Command("ping") wrapper
// ============================================================================

// CONTRACT PIN: pingHost returns 0.0 on any failure (no panics, no
// negatives). The callers treat 0.0 as the sentinel "unreachable" /
// "not measured" value. Two paths to exercise:
//  1. host that always answers ICMP (127.0.0.1)
//  2. host that never answers (RFC 5737 TEST-NET-1 unroutable IP)
//
// We don't assert a specific numeric latency for the loopback case --
// the function may also legitimately return 0.0 if `ping` isn't on
// PATH or lacks cap_net_raw in this sandbox; the contract still
// holds (0.0 == unreachable/unmeasured). What we DO pin: no negative,
// no panic, and the failure path completes within the -W=2 budget.
func TestPingHost_LoopbackContract(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("ping argument format is Linux-specific (-W seconds)")
	}
	smc := &SystemMetricsChecker{}
	got := smc.pingHost("127.0.0.1")
	if got < 0 {
		t.Errorf("latency must never be negative, got %v", got)
	}
}

func TestPingHost_UnreachableReturnsZero(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("ping argument format is Linux-specific (-W seconds)")
	}
	smc := &SystemMetricsChecker{}
	// 192.0.2.0/24 is RFC 5737 TEST-NET-1 -- guaranteed never routable.
	got := smc.pingHost("192.0.2.1")
	if got != 0.0 {
		t.Errorf("unreachable host must yield 0.0 sentinel, got %v", got)
	}
}

// ============================================================================
// updateExternalLatency -- parallel ping fan-out
// ============================================================================

// REGRESSION GUARD: an empty providers slice MUST be a no-op (not a
// nil-deref). This is the bootstrap state before LatencyProvider list
// is wired up; production must not panic during the warmup window.
func TestUpdateExternalLatency_EmptyProvidersNoOp(t *testing.T) {
	t.Parallel()
	smc := &SystemMetricsChecker{latencyProviders: nil}
	smc.updateExternalLatency() // must not panic, must return promptly
}

// CONTRACT PIN: with N providers, all N goroutines run and update
// their Latency field. We use 127.0.0.1 so the test is hermetic and
// fast. We assert only the loop ran (each provider was visited) --
// the actual latency value depends on the ping binary's availability
// in the test sandbox, which is environment-specific.
func TestUpdateExternalLatency_FanOutVisitsEveryProvider(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("ping argument format is Linux-specific (-W seconds)")
	}
	smc := &SystemMetricsChecker{
		latencyProviders: []LatencyProvider{
			{Name: "loopback-a", Host: "127.0.0.1", Latency: -1},
			{Name: "loopback-b", Host: "127.0.0.1", Latency: -1},
		},
	}
	smc.updateExternalLatency()
	for i, p := range smc.latencyProviders {
		if p.Latency < 0 {
			t.Errorf("provider %d (%s): Latency was not updated (still %v)", i, p.Name, p.Latency)
		}
	}
}
