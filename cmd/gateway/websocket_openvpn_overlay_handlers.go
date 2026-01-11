package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
)

// ============================================================================
// WebSocket OpenVPN Overlay Namespace Handlers
// ============================================================================
// These handlers process messages from agents about OpenVPN overlay exits
// running in network namespaces. They update the database and broadcast
// status changes to connected frontend clients.

// OvpnOverlayExitStatusUpdate represents a status update for an exit
type OvpnOverlayExitStatusUpdate struct {
	ExitID        int    `json:"exit_id"`
	ExitName      string `json:"exit_name"`
	ProviderID    int    `json:"provider_id"`
	Status        string `json:"status"` // inactive, starting, active, error, stopping
	NamespaceUp   bool   `json:"namespace_up"`
	OpenVPNUp     bool   `json:"openvpn_up"`
	TunnelIP      string `json:"tunnel_ip,omitempty"`
	LatencyMs     int    `json:"latency_ms,omitempty"`
	BytesReceived int64  `json:"bytes_rx,omitempty"`
	BytesSent     int64  `json:"bytes_tx,omitempty"`
	LastError     string `json:"last_error,omitempty"`
	// Namespace info for connected count tracking
	Namespace     string `json:"namespace,omitempty"`
	VethHost      string `json:"veth_host,omitempty"`
	VethNamespace string `json:"veth_namespace,omitempty"`
	VethSubnet    string `json:"veth_subnet,omitempty"`
}

// OvpnOverlaySyncMessage represents a full state sync from agent
type OvpnOverlaySyncMessage struct {
	AgentID   string                        `json:"agent_id"`
	Exits     []OvpnOverlayExitStatusUpdate `json:"exits"`
	Timestamp time.Time                     `json:"timestamp"`
}

// handleOvpnOverlayStatusUpdate processes status updates for a single exit
// Only broadcasts to frontend when health status actually changes (prevents flapping notifications)
func (g *Gateway) handleOvpnOverlayStatusUpdate(agent *AgentConnection, msg GatewayMessage) {
	var statusUpdate OvpnOverlayExitStatusUpdate

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &statusUpdate); err != nil {
		log.Printf("ERROR: Failed to unmarshal OpenVPN overlay status update: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())

	// Get exit by ID or name
	var exitID int
	var previousHealthStatus string
	var previousIsActive bool

	if statusUpdate.ExitID > 0 {
		exitID = statusUpdate.ExitID
		// Get current status from DB to detect changes
		exit, err := exitRepo.GetByID(ctx, exitID)
		if err == nil {
			previousHealthStatus = string(exit.HealthStatus)
			previousIsActive = exit.IsActive
		}
	} else if statusUpdate.ExitName != "" {
		// Try to find by namespace name
		exit, err := exitRepo.GetByNamespace(ctx, "ns-ovpn-"+statusUpdate.ExitName)
		if err != nil {
			log.Printf("WARN: OpenVPN overlay exit not found: %s on agent %s", statusUpdate.ExitName, agent.ID)
			return
		}
		exitID = exit.ID
		previousHealthStatus = string(exit.HealthStatus)
		previousIsActive = exit.IsActive
	} else {
		log.Printf("ERROR: OpenVPN overlay status update missing exit_id or exit_name")
		return
	}

	// Update health status based on reported status
	healthStatus := mapOvpnStatusToHealth(statusUpdate.Status, statusUpdate.NamespaceUp, statusUpdate.OpenVPNUp)
	newHealthStatusStr := string(healthStatus)

	// Update health metrics
	if err := exitRepo.UpdateHealth(ctx, exitID, statusUpdate.LatencyMs, healthStatus); err != nil {
		log.Printf("ERROR: Failed to update OpenVPN overlay exit health: %v", err)
	}

	// Update traffic stats if provided
	if statusUpdate.BytesReceived > 0 || statusUpdate.BytesSent > 0 {
		if err := exitRepo.UpdateTrafficStats(ctx, exitID, statusUpdate.BytesReceived, statusUpdate.BytesSent); err != nil {
			log.Printf("ERROR: Failed to update OpenVPN overlay exit traffic stats: %v", err)
		}
	}

	// Update tunnel IP if provided
	if statusUpdate.TunnelIP != "" {
		if err := exitRepo.SetTunnelIP(ctx, exitID, statusUpdate.TunnelIP); err != nil {
			log.Printf("ERROR: Failed to update OpenVPN overlay exit tunnel IP: %v", err)
		}
	}

	// Update active status
	isActive := statusUpdate.Status == "active" && statusUpdate.NamespaceUp && statusUpdate.OpenVPNUp
	if err := exitRepo.SetActive(ctx, exitID, isActive); err != nil {
		log.Printf("ERROR: Failed to update OpenVPN overlay exit active status: %v", err)
	}

	// Only broadcast if health status or active status actually changed
	// This prevents flapping notifications in Live Activity
	healthChanged := previousHealthStatus != newHealthStatusStr
	activeChanged := previousIsActive != isActive

	if healthChanged || activeChanged {
		log.Printf("INFO: OpenVPN overlay exit %s STATE CHANGED: health %s->%s, active %v->%v",
			statusUpdate.ExitName, previousHealthStatus, newHealthStatusStr, previousIsActive, isActive)

		// Broadcast status update to frontend clients (only on actual state change)
		g.broadcastOvpnOverlayExitStatus(exitID, statusUpdate)
	}
	// Else: No state change, skip broadcast to prevent Live Activity spam
}

// handleOvpnOverlaySync processes full state sync from agent
func (g *Gateway) handleOvpnOverlaySync(agent *AgentConnection, msg GatewayMessage) {
	var syncMsg OvpnOverlaySyncMessage

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &syncMsg); err != nil {
		log.Printf("ERROR: Failed to unmarshal OpenVPN overlay sync: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())

	// Get all exits for this agent from database
	dbExits, err := exitRepo.GetByAgentID(ctx, agent.ID)
	if err != nil {
		log.Printf("ERROR: Failed to get OpenVPN overlay exits for agent %s: %v", agent.ID, err)
		return
	}

	// Create map of agent-reported exits
	agentExitMap := make(map[string]OvpnOverlayExitStatusUpdate)
	for _, exit := range syncMsg.Exits {
		agentExitMap[exit.ExitName] = exit
	}

	// Reconcile database with agent state
	for _, dbExit := range dbExits {
		if agentStatus, found := agentExitMap[dbExit.ExitName]; found {
			// Exit exists on agent - update status
			healthStatus := mapOvpnStatusToHealth(agentStatus.Status, agentStatus.NamespaceUp, agentStatus.OpenVPNUp)
			isActive := agentStatus.Status == "active" && agentStatus.NamespaceUp && agentStatus.OpenVPNUp

			if err := exitRepo.UpdateHealth(ctx, dbExit.ID, agentStatus.LatencyMs, healthStatus); err != nil {
				log.Printf("ERROR: Failed to sync exit %d health: %v", dbExit.ID, err)
			}
			if err := exitRepo.SetActive(ctx, dbExit.ID, isActive); err != nil {
				log.Printf("ERROR: Failed to sync exit %d active status: %v", dbExit.ID, err)
			}
			if agentStatus.TunnelIP != "" {
				if err := exitRepo.SetTunnelIP(ctx, dbExit.ID, agentStatus.TunnelIP); err != nil {
					log.Printf("ERROR: Failed to sync exit %d tunnel IP: %v", dbExit.ID, err)
				}
			}
			if agentStatus.BytesReceived > 0 || agentStatus.BytesSent > 0 {
				if err := exitRepo.UpdateTrafficStats(ctx, dbExit.ID, agentStatus.BytesReceived, agentStatus.BytesSent); err != nil {
					log.Printf("ERROR: Failed to sync exit %d traffic stats: %v", dbExit.ID, err)
				}
			}
			// Update namespace info for connected count tracking (requires namespace != '' for connected status)
			if isActive && agentStatus.Namespace != "" {
				if err := exitRepo.SetNamespace(ctx, dbExit.ID,
					agentStatus.Namespace, agentStatus.VethHost,
					agentStatus.VethNamespace, agentStatus.VethSubnet); err != nil {
					log.Printf("ERROR: Failed to sync exit %d namespace: %v", dbExit.ID, err)
				}
			} else if !isActive {
				// Clear namespace when exit is not active
				if err := exitRepo.ClearNamespace(ctx, dbExit.ID); err != nil {
					log.Printf("ERROR: Failed to clear exit %d namespace: %v", dbExit.ID, err)
				}
			}
		} else {
			// Exit not on agent - mark as inactive if it was active
			if dbExit.IsActive {
				log.Printf("INFO: OpenVPN overlay exit %s not found on agent, marking inactive", dbExit.ExitName)
				if err := exitRepo.SetActive(ctx, dbExit.ID, false); err != nil {
					log.Printf("ERROR: Failed to mark exit %d inactive: %v", dbExit.ID, err)
				}
				if err := exitRepo.UpdateHealth(ctx, dbExit.ID, 0, value_objects.Unknown); err != nil {
					log.Printf("ERROR: Failed to update exit %d health: %v", dbExit.ID, err)
				}
				// Clear namespace info when exit goes inactive
				if err := exitRepo.ClearNamespace(ctx, dbExit.ID); err != nil {
					log.Printf("ERROR: Failed to clear exit %d namespace: %v", dbExit.ID, err)
				}
			}
		}
	}

	log.Printf("INFO: OpenVPN overlay sync completed for agent %s: %d exits", agent.ID, len(syncMsg.Exits))

	// Broadcast full sync to frontend
	g.broadcastOvpnOverlayFullSync(agent.ID, syncMsg)
}

// handleOvpnOverlayActivated processes exit activation confirmation from agent
func (g *Gateway) handleOvpnOverlayActivated(agent *AgentConnection, msg GatewayMessage) {
	var activateResult struct {
		ExitID       int    `json:"exit_id"`
		ExitName     string `json:"exit_name"`
		Success      bool   `json:"success"`
		Namespace    string `json:"namespace,omitempty"`
		VethHost     string `json:"veth_host,omitempty"`
		VethNs       string `json:"veth_namespace,omitempty"`
		VethSubnet   string `json:"veth_subnet,omitempty"`
		TunnelIP     string `json:"tunnel_ip,omitempty"`
		Error        string `json:"error,omitempty"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &activateResult); err != nil {
		log.Printf("ERROR: Failed to unmarshal OpenVPN overlay activation result: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())

	if activateResult.Success {
		// Update namespace info
		if activateResult.Namespace != "" {
			if err := exitRepo.SetNamespace(ctx, activateResult.ExitID,
				activateResult.Namespace, activateResult.VethHost,
				activateResult.VethNs, activateResult.VethSubnet); err != nil {
				log.Printf("ERROR: Failed to update exit namespace info: %v", err)
			}
		}

		// Update tunnel IP
		if activateResult.TunnelIP != "" {
			if err := exitRepo.SetTunnelIP(ctx, activateResult.ExitID, activateResult.TunnelIP); err != nil {
				log.Printf("ERROR: Failed to update exit tunnel IP: %v", err)
			}
		}

		// Mark as active and healthy
		if err := exitRepo.SetActive(ctx, activateResult.ExitID, true); err != nil {
			log.Printf("ERROR: Failed to mark exit active: %v", err)
		}
		if err := exitRepo.UpdateHealth(ctx, activateResult.ExitID, 0, value_objects.Healthy); err != nil {
			log.Printf("ERROR: Failed to update exit health: %v", err)
		}

		log.Printf("INFO: OpenVPN overlay exit %s activated successfully on agent %s",
			activateResult.ExitName, agent.ID)
	} else {
		log.Printf("ERROR: OpenVPN overlay exit %s activation failed: %s",
			activateResult.ExitName, activateResult.Error)
	}

	// Broadcast activation result to frontend
	g.broadcastOvpnOverlayActivationResult(activateResult.ExitID, activateResult.ExitName,
		activateResult.Success, activateResult.Error)
}

// handleOvpnOverlayDeactivated processes exit deactivation confirmation from agent
func (g *Gateway) handleOvpnOverlayDeactivated(agent *AgentConnection, msg GatewayMessage) {
	var deactivateResult struct {
		ExitID   int    `json:"exit_id"`
		ExitName string `json:"exit_name"`
		Success  bool   `json:"success"`
		Error    string `json:"error,omitempty"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &deactivateResult); err != nil {
		log.Printf("ERROR: Failed to unmarshal OpenVPN overlay deactivation result: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())

	if deactivateResult.Success {
		// Clear namespace info
		if err := exitRepo.ClearNamespace(ctx, deactivateResult.ExitID); err != nil {
			log.Printf("ERROR: Failed to clear exit namespace info: %v", err)
		}

		// Mark as inactive
		if err := exitRepo.SetActive(ctx, deactivateResult.ExitID, false); err != nil {
			log.Printf("ERROR: Failed to mark exit inactive: %v", err)
		}

		log.Printf("INFO: OpenVPN overlay exit %s deactivated successfully on agent %s",
			deactivateResult.ExitName, agent.ID)
	} else {
		log.Printf("ERROR: OpenVPN overlay exit %s deactivation failed: %s",
			deactivateResult.ExitName, deactivateResult.Error)
	}

	// Broadcast deactivation result to frontend
	g.broadcastOvpnOverlayDeactivationResult(deactivateResult.ExitID, deactivateResult.ExitName,
		deactivateResult.Success, deactivateResult.Error)
}

// handleOvpnOverlayHealthCheck processes health check results from agent
func (g *Gateway) handleOvpnOverlayHealthCheck(agent *AgentConnection, msg GatewayMessage) {
	var healthResult struct {
		ExitID    int    `json:"exit_id"`
		ExitName  string `json:"exit_name"`
		Healthy   bool   `json:"healthy"`
		LatencyMs int    `json:"latency_ms"`
		Error     string `json:"error,omitempty"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &healthResult); err != nil {
		log.Printf("ERROR: Failed to unmarshal OpenVPN overlay health check result: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())

	var healthStatus value_objects.HealthStatus
	if healthResult.Healthy {
		healthStatus = value_objects.Healthy
	} else if healthResult.Error != "" {
		healthStatus = value_objects.Unreachable
	} else {
		healthStatus = value_objects.Degraded
	}

	if err := exitRepo.UpdateHealth(ctx, healthResult.ExitID, healthResult.LatencyMs, healthStatus); err != nil {
		log.Printf("ERROR: Failed to update exit health: %v", err)
	}

	log.Printf("INFO: OpenVPN overlay exit %s health check: healthy=%v, latency=%dms",
		healthResult.ExitName, healthResult.Healthy, healthResult.LatencyMs)
}

// ============================================================================
// Helper Functions
// ============================================================================

// mapOvpnStatusToHealth maps agent status strings to health status values
func mapOvpnStatusToHealth(status string, namespaceUp, openvpnUp bool) value_objects.HealthStatus {
	if status == "active" && namespaceUp && openvpnUp {
		return value_objects.Healthy
	}
	if status == "starting" || status == "stopping" {
		return value_objects.Degraded
	}
	if status == "error" || !namespaceUp || !openvpnUp {
		return value_objects.Unreachable
	}
	return value_objects.Unknown
}

// ============================================================================
// Frontend Broadcast Functions
// ============================================================================

// broadcastOvpnOverlayExitStatus broadcasts exit status to frontend clients
func (g *Gateway) broadcastOvpnOverlayExitStatus(exitID int, status OvpnOverlayExitStatusUpdate) {
	message := map[string]interface{}{
		"type":      "ovpn_overlay_exit_status",
		"exit_id":   exitID,
		"exit_name": status.ExitName,
		"status":    status.Status,
		"namespace_up": status.NamespaceUp,
		"openvpn_up":   status.OpenVPNUp,
		"tunnel_ip":    status.TunnelIP,
		"latency_ms":   status.LatencyMs,
		"bytes_rx":     status.BytesReceived,
		"bytes_tx":     status.BytesSent,
		"timestamp":    time.Now(),
	}

	g.BroadcastToFrontendClients(message)
}

// broadcastOvpnOverlayFullSync broadcasts full sync to frontend clients
func (g *Gateway) broadcastOvpnOverlayFullSync(agentID string, sync OvpnOverlaySyncMessage) {
	message := map[string]interface{}{
		"type":      "ovpn_overlay_full_sync",
		"agent_id":  agentID,
		"exits":     sync.Exits,
		"timestamp": time.Now(),
	}

	g.BroadcastToFrontendClients(message)
}

// broadcastOvpnOverlayActivationResult broadcasts activation result to frontend
func (g *Gateway) broadcastOvpnOverlayActivationResult(exitID int, exitName string, success bool, errorMsg string) {
	message := map[string]interface{}{
		"type":      "ovpn_overlay_activation_result",
		"exit_id":   exitID,
		"exit_name": exitName,
		"success":   success,
		"error":     errorMsg,
		"timestamp": time.Now(),
	}

	g.BroadcastToFrontendClients(message)
}

// broadcastOvpnOverlayDeactivationResult broadcasts deactivation result to frontend
func (g *Gateway) broadcastOvpnOverlayDeactivationResult(exitID int, exitName string, success bool, errorMsg string) {
	message := map[string]interface{}{
		"type":      "ovpn_overlay_deactivation_result",
		"exit_id":   exitID,
		"exit_name": exitName,
		"success":   success,
		"error":     errorMsg,
		"timestamp": time.Now(),
	}

	g.BroadcastToFrontendClients(message)
}
