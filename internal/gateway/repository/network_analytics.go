package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ============================================================================
// NETWORK ANALYTICS REPOSITORY
// ============================================================================
//
// This repository handles queries for network analytics data using adaptive
// table selection based on time ranges.
//
// TABLES USED:
// - network_metrics_1min
// - network_metrics_5min
// - network_metrics_hourly
// - network_metrics_daily
//
// COMPLIANCE: CLAUDE.md
// - Parameterized queries
// - Adaptive table selection
// - Proper error handling

// NetworkAnalyticsRepository handles network metrics queries
type NetworkAnalyticsRepository struct {
	getDB func() *sql.DB
}

// NewNetworkAnalyticsRepository creates a new repository instance
func NewNetworkAnalyticsRepository(getDB func() *sql.DB) *NetworkAnalyticsRepository {
	return &NetworkAnalyticsRepository{
		getDB: getDB,
	}
}

// selectNetworkMetricsTable selects the optimal table based on time range
// Optimizes chart readability by using appropriate aggregation levels:
// - 1min: 7 days retention (raw data, ~60 datapoints per hour)
// - 5min: 30 days retention (aggregated, ~288 datapoints per day)
// - hourly: 0-730 days retention (aggregated, ~168 datapoints per week)
// - daily: long-term retention (aggregated, ~30 datapoints per month, ~365 per year)
func (r *NetworkAnalyticsRepository) selectNetworkMetricsTable(from, to time.Time) string {
	duration := to.Sub(from)

	// Select table based on time range for optimal chart readability
	switch {
	case duration <= 1*time.Hour:
		// 1H: Use 1-minute raw data (~60 datapoints)
		return "network_metrics_1min"
	case duration <= 24*time.Hour:
		// 1D: Use 5-minute aggregated data (~288 datapoints)
		return "network_metrics_5min"
	case duration <= 7*24*time.Hour:
		// 1W: Use hourly aggregated data (~168 datapoints)
		return "network_metrics_hourly"
	case duration <= 30*24*time.Hour:
		// 1M: Use daily aggregated data (~30 datapoints)
		return "network_metrics_daily"
	default:
		// 1Y: Use daily aggregated data (~365 datapoints)
		return "network_metrics_daily"
	}
}

// NetworkMetricsSummary contains aggregated network metrics
type NetworkMetricsSummary struct {
	TotalTrafficBytes int64   `json:"total_traffic_bytes"`
	TotalRxBytes      int64   `json:"total_rx_bytes"`
	TotalTxBytes      int64   `json:"total_tx_bytes"`
	TotalRxPackets    int64   `json:"total_rx_packets"`
	TotalTxPackets    int64   `json:"total_tx_packets"`
	AvgBandwidthMbps  float64 `json:"avg_bandwidth_mbps"`
	ActiveInterfaces  int     `json:"active_interfaces"`
	NetworkEfficiency float64 `json:"network_efficiency"`
	TableUsed         string  `json:"table_used"`  // Deprecated: use TableName
	TableName         string  `json:"table_name"`  // Full table name (e.g., "network_metrics_1min")
	TableType         string  `json:"table_type"`  // Aggregation level (raw, 1min, 5min, hourly)
	Granularity       string  `json:"granularity"` // Human-readable (e.g., "1 minute aggregation")
	RowsReturned      int     `json:"rows_returned"`
	QueryTimeMs       int64   `json:"query_time_ms"`
}

// NetworkTrafficPoint represents a single traffic measurement point
type NetworkTrafficPoint struct {
	Time      time.Time `json:"time"`
	RxBytes   int64     `json:"rx_bytes"`
	TxBytes   int64     `json:"tx_bytes"`
	RxPackets int64     `json:"rx_packets"`
	TxPackets int64     `json:"tx_packets"`
}

// InterfaceStats contains statistics for a single interface
type InterfaceStats struct {
	InterfaceName     string  `json:"interface_name"`
	TotalRxBytes      int64   `json:"total_rx_bytes"`
	TotalTxBytes      int64   `json:"total_tx_bytes"`
	TotalTrafficBytes int64   `json:"total_traffic_bytes"`
	TotalRxPackets    int64   `json:"total_rx_packets"`
	TotalTxPackets    int64   `json:"total_tx_packets"`
	AvgSpeedMbps      float64 `json:"avg_speed_mbps"`
	Status            string  `json:"status"`
	UptimePercent     float64 `json:"uptime_percent"`
}

// GetNetworkMetrics returns the traffic of the physical interfaces in a time
// range. The rollups hold the traffic of each period, so the total is their sum;
// VPN interfaces carry the same data once more.
func (r *NetworkAnalyticsRepository) GetNetworkMetrics(ctx context.Context, agentID string, from, to time.Time) (*NetworkMetricsSummary, error) {
	startTime := time.Now()

	// Select optimal table based on time range
	tableName := r.selectNetworkMetricsTable(from, to)

	query := fmt.Sprintf(`
		SELECT
			COALESCE(SUM(rx_bytes + tx_bytes) FILTER (WHERE %[2]s), 0)::bigint as total_traffic,
			COALESCE(SUM(rx_bytes) FILTER (WHERE %[2]s), 0)::bigint as total_rx,
			COALESCE(SUM(tx_bytes) FILTER (WHERE %[2]s), 0)::bigint as total_tx,
			COALESCE(SUM(rx_packets) FILTER (WHERE %[2]s), 0)::bigint as total_rx_packets,
			COALESCE(SUM(tx_packets) FILTER (WHERE %[2]s), 0)::bigint as total_tx_packets,
			COUNT(DISTINCT interface_name) FILTER (WHERE interface_name !~ '^(lo|veth|v0-)') as active_interfaces,
			COUNT(*) as row_count
		FROM %[1]s
		WHERE agent_id = $1 AND time >= $2 AND time <= $3
	`, tableName, physicalNIC)

	var summary NetworkMetricsSummary
	var rowCount int64
	err := r.getDB().QueryRowContext(ctx, query, agentID, from, to).Scan(
		&summary.TotalTrafficBytes,
		&summary.TotalRxBytes,
		&summary.TotalTxBytes,
		&summary.TotalRxPackets,
		&summary.TotalTxPackets,
		&summary.ActiveInterfaces,
		&rowCount,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to query network metrics: %w", err)
	}

	// Calculate average bandwidth in Mbps
	durationSeconds := to.Sub(from).Seconds()
	if durationSeconds > 0 {
		totalBits := float64(summary.TotalTrafficBytes) * 8
		summary.AvgBandwidthMbps = (totalBits / durationSeconds) / 1_000_000
	}

	// Calculate network efficiency (packets per MB) - NOT a percentage
	// This metric shows packet overhead/efficiency
	if summary.TotalTrafficBytes > 0 {
		totalPackets := float64(summary.TotalRxPackets + summary.TotalTxPackets)
		totalMB := float64(summary.TotalTrafficBytes) / 1_048_576
		summary.NetworkEfficiency = totalPackets / totalMB
	}

	// Set table metadata for frontend badge
	summary.TableUsed = tableName // Deprecated
	summary.TableName = tableName
	summary.TableType = getTableType(tableName)
	summary.Granularity = getGranularity(tableName)
	summary.RowsReturned = int(rowCount)
	summary.QueryTimeMs = time.Since(startTime).Milliseconds()

	return &summary, nil
}

// GetNetworkTraffic returns the traffic of the physical interfaces per period.
func (r *NetworkAnalyticsRepository) GetNetworkTraffic(ctx context.Context, agentID string, from, to time.Time) ([]NetworkTrafficPoint, error) {
	tableName := r.selectNetworkMetricsTable(from, to)

	query := fmt.Sprintf(`
		SELECT time, SUM(rx_bytes)::bigint, SUM(tx_bytes)::bigint, SUM(rx_packets)::bigint, SUM(tx_packets)::bigint
		FROM %s
		WHERE agent_id = $1 AND time >= $2 AND time <= $3 AND %s
		GROUP BY time
		ORDER BY time ASC
	`, tableName, physicalNIC)

	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query network traffic: %w", err)
	}
	defer rows.Close()

	var points []NetworkTrafficPoint
	for rows.Next() {
		var point NetworkTrafficPoint
		err := rows.Scan(
			&point.Time,
			&point.RxBytes,
			&point.TxBytes,
			&point.RxPackets,
			&point.TxPackets,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan traffic point: %w", err)
		}
		points = append(points, point)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating traffic rows: %w", err)
	}

	return points, nil
}

// GetInterfaceStats returns the traffic per interface, VPN interfaces included.
func (r *NetworkAnalyticsRepository) GetInterfaceStats(ctx context.Context, agentID string, from, to time.Time) ([]InterfaceStats, error) {
	tableName := r.selectNetworkMetricsTable(from, to)

	query := fmt.Sprintf(`
		SELECT
			interface_name,
			COALESCE(SUM(rx_bytes), 0)::bigint as total_rx,
			COALESCE(SUM(tx_bytes), 0)::bigint as total_tx,
			COALESCE(SUM(rx_packets), 0)::bigint as total_rx_packets,
			COALESCE(SUM(tx_packets), 0)::bigint as total_tx_packets,
			COALESCE(AVG(interface_speed_mbps), 0) as avg_speed,
			COALESCE((array_agg(interface_status ORDER BY time DESC))[1], '') as status,
			COUNT(*) as data_points,
			COUNT(*) FILTER (WHERE interface_status = 'up') as up_points
		FROM %s
		WHERE agent_id = $1 AND time >= $2 AND time <= $3
		GROUP BY interface_name
		ORDER BY COALESCE(SUM(rx_bytes + tx_bytes), 0) DESC
	`, tableName)

	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query interface stats: %w", err)
	}
	defer rows.Close()

	var stats []InterfaceStats
	for rows.Next() {
		var stat InterfaceStats
		var dataPoints, upPoints int
		err := rows.Scan(
			&stat.InterfaceName,
			&stat.TotalRxBytes,
			&stat.TotalTxBytes,
			&stat.TotalRxPackets,
			&stat.TotalTxPackets,
			&stat.AvgSpeedMbps,
			&stat.Status,
			&dataPoints,
			&upPoints,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan interface stat: %w", err)
		}

		stat.TotalTrafficBytes = stat.TotalRxBytes + stat.TotalTxBytes

		// Calculate uptime percentage
		if dataPoints > 0 {
			stat.UptimePercent = (float64(upPoints) / float64(dataPoints)) * 100
		}

		stats = append(stats, stat)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating interface stats rows: %w", err)
	}

	return stats, nil
}

// getTableType extracts table type from table name
// Examples: "network_metrics_1min" -> "1min", "network_metrics_hourly" -> "hourly"
func getTableType(tableName string) string {
	switch {
	case tableName == "network_metrics_1min":
		return "1min"
	case tableName == "network_metrics_5min":
		return "5min"
	case tableName == "network_metrics_hourly":
		return "hourly"
	case tableName == "network_metrics_daily":
		return "daily"
	default:
		return "raw"
	}
}

// getGranularity returns human-readable granularity description
func getGranularity(tableName string) string {
	switch {
	case tableName == "network_metrics_1min":
		return "1 minute"
	case tableName == "network_metrics_5min":
		return "5 minutes"
	case tableName == "network_metrics_hourly":
		return "hourly"
	case tableName == "network_metrics_daily":
		return "daily"
	default:
		return "raw (unaggregated)"
	}
}
