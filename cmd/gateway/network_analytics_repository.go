package main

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
func (r *NetworkAnalyticsRepository) selectNetworkMetricsTable(from, to time.Time) string {
	duration := to.Sub(from)

	// Select table based on time range for optimal performance
	switch {
	case duration <= 1*time.Hour:
		return "network_metrics_1min"
	case duration <= 6*time.Hour:
		return "network_metrics_5min"
	case duration <= 24*time.Hour:
		return "network_metrics_5min"
	case duration <= 7*24*time.Hour:
		return "network_metrics_hourly"
	default:
		return "network_metrics_daily"
	}
}

// NetworkMetricsSummary contains aggregated network metrics
type NetworkMetricsSummary struct {
	TotalTrafficBytes  int64   `json:"total_traffic_bytes"`
	TotalRxBytes       int64   `json:"total_rx_bytes"`
	TotalTxBytes       int64   `json:"total_tx_bytes"`
	TotalRxPackets     int64   `json:"total_rx_packets"`
	TotalTxPackets     int64   `json:"total_tx_packets"`
	AvgBandwidthMbps   float64 `json:"avg_bandwidth_mbps"`
	ActiveInterfaces   int     `json:"active_interfaces"`
	NetworkEfficiency  float64 `json:"network_efficiency"`
	TableUsed          string  `json:"table_used"`
	RowsReturned       int     `json:"rows_returned"`
	QueryTimeMs        int64   `json:"query_time_ms"`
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
	InterfaceName    string  `json:"interface_name"`
	TotalRxBytes     int64   `json:"total_rx_bytes"`
	TotalTxBytes     int64   `json:"total_tx_bytes"`
	TotalTrafficBytes int64  `json:"total_traffic_bytes"`
	TotalRxPackets   int64   `json:"total_rx_packets"`
	TotalTxPackets   int64   `json:"total_tx_packets"`
	AvgSpeedMbps     float64 `json:"avg_speed_mbps"`
	Status           string  `json:"status"`
	UptimePercent    float64 `json:"uptime_percent"`
}

// GetNetworkMetrics returns aggregated network metrics for a time range
func (r *NetworkAnalyticsRepository) GetNetworkMetrics(ctx context.Context, agentID string, from, to time.Time) (*NetworkMetricsSummary, error) {
	startTime := time.Now()

	// Select optimal table based on time range
	tableName := r.selectNetworkMetricsTable(from, to)

	query := fmt.Sprintf(`
		SELECT
			COALESCE(SUM(rx_bytes + tx_bytes), 0) as total_traffic,
			COALESCE(SUM(rx_bytes), 0) as total_rx,
			COALESCE(SUM(tx_bytes), 0) as total_tx,
			COALESCE(SUM(rx_packets), 0) as total_rx_packets,
			COALESCE(SUM(tx_packets), 0) as total_tx_packets,
			COUNT(DISTINCT interface_name) as active_interfaces,
			COUNT(*) as row_count
		FROM %s
		WHERE agent_id = $1
		  AND time >= $2
		  AND time <= $3
	`, tableName)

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

	// Calculate network efficiency (packets per MB)
	if summary.TotalTrafficBytes > 0 {
		totalPackets := float64(summary.TotalRxPackets + summary.TotalTxPackets)
		totalMB := float64(summary.TotalTrafficBytes) / 1_048_576
		summary.NetworkEfficiency = totalPackets / totalMB
	}

	summary.TableUsed = tableName
	summary.RowsReturned = int(rowCount)
	summary.QueryTimeMs = time.Since(startTime).Milliseconds()

	return &summary, nil
}

// GetNetworkTraffic returns time-series traffic data
func (r *NetworkAnalyticsRepository) GetNetworkTraffic(ctx context.Context, agentID string, from, to time.Time) ([]NetworkTrafficPoint, error) {
	tableName := r.selectNetworkMetricsTable(from, to)

	query := fmt.Sprintf(`
		SELECT
			time,
			COALESCE(SUM(rx_bytes), 0) as rx_bytes,
			COALESCE(SUM(tx_bytes), 0) as tx_bytes,
			COALESCE(SUM(rx_packets), 0) as rx_packets,
			COALESCE(SUM(tx_packets), 0) as tx_packets
		FROM %s
		WHERE agent_id = $1
		  AND time >= $2
		  AND time <= $3
		GROUP BY time
		ORDER BY time ASC
	`, tableName)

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

// GetInterfaceStats returns statistics per interface
func (r *NetworkAnalyticsRepository) GetInterfaceStats(ctx context.Context, agentID string, from, to time.Time) ([]InterfaceStats, error) {
	tableName := r.selectNetworkMetricsTable(from, to)

	query := fmt.Sprintf(`
		SELECT
			interface_name,
			COALESCE(SUM(rx_bytes), 0) as total_rx,
			COALESCE(SUM(tx_bytes), 0) as total_tx,
			COALESCE(SUM(rx_packets), 0) as total_rx_packets,
			COALESCE(SUM(tx_packets), 0) as total_tx_packets,
			COALESCE(AVG(interface_speed_mbps), 0) as avg_speed,
			MAX(interface_status) as status,
			COUNT(*) as data_points,
			COUNT(CASE WHEN interface_status = 'up' THEN 1 END) as up_points
		FROM %s
		WHERE agent_id = $1
		  AND time >= $2
		  AND time <= $3
		GROUP BY interface_name
		ORDER BY (SUM(rx_bytes) + SUM(tx_bytes)) DESC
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
