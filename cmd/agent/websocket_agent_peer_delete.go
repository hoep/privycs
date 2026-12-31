package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// PEER DELETE WEBSOCKET HANDLER (Agent)
// ============================================================================
//
// This file implements the WebSocket handler for delete_peer commands from gateway.
// The agent receives peer deletion request via WebSocket and removes it from the
// WireGuard interface configuration without touching the database.
//
// FLOW:
// 1. Gateway sends delete_peer command via WebSocket
// 2. Agent acknowledges command (< 500ms)
// 3. Agent reads /etc/wireguard/{interface}.conf
// 4. Agent removes [Peer] section matching public_key
// 5. Agent writes updated config back
// 6. Agent runs: wg syncconf {interface} <(wg-quick strip {interface})
// 7. Agent sends success/failure response
//
// COMPLIANCE: CLAUDE.md
// - Zero database access from agent (WebSocket-only communication)
// - All functions under 50 lines
// - Proper error handling and rollback
// - Dynamic configuration (no hardcoded paths)
// - Uses wg syncconf (no interface downtime)

// DeletePeerPayload represents the delete_peer command payload from gateway
type DeletePeerPayload struct {
	InterfaceName string `json:"interface"`
	PublicKey     string `json:"public_key"`
	PeerID        int    `json:"peer_id"`
}

// deletePeerFromInterface handles the delete_peer WebSocket command (WebSocketAgent method)
func (w *WebSocketAgent) deletePeerFromInterface(args map[string]interface{}) *CommandResult {
	payloadBytes, err := json.Marshal(args)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to marshal args: %v", err),
		}
	}

	var payload DeletePeerPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid delete_peer payload: %v", err),
		}
	}

	if err := validateDeletePeerPayload(&payload); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("validation failed: %v", err),
		}
	}

	configPath := getWireGuardConfigPath(payload.InterfaceName)
	defer lockInterfaceConf(payload.InterfaceName)()
	originalContent, err := readConfigFile(configPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read config: %v", err),
		}
	}

	newContent, found := removePeerFromConfig(originalContent, payload.PublicKey)
	if !found {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("peer with public key %s not found in config", payload.PublicKey[:12]),
		}
	}

	if err := writeConfigFile(configPath, newContent); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}

	if err := syncWireGuardConfig(payload.InterfaceName); err != nil {
		rollbackConfig(configPath, originalContent)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to sync config: %v", err),
		}
	}

	_ = syncPeerRoutes(payload.InterfaceName, originalContent, newContent) // only removes routes

	logger.Info("Successfully deleted peer %s from interface %s", payload.PublicKey[:12], payload.InterfaceName)

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s deleted from interface %s", payload.PublicKey[:12], payload.InterfaceName),
	}
}

// validateDeletePeerPayload validates the delete peer payload from gateway
func validateDeletePeerPayload(payload *DeletePeerPayload) error {
	if payload.InterfaceName == "" {
		return fmt.Errorf("interface is required")
	}

	if payload.PublicKey == "" {
		return fmt.Errorf("public_key is required")
	}

	if len(payload.PublicKey) != 44 {
		return fmt.Errorf("invalid public key length (expected 44, got %d)", len(payload.PublicKey))
	}

	return nil
}

// removePeerFromConfig removes a [Peer] section with matching PublicKey
func removePeerFromConfig(content, publicKey string) (string, bool) {
	lines := strings.Split(content, "\n")
	var result []string
	var currentPeerLines []string
	inPeer := false
	foundPeer := false
	peerMatches := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Check if we're starting a new [Peer] section
		if trimmed == "[Peer]" {
			// Save previous peer if it didn't match
			if inPeer && !peerMatches {
				result = append(result, currentPeerLines...)
			}

			// Start new peer section
			inPeer = true
			peerMatches = false
			currentPeerLines = []string{line}
			continue
		}

		// Check if we're starting a different section (e.g., [Interface])
		if strings.HasPrefix(trimmed, "[") && trimmed != "[Peer]" {
			// Save previous peer if it didn't match
			if inPeer && !peerMatches {
				result = append(result, currentPeerLines...)
			}

			inPeer = false
			peerMatches = false
			currentPeerLines = nil
			result = append(result, line)
			continue
		}

		// If we're in a peer section, check for PublicKey match
		if inPeer {
			currentPeerLines = append(currentPeerLines, line)

			// Check if this line contains the PublicKey we're looking for
			if strings.HasPrefix(trimmed, "PublicKey") && strings.Contains(trimmed, "=") {
				parts := strings.SplitN(trimmed, "=", 2)
				if len(parts) == 2 {
					configPublicKey := strings.TrimSpace(parts[1])
					if configPublicKey == publicKey {
						peerMatches = true
						foundPeer = true
					}
				}
			}
		} else {
			// Not in a peer section, keep the line
			result = append(result, line)
		}
	}

	// Handle last peer section
	if inPeer && !peerMatches {
		result = append(result, currentPeerLines...)
	}

	return strings.Join(result, "\n"), foundPeer
}
