package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// MetricsSQL is the production *sql.DB-backed MetricsRepository.
type MetricsSQL struct {
	db *sql.DB
}

// NewMetricsSQL returns a MetricsSQL bound to the given *sql.DB.
func NewMetricsSQL(db *sql.DB) *MetricsSQL {
	return &MetricsSQL{db: db}
}

// RunDailyMetricsAggregation migrated from three sites:
//   - cmd/gateway/aggregation_worker.go::runHourlyDailyAggregations
//     (periodic worker tick)
//   - cmd/gateway/maintenance_handlers.go (manual backfill, daily branch)
//   - cmd/gateway/maintenance_handlers.go (manual backfill, full-chain branch)
//
// SQL preserved verbatim.
func (r *MetricsSQL) RunDailyMetricsAggregation(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "SELECT aggregate_all_metrics_to_daily()")
	return err
}

// GetAggregationConfigRow migrated from
// cmd/gateway/maintenance_handlers.go's HandleGetWorkerStatus. SQL
// preserved verbatim including the ORDER BY created_at DESC LIMIT 1
// that selects the newest config row.
func (r *MetricsSQL) GetAggregationConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT enabled, timeseries_1min_interval_minutes,
		       one_min_5min_interval_minutes, five_min_hourly_interval_minutes
		FROM data_retention_aggregation_config
		ORDER BY created_at DESC LIMIT 1
	`)
}

// CountDailyMetricsLast7Days migrated from
// cmd/gateway/maintenance_handlers.go's HandleBackfillAggregations
// daily branch. SQL preserved verbatim including the
// NOW() - INTERVAL '7 days' window.
func (r *MetricsSQL) CountDailyMetricsLast7Days(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM network_metrics_daily WHERE time >= NOW() - INTERVAL '7 days'").Scan(&n)
	return n, err
}

// RunAggregationFunctionRow migrated from four byte-identical sites
// in cmd/gateway/maintenance_handlers.go's HandleBackfillAggregations
// (daily protocol rollups, 5min->hourly, 1min->5min,
// timeseries->1min branches). SQL shape preserved verbatim:
// SELECT * FROM <funcName>() returning (rows, window_start,
// window_end, exec_time_ms).
func (r *MetricsSQL) RunAggregationFunctionRow(ctx context.Context, funcName string) *sql.Row {
	// #nosec G201 -- funcName is supplied only from the handler's
	// hard-coded aggregation-function name slices, never from user
	// input. The trust boundary is documented on the interface.
	return r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT * FROM %s()", funcName))
}

// RunAggregateAllToOneMin migrated from
// cmd/gateway/maintenance_handlers.go's full-chain backfill (step 1).
// SQL preserved verbatim as a literal -- not a parameterized funcName
// variant -- so the static SQL stays static.
func (r *MetricsSQL) RunAggregateAllToOneMin(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "SELECT aggregate_all_to_1min()")
	return err
}

// RunAggregateAllOneMinToFiveMin migrated from
// cmd/gateway/maintenance_handlers.go's full-chain backfill (step 2).
func (r *MetricsSQL) RunAggregateAllOneMinToFiveMin(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "SELECT aggregate_all_1min_to_5min()")
	return err
}

// RunAggregateAllFiveMinToHourly migrated from
// cmd/gateway/maintenance_handlers.go's full-chain backfill (step 3).
func (r *MetricsSQL) RunAggregateAllFiveMinToHourly(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "SELECT aggregate_all_5min_to_hourly()")
	return err
}

// RunGapBackfillFunctionRow migrated from
// cmd/gateway/maintenance_handlers.go's HandleBackfillGap. SQL shape
// preserved verbatim: SELECT * FROM <funcName>($1, $2) returning
// (rows, exec_time_ms). funcName is interpolated; see the interface
// doc-comment + the caller for the trust boundary.
func (r *MetricsSQL) RunGapBackfillFunctionRow(ctx context.Context, funcName string, startTime, endTime time.Time) *sql.Row {
	// #nosec G201 -- funcName is interpolated, but the sole caller
	// (HandleBackfillGap) validates req.TableName against the fixed
	// validGapBackfillTables allowlist before building
	// "backfill_gap_" + req.TableName, so the value reaching this
	// method is always a known schema function name.
	return r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT * FROM %s($1, $2)", funcName),
		startTime, endTime)
}

// --- Dashboard reader queries (migrated from
// cmd/gateway/database_metrics_reader.go, Phase 2.37). All SQL preserved
// verbatim; the scan structs (AgentSummary, VPNAggregatedMetrics,
// AgentStatusInfo) live in package main, so these are Pattern-D
// row-handoff. ---

// GetLatestSystemMetricsRows -- GetLatestMetrics.
//
// Every column name in the migrated projection was wrong: system_metrics_timeseries
// is keyed (time, agent_id) and carries none of timestamp/server_id/cpu_usage/...,
// so the query failed with ERROR: column "timestamp" does not exist on every
// call and the reader behind GET /api/metrics never returned a single row.
//
// The TABLE, however, is the right one and is only renamed away from at great
// cost: the sole caller (APIHandlers.HandleMetrics) filters by the ?agent_id=
// query parameter, and system_metrics_timeseries.agent_id is the only column
// in either metrics table that actually holds agent IDs
// ("agent-privycs-dev", ...). server_metrics_timeseries.server_id holds a host
// name ("privycs-dev") and its agent_id is the constant "gateway-agent", so
// filtering that table by an agent ID would return zero rows for every agent
// while still succeeding -- a silent empty response instead of a loud failure.
// Its memory_total_mb would also have fed megabytes into the memory_total key
// that the frontend reads as bytes.
//
// So only the column names change, aliased back to the names GetLatestMetrics
// scans and emits as JSON keys. system_root_disk_total_gb is numeric (31.33)
// and the scan target is an int64, hence the explicit ROUND()::bigint -- an
// unrounded numeric cannot be scanned into an integer and the row would be
// dropped.
func (r *MetricsSQL) GetLatestSystemMetricsRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT time                                    AS timestamp,
		       agent_id                                AS server_id,
		       cpu_usage_percent                       AS cpu_usage,
		       memory_used_percent                     AS memory_usage,
		       memory_total_bytes                      AS memory_total,
		       system_disk_usage_percent               AS disk_usage,
		       ROUND(system_root_disk_total_gb)::bigint AS disk_total,
		       system_load_avg_1m                      AS load_average,
		       system_processes                        AS process_count,
		       system_uptime_seconds                   AS uptime_seconds
		FROM system_metrics_timeseries
		WHERE ($1 = '' OR agent_id = $1)
		ORDER BY time DESC
		LIMIT $2
	`, agentID, limit)
}

// GetWGAgentSummaryRow -- GetAgentSummary wgQuery (active-agent + latest
// interface metrics CTE chain). Returns total_agents, wireguard_endpoints,
// connected_clients, total_peers.
func (r *MetricsSQL) GetWGAgentSummaryRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		WITH active_agents AS (
			SELECT DISTINCT agent_id
			FROM wireguard_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '5 minutes'
		),
		configured_wg_interfaces AS (
			SELECT COUNT(*) as total_wg_interfaces
			FROM wireguard_interfaces
		),
		latest_interface_metrics AS (
			SELECT DISTINCT ON (agent_id, interface_name)
				agent_id,
				interface_name,
				connected_peers,
				total_peers
			FROM wireguard_metrics_timeseries w
			WHERE w.agent_id IN (SELECT agent_id FROM active_agents)
			  AND w.time >= NOW() - INTERVAL '5 minutes'
			  AND w.peer_public_key IS NULL
			  AND w.interface_name NOT LIKE '%@ns-%'
			ORDER BY agent_id, interface_name, time DESC
		),
		wireguard_stats AS (
			SELECT
				agent_id,
				COUNT(DISTINCT interface_name) as wg_interfaces,
				COALESCE(SUM(connected_peers), 0) as wg_connected_clients,
				COALESCE(SUM(total_peers), 0) as wg_total_peers
			FROM latest_interface_metrics
			GROUP BY agent_id
		)
		SELECT
			COALESCE(COUNT(DISTINCT aa.agent_id), 0) as total_agents,
			(SELECT COALESCE(total_wg_interfaces, 0) FROM configured_wg_interfaces) as wireguard_endpoints,
			COALESCE(SUM(ws.wg_connected_clients), 0) as connected_clients,
			COALESCE(SUM(ws.wg_total_peers), 0) as total_peers
		FROM active_agents aa
		LEFT JOIN wireguard_stats ws ON aa.agent_id = ws.agent_id
	`)
}

// GetInterfaceCountsRow counts the OpenVPN and IPSec interfaces and how many
// interfaces of all three protocols are running. The virtual OpenVPN provider
// interface only groups exits: it never runs.
func (r *MetricsSQL) GetInterfaceCountsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FILTER (WHERE protocol = 'openvpn'), COUNT(*) FILTER (WHERE protocol = 'ipsec'),
			COUNT(*) FILTER (WHERE status IN ('active', 'degraded'))
		FROM (
			SELECT 'wireguard' AS protocol, status FROM wireguard_interfaces
			UNION ALL
			SELECT 'openvpn', status FROM openvpn_interfaces WHERE interface_role <> 'overlay_providers'
			UNION ALL
			SELECT 'ipsec', status FROM ipsec_interfaces
		) i`)
}

// GetVPNProviderPeerStatsRow -- GetAgentSummary vpnProviderQuery.
func (r *MetricsSQL) GetVPNProviderPeerStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN is_connected = true THEN 1 ELSE 0 END), 0) as connected,
			COALESCE(SUM(CASE WHEN health_status = 'healthy' THEN 1 ELSE 0 END), 0) as healthy
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
	`)
}

// GetUserPeerStatsRow -- GetAgentSummary userPeersQuery.
func (r *MetricsSQL) GetUserPeerStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN is_connected = true THEN 1 ELSE 0 END), 0) as connected
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role != 'overlay_providers'
	`)
}

// GetOpenVPNClientStatsRow -- GetAgentSummary openvpnClientsQuery.
func (r *MetricsSQL) GetOpenVPNClientStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN c.is_connected = true THEN 1 ELSE 0 END), 0) as connected
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.interface_role NOT IN ('overlay_providers', 'overlay')
	`)
}

// GetOpenVPNExitStatsRow -- GetAgentSummary openvpnExitsQuery.
func (r *MetricsSQL) GetOpenVPNExitStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			-- "connected" = tunnel up AND healthy; an offline exit still has a
			-- namespace, so network_namespace alone would over-count it.
			COALESCE(SUM(CASE WHEN health_status = 'healthy' THEN 1 ELSE 0 END), 0) as connected,
			COALESCE(SUM(CASE WHEN health_status = 'healthy' THEN 1 ELSE 0 END), 0) as healthy
		FROM openvpn_overlay_exits
	`)
}

// GetIPSecConnectionStatsRow -- GetAgentSummary ipsecConnectionsQuery.
func (r *MetricsSQL) GetIPSecConnectionStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN c.is_connected = true THEN 1 ELSE 0 END), 0) as connected
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE i.interface_role NOT IN ('overlay_providers', 'overlay')
	`)
}

// clientRates returns the counters and current rate per interface of a table
// with one sample per client and minute. The rollups cannot be used: their
// newest minute is always more than two minutes old.
func clientRates(table, client, rx, tx string) string {
	return `
			SELECT agent_id, interface_name, SUM(rx)::numeric AS rx_bytes, SUM(tx)::numeric AS tx_bytes,
				SUM(GREATEST(rx - prev_rx, 0) / seconds)::numeric AS rx_rate_bytes_per_sec,
				SUM(GREATEST(tx - prev_tx, 0) / seconds)::numeric AS tx_rate_bytes_per_sec,
				0::float AS latency_ms, 0::float AS packet_loss_percent
			FROM (
				SELECT DISTINCT ON (agent_id, interface_name, client) * FROM (
					SELECT time, agent_id, interface_name, ` + client + ` AS client, ` + rx + ` AS rx, ` + tx + ` AS tx,
						LAG(` + rx + `) OVER w AS prev_rx, LAG(` + tx + `) OVER w AS prev_tx,
						NULLIF(EXTRACT(EPOCH FROM time - LAG(time) OVER w), 0) AS seconds
					FROM ` + table + ` WHERE time >= NOW() - INTERVAL '5 minutes'
					WINDOW w AS (PARTITION BY agent_id, interface_name, ` + client + ` ORDER BY time)
				) samples
				ORDER BY agent_id, interface_name, client, time DESC
			) latest
			WHERE time >= NOW() - INTERVAL '2 minutes'
			GROUP BY agent_id, interface_name`
}

// GetVPNAggregatedMetricsRow returns the current rate, traffic, latency and
// packet loss of all VPN interfaces.
func (r *MetricsSQL) GetVPNAggregatedMetricsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		WITH wg_active_agents AS (
			SELECT DISTINCT agent_id
			FROM wireguard_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '2 minutes'
		),
		wg_interface_traffic_deltas AS (
			SELECT
				agent_id,
				interface_name,
				rx_bytes,
				tx_bytes,
				latency_ms,
				packet_loss_percent,
				time,
				LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time) as prev_rx_bytes,
				LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time) as prev_tx_bytes,
				LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time) as prev_time
			FROM wireguard_metrics_timeseries w
			WHERE w.agent_id IN (SELECT agent_id FROM wg_active_agents)
			  AND w.time >= NOW() - INTERVAL '5 minutes'
			  AND w.peer_public_key IS NULL
		),
		wg_calculated_rates AS (
			SELECT
				agent_id,
				interface_name,
				rx_bytes,
				tx_bytes,
				latency_ms,
				packet_loss_percent,
				time,
				CASE
					WHEN prev_rx_bytes IS NOT NULL AND prev_time IS NOT NULL
					AND EXTRACT(EPOCH FROM (time - prev_time)) > 0
					AND rx_bytes >= prev_rx_bytes
					THEN (rx_bytes - prev_rx_bytes) / EXTRACT(EPOCH FROM (time - prev_time))
					ELSE 0
				END as rx_rate_bytes_per_sec,
				CASE
					WHEN prev_tx_bytes IS NOT NULL AND prev_time IS NOT NULL
					AND EXTRACT(EPOCH FROM (time - prev_time)) > 0
					AND tx_bytes >= prev_tx_bytes
					THEN (tx_bytes - prev_tx_bytes) / EXTRACT(EPOCH FROM (time - prev_time))
					ELSE 0
				END as tx_rate_bytes_per_sec
			FROM wg_interface_traffic_deltas
		),
		wg_latest_metrics AS (
			SELECT DISTINCT ON (agent_id, interface_name)
				agent_id,
				interface_name,
				rx_bytes,
				tx_bytes,
				rx_rate_bytes_per_sec,
				tx_rate_bytes_per_sec,
				latency_ms,
				packet_loss_percent
			FROM wg_calculated_rates
			WHERE time >= NOW() - INTERVAL '2 minutes'
			ORDER BY agent_id, interface_name, time DESC
		),
		ovpn_latest_metrics AS (`+clientRates("openvpn_traffic_timeseries", "common_name", "bytes_received", "bytes_sent")+`
		),
		ipsec_latest_metrics AS (`+clientRates("ipsec_traffic_timeseries", "connection_name", "bytes_in", "bytes_out")+`
		),
		combined_metrics AS (
			SELECT * FROM wg_latest_metrics
			UNION ALL
			SELECT * FROM ovpn_latest_metrics
			UNION ALL
			SELECT * FROM ipsec_latest_metrics
		)
		SELECT
			COALESCE(SUM((rx_rate_bytes_per_sec + tx_rate_bytes_per_sec) * 8.0 / 1000000.0), 0) as total_bandwidth_mbps,
			COALESCE(SUM(rx_bytes + tx_bytes), 0) as total_traffic_bytes,
			COALESCE(AVG(NULLIF(latency_ms, 0)), 0) as avg_latency_ms,
			COALESCE(AVG(NULLIF(packet_loss_percent, 0)), 0) as avg_packet_loss
		FROM combined_metrics
	`)
}

// GetAgentStatusBreakdownRows -- GetAgentStatusBreakdown (per-agent
// interface/client counts + bandwidth across all protocols).
func (r *MetricsSQL) GetAgentStatusBreakdownRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH active_agents AS (
			SELECT
				agent_id,
				MAX(time) as last_seen
			FROM system_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '5 minutes'
			GROUP BY agent_id
		),
		agent_vpn_metrics AS (
			SELECT
				agent_id,
				SUM((rx_rate_bytes_per_sec + tx_rate_bytes_per_sec) * 8.0 / 1000000.0) as bandwidth_mbps,
				SUM(rx_bytes + tx_bytes) as total_traffic_bytes
			FROM (
				SELECT DISTINCT ON (agent_id, interface_name)
					agent_id,
					interface_name,
					rx_bytes,
					tx_bytes,
					CASE
						WHEN LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time) IS NOT NULL
						AND LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time) IS NOT NULL
						AND EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time))) > 0
						AND rx_bytes >= LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)
						THEN (rx_bytes - LAG(rx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)) /
							 EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time)))
						ELSE 0
					END as rx_rate_bytes_per_sec,
					CASE
						WHEN LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time) IS NOT NULL
						AND LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time) IS NOT NULL
						AND EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time))) > 0
						AND tx_bytes >= LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)
						THEN (tx_bytes - LAG(tx_bytes) OVER (PARTITION BY agent_id, interface_name ORDER BY time)) /
							 EXTRACT(EPOCH FROM (time - LAG(time) OVER (PARTITION BY agent_id, interface_name ORDER BY time)))
						ELSE 0
					END as tx_rate_bytes_per_sec
				FROM (
					SELECT
						agent_id,
						interface_name,
						time,
						rx_bytes,
						tx_bytes
					FROM wireguard_metrics_timeseries w
					WHERE w.agent_id IN (SELECT agent_id FROM active_agents)
					  AND w.time >= NOW() - INTERVAL '5 minutes'
					  AND w.peer_public_key IS NULL
					ORDER BY agent_id, interface_name, time
				) ordered_metrics
				WHERE time >= NOW() - INTERVAL '2 minutes'
				ORDER BY agent_id, interface_name, time DESC
			) latest_interface_metrics
			GROUP BY agent_id
		),
		agent_interface_counts AS (
			SELECT agent_id, COUNT(*) as total_interfaces FROM (
				SELECT agent_id FROM wireguard_interfaces
				WHERE agent_id IN (SELECT agent_id FROM active_agents)
				  AND interface_role NOT IN ('overlay_providers', 'overlay_clients', 'overlay')
				UNION ALL
				SELECT agent_id FROM openvpn_interfaces
				WHERE agent_id IN (SELECT agent_id FROM active_agents)
				UNION ALL
				SELECT agent_id FROM ipsec_interfaces
				WHERE agent_id IN (SELECT agent_id FROM active_agents)
			) all_ifaces
			GROUP BY agent_id
		),
		agent_client_counts AS (
			SELECT agent_id, SUM(cnt) as total_connected FROM (
				-- normal WG peers (clients/routing/server): live = is_connected
				SELECT wi.agent_id, COUNT(*) as cnt
				FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wp.is_connected = true
				  AND COALESCE(wi.interface_role, '') NOT IN ('overlay_providers', 'overlay')
				  AND wi.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY wi.agent_id
				UNION ALL
				-- WG overlay exits count when up AND healthy (health_status). NOT
				-- is_connected (the agent doesn't maintain it for overlay peers, so it
				-- stays false even while the exit handshakes) and NOT network_namespace
				-- alone (an offline exit still has a namespace -> would over-count).
				SELECT wi.agent_id, COUNT(*) as cnt
				FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wi.interface_role = 'overlay_providers'
				  AND wp.health_status = 'healthy'
				  AND wi.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY wi.agent_id
				UNION ALL
				SELECT oi.agent_id, COUNT(*) as cnt
				FROM openvpn_clients oc
				JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
				WHERE oc.is_connected = true
				  AND oi.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY oi.agent_id
				UNION ALL
				SELECT oop.agent_id, COUNT(*) as cnt
				FROM openvpn_overlay_exits ooe
				JOIN openvpn_overlay_providers oop ON ooe.provider_id = oop.id
				WHERE ooe.health_status = 'healthy'
				  AND oop.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY oop.agent_id
				UNION ALL
				SELECT ii.agent_id, COUNT(*) as cnt
				FROM ipsec_connections ic
				JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
				WHERE ic.is_connected = true
				  AND ii.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY ii.agent_id
			) sub
			GROUP BY agent_id
		)
		SELECT
			aa.agent_id,
			'online' as status,
			COALESCE(aic.total_interfaces, 0) as vpn_endpoints,
			COALESCE(acc.total_connected, 0) as connected_clients,
			COALESCE(avm.bandwidth_mbps, 0) as bandwidth_mbps,
			COALESCE(avm.total_traffic_bytes, 0) as total_traffic_bytes,
			aa.last_seen
		FROM active_agents aa
		LEFT JOIN agent_vpn_metrics avm ON aa.agent_id = avm.agent_id
		LEFT JOIN agent_interface_counts aic ON aa.agent_id = aic.agent_id
		LEFT JOIN agent_client_counts acc ON aa.agent_id = acc.agent_id
		ORDER BY aa.agent_id
	`)
}

// GetLastVPNMetricTimeRow -- GetLastVPNMetricTime.
func (r *MetricsSQL) GetLastVPNMetricTimeRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT MAX(time)
		FROM wireguard_metrics_timeseries
	`)
}
