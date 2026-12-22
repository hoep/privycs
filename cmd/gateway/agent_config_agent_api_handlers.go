package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// getString safely gets a string from a map
func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

// DriftItemType represents a drift item
type DriftItemType struct {
	DriftType     string
	ResourceType  string
	ResourcePath  string
	ExpectedValue interface{}
	ActualValue   interface{}
}

// parseDriftItems converts raw drift items from JSON to DriftItemType slice
func parseDriftItems(driftItemsRaw []interface{}) []DriftItemType {
	var driftItems []DriftItemType
	for _, item := range driftItemsRaw {
		if itemMap, ok := item.(map[string]interface{}); ok {
			driftItems = append(driftItems, DriftItemType{
				DriftType:     getString(itemMap, "drift_type"),
				ResourceType:  getString(itemMap, "resource_type"),
				ResourcePath:  getString(itemMap, "resource_path"),
				ExpectedValue: itemMap["expected_value"],
				ActualValue:   itemMap["actual_value"],
			})
		}
	}
	return driftItems
}

// upsertDriftItem updates or inserts a single drift item.
//
// Pattern: existence-check first, then conditional UPDATE or INSERT.
//
// The previous implementation tried UPDATE first and used rowsAffected=0
// as the signal to fall back to INSERT. Without a WHERE-DISTINCT clause
// that semantic was clean — but it produced 186M UPDATEs on a 22-row
// table (~8.5M × per row) because every drift report re-wrote every row
// unconditionally. detected_at and status='active' both got rewritten
// even when the underlying drift content (expected/actual) hadn't
// changed, plus the bracketing handleDriftDetected status-bouncing
// (active→checking→active) on top.
//
// Adding WHERE … IS DISTINCT FROM … to the UPDATE alone would make
// rowsAffected=0 ambiguous (no-op vs. doesn't-exist). So we instead
// SELECT-then-act: cheap index lookup tells us whether the row exists,
// then we either run a conditional UPDATE (no-op when unchanged) or an
// INSERT. detected_at is intentionally excluded from the diff — the
// agent ships a fresh timestamp every cycle even for unchanged drift,
// same drift class as the CrowdSec `duration` fix in v0.8.1.196.
func (g *Gateway) upsertDriftItem(db *sql.DB, agentID, moduleName, detectedAt string, item DriftItemType) {
	expectedJSON, _ := json.Marshal(item.ExpectedValue)
	actualJSON, _ := json.Marshal(item.ActualValue)

	acRepo := repository.NewAgentConfigDriftSQL(db)
	var existingID int64
	err := acRepo.GetExistingDriftIDRow(context.Background(), agentID, moduleName, item.DriftType, item.ResourceType, item.ResourcePath).Scan(&existingID)

	if err == sql.ErrNoRows {
		// Dismissed before (Ignore / Accept) with the same value: stays dismissed.
		if dismissed, derr := acRepo.IsDriftDismissed(context.Background(), agentID, moduleName,
			item.DriftType, item.ResourceType, item.ResourcePath, actualJSON); derr == nil && dismissed {
			return
		}
		// New drift — insert.
		insErr := acRepo.InsertDrift(context.Background(),
			agentID, moduleName, item.DriftType, item.ResourceType, item.ResourcePath,
			expectedJSON, actualJSON, detectedAt,
		)
		if insErr != nil {
			logger.Error("Failed to insert drift item: %v", insErr)
		}
		return
	}
	if err != nil {
		logger.Error("Failed to check drift item existence: %v", err)
		return
	}

	// Existing drift — conditional UPDATE. Skips the heap-write entirely
	// when expected/actual are identical AND status is already 'active'.
	updErr := acRepo.UpdateDriftIfChanged(context.Background(), expectedJSON, actualJSON, detectedAt, existingID)
	if updErr != nil {
		logger.Error("Failed to update drift item: %v", updErr)
	}
}

// handleDriftDetected processes drift_detected messages from agent via WebSocket
func (g *Gateway) handleDriftDetected(agent *AgentConnection, msg GatewayMessage) {
	moduleName, _ := msg.Data["module_name"].(string)
	detectedAt, _ := msg.Data["detected_at"].(string)
	driftItemsRaw, _ := msg.Data["drift_items"].([]interface{})

	if moduleName == "" {
		logger.Error("drift_detected message missing module_name from agent %s", agent.ID)
		return
	}

	logger.Info("Received drift detection report from agent %s for module %s with %d item(s)", agent.ID, moduleName, len(driftItemsRaw))

	driftItems := parseDriftItems(driftItemsRaw)
	db := g.dbManager.GetDB()
	acRepo := repository.NewAgentConfigDriftSQL(db)

	err := acRepo.MarkDriftsChecking(context.Background(), agent.ID, moduleName)
	if err != nil {
		logger.Warning("Failed to mark drifts for checking: %v", err)
	}

	for _, item := range driftItems {
		g.upsertDriftItem(db, agent.ID, moduleName, detectedAt, item)
	}

	rowsAffected, err := acRepo.ResolveCheckingDrifts(context.Background(), agent.ID, moduleName)
	if err != nil {
		logger.Warning("Failed to resolve drifts: %v", err)
	} else if rowsAffected > 0 {
		logger.Info("Auto-resolved %d drift(s) for agent %s", rowsAffected, agent.ID)
	}

	if len(driftItems) > 0 {
		_ = acRepo.MarkModuleDriftDetected(context.Background(), agent.ID, moduleName)
		logger.Info("[SUCCESS] Recorded %d firewall drift item(s) for agent %s", len(driftItems), agent.ID)
	}
}

// handleActiveFirewallRulesResponse handles active_firewall_rules_response from agent
func (g *Gateway) handleActiveFirewallRulesResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	if requestID == "" {
		logger.Error("active_firewall_rules_response missing request_id from agent %s", agent.ID)
		return
	}

	// Find pending command
	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		logger.Warning("Received active_firewall_rules_response for unknown request_id %s", requestID)
		return
	}

	// Send response to waiting HTTP handler (non-blocking)
	select {
	case responseChan <- &msg:
		logger.Info("Sent active firewall rules response for request %s", requestID)
	default:
		logger.Warning("Response channel full or closed for request %s", requestID)
	}
}

// handleRemoveFirewallRuleResponse handles remove_firewall_rule_response from agent
func (g *Gateway) handleRemoveFirewallRuleResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	if requestID == "" {
		logger.Error("remove_firewall_rule_response missing request_id from agent %s", agent.ID)
		return
	}

	// Find pending command
	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		logger.Warning("Received remove_firewall_rule_response for unknown request_id %s", requestID)
		return
	}

	// Send response to waiting HTTP handler (non-blocking)
	select {
	case responseChan <- &msg:
		logger.Info("Sent remove firewall rule response for request %s", requestID)
	default:
		logger.Warning("Response channel full or closed for request %s", requestID)
	}
}

// parseActualState parses actual_state from message data to JSON
func parseActualState(msgData map[string]interface{}) json.RawMessage {
	if actualState, ok := msgData["actual_state"]; ok && actualState != nil {
		if actualStateBytes, err := json.Marshal(actualState); err == nil {
			return actualStateBytes
		} else {
			logger.Error("Failed to marshal actual_state: %v", err)
		}
	}
	return nil
}

// handleTwoPhaseCommit handles two-phase commit response for config updates
func (g *Gateway) handleTwoPhaseCommit(pendingID string, applyStatus, errorMessage string,
	actualStateJSON json.RawMessage, changesApplied map[string]interface{}, applyDurationMS float64) bool {
	g.pendingConfigUpdatesMutex.RLock()
	ctx, exists := g.pendingConfigUpdates[pendingID]
	g.pendingConfigUpdatesMutex.RUnlock()

	if !exists {
		logger.Warning("Received config_applied for unknown pending_id %s (might be expired)", pendingID)
		return false
	}

	response := &ConfigUpdateResponse{
		Success:        applyStatus == "success",
		Error:          errorMessage,
		ApplyStatus:    applyStatus,
		ActualState:    actualStateJSON,
		ChangesApplied: changesApplied,
		DurationMS:     int(applyDurationMS),
	}

	// The HTTP request stopped waiting: store the change now.
	g.pendingConfigUpdatesMutex.RLock()
	late := ctx.TimedOut
	g.pendingConfigUpdatesMutex.RUnlock()
	if late {
		if !response.Success {
			return false // recorded as a failed apply by the legacy path
		}
		g.commitLateConfig(pendingID, ctx, response)
		return true
	}

	select {
	case ctx.ResponseChan <- response:
		logger.Info("Sent config_applied response to waiting HTTP request for pending update %s", pendingID)
	default:
		logger.Warning("Response channel full or closed for pending update %s", pendingID)
	}
	return true
}

// configAppliedData holds data for writing config_applied to database
type configAppliedData struct {
	agentID         string
	moduleName      string
	applyStatus     string
	errorMessage    string
	changesMadeStr  string
	actualStateJSON json.RawMessage
	applyDurationMS float64
}

// writeConfigAppliedToDB writes config_applied data to database (legacy behavior)
func (g *Gateway) writeConfigAppliedToDB(data configAppliedData) {
	acRepo := repository.NewAgentConfigDriftSQL(g.dbManager.GetDB())
	now := time.Now()

	err := acRepo.UpdateModuleAppliedState(context.Background(),
		data.actualStateJSON, data.applyStatus, data.errorMessage, now, now, data.agentID, data.moduleName)

	if err != nil {
		logger.Error("Failed to update actual state for agent %s module %s: %v", data.agentID, data.moduleName, err)
		return
	}

	// Stamp the audit row with the real (integer) module version. The previous
	// literal "1.0.0" was a string into an integer column, so this INSERT always
	// failed (silently). Default to 1 (the column default) if the lookup misses.
	moduleVersion := 1
	if v, verr := acRepo.GetModuleVersion(context.Background(), data.agentID, data.moduleName); verr == nil {
		moduleVersion = v
	}
	if err := acRepo.InsertApplyAction(context.Background(),
		data.agentID, data.moduleName, moduleVersion, "apply", data.applyStatus,
		data.changesMadeStr, int(data.applyDurationMS), "config_notification", now, now); err != nil {
		// Best-effort audit row; log the failure instead of silently dropping it.
		logger.Warning("Failed to record apply action for agent %s module %s: %v", data.agentID, data.moduleName, err)
	}

	logger.Info("[SUCCESS] Updated actual state for agent %s module %s: status=%s, duration=%dms",
		data.agentID, data.moduleName, data.applyStatus, int(data.applyDurationMS))
}

// handleConfigApplied handles config_applied messages from agent via WebSocket
func (g *Gateway) handleConfigApplied(agent *AgentConnection, msg GatewayMessage) {
	moduleName, ok := msg.Data["module_name"].(string)
	if !ok {
		logger.Error("config_applied message missing module_name from agent %s", agent.ID)
		return
	}

	applyStatus, _ := msg.Data["apply_status"].(string)
	applyDurationMS, _ := msg.Data["apply_duration_ms"].(float64)
	changesMadeStr, _ := msg.Data["changes_made"].(string)
	errorMessage, _ := msg.Data["error_message"].(string)
	pendingID, _ := msg.Data["pending_id"].(string)

	var changesApplied map[string]interface{}
	if changesMadeStr != "" {
		if err := json.Unmarshal([]byte(changesMadeStr), &changesApplied); err != nil {
			logger.Warning("Failed to unmarshal changes_made: %v", err)
		}
	}

	actualStateJSON := parseActualState(msg.Data)

	if pendingID != "" {
		logger.Info("Received config_applied for pending update %s (agent %s, module %s)", pendingID, agent.ID, moduleName)
		if g.handleTwoPhaseCommit(pendingID, applyStatus, errorMessage, actualStateJSON, changesApplied, applyDurationMS) {
			return
		}
	}

	logger.Info("Processing config_applied without Two-Phase Commit for agent %s module %s", agent.ID, moduleName)
	g.writeConfigAppliedToDB(configAppliedData{
		agentID:         agent.ID,
		moduleName:      moduleName,
		applyStatus:     applyStatus,
		errorMessage:    errorMessage,
		changesMadeStr:  changesMadeStr,
		actualStateJSON: actualStateJSON,
		applyDurationMS: applyDurationMS,
	})
}
