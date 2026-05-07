package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"time"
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

	var existingID int64
	err := db.QueryRowContext(context.Background(), `
		SELECT id FROM agent_config_drift
		WHERE agent_id = $1 AND module_name = $2 AND drift_type = $3
		  AND resource_type = $4 AND resource_path = $5 AND resolved_at IS NULL
		LIMIT 1`,
		agentID, moduleName, item.DriftType, item.ResourceType, item.ResourcePath,
	).Scan(&existingID)

	if err == sql.ErrNoRows {
		// New drift — insert.
		_, insErr := db.ExecContext(context.Background(), `
			INSERT INTO agent_config_drift
			(agent_id, module_name, drift_type, resource_type, resource_path,
			 expected_value, actual_value, detected_at, resolved_at, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL, 'active')`,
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
	_, updErr := db.ExecContext(context.Background(), `
		UPDATE agent_config_drift
		SET expected_value = $1, actual_value = $2, detected_at = $3, status = 'active'
		WHERE id = $4
		  AND (expected_value IS DISTINCT FROM $1::jsonb
		    OR actual_value   IS DISTINCT FROM $2::jsonb
		    OR status         <> 'active')`,
		expectedJSON, actualJSON, detectedAt, existingID,
	)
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

	_, err := db.ExecContext(context.Background(), `UPDATE agent_config_drift SET status = 'checking'
		WHERE agent_id = $1 AND module_name = $2 AND resolved_at IS NULL`, agent.ID, moduleName)
	if err != nil {
		logger.Warning("Failed to mark drifts for checking: %v", err)
	}

	for _, item := range driftItems {
		g.upsertDriftItem(db, agent.ID, moduleName, detectedAt, item)
	}

	result, err := db.ExecContext(context.Background(), `UPDATE agent_config_drift SET resolved_at = NOW(),
		resolution = 'auto_resolved', status = 'resolved'
		WHERE agent_id = $1 AND module_name = $2 AND status = 'checking'`, agent.ID, moduleName)
	if err != nil {
		logger.Warning("Failed to resolve drifts: %v", err)
	} else if rowsAffected, _ := result.RowsAffected(); rowsAffected > 0 {
		logger.Info("Auto-resolved %d drift(s) for agent %s", rowsAffected, agent.ID)
	}

	if len(driftItems) > 0 {
		_, _ = db.ExecContext(context.Background(), `UPDATE agent_config_modules SET status = 'drift_detected',
			last_drift_check = NOW() WHERE agent_id = $1 AND module_name = $2`, agent.ID, moduleName)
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
	db := g.dbManager.GetDB()
	now := time.Now()

	_, err := db.ExecContext(context.Background(), `UPDATE agent_config_modules SET applied_state = $1, status = $2,
		apply_status_message = $3, last_applied_at = $4, updated_at = $5
		WHERE agent_id = $6 AND module_name = $7`,
		data.actualStateJSON, data.applyStatus, data.errorMessage, now, now, data.agentID, data.moduleName)

	if err != nil {
		logger.Error("Failed to update actual state for agent %s module %s: %v", data.agentID, data.moduleName, err)
		return
	}

	_, _ = db.ExecContext(context.Background(), `INSERT INTO agent_apply_actions (agent_id, module_name, module_version,
		action_type, action_status, changes_applied, execution_time_ms, triggered_by,
		started_at, completed_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		data.agentID, data.moduleName, "1.0.0", "apply", data.applyStatus,
		data.changesMadeStr, int(data.applyDurationMS), "config_notification", now, now)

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
