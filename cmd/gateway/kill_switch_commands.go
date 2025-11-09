package main

import (
	"context"
	"fmt"
	"log"
)

// ============================================================================
// KILL SWITCH WEBSOCKET COMMANDS
// ============================================================================
//
// This file handles sending kill switch commands to agents via WebSocket.
//
// COMPLIANCE: CLAUDE.md
// - WebSocket-only agent communication
// - Comprehensive error handling
// - Separated from handlers for Clean Architecture compliance

// sendKillSwitchEnableCommand sends enable command to agent via WebSocket
func (g *Gateway) sendKillSwitchEnableCommand(
	ctx context.Context,
	config *KillSwitchConfig,
	claims *JWTClaims,
) bool {
	// Get agent ID and interface name from interface
	agentID, interfaceName, err := g.getAgentAndInterfaceName(ctx, config.InterfaceID)
	if err != nil {
		log.Printf("[ERROR] Failed to get agent/interface info for interface %d: %v", config.InterfaceID, err)
		return false
	}

	command := NewCommand(
		CommandTypeKillSwitchEnable,
		CommandPayload{
			"interface_id":        interfaceName, // Use interface_name (e.g., "wgMobile1") not numeric ID
			"mode":                string(config.Mode),
			"allow_lan":           config.AllowLAN,
			"allow_loopback":      config.AllowLoopback,
			"allowed_subnets":     config.AllowedSubnets,
			"blocked_subnets":     config.BlockedSubnets,
			"allowed_ports":       config.AllowedPorts,
			"blocked_ports":       config.BlockedPorts,
			"dns_servers":         config.DNSServers,
			"dns_leak_protection": config.DNSLeakProtection,
			"leak_protection":     config.LeakProtection,
			"ipv6_protection":     config.IPv6Protection,
			"webrtc_protection":   config.WebRTCProtection,
		},
		agentID,
		claims.UserID,
		claims.Email,
	)

	// command.InterfaceID = &config.InterfaceID // Skip - Command uses UUID but interface uses int ID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch enable command: %v", err)
		return false
	}

	// Send command to agent via WebSocket
	g.agentsMutex.RLock()
	agent, ok := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !ok {
		log.Printf("[ERROR] Agent %s not connected, command queued in database", agentID)
		return false
	}

	// Create WebSocket message with separate payload field
	wsMessage := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command_id":   command.ID.String(),
			"command_type": string(command.CommandType),
			"payload": map[string]interface{}{
				"interface_id":        interfaceName,
				"mode":                string(config.Mode),
				"allow_lan":           config.AllowLAN,
				"allow_loopback":      config.AllowLoopback,
				"allowed_subnets":     config.AllowedSubnets,
				"blocked_subnets":     config.BlockedSubnets,
				"allowed_ports":       config.AllowedPorts,
				"blocked_ports":       config.BlockedPorts,
				"dns_servers":         config.DNSServers,
				"dns_leak_protection": config.DNSLeakProtection,
				"leak_protection":     config.LeakProtection,
				"ipv6_protection":     config.IPv6Protection,
				"webrtc_protection":   config.WebRTCProtection,
			},
		},
	}

	if err := agent.SendCommand(wsMessage); err != nil {
		log.Printf("[ERROR] Failed to send kill switch enable command via WebSocket to agent %s: %v", agentID, err)
		return false
	}

	log.Printf("[DEBUG] Kill switch enable command sent via WebSocket to agent %s: command_id=%s interface=%s", agentID, command.ID, interfaceName)
	return true
}

// sendKillSwitchDisableCommand sends disable command to agent via WebSocket
func (g *Gateway) sendKillSwitchDisableCommand(
	ctx context.Context,
	config *KillSwitchConfig,
	claims *JWTClaims,
) bool {
	// Get agent ID and interface name from interface
	agentID, interfaceName, err := g.getAgentAndInterfaceName(ctx, config.InterfaceID)
	if err != nil {
		log.Printf("[ERROR] Failed to get agent/interface info for interface %d: %v", config.InterfaceID, err)
		return false
	}

	command := NewCommand(
		CommandTypeKillSwitchDisable,
		CommandPayload{
			"interface_id": interfaceName, // Use interface_name not numeric ID
		},
		agentID,
		claims.UserID,
		claims.Email,
	)

	// command.InterfaceID = &config.InterfaceID // Skip - Command uses UUID but interface uses int ID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch disable command: %v", err)
		return false
	}

	// Send command to agent via WebSocket
	g.agentsMutex.RLock()
	agent, ok := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !ok {
		log.Printf("[ERROR] Agent %s not connected, command queued in database", agentID)
		return false
	}

	// Create WebSocket message with separate payload field
	wsMessage := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command_id":   command.ID.String(),
			"command_type": string(command.CommandType),
			"payload": map[string]interface{}{
				"interface_id": interfaceName,
			},
		},
	}

	if err := agent.SendCommand(wsMessage); err != nil {
		log.Printf("[ERROR] Failed to send kill switch disable command via WebSocket to agent %s: %v", agentID, err)
		return false
	}

	log.Printf("[DEBUG] Kill switch disable command sent via WebSocket to agent %s: command_id=%s interface=%s", agentID, command.ID, interfaceName)
	return true
}

// sendKillSwitchUpdateCommand sends update command to agent via WebSocket
func (g *Gateway) sendKillSwitchUpdateCommand(
	ctx context.Context,
	config *KillSwitchConfig,
	claims *JWTClaims,
) bool {
	// Get agent ID and interface name from interface
	agentID, interfaceName, err := g.getAgentAndInterfaceName(ctx, config.InterfaceID)
	if err != nil {
		log.Printf("[ERROR] Failed to get agent/interface info for interface %d: %v", config.InterfaceID, err)
		return false
	}

	command := NewCommand(
		CommandTypeKillSwitchUpdate,
		CommandPayload{
			"interface_id":        interfaceName, // Use interface_name not numeric ID
			"mode":                string(config.Mode),
			"allow_lan":           config.AllowLAN,
			"allow_loopback":      config.AllowLoopback,
			"allowed_subnets":     config.AllowedSubnets,
			"blocked_subnets":     config.BlockedSubnets,
			"allowed_ports":       config.AllowedPorts,
			"blocked_ports":       config.BlockedPorts,
			"dns_servers":         config.DNSServers,
			"dns_leak_protection": config.DNSLeakProtection,
			"leak_protection":     config.LeakProtection,
			"ipv6_protection":     config.IPv6Protection,
			"webrtc_protection":   config.WebRTCProtection,
		},
		agentID,
		claims.UserID,
		claims.Email,
	)

	// command.InterfaceID = &config.InterfaceID // Skip - Command uses UUID but interface uses int ID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch update command: %v", err)
		return false
	}

	// Send command to agent via WebSocket
	g.agentsMutex.RLock()
	agent, ok := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !ok {
		log.Printf("[ERROR] Agent %s not connected, command queued in database", agentID)
		return false
	}

	// Create WebSocket message with separate payload field
	wsMessage := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command_id":   command.ID.String(),
			"command_type": string(command.CommandType),
			"payload": map[string]interface{}{
				"interface_id":        interfaceName,
				"mode":                string(config.Mode),
				"allow_lan":           config.AllowLAN,
				"allow_loopback":      config.AllowLoopback,
				"allowed_subnets":     config.AllowedSubnets,
				"blocked_subnets":     config.BlockedSubnets,
				"allowed_ports":       config.AllowedPorts,
				"blocked_ports":       config.BlockedPorts,
				"dns_servers":         config.DNSServers,
				"dns_leak_protection": config.DNSLeakProtection,
				"leak_protection":     config.LeakProtection,
				"ipv6_protection":     config.IPv6Protection,
				"webrtc_protection":   config.WebRTCProtection,
			},
		},
	}

	if err := agent.SendCommand(wsMessage); err != nil {
		log.Printf("[ERROR] Failed to send kill switch update command via WebSocket to agent %s: %v", agentID, err)
		return false
	}

	log.Printf("[DEBUG] Kill switch update command sent via WebSocket to agent %s: command_id=%s interface=%s", agentID, command.ID, interfaceName)
	return true
}

// getAgentIDForInterface returns agent ID for interface from database
func (g *Gateway) getAgentIDForInterface(ctx context.Context, interfaceID int) (string, error) {
	var agentID string
	query := `SELECT agent_id FROM wireguard_interfaces WHERE id = $1`

	err := g.dbManager.GetDB().QueryRowContext(ctx, query, interfaceID).Scan(&agentID)
	if err != nil {
		return "", fmt.Errorf("failed to get agent_id for interface %d: %w", interfaceID, err)
	}

	if agentID == "" {
		return "", fmt.Errorf("no agent_id found for interface %d", interfaceID)
	}

	log.Printf("[DEBUG] Agent ID for interface %d: %s", interfaceID, agentID)
	return agentID, nil
}

// getAgentAndInterfaceName returns both agent ID and interface name from database
func (g *Gateway) getAgentAndInterfaceName(ctx context.Context, interfaceID int) (string, string, error) {
	var agentID, interfaceName string
	query := `SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1`

	err := g.dbManager.GetDB().QueryRowContext(ctx, query, interfaceID).Scan(&agentID, &interfaceName)
	if err != nil {
		return "", "", fmt.Errorf("failed to get agent_id and interface_name for interface %d: %w", interfaceID, err)
	}

	if agentID == "" || interfaceName == "" {
		return "", "", fmt.Errorf("no agent_id or interface_name found for interface %d", interfaceID)
	}

	log.Printf("[DEBUG] Interface %d: agent_id=%s, interface_name=%s", interfaceID, agentID, interfaceName)
	return agentID, interfaceName, nil
}
