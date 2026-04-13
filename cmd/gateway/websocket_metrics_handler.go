package main

import (
	"github.com/hoep/privycs/pkg/logger"
)

// handleAgentMetrics processes VPN metrics from agents (NOT system metrics)
func (g *Gateway) handleAgentMetrics(agent *AgentConnection, msg GatewayMessage) {
	if !agent.Authenticated {
		logger.Info("Unauthenticated metrics from %s", agent.RemoteAddr)
		return
	}

	// Check message type
	metricType, _ := msg.Data["metric_type"].(string)

	// Handle new consolidated agent_metrics structure
	if metricType == "agent_metrics" {

		g.handleConsolidatedAgentMetrics(agent, msg)
		return
	}

	// Handle health status metrics
	if metricType == "health_status" {
		msg.AgentID = agent.ID
		agent.AddMetric(msg)

		// Write health status immediately (don't wait for buffer)
		g.flushMetrics(agent.ID, []GatewayMessage{msg})
		return
	}

	// Legacy support for old message types
	if metricType != "network" && metricType != "vpn" && metricType != "vpn_summary" && metricType != "health_status" && metricType != "" {
		logger.Warning("Agent %s sent invalid metric type '%s' - only agent_metrics/VPN/network/vpn_summary/health_status metrics allowed from agents", agent.ID, metricType)
		return
	}

	// Set default metric type for agents
	if metricType == "" {
		metricType = "vpn"
		msg.Data["metric_type"] = "vpn"
	}

	// Mark as VPN metric from agent
	msg.AgentID = agent.ID
	if msg.Data == nil {
		msg.Data = make(map[string]interface{})
	}
	msg.Data["source"] = "agent"
	msg.Data["metric_category"] = "vpn_metrics"

	agent.AddMetric(msg)

	// Store latest VPN metrics for real-time forwarding to browser clients
	agent.UpdateLatestMetrics(msg.Data)

	// CRITICAL: Also store in VPNMetrics for BrowserClient access
	agent.VPNMetrics = msg.Data

	// Forward ONLY actual VPN metrics to Frontend - check for VPN peer data
	if g.hasVPNPeerData(msg.Data) {
		g.forwardVPNMetricsToFrontend(agent.ID, msg.Data)
	}

	// Write to database when buffer is full
	if len(agent.MetricsBuffer) >= g.config.MetricsWriteBuffer {
		metrics := agent.GetAndClearMetrics()
		g.flushMetrics(agent.ID, metrics)
	}
}

// handleConsolidatedAgentMetrics processes the new consolidated metrics structure from agents
func (g *Gateway) handleConsolidatedAgentMetrics(agent *AgentConnection, msg GatewayMessage) {
	logger.Debug("handleConsolidatedAgentMetrics called for agent %s at %v", agent.ID, msg.Timestamp)

	// Mark message as from agent
	msg.AgentID = agent.ID
	if msg.Data == nil {
		msg.Data = make(map[string]interface{})
	}
	msg.Data["source"] = "agent"

	// Debug: Check what's in the message
	hasVPN := msg.Data["vpn"] != nil
	hasSystem := msg.Data["system"] != nil
	hasNetwork := msg.Data["network"] != nil
	logger.Debug("Message contains - VPN: %v, System: %v, Network: %v", hasVPN, hasSystem, hasNetwork)

	// Create frontend message (works for VPN-only, System-only, or combined messages)
	frontendMessage := map[string]interface{}{
		"metric_type": "agent_metrics",
		"timestamp":   msg.Timestamp,
		"agent_id":    agent.ID,
		"location":    msg.Data["location"],
	}

	// Add system metrics if present
	if systemRaw, hasSystemKey := msg.Data["system"]; hasSystemKey {
		frontendMessage["system"] = systemRaw
		// CRITICAL: Also store in SystemMetrics for BrowserClient access
		if systemData, ok := systemRaw.(map[string]interface{}); ok {
			agent.SystemMetrics = systemData
		}
	}

	// Add VPN metrics if present
	if vpnRaw, hasVpnKey := msg.Data["vpn"]; hasVpnKey {
		if vpnData, exists := vpnRaw.(map[string]interface{}); exists {
			// CRITICAL: Also store in VPNMetrics for BrowserClient access
			agent.VPNMetrics = vpnData

			// Extract summary data for Frontend
			if summary, summaryExists := vpnData["summary"].(map[string]interface{}); summaryExists {
				frontendMessage["connected_peers"] = summary["connected_peers"]
				frontendMessage["total_peers"] = summary["total_peers"]
				frontendMessage["latency"] = summary["latency"]
				frontendMessage["throughput"] = summary["throughput"]
				frontendMessage["packet_loss"] = summary["packet_loss"]
			}

			// Also include interfaces data
			if interfacesRaw, interfacesKeyExist := vpnData["interfaces"]; interfacesKeyExist {
				if interfaces, interfacesExist := interfacesRaw.([]interface{}); interfacesExist {
					frontendMessage["vpn_interfaces"] = interfaces
				}
			}
		}
	}

	// Forward to all browser clients (regardless of whether VPN or System or both)
	g.forwardConsolidatedMetricsToFrontend(agent.ID, frontendMessage)

	// REMOVED: Redundant second VPN metrics forwarding that was causing duplicate agent_metrics messages
	// First message (frontendMessage) already contains complete VPN data with vpn_interfaces

	// Store metrics in agent buffer
	agent.AddMetric(msg)

	// Write metrics to database asynchronously so the WebSocket reader is not blocked.
	// This is critical for agents with 100+ interfaces where DB writes take >1s.
	// The reader can immediately process the next message while the DB write runs in background.
	metrics := agent.GetAndClearMetrics()
	agentID := agent.ID
	logger.Debug("Writing %d metrics to database for agent %s (async)", len(metrics), agentID)
	go func() {
		g.flushMetrics(agentID, metrics)
		logger.Debug("Database write completed for agent %s", agentID)
	}()
}
