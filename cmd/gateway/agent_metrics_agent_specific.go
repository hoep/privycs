package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// SystemInfo represents system information
type SystemInfo struct {
	OSName           string `json:"os_name"`
	OSVersion        string `json:"os_version"`
	KernelVersion    string `json:"kernel_version"`
	Architecture     string `json:"architecture"`
	PrimaryInterface string `json:"primary_interface"`
}

// CPUInfo represents CPU information
type CPUInfo struct {
	Model        string  `json:"cpu_model"`
	Cores        int     `json:"cpu_cores"`
	Threads      int     `json:"cpu_threads"`
	UsagePercent float64 `json:"cpu_usage_percent"`
}

// SystemMetricPoint represents a system metrics data point
type SystemMetricPoint struct {
	Time              time.Time  `json:"time"`
	CPU               CPUInfo    `json:"cpu"`
	CPUUsagePercent   float64    `json:"cpu_usage_percent"` // Flattened for frontend compatibility
	MemoryUsedPercent float64    `json:"memory_used_percent"`
	NetworkRxBytes    int64      `json:"network_rx_bytes"`
	NetworkTxBytes    int64      `json:"network_tx_bytes"`
	VPNConnections    int        `json:"vpn_connections"`
	UptimeSeconds     int        `json:"system_uptime_seconds"`
	LoadAvg1m         float64    `json:"system_load_avg_1m"`
	LoadAvg5m         float64    `json:"system_load_avg_5m"`
	LoadAvg15m        float64    `json:"system_load_avg_15m"`
	Processes         int        `json:"system_processes"`
	RootDiskUsageGB   float64    `json:"root_disk_usage_gb"`
	RootDiskTotalGB   float64    `json:"root_disk_total_gb"`
	DiskUsagePercent  float64    `json:"disk_usage_percent"`
	System            SystemInfo `json:"system"`
	// Flattened system info for frontend compatibility
	OSName           string `json:"os_name"`
	OSVersion        string `json:"os_version"`
	KernelVersion    string `json:"kernel_version"`
	Architecture     string `json:"architecture"`
	CPUModel         string `json:"cpu_model"`
	CPUCores         int    `json:"cpu_cores"`
	CPUThreads       int    `json:"cpu_threads"`
	PrimaryInterface string `json:"primary_interface"`
}

// handleAgentSystemHistory returns agent-specific system metrics history
func (h *AgentMetricsAPIHandler) handleAgentSystemHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	// Parse limit parameter (default 150 for 5min window at 2s interval)
	limit := 150
	if limitParam := r.URL.Query().Get("limit"); limitParam != "" {
		if _, err := fmt.Sscanf(limitParam, "%d", &limit); err != nil {
			logger.Warning("Failed to parse parameter: %v", err)
		}
	}

	// Query system_metrics_timeseries for this specific agent
	rows, err := repository.NewAgentMetricsAgentSpecificSQL(h.gateway.dbManager.GetDB()).GetSystemMetricsTimeseriesRows(r.Context(), agentID, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query system metrics", err)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	var metrics []SystemMetricPoint
	for rows.Next() {
		var m SystemMetricPoint
		if err := rows.Scan(
			&m.Time,
			&m.CPU.UsagePercent,
			&m.MemoryUsedPercent,
			&m.NetworkRxBytes,
			&m.NetworkTxBytes,
			&m.VPNConnections,
			&m.UptimeSeconds,
			&m.LoadAvg1m,
			&m.LoadAvg5m,
			&m.LoadAvg15m,
			&m.Processes,
			&m.System.OSName,
			&m.System.OSVersion,
			&m.System.KernelVersion,
			&m.System.Architecture,
			&m.CPU.Model,
			&m.CPU.Cores,
			&m.CPU.Threads,
			&m.System.PrimaryInterface,
			&m.RootDiskUsageGB,
			&m.RootDiskTotalGB,
			&m.DiskUsagePercent,
		); err != nil {
			continue
		}

		// Flatten nested structures for frontend compatibility
		m.CPUUsagePercent = m.CPU.UsagePercent
		m.OSName = m.System.OSName
		m.OSVersion = m.System.OSVersion
		m.KernelVersion = m.System.KernelVersion
		m.Architecture = m.System.Architecture
		m.CPUModel = m.CPU.Model
		m.CPUCores = m.CPU.Cores
		m.CPUThreads = m.CPU.Threads
		m.PrimaryInterface = m.System.PrimaryInterface

		metrics = append(metrics, m)
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query system metrics", err)
		return
	}

	// Reverse to get chronological order (oldest first)
	for i, j := 0, len(metrics)-1; i < j; i, j = i+1, j-1 {
		metrics[i], metrics[j] = metrics[j], metrics[i]
	}

	response := map[string]interface{}{
		"success": true,
		"data":    metrics,
		"count":   len(metrics),
		"agentId": agentID,
	}

	h.sendJSON(w, response)
}

// NetworkMetricPoint represents network metrics data point
type NetworkMetricPoint struct {
	Time          time.Time `json:"time"`
	RxBytes       int64     `json:"rx_bytes"`
	TxBytes       int64     `json:"tx_bytes"`
	RxPackets     int64     `json:"rx_packets"`
	TxPackets     int64     `json:"tx_packets"`
	RxBytesPerSec float64   `json:"rx_bytes_per_sec"`
	TxBytesPerSec float64   `json:"tx_bytes_per_sec"`
}

// handleAgentNetworkHistory returns agent-specific network metrics history aggregated across all interfaces
func (h *AgentMetricsAPIHandler) handleAgentNetworkHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	// Parse limit parameter (default 50 for raw data display)
	limit := 50
	if limitParam := r.URL.Query().Get("limit"); limitParam != "" {
		if _, err := fmt.Sscanf(limitParam, "%d", &limit); err != nil {
			logger.Warning("Failed to parse parameter: %v", err)
		}
	}

	// Query network_metrics_timeseries aggregated by time (sum across all interfaces)
	// No time window restriction - just get the latest N data points
	rows, err := repository.NewAgentMetricsAgentSpecificSQL(h.gateway.dbManager.GetDB()).GetNetworkMetricsDeltaRows(r.Context(), agentID, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query network metrics", err)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	var metrics []NetworkMetricPoint
	for rows.Next() {
		var m NetworkMetricPoint
		if err := rows.Scan(
			&m.Time,
			&m.RxBytes,
			&m.TxBytes,
			&m.RxPackets,
			&m.TxPackets,
			&m.RxBytesPerSec,
			&m.TxBytesPerSec,
		); err != nil {
			continue
		}
		metrics = append(metrics, m)
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query network metrics", err)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"data":    metrics,
		"count":   len(metrics),
		"agentId": agentID,
	}

	h.sendJSON(w, response)
}

// handleAgentClientBreakdown returns per-protocol connected client counts for a specific agent.
// Returns WireGuard, OpenVPN, and IPSec connected client counts separately for stacked chart visualization.
func (h *AgentMetricsAPIHandler) handleAgentClientBreakdown(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Missing agentId", nil)
		return
	}

	db := h.gateway.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	var wgClients, ovpnClients, ipsecClients int
	err := repository.NewAgentMetricsAgentSpecificSQL(db).GetClientBreakdownRow(r.Context(), agentID).Scan(&wgClients, &ovpnClients, &ipsecClients)
	if err != nil {
		logger.Error("Failed to query client breakdown for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query client breakdown", nil)
		return
	}

	response := map[string]interface{}{
		"agent_id":          agentID,
		"wireguard_clients": wgClients,
		"openvpn_clients":   ovpnClients,
		"ipsec_clients":     ipsecClients,
		"total_clients":     wgClients + ovpnClients + ipsecClients,
		"timestamp":         time.Now(),
	}

	h.sendJSON(w, response)
}

// handleAgentClientHistory returns per-agent connected client history with protocol breakdown.
// Returns ~30 time-bucketed data points (2-min buckets over 1 hour) with WG/OVPN/IPSec counts per bucket.
// WireGuard counts come from wireguard_metrics_timeseries including ALL interface roles (overlay, exits, etc).
// OpenVPN and IPSec use current snapshot counts (no time-series available for these protocols).
func (h *AgentMetricsAPIHandler) handleAgentClientHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Missing agentId", nil)
		return
	}

	db := h.gateway.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	type ClientHistoryPoint struct {
		Timestamp        time.Time `json:"timestamp"`
		WireguardClients int       `json:"wireguard_clients"`
		OpenvpnClients   int       `json:"openvpn_clients"`
		IpsecClients     int       `json:"ipsec_clients"`
		TotalClients     int       `json:"total_clients"`
	}

	// WireGuard: 5-minute buckets over 1 hour = ~12 data points
	// The timeseries tracks connected_peers per interface, but overlay_providers
	// interfaces don't appear in the timeseries. We add their current peer count
	// as a constant to every bucket (same approach as the global connected clients chart).
	rows, err := repository.NewAgentMetricsAgentSpecificSQL(db).GetWGClientHistoryRows(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to query WG client history for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query client history", nil)
		return
	}
	defer rows.Close()

	var dataPoints []ClientHistoryPoint
	for rows.Next() {
		var point ClientHistoryPoint
		if err := rows.Scan(&point.Timestamp, &point.WireguardClients); err != nil {
			continue
		}
		dataPoints = append(dataPoints, point)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query WG client history for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query client history", nil)
		return
	}

	// OpenVPN current count for this agent (no time-series available)
	// Includes regular clients + overlay exit points (connected = has network_namespace)
	var ovpnCount int
	_ = repository.NewAgentMetricsAgentSpecificSQL(db).GetOpenVPNCurrentClientCountRow(r.Context(), agentID).Scan(&ovpnCount)

	// IPSec current count for this agent (no time-series available)
	// Includes regular connections + overlay exit points (connected = has network_namespace)
	var ipsecCount int
	_ = repository.NewAgentMetricsAgentSpecificSQL(db).GetIPSecCurrentClientCountRow(r.Context(), agentID).Scan(&ipsecCount)

	// Fill in OVPN/IPSec counts and compute totals
	for i := range dataPoints {
		dataPoints[i].OpenvpnClients = ovpnCount
		dataPoints[i].IpsecClients = ipsecCount
		dataPoints[i].TotalClients = dataPoints[i].WireguardClients + ovpnCount + ipsecCount
	}

	// If no WG timeseries data, generate a single current-state point
	if len(dataPoints) == 0 {
		var wgCount int
		_ = repository.NewAgentMetricsAgentSpecificSQL(db).GetWGCurrentClientCountRow(r.Context(), agentID).Scan(&wgCount)

		if wgCount > 0 || ovpnCount > 0 || ipsecCount > 0 {
			dataPoints = append(dataPoints, ClientHistoryPoint{
				Timestamp:        time.Now(),
				WireguardClients: wgCount,
				OpenvpnClients:   ovpnCount,
				IpsecClients:     ipsecCount,
				TotalClients:     wgCount + ovpnCount + ipsecCount,
			})
		}
	}

	response := map[string]interface{}{
		"agent_id": agentID,
		"data":     dataPoints,
		"count":    len(dataPoints),
		"range":    "1h",
	}

	h.sendJSON(w, response)
}

// PeerBandwidthPoint is one peer's newest bandwidth sample for the peer
// bandwidth endpoint.
type PeerBandwidthPoint struct {
	PeerPublicKey string `json:"peer_public_key"`
	PeerName      string `json:"peer_name"`
	// PeerNameResolved is false when PeerName is a substitute (allowed_ips,
	// endpoint or a key prefix) because the peer carries no name. Callers that
	// render a tile can use it to style the label; PeerName is never empty.
	PeerNameResolved        bool      `json:"peer_name_resolved"`
	InterfaceName           string    `json:"interface_name"`
	Time                    time.Time `json:"time"`
	RxRateBytesPerSec       int64     `json:"rx_rate_bytes_per_sec"`
	TxRateBytesPerSec       int64     `json:"tx_rate_bytes_per_sec"`
	RxBytes                 int64     `json:"rx_bytes"`
	TxBytes                 int64     `json:"tx_bytes"`
	LastHandshakeSecondsAgo int64     `json:"last_handshake_seconds_ago"`
	LatencyMs               float64   `json:"latency_ms"`
}

// handlePeerBandwidth returns the newest bandwidth sample per WireGuard peer for
// one agent -- one row per peer, both directions. On a site-to-site agent that
// is exactly one entry per remote site, which is what a status tile needs.
//
// The per-peer rows already exist in wireguard_metrics_timeseries but every
// other handler filters them out with peer_public_key IS NULL, so this is the
// only endpoint that exposes them.
func (h *AgentMetricsAPIHandler) handlePeerBandwidth(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agentId is required", nil)
		return
	}

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	rows, err := repository.NewAgentMetricsAgentSpecificSQL(h.gateway.dbManager.GetDB()).
		GetPeerBandwidthRows(r.Context(), agentID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query peer bandwidth", err)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	peers := make([]PeerBandwidthPoint, 0)
	for rows.Next() {
		var p PeerBandwidthPoint
		if err := rows.Scan(
			&p.PeerPublicKey,
			&p.PeerName,
			&p.PeerNameResolved,
			&p.InterfaceName,
			&p.Time,
			&p.RxRateBytesPerSec,
			&p.TxRateBytesPerSec,
			&p.RxBytes,
			&p.TxBytes,
			&p.LastHandshakeSecondsAgo,
			&p.LatencyMs,
		); err != nil {
			logger.Warning("handlePeerBandwidth: skipping unscannable row: %v", err)
			continue
		}
		peers = append(peers, p)
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to read peer bandwidth rows", err)
		return
	}

	h.sendJSON(w, map[string]interface{}{
		"success": true,
		"data":    peers,
		"count":   len(peers),
		"agentId": agentID,
	})
}
