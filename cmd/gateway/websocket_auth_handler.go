package main

import (
	"log"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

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

	// If authentication successful, send log level configuration after a small delay
	// to ensure agent's message handler is ready
	if success {
		go func() {
			time.Sleep(100 * time.Millisecond)
			g.sendLogLevelConfig(agent)
		}()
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

// validateJWTToken validates JWT token
func (g *Gateway) validateJWTToken(token string) bool {
	// TODO: Implement proper JWT validation
	return token != "" // For now, accept any non-empty token
}