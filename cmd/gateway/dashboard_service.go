package main

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/hoep/privycs/internal/gateway/repository"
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

	rows, err := repository.NewDashboardSQL(g.dbManager.GetDB()).ListActiveAgentConfigsRows(ctx)
	if err != nil {
		logger.Error("Failed to query configured agents: %v", err)
		return g.GetConnectedAgents()
	}
	defer func() {
		_ = rows.Close()
	}()

	agents := make([]map[string]interface{}, 0)
	for rows.Next() {
		agent := g.scanConfiguredAgent(rows)
		if agent != nil {
			agents = append(agents, agent)
		}
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query configured agents: %v", err)
		return g.GetConnectedAgents()
	}
	_ = rows.Close() // free the connection before the per-agent capability lookups

	// Enrich each agent with awg_capable so /api/servers matches /api/v1/agents.
	// The interface-create wizard reads this to gate the AmneziaWG/DPI toggle;
	// without it the flag is absent and the toggle stays (wrongly) disabled.
	for _, agent := range agents {
		agentID, _ := agent["id"].(string)
		if agentID == "" {
			continue
		}
		var d1, d2, d3, d4 sql.NullString
		var awgCapable, isContainer, dnsRoutingCapable, coreDNSInstalled sql.NullBool
		var coreDNSVersion string
		if scanErr := repository.NewAgentSQL(g.dbManager.GetDB()).
			GetAgentDNSAndCapabilityRow(ctx, agentID).
			Scan(&d1, &d2, &d3, &d4, &awgCapable, &isContainer, &dnsRoutingCapable, &coreDNSInstalled, &coreDNSVersion); scanErr == nil && awgCapable.Valid {
			agent["awg_capable"] = awgCapable.Bool
			agent["dns_routing_capable"] = dnsRoutingCapable.Valid && dnsRoutingCapable.Bool
			agent["coredns_installed"] = coreDNSInstalled.Valid && coreDNSInstalled.Bool
			agent["coredns_version"] = coreDNSVersion
		} else {
			agent["awg_capable"] = false
			agent["dns_routing_capable"] = false
			agent["coredns_installed"] = false
			agent["coredns_version"] = ""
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

	var healthyServices, totalServices int
	var healthPercentage float64
	var deploymentState string
	var unhealthyServices pq.StringArray
	var timestamp interface{}

	err := repository.NewDashboardSQL(g.dbManager.GetDB()).GetLatestAgentHealthRow(ctx, agentID).Scan(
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
	rows, err := repository.NewDashboardSQL(db).ListInterfacesWithPeersRows(ctx)
	if err != nil {
		logger.Info("Failed to query interfaces: %v", err)
		return []map[string]interface{}{}
	}
	defer func() {
		_ = rows.Close()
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
	if err := rows.Err(); err != nil {
		logger.Info("Failed to query interfaces: %v", err)
		return []map[string]interface{}{}
	}

	return interfaces
}
