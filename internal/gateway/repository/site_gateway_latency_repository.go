package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// SiteGatewayLatencyRepository handles PostgreSQL operations for server latency measurements
type SiteGatewayLatencyRepository struct {
	getDB func() *sql.DB // Function to get database connection from pool
}

// NewSiteGatewayLatencyRepository creates a new server latency repository
func NewSiteGatewayLatencyRepository(getDB func() *sql.DB) *SiteGatewayLatencyRepository {
	return &SiteGatewayLatencyRepository{getDB: getDB}
}

// Insert inserts a single latency measurement
func (r *SiteGatewayLatencyRepository) Insert(ctx context.Context, latency *SiteGatewayLatency) error {
	if err := latency.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Calculate packet loss if not already set
	if latency.PacketsSent > 0 && latency.PacketLossPercent == 0 {
		latency.CalculatePacketLoss()
	}

	// Set default timestamp if not provided
	if latency.Timestamp.IsZero() {
		latency.Timestamp = time.Now()
	}

	query := `
		INSERT INTO site_gateway_latency (
			timestamp, agent_id, gateway_id, hostname,
			latency_ms, min_latency_ms, max_latency_ms, avg_latency_ms, jitter_ms,
			packet_loss_percent, packets_sent, packets_received,
			measurement_type, measurement_duration_ms, measurement_success, error_message,
			gateway_endpoint, protocol
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
		)`

	_, err := r.getDB().ExecContext(ctx, query,
		latency.Timestamp, latency.AgentID, latency.GatewayID, latency.Hostname,
		latency.LatencyMS, toNullFloat64(latency.MinLatencyMS), toNullFloat64(latency.MaxLatencyMS),
		toNullFloat64(latency.AvgLatencyMS), latency.JitterMS,
		latency.PacketLossPercent, latency.PacketsSent, latency.PacketsReceived,
		latency.MeasurementType, latency.MeasurementDurationMS, latency.MeasurementSuccess,
		ToNullString(latency.ErrorMessage), ToNullString(latency.GatewayEndpoint), latency.Protocol,
	)

	if err != nil {
		logger.Info("Failed to insert latency measurement: %v", err)
		return fmt.Errorf("database insert failed: %w", err)
	}

	return nil
}

// InsertBatch inserts multiple latency measurements efficiently
func (r *SiteGatewayLatencyRepository) InsertBatch(ctx context.Context, latencies []*SiteGatewayLatency) error {
	if len(latencies) == 0 {
		return nil
	}

	// Validate all entries first
	for i, latency := range latencies {
		if err := latency.Validate(); err != nil {
			return fmt.Errorf("validation failed for entry %d: %w", i, err)
		}
	}

	// Start transaction for batch insert
	tx, err := r.getDB().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO site_gateway_latency (
			timestamp, agent_id, gateway_id, hostname,
			latency_ms, min_latency_ms, max_latency_ms, avg_latency_ms, jitter_ms,
			packet_loss_percent, packets_sent, packets_received,
			measurement_type, measurement_duration_ms, measurement_success, error_message,
			gateway_endpoint, protocol
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, latency := range latencies {
		// Calculate packet loss if not set
		if latency.PacketsSent > 0 && latency.PacketLossPercent == 0 {
			latency.CalculatePacketLoss()
		}

		// Set timestamp if not provided
		if latency.Timestamp.IsZero() {
			latency.Timestamp = time.Now()
		}

		_, err := stmt.ExecContext(ctx,
			latency.Timestamp, latency.AgentID, latency.GatewayID, latency.Hostname,
			latency.LatencyMS, toNullFloat64(latency.MinLatencyMS), toNullFloat64(latency.MaxLatencyMS),
			toNullFloat64(latency.AvgLatencyMS), latency.JitterMS,
			latency.PacketLossPercent, latency.PacketsSent, latency.PacketsReceived,
			latency.MeasurementType, latency.MeasurementDurationMS, latency.MeasurementSuccess,
			ToNullString(latency.ErrorMessage), ToNullString(latency.GatewayEndpoint), latency.Protocol,
		)
		if err != nil {
			logger.Info("Failed to insert latency in batch: %v", err)
			return fmt.Errorf("batch insert failed: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info("Successfully inserted %d latency measurements", len(latencies))
	return nil
}

// GetLatestByAgentAndServer retrieves the most recent latency measurement for an agent-server pair
func (r *SiteGatewayLatencyRepository) GetLatestByAgentAndServer(ctx context.Context, agentID, gatewayID string) (*SiteGatewayLatency, error) {
	query := `
		SELECT
			timestamp, agent_id, gateway_id, hostname,
			latency_ms, COALESCE(min_latency_ms, 0), COALESCE(max_latency_ms, 0),
			COALESCE(avg_latency_ms, 0), jitter_ms,
			packet_loss_percent, packets_sent, packets_received,
			measurement_type, measurement_duration_ms, measurement_success,
			COALESCE(error_message, ''), COALESCE(gateway_endpoint, ''), protocol
		FROM site_gateway_latency
		WHERE agent_id = $1 AND gateway_id = $2
		ORDER BY timestamp DESC
		LIMIT 1`

	var latency SiteGatewayLatency
	err := r.getDB().QueryRowContext(ctx, query, agentID, gatewayID).Scan(
		&latency.Timestamp, &latency.AgentID, &latency.GatewayID, &latency.Hostname,
		&latency.LatencyMS, &latency.MinLatencyMS, &latency.MaxLatencyMS,
		&latency.AvgLatencyMS, &latency.JitterMS,
		&latency.PacketLossPercent, &latency.PacketsSent, &latency.PacketsReceived,
		&latency.MeasurementType, &latency.MeasurementDurationMS, &latency.MeasurementSuccess,
		&latency.ErrorMessage, &latency.GatewayEndpoint, &latency.Protocol,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return &latency, nil
}

// GetLatestByAgent retrieves latest latency measurements for all servers for a given agent
func (r *SiteGatewayLatencyRepository) GetLatestByAgent(ctx context.Context, agentID string) ([]*SiteGatewayLatencySummary, error) {
	query := `
		SELECT DISTINCT ON (gateway_id)
			gateway_id,
			hostname,
			timestamp as last_update,
			latency_ms,
			COALESCE(avg_latency_ms, latency_ms) as avg_latency_ms,
			jitter_ms,
			packet_loss_percent,
			1 as measurement_count
		FROM site_gateway_latency
		WHERE agent_id = $1
			AND timestamp >= NOW() - INTERVAL '5 minutes'
			AND measurement_success = true
		ORDER BY gateway_id, timestamp DESC`

	rows, err := r.getDB().QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var summaries []*SiteGatewayLatencySummary
	for rows.Next() {
		var summary SiteGatewayLatencySummary
		err := rows.Scan(
			&summary.GatewayID, &summary.Hostname, &summary.LastUpdate,
			&summary.LatencyMS, &summary.AvgLatencyMS, &summary.JitterMS,
			&summary.PacketLossPercent, &summary.MeasurementCount,
		)
		if err != nil {
			logger.Info("Failed to scan latency summary: %v", err)
			continue
		}

		// Set quality based on metrics
		latency := SiteGatewayLatency{
			LatencyMS:          summary.LatencyMS,
			PacketLossPercent:  summary.PacketLossPercent,
			MeasurementSuccess: true,
		}
		summary.Quality = latency.GetQuality()

		summaries = append(summaries, &summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return summaries, nil
}

// GetLatencyHistory retrieves historical latency data for visualization
func (r *SiteGatewayLatencyRepository) GetLatencyHistory(ctx context.Context, agentID, gatewayID string, startTime, endTime time.Time) (*SiteGatewayLatencyHistory, error) {
	query := `
		SELECT
			timestamp,
			latency_ms,
			packet_loss_percent
		FROM site_gateway_latency
		WHERE agent_id = $1
			AND gateway_id = $2
			AND timestamp >= $3
			AND timestamp <= $4
			AND measurement_success = true
		ORDER BY timestamp ASC`

	rows, err := r.getDB().QueryContext(ctx, query, agentID, gatewayID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	history := &SiteGatewayLatencyHistory{
		AgentID:    agentID,
		GatewayID:  gatewayID,
		StartTime:  startTime,
		EndTime:    endTime,
		MinLatency: 999999,
		MaxLatency: 0,
	}

	var totalLatency float64
	var count int

	for rows.Next() {
		var point LatencyHistoryPoint
		err := rows.Scan(&point.Timestamp, &point.LatencyMS, &point.PacketLossPercent)
		if err != nil {
			logger.Info("Failed to scan latency history point: %v", err)
			continue
		}

		history.DataPoints = append(history.DataPoints, point)
		totalLatency += point.LatencyMS
		count++

		if point.LatencyMS < history.MinLatency {
			history.MinLatency = point.LatencyMS
		}
		if point.LatencyMS > history.MaxLatency {
			history.MaxLatency = point.LatencyMS
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	if count > 0 {
		history.AvgLatency = totalLatency / float64(count)
	}

	// Get hostname from first result
	if len(history.DataPoints) > 0 {
		var hostname string
		err = r.getDB().QueryRowContext(ctx, `
			SELECT hostname FROM site_gateway_latency
			WHERE agent_id = $1 AND gateway_id = $2
			LIMIT 1`, agentID, gatewayID).Scan(&hostname)
		if err == nil {
			history.Hostname = hostname
		}
	}

	return history, nil
}

// GetServerHealthRanking retrieves ranked list of servers by health score for an agent
func (r *SiteGatewayLatencyRepository) GetServerHealthRanking(ctx context.Context, agentID string) ([]*ServerHealthScore, error) {
	query := `
		SELECT
			agent_id,
			gateway_id,
			hostname,
			latency_ms,
			packet_loss_percent,
			cpu_usage_percent,
			memory_usage_percent,
			vpn_active_connections,
			vpn_total_peers,
			health_score
		FROM v_site_health_ranking
		WHERE agent_id = $1
		ORDER BY health_score ASC
		LIMIT 50`

	rows, err := r.getDB().QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var rankings []*ServerHealthScore
	rank := 1
	for rows.Next() {
		var score ServerHealthScore
		// Ten destinations for the ten selected columns. This scan used to list
		// twelve, adding DiskUsagePercent and DiskTotalGB, which v_site_health_ranking
		// does not provide -- so every row failed and was dropped by the continue
		// below, and the endpoint returned an empty ranking with nothing but an Info
		// line to show for it. Disk figures stay at their zero value, which is what
		// "the view does not report this" means; adding them needs the view to expose
		// them first.
		err := rows.Scan(
			&score.AgentID, &score.GatewayID, &score.Hostname,
			&score.LatencyMS, &score.PacketLossPercent,
			&score.CPUUsagePercent, &score.MemoryUsagePercent,
			&score.VPNActiveConns, &score.VPNTotalPeers,
			&score.HealthScore,
		)
		if err != nil {
			// Warning, not Info: a scan failure here means the query and this scan
			// have drifted apart, which silently empties the response.
			logger.Warning("Failed to scan server health score (query and scan out of "+
				"step?): %v", err)
			continue
		}

		score.Rank = rank
		score.Timestamp = time.Now()
		score.Status = score.GetStatus()

		rankings = append(rankings, &score)
		rank++
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return rankings, nil
}

// GetAllAgentsHealthRanking retrieves health ranking for ALL agents (not filtered by agent_id)
// This shows a comparison of all VPN agents in the system
// OPTIMIZED: Added time constraints to all CTEs to limit table scans
func (r *SiteGatewayLatencyRepository) GetAllAgentsHealthRanking(ctx context.Context, timeRange string) ([]*ServerHealthScore, error) {
	// Adaptive source tables: short ranges use raw/5-minute data, longer ranges
	// use the pre-aggregated hourly/daily rollups (which retain long history and
	// are far cheaper than averaging raw rows). Mirrors the latency-history
	// adaptive selection. Latency/CPU/memory/packet-loss are averaged over the
	// window; VPN counts use the most recent per-interface sample in the window.
	var window, latTable, latAvg, lossAvg, latTime, latSuccess, sysTable, wgTable string
	switch timeRange {
	case "6h":
		window, latTable, latAvg, lossAvg, latTime, latSuccess, sysTable, wgTable = "6 hours", "site_gateway_latency_5min", "latency_ms_avg", "packet_loss_percent_avg", "time", "", "system_metrics_5min", "wireguard_metrics_5min"
	case "1d":
		window, latTable, latAvg, lossAvg, latTime, latSuccess, sysTable, wgTable = "1 day", "site_gateway_latency_5min", "latency_ms_avg", "packet_loss_percent_avg", "time", "", "system_metrics_5min", "wireguard_metrics_5min"
	case "1w":
		window, latTable, latAvg, lossAvg, latTime, latSuccess, sysTable, wgTable = "7 days", "site_gateway_latency_hourly", "latency_ms_avg", "packet_loss_percent_avg", "time", "", "system_metrics_hourly", "wireguard_metrics_hourly"
	case "1m":
		window, latTable, latAvg, lossAvg, latTime, latSuccess, sysTable, wgTable = "30 days", "site_gateway_latency_daily", "latency_ms_avg", "packet_loss_percent_avg", "time", "", "system_metrics_daily", "wireguard_metrics_daily"
	case "1y":
		window, latTable, latAvg, lossAvg, latTime, latSuccess, sysTable, wgTable = "365 days", "site_gateway_latency_daily", "latency_ms_avg", "packet_loss_percent_avg", "time", "", "system_metrics_daily", "wireguard_metrics_daily"
	default: // "1h" and anything unknown -> raw, last hour
		window, latTable, latAvg, lossAvg, latTime, latSuccess, sysTable, wgTable = "1 hour", "site_gateway_latency", "latency_ms", "packet_loss_percent", "timestamp", "measurement_success = true AND ", "system_metrics_timeseries", "wireguard_metrics_timeseries"
	}

	// #nosec G201 -- table/column identifiers come from the fixed whitelist above
	// (never user input); the time window is a bound query parameter ($1).
	query := fmt.Sprintf(`
		WITH latest_latency AS (
			SELECT
				agent_id,
				(array_agg(gateway_id ORDER BY %[1]s DESC))[1] as gateway_id,
				AVG(%[2]s) as latency_ms,
				AVG(%[3]s) as packet_loss_percent
			FROM %[4]s
			WHERE %[5]s%[1]s >= NOW() - $1::interval
			GROUP BY agent_id
		),
		latest_system AS (
			SELECT
				agent_id,
				AVG(cpu_usage_percent) as cpu_usage_percent,
				AVG(memory_used_percent) as memory_usage_percent,
				AVG(COALESCE(system_root_disk_usage_gb, 0)) as disk_usage_gb,
				AVG(COALESCE(system_root_disk_total_gb, 0)) as disk_total_gb
			FROM %[6]s
			WHERE time >= NOW() - $1::interval
			GROUP BY agent_id
		),
		latest_vpn AS (
			SELECT
				agent_id,
				SUM(connected_peers) as connected_peers,
				SUM(total_peers) as total_peers
			FROM (
				SELECT DISTINCT ON (agent_id, interface_name)
					agent_id, interface_name, connected_peers, total_peers
				FROM %[7]s
				WHERE time >= NOW() - $1::interval
				ORDER BY agent_id, interface_name, time DESC, total_peers DESC NULLS LAST, connected_peers DESC NULLS LAST
			) latest_per_interface
			GROUP BY agent_id
		)
		SELECT
			l.agent_id,
			l.gateway_id,
			COALESCE(ac.agent_hostname, l.agent_id) as hostname,
			l.latency_ms,
			l.packet_loss_percent,
			COALESCE(s.cpu_usage_percent, 0) as cpu_usage_percent,
			COALESCE(s.memory_usage_percent, 0) as memory_usage_percent,
			CASE WHEN COALESCE(s.disk_total_gb, 0) > 0
				THEN (s.disk_usage_gb / s.disk_total_gb * 100)
				ELSE 0 END as disk_usage_percent,
			COALESCE(s.disk_total_gb, 0) as disk_total_gb,
			COALESCE(v.connected_peers, 0) as vpn_active_connections,
			COALESCE(v.total_peers, 0) as vpn_total_peers,
			(
				(l.latency_ms / 2.0) * 0.40 +
				COALESCE(s.cpu_usage_percent, 0) * 0.20 +
				COALESCE(s.memory_usage_percent, 0) * 0.20 +
				CASE WHEN COALESCE(v.total_peers, 0) > 0
					THEN (COALESCE(v.connected_peers, 0)::float / v.total_peers * 100) * 0.10
					ELSE 0 END +
				l.packet_loss_percent * 0.10
			) as health_score
		FROM latest_latency l
		LEFT JOIN agent_configurations ac ON ac.agent_id = l.agent_id
		LEFT JOIN latest_system s ON s.agent_id = l.agent_id
		LEFT JOIN latest_vpn v ON v.agent_id = l.agent_id
		ORDER BY health_score ASC
		LIMIT 100`, latTime, latAvg, lossAvg, latTable, latSuccess, sysTable, wgTable)

	rows, err := r.getDB().QueryContext(ctx, query, window)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var rankings []*ServerHealthScore
	rank := 1
	for rows.Next() {
		var score ServerHealthScore
		err := rows.Scan(
			&score.AgentID, &score.GatewayID, &score.Hostname,
			&score.LatencyMS, &score.PacketLossPercent,
			&score.CPUUsagePercent, &score.MemoryUsagePercent,
			&score.DiskUsagePercent, &score.DiskTotalGB,
			&score.VPNActiveConns, &score.VPNTotalPeers,
			&score.HealthScore,
		)
		if err != nil {
			logger.Info("Failed to scan server health score: %v", err)
			continue
		}

		score.Timestamp = time.Now()
		score.Status = score.GetStatus()
		score.Rank = rank
		rank++

		rankings = append(rankings, &score)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return rankings, nil
}

// toNullFloat64 converts float64 to sql.NullFloat64 (NULL if zero)
func toNullFloat64(f float64) sql.NullFloat64 {
	if f == 0 {
		return sql.NullFloat64{Valid: false}
	}
	return sql.NullFloat64{Float64: f, Valid: true}
}
