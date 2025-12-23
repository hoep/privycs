package main

import (
	"log"
	"net"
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
	defer func() {
		if err := conn.Close(); err != nil {
			// Failed to close conn
		}
	}()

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

	// Start asynchronous message processor goroutine
	go g.processMessageQueue(agent)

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
	if err := agent.Conn.SetReadDeadline(time.Now().Add(24 * time.Hour)); err != nil {
		log.Printf("Warning: Failed to set initial read deadline for agent %s: %v", agent.ID, err)
	}

	for {
		var msg GatewayMessage

		// Reset read deadline for each message (24 hours to match nginx proxy timeout)
		if err := agent.Conn.SetReadDeadline(time.Now().Add(24 * time.Hour)); err != nil {
			log.Printf("Warning: Failed to set read deadline for agent %s: %v", agent.ID, err)
		}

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

		// Received message from agent - enqueue for async processing
		// Debug log for overlay_shield_metrics
		if msg.Type == "overlay_shield_metrics" {
			log.Printf("[DEBUG] Received overlay_shield_metrics message from agent %s, enqueueing...", agent.ID)
		}
		select {
		case agent.messageQueue <- msg:
			// Message enqueued successfully
			if msg.Type == "overlay_shield_metrics" {
				log.Printf("[DEBUG] overlay_shield_metrics successfully enqueued for agent %s", agent.ID)
			}
		default:
			// Queue full - log warning but don't block
			log.Printf("Warning: Message queue full for agent %s (buffer: 10000), dropping message type: %s", agent.ID, msg.Type)
		}

		// Update last heartbeat time
		agent.LastHeartbeat = time.Now()
	}
}

// sendCommandsToAgent sends queued commands to agent
func (g *Gateway) sendCommandsToAgent(agent *AgentConnection) {
	for cmd := range agent.commandChannel {
		// Debug: log ALL commands being sent (legacy and Enterprise C&C)
		if cmdName, ok := cmd.Data["command"].(string); ok {
			log.Printf("[DEBUG] Sending LEGACY command to agent %s: type=%s command=%s", agent.ID, cmd.Type, cmdName)
		} else if cmdType, ok := cmd.Data["command_type"].(string); ok {
			cmdID, _ := cmd.Data["command_id"].(string)
			log.Printf("[DEBUG] Sending Enterprise C&C command to agent %s: type=%s command_type=%s command_id=%s", agent.ID, cmd.Type, cmdType, cmdID)
		} else {
			log.Printf("[DEBUG] Sending command to agent %s: type=%s Data=%+v", agent.ID, cmd.Type, cmd.Data)
		}
		// Use thread-safe SendMessage instead of direct WriteJSON
		if err := agent.SendMessage(cmd); err != nil {
			log.Printf("Failed to send command to agent %s: %v", agent.ID, err)
			break
		} else {
			log.Printf("[DEBUG] Command sent successfully to agent %s", agent.ID)
		}
	}
}

// processMessageQueue processes incoming messages from agent asynchronously
// This prevents blocking the WebSocket read loop during message processing
func (g *Gateway) processMessageQueue(agent *AgentConnection) {
	for msg := range agent.messageQueue {
		// Debug log for overlay_shield_metrics
		if msg.Type == "overlay_shield_metrics" {
			log.Printf("[QUEUE] Processing overlay_shield_metrics from queue for agent %s", agent.ID)
		}
		// Process message based on type (non-blocking)
		g.processAgentMessage(agent, msg)
		if msg.Type == "overlay_shield_metrics" {
			log.Printf("[QUEUE] Finished processing overlay_shield_metrics for agent %s", agent.ID)
		}
	}
	log.Printf("Message queue processor stopped for agent %s", agent.ID)
}

// monitorAgentHeartbeat monitors agent heartbeat and removes dead connections
func (g *Gateway) monitorAgentHeartbeat(agent *AgentConnection) {
	ticker := time.NewTicker(g.config.HeartbeatInterval)
	defer ticker.Stop()

	for range ticker.C {
		if !agent.IsAlive(g.config.HeartbeatInterval * 3) {
			log.Printf("Agent %s heartbeat timeout", agent.ID)
			// Use thread-safe Close() instead of direct Conn.Close()
			agent.Close()
			break
		}
	}
}
