package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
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
func (r *VPNAnalyticsRepository) selectWireguardMetricsTable(from, to time.Time) string {
	duration := to.Sub(from)

	// Select table based on time range for optimal performance
	switch {
	case duration <= 1*time.Hour:
		return "wireguard_metrics_1min"
	case duration <= 6*time.Hour:
		return "wireguard_metrics_1min"
	case duration <= 24*time.Hour:
		return "wireguard_metrics_1min"
	case duration <= 7*24*time.Hour:
		return "wireguard_metrics_hourly"
	default:
		return "wireguard_metrics_daily"
	}
}

// selectPeerTrafficMetricsTable selects the optimal table based on time range
func (r *VPNAnalyticsRepository) selectPeerTrafficMetricsTable(from, to time.Time) string {
	duration := to.Sub(from)

	// Select table based on time range for optimal performance
	switch {
	case duration <= 1*time.Hour:
		return "peer_traffic_metrics_1min"
	case duration <= 6*time.Hour:
		return "peer_traffic_metrics_1min"
	case duration <= 24*time.Hour:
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
// IMPORTANT: peer_traffic_metrics tables contain CUMULATIVE COUNTERS.
// We use LAG() window function to calculate deltas per time bucket, then SUM across all peers.
func (r *VPNAnalyticsRepository) GetVPNMetrics(ctx context.Context, agentID string, from, to time.Time) (*VPNMetricsSummary, error) {
	startTime := time.Now()

	// Use peer_traffic_metrics table (same as GetPeerStats) for consistency
	tableName := r.selectPeerTrafficMetricsTable(from, to)

	// ALL tables contain cumulative counters - use LAG() to calculate deltas
	query := fmt.Sprintf(`
		WITH per_peer_deltas AS (
			SELECT
				time,
				peer_public_key,
				CASE
					WHEN rx_bytes < LAG(rx_bytes) OVER (PARTITION BY peer_public_key ORDER BY time) THEN rx_bytes
					ELSE COALESCE(rx_bytes - LAG(rx_bytes) OVER (PARTITION BY peer_public_key ORDER BY time), 0)
				END as rx_bytes_delta,
				CASE
					WHEN tx_bytes < LAG(tx_bytes) OVER (PARTITION BY peer_public_key ORDER BY time) THEN tx_bytes
					ELSE COALESCE(tx_bytes - LAG(tx_bytes) OVER (PARTITION BY peer_public_key ORDER BY time), 0)
				END as tx_bytes_delta,
				is_connected
			FROM %s
			WHERE agent_id = $1
			  AND time >= $2
			  AND time <= $3
		)
		SELECT
			COALESCE(SUM(rx_bytes_delta + tx_bytes_delta), 0) as total_traffic,
			COALESCE(SUM(rx_bytes_delta), 0) as total_rx,
			COALESCE(SUM(tx_bytes_delta), 0) as total_tx,
			COALESCE(AVG(CASE WHEN is_connected THEN 1.0 ELSE 0.0 END), 0) as avg_connected,
			COALESCE(COUNT(DISTINCT peer_public_key), 0) as max_total_peers,
			0.0 as avg_latency,
			0.0 as avg_packet_loss,
			COUNT(*) as row_count
		FROM per_peer_deltas
		WHERE rx_bytes_delta IS NOT NULL OR tx_bytes_delta IS NOT NULL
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

	// Get latency and packet loss from wireguard_metrics table
	if err := r.enrichSummaryWithMetrics(ctx, agentID, from, to, &summary); err != nil {
		// Log error but don't fail - latency/packet loss are optional
		// These values will remain at 0.0 if enrichment fails
	}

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
// IMPORTANT: ALL tables contain cumulative counters - calculate deltas using LAG()
func (r *VPNAnalyticsRepository) GetVPNTraffic(ctx context.Context, agentID string, from, to time.Time) ([]VPNTrafficPoint, error) {
	tableName := r.selectWireguardMetricsTable(from, to)

	// ALL tables contain cumulative counters - use LAG() to calculate deltas
	query := fmt.Sprintf(`
		WITH per_interface_deltas AS (
			SELECT
				time,
				interface_name,
				CASE
					WHEN rx_bytes < LAG(rx_bytes) OVER (PARTITION BY interface_name ORDER BY time) THEN rx_bytes
					ELSE COALESCE(rx_bytes - LAG(rx_bytes) OVER (PARTITION BY interface_name ORDER BY time), 0)
				END as rx_bytes_delta,
				CASE
					WHEN tx_bytes < LAG(tx_bytes) OVER (PARTITION BY interface_name ORDER BY time) THEN tx_bytes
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

// GetPeerStats returns statistics per peer using LAG() delta calculation
// IMPORTANT: peer_traffic_metrics tables contain CUMULATIVE COUNTERS.
// We use LAG() window function to calculate deltas, then SUM for each peer.
func (r *VPNAnalyticsRepository) GetPeerStats(ctx context.Context, agentID string, from, to time.Time) ([]PeerStats, error) {
	tableName := r.selectPeerTrafficMetricsTable(from, to)

	// ALL tables contain cumulative counters - use LAG() to calculate deltas
	query := fmt.Sprintf(`
		WITH per_peer_deltas AS (
			SELECT
				m.peer_public_key,
				m.time,
				CASE
					WHEN m.rx_bytes < LAG(m.rx_bytes) OVER (PARTITION BY m.peer_public_key ORDER BY m.time) THEN m.rx_bytes
					ELSE COALESCE(m.rx_bytes - LAG(m.rx_bytes) OVER (PARTITION BY m.peer_public_key ORDER BY m.time), 0)
				END as rx_bytes_delta,
				CASE
					WHEN m.tx_bytes < LAG(m.tx_bytes) OVER (PARTITION BY m.peer_public_key ORDER BY m.time) THEN m.tx_bytes
					ELSE COALESCE(m.tx_bytes - LAG(m.tx_bytes) OVER (PARTITION BY m.peer_public_key ORDER BY m.time), 0)
				END as tx_bytes_delta,
				m.connected_ip,
				m.last_handshake,
				m.is_connected
			FROM %s m
			WHERE m.agent_id = $1
			  AND m.time >= $2
			  AND m.time <= $3
		)
		SELECT
			d.peer_public_key,
			COALESCE(p.peer_name, 'Unnamed Peer') as peer_name,
			COALESCE(p.peer_type, 'other') as peer_type,
			COALESCE(p.endpoint, '') as endpoint,
			COALESCE((array_agg(d.connected_ip::text ORDER BY d.time DESC))[1], '') as connected_ip,
			COALESCE(SUM(d.rx_bytes_delta), 0) as total_rx,
			COALESCE(SUM(d.tx_bytes_delta), 0) as total_tx,
			COALESCE(MAX(d.last_handshake), '1970-01-01'::timestamp) as last_handshake,
			COALESCE((array_agg(d.is_connected ORDER BY d.time DESC))[1], false) as is_connected
		FROM per_peer_deltas d
		LEFT JOIN wireguard_peers p ON d.peer_public_key = p.public_key
		WHERE d.rx_bytes_delta IS NOT NULL OR d.tx_bytes_delta IS NOT NULL
		GROUP BY d.peer_public_key, p.peer_name, p.peer_type, p.endpoint
		ORDER BY (SUM(d.rx_bytes_delta) + SUM(d.tx_bytes_delta)) DESC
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
		log.Printf("[WARN] VPN Analytics: Failed to enrich peer stats with latency/packet loss metrics: %v", err)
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
