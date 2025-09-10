package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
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

// handleAgentMetrics processes metrics from agents
func (g *Gateway) handleAgentMetrics(agent *AgentConnection, msg GatewayMessage) {
	if !agent.Authenticated {
		log.Printf("Unauthenticated metrics from %s", agent.RemoteAddr)
		return
	}

	msg.AgentID = agent.ID
	agent.AddMetric(msg)
	
	// Write to database when buffer is full
	if len(agent.MetricsBuffer) >= g.config.MetricsWriteBuffer {
		metrics := agent.GetAndClearMetrics()
		g.flushMetrics(agent.ID, metrics)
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

// validateJWTToken validates JWT token
func (g *Gateway) validateJWTToken(token string) bool {
	// TODO: Implement proper JWT validation
	return token != "" // For now, accept any non-empty token
}