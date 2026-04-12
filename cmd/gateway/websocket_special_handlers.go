package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handleAgentHeartbeat updates agent heartbeat
func (g *Gateway) handleAgentHeartbeat(agent *AgentConnection, msg GatewayMessage) {
	agent.UpdateHeartbeat()

	// Update health monitor with agent last seen
	if g.healthMonitor != nil {
		g.healthMonitor.UpdateAgentLastSeen(agent.ID, agent.Hostname)
	}

	// Send heartbeat response
	response := GatewayMessage{
		Type:      MessageTypeHeartbeat,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"status": "alive",
		},
	}
	if err := agent.SendMessage(response); err != nil {
		log.Printf("Warning: Failed to send heartbeat response to agent %s: %v", agent.ID, err)
	}
}

// handleAgentCommandResponse processes command responses from agents
func (g *Gateway) handleAgentCommandResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID := msg.RequestID
	if requestID == "" {
		log.Printf("WARNING: Command response from %s missing request_id", agent.ID)
		return
	}

	log.Printf("Command response from %s for request %s: success=%v",
		agent.ID, requestID, msg.Data["success"])

	// Check if this is an interface control command first
	g.interfaceCommandsMutex.RLock()
	interfaceCmd, isInterfaceCmd := g.interfaceCommands[requestID]
	g.interfaceCommandsMutex.RUnlock()

	if isInterfaceCmd {
		// Process interface control command response
		g.handleInterfaceCommandResponse(interfaceCmd, msg)

		// Remove from pending interface commands
		g.interfaceCommandsMutex.Lock()
		delete(g.interfaceCommands, requestID)
		g.interfaceCommandsMutex.Unlock()
		return
	}

	// Check if this is a peer control command
	g.peerCommandsMutex.RLock()
	peerCmd, isPeerCmd := g.peerCommands[requestID]
	g.peerCommandsMutex.RUnlock()

	if isPeerCmd {
		// Process peer control command response
		g.handlePeerCommandResponse(peerCmd, msg)

		// Remove from pending peer commands
		g.peerCommandsMutex.Lock()
		delete(g.peerCommands, requestID)
		g.peerCommandsMutex.Unlock()
		return
	}

	// Find pending command channel (legacy/generic commands)
	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	pendingCount := len(g.pendingCommands)
	pendingKeys := make([]string, 0, len(g.pendingCommands))
	for k := range g.pendingCommands {
		pendingKeys = append(pendingKeys, k)
	}
	g.pendingCommandsMutex.RUnlock()

	log.Printf("[DEBUG] Looking for pendingCommand requestID=%s, exists=%v, totalPending=%d", requestID, exists, pendingCount)
	if !exists {
		log.Printf("WARNING: No pending command found for request %s from agent %s. Pending keys: %v", requestID, agent.ID, pendingKeys)
		return
	}

	// Send response to waiting goroutine (non-blocking)
	select {
	case responseChan <- &msg:
		logger.Debug("Command response delivered for request %s", requestID)
	default:
		log.Printf("WARNING: Response channel full or closed for request %s", requestID)
	}
}

// handleInterfaceCommandResponse processes interface control command responses
func (g *Gateway) handleInterfaceCommandResponse(cmd *InterfaceCommandContext, msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	errorMsg := ""
	if errData, ok := msg.Data["error"].(string); ok {
		errorMsg = errData
	}

	// Update database with actual result
	var newStatus string
	if success {
		switch cmd.CommandType {
		case "start":
			newStatus = "active"
		case "stop":
			newStatus = "inactive"
		case "restart":
			newStatus = "active" // restart ends with interface active
		}

		_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
			UPDATE wireguard_interfaces
			SET status = $1, updated_at = NOW()
			WHERE id = $2
		`, newStatus, cmd.InterfaceID)

		if err != nil {
			log.Printf("[ERROR] Failed to update interface status after %s: %v", cmd.CommandType, err)
		} else {
			log.Printf("[INFO] gateway: Interface %s status updated to %s after successful %s",
				cmd.InterfaceName, newStatus, cmd.CommandType)
		}
	} else {
		log.Printf("[ERROR] gateway: Interface %s %s command failed: %s",
			cmd.InterfaceName, cmd.CommandType, errorMsg)
	}

	// Send response to ResponseChan if exists
	if cmd.ResponseChan != nil {
		select {
		case cmd.ResponseChan <- &CommandResponse{
			Success: success,
			Error:   errorMsg,
			Result:  msg.Data["result"],
		}:
		default:
			// Channel closed or full, ignore
		}
	}
}

// handleAgentStatus processes status updates from agents
func (g *Gateway) handleAgentStatus(agent *AgentConnection, msg GatewayMessage) {
	log.Printf("Status update from %s: %v", agent.ID, msg.Data)
	// TODO: Store status in cache for real-time dashboard
}

// handleAgentLog is now implemented in websocket_log_handler.go
// with full structured logging support

// handlePeerTraffic processes peer traffic metrics from agents
func (g *Gateway) handlePeerTraffic(agent *AgentConnection, msg GatewayMessage) {
	// Update health monitor with VPN metrics received
	if g.healthMonitor != nil {
		g.healthMonitor.UpdateMetricsLastSeen(agent.ID, agent.Hostname)
	}

	// Extract peer traffic data from message
	interfaceName, _ := msg.Data["interface_name"].(string)
	peerPublicKey, _ := msg.Data["peer_public_key"].(string)
	rxBytes, _ := msg.Data["rx_bytes"].(float64)
	txBytes, _ := msg.Data["tx_bytes"].(float64)
	connectedIP, _ := msg.Data["connected_ip"].(string)
	isConnected, _ := msg.Data["is_connected"].(bool)
	timestamp, _ := msg.Data["timestamp"].(float64)

	if interfaceName == "" || peerPublicKey == "" {
		log.Printf("Invalid peer traffic data from agent %s: missing interface or peer key", agent.ID)
		return
	}

	// Parse last handshake if present
	var lastHandshake *time.Time
	if lastHandshakeData := msg.Data["last_handshake"]; lastHandshakeData != nil {
		if lhStr, ok := lastHandshakeData.(string); ok {
			if parsed, err := time.Parse(time.RFC3339, lhStr); err == nil {
				lastHandshake = &parsed
			}
		}
	}

	// Store peer traffic metrics via batcher for efficient writes under high load
	if g.metricsBatcher != nil {
		trafficData := &PeerTrafficData{
			AgentID:       agent.ID,
			InterfaceName: interfaceName,
			PeerPublicKey: peerPublicKey,
			RxBytes:       int64(rxBytes),
			TxBytes:       int64(txBytes),
			ConnectedIP:   connectedIP,
			LastHandshake: lastHandshake,
			IsConnected:   isConnected,
			Timestamp:     time.Unix(int64(timestamp), 0),
		}
		g.metricsBatcher.AddPeerTraffic(trafficData)
	} else {
		// Fallback to synchronous write if batcher not available
		if err := g.dbManager.StorePeerTrafficMetrics(
			agent.ID,
			interfaceName,
			peerPublicKey,
			int64(rxBytes),
			int64(txBytes),
			connectedIP,
			lastHandshake,
			isConnected,
			time.Unix(int64(timestamp), 0),
		); err != nil {
			logger.Error("Failed to store peer traffic metrics for agent %s: %v", agent.ID, err)
			return
		}
	}

	// State change tracking for in-memory cache only
	// NOTE: peer_connected/peer_disconnected events are handled by handlePeerConnected()
	// which receives authoritative events from the WireGuard Kernel Monitor.
	// This handler only updates in-memory state for traffic metrics continuity.
	peerKey := fmt.Sprintf("%s@%s", peerPublicKey, interfaceName)

	g.peerStatesMutex.Lock()
	lastState, exists := g.peerConnectionStates[peerKey]

	// Update in-memory state if changed (for traffic metrics tracking only)
	if !exists || lastState != isConnected {
		g.peerConnectionStates[peerKey] = isConnected
		log.Printf("[DEBUG] Peer traffic state updated: peer=%s, state=%t (no broadcast - kernel monitor is authoritative)",
			peerPublicKey[:8], isConnected)
	}
	g.peerStatesMutex.Unlock()

	logger.Debug("Stored peer traffic metrics: %s/%s RX=%d TX=%d IP=%s Connected=%t",
		interfaceName, peerPublicKey[:8], int64(rxBytes), int64(txBytes), connectedIP, isConnected)
}

// handlePeerCommandResponse processes peer control command responses
func (g *Gateway) handlePeerCommandResponse(cmd *PeerCommandContext, msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	errorMsg := ""
	if errData, ok := msg.Data["error"].(string); ok {
		errorMsg = errData
	}

	if success {
		// Agent successfully executed the command
		switch cmd.CommandType {
		case "delete":
			// TWO-PHASE COMMIT PHASE 2: Agent successfully removed peer from config
			// NOW complete deletion by removing from database
			_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
				DELETE FROM wireguard_peers WHERE id = $1 AND pending_deletion = true
			`, cmd.PeerID)

			if err != nil {
				log.Printf("[ERROR] gateway: PHASE 2 FAILED - Cannot delete peer %d from database after agent success: %v",
					cmd.PeerID, err)
			} else {
				log.Printf("[INFO] gateway: PHASE 2 COMPLETE - Peer %d (public_key=%s) deleted from database after agent confirmation",
					cmd.PeerID, cmd.PublicKey[:12])
				log.Printf("[INFO] gateway: PEER_DELETED | peer_id=%d, public_key=%s, interface=%s, agent=%s, user=%s",
					cmd.PeerID, cmd.PublicKey[:12], cmd.InterfaceName, cmd.AgentID, cmd.UserEmail)

				// Log to system activity
				g.LogPeerDeleted(cmd.UserEmail, cmd.UserEmail, fmt.Sprintf("%d", cmd.PeerID), cmd.PublicKey[:12], cmd.InterfaceName)
			}

		case "delete_overlay":
			// TWO-PHASE COMMIT PHASE 2: Agent successfully deleted namespace and cleaned up resources
			// NOW complete deletion by removing overlay provider peer from database
			_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
				DELETE FROM wireguard_peers WHERE id = $1 AND pending_deletion = true
			`, cmd.PeerID)

			if err != nil {
				log.Printf("[ERROR] gateway: PHASE 2 FAILED - Cannot delete overlay provider peer %d from database after agent success: %v",
					cmd.PeerID, err)
			} else {
				log.Printf("[INFO] gateway: PHASE 2 COMPLETE - Overlay provider peer %d deleted from database after agent namespace cleanup confirmation",
					cmd.PeerID)
				log.Printf("[INFO] gateway: OVERLAY_PEER_DELETED | peer_id=%d, interface=%s, agent=%s, user=%s",
					cmd.PeerID, cmd.InterfaceName, cmd.AgentID, cmd.UserEmail)

				// Log to system activity
				g.LogPeerDeleted(cmd.UserEmail, cmd.UserEmail, fmt.Sprintf("%d", cmd.PeerID), "overlay-provider", cmd.InterfaceName)
			}

		case "rename_overlay":
			// TWO-PHASE COMMIT PHASE 2: Agent successfully renamed namespace and config
			// NOW update database with new peer_name and network_namespace
			if cmd.ExtraData == nil {
				log.Printf("[ERROR] gateway: PHASE 2 FAILED - Missing ExtraData for rename_overlay peer %d", cmd.PeerID)
				break
			}

			newPeerName, _ := cmd.ExtraData["new_peer_name"].(string)
			oldPeerName, _ := cmd.ExtraData["old_peer_name"].(string)

			if newPeerName == "" {
				log.Printf("[ERROR] gateway: PHASE 2 FAILED - Missing new_peer_name in ExtraData for peer %d", cmd.PeerID)
				break
			}

			newNamespace := fmt.Sprintf("ns-%s", newPeerName)

			_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
				UPDATE wireguard_peers
				SET peer_name = $1, network_namespace = $2, pending_rename = false, is_active = true, updated_at = NOW()
				WHERE id = $3 AND pending_rename = true
			`, newPeerName, newNamespace, cmd.PeerID)

			if err != nil {
				log.Printf("[ERROR] gateway: PHASE 2 FAILED - Cannot update peer_name for peer %d from '%s' to '%s': %v",
					cmd.PeerID, oldPeerName, newPeerName, err)
			} else {
				log.Printf("[INFO] gateway: PHASE 2 COMPLETE - Overlay peer %d renamed from '%s' to '%s' after agent confirmation",
					cmd.PeerID, oldPeerName, newPeerName)
				log.Printf("[INFO] gateway: OVERLAY_PEER_RENAMED | peer_id=%d, old_name=%s, new_name=%s, agent=%s, user=%s",
					cmd.PeerID, oldPeerName, newPeerName, cmd.AgentID, cmd.UserEmail)
			}

		case "add":
			// Agent successfully added peer to config file
			// Confirm in_config_file=true (was set optimistically, now confirmed)
			log.Printf("[INFO] gateway: PEER_ADDED confirmed by agent | peer_id=%d, public_key=%s, interface=%s",
				cmd.PeerID, cmd.PublicKey[:12], cmd.InterfaceName)
			log.Printf("[INFO] gateway: PEER_ADDED | peer_id=%d, public_key=%s, interface=%s, agent=%s, user=%s",
				cmd.PeerID, cmd.PublicKey[:12], cmd.InterfaceName, cmd.AgentID, cmd.UserEmail)

			// Log to system activity
			g.LogPeerCreated(cmd.UserEmail, cmd.UserEmail, fmt.Sprintf("%d", cmd.PeerID), cmd.PublicKey[:12], cmd.InterfaceName, map[string]interface{}{
				"agent_id": cmd.AgentID,
			})

		case "update":
			log.Printf("[INFO] gateway: PEER_UPDATED | peer_id=%d, public_key=%s, interface=%s, agent=%s, user=%s",
				cmd.PeerID, cmd.PublicKey[:12], cmd.InterfaceName, cmd.AgentID, cmd.UserEmail)

			// Log to system activity
			g.LogPeerUpdated(cmd.UserEmail, cmd.UserEmail, fmt.Sprintf("%d", cmd.PeerID), cmd.PublicKey[:12], cmd.InterfaceName, map[string]interface{}{
				"agent_id": cmd.AgentID,
			})
		}
	} else {
		// Agent failed to execute the command
		log.Printf("[ERROR] gateway: Peer %s command failed for peer %d on interface %s: %s",
			cmd.CommandType, cmd.PeerID, cmd.InterfaceName, errorMsg)

		// Handle failure-specific rollback
		switch cmd.CommandType {
		case "delete":
			// TWO-PHASE COMMIT ROLLBACK: Agent failed to remove peer from config
			// Revert pending_deletion flag to restore peer
			_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
				UPDATE wireguard_peers
				SET pending_deletion = false, in_config_file = true
				WHERE id = $1
			`, cmd.PeerID)

			if err != nil {
				log.Printf("[CRITICAL] gateway: Failed to rollback pending_deletion for peer %d: %v - MANUAL INTERVENTION REQUIRED",
					cmd.PeerID, err)
			} else {
				log.Printf("[INFO] gateway: Rollback successful - peer %d pending_deletion reverted to false",
					cmd.PeerID)
			}

		case "delete_overlay":
			// TWO-PHASE COMMIT ROLLBACK: Agent failed to cleanup namespace
			// Revert pending_deletion flag to restore overlay provider peer
			_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
				UPDATE wireguard_peers
				SET pending_deletion = false, is_active = true
				WHERE id = $1
			`, cmd.PeerID)

			if err != nil {
				log.Printf("[CRITICAL] gateway: Failed to rollback pending_deletion for overlay provider peer %d: %v - MANUAL INTERVENTION REQUIRED",
					cmd.PeerID, err)
			} else {
				log.Printf("[INFO] gateway: Rollback successful - overlay provider peer %d pending_deletion reverted to false, namespace cleanup failed: %s",
					cmd.PeerID, errorMsg)
			}

		case "rename_overlay":
			// TWO-PHASE COMMIT ROLLBACK: Agent failed to rename namespace/config
			// Revert pending_rename flag
			_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
				UPDATE wireguard_peers
				SET pending_rename = false, is_active = true
				WHERE id = $1
			`, cmd.PeerID)

			if err != nil {
				log.Printf("[CRITICAL] gateway: Failed to rollback pending_rename for overlay provider peer %d: %v - MANUAL INTERVENTION REQUIRED",
					cmd.PeerID, err)
			} else {
				oldPeerName := ""
				newPeerName := ""
				if cmd.ExtraData != nil {
					oldPeerName, _ = cmd.ExtraData["old_peer_name"].(string)
					newPeerName, _ = cmd.ExtraData["new_peer_name"].(string)
				}
				log.Printf("[INFO] gateway: Rollback successful - overlay peer %d pending_rename reverted to false, rename from '%s' to '%s' failed: %s",
					cmd.PeerID, oldPeerName, newPeerName, errorMsg)
			}

		case "add":
			// Agent failed to add peer to config file
			// Revert optimistic in_config_file=true update
			_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
				UPDATE wireguard_peers
				SET in_config_file = false
				WHERE id = $1
			`, cmd.PeerID)

			if err != nil {
				log.Printf("[ERROR] gateway: Failed to revert in_config_file for peer %d: %v",
					cmd.PeerID, err)
			} else {
				log.Printf("[INFO] gateway: Reverted in_config_file=false for peer %d after agent failure: %s",
					cmd.PeerID, errorMsg)
			}
		}
	}
}
