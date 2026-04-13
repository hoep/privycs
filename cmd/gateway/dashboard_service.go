package main

import (
	"context"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// GetDashboardStats returns dashboard statistics
func (g *Gateway) GetDashboardStats(ctx context.Context) map[string]interface{} {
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

// GetServerList returns list of production servers from DB (includes offline agents)
func (g *Gateway) GetServerList(ctx context.Context) []map[string]interface{} {
	// Get all configured agents from database
	configuredAgents := g.getConfiguredAgentsFromDB(ctx)

	// Enrich with real-time connection status and health data
	productionAgents := make([]map[string]interface{}, 0)
	for _, agent := range configuredAgents {
		if g.isProductionAgent(agent) {
			// Enrich with connection status from WebSocket
			g.enrichWithConnectionStatus(agent)

			// Add health status from database
			if agentID, ok := agent["id"].(string); ok {
				healthStatus := g.getAgentHealthStatus(ctx, agentID)
				if healthStatus != nil {
					agent["health"] = healthStatus
				}
			}
			productionAgents = append(productionAgents, agent)
		}
	}

	return productionAgents
}

// getConfiguredAgentsFromDB retrieves all configured agents from database
func (g *Gateway) getConfiguredAgentsFromDB(ctx context.Context) []map[string]interface{} {
	if g.dbManager == nil {
		logger.Warning("Database not available, falling back to connected agents only")
		return g.GetConnectedAgents()
	}

	query := `
		SELECT agent_id, COALESCE(agent_hostname, '') as agent_hostname,
		       agent_public_ip, COALESCE(status, 'active') as status,
		       last_seen, public_ipv4, public_ipv6, public_fqdn,
		       COALESCE(location, '') as location
		FROM agent_configurations
		WHERE status = 'active'
		ORDER BY agent_id
	`

	rows, err := g.dbManager.GetDB().QueryContext(ctx, query)
	if err != nil {
		logger.Error("Failed to query configured agents: %v", err)
		return g.GetConnectedAgents()
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	agents := make([]map[string]interface{}, 0)
	for rows.Next() {
		agent := g.scanConfiguredAgent(rows)
		if agent != nil {
			agents = append(agents, agent)
		}
	}

	return agents
}

// scanConfiguredAgent scans database row into agent map
func (g *Gateway) scanConfiguredAgent(rows interface{ Scan(...interface{}) error }) map[string]interface{} {
	var agentID, hostname, status string
	var publicIP *string // Nullable - can be NULL in database
	var lastSeen interface{}
	var ipv4, ipv6, fqdn *string
	var location string

	err := rows.Scan(&agentID, &hostname, &publicIP, &status, &lastSeen, &ipv4, &ipv6, &fqdn, &location)
	if err != nil {
		logger.Error("Failed to scan agent row: %v", err)
		return nil
	}

	// Use location from enrollment token if available, otherwise fall back to hostname
	displayLocation := hostname
	if location != "" {
		displayLocation = location
	}

	agent := map[string]interface{}{
		"id":        agentID,
		"location":  displayLocation,
		"hostname":  hostname,
		"status":    status,
		"last_seen": lastSeen,
		"connected": false, // Will be enriched from WebSocket
	}

	// Add optional fields if not NULL
	if publicIP != nil {
		agent["public_ip"] = *publicIP
	}
	if ipv4 != nil {
		agent["public_ipv4"] = *ipv4
	}
	if ipv6 != nil {
		agent["public_ipv6"] = *ipv6
	}
	if fqdn != nil {
		agent["public_fqdn"] = *fqdn
	}

	return agent
}

// enrichWithConnectionStatus adds real-time WebSocket connection info
func (g *Gateway) enrichWithConnectionStatus(agent map[string]interface{}) {
	agentID, ok := agent["id"].(string)
	if !ok {
		return
	}

	g.agentsMutex.RLock()
	connectedAgent, isConnected := g.agents[agentID]
	g.agentsMutex.RUnlock()

	agent["connected"] = isConnected
	if isConnected {
		agent["connected_at"] = connectedAgent.ConnectedAt
		agent["last_heartbeat"] = connectedAgent.LastHeartbeat
		agent["remote_addr"] = connectedAgent.RemoteAddr
		agent["authenticated"] = connectedAgent.Authenticated
		agent["is_system_agent"] = connectedAgent.IsSystemAgent
		agent["deployment_mode"] = connectedAgent.DeploymentMode
		agent["hostname"] = connectedAgent.Hostname
		agent["version"] = connectedAgent.Version
		agent["build_number"] = connectedAgent.BuildNumber
	}
}

// getAgentHealthStatus retrieves latest health status for an agent from database
func (g *Gateway) getAgentHealthStatus(ctx context.Context, agentID string) map[string]interface{} {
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

	err := g.dbManager.GetDB().QueryRowContext(ctx, query, agentID).Scan(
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
func (g *Gateway) GetNetworkInterfaces(ctx context.Context) []map[string]interface{} {
	if g.dbManager == nil {
		logger.Info("Database not available for interfaces query")
		return []map[string]interface{}{}
	}

	db := g.dbManager.GetDB()
	if db == nil {
		logger.Info("Database connection not available for interfaces query")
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

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Info("Failed to query interfaces: %v", err)
		return []map[string]interface{}{}
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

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
			logger.Info("Failed to scan interface row: %v", err)
			continue
		}

		// Parse peers JSON
		var peers []interface{}
		if err := json.Unmarshal(peersJSON, &peers); err != nil {
			logger.Info("Failed to parse peers JSON: %v", err)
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
