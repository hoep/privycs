package main

import (
	"context"
	"github.com/hoep/privycs/pkg/logger"
	"time"
)

// handleIPSecMetrics processes ipsec_metrics messages from agent.
// Writes per-connection traffic counters to ipsec_traffic_timeseries
// and updates ipsec_connections.bytes_in/bytes_out columns.
func (g *Gateway) handleIPSecMetrics(agent *AgentConnection, msg GatewayMessage) {
	if g.dbManager == nil {
		return
	}

	data := msg.Data
	interfaces, ok := data["interfaces"].([]interface{})
	if !ok || len(interfaces) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	now := time.Now().Truncate(time.Second) // Second-resolution for multiple samples per minute

	insertedCount := 0
	ifaceAggregates := make(map[string]*ipsecIfaceAggregate)

	for _, ifaceRaw := range interfaces {
		iface, ok := ifaceRaw.(map[string]interface{})
		if !ok {
			continue
		}

		interfaceName, _ := iface["interface_name"].(string)
		connections, ok := iface["connections"].([]interface{})
		if !ok || interfaceName == "" {
			continue
		}

		for _, connRaw := range connections {
			conn, ok := connRaw.(map[string]interface{})
			if !ok {
				continue
			}

			connectionName, _ := conn["connection_name"].(string)
			remoteID, _ := conn["remote_id"].(string)
			virtualIP, _ := conn["virtual_ip"].(string)
			remoteAddress, _ := conn["remote_address"].(string)
			bytesIn := toInt64(conn["bytes_in"])
			bytesOut := toInt64(conn["bytes_out"])
			isConnected, _ := conn["is_connected"].(bool)
			latencyMs := toFloat64(conn["latency_ms"])
			packetLossPercent := toFloat64(conn["packet_loss_percent"])

			if connectionName == "" {
				continue
			}

			// Write to timeseries table for aggregation pipeline
			_, err := db.ExecContext(ctx, `
				INSERT INTO ipsec_traffic_timeseries (
					time, agent_id, interface_name, connection_name,
					bytes_in, bytes_out, remote_id, virtual_ip,
					remote_address, is_connected,
					latency_ms, packet_loss_percent
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
				ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
					bytes_in = EXCLUDED.bytes_in,
					bytes_out = EXCLUDED.bytes_out,
					remote_id = EXCLUDED.remote_id,
					virtual_ip = EXCLUDED.virtual_ip,
					remote_address = EXCLUDED.remote_address,
					is_connected = EXCLUDED.is_connected,
					latency_ms = EXCLUDED.latency_ms,
					packet_loss_percent = EXCLUDED.packet_loss_percent
			`,
				now,
				agent.ID,
				interfaceName,
				connectionName,
				bytesIn,
				bytesOut,
				remoteID,
				virtualIP,
				remoteAddress,
				isConnected,
				nilIfZeroFloat(latencyMs),
				nilIfZeroFloat(packetLossPercent),
			)
			if err != nil {
				logger.Warning("Failed to write IPSec traffic timeseries for %s/%s: %v",
					interfaceName, connectionName, err)
				continue
			}
			insertedCount++

			// Also update ipsec_connections bytes_in/bytes_out for the live dashboard
			_, err = db.ExecContext(ctx, `
				UPDATE ipsec_connections SET
					bytes_in = $1,
					bytes_out = $2,
					updated_at = NOW()
				WHERE interface_id IN (
					SELECT id FROM ipsec_interfaces WHERE interface_name = $3
				) AND remote_id = $4
			`,
				bytesIn,
				bytesOut,
				interfaceName,
				remoteID,
			)
			if err != nil {
				logger.Debug("IPSec connections update for %s/%s: %v (may not exist in DB)",
					interfaceName, remoteID, err)
			}

			// Track interface-level aggregates
			ifaceAgg, exists := ifaceAggregates[interfaceName]
			if !exists {
				ifaceAgg = &ipsecIfaceAggregate{}
				ifaceAggregates[interfaceName] = ifaceAgg
			}
			ifaceAgg.totalBytesIn += bytesIn
			ifaceAgg.totalBytesOut += bytesOut
			ifaceAgg.totalClients++
			if isConnected {
				ifaceAgg.connectedClients++
			}
			if latencyMs > 0 {
				ifaceAgg.latencySum += latencyMs
				ifaceAgg.latencyCount++
			}
			if packetLossPercent > 0 {
				ifaceAgg.packetLossSum += packetLossPercent
				ifaceAgg.packetLossCount++
			}
		}
	}

	// Write interface-level aggregate metrics
	for ifName, agg := range ifaceAggregates {
		var avgLatency, avgPacketLoss interface{}
		if agg.latencyCount > 0 {
			avgLatency = agg.latencySum / float64(agg.latencyCount)
		}
		if agg.packetLossCount > 0 {
			avgPacketLoss = agg.packetLossSum / float64(agg.packetLossCount)
		}

		_, err := db.ExecContext(ctx, `
			INSERT INTO ipsec_interface_metrics_timeseries (
				time, agent_id, interface_name,
				connected_clients, total_clients,
				total_bytes_in, total_bytes_out,
				avg_latency_ms, avg_packet_loss_percent
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
				connected_clients = EXCLUDED.connected_clients,
				total_clients = EXCLUDED.total_clients,
				total_bytes_in = EXCLUDED.total_bytes_in,
				total_bytes_out = EXCLUDED.total_bytes_out,
				avg_latency_ms = EXCLUDED.avg_latency_ms,
				avg_packet_loss_percent = EXCLUDED.avg_packet_loss_percent
		`,
			now,
			agent.ID,
			ifName,
			agg.connectedClients,
			agg.totalClients,
			agg.totalBytesIn,
			agg.totalBytesOut,
			avgLatency,
			avgPacketLoss,
		)
		if err != nil {
			logger.Warning("Failed to write IPSec interface metrics for %s: %v", ifName, err)
		}
	}

	if insertedCount > 0 {
		logger.Debug("IPSec metrics for agent %s: %d connections written to timeseries", agent.ID, insertedCount)
	}
}

// ipsecIfaceAggregate tracks per-interface aggregate values during metrics processing
type ipsecIfaceAggregate struct {
	connectedClients int
	totalClients     int
	totalBytesIn     int64
	totalBytesOut    int64
	latencySum       float64
	latencyCount     int
	packetLossSum    float64
	packetLossCount  int
}

// toInt64 converts an interface{} (typically float64 from JSON) to int64
func toInt64(v interface{}) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return 0
	}
}

// toFloat64 converts an interface{} to float64
func toFloat64(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	default:
		return 0
	}
}
