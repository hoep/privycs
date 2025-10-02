package main

import (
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

// GetNetworkInterfaces returns network interfaces
func (g *Gateway) GetNetworkInterfaces() []map[string]interface{} {
	// TODO: Implement interface tracking
	return []map[string]interface{}{}
}
