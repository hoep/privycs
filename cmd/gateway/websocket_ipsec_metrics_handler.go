package main

import (
	"context"
	"log"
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

			if connectionName == "" {
				continue
			}

			// Write to timeseries table for aggregation pipeline
			_, err := db.ExecContext(ctx, `
				INSERT INTO ipsec_traffic_timeseries (
					time, agent_id, interface_name, connection_name,
					bytes_in, bytes_out, remote_id, virtual_ip,
					remote_address, is_connected
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
				ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
					bytes_in = EXCLUDED.bytes_in,
					bytes_out = EXCLUDED.bytes_out,
					remote_id = EXCLUDED.remote_id,
					virtual_ip = EXCLUDED.virtual_ip,
					remote_address = EXCLUDED.remote_address,
					is_connected = EXCLUDED.is_connected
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
			)
			if err != nil {
				log.Printf("WARN: Failed to write IPSec traffic timeseries for %s/%s: %v",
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
				log.Printf("DEBUG: IPSec connections update for %s/%s: %v (may not exist in DB)",
					interfaceName, remoteID, err)
			}
		}
	}

	if insertedCount > 0 {
		log.Printf("DEBUG: IPSec metrics for agent %s: %d connections written to timeseries", agent.ID, insertedCount)
	}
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
