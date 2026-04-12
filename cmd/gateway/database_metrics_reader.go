package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Database metrics reading operations

// DatabaseMetricsReader handles all read operations for metrics data
type DatabaseMetricsReader struct {
	connectionPool *ConnectionPoolManager
}

// NewDatabaseMetricsReader creates a new database metrics reader
func NewDatabaseMetricsReader(connectionPool *ConnectionPoolManager) *DatabaseMetricsReader {
	return &DatabaseMetricsReader{
		connectionPool: connectionPool,
	}
}

// GetLatestMetrics retrieves latest metrics from database
func (dmr *DatabaseMetricsReader) GetLatestMetrics(agentID string, limit int) ([]map[string]interface{}, error) {
	query := `
		SELECT timestamp, server_id, cpu_usage, memory_usage, memory_total,
		       disk_usage, disk_total, load_average, process_count, uptime_seconds
		FROM system_metrics_timeseries
		WHERE ($1 = '' OR server_id = $1)
		ORDER BY timestamp DESC
		LIMIT $2
	`

	rows, err := dmr.connectionPool.GetDB().QueryContext(context.Background(), query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	metrics := make([]map[string]interface{}, 0)
	for rows.Next() {
		var timestamp time.Time
		var serverID string
		var cpuUsage, memoryUsage, diskUsage, loadAverage float64
		var memoryTotal, diskTotal, uptimeSeconds int64
		var processCount int

		err := rows.Scan(&timestamp, &serverID, &cpuUsage, &memoryUsage,
			&memoryTotal, &diskUsage, &diskTotal, &loadAverage,
			&processCount, &uptimeSeconds)
		if err != nil {
			continue
		}

		metrics = append(metrics, map[string]interface{}{
			"timestamp":      timestamp,
			"server_id":      serverID,
			"cpu_usage":      cpuUsage,
			"memory_usage":   memoryUsage,
			"memory_total":   memoryTotal,
			"disk_usage":     diskUsage,
			"disk_total":     diskTotal,
			"load_average":   loadAverage,
			"process_count":  processCount,
			"uptime_seconds": uptimeSeconds,
		})
	}

	return metrics, nil
}

// GetAgentSummary returns aggregated count of active agents, VPN endpoints, connected clients
// with WireGuard/OpenVPN breakdown using the 5-minute active window
func (dmr *DatabaseMetricsReader) GetAgentSummary() (*AgentSummary, error) {
	// Query for WireGuard metrics
	wgQuery := `
		WITH active_agents AS (
			-- Get agents that have sent metrics in the last 5 minutes
			SELECT DISTINCT agent_id
			FROM wireguard_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '5 minutes'
		),
		configured_wg_interfaces AS (
			-- Count actual configured WireGuard interfaces (not namespace overlays)
			SELECT COUNT(*) as total_wg_interfaces
			FROM wireguard_interfaces
		),
		latest_interface_metrics AS (
			-- Get the latest metrics for each agent-interface combination
			-- EXCLUDE namespace overlay interfaces (they are internal tunnel endpoints, not users)
			-- Namespace interfaces have format: *@ns-* (e.g., DE-FRA-MV-403@ns-DE-FRA-MV-403)
			SELECT DISTINCT ON (agent_id, interface_name)
				agent_id,
				interface_name,
				connected_peers,
				total_peers
			FROM wireguard_metrics_timeseries w
			WHERE w.agent_id IN (SELECT agent_id FROM active_agents)
			  AND w.time >= NOW() - INTERVAL '5 minutes'
			  AND w.peer_public_key IS NULL  -- Interface-level metrics only
			  AND w.interface_name NOT LIKE '%@ns-%'  -- Exclude namespace overlay interfaces
			ORDER BY agent_id, interface_name, time DESC
		),
		wireguard_stats AS (
			-- Count WireGuard endpoints and connected clients from latest metrics only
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
	`

	var summary AgentSummary
	err := dmr.connectionPool.GetDB().QueryRowContext(context.Background(), wgQuery).Scan(
		&summary.TotalAgents,
		&summary.WireguardEndpoints,
		&summary.ConnectedClients,
		&summary.TotalPeers,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get WireGuard summary: %w", err)
	}

	// Count OpenVPN interfaces using the existing repository count method
	openvpnCountQuery := `SELECT COUNT(*) FROM openvpn_interfaces WHERE status = 'active'`
	err = dmr.connectionPool.GetDB().QueryRowContext(context.Background(), openvpnCountQuery).Scan(&summary.OpenVPNEndpoints)
	if err != nil {
		return nil, fmt.Errorf("failed to count OpenVPN interfaces: %w", err)
	}

	// NOTE: VPNEndpoints is calculated AFTER IPSec count (see below)

	// Query for VPN Provider (exit point) statistics
	// VPN Provider peers are on interfaces with role = 'overlay_providers' and have network_namespace set
	vpnProviderQuery := `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN is_connected = true THEN 1 ELSE 0 END), 0) as connected,
			COALESCE(SUM(CASE WHEN health_status = 'healthy' THEN 1 ELSE 0 END), 0) as healthy
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
	`
	err = dmr.connectionPool.GetDB().QueryRowContext(context.Background(), vpnProviderQuery).Scan(
		&summary.VPNProviderPeersTotal,
		&summary.VPNProviderPeersConnected,
		&summary.VPNProviderPeersHealthy,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		log.Printf("WARN: Failed to get VPN provider peer stats: %v", err)
	}

	// Query for User/Client peer statistics (ALL peers EXCEPT overlay_providers)
	// This includes peers from overlay_clients, routing, server, and any other interface roles
	userPeersQuery := `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN is_connected = true THEN 1 ELSE 0 END), 0) as connected
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role != 'overlay_providers'
	`
	err = dmr.connectionPool.GetDB().QueryRowContext(context.Background(), userPeersQuery).Scan(
		&summary.TotalUsers,
		&summary.ConnectedUsers,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		log.Printf("WARN: Failed to get user peer stats: %v", err)
	}

	// Query for OpenVPN Client statistics (non-overlay interfaces)
	openvpnClientsQuery := `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN c.is_connected = true THEN 1 ELSE 0 END), 0) as connected
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.interface_role NOT IN ('overlay_providers', 'overlay')
	`
	err = dmr.connectionPool.GetDB().QueryRowContext(context.Background(), openvpnClientsQuery).Scan(
		&summary.OpenVPNClientsTotal,
		&summary.OpenVPNClientsConnected,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		log.Printf("WARN: Failed to get OpenVPN client stats: %v", err)
	}

	// Query for OpenVPN Overlay Exit Point statistics (from openvpn_overlay_exits table)
	// An exit is "connected" when it has a network_namespace assigned (means the tunnel is up)
	// An exit is "healthy" when health_status = 'healthy' (DirectHealthChecker manages this)
	// NOTE: is_active flag is a manual toggle, not real connection state
	// The network_namespace and health_status fields are the true indicators of exit state
	openvpnExitsQuery := `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN network_namespace IS NOT NULL AND network_namespace != '' THEN 1 ELSE 0 END), 0) as connected,
			COALESCE(SUM(CASE WHEN health_status = 'healthy' THEN 1 ELSE 0 END), 0) as healthy
		FROM openvpn_overlay_exits
	`
	err = dmr.connectionPool.GetDB().QueryRowContext(context.Background(), openvpnExitsQuery).Scan(
		&summary.OpenVPNExitsTotal,
		&summary.OpenVPNExitsConnected,
		&summary.OpenVPNExitsHealthy,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		log.Printf("WARN: Failed to get OpenVPN overlay exit stats: %v", err)
	}

	// Count IPSec interfaces (only active, consistent with WireGuard and OpenVPN)
	ipsecCountQuery := `SELECT COUNT(*) FROM ipsec_interfaces WHERE status = 'active'`
	err = dmr.connectionPool.GetDB().QueryRowContext(context.Background(), ipsecCountQuery).Scan(&summary.IPSecEndpoints)
	if err != nil {
		log.Printf("WARN: Failed to count IPSec interfaces: %v", err)
	}

	// Calculate total VPN endpoints (WireGuard + OpenVPN + IPSec)
	summary.VPNEndpoints = summary.WireguardEndpoints + summary.OpenVPNEndpoints + summary.IPSecEndpoints

	// Query for IPSec Connection statistics (non-overlay interfaces)
	ipsecConnectionsQuery := `
		SELECT
			COALESCE(COUNT(*), 0) as total,
			COALESCE(SUM(CASE WHEN c.is_connected = true THEN 1 ELSE 0 END), 0) as connected
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE i.interface_role NOT IN ('overlay_providers', 'overlay')
	`
	err = dmr.connectionPool.GetDB().QueryRowContext(context.Background(), ipsecConnectionsQuery).Scan(
		&summary.IPSecConnectionsTotal,
		&summary.IPSecConnectionsConnected,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		log.Printf("WARN: Failed to get IPSec connection stats: %v", err)
	}

	// Query for IPSec Overlay Exit Point statistics
	// Note: This will be implemented when IPSec overlay support is added
	// For now, these remain at zero
	summary.IPSecExitsTotal = 0
	summary.IPSecExitsConnected = 0
	summary.IPSecExitsHealthy = 0

	return &summary, nil
}

// GetVPNAggregatedMetrics returns aggregated VPN metrics across all active agents
// including total bandwidth, traffic, and average latency for the last 2 minutes
// Consolidated: WireGuard + OpenVPN data
func (dmr *DatabaseMetricsReader) GetVPNAggregatedMetrics() (*VPNAggregatedMetrics, error) {
	query := `
		WITH wg_active_agents AS (
			-- Get WireGuard agents that have sent metrics in the last 2 minutes
			SELECT DISTINCT agent_id
			FROM wireguard_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '2 minutes'
		),
		wg_interface_traffic_deltas AS (
			-- Calculate WireGuard bandwidth from consecutive measurements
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
			-- Calculate WireGuard rates in bytes per second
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
			-- Get the latest WireGuard metrics for each agent-interface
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
		ovpn_latest_metrics AS (
			-- Get OpenVPN metrics from 1-minute aggregation (delta-based)
			SELECT
				agent_id,
				interface_name,
				SUM(rx_bytes) as rx_bytes,
				SUM(tx_bytes) as tx_bytes,
				SUM(rx_bytes) / 60.0 as rx_rate_bytes_per_sec,
				SUM(tx_bytes) / 60.0 as tx_rate_bytes_per_sec,
				0::float as latency_ms,
				0::float as packet_loss_percent
			FROM openvpn_traffic_metrics_1min
			WHERE time >= NOW() - INTERVAL '2 minutes'
			GROUP BY agent_id, interface_name
		),
		ipsec_latest_metrics AS (
			-- Get IPSec metrics from 1-minute aggregation (delta-based)
			SELECT
				agent_id,
				interface_name,
				SUM(rx_bytes) as rx_bytes,
				SUM(tx_bytes) as tx_bytes,
				SUM(rx_bytes) / 60.0 as rx_rate_bytes_per_sec,
				SUM(tx_bytes) / 60.0 as tx_rate_bytes_per_sec,
				0::float as latency_ms,
				0::float as packet_loss_percent
			FROM ipsec_traffic_metrics_1min
			WHERE time >= NOW() - INTERVAL '2 minutes'
			GROUP BY agent_id, interface_name
		),
		combined_metrics AS (
			-- Combine WireGuard, OpenVPN, and IPSec metrics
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
	`

	var metrics VPNAggregatedMetrics
	err := dmr.connectionPool.GetDB().QueryRowContext(context.Background(), query).Scan(
		&metrics.BandwidthMbps,
		&metrics.TrafficBytes,
		&metrics.AvgLatencyMs,
		&metrics.AvgPacketLoss,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get VPN aggregated metrics: %w", err)
	}

	// Format traffic bytes in human-readable format
	metrics.TrafficFormatted = formatBytes(metrics.TrafficBytes)

	return &metrics, nil
}

// GetAgentStatusBreakdown returns per-agent status with individual metrics
// for all agents that have been active in the last 2 minutes
func (dmr *DatabaseMetricsReader) GetAgentStatusBreakdown() ([]AgentStatusInfo, error) {
	query := `
		WITH active_agents AS (
			-- Get agents that have sent system metrics recently (covers all protocols)
			SELECT
				agent_id,
				MAX(time) as last_seen
			FROM system_metrics_timeseries
			WHERE time >= NOW() - INTERVAL '5 minutes'
			GROUP BY agent_id
		),
		agent_vpn_metrics AS (
			-- Get aggregated VPN bandwidth/traffic metrics per agent from WireGuard time-series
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
					-- Include namespace overlay interfaces for traffic calculation
					-- They contain the actual VPN exit tunnel traffic
					ORDER BY agent_id, interface_name, time
				) ordered_metrics
				WHERE time >= NOW() - INTERVAL '2 minutes'
				ORDER BY agent_id, interface_name, time DESC
			) latest_interface_metrics
			GROUP BY agent_id
		),
		agent_interface_counts AS (
			-- Count all VPN interfaces per agent across all protocols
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
			-- Count all connected clients per agent across all protocols
			SELECT agent_id, SUM(cnt) as total_connected FROM (
				-- WireGuard peers (all roles, including overlay)
				SELECT wi.agent_id, COUNT(*) as cnt
				FROM wireguard_peers wp
				JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
				WHERE wp.is_connected = true
				  AND wi.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY wi.agent_id
				UNION ALL
				-- OpenVPN clients
				SELECT oi.agent_id, COUNT(*) as cnt
				FROM openvpn_clients oc
				JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
				WHERE oc.is_connected = true
				  AND oi.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY oi.agent_id
				UNION ALL
				-- OpenVPN overlay exits (connected = has network_namespace)
				SELECT oop.agent_id, COUNT(*) as cnt
				FROM openvpn_overlay_exits ooe
				JOIN openvpn_overlay_providers oop ON ooe.provider_id = oop.id
				WHERE ooe.network_namespace IS NOT NULL AND ooe.network_namespace != ''
				  AND oop.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY oop.agent_id
				UNION ALL
				-- IPSec connections
				SELECT ii.agent_id, COUNT(*) as cnt
				FROM ipsec_connections ic
				JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
				WHERE ic.is_connected = true
				  AND ii.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY ii.agent_id
				UNION ALL
				-- IPSec overlay exits (connected = has network_namespace)
				SELECT iop.agent_id, COUNT(*) as cnt
				FROM ipsec_overlay_exits ioe
				JOIN ipsec_overlay_providers iop ON ioe.provider_id = iop.id
				WHERE ioe.network_namespace IS NOT NULL AND ioe.network_namespace != ''
				  AND iop.agent_id IN (SELECT agent_id FROM active_agents)
				GROUP BY iop.agent_id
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
	`

	rows, err := dmr.connectionPool.GetDB().QueryContext(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent status breakdown: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var agents []AgentStatusInfo
	for rows.Next() {
		var agent AgentStatusInfo
		var trafficBytes int64

		err := rows.Scan(
			&agent.AgentID,
			&agent.Status,
			&agent.VPNEndpoints,
			&agent.ConnectedClients,
			&agent.BandwidthMbps,
			&trafficBytes,
			&agent.LastSeen,
		)
		if err != nil {
			continue // Skip malformed rows
		}

		// Format traffic bytes in human-readable format
		agent.TrafficFormatted = formatBytes(trafficBytes)
		agents = append(agents, agent)
	}

	return agents, nil
}

// GetLastVPNMetricTime returns the timestamp of the last VPN metric entry
func (dmr *DatabaseMetricsReader) GetLastVPNMetricTime() (time.Time, error) {
	query := `
		SELECT MAX(time)
		FROM wireguard_metrics_timeseries
	`

	var lastTime sql.NullTime
	err := dmr.connectionPool.GetDB().QueryRowContext(context.Background(), query).Scan(&lastTime)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get last VPN metric time: %w", err)
	}

	if !lastTime.Valid {
		return time.Time{}, fmt.Errorf("no VPN metrics found in database")
	}

	return lastTime.Time, nil
}
