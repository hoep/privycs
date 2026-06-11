package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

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
			logger.Warning("Failed to parse parameter: %v", err)
		}
	}

	// Validate limit
	if limit < 1 || limit > 200 {
		respondWithError(w, http.StatusBadRequest, "limit must be between 1 and 200", nil)
		return
	}

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database unavailable", nil)
		return
	}

	// Get historical server metrics from database
	query := `
		SELECT timestamp, cpu_usage_percent, memory_usage_percent, disk_usage_percent
		FROM server_metrics_timeseries
		WHERE server_id = $1
		ORDER BY timestamp DESC
		LIMIT $2`

	// Optional ?server_id= selects a specific server; default is the gateway
	// host's own canonical id (matches the writer default in
	// server_metrics_repository), so the existing no-param dashboard call keeps
	// working.
	serverID := r.URL.Query().Get("server_id")
	if serverID == "" {
		serverID = "privycs-server"
	}
	rows, err := h.gateway.dbManager.GetDB().QueryContext(r.Context(), query, serverID, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query server metrics history", err)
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
			respondWithError(w, http.StatusInternalServerError, "Failed to scan row", err)
			return
		}
		metrics = append(metrics, metric)
	}

	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Row iteration error", err)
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
			logger.Warning("Failed to parse parameter: %v", err)
		}
	}

	// Validate limit
	if limit < 1 || limit > 200 {
		respondWithError(w, http.StatusBadRequest, "limit must be between 1 and 200", nil)
		return
	}

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database unavailable", nil)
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

	// Optional ?agent_id= selects a specific agent. With no param (the dashboard
	// call) default to the agent with the most recent VPN metrics rather than a
	// hardcoded one, so the view shows live data instead of one fixed agent.
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		_ = h.gateway.dbManager.GetDB().QueryRowContext(r.Context(),
			`SELECT agent_id FROM wireguard_metrics_timeseries ORDER BY time DESC LIMIT 1`,
		).Scan(&agentID)
	}
	rows, err := h.gateway.dbManager.GetDB().QueryContext(r.Context(), query, agentID, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query VPN metrics history", err)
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
			respondWithError(w, http.StatusInternalServerError, "Failed to scan row", err)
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
		respondWithError(w, http.StatusInternalServerError, "Row iteration error", err)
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
		respondWithError(w, http.StatusServiceUnavailable, "Database unavailable", nil)
		return
	}

	vpnMetrics, err := h.gateway.dbManager.GetVPNAggregatedMetrics()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get bandwidth", err)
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
			logger.Warning("Failed to parse parameter: %v", err)
		}
	}

	if limit < 1 || limit > 200 {
		respondWithError(w, http.StatusBadRequest, "limit must be between 1 and 200", nil)
		return
	}

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database unavailable", nil)
		return
	}

	// Compute per-agent deltas first (PARTITION BY agent_id), filter negative deltas
	// from counter resets, then sum valid rates into 5-second time buckets.
	query := `
		WITH per_agent_time AS (
			SELECT agent_id, time,
				SUM(rx_bytes) as rx_bytes,
				SUM(tx_bytes) as tx_bytes
			FROM network_metrics_timeseries
			GROUP BY agent_id, time
			ORDER BY agent_id, time DESC
		),
		ranked AS (
			SELECT *, ROW_NUMBER() OVER (PARTITION BY agent_id ORDER BY time DESC) as rn
			FROM per_agent_time
		),
		recent AS (
			SELECT * FROM ranked WHERE rn <= $1
		),
		per_agent_deltas AS (
			SELECT agent_id, time,
				rx_bytes - LAG(rx_bytes) OVER (PARTITION BY agent_id ORDER BY time) as rx_delta,
				tx_bytes - LAG(tx_bytes) OVER (PARTITION BY agent_id ORDER BY time) as tx_delta,
				EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id ORDER BY time))) as time_diff
			FROM recent
		),
		valid_rates AS (
			SELECT time,
				(rx_delta / time_diff) as rx_rate,
				(tx_delta / time_diff) as tx_rate
			FROM per_agent_deltas
			WHERE time_diff > 0 AND rx_delta >= 0 AND tx_delta >= 0
		),
		bucketed AS (
			SELECT
				date_trunc('second', time) +
					((EXTRACT(SECOND FROM time)::int / 5) * 5) * INTERVAL '1 second' as bucket,
				SUM(rx_rate)::bigint as rx_bytes_per_sec,
				SUM(tx_rate)::bigint as tx_bytes_per_sec
			FROM valid_rates
			GROUP BY bucket
		)
		SELECT bucket as time,
			rx_bytes_per_sec,
			tx_bytes_per_sec,
			COALESCE((rx_bytes_per_sec + tx_bytes_per_sec) / (1024.0 * 1024.0 * 8.0), 0) as bandwidth_mbps
		FROM bucketed
		ORDER BY bucket ASC
		LIMIT $2`

	rows, err := h.gateway.dbManager.GetDB().QueryContext(r.Context(), query, limit+1, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query bandwidth history", err)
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
		if err := rows.Scan(&point.Timestamp, &point.RxBytesPerSec, &point.TxBytesPerSec, &point.BandwidthMbps); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to scan row", err)
			return
		}
		dataPoints = append(dataPoints, point)
	}

	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Row iteration error", err)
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
		respondWithError(w, http.StatusServiceUnavailable, "Database unavailable", nil)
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
		// CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits + IPSec connections
		limit = 20
		query = `
			WITH time_buckets AS (
				-- Generate consistent time buckets so we always have a timeline
				-- even when no WireGuard clients are connected
				SELECT generate_series(
					date_trunc('hour', NOW() - INTERVAL '1 hour') + INTERVAL '3 minutes' * floor(EXTRACT(minute FROM NOW() - INTERVAL '1 hour') / 3),
					NOW(),
					INTERVAL '3 minutes'
				) as bucket
			),
			wg_buckets AS (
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
			-- WireGuard overlay exit counts from timeseries (historical, not constant)
			wg_exit_buckets AS (
				SELECT
					date_trunc('hour', wm.time) + INTERVAL '3 minutes' * floor(EXTRACT(minute FROM wm.time) / 3) as bucket,
					COUNT(DISTINCT wm.interface_name) as exit_count
				FROM wireguard_metrics_timeseries wm
				WHERE wm.time >= NOW() - INTERVAL '1 hour'
				  AND wm.interface_name LIKE '%@ns-%'
				  AND wm.peer_public_key IS NULL
				  AND wm.connected_peers > 0
				GROUP BY bucket
			),
			-- OpenVPN exit counts from timeseries (use current as fallback)
			ovpn_exit_count AS (
				SELECT COUNT(*) as count FROM openvpn_overlay_exits
				WHERE network_namespace IS NOT NULL AND network_namespace != ''
				  AND is_active = true
			),
			-- OpenVPN client counts
			ovpn_client_count AS (
				SELECT COUNT(*) as count FROM openvpn_clients c
				JOIN openvpn_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			),
			-- IPSec connection counts
			ipsec_conn_count AS (
				SELECT COUNT(*) as count FROM ipsec_connections c
				JOIN ipsec_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			)
			SELECT
				tb.bucket as time,
				(COALESCE(wct.wg_clients, 0) +
				 COALESCE(web.exit_count, 0) +
				 COALESCE((SELECT count FROM ovpn_exit_count), 0) +
				 COALESCE((SELECT count FROM ovpn_client_count), 0) +
				 COALESCE((SELECT count FROM ipsec_conn_count), 0))::int as total_connected_clients
			FROM time_buckets tb
			LEFT JOIN wg_client_totals wct ON wct.bucket = tb.bucket
			LEFT JOIN wg_exit_buckets web ON web.bucket = tb.bucket
			ORDER BY tb.bucket DESC
			LIMIT $1`
		args = []interface{}{limit}

	case "1d":
		// Hourly aggregation for last 24 hours
		// CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits + IPSec connections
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
			-- WireGuard overlay exit counts from hourly timeseries (historical)
			wg_exit_hourly AS (
				SELECT
					date_trunc('hour', wm.time) as hour,
					COUNT(DISTINCT wm.interface_name) as exit_count
				FROM wireguard_metrics_timeseries wm
				WHERE wm.time >= NOW() - INTERVAL '1 day'
				  AND wm.interface_name LIKE '%@ns-%'
				  AND wm.peer_public_key IS NULL
				  AND wm.connected_peers > 0
				GROUP BY date_trunc('hour', wm.time)
			),
			-- OpenVPN exit counts (current, no hourly timeseries available)
			ovpn_exit_count AS (
				SELECT COUNT(*) as count FROM openvpn_overlay_exits
				WHERE network_namespace IS NOT NULL AND network_namespace != ''
				  AND is_active = true
			),
			-- OpenVPN client counts
			ovpn_client_count AS (
				SELECT COUNT(*) as count FROM openvpn_clients c
				JOIN openvpn_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			),
			-- IPSec connection counts
			ipsec_conn_count AS (
				SELECT COUNT(*) as count FROM ipsec_connections c
				JOIN ipsec_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			)
			SELECT
				wh.hour as time,
				(wh.wg_clients +
				 COALESCE(weh.exit_count, 0) +
				 COALESCE((SELECT count FROM ovpn_exit_count), 0) +
				 COALESCE((SELECT count FROM ovpn_client_count), 0) +
				 COALESCE((SELECT count FROM ipsec_conn_count), 0))::int as total_connected_clients
			FROM wg_hourly wh
			LEFT JOIN wg_exit_hourly weh ON weh.hour = wh.hour
			ORDER BY wh.hour DESC
			LIMIT $1`
		args = []interface{}{limit}

	case "1w":
		// Use pre-aggregated 12-hourly table for 1 week
		// Only use historical data - do NOT mix with current counts
		limit = 14
		query = `
			SELECT bucket as time, connected_clients as total_connected_clients
			FROM connected_clients_12hourly
			WHERE bucket >= NOW() - INTERVAL '7 days'
			ORDER BY bucket DESC
			LIMIT $1`
		args = []interface{}{limit}

	case "1mo":
		// Use pre-aggregated daily table for 1 month
		// Only use historical data - do NOT mix with current counts
		limit = 30
		query = `
			SELECT day as time, connected_clients as total_connected_clients
			FROM connected_clients_daily
			WHERE day >= NOW() - INTERVAL '30 days'
			ORDER BY day DESC
			LIMIT $1`
		args = []interface{}{limit}

	default:
		// Default fallback uses same logic as 1h
		// CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits + IPSec connections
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
			),
			ipsec_conn_count AS (
				SELECT COUNT(*) as count FROM ipsec_connections c
				JOIN ipsec_interfaces i ON c.interface_id = i.id
				WHERE c.is_connected = true
				  AND i.interface_role NOT IN ('overlay_providers', 'overlay')
			)
			SELECT
				wct.bucket as time,
				(wct.wg_clients +
				 COALESCE((SELECT count FROM wg_exit_count), 0) +
				 COALESCE((SELECT count FROM ovpn_client_count), 0) +
				 COALESCE((SELECT count FROM ovpn_exit_count), 0) +
				 COALESCE((SELECT count FROM ipsec_conn_count), 0))::int as total_connected_clients
			FROM wg_client_totals wct
			ORDER BY wct.bucket DESC
			LIMIT $1`
		args = []interface{}{limit}
	}

	rows, err := h.gateway.dbManager.GetDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query connected clients history", err)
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
			respondWithError(w, http.StatusInternalServerError, "Failed to scan row", err)
			return
		}
		dataPoints = append(dataPoints, point)
	}

	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Row iteration error", err)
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
