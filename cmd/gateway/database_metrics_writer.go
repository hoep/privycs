package main

import (
	"fmt"
	"log"
	"time"
)

// Database metrics writing operations

// DatabaseMetricsWriter handles all write operations for metrics data
type DatabaseMetricsWriter struct {
	connectionPool *ConnectionPoolManager
}

// NewDatabaseMetricsWriter creates a new database metrics writer
func NewDatabaseMetricsWriter(connectionPool *ConnectionPoolManager) *DatabaseMetricsWriter {
	return &DatabaseMetricsWriter{
		connectionPool: connectionPool,
	}
}

// WriteNetworkMetrics writes network metrics to network_metrics_timeseries table
func (dmw *DatabaseMetricsWriter) WriteNetworkMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "network" {
			continue
		}

		_, err := dmw.connectionPool.GetDB().Exec(`
			INSERT INTO network_metrics_timeseries (
				time, agent_id, interface_name, rx_bytes, tx_bytes,
				rx_packets, tx_packets, interface_status,
				interface_speed_mbps, system_uptime_seconds
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`,
			metric.Timestamp, agentID,
			getDBStringValue(metric.Data, "interface_name", "unknown"),
			getDBInt64Value(metric.Data, "bytes_received", 0),
			getDBInt64Value(metric.Data, "bytes_sent", 0),
			getDBInt64Value(metric.Data, "packets_received", 0),
			getDBInt64Value(metric.Data, "packets_sent", 0),
			getDBStringValue(metric.Data, "interface_status", "unknown"),
			getDBIntValue(metric.Data, "interface_speed_mbps", 0),
			getDBIntValue(metric.Data, "system_uptime_seconds", 0))

		if err != nil {
			return fmt.Errorf("failed to write network metric: %w", err)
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
		if metric.Data["metric_type"] != "system" {
			continue
		}

		_, err := dmw.connectionPool.GetDB().Exec(`
			INSERT INTO system_metrics_timeseries (
				time, agent_id, cpu_usage_percent, cpu_cores,
				memory_total_bytes, memory_used_bytes, memory_available_bytes, memory_used_percent,
				network_total_rx_bytes, network_total_tx_bytes, network_active_connections, network_interfaces_count,
				vpn_active_connections, vpn_total_peers, vpn_interfaces_count,
				system_uptime_seconds, system_load_avg_1m, system_load_avg_5m, system_load_avg_15m, system_processes
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
		`,
			metric.Timestamp, agentID,
			getDBFloat64Value(metric.Data, "cpu_usage", 0.0),
			getDBIntValue(metric.Data, "cpu_cores", 0),
			getDBInt64Value(metric.Data, "memory_total", 0),
			getDBInt64Value(metric.Data, "memory_used", 0),
			getDBInt64Value(metric.Data, "memory_available", 0),
			getDBFloat64Value(metric.Data, "memory_usage", 0.0),
			getDBInt64Value(metric.Data, "network_total_rx_bytes", 0),
			getDBInt64Value(metric.Data, "network_total_tx_bytes", 0),
			getDBIntValue(metric.Data, "network_active_connections", 0),
			getDBIntValue(metric.Data, "network_interfaces_count", 0),
			getDBIntValue(metric.Data, "vpn_active_connections", 0),
			getDBIntValue(metric.Data, "vpn_total_peers", 0),
			getDBIntValue(metric.Data, "vpn_interfaces_count", 0),
			getDBIntValue(metric.Data, "uptime_seconds", 0),
			getDBFloat64Value(metric.Data, "load_average_1m", 0.0),
			getDBFloat64Value(metric.Data, "load_average_5m", 0.0),
			getDBFloat64Value(metric.Data, "load_average_15m", 0.0),
			getDBIntValue(metric.Data, "process_count", 0))

		if err != nil {
			return fmt.Errorf("failed to write system metric: %w", err)
		}
	}

	return nil
}

// WriteVPNMetrics writes VPN metrics to wireguard_metrics_timeseries table
func (dmw *DatabaseMetricsWriter) WriteVPNMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "vpn" && metric.Data["metric_type"] != "agent_metrics" && metric.Data["metric_type"] != "" {
			continue
		}

		// Handle new agent_metrics structure with nested VPN data
		if metric.Data["metric_type"] == "agent_metrics" {
			dmw.writeAgentMetricsVPNData(agentID, metric)
		} else {
			// Legacy flat structure for backward compatibility
			dmw.writeFlatVPNMetric(agentID, metric)
		}
	}

	return nil
}

// writeAgentMetricsVPNData processes the new nested agent_metrics structure
func (dmw *DatabaseMetricsWriter) writeAgentMetricsVPNData(agentID string, metric GatewayMessage) error {
	// Extract VPN data from nested structure
	vpnData, ok := metric.Data["vpn"].(map[string]interface{})
	if !ok {
		return nil
	}

	// Extract interfaces array
	interfacesRaw, ok := vpnData["interfaces"].([]interface{})
	if !ok {
		return nil
	}

	// Process each interface
	for _, interfaceRaw := range interfacesRaw {
		interfaceData, ok := interfaceRaw.(map[string]interface{})
		if !ok {
			continue
		}

		interfaceName := getDBStringValue(interfaceData, "name", "")
		if interfaceName == "" {
			continue
		}

		connectedPeers := getDBIntValue(interfaceData, "connected_peers", 0)
		totalPeers := getDBIntValue(interfaceData, "total_peers", 0)

		// Write interface-level summary metric
		_, err := dmw.connectionPool.GetDB().Exec(`
			INSERT INTO wireguard_metrics_timeseries (
				time, agent_id, interface_name, peer_public_key,
				rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
				latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`,
			metric.Timestamp, agentID,
			interfaceName,
			nil, // peer_public_key - interface level metric
			getDBInt64Value(interfaceData, "bytes_received", 0),
			getDBInt64Value(interfaceData, "bytes_sent", 0),
			0, // rx_rate - not provided in interface data
			0, // tx_rate - not provided in interface data
			getDBFloat64Value(interfaceData, "latency_ms", 0.0),
			0, // last_handshake - not provided in interface summary
			connectedPeers,
			totalPeers,
			getDBFloat64Value(interfaceData, "packet_loss_percent", 0.0))

		if err != nil {
			return fmt.Errorf("failed to write VPN interface metric for %s: %w", interfaceName, err)
		}

		// Process individual peer data if available
		peersRaw, hasPeers := interfaceData["peers"].([]interface{})
		if hasPeers {
			for _, peerRaw := range peersRaw {
				peerData, ok := peerRaw.(map[string]interface{})
				if !ok {
					continue
				}

				peerPublicKey := getDBStringValue(peerData, "peer_public_key", "")
				if peerPublicKey == "" {
					continue // Skip peers without public key
				}

				// Calculate last handshake seconds ago
				var handshakeSecondsAgo int = 0
				if lastHandshakeStr := getDBStringValue(peerData, "handshake_ago", ""); lastHandshakeStr != "" && lastHandshakeStr != "never" {
					handshakeSecondsAgo = parseHandshakeSecondsAgo(lastHandshakeStr)
				}

				// Write individual peer metric
				_, err := dmw.connectionPool.GetDB().Exec(`
					INSERT INTO wireguard_metrics_timeseries (
						time, agent_id, interface_name, peer_public_key,
						rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
						latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
					) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
				`,
					metric.Timestamp, agentID,
					interfaceName,
					peerPublicKey,
					getDBInt64Value(peerData, "bytes_received", 0),
					getDBInt64Value(peerData, "bytes_sent", 0),
					0, // rx_rate - not provided in peer data
					0, // tx_rate - not provided in peer data
					getDBFloat64Value(peerData, "latency_ms", 0.0),
					handshakeSecondsAgo,
					0, // connected_peers - not relevant for individual peer
					0, // total_peers - not relevant for individual peer
					getDBFloat64Value(peerData, "packet_loss_percent", 0.0))

				if err != nil {
					log.Printf("ERROR: Failed to write peer metric for %s: %v", peerPublicKey, err)
					// Continue with other peers rather than failing entirely
				}
			}
		}
	}

	return nil
}

// writeFlatVPNMetric handles legacy flat VPN metric structure
func (dmw *DatabaseMetricsWriter) writeFlatVPNMetric(agentID string, metric GatewayMessage) error {
	_, err := dmw.connectionPool.GetDB().Exec(`
		INSERT INTO wireguard_metrics_timeseries (
			time, agent_id, interface_name, peer_public_key,
			rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
			latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`,
		metric.Timestamp, agentID,
		getDBStringValue(metric.Data, "interface_name", "wg0"),
		nilIfEmpty(getDBStringValue(metric.Data, "peer_public_key", "")),
		getDBInt64Value(metric.Data, "total_rx", 0),
		getDBInt64Value(metric.Data, "total_tx", 0),
		getDBInt64Value(metric.Data, "rx_rate", 0),
		getDBInt64Value(metric.Data, "tx_rate", 0),
		getDBFloat64Value(metric.Data, "latency_ms", 0.0),
		getDBIntValue(metric.Data, "last_handshake_seconds_ago", 0),
		getDBIntValue(metric.Data, "connected_peers", 0),
		getDBIntValue(metric.Data, "total_peers", 0),
		getDBFloat64Value(metric.Data, "packet_loss_percent", 0.0))

	if err != nil {
		return fmt.Errorf("failed to write flat VPN metric: %w", err)
	}
	return nil
}

// StoreAgentLog stores agent log messages
func (dmw *DatabaseMetricsWriter) StoreAgentLog(agentID string, level string, message string) error {
	query := `
		INSERT INTO agent_logs (timestamp, agent_id, level, message)
		VALUES (NOW(), $1, $2, $3)
	`
	_, err := dmw.connectionPool.GetDB().Exec(query, agentID, level, message)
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

	_, err := dmw.connectionPool.GetDB().Exec(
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

	return nil
}
