package main

import (
	"encoding/json"
	"log"

	"github.com/lib/pq"
)

// GetDashboardStats returns dashboard statistics
func (g *Gateway) GetDashboardStats() map[string]interface{} {
	g.agentsMutex.RLock()
	activeAgents := len(g.agents)
	g.agentsMutex.RUnlock()

	dbStatus := false
	if g.dbManager != nil {
		dbStatus = g.dbManager.HealthCheck()
	}

	return map[string]interface{}{
		"active_agents":   activeAgents,
		"total_servers":   activeAgents,
		"active_vpns":     0, // TODO: Implement VPN tracking
		"total_users":     0, // TODO: Implement user tracking
		"gateway_status":  "operational",
		"database_status": dbStatus,
	}
}

// GetServerList returns list of production servers (excludes test agents) with health status
func (g *Gateway) GetServerList() []map[string]interface{} {
	allAgents := g.GetConnectedAgents()

	// Filter out test agents from production server list
	productionAgents := make([]map[string]interface{}, 0)
	for _, agent := range allAgents {
		if g.isProductionAgent(agent) {
			// Add health status from database
			if agentID, ok := agent["id"].(string); ok && g.dbManager != nil {
				healthStatus := g.getAgentHealthStatus(agentID)
				if healthStatus != nil {
					agent["health"] = healthStatus
				}
			}
			productionAgents = append(productionAgents, agent)
		}
	}

	return productionAgents
}

// getAgentHealthStatus retrieves latest health status for an agent from database
func (g *Gateway) getAgentHealthStatus(agentID string) map[string]interface{} {
	if g.dbManager == nil {
		return nil
	}

	query := `
		SELECT healthy_services, total_services, health_percentage,
		       deployment_state, unhealthy_services, time
		FROM agent_health_status
		WHERE agent_id = $1
		ORDER BY time DESC
		LIMIT 1
	`

	var healthyServices, totalServices int
	var healthPercentage float64
	var deploymentState string
	var unhealthyServices pq.StringArray
	var timestamp interface{}

	err := g.dbManager.GetDB().QueryRow(query, agentID).Scan(
		&healthyServices,
		&totalServices,
		&healthPercentage,
		&deploymentState,
		&unhealthyServices,
		&timestamp,
	)

	if err != nil {
		// No health data available yet
		return nil
	}

	return map[string]interface{}{
		"healthy_services":   healthyServices,
		"total_services":     totalServices,
		"health_percentage":  healthPercentage,
		"deployment_state":   deploymentState,
		"unhealthy_services": unhealthyServices,
		"last_check":         timestamp,
	}
}

// GetNetworkInterfaces returns network interfaces with peers
func (g *Gateway) GetNetworkInterfaces() []map[string]interface{} {
	if g.dbManager == nil {
		log.Printf("Database not available for interfaces query")
		return []map[string]interface{}{}
	}

	db := g.dbManager.GetDB()
	if db == nil {
		log.Printf("Database connection not available for interfaces query")
		return []map[string]interface{}{}
	}

	// Query interfaces with peers
	query := `
		SELECT
			wi.id,
			wi.agent_id,
			wi.interface_name,
			wi.interface_type,
			wi.listen_port,
			wi.public_key,
			wi.address,
			wi.dns,
			wi.mtu,
			wi.status,
			wi.created_at,
			wi.updated_at,
			COALESCE(
				json_agg(
					json_build_object(
						'id', wp.id,
						'peer_name', wp.peer_name,
						'public_key', wp.public_key,
						'allowed_ips', wp.allowed_ips,
						'endpoint', wp.endpoint,
						'persistent_keepalive', wp.persistent_keepalive,
						'preshared_key_encrypted', wp.preshared_key_encrypted,
						'is_connected', wp.is_connected,
						'last_handshake_time', wp.last_handshake_time,
						'transfer_rx', wp.transfer_rx,
						'transfer_tx', wp.transfer_tx
					) ORDER BY wp.id
				) FILTER (WHERE wp.id IS NOT NULL),
				'[]'::json
			) as peers
		FROM wireguard_interfaces wi
		LEFT JOIN wireguard_peers wp ON wi.id = wp.interface_id
		GROUP BY wi.id
		ORDER BY wi.id
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Failed to query interfaces: %v", err)
		return []map[string]interface{}{}
	}
	defer rows.Close()

	var interfaces []map[string]interface{}
	for rows.Next() {
		var id int
		var agentID, interfaceName, interfaceType, publicKey, address, dns, status string
		var listenPort, mtu int
		var peersJSON []byte
		var createdAt, updatedAt interface{}

		err := rows.Scan(
			&id,
			&agentID,
			&interfaceName,
			&interfaceType,
			&listenPort,
			&publicKey,
			&address,
			&dns,
			&mtu,
			&status,
			&createdAt,
			&updatedAt,
			&peersJSON,
		)
		if err != nil {
			log.Printf("Failed to scan interface row: %v", err)
			continue
		}

		// Parse peers JSON
		var peers []interface{}
		if err := json.Unmarshal(peersJSON, &peers); err != nil {
			log.Printf("Failed to parse peers JSON: %v", err)
			peers = []interface{}{}
		}

		iface := map[string]interface{}{
			"id":             id,
			"agent_id":       agentID,
			"interface_name": interfaceName,
			"interface_type": interfaceType,
			"listen_port":    listenPort,
			"public_key":     publicKey,
			"address":        address,
			"dns":            dns,
			"mtu":            mtu,
			"status":         status,
			"created_at":     createdAt,
			"updated_at":     updatedAt,
			"peers":          peers,
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces
}
