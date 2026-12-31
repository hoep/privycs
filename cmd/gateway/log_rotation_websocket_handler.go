package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// LOG ROTATION WEBSOCKET HANDLER
// =============================================================================
//
// WebSocket handlers for Log Rotation configuration between Gateway and Agent.
// Gateway pushes log rotation configuration to Agents for CrowdSec/Suricata.
//
// MESSAGE FLOW:
// 1. Gateway -> Agent: log_rotation_config_sync (push configuration)
// 2. Agent -> Gateway: log_rotation_config_ack (acknowledge sync result)
// 3. Agent -> Gateway: log_rotation_status (periodic status report)
//
// TRIGGERS FOR CONFIG PUSH:
// - Agent connects/authenticates (initial sync)
// - Admin updates log rotation config via API
// - Manual sync triggered via API

// =============================================================================
// LOG ROTATION CONFIG PUSH (Gateway -> Agent)
// =============================================================================

// SendLogRotationSync sends log rotation configuration to a specific agent
func (g *Gateway) SendLogRotationSync(agentID string, msg *LogRotationSyncMessage) error {
	// Find the agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		logger.Warning("Agent %s not connected, cannot push log rotation config", agentID)
		return nil
	}

	// Build the sync message as GatewayMessage
	syncMsg := GatewayMessage{
		Type:      MessageTypeLogRotationConfigSync,
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data:      msg.ToMap(),
	}

	// Send via WebSocket
	if err := agent.SendMessage(syncMsg); err != nil {
		logger.Error("Failed to push log rotation config to agent %s: %v", agentID, err)
		return err
	}

	logger.Info("Log rotation config pushed to agent %s (version %d)", agentID, msg.ConfigVersion)
	return nil
}

// ToMap converts LogRotationSyncMessage to map for GatewayMessage Data
func (m *LogRotationSyncMessage) ToMap() map[string]interface{} {
	data := map[string]interface{}{
		"type":           m.Type,
		"agent_id":       m.AgentID,
		"timestamp":      m.Timestamp.Format(time.RFC3339),
		"config_version": m.ConfigVersion,
	}

	if m.RequestID != "" {
		data["request_id"] = m.RequestID
	}
	if m.PendingID != "" {
		data["pending_id"] = m.PendingID
	}
	if m.CrowdSec != nil {
		data["crowdsec"] = m.CrowdSec
	}
	if m.Suricata != nil {
		data["suricata"] = m.Suricata
	}
	if m.Privycs != nil {
		data["privycs"] = m.Privycs
	}

	return data
}

// PushLogRotationConfigToAgent pushes log rotation config to a specific agent
func (g *Gateway) PushLogRotationConfigToAgent(agentID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get log rotation configuration for this agent
	repo := NewLogRotationRepository(g.dbManager.GetDB())
	config, err := repo.GetLogRotationConfig(ctx, agentID)
	if err != nil {
		return err
	}

	if config == nil {
		logger.Debug("No log rotation configuration found for agent %s, using defaults", agentID)
		config = DefaultLogRotationConfig()
	}

	// Build the sync message
	msg := &LogRotationSyncMessage{
		Type:          MessageTypeLogRotationConfigSync,
		AgentID:       agentID,
		Timestamp:     time.Now(),
		ConfigVersion: config.Version,
		CrowdSec:      config.CrowdSec,
		Suricata:      config.Suricata,
		Privycs:       config.Privycs,
	}

	return g.SendLogRotationSync(agentID, msg)
}

// SyncLogRotationOnAgentConnect syncs log rotation config when agent connects
func (g *Gateway) SyncLogRotationOnAgentConnect(agentID string) {
	// Small delay to ensure agent is fully initialized
	time.Sleep(500 * time.Millisecond)

	if err := g.PushLogRotationConfigToAgent(agentID); err != nil {
		logger.Error("Failed to sync log rotation config on agent connect %s: %v", agentID, err)
	}
}

// =============================================================================
// LOG ROTATION CONFIG ACK HANDLER (Agent -> Gateway)
// =============================================================================

// HandleLogRotationConfigAck processes log rotation config acknowledgment from agent
func (g *Gateway) HandleLogRotationConfigAck(agent *AgentConnection, msg GatewayMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Debug("Received log_rotation_config_ack from agent %s", agent.ID)

	// Parse the acknowledgment
	data := msg.Data
	success, _ := data["success"].(bool)
	configVersion, _ := data["config_version"].(float64)
	errorMsg, _ := data["error"].(string)
	crowdsecApplied, _ := data["crowdsec_applied"].(bool)
	suricataApplied, _ := data["suricata_applied"].(bool)
	crowdsecConfigFile, _ := data["crowdsec_config_file"].(string)
	suricataConfigFile, _ := data["suricata_config_file"].(string)
	privycsNote, _ := data["privycs_note"].(string)

	repo := NewLogRotationRepository(g.dbManager.GetDB())

	if success {
		// Get current config for marking as applied. A site that never saved
		// its settings got the defaults pushed; record them, so the page shows
		// the real status and the agent's note instead of nothing.
		config, err := repo.EnsureDefaultConfig(ctx, agent.ID, "system")
		if err != nil {
			logger.Error("Failed to get log rotation config for agent %s: %v", agent.ID, err)
			return
		}

		if config != nil && int(configVersion) != 0 && int(configVersion) != config.Version {
			// The settings were saved again meanwhile; their own answer follows.
			logger.Info("Agent %s applied log rotation version %d, version %d is still pending", agent.ID, int(configVersion), config.Version)
			return
		}

		if config != nil {
			// Mark as applied
			if err := repo.MarkConfigAppliedWithNote(ctx, agent.ID, config, privycsNote); err != nil {
				logger.Error("Failed to mark log rotation config applied for agent %s: %v", agent.ID, err)
			} else {
				logger.Info("Log rotation config sync completed for agent %s (version %d, crowdsec: %v, suricata: %v)",
					agent.ID, int(configVersion), crowdsecApplied, suricataApplied)

				// Log config file paths
				if crowdsecConfigFile != "" {
					logger.Debug("CrowdSec config written to: %s", crowdsecConfigFile)
				}
				if suricataConfigFile != "" {
					logger.Debug("Suricata config written to: %s", suricataConfigFile)
				}
			}
		}

		// Broadcast success to frontend
		g.broadcastLogRotationUpdate(agent.ID, true, int(configVersion), "")
	} else {
		// Mark as failed
		if err := repo.MarkConfigFailed(ctx, agent.ID, errorMsg); err != nil {
			logger.Error("Failed to mark log rotation config failed for agent %s: %v", agent.ID, err)
		}
		logger.Error("Log rotation config sync failed for agent %s: %s", agent.ID, errorMsg)

		// Broadcast failure to frontend
		g.broadcastLogRotationUpdate(agent.ID, false, int(configVersion), errorMsg)
	}
}

// =============================================================================
// LOG ROTATION STATUS HANDLER (Agent -> Gateway)
// =============================================================================

// HandleLogRotationStatus processes log rotation status report from agent
func (g *Gateway) HandleLogRotationStatus(agent *AgentConnection, msg GatewayMessage) {
	logger.Debug("Received log_rotation_status from agent %s", agent.ID)

	// Parse status data
	data := msg.Data

	// Extract service statuses
	crowdsecStatus := extractServiceStatus(data, "crowdsec")
	suricataStatus := extractServiceStatus(data, "suricata")

	// Broadcast to frontend for real-time dashboard updates
	statusUpdate := map[string]interface{}{
		"type":      "log_rotation_status_update",
		"agent_id":  agent.ID,
		"timestamp": time.Now().Unix(),
	}

	if crowdsecStatus != nil {
		statusUpdate["crowdsec"] = crowdsecStatus
	}
	if suricataStatus != nil {
		statusUpdate["suricata"] = suricataStatus
	}

	g.BroadcastToFrontendClients(statusUpdate)
}

// extractServiceStatus extracts service status from message data
func extractServiceStatus(data map[string]interface{}, serviceName string) map[string]interface{} {
	if serviceData, ok := data[serviceName].(map[string]interface{}); ok {
		return serviceData
	}
	return nil
}

// =============================================================================
// FRONTEND BROADCAST
// =============================================================================

// broadcastLogRotationUpdate broadcasts log rotation sync result to frontend clients
func (g *Gateway) broadcastLogRotationUpdate(agentID string, success bool, configVersion int, errorMsg string) {
	broadcastMsg := map[string]interface{}{
		"type":           "log_rotation_sync_update",
		"agent_id":       agentID,
		"success":        success,
		"config_version": configVersion,
		"timestamp":      time.Now().Unix(),
	}

	if errorMsg != "" {
		broadcastMsg["error"] = errorMsg
	}

	g.BroadcastToFrontendClients(broadcastMsg)
}

// =============================================================================
// SYNC WORKER
// =============================================================================

// StartLogRotationConfigSyncWorker periodically checks for pending log rotation config syncs
func (g *Gateway) StartLogRotationConfigSyncWorker() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	logger.Info("[LOG_ROTATION] Log rotation config sync worker started (60s interval)")

	for range ticker.C {
		g.syncPendingLogRotationConfigs()
	}
}

// syncPendingLogRotationConfigs pushes pending configs to connected agents
func (g *Gateway) syncPendingLogRotationConfigs() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	repo := NewLogRotationRepository(g.dbManager.GetDB())
	agentIDs, err := repo.GetPendingLogRotationConfigs(ctx)
	if err != nil {
		logger.Error("Failed to get pending log rotation configs: %v", err)
		return
	}

	for _, agentID := range agentIDs {
		if err := g.PushLogRotationConfigToAgent(agentID); err != nil {
			logger.Error("Failed to push log rotation config to agent %s: %v", agentID, err)
		}
	}
}
