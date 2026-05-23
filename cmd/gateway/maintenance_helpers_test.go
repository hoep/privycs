package main

import (
	"testing"
	"time"
)

// TestCheckValidIdentifier pins the SQL identifier regex used by the
// maintenance and migration helpers. The function was converted from
// a panic-on-failure assertion to an error-returning check in the
// Production-Readiness Iteration 2 rollout (finding P2-2). These
// tests capture the exact set of legitimate names used by the current
// in-tree callers so that any future regex tightening that would
// reject one of them fails CI instead of silently breaking the
// maintenance worker or migration service at runtime.
func TestCheckValidIdentifier(t *testing.T) {
	// All of these are passed by current callers (hardcoded literals
	// from slices in analyzeAllTables, migrateWireguard, etc.). Any
	// test failure here means a live call site is now rejected.
	validNames := []string{
		// Maintenance tier table names
		"network_metrics_1min",
		"network_metrics_5min",
		"network_metrics_hourly",
		"network_metrics_daily",
		"wireguard_metrics_1min",
		"system_metrics_5min",
		"peer_traffic_metrics_hourly",
		"crowdsec_metrics_daily",
		"server_metrics_1min",
		"site_gateway_latency_hourly",
		"openvpn_traffic_metrics_5min",
		"ipsec_traffic_metrics_daily",
		// Time-column names returned by getTimeColumnForTable
		"time",
		"timestamp",
		// Interface-migration table names
		"wireguard_interfaces",
		"openvpn_interfaces",
		"ipsec_interfaces",
		// Interface-migration column names
		"post_up",
		"post_down",
		"pre_down",
		"pre_up",
		// Schema-qualified form (the regex explicitly allows dots)
		"public.wireguard_interfaces",
	}
	for _, name := range validNames {
		if err := checkValidIdentifier(name); err != nil {
			t.Errorf("checkValidIdentifier(%q) unexpectedly returned error: %v", name, err)
		}
	}
}

// TestCheckValidIdentifier_Rejects pins the set of patterns that must
// never be accepted as valid SQL identifiers. If any of these starts
// passing the regex the defence-in-depth guarantee is weakened and
// that is a serious CI failure.
func TestCheckValidIdentifier_Rejects(t *testing.T) {
	invalidNames := []string{
		// SQL injection attempts
		"users; DROP TABLE users--",
		"users' OR '1'='1",
		"\"; DELETE FROM users WHERE 1=1; --",
		// Leading digit or symbol (not a valid identifier start)
		"1table",
		".leading_dot",
		// Whitespace
		"name with space",
		"name\twith\ttab",
		"name\nwith\nnewline",
		// Empty string
		"",
		// Shell-relevant metacharacters
		"name$(ls)",
		"name`whoami`",
		"name;rm",
		"name|cat",
		// Path-traversal shapes
		"../../../etc/passwd",
		// Unicode (current regex is ASCII-only by design)
		"tábelle",
	}
	for _, name := range invalidNames {
		if err := checkValidIdentifier(name); err == nil {
			t.Errorf("checkValidIdentifier(%q) unexpectedly accepted the value (no error)", name)
		}
	}
}

// ============================================================================
// calculateOverallHealth -- (g *Gateway) method, takes no DB args
// ============================================================================

// CONTRACT PIN: when worker is disabled, the function returns
// ("disabled", explanation) regardless of tier states. The dashboard
// uses this exact tuple to render the "Worker is off" banner; a
// regression here would mis-render a healthy state for a disabled
// worker as enabled.
func TestCalculateOverallHealth_DisabledShortCircuits(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	status, msg := g.calculateOverallHealth([]TierStatus{
		{Status: "critical"}, {Status: "warning"},
	}, false /*enabled*/)
	if status != "disabled" {
		t.Errorf("status = %q want 'disabled'", status)
	}
	if msg == "" {
		t.Error("message should be non-empty even when disabled")
	}
}

func TestCalculateOverallHealth_AllHealthy(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	status, msg := g.calculateOverallHealth([]TierStatus{
		{Status: "healthy"}, {Status: "healthy"},
	}, true)
	if status != "healthy" {
		t.Errorf("status = %q want 'healthy'", status)
	}
	if msg != "" {
		t.Errorf("healthy message should be empty, got %q", msg)
	}
}

func TestCalculateOverallHealth_CriticalDominatesWarning(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// CONTRACT PIN: any critical tier produces 'critical' even if there
	// are also warnings -- worst-case wins.
	status, msg := g.calculateOverallHealth([]TierStatus{
		{Status: "warning"}, {Status: "critical"}, {Status: "healthy"},
	}, true)
	if status != "critical" {
		t.Errorf("status = %q want 'critical'", status)
	}
	if msg == "" {
		t.Error("critical message should be non-empty")
	}
}

func TestCalculateOverallHealth_WarningWithoutCritical(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	status, msg := g.calculateOverallHealth([]TierStatus{
		{Status: "warning"}, {Status: "healthy"},
	}, true)
	if status != "degraded" {
		t.Errorf("status = %q want 'degraded'", status)
	}
	if msg == "" {
		t.Error("degraded message should be non-empty")
	}
}

func TestCalculateOverallHealth_EmptyTiersIsHealthy(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// No tiers and enabled -> healthy (nothing wrong to report).
	status, _ := g.calculateOverallHealth([]TierStatus{}, true)
	if status != "healthy" {
		t.Errorf("empty tiers should be healthy, got %q", status)
	}
}

// ============================================================================
// getTimeColumnForTable -- 3-branch table-name dispatch
// ============================================================================

// CONTRACT PIN: server_metrics_* uses 'timestamp' (not 'time') because
// the timeseries adapter inherited the column name from its source
// schema. site_gateway_latency also uses 'timestamp' for raw data. A
// regression to plain 'time' would break the COUNT-DISTINCT query in
// getActualPoints and silently report 0 data points -> false 'critical'
// alerts in the dashboard.
func TestGetTimeColumnForTable(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"server_metrics_1min":          "timestamp",
		"server_metrics_5min":          "timestamp",
		"server_metrics_hourly":        "timestamp",
		"server_metrics_daily":         "timestamp",
		"site_gateway_latency":         "timestamp",
		"site_gateway_latency_1min":    "time", // aggregated uses 'time'
		"network_metrics_1min":         "time",
		"wireguard_metrics_5min":       "time",
		"crowdsec_metrics_hourly":      "time",
		"peer_traffic_metrics_daily":   "time",
		"openvpn_traffic_metrics_5min": "time",
		"ipsec_traffic_metrics_daily":  "time",
		"":                             "time", // empty defaults to 'time'
	}
	for in, want := range cases {
		got := getTimeColumnForTable(in)
		if got != want {
			t.Errorf("getTimeColumnForTable(%q) = %q want %q", in, got, want)
		}
	}
}

// ============================================================================
// getSourceTableForTarget -- aggregation-tier chain lookup
// ============================================================================

func TestGetSourceTableForTarget(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		// Network metrics: 1min sources from raw timeseries.
		"network_metrics_1min":   "network_metrics_timeseries",
		"network_metrics_5min":   "network_metrics_1min",
		"network_metrics_hourly": "network_metrics_5min",
		"network_metrics_daily":  "network_metrics_hourly",
		// WireGuard tier chain.
		"wireguard_metrics_1min":   "wireguard_metrics_timeseries",
		"wireguard_metrics_5min":   "wireguard_metrics_1min",
		"wireguard_metrics_hourly": "wireguard_metrics_5min",
		"wireguard_metrics_daily":  "wireguard_metrics_hourly",
		// CONTRACT PIN: CrowdSec 1min sources from 'crowdsec_metrics'
		// (NOT crowdsec_metrics_timeseries). A drift here would break
		// backfill jobs silently.
		"crowdsec_metrics_1min": "crowdsec_metrics",
		// Server metrics chain.
		"server_metrics_1min": "server_metrics_timeseries",
		// Site Gateway Latency: raw source is bare site_gateway_latency.
		"site_gateway_latency_1min": "site_gateway_latency",
		// OpenVPN traffic.
		"openvpn_traffic_metrics_1min": "openvpn_traffic_timeseries",
		// IPSec traffic.
		"ipsec_traffic_metrics_1min": "ipsec_traffic_timeseries",
		// Unknown target -> empty string (caller handles gracefully).
		"unknown_table": "",
		"":              "",
	}
	for target, wantSrc := range cases {
		got := getSourceTableForTarget(target)
		if got != wantSrc {
			t.Errorf("getSourceTableForTarget(%q) = %q want %q", target, got, wantSrc)
		}
	}
}

// ============================================================================
// calculateAnalysisStart -- 4-branch interval-aware truncation (boost to 100%%)
// ============================================================================

func TestCalculateAnalysisStart_DailyTruncation(t *testing.T) {
	t.Parallel()
	firstTime := time.Now().Add(-48 * time.Hour) // older than 24h window
	got := calculateAnalysisStart(firstTime, 24*time.Hour)
	// Daily interval truncates to start of day.
	if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 {
		t.Errorf("daily truncation should zero out H/M/S, got %v", got)
	}
}

func TestCalculateAnalysisStart_HourlyTruncation(t *testing.T) {
	t.Parallel()
	firstTime := time.Now().Add(-48 * time.Hour)
	got := calculateAnalysisStart(firstTime, time.Hour)
	if got.Minute() != 0 || got.Second() != 0 {
		t.Errorf("hourly truncation should zero out M/S, got %v", got)
	}
}

func TestCalculateAnalysisStart_5MinuteTruncation(t *testing.T) {
	t.Parallel()
	firstTime := time.Now().Add(-48 * time.Hour)
	got := calculateAnalysisStart(firstTime, 5*time.Minute)
	if got.Second() != 0 {
		t.Errorf("5min truncation should zero out S, got %v", got)
	}
}

func TestCalculateAnalysisStart_1MinuteTruncation(t *testing.T) {
	t.Parallel()
	firstTime := time.Now().Add(-48 * time.Hour)
	got := calculateAnalysisStart(firstTime, time.Minute)
	if got.Second() != 0 {
		t.Errorf("1min truncation should zero out S, got %v", got)
	}
}

// CONTRACT PIN: if the requested 24h window starts BEFORE the table's
// first row, the analysis start is clamped to firstTime instead of
// going further back into a known-empty region (which would inflate
// expectedPoints and tank the completeness ratio).
func TestCalculateAnalysisStart_ClampsToFirstTime(t *testing.T) {
	t.Parallel()
	// firstTime is JUST 1 hour ago -- newer than the 24h window. The
	// computed analysisStart must be clamped UP to firstTime.
	firstTime := time.Now().Add(-1 * time.Hour)
	got := calculateAnalysisStart(firstTime, time.Hour)
	if got.Before(firstTime) {
		t.Errorf("analysisStart %v should be clamped to firstTime %v", got, firstTime)
	}
	// Tolerance: allow a few seconds of clock-drift between Now()s.
	delta := got.Sub(firstTime)
	if delta < 0 {
		delta = -delta
	}
	if delta > time.Second {
		t.Errorf("clamp should be exact, got delta %v", delta)
	}
}

// ============================================================================
// calculateExpectedPoints (boost to 100%%)
// ============================================================================

func TestCalculateExpectedPoints_5IntervalsElapsed(t *testing.T) {
	t.Parallel()
	// startTime exactly 5 hours ago. Contract: 5 complete intervals
	// have elapsed.
	now := time.Now()
	startTime := now.Add(-5 * time.Hour)
	got := calculateExpectedPoints(startTime, time.Hour)
	// Tolerance: timing in tests can drift +/-1. Accept 5 or 4.
	if got != 5 && got != 4 {
		t.Errorf("expected ~5 complete hours, got %d", got)
	}
}

func TestCalculateExpectedPoints_PartialCurrentInterval(t *testing.T) {
	t.Parallel()
	// 5.5 intervals: 5 complete + a half-elapsed 6th. The contract is
	// "don't count the in-progress interval".
	startTime := time.Now().Add(-5*time.Hour - 30*time.Minute)
	got := calculateExpectedPoints(startTime, time.Hour)
	if got != 5 {
		t.Errorf("partial interval should NOT be counted, got %d", got)
	}
}

func TestCalculateExpectedPoints_FreshStart(t *testing.T) {
	t.Parallel()
	// startTime in the very recent past -- less than one interval elapsed.
	startTime := time.Now().Add(-30 * time.Second)
	got := calculateExpectedPoints(startTime, time.Hour)
	if got != 0 {
		t.Errorf("less than one interval elapsed should be 0, got %d", got)
	}
}

// ============================================================================
// formatDuration -- 4-branch duration humaniser
// ============================================================================

// formatDuration is already covered by TestFormatDuration in
// maintenance_test.go.
