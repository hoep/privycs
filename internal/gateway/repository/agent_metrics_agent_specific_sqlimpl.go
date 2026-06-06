package repository

import (
	"context"
	"database/sql"
)

// AgentMetricsAgentSpecificSQL is the production *sql.DB-backed
// AgentMetricsAgentSpecificRepository.
type AgentMetricsAgentSpecificSQL struct {
	db *sql.DB
}

// NewAgentMetricsAgentSpecificSQL returns an AgentMetricsAgentSpecificSQL bound
// to the given *sql.DB.
func NewAgentMetricsAgentSpecificSQL(db *sql.DB) *AgentMetricsAgentSpecificSQL {
	return &AgentMetricsAgentSpecificSQL{db: db}
}

// GetSystemMetricsTimeseriesRows -- handleAgentSystemMetrics. SQL preserved
// verbatim.
func (r *AgentMetricsAgentSpecificSQL) GetSystemMetricsTimeseriesRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			time,
			cpu_usage_percent,
			memory_used_percent,
			network_total_rx_bytes,
			network_total_tx_bytes,
			vpn_active_connections,
			system_uptime_seconds,
			system_load_avg_1m,
			system_load_avg_5m,
			system_load_avg_15m,
			system_processes,
			COALESCE(system_os_name, ''),
			COALESCE(system_os_version, ''),
			COALESCE(system_kernel_version, ''),
			COALESCE(system_architecture, ''),
			COALESCE(system_cpu_model, ''),
			COALESCE(system_cpu_cores_physical, 0),
			COALESCE(system_cpu_threads_logical, 0),
			COALESCE(system_primary_interface, ''),
			COALESCE(system_root_disk_usage_gb, 0),
			COALESCE(system_root_disk_total_gb, 0),
			COALESCE(system_disk_usage_percent, 0)
		FROM system_metrics_timeseries
		WHERE agent_id = $1
		AND time >= NOW() - INTERVAL '10 minutes'
		ORDER BY time DESC
		LIMIT $2
	`, agentID, limit)
}

// GetNetworkMetricsDeltaRows -- handleAgentNetworkMetrics. SQL preserved
// verbatim.
func (r *AgentMetricsAgentSpecificSQL) GetNetworkMetricsDeltaRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH time_aggregated AS (
			SELECT
				time,
				SUM(rx_bytes) as total_rx_bytes,
				SUM(tx_bytes) as total_tx_bytes,
				SUM(rx_packets) as total_rx_packets,
				SUM(tx_packets) as total_tx_packets
			FROM network_metrics_timeseries
			WHERE agent_id = $1
			GROUP BY time
			ORDER BY time DESC
			LIMIT $2
		),
		with_deltas AS (
			SELECT
				time,
				total_rx_bytes,
				total_tx_bytes,
				total_rx_packets,
				total_tx_packets,
				LAG(total_rx_bytes) OVER (ORDER BY time) as prev_rx_bytes,
				LAG(total_tx_bytes) OVER (ORDER BY time) as prev_tx_bytes,
				LAG(time) OVER (ORDER BY time) as prev_time
			FROM time_aggregated
		)
		SELECT
			time,
			total_rx_bytes,
			total_tx_bytes,
			total_rx_packets,
			total_tx_packets,
			CASE
				WHEN prev_rx_bytes IS NOT NULL AND prev_time IS NOT NULL
				THEN (total_rx_bytes - prev_rx_bytes) / GREATEST(EXTRACT(EPOCH FROM (time - prev_time)), 1)
				ELSE 0
			END as rx_bytes_per_sec,
			CASE
				WHEN prev_tx_bytes IS NOT NULL AND prev_time IS NOT NULL
				THEN (total_tx_bytes - prev_tx_bytes) / GREATEST(EXTRACT(EPOCH FROM (time - prev_time)), 1)
				ELSE 0
			END as tx_bytes_per_sec
		FROM with_deltas
		WHERE prev_time IS NOT NULL
		  AND (total_rx_bytes - prev_rx_bytes) >= 0
		  AND (total_tx_bytes - prev_tx_bytes) >= 0
		ORDER BY time ASC
	`, agentID, limit)
}

// GetClientBreakdownRow -- handleAgentClientBreakdown. SQL preserved verbatim.
func (r *AgentMetricsAgentSpecificSQL) GetClientBreakdownRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE((
				SELECT COUNT(*) FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wp.is_connected = true AND wi.agent_id = $1
			), 0) as wireguard_clients,
			COALESCE((
				SELECT COUNT(*) FROM openvpn_clients oc
				JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
				WHERE oc.is_connected = true AND oi.agent_id = $1
			), 0) + COALESCE((
				SELECT COUNT(*) FROM openvpn_overlay_exits ooe
				JOIN openvpn_overlay_providers oop ON ooe.provider_id = oop.id
				WHERE ooe.network_namespace IS NOT NULL AND ooe.network_namespace != ''
				  AND oop.agent_id = $1
			), 0) as openvpn_clients,
			COALESCE((
				SELECT COUNT(*) FROM ipsec_connections ic
				JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
				WHERE ic.is_connected = true AND ii.agent_id = $1
			), 0) + COALESCE((
				SELECT COUNT(*) FROM ipsec_overlay_exits ioe
				JOIN ipsec_overlay_providers iop ON ioe.provider_id = iop.id
				WHERE ioe.network_namespace IS NOT NULL AND ioe.network_namespace != ''
				  AND iop.agent_id = $1
			), 0) as ipsec_clients
	`, agentID)
}

// GetWGClientHistoryRows -- handleAgentClientHistory WireGuard buckets. SQL
// preserved verbatim.
func (r *AgentMetricsAgentSpecificSQL) GetWGClientHistoryRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH time_buckets AS (
			-- Always generate a full timeline so agents with no timeseries data still show bars
			SELECT generate_series(
				date_trunc('hour', NOW() - INTERVAL '1 hour') + INTERVAL '2 minutes' * floor(EXTRACT(minute FROM NOW() - INTERVAL '1 hour') / 2),
				NOW(),
				INTERVAL '2 minutes'
			) as bucket
		),
		wg_buckets AS (
			SELECT
				date_trunc('hour', wm.time) + INTERVAL '2 minutes' * floor(EXTRACT(minute FROM wm.time) / 2) as bucket,
				wm.interface_name,
				MAX(wm.connected_peers) as max_peers
			FROM wireguard_metrics_timeseries wm
			JOIN wireguard_interfaces wi ON wm.interface_name = wi.interface_name
			WHERE wm.time >= NOW() - INTERVAL '1 hour'
			  AND wi.agent_id = $1
			  AND wm.peer_public_key IS NULL
			  AND wm.connected_peers >= 0
			GROUP BY bucket, wm.interface_name
		),
		wg_bucket_totals AS (
			SELECT bucket, COALESCE(SUM(max_peers), 0)::int as ts_clients
			FROM wg_buckets
			GROUP BY bucket
		),
		-- Peers on interfaces without timeseries data (non-overlay fallback)
		wg_non_ts_peers AS (
			SELECT COALESCE(COUNT(*), 0)::int as extra_peers
			FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wp.is_connected = true
			  AND wi.agent_id = $1
			  AND wi.interface_role NOT IN ('overlay_providers')
			  AND NOT EXISTS (
				SELECT 1 FROM wireguard_metrics_timeseries wm
				WHERE wm.interface_name = wi.interface_name
				  AND wm.peer_public_key IS NULL
				  AND wm.time >= NOW() - INTERVAL '1 hour'
			  )
		),
		-- Overlay exit counts from namespace timeseries (historical per bucket)
		wg_exit_buckets AS (
			SELECT
				date_trunc('hour', wm.time) + INTERVAL '2 minutes' * floor(EXTRACT(minute FROM wm.time) / 2) as bucket,
				COUNT(DISTINCT wm.interface_name) as exit_count
			FROM wireguard_metrics_timeseries wm
			WHERE wm.time >= NOW() - INTERVAL '1 hour'
			  AND wm.agent_id = $1
			  AND wm.interface_name LIKE '%@ns-%'
			  AND wm.peer_public_key IS NULL
			  AND wm.connected_peers > 0
			GROUP BY bucket
		)
		SELECT tb.bucket, (COALESCE(wbt.ts_clients, 0) + COALESCE((SELECT extra_peers FROM wg_non_ts_peers), 0) + COALESCE(web.exit_count, 0))::int as wg_clients
		FROM time_buckets tb
		LEFT JOIN wg_bucket_totals wbt ON wbt.bucket = tb.bucket
		LEFT JOIN wg_exit_buckets web ON web.bucket = tb.bucket
		ORDER BY tb.bucket ASC
		LIMIT 30
	`, agentID)
}

// GetOpenVPNCurrentClientCountRow -- handleAgentClientHistory OpenVPN snapshot.
// SQL preserved verbatim.
func (r *AgentMetricsAgentSpecificSQL) GetOpenVPNCurrentClientCountRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT (
		SELECT COUNT(*) FROM openvpn_clients oc
		JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
		WHERE oc.is_connected = true AND oi.agent_id = $1
	) + (
		SELECT COUNT(*) FROM openvpn_overlay_exits ooe
		JOIN openvpn_overlay_providers oop ON ooe.provider_id = oop.id
		WHERE ooe.network_namespace IS NOT NULL AND ooe.network_namespace != ''
		  AND oop.agent_id = $1
	)`, agentID)
}

// GetIPSecCurrentClientCountRow -- handleAgentClientHistory IPSec snapshot. SQL
// preserved verbatim.
func (r *AgentMetricsAgentSpecificSQL) GetIPSecCurrentClientCountRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT (
		SELECT COUNT(*) FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.is_connected = true AND ii.agent_id = $1
	) + (
		SELECT COUNT(*) FROM ipsec_overlay_exits ioe
		JOIN ipsec_overlay_providers iop ON ioe.provider_id = iop.id
		WHERE ioe.network_namespace IS NOT NULL AND ioe.network_namespace != ''
		  AND iop.agent_id = $1
	)`, agentID)
}

// GetWGCurrentClientCountRow -- handleAgentClientHistory no-timeseries fallback.
// SQL preserved verbatim.
func (r *AgentMetricsAgentSpecificSQL) GetWGCurrentClientCountRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.is_connected = true AND wi.agent_id = $1`, agentID)
}
