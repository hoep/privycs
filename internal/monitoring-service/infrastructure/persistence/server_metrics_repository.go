package persistence

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/monitoring-service/domain/entities"
	"github.com/lib/pq"
)

// PostgreSQLServerMetricRepository implements ServerMetricRepository using PostgreSQL
type PostgreSQLServerMetricRepository struct {
	db *sql.DB
}

// NewPostgreSQLServerMetricRepository creates a new PostgreSQL server metrics repository
func NewPostgreSQLServerMetricRepository(db *sql.DB) *PostgreSQLServerMetricRepository {
	return &PostgreSQLServerMetricRepository{db: db}
}

// Insert stores a new server metric entry
func (r *PostgreSQLServerMetricRepository) Insert(metric *entities.ServerMetric) error {
	if err := metric.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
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
		)
	`

	_, err := r.db.Exec(query,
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
		return fmt.Errorf("failed to insert server metric: %w", err)
	}

	return nil
}

// InsertBatch efficiently inserts multiple metrics using PostgreSQL COPY
func (r *PostgreSQLServerMetricRepository) InsertBatch(metrics []*entities.ServerMetric) error {
	if len(metrics) == 0 {
		return nil
	}

	// Validate all metrics first
	for _, metric := range metrics {
		if err := metric.Validate(); err != nil {
			return fmt.Errorf("validation failed for metric %s: %w", metric.ServerID, err)
		}
	}

	txn, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer txn.Rollback()

	stmt, err := txn.Prepare(pq.CopyIn("server_metrics_timeseries",
		"timestamp", "server_id", "hostname", "agent_id",
		"cpu_usage_percent", "cpu_cores", "cpu_load_avg_1m", "cpu_load_avg_5m", "cpu_load_avg_15m",
		"memory_usage_percent", "memory_total_mb", "memory_used_mb", "memory_available_mb",
		"memory_free_mb", "memory_cached_mb", "memory_buffers_mb",
		"disk_usage_percent", "disk_total_gb", "disk_used_gb", "disk_available_gb",
		"disk_io_read_mb_per_sec", "disk_io_write_mb_per_sec",
		"network_rx_mb_per_sec", "network_tx_mb_per_sec",
		"network_total_connections", "network_established_connections",
		"processes_total", "processes_running", "processes_sleeping", "system_uptime_seconds",
		"vpn_active_connections", "vpn_total_peers", "vpn_throughput_mb_per_sec", "vpn_latency_ms",
		"collection_source", "data_quality_score"))
	if err != nil {
		return fmt.Errorf("failed to prepare copy statement: %w", err)
	}

	for _, metric := range metrics {
		_, err = stmt.Exec(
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
			return fmt.Errorf("failed to execute copy for metric %s: %w", metric.ServerID, err)
		}
	}

	_, err = stmt.Exec()
	if err != nil {
		return fmt.Errorf("failed to finalize copy: %w", err)
	}

	err = stmt.Close()
	if err != nil {
		return fmt.Errorf("failed to close copy statement: %w", err)
	}

	return txn.Commit()
}

// GetLatest retrieves the most recent metric for a specific server
func (r *PostgreSQLServerMetricRepository) GetLatest(serverID string) (*entities.ServerMetric, error) {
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
		LIMIT 1
	`

	row := r.db.QueryRow(query, serverID)
	metric := &entities.ServerMetric{}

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
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no metrics found for server %s", serverID)
		}
		return nil, fmt.Errorf("failed to get latest metric: %w", err)
	}

	return metric, nil
}

// GetLatestForAllServers retrieves the latest metrics summary for all servers
func (r *PostgreSQLServerMetricRepository) GetLatestForAllServers() ([]*entities.ServerMetricSummary, error) {
	query := `
		SELECT server_id, hostname, timestamp,
			   cpu_usage_percent, memory_usage_percent, disk_usage_percent,
			   (network_rx_mb_per_sec + network_tx_mb_per_sec) as network_total_mb_per_sec,
			   vpn_active_connections,
			   (system_uptime_seconds / 3600.0) as system_uptime_hours,
			   data_quality_score
		FROM server_metrics_latest
		ORDER BY hostname ASC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query latest metrics: %w", err)
	}
	defer rows.Close()

	var summaries []*entities.ServerMetricSummary
	for rows.Next() {
		summary := &entities.ServerMetricSummary{}
		err := rows.Scan(
			&summary.ServerID, &summary.Hostname, &summary.LastUpdate,
			&summary.CPUUsagePercent, &summary.MemoryUsagePercent, &summary.DiskUsagePercent,
			&summary.NetworkTotalMBPerSec, &summary.VPNActiveConnections,
			&summary.SystemUptimeHours, &summary.DataQualityScore,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan metric summary: %w", err)
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// GetTimeSeries retrieves time-series data for a specific metric
func (r *PostgreSQLServerMetricRepository) GetTimeSeries(serverID string, metricName string, startTime, endTime time.Time) (*entities.ServerMetricSeries, error) {
	// Map metric names to column names
	columnMap := map[string]string{
		entities.MetricCPUUsage:      "cpu_usage_percent",
		entities.MetricMemoryUsage:   "memory_usage_percent",
		entities.MetricDiskUsage:     "disk_usage_percent",
		entities.MetricNetworkRX:     "network_rx_mb_per_sec",
		entities.MetricNetworkTX:     "network_tx_mb_per_sec",
		entities.MetricVPNThroughput: "vpn_throughput_mb_per_sec",
		entities.MetricVPNLatency:    "vpn_latency_ms",
	}

	column, exists := columnMap[metricName]
	if !exists {
		return nil, fmt.Errorf("unknown metric name: %s", metricName)
	}

	// SQL Injection Prevention: Column name is validated against whitelist map above
	// Only predefined column names from columnMap are allowed
	// #nosec G201 -- column name validated against whitelist map, no user input in SQL structure
	query := fmt.Sprintf(`
		SELECT timestamp, %s
		FROM server_metrics_timeseries
		WHERE server_id = $1
		  AND timestamp >= $2
		  AND timestamp <= $3
		  AND %s IS NOT NULL
		ORDER BY timestamp ASC
	`, column, column)

	rows, err := r.db.Query(query, serverID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query time series: %w", err)
	}
	defer rows.Close()

	var points []entities.ServerMetricPoint
	for rows.Next() {
		var timestamp time.Time
		var value float64
		err := rows.Scan(&timestamp, &value)
		if err != nil {
			return nil, fmt.Errorf("failed to scan time series point: %w", err)
		}
		points = append(points, entities.ServerMetricPoint{
			Timestamp: timestamp,
			Value:     value,
		})
	}

	// Determine unit based on metric name
	unit := ""
	switch metricName {
	case entities.MetricCPUUsage, entities.MetricMemoryUsage, entities.MetricDiskUsage:
		unit = "%"
	case entities.MetricNetworkRX, entities.MetricNetworkTX, entities.MetricVPNThroughput:
		unit = "MB/s"
	case entities.MetricVPNLatency:
		unit = "ms"
	}

	return &entities.ServerMetricSeries{
		ServerID:   serverID,
		MetricName: metricName,
		Unit:       unit,
		DataPoints: points,
		StartTime:  startTime,
		EndTime:    endTime,
		Interval:   "5s", // Default collection interval
	}, nil
}

// GetTimeSeriesBatch retrieves multiple time-series in one query
func (r *PostgreSQLServerMetricRepository) GetTimeSeriesBatch(serverID string, metricNames []string, startTime, endTime time.Time) ([]*entities.ServerMetricSeries, error) {
	var series []*entities.ServerMetricSeries
	for _, metricName := range metricNames {
		s, err := r.GetTimeSeries(serverID, metricName, startTime, endTime)
		if err != nil {
			return nil, fmt.Errorf("failed to get time series for %s: %w", metricName, err)
		}
		series = append(series, s)
	}
	return series, nil
}

// GetDashboardMetrics retrieves metrics for dashboard visualization
func (r *PostgreSQLServerMetricRepository) GetDashboardMetrics(serverID string, duration time.Duration) ([]*entities.ServerMetric, error) {
	startTime := time.Now().Add(-duration)

	query := `
		SELECT timestamp, server_id, hostname, agent_id,
			   cpu_usage_percent, memory_usage_percent, disk_usage_percent,
			   network_rx_mb_per_sec, network_tx_mb_per_sec,
			   vpn_active_connections, vpn_throughput_mb_per_sec, vpn_latency_ms,
			   data_quality_score
		FROM server_metrics_timeseries
		WHERE server_id = $1 AND timestamp >= $2
		ORDER BY timestamp ASC
	`

	rows, err := r.db.Query(query, serverID, startTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query dashboard metrics: %w", err)
	}
	defer rows.Close()

	var metrics []*entities.ServerMetric
	for rows.Next() {
		metric := &entities.ServerMetric{}
		err := rows.Scan(
			&metric.Timestamp, &metric.ServerID, &metric.Hostname, &metric.AgentID,
			&metric.CPUUsagePercent, &metric.MemoryUsagePercent, &metric.DiskUsagePercent,
			&metric.NetworkRXMBPerSec, &metric.NetworkTXMBPerSec,
			&metric.VPNActiveConnections, &metric.VPNThroughputMBPerSec, &metric.VPNLatencyMS,
			&metric.DataQualityScore,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dashboard metric: %w", err)
		}
		metrics = append(metrics, metric)
	}

	return metrics, nil
}

// GetCPUMemoryHistory retrieves CPU and Memory history for dashboard charts
func (r *PostgreSQLServerMetricRepository) GetCPUMemoryHistory(serverID string, duration time.Duration, interval string) ([]*entities.ServerMetricPoint, []*entities.ServerMetricPoint, error) {
	startTime := time.Now().Add(-duration)

	query := `
		SELECT timestamp, cpu_usage_percent, memory_usage_percent
		FROM server_metrics_timeseries
		WHERE server_id = $1 AND timestamp >= $2
		ORDER BY timestamp ASC
	`

	rows, err := r.db.Query(query, serverID, startTime)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query CPU/Memory history: %w", err)
	}
	defer rows.Close()

	var cpuPoints, memoryPoints []*entities.ServerMetricPoint
	for rows.Next() {
		var timestamp time.Time
		var cpuUsage, memoryUsage float64

		err := rows.Scan(&timestamp, &cpuUsage, &memoryUsage)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to scan CPU/Memory point: %w", err)
		}

		cpuPoints = append(cpuPoints, &entities.ServerMetricPoint{
			Timestamp: timestamp,
			Value:     cpuUsage,
			Unit:      "%",
		})

		memoryPoints = append(memoryPoints, &entities.ServerMetricPoint{
			Timestamp: timestamp,
			Value:     memoryUsage,
			Unit:      "%",
		})
	}

	return cpuPoints, memoryPoints, nil
}

// CleanupOldMetrics removes old metric data based on retention policy
func (r *PostgreSQLServerMetricRepository) CleanupOldMetrics(retentionDays int) (int, error) {
	query := `
		DELETE FROM server_metrics_timeseries
		WHERE timestamp < NOW() - ($1 || ' days')::INTERVAL
	`

	result, err := r.db.Exec(query, retentionDays)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old metrics: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}

// GetDataQualityReport provides data quality metrics for a server
func (r *PostgreSQLServerMetricRepository) GetDataQualityReport(serverID string, duration time.Duration) (map[string]float64, error) {
	startTime := time.Now().Add(-duration)

	query := `
		SELECT
			AVG(data_quality_score) as avg_quality,
			MIN(data_quality_score) as min_quality,
			MAX(data_quality_score) as max_quality,
			COUNT(*) as total_records,
			COUNT(CASE WHEN data_quality_score >= 0.9 THEN 1 END) as high_quality_records
		FROM server_metrics_timeseries
		WHERE server_id = $1 AND timestamp >= $2
	`

	row := r.db.QueryRow(query, serverID, startTime)

	var avgQuality, minQuality, maxQuality float64
	var totalRecords, highQualityRecords int64

	err := row.Scan(&avgQuality, &minQuality, &maxQuality, &totalRecords, &highQualityRecords)
	if err != nil {
		return nil, fmt.Errorf("failed to get data quality report: %w", err)
	}

	qualityPercentage := 0.0
	if totalRecords > 0 {
		qualityPercentage = float64(highQualityRecords) / float64(totalRecords) * 100
	}

	return map[string]float64{
		"average_quality":      avgQuality,
		"minimum_quality":      minQuality,
		"maximum_quality":      maxQuality,
		"total_records":        float64(totalRecords),
		"high_quality_percent": qualityPercentage,
	}, nil
}

// Helper method to execute the database migration
func (r *PostgreSQLServerMetricRepository) RunMigrations() error {
	// This could read the migration file and execute it
	// For now, we'll assume migrations are run separately
	return nil
}
