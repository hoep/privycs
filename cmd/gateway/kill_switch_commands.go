package main

import (
	"context"
	"log"
	"strconv"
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
	command := NewCommand(
		CommandTypeKillSwitchEnable,
		CommandPayload{
			"interface_id":        strconv.Itoa(config.InterfaceID),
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
		getAgentIDForInterface(config.InterfaceID),
		claims.UserID,
		claims.Email,
	)

	// command.InterfaceID = &config.InterfaceID // Skip - Command uses UUID but interface uses int ID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch enable command: %v", err)
		return false
	}

	return true
}

// sendKillSwitchDisableCommand sends disable command to agent via WebSocket
func (g *Gateway) sendKillSwitchDisableCommand(
	ctx context.Context,
	config *KillSwitchConfig,
	claims *JWTClaims,
) bool {
	command := NewCommand(
		CommandTypeKillSwitchDisable,
		CommandPayload{
			"interface_id": strconv.Itoa(config.InterfaceID),
		},
		getAgentIDForInterface(config.InterfaceID),
		claims.UserID,
		claims.Email,
	)

	// command.InterfaceID = &config.InterfaceID // Skip - Command uses UUID but interface uses int ID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch disable command: %v", err)
		return false
	}

	return true
}

// sendKillSwitchUpdateCommand sends update command to agent via WebSocket
func (g *Gateway) sendKillSwitchUpdateCommand(
	ctx context.Context,
	config *KillSwitchConfig,
	claims *JWTClaims,
) bool {
	command := NewCommand(
		CommandTypeKillSwitchUpdate,
		CommandPayload{
			"interface_id":        strconv.Itoa(config.InterfaceID),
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
		getAgentIDForInterface(config.InterfaceID),
		claims.UserID,
		claims.Email,
	)

	// command.InterfaceID = &config.InterfaceID // Skip - Command uses UUID but interface uses int ID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch update command: %v", err)
		return false
	}

	return true
}

// getAgentIDForInterface returns agent ID for interface
func getAgentIDForInterface(interfaceID int) string {
	// TODO: Implement proper agent-interface mapping lookup
	// For now, use broadcast target
	return ""
}
