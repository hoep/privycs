package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// HandleWebSocket handles incoming WebSocket connections from agents
func (g *Gateway) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Printf("DEBUG: WebSocket connection attempt from %s", r.RemoteAddr)

	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}
	defer conn.Close()

	log.Printf("DEBUG: WebSocket connection established from %s", r.RemoteAddr)

	agent := NewAgentConnection(conn, r.RemoteAddr)

	// Extract client certificate if mTLS is enabled
	if g.config.EnableMTLS && r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
		cert := r.TLS.PeerCertificates[0]
		agent.Certificate = cert.Subject.CommonName
		agent.ID = cert.Subject.CommonName
		agent.Authenticated = true
		log.Printf("Agent connected with certificate: %s", agent.Certificate)
	}

	// Handle agent messages
	g.handleAgentConnection(agent)
}

// handleAgentConnection manages the lifecycle of an agent connection
func (g *Gateway) handleAgentConnection(agent *AgentConnection) {
	// Start command sender goroutine
	go g.sendCommandsToAgent(agent)

	// Start heartbeat monitor
	go g.monitorAgentHeartbeat(agent)

	defer func() {
		g.UnregisterAgent(agent.ID)
		agent.Close()
	}()

	for {
		var msg GatewayMessage
		err := agent.Conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error from agent %s: %v", agent.ID, err)
			}
			break
		}

		// Process message based on type
		g.processAgentMessage(agent, msg)
	}
}

// processAgentMessage routes messages to appropriate handlers
func (g *Gateway) processAgentMessage(agent *AgentConnection, msg GatewayMessage) {
	log.Printf("DEBUG: Received message type '%s' from agent %s", msg.Type, agent.ID)
	switch msg.Type {
	case MessageTypeAuth:
		g.handleAgentAuth(agent, msg)
	case MessageTypeMetrics:
		g.handleAgentMetrics(agent, msg)
	case MessageTypeHeartbeat:
		g.handleAgentHeartbeat(agent, msg)
	case MessageTypeResponse:
		g.handleAgentCommandResponse(agent, msg)
	case MessageTypeStatus:
		g.handleAgentStatus(agent, msg)
	case MessageTypeLog:
		g.handleAgentLog(agent, msg)
	default:
		log.Printf("Unknown message type from agent %s: %s", agent.ID, msg.Type)
	}
}

// handleAgentAuth handles agent authentication
func (g *Gateway) handleAgentAuth(agent *AgentConnection, msg GatewayMessage) {
	agentID, ok := msg.Data["agent_id"].(string)
	if !ok {
		log.Printf("Invalid auth message from %s", agent.RemoteAddr)
		g.sendAuthResponse(agent, false, "Invalid agent ID")
		return
	}

	location, _ := msg.Data["location"].(string)
	token, _ := msg.Data["token"].(string)

	// Validate JWT token if not using mTLS
	if !agent.Authenticated {
		if !g.validateJWTToken(token) {
			g.sendAuthResponse(agent, false, "Invalid token")
			return
		}
		agent.Authenticated = true
	}

	agent.ID = agentID
	agent.Location = location

	// Register agent
	g.RegisterAgent(agent)

	// Send auth confirmation
	g.sendAuthResponse(agent, true, "Authenticated successfully")
	log.Printf("Agent authenticated: %s from %s", agent.ID, agent.Location)
}

// sendAuthResponse sends authentication response to agent
func (g *Gateway) sendAuthResponse(agent *AgentConnection, success bool, message string) {
	response := GatewayMessage{
		Type:      MessageTypeAuth,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"authenticated": success,
			"agent_id":      agent.ID,
			"message":       message,
		},
	}
	agent.Conn.WriteJSON(response)
}

// handleAgentMetrics processes VPN metrics from agents (NOT system metrics)
func (g *Gateway) handleAgentMetrics(agent *AgentConnection, msg GatewayMessage) {
	if !agent.Authenticated {
		log.Printf("Unauthenticated metrics from %s", agent.RemoteAddr)
		return
	}

	// Check message type
	metricType, _ := msg.Data["metric_type"].(string)

	log.Printf("🔍 CRITICAL DEBUG: Raw message data from agent %s: %+v", agent.ID, msg.Data)
	log.Printf("🔍 METRIC TYPE EXTRACTED: '%s'", metricType)

	// Handle new consolidated agent_metrics structure
	if metricType == "agent_metrics" {
		log.Printf("✅ DEBUG: Processing consolidated agent metrics for agent %s", agent.ID)
		g.handleConsolidatedAgentMetrics(agent, msg)
		return
	}

	// Legacy support for old message types
	if metricType != "network" && metricType != "vpn" && metricType != "vpn_summary" && metricType != "" {
		log.Printf("WARNING: Agent %s sent invalid metric type '%s' - only agent_metrics/VPN/network/vpn_summary metrics allowed from agents", agent.ID, metricType)
		return
	}

	// Set default metric type for agents
	if metricType == "" {
		metricType = "vpn"
		msg.Data["metric_type"] = "vpn"
	}

	log.Printf("⚠️ DEBUG: Processing legacy VPN metrics for agent %s, type: %s", agent.ID, metricType)

	// Mark as VPN metric from agent
	msg.AgentID = agent.ID
	if msg.Data == nil {
		msg.Data = make(map[string]interface{})
	}
	msg.Data["source"] = "agent"
	msg.Data["metric_category"] = "vpn_metrics"

	agent.AddMetric(msg)

	// Store latest VPN metrics for real-time forwarding to browser clients
	log.Printf("DEBUG: Updating latest legacy VPN metrics for agent %s", agent.ID)
	agent.UpdateLatestMetrics(msg.Data)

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
	// Mark message as from agent
	msg.AgentID = agent.ID
	if msg.Data == nil {
		msg.Data = make(map[string]interface{})
	}
	msg.Data["source"] = "agent"

	// Extract VPN metrics from consolidated structure
	if vpnData, exists := msg.Data["vpn"].(map[string]interface{}); exists {
		log.Printf("DEBUG: Found VPN data in consolidated metrics")

		// Extract summary data for Frontend
		if summary, summaryExists := vpnData["summary"].(map[string]interface{}); summaryExists {
			log.Printf("DEBUG: Extracting VPN summary: %+v", summary)

			// Create clean message for frontend forwarding
			frontendMessage := map[string]interface{}{
				"metric_type":     "agent_metrics",
				"timestamp":       msg.Timestamp,
				"agent_id":        agent.ID,
				"location":        msg.Data["location"],
				"connected_peers": summary["connected_peers"],
				"total_peers":     summary["total_peers"],
				"latency":         summary["latency"],
				"throughput":      summary["throughput"],
				"packet_loss":     summary["packet_loss"],
			}

			// Also include interfaces data
			if interfaces, interfacesExist := vpnData["interfaces"].([]interface{}); interfacesExist {
				frontendMessage["vpn_interfaces"] = interfaces
			}

			log.Printf("DEBUG: Forwarding consolidated VPN metrics to Frontend - Connected: %v/%v, Latency: %v",
				summary["connected_peers"], summary["total_peers"], summary["latency"])

			// Forward to all browser clients
			g.forwardConsolidatedMetricsToFrontend(agent.ID, frontendMessage)
		}
	}

	// Store metrics in agent buffer
	agent.AddMetric(msg)

	// Write to database when buffer is full
	if len(agent.MetricsBuffer) >= g.config.MetricsWriteBuffer {
		metrics := agent.GetAndClearMetrics()
		g.flushMetrics(agent.ID, metrics)
	}
}

// forwardConsolidatedMetricsToFrontend forwards consolidated metrics to browser clients
func (g *Gateway) forwardConsolidatedMetricsToFrontend(agentID string, metricsData map[string]interface{}) {
	// Forward to all connected browser clients
	g.browserClientsMutex.RLock()
	defer g.browserClientsMutex.RUnlock()

	for client := range g.browserClients {
		// Send message to browser client via WebSocket
		message := map[string]interface{}{
			"type": "metrics",
			"data": metricsData,
		}
		if err := client.conn.WriteJSON(message); err != nil {
			log.Printf("DEBUG: Failed to send consolidated metrics to browser client: %v", err)
		} else {
			log.Printf("DEBUG: Forwarded consolidated metrics to browser client")
		}
	}
}

// handleAgentHeartbeat updates agent heartbeat
func (g *Gateway) handleAgentHeartbeat(agent *AgentConnection, msg GatewayMessage) {
	agent.UpdateHeartbeat()

	// Send heartbeat response
	response := GatewayMessage{
		Type:      MessageTypeHeartbeat,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"status": "alive",
		},
	}
	agent.Conn.WriteJSON(response)
}

// handleAgentCommandResponse processes command responses from agents
func (g *Gateway) handleAgentCommandResponse(agent *AgentConnection, msg GatewayMessage) {
	log.Printf("Command response from %s: %v", agent.ID, msg.Data)
	// TODO: Store command response and notify requestor
}

// handleAgentStatus processes status updates from agents
func (g *Gateway) handleAgentStatus(agent *AgentConnection, msg GatewayMessage) {
	log.Printf("Status update from %s: %v", agent.ID, msg.Data)
	// TODO: Store status in cache for real-time dashboard
}

// handleAgentLog processes log messages from agents
func (g *Gateway) handleAgentLog(agent *AgentConnection, msg GatewayMessage) {
	level, _ := msg.Data["level"].(string)
	message, _ := msg.Data["message"].(string)
	log.Printf("[AGENT-%s] [%s] %s", agent.ID, level, message)

	// Store log in database
	g.dbManager.StoreAgentLog(agent.ID, level, message)
}

// sendCommandsToAgent sends queued commands to agent
func (g *Gateway) sendCommandsToAgent(agent *AgentConnection) {
	for cmd := range agent.commandChannel {
		if err := agent.Conn.WriteJSON(cmd); err != nil {
			log.Printf("Failed to send command to agent %s: %v", agent.ID, err)
			break
		}
	}
}

// monitorAgentHeartbeat monitors agent heartbeat and removes dead connections
func (g *Gateway) monitorAgentHeartbeat(agent *AgentConnection) {
	ticker := time.NewTicker(g.config.HeartbeatInterval)
	defer ticker.Stop()

	for range ticker.C {
		if !agent.IsAlive(g.config.HeartbeatInterval * 3) {
			log.Printf("Agent %s heartbeat timeout", agent.ID)
			agent.Conn.Close()
			break
		}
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

	log.Printf("DEBUG: Skipping VPN metrics forward - missing connected_peers or vpn_interfaces data")
	return false
}

// getMetricValue returns Agent's formatted value if available, otherwise returns fallback
func getMetricValue(vpnData map[string]interface{}, key string, fallback interface{}) interface{} {
	log.Printf("🔍 getMetricValue searching for '%s' in: %v", key, vpnData)

	// First check root level
	if value, exists := vpnData[key]; exists && value != nil {
		// Skip null/nil values
		if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
			log.Printf("✅ Found '%s' at root level: %s", key, strVal)
			return value
		}
	}

	// Check nested under "data" key
	if dataMap, ok := vpnData["data"].(map[string]interface{}); ok {
		log.Printf("🔍 Checking data level for '%s'", key)
		log.Printf("🔍 Available keys in dataMap: %v", func() []string {
			keys := []string{}
			for k := range dataMap {
				keys = append(keys, k)
			}
			return keys
		}())
		if value, exists := dataMap[key]; exists && value != nil {
			// Skip null/nil values
			if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
				log.Printf("✅ Found '%s' at data level: %s", key, strVal)
				return value
			}
		}

		// Check double-nested under "data.data" key (Agent wraps in extra data layer)
		if innerDataMap, ok := dataMap["data"].(map[string]interface{}); ok {
			log.Printf("🔍 Checking data.data level for '%s'", key)
			if value, exists := innerDataMap[key]; exists && value != nil {
				// Skip null/nil values
				if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
					log.Printf("✅ Found '%s' at data.data level: %s", key, strVal)
					return value
				}
			}
		}
	}

	log.Printf("❌ Could not find valid '%s', using fallback: %v", key, fallback)
	// Return fallback calculated value
	return fallback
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
		log.Printf("DEBUG: Skipping VPN forwarding - no VPN data found (traffic:%v, peers:%v, perf:%v)", hasTrafficData, hasConnectedPeersData, hasVPNPerformanceData)
		return
	}

	log.Printf("DEBUG: Forwarding VPN metrics - traffic:%v, peers:%v, perf:%v", hasTrafficData, hasConnectedPeersData, hasVPNPerformanceData)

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

	// Get the actual values being sent to frontend
	actualThroughput := getMetricValue(vpnData, "throughput", calculatedMetrics["throughput"])
	actualPacketLoss := getMetricValue(vpnData, "packet_loss", calculatedMetrics["packet_loss"])
	actualLatency := getMetricValue(vpnData, "latency", calculatedMetrics["latency"])

	log.Printf("🔧 CRITICAL DEBUG - Gateway getMetricValue results:")
	log.Printf("  - throughput: agent=%v, calculated=%v, final=%v", vpnData["throughput"], calculatedMetrics["throughput"], actualThroughput)
	log.Printf("  - packet_loss: agent=%v, calculated=%v, final=%v", vpnData["packet_loss"], calculatedMetrics["packet_loss"], actualPacketLoss)
	log.Printf("  - latency: agent=%v, calculated=%v, final=%v", vpnData["latency"], calculatedMetrics["latency"], actualLatency)

	log.Printf("DEBUG: Forwarding VPN metrics from agent %s to Frontend - connected_peers: %v, throughput: %v, packet_loss: %v, latency: %v",
		agentID, connectedPeers, actualThroughput, actualPacketLoss, actualLatency)

	// Broadcast to all Frontend clients
	g.BroadcastToFrontendClients(message)
}

// calculateFrontendMetrics processes raw VPN performance data from Agent
func (g *Gateway) calculateFrontendMetrics(performance, traffic map[string]interface{}, vpnData map[string]interface{}) map[string]interface{} {
	metrics := map[string]interface{}{
		"throughput":  "0 B/s",
		"packet_loss": "0%",
		// Don't set default latency - only set if we have valid measurements
	}

	// Check if Agent already provides formatted values - if so, don't override them
	agentHasLatency := getMetricValue(vpnData, "latency", nil) != nil
	agentHasPacketLoss := getMetricValue(vpnData, "packet_loss", nil) != nil
	agentHasThroughput := getMetricValue(vpnData, "throughput", nil) != nil

	log.Printf("🔍 Agent formatted values check: latency=%v, packet_loss=%v, throughput=%v", agentHasLatency, agentHasPacketLoss, agentHasThroughput)

	// Extract traffic data for throughput calculation
	if traffic != nil {
		if interfacesRaw, exists := traffic["interfaces"]; exists {
			// Handle nested interfaces structure: map[interfaces:map[wgMobile1:...]]
			var interfaces map[string]interface{}
			if nestedInterfaces, ok := interfacesRaw.(map[string]interface{}); ok {
				if innerInterfaces, exists := nestedInterfaces["interfaces"]; exists {
					if innerMap, ok := innerInterfaces.(map[string]interface{}); ok {
						interfaces = innerMap
					}
				} else {
					interfaces = nestedInterfaces
				}
			}

			if interfaces != nil {
				totalRxBytes := uint64(0)
				totalTxBytes := uint64(0)

				for _, ifaceData := range interfaces {
					if ifaceMap, ok := ifaceData.(map[string]interface{}); ok {
						if rxBytes, exists := ifaceMap["rx_bytes"]; exists {
							// Handle both uint64 and float64 from JSON
							if rx, ok := rxBytes.(uint64); ok {
								totalRxBytes += rx
							} else if rxFloat, ok := rxBytes.(float64); ok {
								totalRxBytes += uint64(rxFloat)
							}
						}
						if txBytes, exists := ifaceMap["tx_bytes"]; exists {
							// Handle both uint64 and float64 from JSON
							if tx, ok := txBytes.(uint64); ok {
								totalTxBytes += tx
							} else if txFloat, ok := txBytes.(float64); ok {
								totalTxBytes += uint64(txFloat)
							}
						}
					}
				}

				// Calculate throughput rate using historical data only if Agent doesn't provide formatted value
				if !agentHasThroughput {
					throughputRate := g.calculateThroughputRate(totalRxBytes, totalTxBytes)
					metrics["throughput"] = throughputRate
					log.Printf("🔧 Gateway calculated throughput: %s", throughputRate)
				} else {
					log.Printf("🚫 Skipping throughput calculation - Agent has formatted value")
				}
			}
		}
	}

	// Extract packet loss data
	if performance != nil {
		if packetLossRaw, exists := performance["interface_packet_loss"]; exists {
			// Handle nested structure: map[interface_packet_loss:map[wgMobile1:0.30]]
			var packetLossMap map[string]float64
			if nestedPacketLoss, ok := packetLossRaw.(map[string]interface{}); ok {
				if innerPacketLoss, exists := nestedPacketLoss["interface_packet_loss"]; exists {
					if innerMap, ok := innerPacketLoss.(map[string]interface{}); ok {
						packetLossMap = make(map[string]float64)
						for k, v := range innerMap {
							if lossFloat, ok := v.(float64); ok {
								packetLossMap[k] = lossFloat
							}
						}
					}
				} else if directMap, ok := packetLossRaw.(map[string]float64); ok {
					packetLossMap = directMap
				}
			}

			if packetLossMap != nil {
				totalLoss := float64(0)
				interfaceCount := 0

				for _, loss := range packetLossMap {
					totalLoss += loss
					interfaceCount++
				}

				if interfaceCount > 0 && !agentHasPacketLoss {
					avgLoss := totalLoss / float64(interfaceCount)
					metrics["packet_loss"] = fmt.Sprintf("%.1f%%", avgLoss)
					log.Printf("🔧 Gateway calculated packet_loss: %.1f%%", avgLoss)
				} else if agentHasPacketLoss {
					log.Printf("🚫 Skipping packet_loss calculation - Agent has formatted value")
				}
			}
		}
	}

	// Extract latency data
	if performance != nil {
		if latenciesRaw, exists := performance["peer_latencies"]; exists {
			// Handle nested structure: map[peer_latencies:map[10.100.110.3:46.1]]
			var latenciesMap map[string]float64
			if nestedLatencies, ok := latenciesRaw.(map[string]interface{}); ok {
				if innerLatencies, exists := nestedLatencies["peer_latencies"]; exists {
					if innerMap, ok := innerLatencies.(map[string]interface{}); ok {
						latenciesMap = make(map[string]float64)
						for k, v := range innerMap {
							if latFloat, ok := v.(float64); ok {
								latenciesMap[k] = latFloat
							}
						}
					}
				} else if directMap, ok := latenciesRaw.(map[string]float64); ok {
					latenciesMap = directMap
				}
			}

			if latenciesMap != nil && len(latenciesMap) > 0 {
				// Calculate average from individual peer latencies
				totalLatency := float64(0)
				peerCount := 0

				for _, latency := range latenciesMap {
					// Skip unrealistic latency values (> 200ms, < 1ms) - filter out high outliers
					if latency > 1.0 && latency < 200.0 {
						totalLatency += latency
						peerCount++
					}
				}

				if peerCount > 0 && !agentHasLatency {
					avgLatency := totalLatency / float64(peerCount)
					metrics["latency"] = fmt.Sprintf("%.1f ms", avgLatency)
					log.Printf("🔧 Gateway calculated latency: %.1f ms", avgLatency)
				} else if agentHasLatency {
					log.Printf("🚫 Skipping latency calculation - Agent has formatted value")
				}
			}
		}
	}

	return metrics
}

// formatBytes converts bytes to human-readable format
func (g *Gateway) formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// formatBytesPerSecond formats bytes per second in human readable format
func formatBytesPerSecond(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B/s", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB/s", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// calculateThroughputRate calculates throughput rate from current and historical data
func (g *Gateway) calculateThroughputRate(currentRxBytes, currentTxBytes uint64) string {
	const agentKey = "vpn-total" // Use single key for all VPN traffic
	currentTime := time.Now()

	g.throughputMutex.Lock()
	defer g.throughputMutex.Unlock()

	// Get previous data
	previousData, exists := g.throughputHistory[agentKey]
	if !exists {
		// First measurement - store current values and return 0
		g.throughputHistory[agentKey] = &ThroughputData{
			TotalRxBytes: currentRxBytes,
			TotalTxBytes: currentTxBytes,
			Timestamp:    currentTime,
		}
		return "0 B/s"
	}

	// Calculate time difference
	timeDelta := currentTime.Sub(previousData.Timestamp).Seconds()
	if timeDelta < 1.0 {
		// Too short interval, return previous rate or 0
		return "0 B/s"
	}

	// Calculate byte differences
	rxDelta := int64(currentRxBytes) - int64(previousData.TotalRxBytes)
	txDelta := int64(currentTxBytes) - int64(previousData.TotalTxBytes)

	// Handle counter resets (should be rare)
	if rxDelta < 0 {
		rxDelta = 0
	}
	if txDelta < 0 {
		txDelta = 0
	}

	// Calculate total throughput rate (RX + TX bytes per second)
	totalDelta := rxDelta + txDelta
	throughputBytesPerSecond := float64(totalDelta) / timeDelta

	// Update stored data for next calculation
	g.throughputHistory[agentKey] = &ThroughputData{
		TotalRxBytes: currentRxBytes,
		TotalTxBytes: currentTxBytes,
		Timestamp:    currentTime,
	}

	// Format as human readable rate
	return formatBytesPerSecond(int64(throughputBytesPerSecond))
}

// validateJWTToken validates JWT token
func (g *Gateway) validateJWTToken(token string) bool {
	// TODO: Implement proper JWT validation
	return token != "" // For now, accept any non-empty token
}
