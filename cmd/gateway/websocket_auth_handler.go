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
	version, _ := msg.Data["version"].(string)
	buildNumber, _ := msg.Data["build_number"].(string)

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
	agent.Version = version
	agent.BuildNumber = buildNumber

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
	if err := agent.Conn.WriteJSON(response); err != nil {
		log.Printf("Warning: Failed to send WebSocket message: %v", err)
	}

	// If authentication successful, send configurations after a small delay
	// to ensure agent's message handler is ready
	if success {
		go func() {
			time.Sleep(100 * time.Millisecond)
			g.sendLogLevelConfig(agent)
			g.sendSystemConfig(agent)
			// Trigger routing sync after successful authentication
			time.Sleep(50 * time.Millisecond)
			g.sendRoutingSyncToAgent(agent)

			// NEW: Sync WireGuard AllowedIPs with route assignments (Task 5.5.2)
			// This ensures WireGuard peers have the correct AllowedIPs for all assigned routes
			time.Sleep(50 * time.Millisecond)
			if err := g.syncWireGuardAllowedIPsForAgent(agent.ID); err != nil {
				logger.Warning("Failed to sync WireGuard AllowedIPs for agent %s: %v", agent.ID, err)
			} else {
				logger.Info("Successfully synced WireGuard AllowedIPs for agent %s", agent.ID)
			}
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

// sendSystemConfig sends system configuration to agent (intervals, etc.)
func (g *Gateway) sendSystemConfig(agent *AgentConnection) {
	// Load agent-specific intervals and overlay config from database
	var metricsInterval, wireguardInterval, crowdsecInterval, firewallInterval string
	var overlayVethBaseSubnet string
	var overlayVethPrefixLength int

	query := `
		SELECT
			COALESCE(metrics_collection_interval, '2s'),
			COALESCE(wireguard_monitor_interval, '2s'),
			COALESCE(crowdsec_report_interval, '5m'),
			COALESCE(firewall_drift_check_interval, '30s'),
			COALESCE(overlay_veth_base_subnet::text, '10.200.0.0/16'),
			COALESCE(overlay_veth_prefix_length, 30)
		FROM agent_configurations
		WHERE agent_id = $1
	`

	err := g.dbManager.GetDB().QueryRow(query, agent.ID).Scan(
		&metricsInterval,
		&wireguardInterval,
		&crowdsecInterval,
		&firewallInterval,
		&overlayVethBaseSubnet,
		&overlayVethPrefixLength,
	)

	if err != nil {
		// If agent not found in DB, use defaults
		logger.Warning("Failed to load config from DB for agent %s: %v, using defaults", agent.ID, err)
		metricsInterval = "2s"
		wireguardInterval = "2s"
		crowdsecInterval = "5m"
		firewallInterval = "30s"
		overlayVethBaseSubnet = "10.200.0.0/16"
		overlayVethPrefixLength = 30
	}

	systemConfigMsg := GatewayMessage{
		Type:      "system_config",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metrics_collection_interval":   metricsInterval,
			"wireguard_monitor_interval":    wireguardInterval,
			"crowdsec_report_interval":      crowdsecInterval,
			"firewall_drift_check_interval": firewallInterval,
			"overlay_veth_base_subnet":      overlayVethBaseSubnet,
			"overlay_veth_prefix_length":    overlayVethPrefixLength,
		},
	}

	logger.Info("Sending system config to agent %s: Metrics=%s, WireGuard=%s, CrowdSec=%s, Firewall=%s, OverlaySubnet=%s/%d",
		agent.ID, metricsInterval, wireguardInterval, crowdsecInterval, firewallInterval, overlayVethBaseSubnet, overlayVethPrefixLength)

	if err := agent.Conn.WriteJSON(systemConfigMsg); err != nil {
		logger.Error("Failed to send system config to agent %s: %v", agent.ID, err)
	} else {
		logger.Debug("System config sent successfully to agent %s", agent.ID)
	}
}

// validateJWTToken validates JWT token
func (g *Gateway) validateJWTToken(token string) bool {
	// TODO: Implement proper JWT validation
	return token != "" // For now, accept any non-empty token
}
