package main

import (
	"os/exec"
	"testing"
	"time"
)

func TestAgentIntervalOrDefault(t *testing.T) {
	const def, minD, maxD = 30 * time.Second, 10 * time.Second, 2 * time.Minute
	cases := []struct {
		raw  string
		want time.Duration
	}{
		{"", def},
		{"abc", def},
		{"0s", def},
		{"-5s", def},
		{"1ns", def},
		{"5s", def},  // below min
		{"10m", def}, // above max
		{"10s", 10 * time.Second},
		{"2m", 2 * time.Minute},
		{"45s", 45 * time.Second},
	}
	for _, tc := range cases {
		if got := agentIntervalOrDefault("vpn_traffic_metrics_interval", tc.raw, def, minD, maxD); got != tc.want {
			t.Errorf("%q -> %v, want %v", tc.raw, got, tc.want)
		}
	}
}

// A zero or negative interval from the gateway used to reach Ticker.Reset,
// which panics; the agent then crashed on every reconnect with the same value.
func TestHandleSystemConfigNonPositiveIntervalsDoNotPanic(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- constant no-op stub; keeps applyDNSEnforcement off the host
		return exec.Command("true")
	}

	mc := &WSMetricsCollector{collectTicker: time.NewTicker(time.Hour), vpnTicker: time.NewTicker(time.Hour)}
	t.Cleanup(mc.collectTicker.Stop)
	t.Cleanup(mc.vpnTicker.Stop)
	w := &WebSocketAgent{metricsCollector: mc}

	w.handleSystemConfig(GatewayMessage{Data: map[string]interface{}{
		"metrics_collection_interval":   "0s",
		"vpn_monitor_interval":          "-5s",
		"crowdsec_report_interval":      "0s",
		"firewall_drift_check_interval": "-1m",
		"vpn_traffic_metrics_interval":  "0s",
		"overlay_health_check_interval": "0s",
		"dns_enforcement_mode":          "",
	}})

	rc := w.runtimeConfig
	if rc.MetricsCollectionInterval != 2*time.Second || rc.VPNMonitorInterval != 2*time.Second ||
		rc.CrowdSecReportInterval != 5*time.Minute || rc.FirewallDriftCheckInterval != 30*time.Second ||
		rc.VPNTrafficMetricsInterval != 30*time.Second || rc.OverlayHealthCheckInterval != time.Minute { // overlay: the gateway default, 1m
		t.Fatalf("non-positive intervals not replaced by defaults: %+v", *rc)
	}
}

// The drift loop starts before the gateway config arrives; it must pick up a
// later firewall_drift_check_interval on the next tick and ignore bad values.
func TestFollowFirewallDriftInterval(t *testing.T) {
	w := &WebSocketAgent{runtimeConfig: &AgentRuntimeConfig{FirewallDriftCheckInterval: 30 * time.Second}}
	ticker := time.NewTicker(time.Hour)
	t.Cleanup(ticker.Stop)

	if got := w.followFirewallDriftInterval(ticker, 30*time.Second); got != 30*time.Second {
		t.Fatalf("unchanged interval -> %v", got)
	}
	w.runtimeConfig.FirewallDriftCheckInterval = 2 * time.Minute
	if got := w.followFirewallDriftInterval(ticker, 30*time.Second); got != 2*time.Minute {
		t.Fatalf("changed interval -> %v, want 2m", got)
	}
	w.runtimeConfig.FirewallDriftCheckInterval = 0
	if got := w.followFirewallDriftInterval(ticker, 2*time.Minute); got != 2*time.Minute {
		t.Fatalf("zero interval must be ignored, got %v", got)
	}
}
