package main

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

// GetServerList returns list of production servers (excludes test agents)
func (g *Gateway) GetServerList() []map[string]interface{} {
	allAgents := g.GetConnectedAgents()

	// Filter out test agents from production server list
	productionAgents := make([]map[string]interface{}, 0)
	for _, agent := range allAgents {
		if g.isProductionAgent(agent) {
			productionAgents = append(productionAgents, agent)
		}
	}

	return productionAgents
}

// GetNetworkInterfaces returns network interfaces
func (g *Gateway) GetNetworkInterfaces() []map[string]interface{} {
	// TODO: Implement interface tracking
	return []map[string]interface{}{}
}