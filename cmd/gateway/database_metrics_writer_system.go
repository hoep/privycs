package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
)

// WriteNetworkMetrics writes network metrics to network_metrics_timeseries table
func (dmw *DatabaseMetricsWriter) WriteNetworkMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		// Handle both legacy "network" type and new "agent_metrics" with nested network data
		var networkInterfaces []interface{}

		switch metric.Data["metric_type"] {
		case "network":
			// Legacy flat structure - single interface
			_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
				INSERT INTO network_metrics_timeseries (
					time, agent_id, interface_name, rx_bytes, tx_bytes,
					rx_packets, tx_packets, interface_status,
					interface_speed_mbps, system_uptime_seconds
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			`,
				metric.Timestamp, agentID,
				services.GetDBStringValue(metric.Data, "interface_name", "unknown"),
				services.GetDBInt64Value(metric.Data, "bytes_received", 0),
				services.GetDBInt64Value(metric.Data, "bytes_sent", 0),
				services.GetDBInt64Value(metric.Data, "packets_received", 0),
				services.GetDBInt64Value(metric.Data, "packets_sent", 0),
				services.GetDBStringValue(metric.Data, "interface_status", "unknown"),
				services.GetDBIntValue(metric.Data, "interface_speed_mbps", 0),
				services.GetDBIntValue(metric.Data, "system_uptime_seconds", 0))

			if err != nil {
				return fmt.Errorf("failed to write network metric: %w", err)
			}
			continue
		case "agent_metrics":
			// New nested structure - extract network interfaces array
			if netRaw, ok := metric.Data["network"].(map[string]interface{}); ok {
				if ifacesRaw, ifacesOk := netRaw["interfaces"].([]interface{}); ifacesOk {
					networkInterfaces = ifacesRaw
				} else {
					continue // No network interfaces in this message
				}
			} else {
				continue // No network data in this message
			}
		default:
			continue // Not a network metric
		}

		// Process each network interface
		for _, ifaceRaw := range networkInterfaces {
			ifaceData, ok := ifaceRaw.(map[string]interface{})
			if !ok {
				continue
			}

			_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
				INSERT INTO network_metrics_timeseries (
					time, agent_id, interface_name, rx_bytes, tx_bytes,
					rx_packets, tx_packets, interface_status,
					interface_speed_mbps, system_uptime_seconds
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			`,
				metric.Timestamp, agentID,
				services.GetDBStringValue(ifaceData, "name", "unknown"),
				services.GetDBInt64Value(ifaceData, "bytes_received", 0),
				services.GetDBInt64Value(ifaceData, "bytes_sent", 0),
				services.GetDBInt64Value(ifaceData, "packets_received", 0),
				services.GetDBInt64Value(ifaceData, "packets_sent", 0),
				services.GetInterfaceStatusFromBool(ifaceData, "is_up", "unknown"),
				services.GetDBIntValue(ifaceData, "speed_mbps", 0),
				0) // system_uptime_seconds not available in new format

			if err != nil {
				return fmt.Errorf("failed to write network metric for interface %s: %w",
					services.GetDBStringValue(ifaceData, "name", "unknown"), err)
			}
		}
	}

	return nil
}

// WriteSystemMetrics writes system metrics to system_metrics_timeseries table
func (dmw *DatabaseMetricsWriter) WriteSystemMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		// Handle both legacy "system" type and new "agent_metrics" with nested system data
		var systemData map[string]interface{}

		switch metric.Data["metric_type"] {
		case "system":
			// Legacy flat structure
			systemData = metric.Data
		case "agent_metrics":
			// New nested structure - extract system data
			if sysRaw, ok := metric.Data["system"].(map[string]interface{}); ok {
				systemData = sysRaw
			} else {
				continue // No system data in this message
			}
		default:
			continue // Not a system metric
		}

		// Extract VPN summary data for VPN fields
		var vpnActivePeers, vpnTotalPeers, vpnInterfaceCount int
		if vpnRaw, ok := metric.Data["vpn"].(map[string]interface{}); ok {
			if summaryRaw, summaryOk := vpnRaw["summary"].(map[string]interface{}); summaryOk {
				vpnActivePeers = services.GetDBIntValue(summaryRaw, "connected_peers", 0)
				vpnTotalPeers = services.GetDBIntValue(summaryRaw, "total_peers", 0)
			}
			if interfacesRaw, interfacesOk := vpnRaw["interfaces"].([]interface{}); interfacesOk {
				vpnInterfaceCount = len(interfacesRaw)
			}
		}

		// Validate and sanitize memory_used_percent to prevent invalid display values
		memoryUsedPercent := services.GetDBFloat64Value(systemData, "memory_usage", 0.0)
		// If memory_usage looks like bytes instead of percent (> 100), calculate from bytes
		if memoryUsedPercent > 100 {
			memoryTotal := services.GetDBInt64Value(systemData, "memory_total", 0)
			memoryUsed := services.GetDBInt64Value(systemData, "memory_used", 0)
			if memoryTotal > 0 {
				memoryUsedPercent = (float64(memoryUsed) / float64(memoryTotal)) * 100.0
			} else {
				memoryUsedPercent = 0.0
			}
		}
		// Clamp to valid range [0, 100]
		if memoryUsedPercent < 0 {
			memoryUsedPercent = 0.0
		} else if memoryUsedPercent > 100 {
			memoryUsedPercent = 100.0
		}

		_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
			INSERT INTO system_metrics_timeseries (
				time, agent_id, cpu_usage_percent, cpu_cores,
				memory_total_bytes, memory_used_bytes, memory_available_bytes, memory_used_percent,
				network_total_rx_bytes, network_total_tx_bytes, network_active_connections, network_interfaces_count,
				vpn_active_connections, vpn_total_peers, vpn_interfaces_count,
				system_uptime_seconds, system_load_avg_1m, system_load_avg_5m, system_load_avg_15m, system_processes,
				system_os_name, system_os_version, system_kernel_version, system_architecture,
				system_cpu_model, system_cpu_cores_physical, system_cpu_threads_logical,
				system_primary_interface, system_root_disk_usage_gb, system_root_disk_total_gb,
				system_disk_usage_percent
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31)
		`,
			metric.Timestamp, agentID,
			services.GetDBFloat64Value(systemData, "cpu_usage", 0.0),
			services.GetDBIntValue(systemData, "cpu_cores", 0),
			services.GetDBInt64Value(systemData, "memory_total", 0),
			services.GetDBInt64Value(systemData, "memory_used", 0),
			services.GetDBInt64Value(systemData, "memory_available", 0),
			memoryUsedPercent,
			services.GetDBInt64Value(systemData, "network_total_rx_bytes", 0),
			services.GetDBInt64Value(systemData, "network_total_tx_bytes", 0),
			services.GetDBIntValue(systemData, "network_active_connections", 0),
			services.GetDBIntValue(systemData, "network_interfaces_count", 0),
			vpnActivePeers,
			vpnTotalPeers,
			vpnInterfaceCount,
			services.GetDBIntValue(systemData, "uptime_seconds", 0),
			services.GetDBFloat64Value(systemData, "load_avg_1m", 0.0),
			services.GetDBFloat64Value(systemData, "load_avg_5m", 0.0),
			services.GetDBFloat64Value(systemData, "load_avg_15m", 0.0),
			services.GetDBIntValue(systemData, "process_count", 0),
			services.GetDBStringValue(systemData, "os_name", ""),
			services.GetDBStringValue(systemData, "os_version", ""),
			services.GetDBStringValue(systemData, "kernel_version", ""),
			services.GetDBStringValue(systemData, "architecture", ""),
			services.GetDBStringValue(systemData, "cpu_model", ""),
			services.GetDBIntValue(systemData, "cpu_cores", 0),
			services.GetDBIntValue(systemData, "cpu_threads", 0),
			services.GetDBStringValue(systemData, "primary_interface", ""),
			services.GetDBFloat64Value(systemData, "root_disk_usage_gb", 0.0),
			services.GetDBFloat64Value(systemData, "root_disk_total_gb", 0.0),
			services.GetDBFloat64Value(systemData, "disk_usage", 0.0))

		if err != nil {
			return fmt.Errorf("failed to write system metric: %w", err)
		}
	}

	return nil
}

// WriteHealthStatus writes agent health status to agent_health_status table
func (dmw *DatabaseMetricsWriter) WriteHealthStatus(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "health_status" {
			continue
		}

		// Extract unhealthy services array
		var unhealthyServices []string
		if unhealthyRaw, ok := metric.Data["unhealthy_services"].([]interface{}); ok {
			for _, service := range unhealthyRaw {
				if serviceStr, ok := service.(string); ok {
					unhealthyServices = append(unhealthyServices, serviceStr)
				}
			}
		}

		// Convert unhealthy services to PostgreSQL array format
		var unhealthyServicesArray interface{}
		if len(unhealthyServices) > 0 {
			unhealthyServicesArray = unhealthyServices
		}

		_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
			INSERT INTO agent_health_status (
				time, agent_id, healthy_services, total_services,
				health_percentage, deployment_state, unhealthy_services
			) VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (time, agent_id) DO UPDATE SET
				healthy_services = EXCLUDED.healthy_services,
				total_services = EXCLUDED.total_services,
				health_percentage = EXCLUDED.health_percentage,
				deployment_state = EXCLUDED.deployment_state,
				unhealthy_services = EXCLUDED.unhealthy_services
		`,
			metric.Timestamp, agentID,
			services.GetDBIntValue(metric.Data, "healthy_services", 0),
			services.GetDBIntValue(metric.Data, "total_services", 0),
			services.GetDBFloat64Value(metric.Data, "health_percentage", 0.0),
			services.GetDBStringValue(metric.Data, "deployment_state", "unknown"),
			unhealthyServicesArray)

		if err != nil {
			return fmt.Errorf("failed to write health status metric: %w", err)
		}
	}

	return nil
}

// StoreAgentLog stores agent log messages
func (dmw *DatabaseMetricsWriter) StoreAgentLog(agentID string, level string, message string) error {
	query := `
		INSERT INTO agent_logs (timestamp, agent_id, level, message)
		VALUES (NOW(), $1, $2, $3)
	`
	_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), query, agentID, level, message)
	return err
}

// StorePeerTrafficMetrics stores peer traffic metrics for timestamp-based analysis
func (dmw *DatabaseMetricsWriter) StorePeerTrafficMetrics(
	agentID string,
	interfaceName string,
	peerPublicKey string,
	rxBytes int64,
	txBytes int64,
	connectedIP string,
	lastHandshake *time.Time,
	isConnected bool,
	timestamp time.Time,
) error {
	query := `
		INSERT INTO peer_traffic_metrics (
			agent_id, interface_name, peer_public_key, timestamp,
			rx_bytes, tx_bytes, connected_ip, last_handshake, is_connected
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	var connectedIPParam interface{}
	if connectedIP != "" {
		connectedIPParam = connectedIP
	}

	_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(),
		query,
		agentID,
		interfaceName,
		peerPublicKey,
		timestamp,
		rxBytes,
		txBytes,
		connectedIPParam,
		lastHandshake,
		isConnected,
	)

	if err != nil {
		return fmt.Errorf("failed to store peer traffic metrics: %w", err)
	}

	// Route status updates through PeerStatusManager if available
	if dmw.peerStatusManager != nil {
		// Check if this is an overlay PROVIDER peer (VPN exit point):
		// Check by interface name OR by public key (namespace interfaces have different names)
		isOverlayProvider := dmw.isOverlayInterface(interfaceName) || dmw.isOverlayProviderPeer(peerPublicKey)

		if !isOverlayProvider {
			dmw.peerStatusManager.UpdatePeerStatus(
				SourceTrafficHandler,
				peerPublicKey,
				"",    // peerName not needed for non-overlay peers
				false, // isOverlay = false
				isConnected,
				"",  // Let PeerStatusManager calculate health
				nil, // No latency from traffic handler
				lastHandshake,
				true, // Traffic data is always "complete"
			)
		}
		// For overlay provider peers: skip PeerStatusManager, DirectHealthChecker handles health
	} else {
		// Fallback: Direct database update (legacy path)
		updatePeerQuery := `
			UPDATE wireguard_peers
			SET is_connected = $1,
				last_handshake = COALESCE($2, last_handshake),
				rx_bytes = $3,
				tx_bytes = $4,
				updated_at = NOW()
			WHERE public_key = $5
			AND interface_id IN (
				SELECT id FROM wireguard_interfaces WHERE interface_name = $6
			)
		`
		_, _ = dmw.connectionPool.GetDB().ExecContext(context.Background(),
			updatePeerQuery,
			isConnected,
			lastHandshake,
			rxBytes,
			txBytes,
			peerPublicKey,
			interfaceName,
		)
	}

	return nil
}
