package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// SURICATA TUNING WEBSOCKET HANDLERS
// =============================================================================
// Push:  Gateway → Agent  (suricata_tuning_config_sync)
// Ack:   Agent  → Gateway (suricata_tuning_config_ack)
//
// Trigger points:
//   - Agent first connect → SyncSuricataTuningOnAgentConnect
//   - User edits config via Frontend → Push via API handler (v2)
//   - DB module_version bumped externally → Picked up on next reconnect
//
// Idempotency lives on the agent side: if current YAML already matches
// desired config, agent returns no_change=true and no restart happens.

// PushSuricataTuningConfigToAgent sends the agent's desired tuning config via WS.
// If no row exists in the DB, a default row is created lazily.
func (g *Gateway) PushSuricataTuningConfigToAgent(agentID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := NewSuricataTuningRepository(g.dbManager.GetDB())
	cfg, err := repo.EnsureDefault(ctx, agentID, "gateway")
	if err != nil {
		return err
	}

	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		logger.Debug("Agent %s not connected, suricata tuning push skipped", agentID)
		return nil
	}

	msg := GatewayMessage{
		Type:      MessageTypeSuricataTuningConfigSync,
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"config_version": cfg.Version,
			"config":         cfg,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		logger.Error("Failed to push suricata tuning config to %s: %v", agentID, err)
		return err
	}
	logger.Info("Suricata tuning config pushed to agent %s (version %d, auto_detect=%v, ring_size=%d, block_size=%d)",
		agentID, cfg.Version, cfg.AutoDetectCores, cfg.RingSize, cfg.BlockSize)
	return nil
}

// SyncSuricataTuningOnAgentConnect pushes the config when an agent connects.
// Mirrors SyncLogRotationOnAgentConnect — small delay so the agent is fully
// initialized before we send sync messages.
func (g *Gateway) SyncSuricataTuningOnAgentConnect(agentID string) {
	time.Sleep(700 * time.Millisecond)
	if err := g.PushSuricataTuningConfigToAgent(agentID); err != nil {
		logger.Error("Failed to push suricata tuning config to agent %s on connect: %v", agentID, err)
	}
}

// HandleSuricataTuningConfigAck processes the agent's reply after applying.
// Writes applied_state, status, and audit log entry. Idempotent (no_change=true)
// is still recorded as applied because it confirms the agent did the comparison.
func (g *Gateway) HandleSuricataTuningConfigAck(agent *AgentConnection, msg GatewayMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Debug("Received suricata_tuning_config_ack from agent %s", agent.ID)

	data := msg.Data
	success, _ := data["success"].(bool)
	configVersionF, _ := data["config_version"].(float64)
	configVersion := int(configVersionF)
	noChange, _ := data["no_change"].(bool)
	errorMsg, _ := data["error"].(string)
	appliedThreadsF, _ := data["applied_threads"].(float64)
	appliedThreads := int(appliedThreadsF)
	detectedCoresF, _ := data["detected_cores"].(float64)
	detectedCores := int(detectedCoresF)
	yamlBackupFile, _ := data["yaml_backup_file"].(string)

	repo := NewSuricataTuningRepository(g.dbManager.GetDB())

	if !success {
		if err := repo.MarkFailed(ctx, agent.ID, errorMsg); err != nil {
			logger.Error("Failed to mark suricata tuning failed for %s: %v", agent.ID, err)
		}
		// Audit log
		_ = g.LogSystemEvent(&SystemActivityEvent{
			EventType:      "suricata_tuning_failed",
			EventCategory:  "security",
			EventTimestamp: time.Now(),
			ActorType:      "agent",
			ActorID:        agent.ID,
			TargetID:       agent.ID,
			TargetName:     agent.ID,
			Severity:       "warning",
			Success:        false,
			Metadata: map[string]interface{}{
				"config_version":  configVersion,
				"error":           errorMsg,
				"detected_cores":  detectedCores,
				"applied_threads": appliedThreads,
			},
		})
		return
	}

	// Mark applied using the desired state (the agent confirmed it matches now)
	desired, err := repo.Get(ctx, agent.ID)
	if err == nil && desired != nil && configVersion != 0 && configVersion != desired.Version {
		// The settings were saved again meanwhile; their own answer follows.
		logger.Info("Agent %s applied Suricata tuning version %d, version %d is still pending", agent.ID, configVersion, desired.Version)
	} else if err == nil && desired != nil {
		if err := repo.MarkApplied(ctx, agent.ID, desired); err != nil {
			logger.Error("Failed to mark suricata tuning applied for %s: %v", agent.ID, err)
		}
	}

	// Audit log — only emit one entry per actual state change, not on no-op
	if !noChange {
		_ = g.LogSystemEvent(&SystemActivityEvent{
			EventType:      "suricata_tuning_applied",
			EventCategory:  "security",
			EventTimestamp: time.Now(),
			ActorType:      "agent",
			ActorID:        agent.ID,
			TargetID:       agent.ID,
			TargetName:     agent.ID,
			Severity:       "info",
			Success:        true,
			Metadata: map[string]interface{}{
				"config_version":   configVersion,
				"applied_threads":  appliedThreads,
				"detected_cores":   detectedCores,
				"yaml_backup_file": yamlBackupFile,
			},
		})
		logger.Info("Suricata tuning applied for agent %s: threads=%d (detected %d cores), backup=%s",
			agent.ID, appliedThreads, detectedCores, yamlBackupFile)
	} else {
		logger.Debug("Suricata tuning no-change for agent %s (config already matches YAML)", agent.ID)
	}
}
