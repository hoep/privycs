package main

import (
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"time"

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
	query := `
		SELECT
			time,
			cpu_usage_percent,
			memory_used_percent,
			network_total_rx_bytes,
			network_total_tx_bytes,
			vpn_active_connections,
			system_uptime_seconds,
			system_load_avg_1m,
			system_load_avg_5m,
			system_load_avg_15m,
			system_processes,
			COALESCE(system_os_name, ''),
			COALESCE(system_os_version, ''),
			COALESCE(system_kernel_version, ''),
			COALESCE(system_architecture, ''),
			COALESCE(system_cpu_model, ''),
			COALESCE(system_cpu_cores_physical, 0),
			COALESCE(system_cpu_threads_logical, 0),
			COALESCE(system_primary_interface, ''),
			COALESCE(system_root_disk_usage_gb, 0),
			COALESCE(system_root_disk_total_gb, 0),
			COALESCE(system_disk_usage_percent, 0)
		FROM system_metrics_timeseries
		WHERE agent_id = $1
		AND time >= NOW() - INTERVAL '10 minutes'
		ORDER BY time DESC
		LIMIT $2
	`

	rows, err := h.gateway.dbManager.GetDB().QueryContext(r.Context(), query, agentID, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query system metrics", err)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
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
	query := `
		WITH time_aggregated AS (
			SELECT
				time,
				SUM(rx_bytes) as total_rx_bytes,
				SUM(tx_bytes) as total_tx_bytes,
				SUM(rx_packets) as total_rx_packets,
				SUM(tx_packets) as total_tx_packets
			FROM network_metrics_timeseries
			WHERE agent_id = $1
			GROUP BY time
			ORDER BY time DESC
			LIMIT $2
		),
		with_deltas AS (
			SELECT
				time,
				total_rx_bytes,
				total_tx_bytes,
				total_rx_packets,
				total_tx_packets,
				LAG(total_rx_bytes) OVER (ORDER BY time) as prev_rx_bytes,
				LAG(total_tx_bytes) OVER (ORDER BY time) as prev_tx_bytes,
				LAG(time) OVER (ORDER BY time) as prev_time
			FROM time_aggregated
		)
		SELECT
			time,
			total_rx_bytes,
			total_tx_bytes,
			total_rx_packets,
			total_tx_packets,
			CASE
				WHEN prev_rx_bytes IS NOT NULL AND prev_time IS NOT NULL
				THEN (total_rx_bytes - prev_rx_bytes) / GREATEST(EXTRACT(EPOCH FROM (time - prev_time)), 1)
				ELSE 0
			END as rx_bytes_per_sec,
			CASE
				WHEN prev_tx_bytes IS NOT NULL AND prev_time IS NOT NULL
				THEN (total_tx_bytes - prev_tx_bytes) / GREATEST(EXTRACT(EPOCH FROM (time - prev_time)), 1)
				ELSE 0
			END as tx_bytes_per_sec
		FROM with_deltas
		WHERE prev_time IS NOT NULL
		  AND (total_rx_bytes - prev_rx_bytes) >= 0
		  AND (total_tx_bytes - prev_tx_bytes) >= 0
		ORDER BY time ASC
	`

	rows, err := h.gateway.dbManager.GetDB().QueryContext(r.Context(), query, agentID, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query network metrics", err)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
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

	query := `
		SELECT
			COALESCE((
				SELECT COUNT(*) FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wp.is_connected = true AND wi.agent_id = $1
			), 0) as wireguard_clients,
			COALESCE((
				SELECT COUNT(*) FROM openvpn_clients oc
				JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
				WHERE oc.is_connected = true AND oi.agent_id = $1
			), 0) + COALESCE((
				SELECT COUNT(*) FROM openvpn_overlay_exits ooe
				JOIN openvpn_overlay_providers oop ON ooe.provider_id = oop.id
				WHERE ooe.network_namespace IS NOT NULL AND ooe.network_namespace != ''
				  AND oop.agent_id = $1
			), 0) as openvpn_clients,
			COALESCE((
				SELECT COUNT(*) FROM ipsec_connections ic
				JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
				WHERE ic.is_connected = true AND ii.agent_id = $1
			), 0) + COALESCE((
				SELECT COUNT(*) FROM ipsec_overlay_exits ioe
				JOIN ipsec_overlay_providers iop ON ioe.provider_id = iop.id
				WHERE ioe.network_namespace IS NOT NULL AND ioe.network_namespace != ''
				  AND iop.agent_id = $1
			), 0) as ipsec_clients
	`

	var wgClients, ovpnClients, ipsecClients int
	err := db.QueryRowContext(r.Context(), query, agentID).Scan(&wgClients, &ovpnClients, &ipsecClients)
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

	// WireGuard: 2-minute buckets over 1 hour = ~30 data points
	// The timeseries tracks connected_peers per interface, but overlay_providers
	// interfaces don't appear in the timeseries. We add their current peer count
	// as a constant to every bucket (same approach as the global connected clients chart).
	wgQuery := `
		WITH time_buckets AS (
			-- Always generate a full timeline so agents with no timeseries data still show bars
			SELECT generate_series(
				date_trunc('hour', NOW() - INTERVAL '1 hour') + INTERVAL '2 minutes' * floor(EXTRACT(minute FROM NOW() - INTERVAL '1 hour') / 2),
				NOW(),
				INTERVAL '2 minutes'
			) as bucket
		),
		wg_buckets AS (
			SELECT
				date_trunc('hour', wm.time) + INTERVAL '2 minutes' * floor(EXTRACT(minute FROM wm.time) / 2) as bucket,
				wm.interface_name,
				MAX(wm.connected_peers) as max_peers
			FROM wireguard_metrics_timeseries wm
			JOIN wireguard_interfaces wi ON wm.interface_name = wi.interface_name
			WHERE wm.time >= NOW() - INTERVAL '1 hour'
			  AND wi.agent_id = $1
			  AND wm.peer_public_key IS NULL
			  AND wm.connected_peers >= 0
			GROUP BY bucket, wm.interface_name
		),
		wg_bucket_totals AS (
			SELECT bucket, COALESCE(SUM(max_peers), 0)::int as ts_clients
			FROM wg_buckets
			GROUP BY bucket
		),
		-- Peers on interfaces without timeseries data (non-overlay fallback)
		wg_non_ts_peers AS (
			SELECT COALESCE(COUNT(*), 0)::int as extra_peers
			FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wp.is_connected = true
			  AND wi.agent_id = $1
			  AND wi.interface_role NOT IN ('overlay_providers')
			  AND NOT EXISTS (
				SELECT 1 FROM wireguard_metrics_timeseries wm
				WHERE wm.interface_name = wi.interface_name
				  AND wm.peer_public_key IS NULL
				  AND wm.time >= NOW() - INTERVAL '1 hour'
			  )
		),
		-- Overlay exit counts from namespace timeseries (historical per bucket)
		wg_exit_buckets AS (
			SELECT
				date_trunc('hour', wm.time) + INTERVAL '2 minutes' * floor(EXTRACT(minute FROM wm.time) / 2) as bucket,
				COUNT(DISTINCT wm.interface_name) as exit_count
			FROM wireguard_metrics_timeseries wm
			WHERE wm.time >= NOW() - INTERVAL '1 hour'
			  AND wm.agent_id = $1
			  AND wm.interface_name LIKE '%@ns-%'
			  AND wm.peer_public_key IS NULL
			  AND wm.connected_peers > 0
			GROUP BY bucket
		)
		SELECT tb.bucket, (COALESCE(wbt.ts_clients, 0) + COALESCE((SELECT extra_peers FROM wg_non_ts_peers), 0) + COALESCE(web.exit_count, 0))::int as wg_clients
		FROM time_buckets tb
		LEFT JOIN wg_bucket_totals wbt ON wbt.bucket = tb.bucket
		LEFT JOIN wg_exit_buckets web ON web.bucket = tb.bucket
		ORDER BY tb.bucket ASC
		LIMIT 30
	`

	rows, err := db.QueryContext(r.Context(), wgQuery, agentID)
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

	// OpenVPN current count for this agent (no time-series available)
	// Includes regular clients + overlay exit points (connected = has network_namespace)
	var ovpnCount int
	ovpnQuery := `SELECT (
		SELECT COUNT(*) FROM openvpn_clients oc
		JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
		WHERE oc.is_connected = true AND oi.agent_id = $1
	) + (
		SELECT COUNT(*) FROM openvpn_overlay_exits ooe
		JOIN openvpn_overlay_providers oop ON ooe.provider_id = oop.id
		WHERE ooe.network_namespace IS NOT NULL AND ooe.network_namespace != ''
		  AND oop.agent_id = $1
	)`
	_ = db.QueryRowContext(r.Context(), ovpnQuery, agentID).Scan(&ovpnCount)

	// IPSec current count for this agent (no time-series available)
	// Includes regular connections + overlay exit points (connected = has network_namespace)
	var ipsecCount int
	ipsecQuery := `SELECT (
		SELECT COUNT(*) FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.is_connected = true AND ii.agent_id = $1
	) + (
		SELECT COUNT(*) FROM ipsec_overlay_exits ioe
		JOIN ipsec_overlay_providers iop ON ioe.provider_id = iop.id
		WHERE ioe.network_namespace IS NOT NULL AND ioe.network_namespace != ''
		  AND iop.agent_id = $1
	)`
	_ = db.QueryRowContext(r.Context(), ipsecQuery, agentID).Scan(&ipsecCount)

	// Fill in OVPN/IPSec counts and compute totals
	for i := range dataPoints {
		dataPoints[i].OpenvpnClients = ovpnCount
		dataPoints[i].IpsecClients = ipsecCount
		dataPoints[i].TotalClients = dataPoints[i].WireguardClients + ovpnCount + ipsecCount
	}

	// If no WG timeseries data, generate a single current-state point
	if len(dataPoints) == 0 {
		var wgCount int
		wgCurrentQuery := `SELECT COUNT(*) FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wp.is_connected = true AND wi.agent_id = $1`
		_ = db.QueryRowContext(r.Context(), wgCurrentQuery, agentID).Scan(&wgCount)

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
