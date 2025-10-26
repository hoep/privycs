package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// AgentMetricsAPIHandler handles HTTP endpoints for agent metrics aggregation
type AgentMetricsAPIHandler struct {
	gateway *Gateway
}

// NewAgentMetricsAPIHandler creates a new agent metrics API handler
func NewAgentMetricsAPIHandler(gateway *Gateway) *AgentMetricsAPIHandler {
	return &AgentMetricsAPIHandler{gateway: gateway}
}

// AgentSummaryResponse represents the response structure for agent summary
type AgentSummaryResponse struct {
	Timestamp          time.Time `json:"timestamp"`
	TotalAgents        int       `json:"total_agents"`
	VPNEndpoints       int       `json:"vpn_endpoints"`
	ConnectedClients   int       `json:"connected_clients"`
	TotalPeers         int       `json:"total_peers"`
	WireguardEndpoints int       `json:"wireguard_endpoints"`
	OpenVPNEndpoints   int       `json:"openvpn_endpoints"`
	Source             string    `json:"source"`
	QueryWindow        string    `json:"query_window"`
}

// VPNAggregatedResponse represents the response structure for VPN aggregated metrics
type VPNAggregatedResponse struct {
	Timestamp          time.Time   `json:"timestamp"`
	TotalBandwidthMbps float64     `json:"total_bandwidth_mbps"`
	TotalTrafficBytes  int64       `json:"total_traffic_bytes"`
	TrafficFormatted   string      `json:"traffic_formatted"`
	AvgLatencyMs       float64     `json:"avg_latency_ms"`
	AvgPacketLoss      float64     `json:"avg_packet_loss"`
	Source             string      `json:"source"`
	MetricsFlow        MetricsFlow `json:"metrics_flow"`
}

// MetricsFlow represents the health status of metrics data flow
type MetricsFlow struct {
	Status             string    `json:"status"`               // "active" or "disconnected"
	LastUpdateTime     time.Time `json:"last_update_time"`     // Time of last metrics entry
	SecondsSinceUpdate int       `json:"seconds_since_update"` // Seconds since last update
	Healthy            bool      `json:"healthy"`              // true if <= 30s, false if > 30s
}

// AgentStatusResponse represents the response structure for per-agent status
type AgentStatusResponse struct {
	Timestamp time.Time           `json:"timestamp"`
	Agents    []AgentStatusDetail `json:"agents"`
	Source    string              `json:"source"`
}

// AgentStatusDetail represents individual agent status information
type AgentStatusDetail struct {
	AgentID          string    `json:"agent_id"`
	Status           string    `json:"status"`
	VPNEndpoints     int       `json:"vpn_endpoints"`
	ConnectedClients int       `json:"connected_clients"`
	BandwidthMbps    float64   `json:"bandwidth_mbps"`
	TrafficFormatted string    `json:"traffic_formatted"`
	LastSeen         time.Time `json:"last_seen"`
}

// HandleAgentSummary returns aggregated summary of all active agents
// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *AgentMetricsAPIHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func (h *AgentMetricsAPIHandler) HandleAgentSummary(w http.ResponseWriter, r *http.Request) {
	if h.gateway.dbManager == nil {
		// Fallback to connected agents when database unavailable
		agents := h.gateway.GetConnectedAgents()
		response := AgentSummaryResponse{
			Timestamp:          time.Now(),
			TotalAgents:        len(agents),
			VPNEndpoints:       0, // Cannot aggregate without database
			ConnectedClients:   0,
			WireguardEndpoints: 0,
			OpenVPNEndpoints:   0,
			Source:             "live_agents_fallback",
			QueryWindow:        "current_connections",
		}

		h.sendJSON(w, response)
		return
	}

	// Get aggregated agent summary from database
	summary, err := h.gateway.dbManager.GetAgentSummary()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get agent summary: %v", err), http.StatusInternalServerError)
		return
	}

	response := AgentSummaryResponse{
		Timestamp:          time.Now(),
		TotalAgents:        summary.TotalAgents,
		VPNEndpoints:       summary.VPNEndpoints,
		ConnectedClients:   summary.ConnectedClients,
		TotalPeers:         summary.TotalPeers,
		WireguardEndpoints: summary.WireguardEndpoints,
		OpenVPNEndpoints:   summary.OpenVPNEndpoints,
		Source:             "database_aggregated",
		QueryWindow:        "2_minutes_active",
	}

	h.sendJSON(w, response)
}

// HandleVPNAggregated returns aggregated VPN metrics across all active agents
func (h *AgentMetricsAPIHandler) HandleVPNAggregated(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	if h.gateway.dbManager == nil {
		// Fallback response when database unavailable
		response := VPNAggregatedResponse{
			Timestamp:          now,
			TotalBandwidthMbps: 0,
			TotalTrafficBytes:  0,
			TrafficFormatted:   "0 B",
			AvgLatencyMs:       0,
			AvgPacketLoss:      0,
			Source:             "database_unavailable",
			MetricsFlow: MetricsFlow{
				Status:             "disconnected",
				LastUpdateTime:     time.Time{},
				SecondsSinceUpdate: 0,
				Healthy:            false,
			},
		}

		h.sendJSON(w, response)
		return
	}

	// Get aggregated VPN metrics from database
	vpnMetrics, err := h.gateway.dbManager.GetVPNAggregatedMetrics()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get VPN aggregated metrics: %v", err), http.StatusInternalServerError)
		return
	}

	// Check metrics flow health
	metricsFlow := h.checkMetricsFlow(now)

	response := VPNAggregatedResponse{
		Timestamp:          now,
		TotalBandwidthMbps: vpnMetrics.BandwidthMbps,
		TotalTrafficBytes:  vpnMetrics.TrafficBytes,
		TrafficFormatted:   vpnMetrics.TrafficFormatted,
		AvgLatencyMs:       vpnMetrics.AvgLatencyMs,
		AvgPacketLoss:      vpnMetrics.AvgPacketLoss,
		Source:             "database_aggregated",
		MetricsFlow:        metricsFlow,
	}

	h.sendJSON(w, response)
}

// HandleAgentStatus returns per-agent status breakdown
func (h *AgentMetricsAPIHandler) HandleAgentStatus(w http.ResponseWriter, r *http.Request) {
	if h.gateway.dbManager == nil {
		// Fallback to connected agents when database unavailable
		agents := h.gateway.GetConnectedAgents()
		agentDetails := make([]AgentStatusDetail, 0, len(agents))

		for _, agent := range agents {
			agentID, _ := agent["id"].(string)
			authenticated, _ := agent["authenticated"].(bool)
			lastHeartbeat, _ := agent["last_heartbeat"].(time.Time)

			status := "offline"
			if authenticated {
				status = "online"
			}

			detail := AgentStatusDetail{
				AgentID:          agentID,
				Status:           status,
				VPNEndpoints:     0, // Cannot determine without database
				ConnectedClients: 0,
				BandwidthMbps:    0,
				TrafficFormatted: "0 B",
				LastSeen:         lastHeartbeat,
			}
			agentDetails = append(agentDetails, detail)
		}

		response := AgentStatusResponse{
			Timestamp: time.Now(),
			Agents:    agentDetails,
			Source:    "live_agents_fallback",
		}

		h.sendJSON(w, response)
		return
	}

	// Get per-agent status from database
	agentStatus, err := h.gateway.dbManager.GetAgentStatusBreakdown()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get agent status breakdown: %v", err), http.StatusInternalServerError)
		return
	}

	agentDetails := make([]AgentStatusDetail, 0, len(agentStatus))
	for _, agent := range agentStatus {
		detail := AgentStatusDetail{
			AgentID:          agent.AgentID,
			Status:           agent.Status,
			VPNEndpoints:     agent.VPNEndpoints,
			ConnectedClients: agent.ConnectedClients,
			BandwidthMbps:    agent.BandwidthMbps,
			TrafficFormatted: agent.TrafficFormatted,
			LastSeen:         agent.LastSeen,
		}
		agentDetails = append(agentDetails, detail)
	}

	response := AgentStatusResponse{
		Timestamp: time.Now(),
		Agents:    agentDetails,
		Source:    "database_aggregated",
	}

	h.sendJSON(w, response)
}

// RegisterAgentMetricsRoutes registers all agent metrics API routes
func (h *AgentMetricsAPIHandler) RegisterAgentMetricsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Agent aggregation endpoints
	router.HandleFunc("/api/v1/agents/summary",
		authMiddleware.RequireAuthentication(h.HandleAgentSummary)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/vpn/aggregated",
		authMiddleware.RequireAuthentication(h.HandleVPNAggregated)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/status",
		authMiddleware.RequireAuthentication(h.HandleAgentStatus)).Methods("GET", "OPTIONS")

	// Historical data endpoints for Dashboard (NEW - for hybrid smart merge)
	router.HandleFunc("/api/v1/metrics/server/history",
		authMiddleware.RequireAuthentication(h.handleServerMetricsHistory)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/metrics/vpn/history",
		authMiddleware.RequireAuthentication(h.handleVPNMetricsHistory)).Methods("GET", "OPTIONS")

	// Bandwidth endpoints (from bandwidth_api.go)
	router.HandleFunc("/api/v1/agents/bandwidth/current",
		authMiddleware.RequireAuthentication(h.handleCurrentBandwidth)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/bandwidth/history",
		authMiddleware.RequireAuthentication(h.handleBandwidthHistory)).Methods("GET", "OPTIONS")

	// Connected clients history endpoint (from connected_clients_history_api.go)
	router.HandleFunc("/api/v1/agents/connected-clients/history/{range}",
		authMiddleware.RequireAuthentication(h.handleConnectedClientsHistory)).Methods("GET", "OPTIONS")

	// Agent-specific metrics history endpoints
	router.HandleFunc("/api/v1/agents/{agentId}/system/history",
		authMiddleware.RequireAuthentication(h.handleAgentSystemHistory)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/{agentId}/network/history",
		authMiddleware.RequireAuthentication(h.handleAgentNetworkHistory)).Methods("GET", "OPTIONS")
}

// checkMetricsFlow checks the health of VPN metrics data flow
func (h *AgentMetricsAPIHandler) checkMetricsFlow(now time.Time) MetricsFlow {
	// Check if there are any active agents first
	agents := h.gateway.GetConnectedAgents()
	if len(agents) == 0 {
		// No active agents - metrics flow is not expected
		return MetricsFlow{
			Status:             "active",
			LastUpdateTime:     now,
			SecondsSinceUpdate: 0,
			Healthy:            true,
		}
	}

	// Get the last VPN metric timestamp from database
	lastMetricTime, err := h.gateway.dbManager.GetLastVPNMetricTime()
	if err != nil {
		// No metrics found or database error
		return MetricsFlow{
			Status:             "disconnected",
			LastUpdateTime:     time.Time{},
			SecondsSinceUpdate: 0,
			Healthy:            false,
		}
	}

	// Calculate seconds since last update
	secondsSinceUpdate := int(now.Sub(lastMetricTime).Seconds())

	// Check if metrics are fresh (within 30 seconds)
	healthy := secondsSinceUpdate <= 30
	status := "active"
	if !healthy {
		status = "disconnected"
	}

	return MetricsFlow{
		Status:             status,
		LastUpdateTime:     lastMetricTime,
		SecondsSinceUpdate: secondsSinceUpdate,
		Healthy:            healthy,
	}
}

// HistoricalMetricPoint represents a single historical data point
type HistoricalMetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// ServerMetricsHistoryResponse represents historical server metrics
type ServerMetricsHistoryResponse struct {
	Timestamp       time.Time                `json:"timestamp"`
	Data            []ServerHistoricalMetric `json:"data"`
	Count           int                      `json:"count"`
	IntervalSeconds int                      `json:"interval_seconds"`
	Source          string                   `json:"source"`
}

// ServerHistoricalMetric represents a single server metric snapshot
type ServerHistoricalMetric struct {
	Timestamp          time.Time `json:"timestamp"`
	CPUUsagePercent    float64   `json:"cpu_usage_percent"`
	MemoryUsagePercent float64   `json:"memory_usage_percent"`
}

// VPNMetricsHistoryResponse represents historical VPN metrics
type VPNMetricsHistoryResponse struct {
	Timestamp       time.Time             `json:"timestamp"`
	Data            []VPNHistoricalMetric `json:"data"`
	Count           int                   `json:"count"`
	IntervalSeconds int                   `json:"interval_seconds"`
	Source          string                `json:"source"`
}

// VPNHistoricalMetric represents a single VPN metric snapshot
type VPNHistoricalMetric struct {
	Timestamp             time.Time `json:"timestamp"`
	VPNLatencyMS          float64   `json:"vpn_latency_ms"`
	VPNThroughputMBPerSec float64   `json:"vpn_throughput_mb_per_sec"`
}

// handleServerMetricsHistory returns historical server metrics (CPU, Memory)
func (h *AgentMetricsAPIHandler) handleServerMetricsHistory(w http.ResponseWriter, r *http.Request) {
	// Get limit from query parameter (default 30)
	limitStr := r.URL.Query().Get("limit")
	limit := 30
	if limitStr != "" {
		if _, err := fmt.Sscanf(limitStr, "%d", &limit); err != nil {
			log.Printf("Warning: Failed to parse parameter: %v", err)
		}
	}

	// Validate limit
	if limit < 1 || limit > 200 {
		http.Error(w, "limit must be between 1 and 200", http.StatusBadRequest)
		return
	}

	if h.gateway.dbManager == nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	// Get historical server metrics from database
	query := `
		SELECT timestamp, cpu_usage_percent, memory_usage_percent
		FROM server_metrics_timeseries
		WHERE server_id = $1
		ORDER BY timestamp DESC
		LIMIT $2`

	serverID := "privycs-server" // Default server ID
	rows, err := h.gateway.dbManager.GetDB().Query(query, serverID, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query server metrics history: %v", err), http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var metrics []ServerHistoricalMetric
	for rows.Next() {
		var metric ServerHistoricalMetric
		if err := rows.Scan(&metric.Timestamp, &metric.CPUUsagePercent, &metric.MemoryUsagePercent); err != nil {
			http.Error(w, fmt.Sprintf("Failed to scan row: %v", err), http.StatusInternalServerError)
			return
		}
		metrics = append(metrics, metric)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, fmt.Sprintf("Row iteration error: %v", err), http.StatusInternalServerError)
		return
	}

	// Reverse to get chronological order (oldest first)
	for i, j := 0, len(metrics)-1; i < j; i, j = i+1, j-1 {
		metrics[i], metrics[j] = metrics[j], metrics[i]
	}

	response := ServerMetricsHistoryResponse{
		Timestamp:       time.Now(),
		Data:            metrics,
		Count:           len(metrics),
		IntervalSeconds: 2, // Agent writes every 2 seconds
		Source:          "database_historical",
	}

	h.sendJSON(w, response)
}

// handleVPNMetricsHistory returns historical VPN metrics (Latency, Bandwidth)
func (h *AgentMetricsAPIHandler) handleVPNMetricsHistory(w http.ResponseWriter, r *http.Request) {
	// Get limit from query parameter (default 30)
	limitStr := r.URL.Query().Get("limit")
	limit := 30
	if limitStr != "" {
		if _, err := fmt.Sscanf(limitStr, "%d", &limit); err != nil {
			log.Printf("Warning: Failed to parse parameter: %v", err)
		}
	}

	// Validate limit
	if limit < 1 || limit > 200 {
		http.Error(w, "limit must be between 1 and 200", http.StatusBadRequest)
		return
	}

	if h.gateway.dbManager == nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	// Get historical VPN metrics from wireguard_metrics_timeseries table
	// Aggregate by time bucket to get average latency (excluding zeros) and total throughput
	query := `
		SELECT
			time,
			AVG(CASE WHEN latency_ms > 0 THEN latency_ms ELSE NULL END) as avg_latency,
			SUM(rx_rate_bytes_per_sec + tx_rate_bytes_per_sec) as total_throughput_bytes
		FROM wireguard_metrics_timeseries
		WHERE agent_id = $1
		GROUP BY time
		ORDER BY time DESC
		LIMIT $2`

	agentID := "agent-privycs-dev" // Default agent ID
	rows, err := h.gateway.dbManager.GetDB().Query(query, agentID, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query VPN metrics history: %v", err), http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var metrics []VPNHistoricalMetric
	for rows.Next() {
		var metric VPNHistoricalMetric
		var latencyMS *float64 // Nullable for cases where all values are 0
		var throughputBytes *float64
		if err := rows.Scan(&metric.Timestamp, &latencyMS, &throughputBytes); err != nil {
			http.Error(w, fmt.Sprintf("Failed to scan row: %v", err), http.StatusInternalServerError)
			return
		}

		// Handle nullable latency (AVG returns NULL when all values filtered out)
		if latencyMS != nil {
			metric.VPNLatencyMS = *latencyMS
		} else {
			metric.VPNLatencyMS = 0
		}

		// Handle nullable throughput
		if throughputBytes != nil {
			// Convert bytes per second to megabytes per second
			metric.VPNThroughputMBPerSec = *throughputBytes / (1024 * 1024)
		} else {
			metric.VPNThroughputMBPerSec = 0
		}

		metrics = append(metrics, metric)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, fmt.Sprintf("Row iteration error: %v", err), http.StatusInternalServerError)
		return
	}

	// Reverse to get chronological order (oldest first)
	for i, j := 0, len(metrics)-1; i < j; i, j = i+1, j-1 {
		metrics[i], metrics[j] = metrics[j], metrics[i]
	}

	response := VPNMetricsHistoryResponse{
		Timestamp:       time.Now(),
		Data:            metrics,
		Count:           len(metrics),
		IntervalSeconds: 2, // Agent writes every 2 seconds
		Source:          "database_historical",
	}

	h.sendJSON(w, response)
}

// sendJSON sends JSON response with proper headers
func (h *AgentMetricsAPIHandler) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, fmt.Sprintf("Failed to encode JSON response: %v", err), http.StatusInternalServerError)
	}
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

	type SystemMetricPoint struct {
		Time              time.Time `json:"time"`
		CPUUsagePercent   float64   `json:"cpu_usage_percent"`
		MemoryUsedPercent float64   `json:"memory_used_percent"`
		NetworkRxBytes    int64     `json:"network_rx_bytes"`
		NetworkTxBytes    int64     `json:"network_tx_bytes"`
		VPNConnections    int       `json:"vpn_connections"`
		UptimeSeconds     int       `json:"system_uptime_seconds"`
		LoadAvg1m         float64   `json:"system_load_avg_1m"`
		LoadAvg5m         float64   `json:"system_load_avg_5m"`
		LoadAvg15m        float64   `json:"system_load_avg_15m"`
		Processes         int       `json:"system_processes"`
		OSName            string    `json:"os_name"`
		OSVersion         string    `json:"os_version"`
		KernelVersion     string    `json:"kernel_version"`
		Architecture      string    `json:"architecture"`
		CPUModel          string    `json:"cpu_model"`
		CPUCores          int       `json:"cpu_cores"`
		CPUThreads        int       `json:"cpu_threads"`
		PrimaryInterface  string    `json:"primary_interface"`
		RootDiskUsageGB   float64   `json:"root_disk_usage_gb"`
		RootDiskTotalGB   float64   `json:"root_disk_total_gb"`
	}

	var metrics []SystemMetricPoint
	for rows.Next() {
		var m SystemMetricPoint
		if err := rows.Scan(
			&m.Time,
			&m.CPUUsagePercent,
			&m.MemoryUsedPercent,
			&m.NetworkRxBytes,
			&m.NetworkTxBytes,
			&m.VPNConnections,
			&m.UptimeSeconds,
			&m.LoadAvg1m,
			&m.LoadAvg5m,
			&m.LoadAvg15m,
			&m.Processes,
			&m.OSName,
			&m.OSVersion,
			&m.KernelVersion,
			&m.Architecture,
			&m.CPUModel,
			&m.CPUCores,
			&m.CPUThreads,
			&m.PrimaryInterface,
			&m.RootDiskUsageGB,
			&m.RootDiskTotalGB,
		); err != nil {
			continue
		}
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

// handleAgentNetworkHistory returns agent-specific network metrics history aggregated across all interfaces
func (h *AgentMetricsAPIHandler) handleAgentNetworkHistory(w http.ResponseWriter, r *http.Request) {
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

	// Query network_metrics_timeseries aggregated by time (sum across all interfaces)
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
			AND time >= NOW() - INTERVAL '10 minutes'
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

	type NetworkMetricPoint struct {
		Time          time.Time `json:"time"`
		RxBytes       int64     `json:"rx_bytes"`
		TxBytes       int64     `json:"tx_bytes"`
		RxPackets     int64     `json:"rx_packets"`
		TxPackets     int64     `json:"tx_packets"`
		RxBytesPerSec float64   `json:"rx_bytes_per_sec"`
		TxBytesPerSec float64   `json:"tx_bytes_per_sec"`
	}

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
