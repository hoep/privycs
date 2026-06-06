package services

// AgentIntervalsConfig represents an agent's monitoring/report intervals. It is
// the service-layer home for the config the handler reads, writes and pushes to
// the agent.
type AgentIntervalsConfig struct {
	MetricsCollectionInterval  string `json:"metrics_collection_interval"`
	VPNMonitorInterval         string `json:"vpn_monitor_interval"`
	CrowdSecReportInterval     string `json:"crowdsec_report_interval"`
	FirewallDriftCheckInterval string `json:"firewall_drift_check_interval"`
	VPNTrafficMetricsInterval  string `json:"vpn_traffic_metrics_interval"`
	OverlayHealthCheckInterval string `json:"overlay_health_check_interval"`
}

// DefaultAgentIntervals returns the interval config used when an agent has no
// stored row yet. OverlayHealthCheckInterval is deliberately 1m (not 5m) for
// faster exit-failure detection -- this is load-bearing, do not loosen it.
func DefaultAgentIntervals() AgentIntervalsConfig {
	return AgentIntervalsConfig{
		MetricsCollectionInterval:  "2s",
		VPNMonitorInterval:         "2s",
		CrowdSecReportInterval:     "5m",
		FirewallDriftCheckInterval: "30s",
		VPNTrafficMetricsInterval:  "30s",
		OverlayHealthCheckInterval: "1m",
	}
}
