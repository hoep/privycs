package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleWebSocket handles incoming WebSocket connections from agents
func (g *Gateway) HandleWebSocket(w http.ResponseWriter, r *http.Request) {

	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}
	defer conn.Close()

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
		// Only unregister agent if it hasn't been active recently
		// This prevents removing agents that are reconnecting frequently

		// Check if agent was active in the last 30 seconds
		if time.Since(agent.LastHeartbeat) > 30*time.Second {
			g.UnregisterAgent(agent.ID)
		} else {
		}
		agent.Close()
	}()

	// Set read deadline to prevent hanging connections (24 hours to match nginx proxy timeout)
	agent.Conn.SetReadDeadline(time.Now().Add(24 * time.Hour))

	for {
		var msg GatewayMessage

		// Reset read deadline for each message (24 hours to match nginx proxy timeout)
		agent.Conn.SetReadDeadline(time.Now().Add(24 * time.Hour))

		err := agent.Conn.ReadJSON(&msg)
		if err != nil {

			// Check if it's a timeout error
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}

			// Check for expected close errors
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNormalClosure) {
				log.Printf("WebSocket unexpected close from agent %s: %v", agent.ID, err)
			} else {
				log.Printf("WebSocket normal close from agent %s: %v", agent.ID, err)
			}
			break
		}

		// Received message from agent

		// Process message based on type
		g.processAgentMessage(agent, msg)

		// Update last heartbeat time
		agent.LastHeartbeat = time.Now()
	}
}

// getMapKeys returns the keys of a map[string]interface{} for debugging
func getMapKeys(m map[string]interface{}) []string {
	if m == nil {
		return []string{}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// processAgentMessage routes messages to appropriate handlers
func (g *Gateway) processAgentMessage(agent *AgentConnection, msg GatewayMessage) {
	switch msg.Type {
	case MessageTypeAuth:
		logger.Debug("Processing auth message from agent %s", agent.ID)
		g.handleAgentAuth(agent, msg)
	case MessageTypeMetrics:
		logger.Debug("Processing metrics message from agent %s with data keys: %v", agent.ID, getMapKeys(msg.Data))
		g.handleAgentMetrics(agent, msg)
	case MessageTypeHeartbeat:
		logger.Debug("Processing heartbeat message from agent %s", agent.ID)
		g.handleAgentHeartbeat(agent, msg)
	case MessageTypeResponse:
		g.handleAgentCommandResponse(agent, msg)
	case MessageTypeStatus:
		g.handleAgentStatus(agent, msg)
	case MessageTypeLog:
		g.handleAgentLog(agent, msg)
	case MessageTypeWireGuardSync:

		g.handleWireGuardSync(agent, msg)
	case MessageTypePeerTraffic:

		g.handlePeerTraffic(agent, msg)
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
	
	// Enhanced authentication logging
	logger.Info("Agent authenticated successfully: %s from %s", agent.ID, agent.Location)
	logger.Debug("Agent %s authentication completed with token validation", agent.ID)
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
	
	// If authentication successful, send log level configuration
	if success {
		g.sendLogLevelConfig(agent)
	}
}

// sendLogLevelConfig sends current log level configuration to agent
func (g *Gateway) sendLogLevelConfig(agent *AgentConnection) {
	configMsg := GatewayMessage{
		Type:      MessageTypeConfig,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"log_level":    g.config.LogLevel,
			"enable_debug": g.config.EnableDebug,
		},
	}
	
	logger.Debug("Sending log level config to agent %s: level=%s, debug=%v", 
		agent.ID, g.config.LogLevel, g.config.EnableDebug)
	
	if err := agent.Conn.WriteJSON(configMsg); err != nil {
		logger.Error("Failed to send log level config to agent %s: %v", agent.ID, err)
	}
}

// handleAgentMetrics processes VPN metrics from agents (NOT system metrics)
func (g *Gateway) handleAgentMetrics(agent *AgentConnection, msg GatewayMessage) {
	if !agent.Authenticated {
		log.Printf("Unauthenticated metrics from %s", agent.RemoteAddr)
		return
	}

	// Check message type
	metricType, _ := msg.Data["metric_type"].(string)


	// Handle new consolidated agent_metrics structure
	if metricType == "agent_metrics" {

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
	if vpnRaw, hasVpnKey := msg.Data["vpn"]; hasVpnKey {
		if vpnData, exists := vpnRaw.(map[string]interface{}); exists {
			// Extract summary data for Frontend
			if summary, summaryExists := vpnData["summary"].(map[string]interface{}); summaryExists {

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
				if interfacesRaw, interfacesKeyExist := vpnData["interfaces"]; interfacesKeyExist {
					if interfaces, interfacesExist := interfacesRaw.([]interface{}); interfacesExist {
						frontendMessage["vpn_interfaces"] = interfaces
					} else {
					}
				} else {
				}

				// Forward to all browser clients
				g.forwardConsolidatedMetricsToFrontend(agent.ID, frontendMessage)
			}
		} else {
		}
	} else {
	}

	// REMOVED: Redundant second VPN metrics forwarding that was causing duplicate agent_metrics messages
	// First message (frontendMessage) already contains complete VPN data with vpn_interfaces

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
			log.Printf("Failed to send consolidated metrics to browser client: %v", err)
		} else {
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

// handlePeerTraffic processes peer traffic metrics from agents
func (g *Gateway) handlePeerTraffic(agent *AgentConnection, msg GatewayMessage) {
	// Extract peer traffic data from message
	interfaceName, _ := msg.Data["interface_name"].(string)
	peerPublicKey, _ := msg.Data["peer_public_key"].(string)
	rxBytes, _ := msg.Data["rx_bytes"].(float64)
	txBytes, _ := msg.Data["tx_bytes"].(float64)
	connectedIP, _ := msg.Data["connected_ip"].(string)
	isConnected, _ := msg.Data["is_connected"].(bool)
	timestamp, _ := msg.Data["timestamp"].(float64)

	if interfaceName == "" || peerPublicKey == "" {
		log.Printf("Invalid peer traffic data from agent %s: missing interface or peer key", agent.ID)
		return
	}

	// Parse last handshake if present
	var lastHandshake *time.Time
	if lastHandshakeData := msg.Data["last_handshake"]; lastHandshakeData != nil {
		if lhStr, ok := lastHandshakeData.(string); ok {
			if parsed, err := time.Parse(time.RFC3339, lhStr); err == nil {
				lastHandshake = &parsed
			}
		}
	}

	// Store peer traffic metrics in database
	if err := g.dbManager.StorePeerTrafficMetrics(
		agent.ID,
		interfaceName,
		peerPublicKey,
		int64(rxBytes),
		int64(txBytes),
		connectedIP,
		lastHandshake,
		isConnected,
		time.Unix(int64(timestamp), 0),
	); err != nil {
		logger.Error("Failed to store peer traffic metrics for agent %s: %v", agent.ID, err)
	} else {
		// State change event logging - only log when connection status changes
		peerKey := fmt.Sprintf("%s@%s", peerPublicKey, interfaceName)
		
		g.peerStatesMutex.Lock()
		lastState, exists := g.peerConnectionStates[peerKey]
		
		// Only log if state changed or first time seeing this peer
		if !exists || lastState != isConnected {
			g.peerConnectionStates[peerKey] = isConnected
			g.peerStatesMutex.Unlock()
			
			// Create fake allowedIPs for logging (we don't have this data in traffic metrics)
			allowedIPs := "unknown"
			endpoint := connectedIP
			
			if isConnected {
				logger.LogPeerConnected(peerPublicKey, allowedIPs, endpoint, interfaceName)
			} else {
				// For disconnected peers, we don't have last seen time from traffic metrics
				// Use current time as approximate last seen
				logger.LogPeerDisconnected(peerPublicKey, "handshake timeout", interfaceName, time.Now().Add(-3*time.Minute))
			}
		} else {
			g.peerStatesMutex.Unlock()
		}
		
		logger.Debug("Stored peer traffic metrics: %s/%s RX=%d TX=%d IP=%s Connected=%t", 
			interfaceName, peerPublicKey[:8], int64(rxBytes), int64(txBytes), connectedIP, isConnected)
	}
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

	return false
}

// getMetricValue returns Agent's formatted value if available, otherwise returns fallback
func getMetricValue(vpnData map[string]interface{}, key string, fallback interface{}) interface{} {

	// First check root level
	if value, exists := vpnData[key]; exists && value != nil {
		// Skip null/nil values
		if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
			log.Printf("Found '%s' at root level: %s", key, strVal)
			return value
		}
	}

	// Check nested under "data" key
	if dataMap, ok := vpnData["data"].(map[string]interface{}); ok {
		log.Printf("Checking data level for '%s'", key)
		log.Printf("Available keys in dataMap: %v", func() []string {
			keys := []string{}
			for k := range dataMap {
				keys = append(keys, k)
			}
			return keys
		}())
		if value, exists := dataMap[key]; exists && value != nil {
			// Skip null/nil values
			if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
				log.Printf("Found '%s' at data level: %s", key, strVal)
				return value
			}
		}

		// Check double-nested under "data.data" key (Agent wraps in extra data layer)
		if innerDataMap, ok := dataMap["data"].(map[string]interface{}); ok {
			log.Printf("Checking data.data level for '%s'", key)
			if value, exists := innerDataMap[key]; exists && value != nil {
				// Skip null/nil values
				if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
					log.Printf("Found '%s' at data.data level: %s", key, strVal)
					return value
				}
			}
		}
	}

	log.Printf("Could not find valid '%s', using fallback: %v", key, fallback)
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

	log.Printf("Agent formatted values check: latency=%v, packet_loss=%v, throughput=%v", agentHasLatency, agentHasPacketLoss, agentHasThroughput)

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
					log.Printf("Gateway calculated throughput: %s", throughputRate)
				} else {
					log.Printf("Skipping throughput calculation - Agent has formatted value")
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
					log.Printf("Gateway calculated packet_loss: %.1f%%", avgLoss)
				} else if agentHasPacketLoss {
					log.Printf("Skipping packet_loss calculation - Agent has formatted value")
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
					log.Printf("Gateway calculated latency: %.1f ms", avgLatency)
				} else if agentHasLatency {
					log.Printf("Skipping latency calculation - Agent has formatted value")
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

// handleWireGuardSync processes encrypted WireGuard interface sync from agent
func (g *Gateway) handleWireGuardSync(agent *AgentConnection, msg GatewayMessage) {
	// Convert message data to InterfaceSyncPayload
	payloadData, err := convertToInterfaceSyncPayload(msg.Data)
	if err != nil {
		log.Printf("ERROR: Failed to parse WireGuard sync payload from agent %s: %v", agent.ID, err)
		return
	}

	// Validate agent ID matches
	if payloadData.AgentID != agent.ID {
		log.Printf("ERROR: Agent ID mismatch in WireGuard sync - expected %s, got %s", agent.ID, payloadData.AgentID)
		return
	}

	// Store encrypted interface data in database
	if err := g.storeEncryptedInterface(payloadData); err != nil {
		log.Printf("ERROR: Failed to store encrypted WireGuard interface from agent %s: %v", agent.ID, err)
		return
	}

	log.Printf("SUCCESS: Stored encrypted WireGuard interface %s from agent %s with %d peers", 
		payloadData.InterfaceName, agent.ID, len(payloadData.Peers))
}

// convertToInterfaceSyncPayload converts map data to InterfaceSyncPayload struct
func convertToInterfaceSyncPayload(data map[string]interface{}) (InterfaceSyncPayload, error) {
	// Use JSON marshaling/unmarshaling for type conversion
	jsonData, err := json.Marshal(data)
	if err != nil {
		return InterfaceSyncPayload{}, fmt.Errorf("failed to marshal data: %w", err)
	}

	var payload InterfaceSyncPayload
	if err := json.Unmarshal(jsonData, &payload); err != nil {
		return InterfaceSyncPayload{}, fmt.Errorf("failed to unmarshal to InterfaceSyncPayload: %w", err)
	}

	return payload, nil
}

// storeEncryptedInterface stores interface with encrypted keys in database
func (g *Gateway) storeEncryptedInterface(payload InterfaceSyncPayload) error {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return fmt.Errorf("database manager not available")
	}

	db := g.dbManager.GetDB()

	// Begin transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Upsert interface with encrypted private key
	var interfaceID int
	err = tx.QueryRow(`
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, listen_port, private_key_encrypted,
			public_key, address, dns, mtu, pre_up, post_up, pre_down, post_down,
			config_file_path, config_file_mtime, status, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		ON CONFLICT (agent_id, interface_name) DO UPDATE SET
			interface_type = EXCLUDED.interface_type,
			listen_port = EXCLUDED.listen_port,
			private_key_encrypted = EXCLUDED.private_key_encrypted,
			public_key = EXCLUDED.public_key,
			address = EXCLUDED.address,
			dns = EXCLUDED.dns,
			mtu = EXCLUDED.mtu,
			pre_up = EXCLUDED.pre_up,
			post_up = EXCLUDED.post_up,
			pre_down = EXCLUDED.pre_down,
			post_down = EXCLUDED.post_down,
			config_file_path = EXCLUDED.config_file_path,
			config_file_mtime = EXCLUDED.config_file_mtime,
			status = EXCLUDED.status,
			updated_at = EXCLUDED.updated_at
		RETURNING id`,
		payload.AgentID, payload.InterfaceName, payload.InterfaceType,
		payload.ListenPort, payload.PrivateKeyEncrypted, payload.PublicKey,
		strings.Join(payload.Address, ","), strings.Join(payload.DNS, ","),
		payload.MTU, payload.PreUp, payload.PostUp, payload.PreDown, payload.PostDown,
		payload.ConfigFilePath, payload.ConfigFileMTime, payload.Status, time.Now(),
	).Scan(&interfaceID)

	if err != nil {
		return fmt.Errorf("failed to save interface: %w", err)
	}

	// Delete existing peers for this interface
	_, err = tx.Exec("DELETE FROM wireguard_peers WHERE interface_id = $1", interfaceID)
	if err != nil {
		return fmt.Errorf("failed to delete existing peers: %w", err)
	}

	// Insert peers with encrypted preshared keys
	for _, peer := range payload.Peers {
		_, err = tx.Exec(`
			INSERT INTO wireguard_peers (
				interface_id, public_key, peer_name, preshared_key_encrypted,
				endpoint, allowed_ips, persistent_keepalive, peer_type,
				last_handshake, rx_bytes, tx_bytes, is_connected, latency_ms,
				created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
			interfaceID, peer.PublicKey, peer.PeerName, peer.PresharedKeyEncrypted,
			peer.Endpoint, strings.Join(peer.AllowedIPs, ","), peer.PersistentKeepalive,
			peer.PeerType, peer.LastHandshake, peer.RxBytes, peer.TxBytes,
			peer.IsConnected, peer.LatencyMs, time.Now(), time.Now(),
		)
		if err != nil {
			return fmt.Errorf("failed to save peer %s: %w", peer.PublicKey, err)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// validateJWTToken validates JWT token
func (g *Gateway) validateJWTToken(token string) bool {
	// TODO: Implement proper JWT validation
	return token != "" // For now, accept any non-empty token
}

// Helper function to get keys from a map for debugging
func getKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
