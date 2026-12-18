package services

import "testing"

func TestDefaultAgentIntervals(t *testing.T) {
	d := DefaultAgentIntervals()

	want := map[string]string{
		"MetricsCollectionInterval":  "2s",
		"VPNMonitorInterval":         "2s",
		"CrowdSecReportInterval":     "5m",
		"FirewallDriftCheckInterval": "30s",
		"VPNTrafficMetricsInterval":  "30s",
		"OverlayHealthCheckInterval": "1m",
	}
	got := map[string]string{
		"MetricsCollectionInterval":  d.MetricsCollectionInterval,
		"VPNMonitorInterval":         d.VPNMonitorInterval,
		"CrowdSecReportInterval":     d.CrowdSecReportInterval,
		"FirewallDriftCheckInterval": d.FirewallDriftCheckInterval,
		"VPNTrafficMetricsInterval":  d.VPNTrafficMetricsInterval,
		"OverlayHealthCheckInterval": d.OverlayHealthCheckInterval,
	}
	for field, w := range want {
		if got[field] != w {
			t.Errorf("%s = %q, want %q", field, got[field], w)
		}
	}

	// Load-bearing: overlay health check is 1m for fast exit-failure detection.
	if d.OverlayHealthCheckInterval != "1m" {
		t.Errorf("OverlayHealthCheckInterval = %q, want 1m (fast exit-failure detection)", d.OverlayHealthCheckInterval)
	}
}

// The defaults must pass the gateway's own validation, and the boundaries are
// inclusive.
func TestValidateAgentIntervals(t *testing.T) {
	if err := ValidateAgentIntervals(DefaultAgentIntervals()); err != nil {
		t.Fatalf("defaults rejected: %v", err)
	}
	edge := AgentIntervalsConfig{
		MetricsCollectionInterval:  "1m",
		VPNMonitorInterval:         "1s",
		VPNTrafficMetricsInterval:  "2m",
		OverlayHealthCheckInterval: "30s",
		CrowdSecReportInterval:     "1h",
		FirewallDriftCheckInterval: "10s",
	}
	if err := ValidateAgentIntervals(edge); err != nil {
		t.Fatalf("inclusive bounds rejected: %v", err)
	}
	for _, bad := range []func(*AgentIntervalsConfig){
		func(c *AgentIntervalsConfig) { c.MetricsCollectionInterval = "" },
		func(c *AgentIntervalsConfig) { c.MetricsCollectionInterval = "0s" },
		func(c *AgentIntervalsConfig) { c.VPNMonitorInterval = "-5s" },
		func(c *AgentIntervalsConfig) { c.VPNTrafficMetricsInterval = "9s" },
		func(c *AgentIntervalsConfig) { c.OverlayHealthCheckInterval = "6m" },
		func(c *AgentIntervalsConfig) { c.CrowdSecReportInterval = "2h" },
		func(c *AgentIntervalsConfig) { c.FirewallDriftCheckInterval = "abc" },
	} {
		c := DefaultAgentIntervals()
		bad(&c)
		if err := ValidateAgentIntervals(c); err == nil {
			t.Errorf("invalid config accepted: %+v", c)
		}
	}
}
