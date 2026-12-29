package main

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// SendCommandAndWait sends a command to an agent and waits for the response
// This is a public wrapper around sendCommandWithTimeout for synchronous agent commands
func (g *Gateway) SendCommandAndWait(agentID string, command string, args map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	// Get agent connection
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return nil, fmt.Errorf("agent %s not connected: %w", agentID, ErrAgentNotFound)
	}

	// Create unique request ID
	requestID := uuid.New().String()

	// Build command message
	msg := GatewayMessage{
		Type:      "command",
		RequestID: requestID,
		Data: map[string]interface{}{
			"command": command,
			"args":    args,
		},
	}

	// Send and wait for response
	response, err := g.sendCommandWithTimeout(agent, msg, timeout)
	if err != nil {
		return nil, err
	}

	// Extract result from response
	if response.Data == nil {
		return nil, fmt.Errorf("empty response from agent")
	}

	// response.Data is already a map[string]interface{}
	result := response.Data

	// Check for errors in response
	if success, ok := result["success"].(bool); ok && !success {
		if errMsg, ok := result["error"].(string); ok {
			return nil, fmt.Errorf("agent command failed: %w", siteCommandError(errMsg))
		}
		return nil, fmt.Errorf("agent command failed without error message")
	}

	return result, nil
}

// GenerateWireGuardKeypair requests the agent to generate WireGuard keys
// Returns: private_key, public_key, preshared_key
func (g *Gateway) GenerateWireGuardKeypair(agentID string) (privateKey, publicKey, presharedKey string, err error) {
	// Send command to agent with 30 second timeout
	result, err := g.SendCommandAndWait(agentID, "generate_wireguard_keypair", map[string]interface{}{}, 30*time.Second)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to generate keypair: %w", err)
	}

	// Extract keys from result
	resultData, ok := result["result"].(map[string]interface{})
	if !ok {
		return "", "", "", fmt.Errorf("invalid result format")
	}

	privateKey, ok = resultData["private_key"].(string)
	if !ok || privateKey == "" {
		return "", "", "", fmt.Errorf("missing or invalid private_key in response")
	}

	publicKey, ok = resultData["public_key"].(string)
	if !ok || publicKey == "" {
		return "", "", "", fmt.Errorf("missing or invalid public_key in response")
	}

	presharedKey, ok = resultData["preshared_key"].(string)
	if !ok || presharedKey == "" {
		return "", "", "", fmt.Errorf("missing or invalid preshared_key in response")
	}

	return privateKey, publicKey, presharedKey, nil
}
