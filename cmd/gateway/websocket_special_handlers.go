package main

import (
	"fmt"
	"log"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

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
	requestID := msg.RequestID
	if requestID == "" {
		log.Printf("WARNING: Command response from %s missing request_id", agent.ID)
		return
	}

	log.Printf("Command response from %s for request %s: success=%v",
		agent.ID, requestID, msg.Data["success"])

	// Find pending command channel
	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		log.Printf("WARNING: No pending command found for request %s from agent %s", requestID, agent.ID)
		return
	}

	// Send response to waiting goroutine (non-blocking)
	select {
	case responseChan <- &msg:
		logger.Debug("Command response delivered for request %s", requestID)
	default:
		log.Printf("WARNING: Response channel full or closed for request %s", requestID)
	}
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