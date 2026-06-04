package services

import (
	"fmt"
	"strings"
	"time"
)

// Metrics-maintenance pure helpers, extracted from cmd/gateway's
// maintenance_helpers.go. Pure (string maps + duration formatting + table-health
// classification). The DB-bound maintenance routines that call these stay in
// cmd/gateway.

// GetTimeColumnForTable returns the time-column name for a metrics table:
// server_metrics_* and the raw site_gateway_latency table use "timestamp";
// everything else uses "time".
func GetTimeColumnForTable(tableName string) string {
	// server_metrics tables use timestamp column
	if strings.HasPrefix(tableName, "server_metrics_") {
		return "timestamp"
	}
	// site_gateway_latency raw table uses timestamp, aggregated use time
	if tableName == "site_gateway_latency" {
		return "timestamp"
	}
	// All other tables use time column
	return "time"
}

// DetermineTableStatus classifies a metrics table's health from its
// completeness percentage and gap count: healthy (>=95% and no gaps),
// warning (>=80% AND <=3 gaps), otherwise critical.
func DetermineTableStatus(completeness float64, gapCount int) string {
	if completeness >= 95 && gapCount == 0 {
		return "healthy"
	}
	// A table is only "warning" if it is BOTH reasonably complete AND has few
	// gaps. The previous `||` made gapCount irrelevant whenever completeness was
	// >= 80 (a 90%-complete table with 10 gaps wrongly reported "warning"); the
	// "critical_many_gaps" test case pins this as critical.
	if completeness >= 80 && gapCount <= 3 {
		return "warning"
	}
	return "critical"
}

// GetSourceTableForTarget returns the source table a given aggregation target
// rolls up from (e.g. network_metrics_5min <- network_metrics_1min). Returns
// "" for an unknown target.
func GetSourceTableForTarget(targetTable string) string {
	sourceMapping := map[string]string{
		// Network metrics
		"network_metrics_1min":   "network_metrics_timeseries",
		"network_metrics_5min":   "network_metrics_1min",
		"network_metrics_hourly": "network_metrics_5min",
		"network_metrics_daily":  "network_metrics_hourly",

		// WireGuard metrics
		"wireguard_metrics_1min":   "wireguard_metrics_timeseries",
		"wireguard_metrics_5min":   "wireguard_metrics_1min",
		"wireguard_metrics_hourly": "wireguard_metrics_5min",
		"wireguard_metrics_daily":  "wireguard_metrics_hourly",

		// System metrics
		"system_metrics_1min":   "system_metrics_timeseries",
		"system_metrics_5min":   "system_metrics_1min",
		"system_metrics_hourly": "system_metrics_5min",
		"system_metrics_daily":  "system_metrics_hourly",

		// Peer traffic metrics
		"peer_traffic_metrics_1min":   "peer_traffic_metrics_timeseries",
		"peer_traffic_metrics_5min":   "peer_traffic_metrics_1min",
		"peer_traffic_metrics_hourly": "peer_traffic_metrics_5min",
		"peer_traffic_metrics_daily":  "peer_traffic_metrics_hourly",

		// CrowdSec metrics (source is crowdsec_metrics, not crowdsec_metrics_timeseries)
		"crowdsec_metrics_1min":   "crowdsec_metrics",
		"crowdsec_metrics_5min":   "crowdsec_metrics_1min",
		"crowdsec_metrics_hourly": "crowdsec_metrics_5min",
		"crowdsec_metrics_daily":  "crowdsec_metrics_hourly",

		// Server metrics (uses timestamp column instead of time!)
		"server_metrics_1min":   "server_metrics_timeseries",
		"server_metrics_5min":   "server_metrics_1min",
		"server_metrics_hourly": "server_metrics_5min",
		"server_metrics_daily":  "server_metrics_hourly",

		// Site Gateway Latency (uses timestamp for raw, time for aggregated)
		"site_gateway_latency_1min":   "site_gateway_latency",
		"site_gateway_latency_5min":   "site_gateway_latency_1min",
		"site_gateway_latency_hourly": "site_gateway_latency_5min",
		"site_gateway_latency_daily":  "site_gateway_latency_hourly",

		// OpenVPN traffic metrics
		"openvpn_traffic_metrics_1min":   "openvpn_traffic_timeseries",
		"openvpn_traffic_metrics_5min":   "openvpn_traffic_metrics_1min",
		"openvpn_traffic_metrics_hourly": "openvpn_traffic_metrics_5min",
		"openvpn_traffic_metrics_daily":  "openvpn_traffic_metrics_hourly",

		// IPSec traffic metrics
		"ipsec_traffic_metrics_1min":   "ipsec_traffic_timeseries",
		"ipsec_traffic_metrics_5min":   "ipsec_traffic_metrics_1min",
		"ipsec_traffic_metrics_hourly": "ipsec_traffic_metrics_5min",
		"ipsec_traffic_metrics_daily":  "ipsec_traffic_metrics_hourly",
	}

	return sourceMapping[targetTable]
}

// FormatDuration renders a duration as a compact human string: "Ns" (<1m),
// "Nm" (<1h), "Nh Nm" (<1d), otherwise "Nd Nh".
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	}
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	return fmt.Sprintf("%dd %dh", days, hours)
}
