package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// PrometheusMetricsHandler serves metrics in Prometheus exposition format.
// No external dependency required — uses plain text format per
// https://prometheus.io/docs/instrumenting/exposition_formats/
type PrometheusMetricsHandler struct {
	gateway *Gateway
}

// NewPrometheusMetricsHandler creates a new Prometheus metrics handler
func NewPrometheusMetricsHandler(gateway *Gateway) *PrometheusMetricsHandler {
	return &PrometheusMetricsHandler{gateway: gateway}
}

// HandleMetrics serves the /metrics endpoint in Prometheus text format
func (h *PrometheusMetricsHandler) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder

	h.writeGatewayInfo(&b)
	h.writeAgentMetrics(&b)
	h.writeVPNMetrics(&b)
	h.writeExitHealthMetrics(&b)
	h.writeSystemMetrics(&b)
	h.writeWebSocketMetrics(&b)

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, b.String())
}

// writeGatewayInfo writes gateway version and uptime
func (h *PrometheusMetricsHandler) writeGatewayInfo(b *strings.Builder) {
	info := version.GetInfo()
	writeHelp(b, "privycs_build_info", "Build information for the Privycs gateway")
	writeType(b, "privycs_build_info", "gauge")
	// Conventional Prometheus build_info pattern: each component as its own
	// label, value always 1. Previously this was a single %q on the Info
	// struct, which Go formatted as `{"v1" "v2" "v3"}` -- not valid
	// Prometheus label syntax and made the whole scrape fail to parse.
	fmt.Fprintf(b, "privycs_build_info{version=%q,build=%q,commit=%q,build_time=%q,go_version=%q,platform=%q} 1\n",
		info.Version, info.BuildNumber, info.GitCommit, info.BuildTime, info.GoVersion, info.Platform)

	writeHelp(b, "privycs_gateway_up", "Whether the gateway is running (always 1)")
	writeType(b, "privycs_gateway_up", "gauge")
	fmt.Fprintln(b, "privycs_gateway_up 1")

	uptime := time.Since(h.gateway.startupTime).Seconds()
	writeHelp(b, "privycs_gateway_uptime_seconds", "Gateway uptime in seconds")
	writeType(b, "privycs_gateway_uptime_seconds", "gauge")
	fmt.Fprintf(b, "privycs_gateway_uptime_seconds %.0f\n", uptime)
}

// writeAgentMetrics writes agent connection counts
func (h *PrometheusMetricsHandler) writeAgentMetrics(b *strings.Builder) {
	agents := h.gateway.GetConnectedAgents()

	writeHelp(b, "privycs_agents_connected", "Number of currently connected agents")
	writeType(b, "privycs_agents_connected", "gauge")
	fmt.Fprintf(b, "privycs_agents_connected %d\n", len(agents))

	if h.gateway.dbManager == nil {
		return
	}

	summary, err := h.gateway.dbManager.GetAgentSummary()
	if err != nil {
		logger.Error("[Prometheus] Failed to get agent summary: %v", err)
		return
	}

	writeHelp(b, "privycs_agents_total", "Total registered agents")
	writeType(b, "privycs_agents_total", "gauge")
	fmt.Fprintf(b, "privycs_agents_total %d\n", summary.TotalAgents)

	writeHelp(b, "privycs_users_total", "Total registered users")
	writeType(b, "privycs_users_total", "gauge")
	fmt.Fprintf(b, "privycs_users_total %d\n", summary.TotalUsers)

	writeHelp(b, "privycs_users_connected", "Users with at least one active VPN connection")
	writeType(b, "privycs_users_connected", "gauge")
	fmt.Fprintf(b, "privycs_users_connected %d\n", summary.ConnectedUsers)
}

// writeVPNMetrics writes per-protocol VPN connection metrics
func (h *PrometheusMetricsHandler) writeVPNMetrics(b *strings.Builder) {
	if h.gateway.dbManager == nil {
		return
	}

	summary, err := h.gateway.dbManager.GetAgentSummary()
	if err != nil {
		return
	}

	// Interface counts by protocol
	writeHelp(b, "privycs_vpn_interfaces_total", "Total VPN interfaces by protocol")
	writeType(b, "privycs_vpn_interfaces_total", "gauge")
	fmt.Fprintf(b, "privycs_vpn_interfaces_total{protocol=\"wireguard\"} %d\n", summary.WireguardEndpoints)
	fmt.Fprintf(b, "privycs_vpn_interfaces_total{protocol=\"openvpn\"} %d\n", summary.OpenVPNEndpoints)
	fmt.Fprintf(b, "privycs_vpn_interfaces_total{protocol=\"ipsec\"} %d\n", summary.IPSecEndpoints)

	// Peer/client counts — connected
	writeHelp(b, "privycs_vpn_peers_connected", "Currently connected VPN peers/clients by protocol")
	writeType(b, "privycs_vpn_peers_connected", "gauge")
	fmt.Fprintf(b, "privycs_vpn_peers_connected{protocol=\"wireguard\"} %d\n", summary.ConnectedPeers)
	fmt.Fprintf(b, "privycs_vpn_peers_connected{protocol=\"openvpn\"} %d\n", summary.OpenVPNClientsConnected)
	fmt.Fprintf(b, "privycs_vpn_peers_connected{protocol=\"ipsec\"} %d\n", summary.IPSecConnectionsConnected)

	// Peer/client counts — total
	writeHelp(b, "privycs_vpn_peers_total", "Total VPN peers/clients by protocol")
	writeType(b, "privycs_vpn_peers_total", "gauge")
	fmt.Fprintf(b, "privycs_vpn_peers_total{protocol=\"wireguard\"} %d\n", summary.TotalPeers)
	fmt.Fprintf(b, "privycs_vpn_peers_total{protocol=\"openvpn\"} %d\n", summary.OpenVPNClientsTotal)
	fmt.Fprintf(b, "privycs_vpn_peers_total{protocol=\"ipsec\"} %d\n", summary.IPSecConnectionsTotal)

	// VPN exit/provider metrics
	writeHelp(b, "privycs_vpn_exits_connected", "Connected VPN exit nodes by protocol")
	writeType(b, "privycs_vpn_exits_connected", "gauge")
	fmt.Fprintf(b, "privycs_vpn_exits_connected{protocol=\"wireguard\"} %d\n", summary.VPNProviderPeersConnected)
	fmt.Fprintf(b, "privycs_vpn_exits_connected{protocol=\"openvpn\"} %d\n", summary.OpenVPNExitsConnected)

	writeHelp(b, "privycs_vpn_exits_healthy", "Healthy VPN exit nodes by protocol")
	writeType(b, "privycs_vpn_exits_healthy", "gauge")
	fmt.Fprintf(b, "privycs_vpn_exits_healthy{protocol=\"wireguard\"} %d\n", summary.VPNProviderPeersHealthy)
	fmt.Fprintf(b, "privycs_vpn_exits_healthy{protocol=\"openvpn\"} %d\n", summary.OpenVPNExitsHealthy)

	writeHelp(b, "privycs_vpn_exits_total", "Total VPN exit nodes by protocol")
	writeType(b, "privycs_vpn_exits_total", "gauge")
	fmt.Fprintf(b, "privycs_vpn_exits_total{protocol=\"wireguard\"} %d\n", summary.VPNProviderPeersTotal)
	fmt.Fprintf(b, "privycs_vpn_exits_total{protocol=\"openvpn\"} %d\n", summary.OpenVPNExitsTotal)

	// Aggregated bandwidth/traffic
	vpnMetrics, err := h.gateway.dbManager.GetVPNAggregatedMetrics()
	if err == nil {
		writeHelp(b, "privycs_vpn_bandwidth_mbps", "Total VPN bandwidth in Mbps")
		writeType(b, "privycs_vpn_bandwidth_mbps", "gauge")
		fmt.Fprintf(b, "privycs_vpn_bandwidth_mbps %.2f\n", vpnMetrics.BandwidthMbps)

		writeHelp(b, "privycs_vpn_traffic_bytes_total", "Total VPN traffic in bytes")
		writeType(b, "privycs_vpn_traffic_bytes_total", "counter")
		fmt.Fprintf(b, "privycs_vpn_traffic_bytes_total %d\n", vpnMetrics.TrafficBytes)

		writeHelp(b, "privycs_vpn_latency_avg_ms", "Average VPN latency in milliseconds")
		writeType(b, "privycs_vpn_latency_avg_ms", "gauge")
		fmt.Fprintf(b, "privycs_vpn_latency_avg_ms %.1f\n", vpnMetrics.AvgLatencyMs)
	}
}

// writeExitHealthMetrics writes per-exit health status
func (h *PrometheusMetricsHandler) writeExitHealthMetrics(b *strings.Builder) {
	if h.gateway.dbManager == nil {
		return
	}

	db := h.gateway.dbManager.GetDB()
	if db == nil {
		return
	}

	// WireGuard exits
	rows, err := db.QueryContext(context.Background(), `
		SELECT p.peer_name, COALESCE(p.provider_country_code, p.country_code, ''),
		       p.health_status, COALESCE(p.latency_ms, 0), p.is_connected
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_role = 'overlay_providers'
		ORDER BY p.peer_name
	`)
	if err == nil {
		defer rows.Close()

		writeHelp(b, "privycs_exit_healthy", "Whether exit node is healthy (1=healthy, 0=unhealthy)")
		writeType(b, "privycs_exit_healthy", "gauge")

		writeHelp(b, "privycs_exit_latency_ms", "Exit node latency in milliseconds")
		writeType(b, "privycs_exit_latency_ms", "gauge")

		for rows.Next() {
			var name, country, status string
			var latency float64
			var connected bool
			if err := rows.Scan(&name, &country, &status, &latency, &connected); err != nil {
				continue
			}
			healthy := 0
			if status == "healthy" && connected {
				healthy = 1
			}
			fmt.Fprintf(b, "privycs_exit_healthy{name=%q,country=%q,protocol=\"wireguard\"} %d\n", name, country, healthy)
			if latency > 0 {
				fmt.Fprintf(b, "privycs_exit_latency_ms{name=%q,country=%q,protocol=\"wireguard\"} %.1f\n", name, country, latency)
			}
		}
	}

	// OpenVPN exits
	ovpnRows, err := db.QueryContext(context.Background(), `
		SELECT exit_name, COALESCE(country_code, ''), health_status, COALESCE(latency_ms, 0), is_active
		FROM openvpn_overlay_exits
		ORDER BY exit_name
	`)
	if err == nil {
		defer ovpnRows.Close()
		for ovpnRows.Next() {
			var name, country, status string
			var latency float64
			var active bool
			if err := ovpnRows.Scan(&name, &country, &status, &latency, &active); err != nil {
				continue
			}
			healthy := 0
			if status == "healthy" && active {
				healthy = 1
			}
			fmt.Fprintf(b, "privycs_exit_healthy{name=%q,country=%q,protocol=\"openvpn\"} %d\n", name, country, healthy)
			if latency > 0 {
				fmt.Fprintf(b, "privycs_exit_latency_ms{name=%q,country=%q,protocol=\"openvpn\"} %.1f\n", name, country, latency)
			}
		}
	}
}

// writeSystemMetrics writes CPU, memory, disk metrics from the latest system snapshot
func (h *PrometheusMetricsHandler) writeSystemMetrics(b *strings.Builder) {
	if h.gateway.dbManager == nil {
		return
	}

	db := h.gateway.dbManager.GetDB()
	if db == nil {
		return
	}

	var cpuUsage, memoryUsedPercent, diskUsageGB, diskTotalGB, loadAvg1m float64
	var memoryTotalBytes, memoryUsedBytes, networkRxBytes, networkTxBytes int64
	var agentID string

	err := db.QueryRowContext(context.Background(), `
		SELECT agent_id,
		       COALESCE(cpu_usage_percent, 0), COALESCE(memory_used_percent, 0),
		       COALESCE(memory_total_bytes, 0), COALESCE(memory_used_bytes, 0),
		       COALESCE(system_root_disk_usage_gb, 0), COALESCE(system_root_disk_total_gb, 0),
		       COALESCE(system_load_avg_1m, 0),
		       COALESCE(network_total_rx_bytes, 0), COALESCE(network_total_tx_bytes, 0)
		FROM system_metrics_timeseries
		ORDER BY time DESC LIMIT 1
	`).Scan(&agentID, &cpuUsage, &memoryUsedPercent, &memoryTotalBytes, &memoryUsedBytes,
		&diskUsageGB, &diskTotalGB, &loadAvg1m, &networkRxBytes, &networkTxBytes)

	if err != nil {
		return
	}

	writeHelp(b, "privycs_system_cpu_usage_percent", "System CPU usage percentage")
	writeType(b, "privycs_system_cpu_usage_percent", "gauge")
	fmt.Fprintf(b, "privycs_system_cpu_usage_percent{agent_id=%q} %.1f\n", agentID, cpuUsage)

	writeHelp(b, "privycs_system_memory_usage_percent", "System memory usage percentage")
	writeType(b, "privycs_system_memory_usage_percent", "gauge")
	fmt.Fprintf(b, "privycs_system_memory_usage_percent{agent_id=%q} %.1f\n", agentID, memoryUsedPercent)

	writeHelp(b, "privycs_system_memory_total_bytes", "Total system memory in bytes")
	writeType(b, "privycs_system_memory_total_bytes", "gauge")
	fmt.Fprintf(b, "privycs_system_memory_total_bytes{agent_id=%q} %d\n", agentID, memoryTotalBytes)

	writeHelp(b, "privycs_system_memory_used_bytes", "Used system memory in bytes")
	writeType(b, "privycs_system_memory_used_bytes", "gauge")
	fmt.Fprintf(b, "privycs_system_memory_used_bytes{agent_id=%q} %d\n", agentID, memoryUsedBytes)

	writeHelp(b, "privycs_system_disk_usage_gb", "Root disk usage in GB")
	writeType(b, "privycs_system_disk_usage_gb", "gauge")
	fmt.Fprintf(b, "privycs_system_disk_usage_gb{agent_id=%q} %.2f\n", agentID, diskUsageGB)

	writeHelp(b, "privycs_system_disk_total_gb", "Root disk total in GB")
	writeType(b, "privycs_system_disk_total_gb", "gauge")
	fmt.Fprintf(b, "privycs_system_disk_total_gb{agent_id=%q} %.2f\n", agentID, diskTotalGB)

	writeHelp(b, "privycs_system_load_avg_1m", "System 1-minute load average")
	writeType(b, "privycs_system_load_avg_1m", "gauge")
	fmt.Fprintf(b, "privycs_system_load_avg_1m{agent_id=%q} %.2f\n", agentID, loadAvg1m)

	writeHelp(b, "privycs_system_network_rx_bytes_total", "Total network received bytes")
	writeType(b, "privycs_system_network_rx_bytes_total", "counter")
	fmt.Fprintf(b, "privycs_system_network_rx_bytes_total{agent_id=%q} %d\n", agentID, networkRxBytes)

	writeHelp(b, "privycs_system_network_tx_bytes_total", "Total network transmitted bytes")
	writeType(b, "privycs_system_network_tx_bytes_total", "counter")
	fmt.Fprintf(b, "privycs_system_network_tx_bytes_total{agent_id=%q} %d\n", agentID, networkTxBytes)
}

// writeWebSocketMetrics writes active WebSocket connection counts
func (h *PrometheusMetricsHandler) writeWebSocketMetrics(b *strings.Builder) {
	// Agent WebSocket connections
	h.gateway.agentsMutex.RLock()
	agentCount := len(h.gateway.agents)
	h.gateway.agentsMutex.RUnlock()

	writeHelp(b, "privycs_websocket_agent_connections", "Active agent WebSocket connections")
	writeType(b, "privycs_websocket_agent_connections", "gauge")
	fmt.Fprintf(b, "privycs_websocket_agent_connections %d\n", agentCount)

	// Browser/frontend WebSocket connections
	h.gateway.browserClientsMutex.RLock()
	browserCount := len(h.gateway.browserClients)
	h.gateway.browserClientsMutex.RUnlock()

	writeHelp(b, "privycs_websocket_browser_connections", "Active browser WebSocket connections")
	writeType(b, "privycs_websocket_browser_connections", "gauge")
	fmt.Fprintf(b, "privycs_websocket_browser_connections %d\n", browserCount)
}

// Prometheus text format helpers
func writeHelp(b *strings.Builder, name, help string) {
	fmt.Fprintf(b, "# HELP %s %s\n", name, help)
}

func writeType(b *strings.Builder, name, metricType string) {
	fmt.Fprintf(b, "# TYPE %s %s\n", name, metricType)
}
