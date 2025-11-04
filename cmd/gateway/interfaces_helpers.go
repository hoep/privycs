package main

import (
	"fmt"
	"strings"
	"time"
)

// buildWireGuardConfig builds WireGuard .conf file content
// NOTE: This will be replaced with InterfaceConfigGenerator integration in Phase 3
func (g *Gateway) buildWireGuardConfig(req InterfaceCreateRequest) string {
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

	return config.String()
}

// sendCommandWithTimeout sends command to agent and waits for response
func (g *Gateway) sendCommandWithTimeout(agent *AgentConnection, msg GatewayMessage, timeout time.Duration) (*GatewayMessage, error) {
	// Create response channel
	responseChan := make(chan *GatewayMessage, 1)

	// Register response handler
	g.pendingCommandsMutex.Lock()
	if g.pendingCommands == nil {
		g.pendingCommands = make(map[string]chan *GatewayMessage)
	}
	g.pendingCommands[msg.RequestID] = responseChan
	g.pendingCommandsMutex.Unlock()

	// Cleanup on exit
	defer func() {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, msg.RequestID)
		g.pendingCommandsMutex.Unlock()
		close(responseChan)
	}()

	// Send command
	if err := agent.Conn.WriteJSON(msg); err != nil {
		return nil, fmt.Errorf("failed to send command: %w", err)
	}

	// Wait for response with timeout
	select {
	case response := <-responseChan:
		return response, nil
	case <-time.After(timeout):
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
