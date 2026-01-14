package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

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
	DiskUsagePercent   float64   `json:"disk_usage_percent"`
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
		SELECT timestamp, cpu_usage_percent, memory_usage_percent, disk_usage_percent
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
		if err := rows.Scan(&metric.Timestamp, &metric.CPUUsagePercent, &metric.MemoryUsagePercent, &metric.DiskUsagePercent); err != nil {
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

// BandwidthResponse represents bandwidth metrics response
type BandwidthResponse struct {
	Timestamp          time.Time `json:"timestamp"`
	TotalBandwidthMbps float64   `json:"total_bandwidth_mbps"`
	Source             string    `json:"source"`
}

// BandwidthHistoryResponse represents historical bandwidth data
type BandwidthHistoryResponse struct {
	Timestamp time.Time                  `json:"timestamp"`
	Data      []BandwidthHistoricalPoint `json:"data"`
	Count     int                        `json:"count"`
	Source    string                     `json:"source"`
}

// BandwidthHistoricalPoint represents a single bandwidth data point
type BandwidthHistoricalPoint struct {
	Timestamp     time.Time `json:"timestamp"`
	BandwidthMbps float64   `json:"bandwidth_mbps"`
	TxBytesPerSec int64     `json:"tx_bytes_per_sec"`
	RxBytesPerSec int64     `json:"rx_bytes_per_sec"`
}

// handleCurrentBandwidth returns current total bandwidth across all agents
func (h *AgentMetricsAPIHandler) handleCurrentBandwidth(w http.ResponseWriter, r *http.Request) {
	if h.gateway.dbManager == nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	vpnMetrics, err := h.gateway.dbManager.GetVPNAggregatedMetrics()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get bandwidth: %v", err), http.StatusInternalServerError)
		return
	}

	response := BandwidthResponse{
		Timestamp:          time.Now(),
		TotalBandwidthMbps: vpnMetrics.BandwidthMbps,
		Source:             "database_aggregated",
	}

	h.sendJSON(w, response)
}

// handleBandwidthHistory returns historical bandwidth data from raw network timeseries
func (h *AgentMetricsAPIHandler) handleBandwidthHistory(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 50 // Default 50 raw data points (5-second intervals)
	if limitStr != "" {
		if _, err := fmt.Sscanf(limitStr, "%d", &limit); err != nil {
			log.Printf("Warning: Failed to parse parameter: %v", err)
		}
	}

	if limit < 1 || limit > 200 {
		http.Error(w, "limit must be between 1 and 200", http.StatusBadRequest)
		return
	}

	if h.gateway.dbManager == nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	// Raw network timeseries data aggregated across all agents (5-second intervals)
	// Fetch limit+1 rows to ensure we can calculate deltas for 'limit' rows
	query := `
		WITH time_aggregated AS (
			SELECT
				time,
				SUM(rx_bytes) as total_rx_bytes,
				SUM(tx_bytes) as total_tx_bytes
			FROM network_metrics_timeseries
			GROUP BY time
			ORDER BY time DESC
			LIMIT $1
		),
		with_deltas AS (
			SELECT
				time,
				total_rx_bytes,
				total_tx_bytes,
				LAG(total_rx_bytes) OVER (ORDER BY time) as prev_rx_bytes,
				LAG(total_tx_bytes) OVER (ORDER BY time) as prev_tx_bytes,
				LAG(time) OVER (ORDER BY time) as prev_time
			FROM time_aggregated
		)
		SELECT
			time,
			COALESCE((
				CASE
					WHEN prev_rx_bytes IS NOT NULL AND prev_time IS NOT NULL
					THEN (total_rx_bytes - prev_rx_bytes + total_tx_bytes - prev_tx_bytes) / GREATEST(EXTRACT(EPOCH FROM (time - prev_time)), 1)
					ELSE 0
				END
			) / (1024.0 * 1024.0 * 8.0), 0) as bandwidth_mbps,
			CASE
				WHEN prev_tx_bytes IS NOT NULL AND prev_time IS NOT NULL
				THEN ((total_tx_bytes - prev_tx_bytes) / GREATEST(EXTRACT(EPOCH FROM (time - prev_time)), 1))::bigint
				ELSE 0
			END as tx_bytes_per_sec,
			CASE
				WHEN prev_rx_bytes IS NOT NULL AND prev_time IS NOT NULL
				THEN ((total_rx_bytes - prev_rx_bytes) / GREATEST(EXTRACT(EPOCH FROM (time - prev_time)), 1))::bigint
				ELSE 0
			END as rx_bytes_per_sec
		FROM with_deltas
		WHERE prev_time IS NOT NULL
		ORDER BY time ASC
		LIMIT $2`

	// Fetch limit+1 rows so LAG can calculate delta for 'limit' rows
	rows, err := h.gateway.dbManager.GetDB().Query(query, limit+1, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query bandwidth history: %v", err), http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var dataPoints []BandwidthHistoricalPoint
	for rows.Next() {
		var point BandwidthHistoricalPoint
		if err := rows.Scan(&point.Timestamp, &point.BandwidthMbps, &point.TxBytesPerSec, &point.RxBytesPerSec); err != nil {
			http.Error(w, fmt.Sprintf("Failed to scan row: %v", err), http.StatusInternalServerError)
			return
		}
		dataPoints = append(dataPoints, point)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, fmt.Sprintf("Row iteration error: %v", err), http.StatusInternalServerError)
		return
	}

	// Data is already in chronological order (ASC) from query

	response := BandwidthHistoryResponse{
		Timestamp: time.Now(),
		Data:      dataPoints,
		Count:     len(dataPoints),
		Source:    "database_raw_timeseries",
	}

	h.sendJSON(w, response)
}

// ConnectedClientsHistoryResponse represents historical connected clients data
type ConnectedClientsHistoryResponse struct {
	Timestamp time.Time                      `json:"timestamp"`
	Data      []ConnectedClientsHistoryPoint `json:"data"`
	Count     int                            `json:"count"`
	Range     string                         `json:"range"`
	Source    string                         `json:"source"`
}

// ConnectedClientsHistoryPoint represents a single connected clients data point
type ConnectedClientsHistoryPoint struct {
	Timestamp        time.Time `json:"timestamp"`
	ConnectedClients int       `json:"connected_clients"`
}

// handleConnectedClientsHistory returns historical connected clients data
func (h *AgentMetricsAPIHandler) handleConnectedClientsHistory(w http.ResponseWriter, r *http.Request) {
	if h.gateway.dbManager == nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	// Get range from URL path parameter
	vars := mux.Vars(r)
	rangeParam := vars["range"]
	if rangeParam == "" {
		rangeParam = "1h"
	}

	// Map range to interval and limit with time bucketing
	var query string
	var limit int
	var args []interface{}

	switch rangeParam {
	case "1h":
		// 3-minute bucket aggregation for 1h
		// CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits
		limit = 20
		query = `
			WITH wg_buckets AS (
				-- WireGuard client connections (regular interfaces, NOT overlay providers)
				SELECT
					date_trunc('hour', wm.time) + INTERVAL '3 minutes' * floor(EXTRACT(minute FROM wm.time) / 3) as bucket,
					wm.interface_name,
					MAX(wm.connected_peers) as max_per_interface
				FROM wireguard_metrics_timeseries wm
				JOIN wireguard_interfaces wi ON wm.interface_name = wi.interface_name
				WHERE wm.time >= NOW() - INTERVAL '1 hour'
				  AND wm.peer_public_key IS NULL
				  AND wm.connected_peers > 0
				  AND wi.interface_role != 'overlay_providers'
				  AND wm.interface_name NOT LIKE '%@ns-%'
				GROUP BY bucket, wm.interface_name
			),
			wg_client_totals AS (
				SELECT bucket, SUM(max_per_interface)::int as wg_clients
				FROM wg_buckets
				GROUP BY bucket
			),
			-- VPN Provider exit counts (WireGuard overlay exits)
			wg_exit_count AS (
				SELECT COUNT(*) as count FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wi.interface_role = 'overlay_providers'
				  AND wp.network_namespace IS NOT NULL
				  AND wp.is_connected = true
			),
			-- OpenVPN client counts
			ovpn_client_count AS (
				SELECT COUNT(*) as count FROM openvpn_clients c
				JOIN openvpn_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			),
			-- OpenVPN exit counts
			ovpn_exit_count AS (
				SELECT COUNT(*) as count FROM openvpn_overlay_exits
				WHERE network_namespace IS NOT NULL AND network_namespace != ''
			)
			SELECT
				wct.bucket as time,
				(wct.wg_clients +
				 COALESCE((SELECT count FROM wg_exit_count), 0) +
				 COALESCE((SELECT count FROM ovpn_client_count), 0) +
				 COALESCE((SELECT count FROM ovpn_exit_count), 0))::int as total_connected_clients
			FROM wg_client_totals wct
			ORDER BY wct.bucket DESC
			LIMIT $1`
		args = []interface{}{limit}

	case "1d":
		// Hourly aggregation for last 24 hours
		// CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits
		// JOIN with wireguard_interfaces to exclude overlay_providers from hourly (they're added separately)
		limit = 24
		query = `
			WITH wg_hourly AS (
				SELECT
					date_trunc('hour', wmh.time) as hour,
					SUM(wmh.connected_peers)::int as wg_clients
				FROM wireguard_metrics_hourly wmh
				JOIN wireguard_interfaces wi ON wmh.interface_name = wi.interface_name
				WHERE wmh.time >= NOW() - INTERVAL '1 day'
				  AND wmh.connected_peers > 0
				  AND wmh.peer_public_key = ''
				  AND wi.interface_role != 'overlay_providers'
				  AND wmh.interface_name NOT LIKE '%@ns-%'
				GROUP BY date_trunc('hour', wmh.time)
			),
			-- VPN Provider exit counts (WireGuard overlay exits)
			wg_exit_count AS (
				SELECT COUNT(*) as count FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wi.interface_role = 'overlay_providers'
				  AND wp.network_namespace IS NOT NULL
				  AND wp.is_connected = true
			),
			-- OpenVPN client counts
			ovpn_client_count AS (
				SELECT COUNT(*) as count FROM openvpn_clients c
				JOIN openvpn_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			),
			-- OpenVPN exit counts
			ovpn_exit_count AS (
				SELECT COUNT(*) as count FROM openvpn_overlay_exits
				WHERE network_namespace IS NOT NULL AND network_namespace != ''
			)
			SELECT
				wh.hour as time,
				(wh.wg_clients +
				 COALESCE((SELECT count FROM wg_exit_count), 0) +
				 COALESCE((SELECT count FROM ovpn_client_count), 0) +
				 COALESCE((SELECT count FROM ovpn_exit_count), 0))::int as total_connected_clients
			FROM wg_hourly wh
			ORDER BY wh.hour DESC
			LIMIT $1`
		args = []interface{}{limit}

	case "1w":
		// Use pre-aggregated 12-hourly table for 1 week
		// CONSOLIDATED: Add current exit/OpenVPN counts to historical WireGuard data
		limit = 14
		query = `
			WITH pre_agg AS (
				SELECT bucket, connected_clients as wg_clients
				FROM connected_clients_12hourly
				WHERE bucket >= NOW() - INTERVAL '7 days'
			),
			wg_exit_count AS (
				SELECT COUNT(*) as count FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wi.interface_role = 'overlay_providers'
				  AND wp.network_namespace IS NOT NULL
				  AND wp.is_connected = true
			),
			ovpn_client_count AS (
				SELECT COUNT(*) as count FROM openvpn_clients c
				JOIN openvpn_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			),
			ovpn_exit_count AS (
				SELECT COUNT(*) as count FROM openvpn_overlay_exits
				WHERE network_namespace IS NOT NULL AND network_namespace != ''
			)
			SELECT
				pa.bucket as time,
				(pa.wg_clients +
				 COALESCE((SELECT count FROM wg_exit_count), 0) +
				 COALESCE((SELECT count FROM ovpn_client_count), 0) +
				 COALESCE((SELECT count FROM ovpn_exit_count), 0))::int as total_connected_clients
			FROM pre_agg pa
			ORDER BY pa.bucket DESC
			LIMIT $1`
		args = []interface{}{limit}

	case "1mo":
		// Use pre-aggregated daily table for 1 month
		// CONSOLIDATED: Add current exit/OpenVPN counts to historical WireGuard data
		limit = 30
		query = `
			WITH pre_agg AS (
				SELECT day, connected_clients as wg_clients
				FROM connected_clients_daily
				WHERE day >= NOW() - INTERVAL '30 days'
			),
			wg_exit_count AS (
				SELECT COUNT(*) as count FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wi.interface_role = 'overlay_providers'
				  AND wp.network_namespace IS NOT NULL
				  AND wp.is_connected = true
			),
			ovpn_client_count AS (
				SELECT COUNT(*) as count FROM openvpn_clients c
				JOIN openvpn_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			),
			ovpn_exit_count AS (
				SELECT COUNT(*) as count FROM openvpn_overlay_exits
				WHERE network_namespace IS NOT NULL AND network_namespace != ''
			)
			SELECT
				pa.day as time,
				(pa.wg_clients +
				 COALESCE((SELECT count FROM wg_exit_count), 0) +
				 COALESCE((SELECT count FROM ovpn_client_count), 0) +
				 COALESCE((SELECT count FROM ovpn_exit_count), 0))::int as total_connected_clients
			FROM pre_agg pa
			ORDER BY pa.day DESC
			LIMIT $1`
		args = []interface{}{limit}

	default:
		// Default fallback uses same logic as 1h
		// CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits
		limit = 20
		rangeParam = "1h"
		query = `
			WITH wg_buckets AS (
				SELECT
					to_timestamp(floor(extract(epoch from wm.time) / 180) * 180) as bucket,
					wm.interface_name,
					MAX(wm.connected_peers) as max_per_interface
				FROM wireguard_metrics_timeseries wm
				JOIN wireguard_interfaces wi ON wm.interface_name = wi.interface_name
				WHERE wm.time >= NOW() - INTERVAL '1 hour'
				  AND wm.peer_public_key IS NULL
				  AND wm.connected_peers > 0
				  AND wi.interface_role != 'overlay_providers'
				  AND wm.interface_name NOT LIKE '%@ns-%'
				GROUP BY bucket, wm.interface_name
			),
			wg_client_totals AS (
				SELECT bucket, SUM(max_per_interface)::int as wg_clients
				FROM wg_buckets
				GROUP BY bucket
			),
			wg_exit_count AS (
				SELECT COUNT(*) as count FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wi.interface_role = 'overlay_providers'
				  AND wp.network_namespace IS NOT NULL
				  AND wp.is_connected = true
			),
			ovpn_client_count AS (
				SELECT COUNT(*) as count FROM openvpn_clients c
				JOIN openvpn_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			),
			ovpn_exit_count AS (
				SELECT COUNT(*) as count FROM openvpn_overlay_exits
				WHERE network_namespace IS NOT NULL AND network_namespace != ''
			)
			SELECT
				wct.bucket as time,
				(wct.wg_clients +
				 COALESCE((SELECT count FROM wg_exit_count), 0) +
				 COALESCE((SELECT count FROM ovpn_client_count), 0) +
				 COALESCE((SELECT count FROM ovpn_exit_count), 0))::int as total_connected_clients
			FROM wg_client_totals wct
			ORDER BY wct.bucket DESC
			LIMIT $1`
		args = []interface{}{limit}
	}

	rows, err := h.gateway.dbManager.GetDB().Query(query, args...)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query connected clients history: %v", err), http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var dataPoints []ConnectedClientsHistoryPoint
	for rows.Next() {
		var point ConnectedClientsHistoryPoint
		if err := rows.Scan(&point.Timestamp, &point.ConnectedClients); err != nil {
			http.Error(w, fmt.Sprintf("Failed to scan row: %v", err), http.StatusInternalServerError)
			return
		}
		dataPoints = append(dataPoints, point)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, fmt.Sprintf("Row iteration error: %v", err), http.StatusInternalServerError)
		return
	}

	// Reverse chronological order
	for i, j := 0, len(dataPoints)-1; i < j; i, j = i+1, j-1 {
		dataPoints[i], dataPoints[j] = dataPoints[j], dataPoints[i]
	}

	response := ConnectedClientsHistoryResponse{
		Timestamp: time.Now(),
		Data:      dataPoints,
		Count:     len(dataPoints),
		Range:     rangeParam,
		Source:    "database_historical",
	}

	h.sendJSON(w, response)
}
