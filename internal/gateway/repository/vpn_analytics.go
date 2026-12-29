package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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
	LatencyMeasured      bool    `json:"latency_measured"`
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
	Protocol             string    `json:"protocol"`
	InterfaceName        string    `json:"interface_name"`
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
// The rollups hold the traffic of each period, so the total is their sum.
func (r *VPNAnalyticsRepository) GetVPNMetrics(ctx context.Context, agentID string, from, to time.Time) (*VPNMetricsSummary, error) {
	startTime := time.Now()

	tableName := r.selectPeerTrafficMetricsTable(from, to)

	// #nosec G202 -- the tier is a fixed literal, every value is an argument
	query := `
		WITH peers AS (
			SELECT SUM(rx_bytes) AS rx, SUM(tx_bytes) AS tx,
				(array_agg(is_connected ORDER BY time DESC))[1] AS is_connected
			FROM ` + vpnRollups(strings.TrimPrefix(tableName, "peer_traffic_metrics_")) + ` v
			WHERE agent_id = $1 AND time >= $2 AND time <= $3
			GROUP BY protocol, interface_name, peer
		)
		SELECT
			COALESCE(SUM(rx + tx), 0)::bigint as total_traffic,
			COALESCE(SUM(rx), 0)::bigint as total_rx,
			COALESCE(SUM(tx), 0)::bigint as total_tx,
			COALESCE(AVG(CASE WHEN is_connected THEN 1.0 ELSE 0.0 END), 0) as avg_connected,
			COUNT(*) as max_total_peers,
			0.0 as avg_latency,
			0.0 as avg_packet_loss,
			COUNT(*) as row_count
		FROM peers`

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
			COALESCE(AVG(packet_loss_percent), 0) as avg_packet_loss,
			COUNT(packet_loss_percent) > 0 as measured
		FROM %s
		WHERE agent_id = $1
		  AND time >= $2
		  AND time <= $3
		  AND peer_public_key != ''
	`, tableName)

	err := r.getDB().QueryRowContext(ctx, query, agentID, from, to).Scan(
		&summary.AvgLatencyMs,
		&summary.AvgPacketLoss,
		&summary.LatencyMeasured,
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
// of all protocols; a key used on two interfaces is two peers.
func (r *VPNAnalyticsRepository) GetPeerStats(ctx context.Context, agentID string, from, to time.Time) ([]PeerStats, error) {
	tableName := r.selectPeerTrafficMetricsTable(from, to)

	// The name of a provider exit is only stored with its key: its interface
	// belongs to the exit, not to a configured WireGuard interface. An exit that
	// was deleted or moved to another server goes by its interface.
	// #nosec G202 -- the tier is a fixed literal, every value is an argument
	query := `
		SELECT v.protocol, v.interface_name, v.peer,
			COALESCE(d.name, any_peer.peer_name, CASE WHEN v.protocol = 'wireguard' THEN v.interface_name ELSE v.peer END) AS name,
			COALESCE(d.peer_type, any_peer.peer_type, 'other') AS peer_type,
			COALESCE(NULLIF(d.endpoint, ''), v.endpoint, any_peer.endpoint, '') AS endpoint,
			v.address, v.rx, v.tx, COALESCE(v.last_handshake, '1970-01-01'::timestamptz), v.is_connected, v.latency_ms, v.packet_loss
		FROM (
			SELECT protocol, agent_id, interface_name, peer,
				(array_agg(address ORDER BY time DESC))[1] AS address,
				(array_agg(endpoint ORDER BY time DESC))[1] AS endpoint,
				COALESCE(SUM(rx_bytes), 0)::bigint AS rx, COALESCE(SUM(tx_bytes), 0)::bigint AS tx,
				MAX(last_handshake) AS last_handshake,
				COALESCE((array_agg(is_connected ORDER BY time DESC))[1], FALSE) AS is_connected,
				COALESCE(AVG(latency_ms), 0) AS latency_ms, COALESCE(AVG(packet_loss), 0) AS packet_loss
			FROM ` + vpnRollups(strings.TrimPrefix(tableName, "peer_traffic_metrics_")) + ` r
			WHERE agent_id = $1 AND time >= $2 AND time <= $3
			GROUP BY protocol, agent_id, interface_name, peer
		) v
		LEFT JOIN ` + vpnPeerDirectory + ` d USING (protocol, agent_id, interface_name, peer)
		LEFT JOIN LATERAL (
			SELECT peer_name, peer_type, endpoint FROM wireguard_peers
			WHERE v.protocol = 'wireguard' AND d.id IS NULL AND public_key = v.peer AND peer_name <> '' LIMIT 1
		) any_peer ON TRUE
		ORDER BY v.rx + v.tx DESC`

	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query peer stats: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var stats []PeerStats
	for rows.Next() {
		var stat PeerStats
		err := rows.Scan(
			&stat.Protocol,
			&stat.InterfaceName,
			&stat.PeerPublicKey,
			&stat.PeerName,
			&stat.PeerType,
			&stat.Endpoint,
			&stat.ConnectedIP,
			&stat.TotalRxBytes,
			&stat.TotalTxBytes,
			&stat.LastHandshake,
			&stat.IsConnected,
			&stat.AvgLatencyMs,
			&stat.AvgPacketLoss,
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

// enrichPeerStatsWithMetrics adds the measured latency and packet loss of the
// WireGuard peers; those of the other protocols are part of the rollups.
func (r *VPNAnalyticsRepository) enrichPeerStatsWithMetrics(ctx context.Context, agentID string, from, to time.Time, stats []PeerStats) error {
	query := fmt.Sprintf(`
		SELECT interface_name, peer_public_key,
			COALESCE(AVG(latency_ms), 0) as avg_latency,
			COALESCE(AVG(packet_loss_percent), 0) as avg_packet_loss
		FROM %s
		WHERE agent_id = $1 AND time >= $2 AND time <= $3 AND peer_public_key != ''
		GROUP BY interface_name, peer_public_key
	`, r.selectWireguardMetricsTable(from, to))

	type peerKey struct{ iface, key string }
	measured := map[peerKey][2]float64{}
	rows, err := r.getDB().QueryContext(ctx, query, agentID, from, to)
	err = eachRow(rows, err, func(scan func(...interface{}) error) error {
		var k peerKey
		var latency, packetLoss float64
		err := scan(&k.iface, &k.key, &latency, &packetLoss)
		measured[k] = [2]float64{latency, packetLoss}
		return err
	})
	for i := range stats {
		if m, ok := measured[peerKey{stats[i].InterfaceName, stats[i].PeerPublicKey}]; ok {
			stats[i].AvgLatencyMs, stats[i].AvgPacketLoss = m[0], m[1]
		}
	}
	return err
}
