package main

import (
	"github.com/hoep/privycs/pkg/logger"
)

// forwardConsolidatedMetricsToFrontend forwards consolidated metrics to browser clients
// NON-BLOCKING: Uses goroutines to prevent slow clients from blocking metrics flow
func (g *Gateway) forwardConsolidatedMetricsToFrontend(agentID string, metricsData map[string]interface{}) {
	hasVPN := metricsData["connected_peers"] != nil || metricsData["vpn_interfaces"] != nil
	hasSystem := metricsData["system"] != nil

	// Copy client list quickly while holding lock
	g.browserClientsMutex.RLock()
	clients := make([]*BrowserClient, 0, len(g.browserClients))
	for client := range g.browserClients {
		clients = append(clients, client)
	}
	g.browserClientsMutex.RUnlock()

	logger.Debug("Forwarding metrics to %d frontend clients - VPN: %v, System: %v", len(clients), hasVPN, hasSystem)

	// Send message to browser clients WITHOUT holding lock
	message := map[string]interface{}{
		"type": "metrics",
		"data": metricsData,
	}

	// NON-BLOCKING: Send to each client in a separate goroutine
	// Don't wait for completion - prevents slow clients from blocking metrics flow
	for _, client := range clients {
		go func(c *BrowserClient) {
			c.SendMessage(message)
		}(client)
	}
}

// hasVPNPeerData checks if metrics contain actual VPN peer data
func (g *Gateway) hasVPNPeerData(vpnData map[string]interface{}) bool {
	// Check if data contains connected_peers OR vpn_interfaces at any level
	if connectedPeers, exists := vpnData["connected_peers"]; exists && connectedPeers != nil {
		return true
	}
	if vpnInterfaces, exists := vpnData["vpn_interfaces"]; exists && vpnInterfaces != nil {
		return true
	}

	// Check nested data structure
	if dataMap, ok := vpnData["data"].(map[string]interface{}); ok {
		if connectedPeers, exists := dataMap["connected_peers"]; exists && connectedPeers != nil {
			return true
		}
		if vpnInterfaces, exists := dataMap["vpn_interfaces"]; exists && vpnInterfaces != nil {
			return true
		}
	}

	return false
}

// shouldForwardVPNMetrics determines if VPN metrics should be forwarded to Frontend
func (g *Gateway) shouldForwardVPNMetrics(vpnData map[string]interface{}) bool {
	// Check if data contains connected_peers and vpn_interfaces
	if dataMap, ok := vpnData["data"].(map[string]interface{}); ok {
		if connectedPeers, exists := dataMap["connected_peers"]; exists && connectedPeers != nil {
			if vpnInterfaces, exists := dataMap["vpn_interfaces"]; exists && vpnInterfaces != nil {
				return true
			}
		}
	}

	// Also check root level
	if connectedPeers, exists := vpnData["connected_peers"]; exists && connectedPeers != nil {
		if vpnInterfaces, exists := vpnData["vpn_interfaces"]; exists && vpnInterfaces != nil {
			return true
		}
	}

	return false
}

// forwardVPNMetricsToFrontend forwards VPN metrics from agent to Frontend clients
func (g *Gateway) forwardVPNMetricsToFrontend(agentID string, vpnData map[string]interface{}) {
	// Extract data from nested structure
	var connectedPeers interface{}
	var vpnInterfaces interface{}
	var location interface{}
	var timestamp interface{}
	var performance map[string]interface{}
	var traffic map[string]interface{}

	// Check if data is nested under "data" key
	if dataMap, ok := vpnData["data"].(map[string]interface{}); ok {
		connectedPeers = dataMap["connected_peers"]
		vpnInterfaces = dataMap["vpn_interfaces"]
		location = dataMap["location"]
		timestamp = dataMap["timestamp"]

		// Extract raw performance data from Agent
		performance = map[string]interface{}{
			"peer_latencies":        dataMap["peer_latencies"],
			"interface_packet_loss": dataMap["interface_packet_loss"],
		}
		traffic = map[string]interface{}{
			"interfaces": dataMap["interface_traffic"],
		}
	} else {
		// Data is at root level
		connectedPeers = vpnData["connected_peers"]
		vpnInterfaces = vpnData["vpn_interfaces"]
		location = vpnData["location"]
		timestamp = vpnData["timestamp"]

		// Extract raw performance data from Agent at root level
		performance = map[string]interface{}{
			"peer_latencies":        vpnData["peer_latencies"],
			"interface_packet_loss": vpnData["interface_packet_loss"],
		}
		traffic = map[string]interface{}{
			"interfaces": vpnData["interface_traffic"],
		}
	}

	// Calculate frontend metrics from raw data only if Agent doesn't provide formatted ones
	calculatedMetrics := g.calculateFrontendMetrics(performance, traffic, vpnData)

	// Only forward metrics if we have actual VPN data (skip system-only metrics)
	hasTrafficData := (traffic != nil && len(traffic) > 0)
	hasConnectedPeersData := (connectedPeers != nil)
	hasVPNPerformanceData := (getMetricValue(vpnData, "latency", nil) != nil ||
		getMetricValue(vpnData, "packet_loss", nil) != nil ||
		getMetricValue(vpnData, "throughput", nil) != nil)

	if !hasTrafficData && !hasConnectedPeersData && !hasVPNPerformanceData {
		// Skip this metric update - it's system-only data without VPN metrics
		return
	}

	// Prepare VPN metrics message for Frontend
	message := map[string]interface{}{
		"type":      "metrics",
		"agent_id":  agentID,
		"timestamp": timestamp,
		"data": map[string]interface{}{
			"source":          "agent",
			"metric_category": "vpn_metrics",
			"metric_type":     "vpn",
			"agent_id":        agentID,
			"location":        location,
			"connected_peers": connectedPeers,
			"vpn_interfaces":  vpnInterfaces,
			"timestamp":       timestamp,
			// Use Agent's formatted performance metrics if available, otherwise use calculated ones
			"throughput":  getMetricValue(vpnData, "throughput", calculatedMetrics["throughput"]),
			"packet_loss": getMetricValue(vpnData, "packet_loss", calculatedMetrics["packet_loss"]),
			"latency":     getMetricValue(vpnData, "latency", calculatedMetrics["latency"]),
		},
	}

	// Broadcast to all Frontend clients
	g.BroadcastToFrontendClients(message)
}
