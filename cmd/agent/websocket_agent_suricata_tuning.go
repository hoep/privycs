package main

import (
	"encoding/json"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// SURICATA TUNING WEBSOCKET HANDLER (agent-side)
// =============================================================================
// Handles suricata_tuning_config_sync messages from Gateway:
//   1. Parse config from msg.Data
//   2. Call ApplySuricataTuning (capability + detect + edit + validate + restart)
//   3. Send suricata_tuning_config_ack back with applied state
//
// Capability misses (Suricata not installed, env var disable) result in a
// success ack with no_change=true — gateway treats this as harmless.

const (
	suricataTuningMsgTypeSync = "suricata_tuning_config_sync"
	suricataTuningMsgTypeAck  = "suricata_tuning_config_ack"
)

// handleSuricataTuningConfigSyncMessage processes a config sync from gateway.
func (w *WebSocketAgent) handleSuricataTuningConfigSyncMessage(msg GatewayMessage) {
	logger.Info("Received suricata tuning config sync from gateway")

	configVersionF, _ := msg.Data["config_version"].(float64)
	configVersion := int(configVersionF)

	// Re-marshal the nested "config" map so we can decode into our typed struct
	rawConfig, ok := msg.Data["config"]
	if !ok {
		w.sendSuricataTuningAck(false, configVersion, 0, 0, true, "", "missing config in payload")
		return
	}
	configJSON, err := json.Marshal(rawConfig)
	if err != nil {
		w.sendSuricataTuningAck(false, configVersion, 0, 0, true, "", "marshal config: "+err.Error())
		return
	}
	var desired SuricataTuningConfigAgent
	if err := json.Unmarshal(configJSON, &desired); err != nil {
		w.sendSuricataTuningAck(false, configVersion, 0, 0, true, "", "unmarshal config: "+err.Error())
		return
	}

	result, err := ApplySuricataTuning(desired)
	if err != nil {
		logger.Error("ApplySuricataTuning failed: %v", err)
		w.sendSuricataTuningAck(false, configVersion, 0, 0, false, "", err.Error())
		return
	}
	if result == nil {
		// Capability miss — Suricata not installed on this agent. Silent success.
		logger.Debug("Suricata tuning skipped (capability not present)")
		w.sendSuricataTuningAck(true, configVersion, 0, 0, true, "", "")
		return
	}

	if result.NoChange {
		logger.Info("Suricata tuning no-op (already matches desired: threads=%d, cores=%d)",
			result.AppliedThreads, result.DetectedCores)
	} else {
		logger.Info("Suricata tuning applied: threads=%d, cores=%d, backup=%s",
			result.AppliedThreads, result.DetectedCores, result.BackupFile)
	}

	w.sendSuricataTuningAck(true, configVersion, result.AppliedThreads, result.DetectedCores, result.NoChange, result.BackupFile, "")
}

// sendSuricataTuningAck sends the apply result back to gateway.
func (w *WebSocketAgent) sendSuricataTuningAck(success bool, configVersion, appliedThreads, detectedCores int, noChange bool, backupFile, errorMsg string) {
	ackData := map[string]interface{}{
		"success":         success,
		"config_version":  configVersion,
		"no_change":       noChange,
		"applied_threads": appliedThreads,
		"detected_cores":  detectedCores,
		"timestamp":       time.Now().Unix(),
	}
	if backupFile != "" {
		ackData["yaml_backup_file"] = backupFile
	}
	if errorMsg != "" {
		ackData["error"] = errorMsg
	}

	msg := GatewayMessage{
		Type:      suricataTuningMsgTypeAck,
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      ackData,
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send suricata_tuning_config_ack: %v", err)
	}
}
