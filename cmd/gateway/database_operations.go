package main

import (
	"database/sql"
	"fmt"
	"time"
)

// DatabaseManager handles all database operations
type DatabaseManager struct {
	db                      *sql.DB
	serverMetricsRepository *ServerMetricsRepository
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

		_, err := dm.db.Exec(`
			INSERT INTO wireguard_metrics_timeseries (
				time, agent_id, interface_name, peer_public_key,
				rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
				latency_ms, last_handshake_seconds_ago, connected_peers, total_peers
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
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
			getIntValue(metric.Data, "total_peers", 0))

		if err != nil {
			return fmt.Errorf("failed to write VPN metric: %w", err)
		}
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

// HealthCheck performs a database health check
func (dm *DatabaseManager) HealthCheck() bool {
	if dm.db == nil {
		return false
	}
	return dm.db.Ping() == nil
}
