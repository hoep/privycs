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

// SHARED COUNTING DEFINITION for the /sites "Connected Clients" panel
// -------------------------------------------------------------------
// All three protocol series (WireGuard, OpenVPN, IPSec) in this file count the
// SAME thing, so that the stacked bars are comparable to each other and to the
// page-level "Connected Clients" chart above them:
//
//	protocol count = connected end-user client sessions terminating on this
//	                 agent's own VPN interfaces
//	               + overlay EXIT tunnels provisioned on this agent
//	                 (an exit counts when it has a network namespace)
//
// This is the definition the global chart already uses -- see
// handleConnectedClientsHistory in cmd/gateway/agent_metrics_history.go,
// "WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits +
// IPSec connections" -- and both charts carry the same "Connected Clients"
// label on the same page (frontend/src/views/ServersView.vue).
//
// Two asymmetries used to make the three numbers incomparable:
//
//  1. OpenVPN and IPSec added their overlay exits explicitly (a namespace is
//     present => the exit is deployed), while the WireGuard leg had no
//     interface_role filter and so swept its overlay-provider peers in via
//     wp.is_connected. That is a DIFFERENT criterion: is_connected flaps for
//     commercial-provider exits (a missed handshake clears it), so WireGuard's
//     exit contribution oscillated while OpenVPN's stayed stable.
//  2. The exits were therefore counted, but never as an identifiable leg.
//
// The WireGuard leg below is now split explicitly into clients + exits, using
// the same namespace criterion as OpenVPN and IPSec. The OpenVPN and IPSec legs
// are unchanged.

// GetClientBreakdownRow -- handleAgentClientBreakdown. Counts clients + overlay
// exits per protocol, per the SHARED COUNTING DEFINITION above.
func (r *AgentMetricsAgentSpecificSQL) GetClientBreakdownRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE((
				SELECT COUNT(*) FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wp.is_connected = true AND wi.agent_id = $1
				  AND wi.interface_role IS DISTINCT FROM 'overlay_providers'
			), 0) + COALESCE((
				-- WireGuard overlay exits, counted on the SAME criterion as the
				-- OpenVPN/IPSec exit legs below (namespace present => deployed),
				-- not on the flapping wp.is_connected flag.
				SELECT COUNT(*) FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wi.agent_id = $1
				  AND wi.interface_role = 'overlay_providers'
				  AND wp.network_namespace IS NOT NULL AND wp.network_namespace != ''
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

// GetWGClientHistoryRows -- handleAgentClientHistory WireGuard buckets. Counts
// clients + overlay exits per bucket, per the SHARED COUNTING DEFINITION above.
func (r *AgentMetricsAgentSpecificSQL) GetWGClientHistoryRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH time_buckets AS (
			-- Always generate a full timeline so agents with no timeseries data still show bars
			SELECT generate_series(
				date_trunc('hour', NOW() - INTERVAL '1 hour') + INTERVAL '5 minutes' * floor(EXTRACT(minute FROM NOW() - INTERVAL '1 hour') / 5),
				NOW(),
				INTERVAL '5 minutes'
			) as bucket
		),
		-- CLIENTS leg: connected peers on this agent's own (non-overlay) interfaces.
		wg_buckets AS (
			SELECT
				date_trunc('hour', wm.time) + INTERVAL '5 minutes' * floor(EXTRACT(minute FROM wm.time) / 5) as bucket,
				wm.interface_name,
				MAX(wm.connected_peers) as max_peers
			FROM wireguard_metrics_timeseries wm
			-- The join MUST carry agent_id. A site-to-site interface name exists on
			-- BOTH ends of the tunnel (wg_DC1_DC2_ARM lives on agent-privycs-dev AND
			-- on agent-privycs-edge-arm; wg_DC1_US on dev AND us), so a name-only join
			-- silently attributes the REMOTE agent's metrics rows to this agent. The
			-- timeseries row carries its own agent_id -- match on it. Scoping wm by
			-- agent_id also lets the planner use idx_wireguard_metrics_time_agent
			-- instead of scanning every agent's rows for the window.
			JOIN wireguard_interfaces wi
			  ON wi.interface_name = wm.interface_name
			 AND wi.agent_id = wm.agent_id
			WHERE wm.time >= NOW() - INTERVAL '1 hour'
			  AND wm.agent_id = $1
			  AND wi.interface_role IS DISTINCT FROM 'overlay_providers'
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
			  AND wi.interface_role IS DISTINCT FROM 'overlay_providers'
			  AND NOT EXISTS (
				-- Same agent_id trap as above: without wm.agent_id = wi.agent_id this
				-- "has no timeseries data" probe is satisfied by the REMOTE end's rows
				-- for a shared site-to-site name, which would wrongly suppress this
				-- agent's peers exactly while this agent's own metrics are missing.
				SELECT 1 FROM wireguard_metrics_timeseries wm
				WHERE wm.interface_name = wi.interface_name
				  AND wm.agent_id = wi.agent_id
				  AND wm.peer_public_key IS NULL
				  AND wm.time >= NOW() - INTERVAL '1 hour'
			  )
		),
		-- EXITS leg: overlay exit tunnels, from the per-namespace timeseries
		-- (historical per bucket). Already agent-scoped: '<iface>@ns-<namespace>'
		-- names are synthetic and never appear in wireguard_interfaces, so this leg
		-- cannot overlap the CLIENTS leg above.
		wg_exit_buckets AS (
			SELECT
				date_trunc('hour', wm.time) + INTERVAL '5 minutes' * floor(EXTRACT(minute FROM wm.time) / 5) as bucket,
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
// Clients + overlay exits, per the SHARED COUNTING DEFINITION above.
//
// Audited for the cross-agent contamination fixed in GetWGClientHistoryRows: the
// joins here are on interface_id / provider_id (surrogate keys, unique per agent)
// and are scoped by oi.agent_id / oop.agent_id, so no interface NAME is ever used
// as a join key and a shared site-to-site name cannot leak another agent's rows in.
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

// GetIPSecCurrentClientCountRow -- handleAgentClientHistory IPSec snapshot.
// Clients + overlay exits, per the SHARED COUNTING DEFINITION above.
//
// Audited for cross-agent contamination: joins are on interface_id / provider_id
// and scoped by ii.agent_id / iop.agent_id. No name-based join. Clean.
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
// Clients + overlay exits, per the SHARED COUNTING DEFINITION above. Kept
// identical to the WireGuard leg of GetClientBreakdownRow so that the fallback
// point the history endpoint synthesises when no timeseries exists agrees with
// the breakdown endpoint instead of contradicting it.
func (r *AgentMetricsAgentSpecificSQL) GetWGCurrentClientCountRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT
		COALESCE((
			SELECT COUNT(*) FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wp.is_connected = true AND wi.agent_id = $1
			  AND wi.interface_role IS DISTINCT FROM 'overlay_providers'
		), 0) + COALESCE((
			SELECT COUNT(*) FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wi.agent_id = $1
			  AND wi.interface_role = 'overlay_providers'
			  AND wp.network_namespace IS NOT NULL AND wp.network_namespace != ''
		), 0)`, agentID)
}

// GetPeerBandwidthRows -- handlePeerBandwidth. Returns the newest
// wireguard_metrics_timeseries row per peer for an agent, with a display name
// resolved against wireguard_peers.
//
// Two things the join has to survive:
//
//   - public_key is NOT unique: 451 peers share 264 distinct keys, one key
//     appearing on up to six interfaces (the same device peered into several
//     overlays). Joining on the key alone multiplies rows and attributes a
//     foreign interface's name to a peer. The LATERAL ... LIMIT 1 keeps it at
//     one name per metrics row.
//   - the metrics carry namespace-suffixed interface names
//     ("AT-PH-HOME@ns-AT-PH-HOME") that do not exist in
//     wireguard_interfaces, so an exact (agent, interface, key) match misses
//     260 peers whose key IS present on another interface. Hence the tiered
//     ORDER BY: exact interface first, then same agent, then any -- ties broken
//     by id so the result is deterministic.
//
// peer_name is never empty: it falls back to allowed_ips, then endpoint, then a
// short key prefix. peer_name_resolved reports whether the real name was found.
func (r *AgentMetricsAgentSpecificSQL) GetPeerBandwidthRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH latest AS (
			SELECT DISTINCT ON (t.peer_public_key)
				t.peer_public_key,
				t.interface_name,
				t.time,
				t.rx_rate_bytes_per_sec,
				t.tx_rate_bytes_per_sec,
				t.rx_bytes,
				t.tx_bytes,
				t.last_handshake_seconds_ago,
				t.latency_ms
			FROM wireguard_metrics_timeseries t
			WHERE t.agent_id = $1
			AND t.peer_public_key IS NOT NULL
			ORDER BY t.peer_public_key, t.time DESC
		)
		SELECT
			l.peer_public_key,
			COALESCE(
				NULLIF(m.peer_name, ''),
				NULLIF(m.allowed_ips, ''),
				NULLIF(m.endpoint, ''),
				'peer ' || LEFT(l.peer_public_key, 8)
			) AS peer_name,
			(NULLIF(m.peer_name, '') IS NOT NULL) AS peer_name_resolved,
			l.interface_name,
			l.time,
			COALESCE(l.rx_rate_bytes_per_sec, 0),
			COALESCE(l.tx_rate_bytes_per_sec, 0),
			COALESCE(l.rx_bytes, 0),
			COALESCE(l.tx_bytes, 0),
			COALESCE(l.last_handshake_seconds_ago, 0),
			COALESCE(l.latency_ms, 0)
		FROM latest l
		LEFT JOIN LATERAL (
			SELECT p.peer_name, p.allowed_ips, p.endpoint
			FROM wireguard_peers p
			JOIN wireguard_interfaces wi ON wi.id = p.interface_id
			WHERE p.public_key = l.peer_public_key
			ORDER BY
				(wi.agent_id = $1 AND wi.interface_name = l.interface_name) DESC,
				(wi.agent_id = $1) DESC,
				p.id
			LIMIT 1
		) m ON TRUE
		ORDER BY peer_name
	`, agentID)
}

// LatestPrimaryInterface returns the uplink interface the agent last
// reported (system_primary_interface), or "" when none is known.
func (r *AgentMetricsAgentSpecificSQL) LatestPrimaryInterface(ctx context.Context, agentID string) (string, error) {
	var name sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT system_primary_interface FROM system_metrics_timeseries
		WHERE agent_id = $1 AND COALESCE(system_primary_interface, '') <> ''
		ORDER BY time DESC LIMIT 1`, agentID).Scan(&name)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return name.String, err
}
