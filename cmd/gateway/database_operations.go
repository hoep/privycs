package main

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// DatabaseManager handles all database operations
type DatabaseManager struct {
	db                      *sql.DB
	serverMetricsRepository *ServerMetricsRepository
}

// AgentSummary represents aggregated summary data from database queries
type AgentSummary struct {
	TotalAgents        int
	VPNEndpoints       int
	ConnectedClients   int
	TotalPeers         int
	WireguardEndpoints int
	OpenVPNEndpoints   int
}

// VPNAggregatedMetrics represents aggregated VPN metrics from database queries
type VPNAggregatedMetrics struct {
	BandwidthMbps    float64
	TrafficBytes     int64
	TrafficFormatted string
	AvgLatencyMs     float64
	AvgPacketLoss    float64
}

// AgentStatusInfo represents per-agent status information from database queries
type AgentStatusInfo struct {
	AgentID          string
	Status           string
	VPNEndpoints     int
	ConnectedClients int
	BandwidthMbps    float64
	TrafficFormatted string
	LastSeen         time.Time
}

// NewDatabaseManager creates a new database manager
func NewDatabaseManager(connectionString string) (*DatabaseManager, error) {
	fmt.Printf("DEBUG: Attempting database connection with: %s\n", connectionString)

	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Set connection pool settings BEFORE ping
	db.SetMaxOpenConns(1)                   // Reduce to 1 for testing
	db.SetMaxIdleConns(1)                   // Reduce to 1 for testing
	db.SetConnMaxLifetime(30 * time.Second) // Shorter lifetime for testing

	fmt.Printf("DEBUG: Testing database connection...\n")

	// Test connection with timeout
	if err := db.Ping(); err != nil {
		db.Close() // Close connection on ping failure
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	fmt.Printf("DEBUG: Database connection successful!\n")

	// Initialize server metrics repository
	serverMetricsRepo := NewServerMetricsRepository(db)

	// Ensure server metrics table exists
	if err := serverMetricsRepo.EnsureTableExists(); err != nil {
		fmt.Printf("DEBUG: Failed to create server metrics table: %v\n", err)
	} else {
		fmt.Printf("DEBUG: Server metrics table ready\n")
	}

	// log.Println("Connected to PostgreSQL database")
	return &DatabaseManager{
		db:                      db,
		serverMetricsRepository: serverMetricsRepo,
	}, nil
}

// WriteNetworkMetrics writes network metrics to network_metrics_timeseries table
func (dm *DatabaseManager) WriteNetworkMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "network" {
			continue
		}

		_, err := dm.db.Exec(`
			INSERT INTO network_metrics_timeseries (
				time, agent_id, interface_name, rx_bytes, tx_bytes, 
				rx_packets, tx_packets, interface_status, 
				interface_speed_mbps, system_uptime_seconds
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`,
			metric.Timestamp, agentID,
			getStringValue(metric.Data, "interface_name", "unknown"),
			getInt64Value(metric.Data, "bytes_received", 0),
			getInt64Value(metric.Data, "bytes_sent", 0),
			getInt64Value(metric.Data, "packets_received", 0),
			getInt64Value(metric.Data, "packets_sent", 0),
			getStringValue(metric.Data, "interface_status", "unknown"),
			getIntValue(metric.Data, "interface_speed_mbps", 0),
			getIntValue(metric.Data, "system_uptime_seconds", 0))

		if err != nil {
			return fmt.Errorf("failed to write network metric: %w", err)
		}
	}

	return nil
}

// WriteSystemMetrics writes system metrics to system_metrics_timeseries table
func (dm *DatabaseManager) WriteSystemMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "system" {
			continue
		}

		_, err := dm.db.Exec(`
			INSERT INTO system_metrics_timeseries (
				time, agent_id, cpu_usage_percent, cpu_cores,
				memory_total_bytes, memory_used_bytes, memory_available_bytes, memory_used_percent,
				network_total_rx_bytes, network_total_tx_bytes, network_active_connections, network_interfaces_count,
				vpn_active_connections, vpn_total_peers, vpn_interfaces_count,
				system_uptime_seconds, system_load_avg_1m, system_load_avg_5m, system_load_avg_15m, system_processes
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
		`,
			metric.Timestamp, agentID,
			getFloat64Value(metric.Data, "cpu_usage", 0.0),
			getIntValue(metric.Data, "cpu_cores", 0),
			getInt64Value(metric.Data, "memory_total", 0),
			getInt64Value(metric.Data, "memory_used", 0),
			getInt64Value(metric.Data, "memory_available", 0),
			getFloat64Value(metric.Data, "memory_usage", 0.0),
			getInt64Value(metric.Data, "network_total_rx_bytes", 0),
			getInt64Value(metric.Data, "network_total_tx_bytes", 0),
			getIntValue(metric.Data, "network_active_connections", 0),
			getIntValue(metric.Data, "network_interfaces_count", 0),
			getIntValue(metric.Data, "vpn_active_connections", 0),
			getIntValue(metric.Data, "vpn_total_peers", 0),
			getIntValue(metric.Data, "vpn_interfaces_count", 0),
			getIntValue(metric.Data, "uptime_seconds", 0),
			getFloat64Value(metric.Data, "load_average_1m", 0.0),
			getFloat64Value(metric.Data, "load_average_5m", 0.0),
			getFloat64Value(metric.Data, "load_average_15m", 0.0),
			getIntValue(metric.Data, "process_count", 0))

		if err != nil {
			return fmt.Errorf("failed to write system metric: %w", err)
		}
	}

	return nil
}

// WriteVPNMetrics writes VPN metrics to wireguard_metrics_timeseries table
func (dm *DatabaseManager) WriteVPNMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "vpn" && metric.Data["metric_type"] != "agent_metrics" && metric.Data["metric_type"] != "" {
			continue
		}
		
		// DEBUG: Log agent VPN metric structure
		log.Printf("DEBUG: Agent VPN metric: %+v", metric.Data)

		// Handle new agent_metrics structure with nested VPN data
		if metric.Data["metric_type"] == "agent_metrics" {
			dm.writeAgentMetricsVPNData(agentID, metric)
		} else {
			// Legacy flat structure for backward compatibility
			dm.writeFlatVPNMetric(agentID, metric)
		}
	}

	return nil
}

// writeAgentMetricsVPNData processes the new nested agent_metrics structure
func (dm *DatabaseManager) writeAgentMetricsVPNData(agentID string, metric GatewayMessage) error {
	// Extract VPN data from nested structure
	vpnData, ok := metric.Data["vpn"].(map[string]interface{})
	if !ok {
		log.Printf("DEBUG: No VPN data found in agent_metrics for agent %s", agentID)
		return nil
	}

	// Extract interfaces array
	interfacesRaw, ok := vpnData["interfaces"].([]interface{})
	if !ok {
		log.Printf("DEBUG: No VPN interfaces found in agent_metrics for agent %s", agentID)
		return nil
	}

	// Process each interface
	for _, interfaceRaw := range interfacesRaw {
		interfaceData, ok := interfaceRaw.(map[string]interface{})
		if !ok {
			continue
		}

		interfaceName := getStringValue(interfaceData, "name", "")
		if interfaceName == "" {
			log.Printf("DEBUG: Skipping VPN interface with empty name")
			continue
		}
		
		connectedPeers := getIntValue(interfaceData, "connected_peers", 0)
		totalPeers := getIntValue(interfaceData, "total_peers", 0)
		
		log.Printf("DEBUG: Writing VPN interface %s: connected=%d, total=%d", interfaceName, connectedPeers, totalPeers)

		// Write interface-level summary metric
		_, err := dm.db.Exec(`
			INSERT INTO wireguard_metrics_timeseries (
				time, agent_id, interface_name, peer_public_key,
				rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
				latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`,
			metric.Timestamp, agentID,
			interfaceName,
			nil, // peer_public_key - interface level metric
			getInt64Value(interfaceData, "bytes_received", 0),
			getInt64Value(interfaceData, "bytes_sent", 0),
			0, // rx_rate - not provided in interface data
			0, // tx_rate - not provided in interface data
			getFloat64Value(interfaceData, "latency_ms", 0.0),
			0, // last_handshake - not provided in interface summary
			connectedPeers,
			totalPeers,
			getFloat64Value(interfaceData, "packet_loss_percent", 0.0))

		if err != nil {
			return fmt.Errorf("failed to write VPN interface metric for %s: %w", interfaceName, err)
		}

		// Process individual peer data if available
		peersRaw, hasPeers := interfaceData["peers"].([]interface{})
		if hasPeers {
			log.Printf("DEBUG: Processing %d peers for interface %s", len(peersRaw), interfaceName)
			
			for _, peerRaw := range peersRaw {
				peerData, ok := peerRaw.(map[string]interface{})
				if !ok {
					continue
				}

				peerPublicKey := getStringValue(peerData, "peer_public_key", "")
				if peerPublicKey == "" {
					continue // Skip peers without public key
				}

				// Calculate last handshake seconds ago
				var handshakeSecondsAgo int = 0
				if lastHandshakeStr := getStringValue(peerData, "handshake_ago", ""); lastHandshakeStr != "" && lastHandshakeStr != "never" {
					handshakeSecondsAgo = dm.parseHandshakeSecondsAgo(lastHandshakeStr)
				}

				log.Printf("DEBUG: Writing peer metric: interface=%s, peer=%s, rx=%d, tx=%d, latency=%.1f", 
					interfaceName, peerPublicKey[:12]+"...", 
					getInt64Value(peerData, "bytes_received", 0),
					getInt64Value(peerData, "bytes_sent", 0),
					getFloat64Value(peerData, "latency_ms", 0.0))

				// Write individual peer metric
				_, err := dm.db.Exec(`
					INSERT INTO wireguard_metrics_timeseries (
						time, agent_id, interface_name, peer_public_key,
						rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
						latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
					) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
				`,
					metric.Timestamp, agentID,
					interfaceName,
					peerPublicKey,
					getInt64Value(peerData, "bytes_received", 0),
					getInt64Value(peerData, "bytes_sent", 0),
					0, // rx_rate - not provided in peer data
					0, // tx_rate - not provided in peer data
					getFloat64Value(peerData, "latency_ms", 0.0),
					handshakeSecondsAgo,
					0, // connected_peers - not relevant for individual peer
					0, // total_peers - not relevant for individual peer
					getFloat64Value(peerData, "packet_loss_percent", 0.0))

				if err != nil {
					log.Printf("ERROR: Failed to write peer metric for %s: %v", peerPublicKey, err)
					// Continue with other peers rather than failing entirely
				}
			}
		}
	}

	return nil
}

// writeFlatVPNMetric handles legacy flat VPN metric structure
func (dm *DatabaseManager) writeFlatVPNMetric(agentID string, metric GatewayMessage) error {
	_, err := dm.db.Exec(`
		INSERT INTO wireguard_metrics_timeseries (
			time, agent_id, interface_name, peer_public_key,
			rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
			latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`,
		metric.Timestamp, agentID,
		getStringValue(metric.Data, "interface_name", "wg0"),
		nilIfEmpty(getStringValue(metric.Data, "peer_public_key", "")),
		getInt64Value(metric.Data, "total_rx", 0),
		getInt64Value(metric.Data, "total_tx", 0),
		getInt64Value(metric.Data, "rx_rate", 0),
		getInt64Value(metric.Data, "tx_rate", 0),
		getFloat64Value(metric.Data, "latency_ms", 0.0),
		getIntValue(metric.Data, "last_handshake_seconds_ago", 0),
		getIntValue(metric.Data, "connected_peers", 0),
		getIntValue(metric.Data, "total_peers", 0),
		getFloat64Value(metric.Data, "packet_loss_percent", 0.0))

	if err != nil {
		return fmt.Errorf("failed to write flat VPN metric: %w", err)
	}
	return nil
}

// Helper functions for safe type conversion
func getStringValue(data map[string]interface{}, key string, fallback string) string {
	if value, exists := data[key]; exists && value != nil {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return fallback
}

func getIntValue(data map[string]interface{}, key string, fallback int) int {
	if value, exists := data[key]; exists && value != nil {
		switch v := value.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		}
	}
	return fallback
}

func getInt64Value(data map[string]interface{}, key string, fallback int64) int64 {
	if value, exists := data[key]; exists && value != nil {
		switch v := value.(type) {
		case int64:
			return v
		case int:
			return int64(v)
		case float64:
			return int64(v)
		}
	}
	return fallback
}

func getFloat64Value(data map[string]interface{}, key string, fallback float64) float64 {
	if value, exists := data[key]; exists && value != nil {
		switch v := value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case int64:
			return float64(v)
		}
	}
	return fallback
}

func nilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// parseHandshakeSecondsAgo converts WireGuard handshake strings to seconds
func (dm *DatabaseManager) parseHandshakeSecondsAgo(handshakeStr string) int {
	if handshakeStr == "" || handshakeStr == "never" {
		return 999999 // Very high value for never
	}

	// Parse WireGuard handshake format: "X seconds ago", "X minutes ago", etc.
	parts := strings.Fields(handshakeStr)
	if len(parts) < 3 {
		return 0
	}

	value, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0
	}

	unit := parts[1]
	switch {
	case strings.Contains(unit, "second"):
		return value
	case strings.Contains(unit, "minute"):
		return value * 60
	case strings.Contains(unit, "hour"):
		return value * 3600
	case strings.Contains(unit, "day"):
		return value * 86400
	default:
		return 0
	}
}

// GetLatestMetrics retrieves latest metrics from database
func (dm *DatabaseManager) GetLatestMetrics(agentID string, limit int) ([]map[string]interface{}, error) {
	query := `
		SELECT timestamp, server_id, cpu_usage, memory_usage, memory_total, 
		       disk_usage, disk_total, load_average, process_count, uptime_seconds
		FROM system_metrics_timeseries
		WHERE ($1 = '' OR server_id = $1)
		ORDER BY timestamp DESC
		LIMIT $2
	`

	rows, err := dm.db.Query(query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	metrics := make([]map[string]interface{}, 0)
	for rows.Next() {
		var timestamp time.Time
		var serverID string
		var cpuUsage, memoryUsage, diskUsage, loadAverage float64
		var memoryTotal, diskTotal, uptimeSeconds int64
		var processCount int

		err := rows.Scan(&timestamp, &serverID, &cpuUsage, &memoryUsage,
			&memoryTotal, &diskUsage, &diskTotal, &loadAverage,
			&processCount, &uptimeSeconds)
		if err != nil {
			continue
		}

		metrics = append(metrics, map[string]interface{}{
			"timestamp":      timestamp,
			"server_id":      serverID,
			"cpu_usage":      cpuUsage,
			"memory_usage":   memoryUsage,
			"memory_total":   memoryTotal,
			"disk_usage":     diskUsage,
			"disk_total":     diskTotal,
			"load_average":   loadAverage,
			"process_count":  processCount,
			"uptime_seconds": uptimeSeconds,
		})
	}

	return metrics, nil
}

// StoreAgentLog stores agent log messages
func (dm *DatabaseManager) StoreAgentLog(agentID string, level string, message string) error {
	query := `
		INSERT INTO agent_logs (timestamp, agent_id, level, message)
		VALUES (NOW(), $1, $2, $3)
	`
	_, err := dm.db.Exec(query, agentID, level, message)
	return err
}

// StorePeerTrafficMetrics stores peer traffic metrics for timestamp-based analysis
func (dm *DatabaseManager) StorePeerTrafficMetrics(
	agentID string,
	interfaceName string,
	peerPublicKey string,
	rxBytes int64,
	txBytes int64,
	connectedIP string,
	lastHandshake *time.Time,
	isConnected bool,
	timestamp time.Time,
) error {
	query := `
		INSERT INTO peer_traffic_metrics (
			agent_id, interface_name, peer_public_key, timestamp, 
			rx_bytes, tx_bytes, connected_ip, last_handshake, is_connected
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	
	var connectedIPParam interface{}
	if connectedIP != "" {
		connectedIPParam = connectedIP
	}
	
	_, err := dm.db.Exec(
		query,
		agentID,
		interfaceName,
		peerPublicKey,
		timestamp,
		rxBytes,
		txBytes,
		connectedIPParam,
		lastHandshake,
		isConnected,
	)
	
	if err != nil {
		return fmt.Errorf("failed to store peer traffic metrics: %w", err)
	}
	
	return nil
}

// Close closes the database connection
func (dm *DatabaseManager) Close() error {
	if dm.db != nil {
		return dm.db.Close()
	}
	return nil
}

// WriteServerMetrics writes server metrics using the new ServerMetric structure
func (dm *DatabaseManager) WriteServerMetrics(metrics []*ServerMetric) error {
	if dm.serverMetricsRepository == nil {
		return fmt.Errorf("server metrics repository not initialized")
	}

	if len(metrics) == 0 {
		return nil
	}

	if len(metrics) == 1 {
		return dm.serverMetricsRepository.Insert(metrics[0])
	}

	return dm.serverMetricsRepository.InsertBatch(metrics)
}

// GetServerMetricsHistory retrieves historical server metrics for dashboard
func (dm *DatabaseManager) GetServerMetricsHistory(serverID string, duration time.Duration) ([]*ServerMetricPoint, []*ServerMetricPoint, error) {
	if dm.serverMetricsRepository == nil {
		return nil, nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetCPUMemoryHistory(serverID, duration, "5s")
}

// GetLatestServerMetric retrieves the latest server metric
func (dm *DatabaseManager) GetLatestServerMetric(serverID string) (*ServerMetric, error) {
	if dm.serverMetricsRepository == nil {
		return nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetLatest(serverID)
}

// GetServerMetricTimeSeries retrieves time-series data for a specific metric
func (dm *DatabaseManager) GetServerMetricTimeSeries(serverID string, metricName string, startTime, endTime time.Time) (*ServerMetricSeries, error) {
	if dm.serverMetricsRepository == nil {
		return nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetTimeSeries(serverID, metricName, startTime, endTime)
}

// GetAgentSummary returns aggregated count of active agents, VPN endpoints, connected clients
// with WireGuard/OpenVPN breakdown using the 2-minute active window
func (dm *DatabaseManager) GetAgentSummary() (*AgentSummary, error) {
	query := `
		WITH active_agents AS (
			-- Get agents that have sent metrics in the last 2 minutes
			SELECT DISTINCT agent_id
			FROM wireguard_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '2 minutes'
		),
		latest_interface_metrics AS (
			-- Get the latest metrics for each agent-interface combination
			SELECT DISTINCT ON (agent_id, interface_name)
				agent_id,
				interface_name,
				connected_peers,
				total_peers
			FROM wireguard_metrics_timeseries w
			WHERE w.agent_id IN (SELECT agent_id FROM active_agents)
			  AND w.time >= NOW() - INTERVAL '2 minutes'
			  AND w.peer_public_key IS NULL  -- Interface-level metrics only
			ORDER BY agent_id, interface_name, time DESC
		),
		wireguard_stats AS (
			-- Count WireGuard endpoints and connected clients from latest metrics only
			SELECT 
				agent_id,
				COUNT(DISTINCT interface_name) as wg_interfaces,
				COALESCE(SUM(connected_peers), 0) as wg_connected_clients,
				COALESCE(SUM(total_peers), 0) as wg_total_peers
			FROM latest_interface_metrics
			GROUP BY agent_id
		)
		SELECT 
			COALESCE(COUNT(DISTINCT aa.agent_id), 0) as total_agents,
			COALESCE(SUM(ws.wg_interfaces), 0) as vpn_endpoints,
			COALESCE(SUM(ws.wg_connected_clients), 0) as connected_clients,
			COALESCE(SUM(ws.wg_total_peers), 0) as total_peers,
			COALESCE(SUM(ws.wg_interfaces), 0) as wireguard_endpoints,
			0 as openvpn_endpoints  -- OpenVPN metrics not implemented yet
		FROM active_agents aa
		LEFT JOIN wireguard_stats ws ON aa.agent_id = ws.agent_id
	`

	var summary AgentSummary
	err := dm.db.QueryRow(query).Scan(
		&summary.TotalAgents,
		&summary.VPNEndpoints,
		&summary.ConnectedClients,
		&summary.TotalPeers,
		&summary.WireguardEndpoints,
		&summary.OpenVPNEndpoints,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get agent summary: %w", err)
	}

	return &summary, nil
}

// GetVPNAggregatedMetrics returns aggregated VPN metrics across all active agents
// including total bandwidth, traffic, and average latency for the last 2 minutes
func (dm *DatabaseManager) GetVPNAggregatedMetrics() (*VPNAggregatedMetrics, error) {
	query := `
		WITH active_agents AS (
			-- Get agents that have sent metrics in the last 2 minutes
			SELECT DISTINCT agent_id
			FROM wireguard_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '2 minutes'
		),
		interface_traffic_deltas AS (
			-- Calculate bandwidth from consecutive measurements
			SELECT 
				agent_id,
				interface_name,
				rx_bytes,
				tx_bytes,
				latency_ms,
				packet_loss_percent,
				time,
				LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time) as prev_rx_bytes,
				LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time) as prev_tx_bytes,
				LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time) as prev_time
			FROM wireguard_metrics_timeseries w
			WHERE w.agent_id IN (SELECT agent_id FROM active_agents)
			  AND w.time >= NOW() - INTERVAL '5 minutes'  -- Look back further for rate calculation
			  AND w.peer_public_key IS NULL  -- Interface-level metrics only
		),
		calculated_rates AS (
			-- Calculate rates in bytes per second from traffic deltas
			SELECT 
				agent_id,
				interface_name,
				rx_bytes,
				tx_bytes,
				latency_ms,
				packet_loss_percent,
				time,
				CASE 
					WHEN prev_rx_bytes IS NOT NULL AND prev_time IS NOT NULL 
					AND EXTRACT(EPOCH FROM (time - prev_time)) > 0
					AND rx_bytes >= prev_rx_bytes  -- Handle counter resets
					THEN (rx_bytes - prev_rx_bytes) / EXTRACT(EPOCH FROM (time - prev_time))
					ELSE 0
				END as rx_rate_bytes_per_sec,
				CASE 
					WHEN prev_tx_bytes IS NOT NULL AND prev_time IS NOT NULL 
					AND EXTRACT(EPOCH FROM (time - prev_time)) > 0
					AND tx_bytes >= prev_tx_bytes  -- Handle counter resets
					THEN (tx_bytes - prev_tx_bytes) / EXTRACT(EPOCH FROM (time - prev_time))
					ELSE 0
				END as tx_rate_bytes_per_sec
			FROM interface_traffic_deltas
		),
		latest_metrics AS (
			-- Get the latest metrics with calculated rates for each agent-interface
			SELECT DISTINCT ON (agent_id, interface_name)
				agent_id,
				interface_name,
				rx_bytes,
				tx_bytes,
				rx_rate_bytes_per_sec,
				tx_rate_bytes_per_sec,
				latency_ms,
				packet_loss_percent
			FROM calculated_rates
			WHERE time >= NOW() - INTERVAL '2 minutes'  -- Only recent metrics
			ORDER BY agent_id, interface_name, time DESC
		)
		SELECT 
			COALESCE(SUM((rx_rate_bytes_per_sec + tx_rate_bytes_per_sec) * 8.0 / 1000000.0), 0) as total_bandwidth_mbps,
			COALESCE(SUM(rx_bytes + tx_bytes), 0) as total_traffic_bytes,
			COALESCE(AVG(NULLIF(latency_ms, 0)), 0) as avg_latency_ms,
			COALESCE(AVG(NULLIF(packet_loss_percent, 0)), 0) as avg_packet_loss
		FROM latest_metrics
	`

	var metrics VPNAggregatedMetrics
	err := dm.db.QueryRow(query).Scan(
		&metrics.BandwidthMbps,
		&metrics.TrafficBytes,
		&metrics.AvgLatencyMs,
		&metrics.AvgPacketLoss,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get VPN aggregated metrics: %w", err)
	}

	// Format traffic bytes in human-readable format
	metrics.TrafficFormatted = formatBytes(metrics.TrafficBytes)

	return &metrics, nil
}

// GetAgentStatusBreakdown returns per-agent status with individual metrics
// for all agents that have been active in the last 2 minutes
func (dm *DatabaseManager) GetAgentStatusBreakdown() ([]AgentStatusInfo, error) {
	query := `
		WITH active_agents AS (
			-- Get agents that have sent metrics in the last 2 minutes
			SELECT DISTINCT 
				agent_id,
				MAX(time) as last_seen
			FROM wireguard_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '2 minutes'
			GROUP BY agent_id
		),
		latest_system_metrics AS (
			-- Get the latest system metrics for each active agent
			SELECT DISTINCT ON (agent_id) 
				agent_id,
				vpn_active_connections,
				vpn_interfaces_count
			FROM system_metrics_timeseries s
			WHERE s.agent_id IN (SELECT agent_id FROM active_agents)
			  AND s.time >= NOW() - INTERVAL '2 minutes'
			ORDER BY agent_id, time DESC
		),
		agent_vpn_metrics AS (
			-- Get aggregated VPN metrics per agent with calculated rates from timestamps
			SELECT 
				agent_id,
				SUM((rx_rate_bytes_per_sec + tx_rate_bytes_per_sec) * 8.0 / 1000000.0) as bandwidth_mbps,
				SUM(rx_bytes + tx_bytes) as total_traffic_bytes,
				COUNT(DISTINCT interface_name) as vpn_interfaces_count,
				SUM(connected_peers) as total_connected_peers
			FROM (
				SELECT DISTINCT ON (agent_id, interface_name)
					agent_id,
					interface_name,
					rx_bytes,
					tx_bytes,
					connected_peers,
					-- Calculate rates from consecutive measurements
					CASE 
						WHEN LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time) IS NOT NULL 
						AND LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time) IS NOT NULL
						AND EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time))) > 0
						AND rx_bytes >= LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)
						THEN (rx_bytes - LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)) / 
							 EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time)))
						ELSE 0
					END as rx_rate_bytes_per_sec,
					CASE 
						WHEN LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time) IS NOT NULL 
						AND LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time) IS NOT NULL
						AND EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time))) > 0
						AND tx_bytes >= LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)
						THEN (tx_bytes - LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)) / 
							 EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time)))
						ELSE 0
					END as tx_rate_bytes_per_sec
				FROM (
					SELECT 
						agent_id,
						interface_name,
						time,
						rx_bytes,
						tx_bytes,
						connected_peers
					FROM wireguard_metrics_timeseries w
					WHERE w.agent_id IN (SELECT agent_id FROM active_agents)
					  AND w.time >= NOW() - INTERVAL '5 minutes'  -- Look back further for rate calculation
					  AND w.peer_public_key IS NULL  -- Interface-level metrics only
					ORDER BY agent_id, interface_name, time
				) ordered_metrics
				WHERE time >= NOW() - INTERVAL '2 minutes'  -- Only recent metrics
				ORDER BY agent_id, interface_name, time DESC
			) latest_interface_metrics
			GROUP BY agent_id
		)
		SELECT 
			aa.agent_id,
			CASE 
				WHEN aa.last_seen >= NOW() - INTERVAL '2 minutes' THEN 'online'
				ELSE 'offline'
			END as status,
			COALESCE(avm.vpn_interfaces_count, 0) as vpn_endpoints,
			COALESCE(avm.total_connected_peers, 0) as connected_clients,
			COALESCE(avm.bandwidth_mbps, 0) as bandwidth_mbps,
			COALESCE(avm.total_traffic_bytes, 0) as total_traffic_bytes,
			aa.last_seen
		FROM active_agents aa
		LEFT JOIN latest_system_metrics lsm ON aa.agent_id = lsm.agent_id
		LEFT JOIN agent_vpn_metrics avm ON aa.agent_id = avm.agent_id
		ORDER BY aa.agent_id
	`

	rows, err := dm.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent status breakdown: %w", err)
	}
	defer rows.Close()

	var agents []AgentStatusInfo
	for rows.Next() {
		var agent AgentStatusInfo
		var trafficBytes int64

		err := rows.Scan(
			&agent.AgentID,
			&agent.Status,
			&agent.VPNEndpoints,
			&agent.ConnectedClients,
			&agent.BandwidthMbps,
			&trafficBytes,
			&agent.LastSeen,
		)
		if err != nil {
			continue // Skip malformed rows
		}

		// Format traffic bytes in human-readable format
		agent.TrafficFormatted = formatBytes(trafficBytes)
		agents = append(agents, agent)
	}

	return agents, nil
}

// formatBytes converts byte count to human-readable format
func formatBytes(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}

	units := []string{"B", "KB", "MB", "GB", "TB"}
	unitIndex := 0
	size := float64(bytes)

	for size >= 1024 && unitIndex < len(units)-1 {
		size /= 1024
		unitIndex++
	}

	if unitIndex == 0 {
		return fmt.Sprintf("%.0f %s", size, units[unitIndex])
	}
	return fmt.Sprintf("%.1f %s", size, units[unitIndex])
}

// GetLastVPNMetricTime returns the timestamp of the last VPN metric entry
func (dm *DatabaseManager) GetLastVPNMetricTime() (time.Time, error) {
	query := `
		SELECT MAX(time) 
		FROM wireguard_metrics_timeseries
	`
	
	var lastTime sql.NullTime
	err := dm.db.QueryRow(query).Scan(&lastTime)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get last VPN metric time: %w", err)
	}
	
	if !lastTime.Valid {
		return time.Time{}, fmt.Errorf("no VPN metrics found in database")
	}
	
	return lastTime.Time, nil
}

// HealthCheck performs a database health check
func (dm *DatabaseManager) HealthCheck() bool {
	if dm.db == nil {
		return false
	}
	return dm.db.Ping() == nil
}
