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
