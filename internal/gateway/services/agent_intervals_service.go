package services

import (
	"fmt"
	"strings"
	"time"
)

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

// AgentIntervalBound is the accepted range for one interval field. The upper
// limits follow the gateway's freshness windows (current metrics: 2 min, VPN:
// 3 min, Shield connections: 5 min); a slower cadence would make sites look
// empty or disconnected. A non-positive value would panic the agent's tickers.
type AgentIntervalBound struct {
	Field string
	Min   time.Duration
	Max   time.Duration
}

// AgentIntervalBounds lists the accepted range per field, in UI order.
var AgentIntervalBounds = []AgentIntervalBound{
	{"metrics_collection_interval", time.Second, time.Minute},
	{"vpn_monitor_interval", time.Second, time.Minute},
	{"vpn_traffic_metrics_interval", 10 * time.Second, 2 * time.Minute},
	{"overlay_health_check_interval", 30 * time.Second, 5 * time.Minute},
	{"crowdsec_report_interval", time.Minute, time.Hour},
	{"firewall_drift_check_interval", 10 * time.Second, time.Hour},
}

// fieldValue returns the configured string for a bound's field.
func (c AgentIntervalsConfig) fieldValue(field string) string {
	switch field {
	case "metrics_collection_interval":
		return c.MetricsCollectionInterval
	case "vpn_monitor_interval":
		return c.VPNMonitorInterval
	case "vpn_traffic_metrics_interval":
		return c.VPNTrafficMetricsInterval
	case "overlay_health_check_interval":
		return c.OverlayHealthCheckInterval
	case "crowdsec_report_interval":
		return c.CrowdSecReportInterval
	case "firewall_drift_check_interval":
		return c.FirewallDriftCheckInterval
	}
	return ""
}

// ValidateAgentIntervals checks every field for Go duration syntax and range.
func ValidateAgentIntervals(c AgentIntervalsConfig) error {
	for _, b := range AgentIntervalBounds {
		raw := strings.TrimSpace(c.fieldValue(b.Field))
		d, err := time.ParseDuration(raw)
		if raw == "" || err != nil {
			return fmt.Errorf("%s: %q is not a duration (use e.g. 30s, 5m)", b.Field, raw)
		}
		if d < b.Min || d > b.Max {
			return fmt.Errorf("%s: %s is outside the allowed range %s to %s", b.Field, raw, b.Min, b.Max)
		}
	}
	return nil
}
