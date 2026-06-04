package services

// Ported from cmd/gateway maintenance_helpers_test.go + maintenance_test.go (the
// pure leaf tests). The DB-bound / cmd/gateway-typed maintenance tests stay
// (calculateTableHealth, initTableInfo, calculateAnalysisStart).

import (
	"testing"
	"time"
)

func TestGetTimeColumnForTable(t *testing.T) {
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
		if got := GetTimeColumnForTable(in); got != want {
			t.Errorf("GetTimeColumnForTable(%q) = %q want %q", in, got, want)
		}
	}
}

func TestGetSourceTableForTarget(t *testing.T) {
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
		if got := GetSourceTableForTarget(target); got != wantSrc {
			t.Errorf("GetSourceTableForTarget(%q) = %q want %q", target, got, wantSrc)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{"seconds", 30 * time.Second, "30s"},
		{"minutes", 5 * time.Minute, "5m"},
		{"hours", 2 * time.Hour, "2h 0m"},
		{"hours_minutes", 2*time.Hour + 15*time.Minute, "2h 15m"},
		{"days", 25 * time.Hour, "1d 1h"},
		{"days_hours", 48 * time.Hour, "2d 0h"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := FormatDuration(tt.duration); result != tt.expected {
				t.Errorf("FormatDuration(%v) = %v, want %v", tt.duration, result, tt.expected)
			}
		})
	}
}

func TestDetermineTableStatus(t *testing.T) {
	tests := []struct {
		name         string
		completeness float64
		gapCount     int
		expected     string
	}{
		{"perfect", 100.0, 0, "healthy"},
		{"healthy_95", 95.0, 0, "healthy"},
		{"warning_with_gaps", 90.0, 2, "warning"},
		{"warning_low_completeness", 85.0, 0, "warning"},
		{"critical_low", 70.0, 5, "critical"},
		// CONTRACT PIN: high completeness but many gaps is critical, not
		// warning (the && vs || fix).
		{"critical_many_gaps", 90.0, 10, "critical"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := DetermineTableStatus(tt.completeness, tt.gapCount); result != tt.expected {
				t.Errorf("DetermineTableStatus(%v, %v) = %v, want %v",
					tt.completeness, tt.gapCount, result, tt.expected)
			}
		})
	}
}
