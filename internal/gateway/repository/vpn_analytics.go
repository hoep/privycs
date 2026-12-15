package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// VPN ANALYTICS REPOSITORY
// ============================================================================
//
// This repository handles queries for VPN analytics data using adaptive
// table selection based on time ranges.
//
// TABLES USED:
// - wireguard_metrics_1min / wireguard_metrics_hourly / wireguard_metrics_daily
// - peer_traffic_metrics_1min / peer_traffic_metrics_hourly / peer_traffic_metrics_daily
//
// COMPLIANCE: CLAUDE.md
// - Parameterized queries
// - Adaptive table selection
// - Proper error handling

// VPNAnalyticsRepository handles VPN metrics queries
type VPNAnalyticsRepository struct {
	getDB func() *sql.DB
}

// NewVPNAnalyticsRepository creates a new repository instance
func NewVPNAnalyticsRepository(getDB func() *sql.DB) *VPNAnalyticsRepository {
	return &VPNAnalyticsRepository{
		getDB: getDB,
	}
}

// selectWireguardMetricsTable selects the optimal table based on time range
// ALIGNED WITH peer_analytics_api.go selectAdaptiveTable() for consistent results
func (r *VPNAnalyticsRepository) selectWireguardMetricsTable(from, to time.Time) string {
	duration := to.Sub(from)

	// Select table based on time range to match Peer Analytics API behavior:
	// - 1h → wireguard_metrics_1min
	// - 1d (24h) → wireguard_metrics_hourly (MUST use hourly to match Peer Analytics!)
	// - 1w (7d) → wireguard_metrics_hourly
	// - 1m+ (30d+) → wireguard_metrics_daily
	switch {
	case duration <= 6*time.Hour:
		return "wireguard_metrics_1min"
	case duration <= 7*24*time.Hour:
		return "wireguard_metrics_hourly"
	default:
		return "wireguard_metrics_daily"
	}
}

// selectPeerTrafficMetricsTable selects the optimal table based on time range
// ALIGNED WITH peer_analytics_api.go selectAdaptiveTable() for consistent results
func (r *VPNAnalyticsRepository) selectPeerTrafficMetricsTable(from, to time.Time) string {
	duration := to.Sub(from)

	// Select table based on time range to match Peer Analytics API behavior:
	// - 1h → peer_traffic_metrics_1min
	// - 1d (24h) → peer_traffic_metrics_hourly (MUST use hourly to match Peer Analytics!)
	// - 1w (7d) → peer_traffic_metrics_hourly
	// - 1m+ (30d+) → peer_traffic_metrics_daily
	switch {
	case duration <= 6*time.Hour:
		return "peer_traffic_metrics_1min"
	case duration <= 7*24*time.Hour:
		return "peer_traffic_metrics_hourly"
	default:
		return "peer_traffic_metrics_daily"
	}
}

// VPNMetricsSummary contains aggregated VPN metrics
type VPNMetricsSummary struct {
	TotalVPNTrafficBytes int64   `json:"total_vpn_traffic_bytes"`
	TotalRxBytes         int64   `json:"total_rx_bytes"`
	TotalTxBytes         int64   `json:"total_tx_bytes"`
	AvgConnectedPeers    float64 `json:"avg_connected_peers"`
	TotalPeers           int     `json:"total_peers"`
	AvgLatencyMs         float64 `json:"avg_latency_ms"`
	AvgPacketLoss        float64 `json:"avg_packet_loss_percent"`
	ConnectionStability  float64 `json:"connection_stability"`
	TableUsed            string  `json:"table_used"`
	RowsReturned         int     `json:"rows_returned"`
	QueryTimeMs          int64   `json:"query_time_ms"`
}

// VPNTrafficPoint represents a single VPN traffic measurement
type VPNTrafficPoint struct {
	Time           time.Time `json:"time"`
	RxBytes        int64     `json:"rx_bytes"`
	TxBytes        int64     `json:"tx_bytes"`
	ConnectedPeers int       `json:"connected_peers"`
	TotalPeers     int       `json:"total_peers"`
	AvgLatencyMs   float64   `json:"avg_latency_ms"`
	AvgPacketLoss  float64   `json:"avg_packet_loss_percent"`
}

// PeerStats contains statistics for a single peer
type PeerStats struct {
	PeerPublicKey        string    `json:"peer_public_key"`
	PeerName             string    `json:"peer_name"`
	PeerType             string    `json:"peer_type"`
	Endpoint             string    `json:"endpoint"`
	ConnectedIP          string    `json:"connected_ip"`
	TotalRxBytes         int64     `json:"total_rx_bytes"`
	TotalTxBytes         int64     `json:"total_tx_bytes"`
	TotalTrafficBytes    int64     `json:"total_traffic_bytes"`
	AvgLatencyMs         float64   `json:"avg_latency_ms"`
	AvgPacketLoss        float64   `json:"avg_packet_loss_percent"`
	LastHandshake        time.Time `json:"last_handshake"`
	ConnectionStatus     string    `json:"connection_status"`
	IsConnected          bool      `json:"is_connected"`
	LastHandshakeSeconds int       `json:"last_handshake_seconds_ago"`
}

// GetVPNMetrics returns aggregated VPN metrics for a time range
// NOTE: peer_traffic_metrics_* tables now contain PRE-CALCULATED DELTAS (not cumulative counters)
// Simply SUM the deltas directly - no LAG() needed
func (r *VPNAnalyticsRepository) GetVPNMetrics(ctx context.Context, agentID string, from, to time.Time) (*VPNMetricsSummary, error) {
	startTime := time.Now()

	// Use peer_traffic_metrics table (same as GetPeerStats) for consistency
	tableName := r.selectPeerTrafficMetricsTable(from, to)

	// The rollups store the traffic of each bucket as a delta: sum them per
	// peer (as GetPeerStats does). MAX - MIN of deltas is meaningless.
	query := fmt.Sprintf(`
		WITH peer_deltas AS (
			SELECT
				peer_public_key,
				SUM(rx_bytes) as rx_delta,
				SUM(tx_bytes) as tx_delta,
				(array_agg(is_connected ORDER BY time DESC))[1] as is_connected
			FROM %s
			WHERE agent_id = $1
			  AND time >= $2
			  AND time <= $3
			GROUP BY peer_public_key
		)
		SELECT
			COALESCE(SUM(rx_delta + tx_delta), 0) as total_traffic,
			COALESCE(SUM(rx_delta), 0) as total_rx,
			COALESCE(SUM(tx_delta), 0) as total_tx,
			COALESCE(AVG(CASE WHEN is_connected THEN 1.0 ELSE 0.0 END), 0) as avg_connected,
			COUNT(*) as max_total_peers,
			0.0 as avg_latency,
			0.0 as avg_packet_loss,
			COUNT(*) as row_count
		FROM peer_deltas
	`, tableName)

	var summary VPNMetricsSummary
	var rowCount int64
	err := r.getDB().QueryRowContext(ctx, query, agentID, from, to).Scan(
		&summary.TotalVPNTrafficBytes,
		&summary.TotalRxBytes,
		&summary.TotalTxBytes,
		&summary.AvgConnectedPeers,
		&summary.TotalPeers,
		&summary.AvgLatencyMs,
		&summary.AvgPacketLoss,
		&rowCount,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to query VPN metrics: %w", err)
	}

	// Get latency and packet loss from wireguard_metrics table.
	// Errors are intentionally ignored - latency/packet loss are optional
	// and these values will remain at 0.0 if enrichment fails.
	_ = r.enrichSummaryWithMetrics(ctx, agentID, from, to, &summary)

	// Calculate connection stability (100 - avg packet loss)
	summary.ConnectionStability = 100.0 - summary.AvgPacketLoss

	summary.TableUsed = tableName
	summary.RowsReturned = int(rowCount)
	summary.QueryTimeMs = time.Since(startTime).Milliseconds()

	return &summary, nil
}

// enrichSummaryWithMetrics adds latency and packet loss data to summary
func (r *VPNAnalyticsRepository) enrichSummaryWithMetrics(ctx context.Context, agentID string, from, to time.Time, summary *VPNMetricsSummary) error {
	tableName := r.selectWireguardMetricsTable(from, to)

	query := fmt.Sprintf(`
		SELECT
			COALESCE(AVG(latency_ms), 0) as avg_latency,
			COALESCE(AVG(packet_loss_percent), 0) as avg_packet_loss
		FROM %s
		WHERE agent_id = $1
		  AND time >= $2
		  AND time <= $3
		  AND peer_public_key != ''
	`, tableName)

	err := r.getDB().QueryRowContext(ctx, query, agentID, from, to).Scan(
		&summary.AvgLatencyMs,
		&summary.AvgPacketLoss,
	)

	if err != nil {
		return err
	}

	return nil
}

// GetVPNTraffic returns time-series VPN traffic data with deltas per time bucket
// NOTE: wireguard_metrics_* tables contain cumulative counters - calculate deltas using LAG()
// Counter resets are handled by setting delta to 0 (not the new counter value)
func (r *VPNAnalyticsRepository) GetVPNTraffic(ctx context.Context, agentID string, from, to time.Time) ([]VPNTrafficPoint, error) {
	tableName := r.selectWireguardMetricsTable(from, to)

	// wireguard_metrics tables contain cumulative counters - use LAG() with proper reset handling
	query := fmt.Sprintf(`
		WITH per_interface_deltas AS (
			SELECT
				time,
				interface_name,
				CASE
					WHEN rx_bytes < LAG(rx_bytes) OVER (PARTITION BY interface_name ORDER BY time) THEN 0
					ELSE COALESCE(rx_bytes - LAG(rx_bytes) OVER (PARTITION BY interface_name ORDER BY time), 0)
				END as rx_bytes_delta,
				CASE
					WHEN tx_bytes < LAG(tx_bytes) OVER (PARTITION BY interface_name ORDER BY time) THEN 0
					ELSE COALESCE(tx_bytes - LAG(tx_bytes) OVER (PARTITION BY interface_name ORDER BY time), 0)
				END as tx_bytes_delta,
				connected_peers,
				total_peers,
				latency_ms,
				packet_loss_percent
			FROM %s
			WHERE agent_id = $1
			  AND time >= $2
			  AND time <= $3
			  AND peer_public_key = ''
		)
		SELECT
			time,
			COALESCE(SUM(rx_bytes_delta), 0) as rx_bytes,
			COALESCE(SUM(tx_bytes_delta), 0) as tx_bytes,
			COALESCE(AVG(connected_peers), 0) as connected_peers,
			COALESCE(MAX(total_peers), 0) as total_peers,
			COALESCE(AVG(latency_ms), 0) as avg_latency,
			COALESCE(AVG(packet_loss_percent), 0) as avg_packet_loss
		FROM per_interface_deltas
		WHERE rx_bytes_delta IS NOT NULL OR tx_bytes_delta IS NOT NULL
		GROUP BY time
		ORDER BY time ASC
	`, tableName)

	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query VPN traffic: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var points []VPNTrafficPoint
	for rows.Next() {
		var point VPNTrafficPoint
		var connectedPeers, totalPeers float64
		err := rows.Scan(
			&point.Time,
			&point.RxBytes,
			&point.TxBytes,
			&connectedPeers,
			&totalPeers,
			&point.AvgLatencyMs,
			&point.AvgPacketLoss,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan VPN traffic point: %w", err)
		}
		point.ConnectedPeers = int(connectedPeers)
		point.TotalPeers = int(totalPeers)
		points = append(points, point)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating VPN traffic rows: %w", err)
	}

	return points, nil
}

// GetPeerStats returns statistics per peer
// NOTE: peer_traffic_metrics_* tables now contain PRE-CALCULATED DELTAS (not cumulative counters)
// Simply SUM the deltas directly - no LAG() needed
func (r *VPNAnalyticsRepository) GetPeerStats(ctx context.Context, agentID string, from, to time.Time) ([]PeerStats, error) {
	tableName := r.selectPeerTrafficMetricsTable(from, to)

	// Tables contain pre-calculated deltas - just SUM them directly
	query := fmt.Sprintf(`
		SELECT
			m.peer_public_key,
			COALESCE(p.peer_name, 'Unnamed Peer') as peer_name,
			COALESCE(p.peer_type, 'other') as peer_type,
			COALESCE(p.endpoint, '') as endpoint,
			COALESCE((array_agg(m.connected_ip::text ORDER BY m.time DESC))[1], '') as connected_ip,
			COALESCE(SUM(m.rx_bytes), 0) as total_rx,
			COALESCE(SUM(m.tx_bytes), 0) as total_tx,
			COALESCE(MAX(m.last_handshake), '1970-01-01'::timestamp) as last_handshake,
			COALESCE((array_agg(m.is_connected ORDER BY m.time DESC))[1], false) as is_connected
		FROM %s m
		LEFT JOIN wireguard_peers p ON m.peer_public_key = p.public_key
		WHERE m.agent_id = $1
		  AND m.time >= $2
		  AND m.time <= $3
		GROUP BY m.peer_public_key, p.peer_name, p.peer_type, p.endpoint
		ORDER BY (SUM(m.rx_bytes) + SUM(m.tx_bytes)) DESC
	`, tableName)

	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query peer stats: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var stats []PeerStats
	for rows.Next() {
		var stat PeerStats
		err := rows.Scan(
			&stat.PeerPublicKey,
			&stat.PeerName,
			&stat.PeerType,
			&stat.Endpoint,
			&stat.ConnectedIP,
			&stat.TotalRxBytes,
			&stat.TotalTxBytes,
			&stat.LastHandshake,
			&stat.IsConnected,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan peer stat: %w", err)
		}

		stat.TotalTrafficBytes = stat.TotalRxBytes + stat.TotalTxBytes

		// Calculate last handshake seconds ago
		if !stat.LastHandshake.IsZero() {
			stat.LastHandshakeSeconds = int(time.Since(stat.LastHandshake).Seconds())
		}

		// Determine connection status
		if stat.IsConnected {
			stat.ConnectionStatus = "connected"
		} else {
			stat.ConnectionStatus = "disconnected"
		}

		stats = append(stats, stat)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating peer stats rows: %w", err)
	}

	// Get latency and packet loss from wireguard_metrics table
	if err := r.enrichPeerStatsWithMetrics(ctx, agentID, from, to, stats); err != nil {
		// Log error but don't fail - latency/packet loss are optional
		logger.Warning("VPN Analytics: Failed to enrich peer stats with latency/packet loss metrics: %v", err)
	}

	return stats, nil
}

// enrichPeerStatsWithMetrics adds latency and packet loss data to peer stats
func (r *VPNAnalyticsRepository) enrichPeerStatsWithMetrics(ctx context.Context, agentID string, from, to time.Time, stats []PeerStats) error {
	tableName := r.selectWireguardMetricsTable(from, to)

	query := fmt.Sprintf(`
		SELECT
			peer_public_key,
			COALESCE(AVG(latency_ms), 0) as avg_latency,
			COALESCE(AVG(packet_loss_percent), 0) as avg_packet_loss
		FROM %s
		WHERE agent_id = $1
		  AND time >= $2
		  AND time <= $3
		  AND peer_public_key != ''
		GROUP BY peer_public_key
	`, tableName)

	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	metricsMap := make(map[string]struct {
		latency    float64
		packetLoss float64
	})

	for rows.Next() {
		var peerKey string
		var latency, packetLoss float64
		if err := rows.Scan(&peerKey, &latency, &packetLoss); err != nil {
			return err
		}
		metricsMap[peerKey] = struct {
			latency    float64
			packetLoss float64
		}{latency, packetLoss}
	}

	// Enrich stats with metrics data
	for i := range stats {
		if metrics, ok := metricsMap[stats[i].PeerPublicKey]; ok {
			stats[i].AvgLatencyMs = metrics.latency
			stats[i].AvgPacketLoss = metrics.packetLoss
		}
	}

	return rows.Err()
}
