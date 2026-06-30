package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ServerMetricsRepository handles PostgreSQL operations for server metrics
// defaultServerMetricID returns the host's own metrics key (its hostname),
// used when a metric arrives without a ServerID -- never a hardcoded
// "privycs-server" (matches the gateway's gatewayMetricsIdentity).
func defaultServerMetricID() string {
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "unknown"
}

type ServerMetricsRepository struct {
	getDB func() *sql.DB // Function to get database connection from pool
}

// NewServerMetricsRepository creates a new server metrics repository
func NewServerMetricsRepository(getDB func() *sql.DB) *ServerMetricsRepository {
	return &ServerMetricsRepository{getDB: getDB}
}

// EnsureTableExists creates server metrics table if not exists
func (r *ServerMetricsRepository) EnsureTableExists(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS server_metrics_timeseries (
			timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			server_id VARCHAR(255) NOT NULL DEFAULT 'localhost',
			hostname VARCHAR(255) NOT NULL DEFAULT 'unknown',
			agent_id VARCHAR(255) NOT NULL,

			cpu_usage_percent DECIMAL(5,2) NOT NULL DEFAULT 0.0 CHECK (cpu_usage_percent >= 0 AND cpu_usage_percent <= 100),
			cpu_cores INTEGER NOT NULL DEFAULT 1,
			cpu_load_avg_1m DECIMAL(6,2) DEFAULT 0.0,
			cpu_load_avg_5m DECIMAL(6,2) DEFAULT 0.0,
			cpu_load_avg_15m DECIMAL(6,2) DEFAULT 0.0,

			memory_usage_percent DECIMAL(5,2) NOT NULL DEFAULT 0.0 CHECK (memory_usage_percent >= 0 AND memory_usage_percent <= 100),
			memory_total_mb BIGINT NOT NULL DEFAULT 0,
			memory_used_mb BIGINT NOT NULL DEFAULT 0,
			memory_available_mb BIGINT NOT NULL DEFAULT 0,
			memory_free_mb BIGINT DEFAULT 0,
			memory_cached_mb BIGINT DEFAULT 0,
			memory_buffers_mb BIGINT DEFAULT 0,

			disk_usage_percent DECIMAL(5,2) DEFAULT 0.0 CHECK (disk_usage_percent >= 0 AND disk_usage_percent <= 100),
			disk_total_gb BIGINT DEFAULT 0,
			disk_used_gb BIGINT DEFAULT 0,
			disk_available_gb BIGINT DEFAULT 0,
			disk_io_read_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
			disk_io_write_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,

			network_rx_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
			network_tx_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
			network_total_connections INTEGER DEFAULT 0,
			network_established_connections INTEGER DEFAULT 0,

			processes_total INTEGER DEFAULT 0,
			processes_running INTEGER DEFAULT 0,
			processes_sleeping INTEGER DEFAULT 0,
			system_uptime_seconds BIGINT DEFAULT 0,

			vpn_active_connections INTEGER DEFAULT 0,
			vpn_total_peers INTEGER DEFAULT 0,
			vpn_throughput_mb_per_sec DECIMAL(10,3) DEFAULT 0.0,
			vpn_latency_ms DECIMAL(8,2) DEFAULT 0.0,

			collection_source VARCHAR(50) DEFAULT 'agent',
			data_quality_score DECIMAL(3,2) DEFAULT 1.0 CHECK (data_quality_score >= 0 AND data_quality_score <= 1.0),

			PRIMARY KEY (timestamp, server_id, agent_id)
		);

		CREATE INDEX IF NOT EXISTS idx_server_metrics_latest
			ON server_metrics_timeseries (server_id, timestamp DESC);

		CREATE INDEX IF NOT EXISTS idx_server_metrics_time_range
			ON server_metrics_timeseries (timestamp DESC, server_id);`

	_, err := r.getDB().ExecContext(ctx, query)
	return err
}

// Insert inserts a single server metric
func (r *ServerMetricsRepository) Insert(ctx context.Context, metric *ServerMetric) error {
	if err := metric.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Get dynamic hostname if not set
	if metric.Hostname == "" {
		if hostname, err := os.Hostname(); err == nil {
			metric.Hostname = hostname
		} else {
			metric.Hostname = "unknown"
		}
	}

	// Set default values for required fields
	if metric.ServerID == "" {
		metric.ServerID = defaultServerMetricID()
	}
	if metric.AgentID == "" {
		metric.AgentID = "gateway-agent"
	}
	if metric.CollectionSource == "" {
		metric.CollectionSource = "gateway"
	}
	if metric.DataQualityScore == 0.0 {
		metric.DataQualityScore = 1.0
	}

	query := `
		INSERT INTO server_metrics_timeseries (
			timestamp, server_id, hostname, agent_id,
			cpu_usage_percent, cpu_cores, cpu_load_avg_1m, cpu_load_avg_5m, cpu_load_avg_15m,
			memory_usage_percent, memory_total_mb, memory_used_mb, memory_available_mb,
			memory_free_mb, memory_cached_mb, memory_buffers_mb,
			disk_usage_percent, disk_total_gb, disk_used_gb, disk_available_gb,
			disk_io_read_mb_per_sec, disk_io_write_mb_per_sec,
			network_rx_mb_per_sec, network_tx_mb_per_sec,
			network_total_connections, network_established_connections,
			processes_total, processes_running, processes_sleeping, system_uptime_seconds,
			vpn_active_connections, vpn_total_peers, vpn_throughput_mb_per_sec, vpn_latency_ms,
			collection_source, data_quality_score
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30,
			$31, $32, $33, $34, $35, $36
		)`

	_, err := r.getDB().ExecContext(ctx, query,
		metric.Timestamp, metric.ServerID, metric.Hostname, metric.AgentID,
		metric.CPUUsagePercent, metric.CPUCores, metric.CPULoadAvg1m, metric.CPULoadAvg5m, metric.CPULoadAvg15m,
		metric.MemoryUsagePercent, metric.MemoryTotalMB, metric.MemoryUsedMB, metric.MemoryAvailableMB,
		metric.MemoryFreeMB, metric.MemoryCachedMB, metric.MemoryBuffersMB,
		metric.DiskUsagePercent, metric.DiskTotalGB, metric.DiskUsedGB, metric.DiskAvailableGB,
		metric.DiskIOReadMBPerSec, metric.DiskIOWriteMBPerSec,
		metric.NetworkRXMBPerSec, metric.NetworkTXMBPerSec,
		metric.NetworkTotalConnections, metric.NetworkEstablishedConnections,
		metric.ProcessesTotal, metric.ProcessesRunning, metric.ProcessesSleeping, metric.SystemUptimeSeconds,
		metric.VPNActiveConnections, metric.VPNTotalPeers, metric.VPNThroughputMBPerSec, metric.VPNLatencyMS,
		metric.CollectionSource, metric.DataQualityScore,
	)

	return err
}

// InsertBatch inserts multiple server metrics efficiently
func (r *ServerMetricsRepository) InsertBatch(ctx context.Context, metrics []*ServerMetric) error {
	if len(metrics) == 0 {
		return nil
	}

	// Validate all metrics first
	for _, metric := range metrics {
		if err := metric.Validate(); err != nil {
			return fmt.Errorf("validation failed for metric: %w", err)
		}
	}

	tx, err := r.getDB().Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	stmt, err := tx.Prepare(`
		INSERT INTO server_metrics_timeseries (
			timestamp, server_id, hostname, agent_id,
			cpu_usage_percent, cpu_cores, cpu_load_avg_1m, cpu_load_avg_5m, cpu_load_avg_15m,
			memory_usage_percent, memory_total_mb, memory_used_mb, memory_available_mb,
			memory_free_mb, memory_cached_mb, memory_buffers_mb,
			disk_usage_percent, disk_total_gb, disk_used_gb, disk_available_gb,
			disk_io_read_mb_per_sec, disk_io_write_mb_per_sec,
			network_rx_mb_per_sec, network_tx_mb_per_sec,
			network_total_connections, network_established_connections,
			processes_total, processes_running, processes_sleeping, system_uptime_seconds,
			vpn_active_connections, vpn_total_peers, vpn_throughput_mb_per_sec, vpn_latency_ms,
			collection_source, data_quality_score
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30,
			$31, $32, $33, $34, $35, $36
		)`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer func() {
		_ = stmt.Close()
	}()

	for _, metric := range metrics {
		// Set defaults
		if metric.Hostname == "" {
			if hostname, err := os.Hostname(); err == nil {
				metric.Hostname = hostname
			} else {
				metric.Hostname = "unknown"
			}
		}
		if metric.ServerID == "" {
			metric.ServerID = defaultServerMetricID()
		}
		if metric.AgentID == "" {
			metric.AgentID = "gateway-agent"
		}
		if metric.CollectionSource == "" {
			metric.CollectionSource = "gateway"
		}
		if metric.DataQualityScore == 0.0 {
			metric.DataQualityScore = 1.0
		}

		_, err := stmt.ExecContext(ctx,
			metric.Timestamp, metric.ServerID, metric.Hostname, metric.AgentID,
			metric.CPUUsagePercent, metric.CPUCores, metric.CPULoadAvg1m, metric.CPULoadAvg5m, metric.CPULoadAvg15m,
			metric.MemoryUsagePercent, metric.MemoryTotalMB, metric.MemoryUsedMB, metric.MemoryAvailableMB,
			metric.MemoryFreeMB, metric.MemoryCachedMB, metric.MemoryBuffersMB,
			metric.DiskUsagePercent, metric.DiskTotalGB, metric.DiskUsedGB, metric.DiskAvailableGB,
			metric.DiskIOReadMBPerSec, metric.DiskIOWriteMBPerSec,
			metric.NetworkRXMBPerSec, metric.NetworkTXMBPerSec,
			metric.NetworkTotalConnections, metric.NetworkEstablishedConnections,
			metric.ProcessesTotal, metric.ProcessesRunning, metric.ProcessesSleeping, metric.SystemUptimeSeconds,
			metric.VPNActiveConnections, metric.VPNTotalPeers, metric.VPNThroughputMBPerSec, metric.VPNLatencyMS,
			metric.CollectionSource, metric.DataQualityScore,
		)
		if err != nil {
			return fmt.Errorf("failed to insert metric: %w", err)
		}
	}

	return tx.Commit()
}

// GetLatest retrieves the latest metric for a specific server
func (r *ServerMetricsRepository) GetLatest(ctx context.Context, serverID string) (*ServerMetric, error) {
	query := `
		SELECT timestamp, server_id, hostname, agent_id,
			   cpu_usage_percent, cpu_cores, cpu_load_avg_1m, cpu_load_avg_5m, cpu_load_avg_15m,
			   memory_usage_percent, memory_total_mb, memory_used_mb, memory_available_mb,
			   memory_free_mb, memory_cached_mb, memory_buffers_mb,
			   disk_usage_percent, disk_total_gb, disk_used_gb, disk_available_gb,
			   disk_io_read_mb_per_sec, disk_io_write_mb_per_sec,
			   network_rx_mb_per_sec, network_tx_mb_per_sec,
			   network_total_connections, network_established_connections,
			   processes_total, processes_running, processes_sleeping, system_uptime_seconds,
			   vpn_active_connections, vpn_total_peers, vpn_throughput_mb_per_sec, vpn_latency_ms,
			   collection_source, data_quality_score
		FROM server_metrics_timeseries
		WHERE server_id = $1
		ORDER BY timestamp DESC
		LIMIT 1`

	row := r.getDB().QueryRowContext(ctx, query, serverID)

	metric := &ServerMetric{}
	err := row.Scan(
		&metric.Timestamp, &metric.ServerID, &metric.Hostname, &metric.AgentID,
		&metric.CPUUsagePercent, &metric.CPUCores, &metric.CPULoadAvg1m, &metric.CPULoadAvg5m, &metric.CPULoadAvg15m,
		&metric.MemoryUsagePercent, &metric.MemoryTotalMB, &metric.MemoryUsedMB, &metric.MemoryAvailableMB,
		&metric.MemoryFreeMB, &metric.MemoryCachedMB, &metric.MemoryBuffersMB,
		&metric.DiskUsagePercent, &metric.DiskTotalGB, &metric.DiskUsedGB, &metric.DiskAvailableGB,
		&metric.DiskIOReadMBPerSec, &metric.DiskIOWriteMBPerSec,
		&metric.NetworkRXMBPerSec, &metric.NetworkTXMBPerSec,
		&metric.NetworkTotalConnections, &metric.NetworkEstablishedConnections,
		&metric.ProcessesTotal, &metric.ProcessesRunning, &metric.ProcessesSleeping, &metric.SystemUptimeSeconds,
		&metric.VPNActiveConnections, &metric.VPNTotalPeers, &metric.VPNThroughputMBPerSec, &metric.VPNLatencyMS,
		&metric.CollectionSource, &metric.DataQualityScore,
	)

	if err != nil {
		return nil, err
	}

	return metric, nil
}

// GetCPUMemoryHistory retrieves CPU and Memory history for dashboard charts
func (r *ServerMetricsRepository) GetCPUMemoryHistory(ctx context.Context, serverID string, duration time.Duration, interval string) ([]*ServerMetricPoint, []*ServerMetricPoint, error) {
	query := `
		SELECT timestamp, cpu_usage_percent, memory_usage_percent
		FROM server_metrics_timeseries
		WHERE server_id = $1 AND timestamp >= $2
		ORDER BY timestamp ASC`

	startTime := time.Now().Add(-duration)
	rows, err := r.getDB().QueryContext(ctx, query, serverID, startTime)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query CPU/Memory history: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var cpuPoints, memoryPoints []*ServerMetricPoint

	for rows.Next() {
		var timestamp time.Time
		var cpuUsage, memoryUsage float64

		if err := rows.Scan(&timestamp, &cpuUsage, &memoryUsage); err != nil {
			return nil, nil, fmt.Errorf("failed to scan row: %w", err)
		}

		cpuPoints = append(cpuPoints, &ServerMetricPoint{
			Timestamp: timestamp,
			Value:     cpuUsage,
			Unit:      "%",
		})

		memoryPoints = append(memoryPoints, &ServerMetricPoint{
			Timestamp: timestamp,
			Value:     memoryUsage,
			Unit:      "%",
		})
	}

	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("row iteration error: %w", err)
	}

	return cpuPoints, memoryPoints, nil
}

// GetTimeSeries retrieves time-series data for a specific metric
func (r *ServerMetricsRepository) GetTimeSeries(ctx context.Context, serverID string, metricName string, startTime, endTime time.Time) (*ServerMetricSeries, error) {
	// Map metric name to database column
	columnMap := map[string]string{
		MetricCPUUsage:      "cpu_usage_percent",
		MetricMemoryUsage:   "memory_usage_percent",
		MetricDiskUsage:     "disk_usage_percent",
		MetricNetworkRX:     "network_rx_mb_per_sec",
		MetricNetworkTX:     "network_tx_mb_per_sec",
		MetricVPNThroughput: "vpn_throughput_mb_per_sec",
		MetricVPNLatency:    "vpn_latency_ms",
	}

	column, exists := columnMap[metricName]
	if !exists {
		return nil, fmt.Errorf("unknown metric name: %s", metricName)
	}

	query := fmt.Sprintf(`
		SELECT timestamp, %s
		FROM server_metrics_timeseries
		WHERE server_id = $1 AND timestamp BETWEEN $2 AND $3
		ORDER BY timestamp ASC`, column)

	rows, err := r.getDB().QueryContext(ctx, query, serverID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query time series: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	series := &ServerMetricSeries{
		ServerID:   serverID,
		MetricName: metricName,
		StartTime:  startTime,
		EndTime:    endTime,
		Interval:   "5s",
		DataPoints: []ServerMetricPoint{},
	}

	// Set unit based on metric type
	switch {
	case strings.Contains(metricName, "usage"):
		series.Unit = "%"
	case strings.Contains(metricName, "mb_per_sec"):
		series.Unit = "MB/s"
	case strings.Contains(metricName, "latency"):
		series.Unit = "ms"
	default:
		series.Unit = ""
	}

	for rows.Next() {
		var timestamp time.Time
		var value float64

		if err := rows.Scan(&timestamp, &value); err != nil {
			return nil, fmt.Errorf("failed to scan time series row: %w", err)
		}

		series.DataPoints = append(series.DataPoints, ServerMetricPoint{
			Timestamp: timestamp,
			Value:     value,
			Unit:      series.Unit,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("time series row iteration error: %w", err)
	}

	return series, nil
}

// CleanupOldMetrics removes old metrics data based on retention policy
func (r *ServerMetricsRepository) CleanupOldMetrics(ctx context.Context, retentionDays int) (int, error) {
	query := `
		DELETE FROM server_metrics_timeseries
		WHERE timestamp < NOW() - INTERVAL '%d days'`

	result, err := r.getDB().ExecContext(ctx, fmt.Sprintf(query, retentionDays))
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old metrics: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}
