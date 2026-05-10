package main

import (
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/config"
)

// buildWireGuardConfig builds WireGuard .conf file content using InterfaceConfigGenerator
// with Role+Mode awareness for all 9 combinations
func (g *Gateway) buildWireGuardConfig(req InterfaceCreateRequest) string {
	// Convert API request to domain entity using bridge adapter
	vpnInterface, peers, err := convertToVPNInterface(req)
	if err != nil {
		logger.Error("Failed to convert API request to domain entity: %v", err)
		// Fall back to legacy config generation on error
		return g.buildLegacyWireGuardConfig(req)
	}

	// Create InterfaceConfigGenerator with default external interface detector
	generator := config.NewInterfaceConfigGenerator(nil)

	// Generate Role+Mode aware configuration
	wgConfig, err := generator.GenerateInterfaceConfig(vpnInterface)
	if err != nil {
		logger.Error("Failed to generate WireGuard config: %v", err)
		// Fall back to legacy config generation on error
		return g.buildLegacyWireGuardConfig(req)
	}

	// Convert peers from domain to WireGuard config format
	for _, peer := range peers {
		wgPeer := config.WireGuardPeer{
			PublicKey:           peer.PublicKey,
			PresharedKey:        peer.PresharedKey,
			AllowedIPs:          config.ConvertIPNetsToStrings(peer.AllowedIPs),
			PersistentKeepalive: config.FormatKeepalive(peer.PersistentKeepalive),
		}

		if peer.Endpoint != nil {
			wgPeer.Endpoint = peer.Endpoint.String()
		}

		wgConfig.Peers = append(wgConfig.Peers, wgPeer)
	}

	// Generate final config string
	configContent := generator.GenerateWireGuardConfig(wgConfig)

	logger.Info("Generated Role+Mode aware WireGuard config for interface %s (Role: %s, Mode: %s)",
		req.InterfaceName, req.InterfaceRole, req.InterfaceMode)

	return configContent
}

// buildLegacyWireGuardConfig builds WireGuard .conf file content using legacy string-based generation
// This is used as a fallback when Role+Mode aware generation fails
func (g *Gateway) buildLegacyWireGuardConfig(req InterfaceCreateRequest) string {
	var config strings.Builder

	config.WriteString("[Interface]\n")
	config.WriteString(fmt.Sprintf("Address = %s\n", strings.Join(req.Address, ", ")))
	config.WriteString(fmt.Sprintf("ListenPort = %d\n", req.ListenPort))

	if len(req.DNS) > 0 {
		config.WriteString(fmt.Sprintf("DNS = %s\n", strings.Join(req.DNS, ", ")))
	}

	if req.MTU > 0 {
		config.WriteString(fmt.Sprintf("MTU = %d\n", req.MTU))
	}

	// AmneziaWG obfuscation in the legacy fallback path. Mirrors the
	// modern path (writeInterfaceNetworkFields in config_parser.go) so
	// switching to legacy never loses the obfuscation fields.
	if req.ObfuscationEnabled && req.ObfuscationConfig != nil {
		config.WriteString(req.ObfuscationConfig.RenderInterfaceFields())
	}

	if req.PreUp != "" {
		config.WriteString(fmt.Sprintf("PreUp = %s\n", req.PreUp))
	}
	if req.PostUp != "" {
		config.WriteString(fmt.Sprintf("PostUp = %s\n", req.PostUp))
	}
	if req.PreDown != "" {
		config.WriteString(fmt.Sprintf("PreDown = %s\n", req.PreDown))
	}
	if req.PostDown != "" {
		config.WriteString(fmt.Sprintf("PostDown = %s\n", req.PostDown))
	}

	// Add peers
	for _, peer := range req.Peers {
		config.WriteString("\n[Peer]\n")
		config.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))

		if peer.PresharedKey != "" {
			config.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
		}

		if len(peer.AllowedIPs) > 0 {
			config.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(peer.AllowedIPs, ", ")))
		}

		if peer.Endpoint != "" {
			config.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
		}

		if peer.PersistentKeepalive != nil && *peer.PersistentKeepalive > 0 {
			config.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", *peer.PersistentKeepalive))
		}
	}

	logger.Warning("Using legacy config generation as fallback for interface %s", req.InterfaceName)
	return config.String()
}

// sendCommandWithTimeout sends command to agent and waits for response
func (g *Gateway) sendCommandWithTimeout(agent *AgentConnection, msg GatewayMessage, timeout time.Duration) (*GatewayMessage, error) {
	// Extract command name for logging
	cmdName, _ := msg.Data["command"].(string)
	logger.Debug("sendCommandWithTimeout: Starting for agent %s, command=%s, requestID=%s", agent.ID, cmdName, msg.RequestID)

	// Create response channel
	responseChan := make(chan *GatewayMessage, 1)

	// Register response handler
	g.pendingCommandsMutex.Lock()
	if g.pendingCommands == nil {
		g.pendingCommands = make(map[string]chan *GatewayMessage)
	}
	g.pendingCommands[msg.RequestID] = responseChan
	g.pendingCommandsMutex.Unlock()
	logger.Debug("sendCommandWithTimeout: Registered response channel for requestID=%s", msg.RequestID)

	// Cleanup on exit
	defer func() {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, msg.RequestID)
		g.pendingCommandsMutex.Unlock()
		close(responseChan)
		logger.Debug("sendCommandWithTimeout: Cleaned up response channel for requestID=%s", msg.RequestID)
	}()

	// Send command using SendMessage for thread-safe write (uses writeMutex)
	logger.Debug("sendCommandWithTimeout: Calling agent.SendMessage for agent %s, msgType=%s", agent.ID, msg.Type)
	if err := agent.SendMessage(msg); err != nil {
		logger.Error("sendCommandWithTimeout: SendMessage failed for agent %s: %v", agent.ID, err)
		return nil, fmt.Errorf("failed to send command: %w", err)
	}
	logger.Debug("sendCommandWithTimeout: SendMessage succeeded for agent %s, waiting for response...", agent.ID)

	// Wait for response with timeout
	select {
	case response := <-responseChan:
		logger.Debug("sendCommandWithTimeout: Received response for requestID=%s, success=%v", msg.RequestID, response.Data["success"])
		return response, nil
	case <-time.After(timeout):
		logger.Error("sendCommandWithTimeout: Timeout after %v for agent %s, command=%s, requestID=%s", timeout, agent.ID, cmdName, msg.RequestID)
		return nil, fmt.Errorf("command timeout after %v", timeout)
	}
}

// GetAgentByID returns agent connection by agent ID
func (g *Gateway) GetAgentByID(agentID string) *AgentConnection {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	for _, agent := range g.agents {
		if agent.ID == agentID {
			return agent
		}
	}
	return nil
}
