package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// AGENT-FACING API ENDPOINTS (Agent → Gateway)
// ============================================================================

// handleGetDesiredState returns the desired configuration state for a module
func (g *Gateway) handleGetDesiredState(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	moduleName := vars["module"]

	db := g.dbManager.GetDB()

	// Get desired state for module
	var module AgentConfigModule
	err := db.QueryRow(`
		SELECT id, agent_id, module_name, module_version, desired_state,
		       status, auto_apply, created_at, updated_at
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`,
		agentID, moduleName,
	).Scan(
		&module.ID, &module.AgentID, &module.ModuleName, &module.ModuleVersion,
		&module.DesiredState, &module.Status, &module.AutoApply,
		&module.CreatedAt, &module.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "Module configuration not found", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("ERROR: Failed to query desired state: %v", err)
		http.Error(w, "Failed to query desired state", http.StatusInternalServerError)
		return
	}

	// Update last_seen timestamp for agent
	_, _ = db.Exec("UPDATE agent_configurations SET last_seen = NOW() WHERE agent_id = $1", agentID)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(module); err != nil {
		log.Printf("ERROR: Failed to encode response: %v", err)
	}
}

// handleReportActualState handles agent reporting its actual state
func (g *Gateway) handleReportActualState(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	moduleName := vars["module"]

	var req ReportActualStateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	db := g.dbManager.GetDB()
	now := time.Now()

	// Update agent configuration module with actual state
	_, err := db.Exec(`
		UPDATE agent_config_modules
		SET applied_state = $1,
		    status = $2,
		    apply_status_message = $3,
		    last_applied_at = $4,
		    updated_at = $5
		WHERE agent_id = $6 AND module_name = $7`,
		req.ActualState, req.ApplyStatus, "", now, now, agentID, moduleName,
	)

	if err != nil {
		log.Printf("ERROR: Failed to update actual state: %v", err)
		http.Error(w, "Failed to update actual state", http.StatusInternalServerError)
		return
	}

	// Log apply action
	_, _ = db.Exec(`
		INSERT INTO agent_apply_actions
		(agent_id, module_name, module_version, action_type, action_status,
		 changes_applied, execution_time_ms, triggered_by, started_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		agentID, moduleName, req.VersionApplied, "apply", req.ApplyStatus,
		req.ChangesApplied, req.ApplyDurationMS, "reconciler_loop", now, now,
	)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Actual state updated successfully",
	}); err != nil {
		log.Printf("ERROR: Failed to encode response: %v", err)
	}
}

// handleReportDrift handles drift reporting from agent
func (g *Gateway) handleReportDrift(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req ReportDriftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	db := g.dbManager.GetDB()

	// Insert drift items
	for _, item := range req.DriftItems {
		_, err := db.Exec(`
			INSERT INTO agent_config_drift
			(agent_id, module_name, drift_type, resource_type, resource_path,
			 expected_value, actual_value, detected_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			agentID, req.ModuleName, item.DriftType, item.ResourceType, item.ResourcePath,
			item.ExpectedValue, item.ActualValue, req.DetectedAt,
		)

		if err != nil {
			log.Printf("ERROR: Failed to insert drift item: %v", err)
		}
	}

	// Update module status if drift detected
	if len(req.DriftItems) > 0 {
		_, _ = db.Exec(`
			UPDATE agent_config_modules
			SET status = 'drift_detected',
			    last_drift_check = $1
			WHERE agent_id = $2 AND module_name = $3`,
			req.DetectedAt, agentID, req.ModuleName,
		)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"drift_count": len(req.DriftItems),
		"message":     "Drift reported successfully",
	}); err != nil {
		log.Printf("ERROR: Failed to encode response: %v", err)
	}
}

// handleDriftDetected handles drift_detected messages from agent via WebSocket
func (g *Gateway) handleDriftDetected(agent *AgentConnection, msg GatewayMessage) {
	moduleName, _ := msg.Data["module_name"].(string)
	detectedAt, _ := msg.Data["detected_at"].(string)
	driftItemsRaw, _ := msg.Data["drift_items"].([]interface{})

	if moduleName == "" {
		log.Printf("ERROR: drift_detected message missing module_name from agent %s", agent.ID)
		return
	}

	log.Printf("[INFO] Received drift detection report from agent %s for module %s with %d item(s)", agent.ID, moduleName, len(driftItemsRaw))

	// Convert drift items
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

	db := g.dbManager.GetDB()

	// First, mark all unresolved drifts for this agent/module as potentially resolved
	_, err := db.Exec(`
		UPDATE agent_config_drift
		SET status = 'checking'
		WHERE agent_id = $1 AND module_name = $2 AND resolved_at IS NULL`,
		agent.ID, moduleName,
	)
	if err != nil {
		log.Printf("WARNING: Failed to mark drifts for checking: %v", err)
	}

	// Upsert drift items into database (avoid duplicates using partial unique index)
	for _, item := range driftItems {
		expectedJSON, _ := json.Marshal(item.ExpectedValue)
		actualJSON, _ := json.Marshal(item.ActualValue)

		// First try to update existing unresolved drift
		result, err := db.Exec(`
			UPDATE agent_config_drift
			SET expected_value = $6,
			    actual_value = $7,
			    detected_at = $8,
			    status = 'active'
			WHERE agent_id = $1
			  AND module_name = $2
			  AND drift_type = $3
			  AND resource_type = $4
			  AND resource_path = $5
			  AND resolved_at IS NULL`,
			agent.ID, moduleName, item.DriftType, item.ResourceType, item.ResourcePath,
			expectedJSON, actualJSON, detectedAt,
		)

		if err != nil {
			log.Printf("ERROR: Failed to update drift item: %v", err)
			continue
		}

		// If no row was updated, insert a new one
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			_, err = db.Exec(`
				INSERT INTO agent_config_drift
				(agent_id, module_name, drift_type, resource_type, resource_path,
				 expected_value, actual_value, detected_at, resolved_at, status)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL, 'active')`,
				agent.ID, moduleName, item.DriftType, item.ResourceType, item.ResourcePath,
				expectedJSON, actualJSON, detectedAt,
			)

			if err != nil {
				log.Printf("ERROR: Failed to insert drift item: %v", err)
			}
		}
	}

	// Mark drifts that are no longer present as resolved (were marked 'checking' but not updated to 'active')
	result, err := db.Exec(`
		UPDATE agent_config_drift
		SET resolved_at = NOW(),
		    resolution = 'auto_resolved',
		    status = 'resolved'
		WHERE agent_id = $1 AND module_name = $2 AND status = 'checking'`,
		agent.ID, moduleName,
	)
	if err != nil {
		log.Printf("WARNING: Failed to resolve drifts: %v", err)
	} else {
		if rowsAffected, _ := result.RowsAffected(); rowsAffected > 0 {
			log.Printf("[INFO] Auto-resolved %d drift(s) for agent %s", rowsAffected, agent.ID)
		}
	}

	// Update module status if drift detected
	if len(driftItems) > 0 {
		_, _ = db.Exec(`
			UPDATE agent_config_modules
			SET status = 'drift_detected',
			    last_drift_check = NOW()
			WHERE agent_id = $1 AND module_name = $2`,
			agent.ID, moduleName,
		)

		log.Printf("[SUCCESS] Recorded %d firewall drift item(s) for agent %s", len(driftItems), agent.ID)
	}
}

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

// handleGetActiveFirewallRules sends request to agent to get current iptables rules
func (g *Gateway) handleGetActiveFirewallRules(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Find connected agent
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	// Generate request ID
	requestID := fmt.Sprintf("firewall-rules-%d", time.Now().UnixNano())

	// Create response channel
	responseChan := make(chan *GatewayMessage, 1)

	// Register pending command
	g.pendingCommandsMutex.Lock()
	g.pendingCommands[requestID] = responseChan
	g.pendingCommandsMutex.Unlock()

	// Cleanup on exit
	defer func() {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, requestID)
		g.pendingCommandsMutex.Unlock()
		close(responseChan)
	}()

	// Send request to agent
	msg := GatewayMessage{
		Type: "get_active_firewall_rules",
		Data: map[string]interface{}{
			"request_id": requestID,
		},
	}

	if err := agent.Conn.WriteJSON(msg); err != nil {
		log.Printf("ERROR: Failed to send get_active_firewall_rules request to agent %s: %v", agentID, err)
		http.Error(w, "Failed to communicate with agent", http.StatusInternalServerError)
		return
	}

	// Wait for response with timeout
	select {
	case response := <-responseChan:
		// Return active rules to client
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response.Data); err != nil {
			log.Printf("ERROR: Failed to encode response: %v", err)
		}
	case <-time.After(10 * time.Second):
		http.Error(w, "Timeout waiting for agent response", http.StatusGatewayTimeout)
	}
}

// handleActiveFirewallRulesResponse handles active_firewall_rules_response from agent
func (g *Gateway) handleActiveFirewallRulesResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	if requestID == "" {
		log.Printf("ERROR: active_firewall_rules_response missing request_id from agent %s", agent.ID)
		return
	}

	// Find pending command
	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		log.Printf("WARNING: Received active_firewall_rules_response for unknown request_id %s", requestID)
		return
	}

	// Send response to waiting HTTP handler (non-blocking)
	select {
	case responseChan <- &msg:
		log.Printf("SUCCESS: Sent active firewall rules response for request %s", requestID)
	default:
		log.Printf("WARNING: Response channel full or closed for request %s", requestID)
	}
}

// handleRemoveActiveFirewallRule sends request to agent to remove an iptables rule
func (g *Gateway) handleRemoveActiveFirewallRule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse request body
	var req struct {
		Command string                 `json:"command"` // iptables or ip6tables
		Rule    map[string]interface{} `json:"rule"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Find connected agent
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		http.Error(w, "Agent not connected", http.StatusServiceUnavailable)
		return
	}

	// Generate request ID
	requestID := fmt.Sprintf("remove-firewall-rule-%d", time.Now().UnixNano())

	// Create response channel
	responseChan := make(chan *GatewayMessage, 1)

	// Register pending command
	g.pendingCommandsMutex.Lock()
	g.pendingCommands[requestID] = responseChan
	g.pendingCommandsMutex.Unlock()

	// Cleanup on exit
	defer func() {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, requestID)
		g.pendingCommandsMutex.Unlock()
		close(responseChan)
	}()

	// Send request to agent
	msg := GatewayMessage{
		Type: "remove_firewall_rule",
		Data: map[string]interface{}{
			"request_id": requestID,
			"command":    req.Command,
			"rule":       req.Rule,
		},
	}

	if err := agent.Conn.WriteJSON(msg); err != nil {
		log.Printf("ERROR: Failed to send remove_firewall_rule request to agent %s: %v", agentID, err)
		http.Error(w, "Failed to communicate with agent", http.StatusInternalServerError)
		return
	}

	// Wait for response with timeout
	select {
	case response := <-responseChan:
		// Return result to client
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response.Data); err != nil {
			log.Printf("ERROR: Failed to encode response: %v", err)
		}
	case <-time.After(10 * time.Second):
		http.Error(w, "Timeout waiting for agent response", http.StatusGatewayTimeout)
	}
}

// handleRemoveFirewallRuleResponse handles remove_firewall_rule_response from agent
func (g *Gateway) handleRemoveFirewallRuleResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	if requestID == "" {
		log.Printf("ERROR: remove_firewall_rule_response missing request_id from agent %s", agent.ID)
		return
	}

	// Find pending command
	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		log.Printf("WARNING: Received remove_firewall_rule_response for unknown request_id %s", requestID)
		return
	}

	// Send response to waiting HTTP handler (non-blocking)
	select {
	case responseChan <- &msg:
		log.Printf("SUCCESS: Sent remove firewall rule response for request %s", requestID)
	default:
		log.Printf("WARNING: Response channel full or closed for request %s", requestID)
	}
}

// handleConfigApplied handles config_applied messages from agent via WebSocket
// Two-Phase Commit support: if pending_id is present, send response to waiting HTTP request
func (g *Gateway) handleConfigApplied(agent *AgentConnection, msg GatewayMessage) {
	moduleName, ok := msg.Data["module_name"].(string)
	if !ok {
		log.Printf("ERROR: config_applied message missing module_name from agent %s", agent.ID)
		return
	}

	applyStatus, _ := msg.Data["apply_status"].(string)
	applyDurationMS, _ := msg.Data["apply_duration_ms"].(float64)
	changesMadeStr, _ := msg.Data["changes_made"].(string)
	errorMessage, _ := msg.Data["error_message"].(string)
	pendingID, _ := msg.Data["pending_id"].(string) // Two-Phase Commit tracking

	// Parse changes_made JSON string to map
	var changesApplied map[string]interface{}
	if changesMadeStr != "" {
		json.Unmarshal([]byte(changesMadeStr), &changesApplied)
	}

	// Parse actual_state - can come as json.RawMessage, []byte, or string
	var actualStateJSON json.RawMessage
	if actualState, ok := msg.Data["actual_state"]; ok && actualState != nil {
		actualStateBytes, err := json.Marshal(actualState)
		if err != nil {
			log.Printf("ERROR: Failed to marshal actual_state: %v", err)
		} else {
			actualStateJSON = actualStateBytes
		}
	}

	// Check if this is a Two-Phase Commit response
	if pendingID != "" {
		log.Printf("INFO: Received config_applied for pending update %s (agent %s, module %s)", pendingID, agent.ID, moduleName)

		// Find the pending context and send response to waiting HTTP request
		g.pendingConfigUpdatesMutex.RLock()
		ctx, exists := g.pendingConfigUpdates[pendingID]
		g.pendingConfigUpdatesMutex.RUnlock()

		if exists {
			response := &ConfigUpdateResponse{
				Success:        applyStatus == "success",
				Error:          errorMessage,
				ApplyStatus:    applyStatus,
				ActualState:    actualStateJSON,
				ChangesApplied: changesApplied,
				DurationMS:     int(applyDurationMS),
			}

			// Send response to waiting HTTP handler (non-blocking)
			select {
			case ctx.ResponseChan <- response:
				log.Printf("SUCCESS: Sent config_applied response to waiting HTTP request for pending update %s", pendingID)
			default:
				log.Printf("WARNING: Response channel full or closed for pending update %s", pendingID)
			}
			return
		} else {
			log.Printf("WARNING: Received config_applied for unknown pending_id %s (might be expired)", pendingID)
			// Continue with legacy DB write as fallback
		}
	}

	// Legacy behavior (no pending_id) or fallback: write directly to database
	log.Printf("INFO: Processing config_applied without Two-Phase Commit for agent %s module %s", agent.ID, moduleName)

	db := g.dbManager.GetDB()
	now := time.Now()

	// Update agent configuration module with actual state
	_, err := db.Exec(`
		UPDATE agent_config_modules
		SET applied_state = $1,
		    status = $2,
		    apply_status_message = $3,
		    last_applied_at = $4,
		    updated_at = $5
		WHERE agent_id = $6 AND module_name = $7`,
		actualStateJSON, applyStatus, errorMessage, now, now, agent.ID, moduleName,
	)

	if err != nil {
		log.Printf("ERROR: Failed to update actual state for agent %s module %s: %v", agent.ID, moduleName, err)
		return
	}

	// Log apply action
	_, _ = db.Exec(`
		INSERT INTO agent_apply_actions
		(agent_id, module_name, module_version, action_type, action_status,
		 changes_applied, execution_time_ms, triggered_by, started_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		agent.ID, moduleName, "1.0.0", "apply", applyStatus,
		changesMadeStr, int(applyDurationMS), "config_notification", now, now,
	)

	log.Printf("[SUCCESS] Updated actual state for agent %s module %s: status=%s, duration=%dms",
		agent.ID, moduleName, applyStatus, int(applyDurationMS))
}
