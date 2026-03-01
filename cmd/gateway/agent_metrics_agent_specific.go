package main

import (
	"fmt"
	"log"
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
		http.Error(w, "Database not available", http.StatusServiceUnavailable)
		return
	}

	// Parse limit parameter (default 150 for 5min window at 2s interval)
	limit := 150
	if limitParam := r.URL.Query().Get("limit"); limitParam != "" {
		if _, err := fmt.Sscanf(limitParam, "%d", &limit); err != nil {
			log.Printf("Warning: Failed to parse parameter: %v", err)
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
			COALESCE(system_root_disk_total_gb, 0)
		FROM system_metrics_timeseries
		WHERE agent_id = $1
		AND time >= NOW() - INTERVAL '10 minutes'
		ORDER BY time DESC
		LIMIT $2
	`

	rows, err := h.gateway.dbManager.GetDB().Query(query, agentID, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query system metrics: %v", err), http.StatusInternalServerError)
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
		http.Error(w, "Database not available", http.StatusServiceUnavailable)
		return
	}

	// Parse limit parameter (default 50 for raw data display)
	limit := 50
	if limitParam := r.URL.Query().Get("limit"); limitParam != "" {
		if _, err := fmt.Sscanf(limitParam, "%d", &limit); err != nil {
			log.Printf("Warning: Failed to parse parameter: %v", err)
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

	rows, err := h.gateway.dbManager.GetDB().Query(query, agentID, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query network metrics: %v", err), http.StatusInternalServerError)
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
