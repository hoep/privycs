package main

import (
	"strings"
	"testing"
	"time"
)

func TestObservedSiteLevel(t *testing.T) {
	cases := []struct {
		v, warn, crit float64
		want          int
	}{
		{50, 90, 95, siteLevelOK},
		{90, 90, 95, siteLevelWarning},
		{97, 90, 95, siteLevelCritical},
		{500, 200, 0, siteLevelWarning}, // no critical level (latency)
		{10, 0, 0, siteLevelOK},         // threshold 0 is not used
	}
	for _, c := range cases {
		if got := observedSiteLevel(c.v, c.warn, c.crit); got != c.want {
			t.Errorf("observedSiteLevel(%v, %v, %v) = %d, want %d", c.v, c.warn, c.crit, got, c.want)
		}
	}
}

// A level is reported only after it held for the sustain count; a short
// spike is not; the all-clear follows after the same number of calm checks.
func TestNextSiteMetricState(t *testing.T) {
	var st siteMetricState
	run := func(levels ...int) []siteMetricAction {
		var out []siteMetricAction
		for _, l := range levels {
			var a siteMetricAction
			st, a = nextSiteMetricState(st, l, 3)
			out = append(out, a)
		}
		return out
	}
	if got := run(1, 1, 0); got[0]+got[1]+got[2] != siteActionNone || st.level != siteLevelOK {
		t.Fatalf("a two-check spike must not alert: %v level %d", got, st.level)
	}
	if got := run(1, 2, 2); got[2] != siteActionAlarm || st.level != siteLevelWarning {
		t.Fatalf("3 checks at warning or above must alert at warning: %v level %d", got, st.level)
	}
	if got := run(2, 2, 2); got[2] != siteActionAlarm || st.level != siteLevelCritical {
		t.Fatalf("then 3 checks at critical must alert at critical: %v level %d", got, st.level)
	}
	if got := run(1, 1, 1, 1); got[3] != siteActionNone || st.level != siteLevelCritical {
		t.Fatalf("a drop to warning is not reported: %v level %d", got, st.level)
	}
	if got := run(0, 0, 1, 0, 0, 0); got[5] != siteActionRecover || st.level != siteLevelOK {
		t.Fatalf("the all-clear needs 3 calm checks in a row: %v level %d", got, st.level)
	}
}

func TestSiteHealthTrackerEvaluate(t *testing.T) {
	cfg := DefaultHealthMonitorConfig()
	var tr siteHealthTracker
	hot := siteHealthSample{AgentID: "a1", Hostname: "branch", HasSystem: true, CPU: 97, Memory: 10, Disk: 10,
		HasLatency: true, LatencyMs: 20, PacketLoss: 0}
	var events []NotificationEvent
	for i := 0; i < siteHealthSustainChecks; i++ {
		events = tr.evaluate([]siteHealthSample{hot}, cfg)
	}
	if len(events) != 1 || events[0].Type != EventHighCPUUsage || events[0].Severity != SeverityCritical ||
		events[0].SourceID != "a1" || !strings.Contains(events[0].Message, "branch") {
		t.Fatalf("expected one critical CPU alarm for branch, got %+v", events)
	}
	// A site without a sample (disconnected) keeps its state.
	if ev := tr.evaluate(nil, cfg); len(ev) != 0 {
		t.Fatalf("no samples, no events: %+v", ev)
	}
	calm := hot
	calm.CPU = 5
	for i := 0; i < siteHealthSustainChecks; i++ {
		events = tr.evaluate([]siteHealthSample{calm}, cfg)
	}
	if len(events) != 1 || events[0].Type != EventHighCPUUsageResolved || events[0].Severity != SeveritySuccess {
		t.Fatalf("expected the CPU all-clear, got %+v", events)
	}
	// Connection quality: latency and packet loss have one level.
	slow := calm
	slow.LatencyMs, slow.PacketLoss = 450, 30
	for i := 0; i < siteHealthSustainChecks; i++ {
		events = tr.evaluate([]siteHealthSample{slow}, cfg)
	}
	types := map[NotificationEventType]NotificationSeverity{}
	for _, e := range events {
		types[e.Type] = e.Severity
	}
	if types[EventVPNHighLatency] != SeverityWarning || types[EventVPNPacketLoss] != SeverityWarning || len(types) != 2 {
		t.Fatalf("expected latency and packet loss warnings, got %+v", types)
	}
}

func TestAgentSiteHealthSample(t *testing.T) {
	a := &AgentConnection{ID: "a1", Hostname: "h1",
		SystemMetrics: map[string]interface{}{"cpu_usage": 12.5, "memory_usage": 40.0, "disk_usage": 70.0},
		LatestMetrics: map[string]interface{}{"site_latency": SiteGatewayLatencyMessage{LatencyMS: 33, PacketLossPercent: 2}},
	}
	s := a.siteHealthSample()
	if !s.HasSystem || s.CPU != 12.5 || s.Memory != 40 || s.Disk != 70 || !s.HasLatency || s.LatencyMs != 33 || s.PacketLoss != 2 {
		t.Fatalf("sample: %+v", s)
	}
	// Incomplete system values are left out rather than read as 0.
	a.SystemMetrics = map[string]interface{}{"cpu_usage": 12.5}
	a.LatestMetrics = nil
	if s := a.siteHealthSample(); s.HasSystem || s.HasLatency {
		t.Fatalf("incomplete values must be left out: %+v", s)
	}
}

func TestCertificateExpiryStage(t *testing.T) {
	if s := certificateExpiryStage(20, false, 7); s != "warning" {
		t.Errorf("20 days: %s", s)
	}
	if s := certificateExpiryStage(7, false, 7); s != "critical" {
		t.Errorf("7 days: %s", s)
	}
	if s := certificateExpiryStage(-1, true, 7); s != "expired" {
		t.Errorf("expired: %s", s)
	}
}

// Stale metrics are reported after the configured number of checks in a row.
func TestCheckVPNMetrics_FailureCount(t *testing.T) {
	h := NewHealthMonitor(nil, NewNotificationDispatcher(nil, nil, nil, nil, nil, nil), DefaultHealthMonitorConfig())
	h.config.VPNMetricsFailureCount = 3
	now := time.Now()
	h.agentLastSeen["a1"] = now
	h.metricsLastSeen["a1"] = now.Add(-time.Hour)
	for i := 1; i <= 2; i++ {
		h.checkVPNMetrics()
		if h.alertedMetrics["a1"] {
			t.Fatalf("reported after %d checks, want 3", i)
		}
	}
	h.checkVPNMetrics()
	if !h.alertedMetrics["a1"] {
		t.Fatal("not reported after 3 stale checks")
	}
	// Fresh metrics reset the count.
	h.metricsLastSeen["a1"] = time.Now()
	h.checkVPNMetrics()
	if h.staleChecks["a1"] != 0 {
		t.Fatalf("stale count not reset: %d", h.staleChecks["a1"])
	}
}
