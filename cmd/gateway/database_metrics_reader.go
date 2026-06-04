package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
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
func (dmr *DatabaseMetricsReader) GetLatestMetrics(ctx context.Context, agentID string, limit int) ([]map[string]interface{}, error) {
	rows, err := repository.NewMetricsSQL(dmr.connectionPool.GetDB()).GetLatestSystemMetricsRows(ctx, agentID, limit)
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
func (dmr *DatabaseMetricsReader) GetAgentSummary(ctx context.Context) (*AgentSummary, error) {
	m := repository.NewMetricsSQL(dmr.connectionPool.GetDB())

	// Query for WireGuard metrics
	var summary AgentSummary
	err := m.GetWGAgentSummaryRow(ctx).Scan(
		&summary.TotalAgents,
		&summary.WireguardEndpoints,
		&summary.ConnectedClients,
		&summary.TotalPeers,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get WireGuard summary: %w", err)
	}

	// Count OpenVPN interfaces using the existing repository count method
	err = m.CountActiveOpenVPNInterfacesRow(ctx).Scan(&summary.OpenVPNEndpoints)
	if err != nil {
		return nil, fmt.Errorf("failed to count OpenVPN interfaces: %w", err)
	}

	// NOTE: VPNEndpoints is calculated AFTER IPSec count (see below)

	// Query for VPN Provider (exit point) statistics
	// VPN Provider peers are on interfaces with role = 'overlay_providers' and have network_namespace set
	err = m.GetVPNProviderPeerStatsRow(ctx).Scan(
		&summary.VPNProviderPeersTotal,
		&summary.VPNProviderPeersConnected,
		&summary.VPNProviderPeersHealthy,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		logger.Warning("Failed to get VPN provider peer stats: %v", err)
	}

	// Query for User/Client peer statistics (ALL peers EXCEPT overlay_providers)
	// This includes peers from overlay_clients, routing, server, and any other interface roles
	err = m.GetUserPeerStatsRow(ctx).Scan(
		&summary.TotalUsers,
		&summary.ConnectedUsers,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		logger.Warning("Failed to get user peer stats: %v", err)
	}

	// Query for OpenVPN Client statistics (non-overlay interfaces)
	err = m.GetOpenVPNClientStatsRow(ctx).Scan(
		&summary.OpenVPNClientsTotal,
		&summary.OpenVPNClientsConnected,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		logger.Warning("Failed to get OpenVPN client stats: %v", err)
	}

	// Query for OpenVPN Overlay Exit Point statistics (from openvpn_overlay_exits table)
	// An exit is "connected" when it has a network_namespace assigned (means the tunnel is up)
	// An exit is "healthy" when health_status = 'healthy' (DirectHealthChecker manages this)
	// NOTE: is_active flag is a manual toggle, not real connection state
	// The network_namespace and health_status fields are the true indicators of exit state
	err = m.GetOpenVPNExitStatsRow(ctx).Scan(
		&summary.OpenVPNExitsTotal,
		&summary.OpenVPNExitsConnected,
		&summary.OpenVPNExitsHealthy,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		logger.Warning("Failed to get OpenVPN overlay exit stats: %v", err)
	}

	// Count IPSec interfaces (only active, consistent with WireGuard and OpenVPN)
	err = m.CountActiveIPSecInterfacesRow(ctx).Scan(&summary.IPSecEndpoints)
	if err != nil {
		logger.Warning("Failed to count IPSec interfaces: %v", err)
	}

	// Calculate total VPN endpoints (WireGuard + OpenVPN + IPSec)
	summary.VPNEndpoints = summary.WireguardEndpoints + summary.OpenVPNEndpoints + summary.IPSecEndpoints

	// Query for IPSec Connection statistics (non-overlay interfaces)
	err = m.GetIPSecConnectionStatsRow(ctx).Scan(
		&summary.IPSecConnectionsTotal,
		&summary.IPSecConnectionsConnected,
	)
	if err != nil {
		// Non-fatal: just log and continue with zero values
		logger.Warning("Failed to get IPSec connection stats: %v", err)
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
func (dmr *DatabaseMetricsReader) GetVPNAggregatedMetrics(ctx context.Context) (*VPNAggregatedMetrics, error) {
	var metrics VPNAggregatedMetrics
	err := repository.NewMetricsSQL(dmr.connectionPool.GetDB()).GetVPNAggregatedMetricsRow(ctx).Scan(
		&metrics.BandwidthMbps,
		&metrics.TrafficBytes,
		&metrics.AvgLatencyMs,
		&metrics.AvgPacketLoss,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get VPN aggregated metrics: %w", err)
	}

	// Format traffic bytes in human-readable format
	metrics.TrafficFormatted = services.FormatBytes(metrics.TrafficBytes)

	return &metrics, nil
}

// GetAgentStatusBreakdown returns per-agent status with individual metrics
// for all agents that have been active in the last 2 minutes
func (dmr *DatabaseMetricsReader) GetAgentStatusBreakdown(ctx context.Context) ([]AgentStatusInfo, error) {
	rows, err := repository.NewMetricsSQL(dmr.connectionPool.GetDB()).GetAgentStatusBreakdownRows(ctx)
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
		agent.TrafficFormatted = services.FormatBytes(trafficBytes)
		agents = append(agents, agent)
	}

	return agents, nil
}

// GetLastVPNMetricTime returns the timestamp of the last VPN metric entry
func (dmr *DatabaseMetricsReader) GetLastVPNMetricTime(ctx context.Context) (time.Time, error) {
	var lastTime sql.NullTime
	err := repository.NewMetricsSQL(dmr.connectionPool.GetDB()).GetLastVPNMetricTimeRow(ctx).Scan(&lastTime)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get last VPN metric time: %w", err)
	}

	if !lastTime.Valid {
		return time.Time{}, fmt.Errorf("no VPN metrics found in database")
	}

	return lastTime.Time, nil
}
