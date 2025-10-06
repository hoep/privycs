package main

import (
	"database/sql"
	"encoding/json"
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

// handleConfigApplied handles config_applied messages from agent via WebSocket
func (g *Gateway) handleConfigApplied(agent *AgentConnection, msg GatewayMessage) {
	moduleName, ok := msg.Data["module_name"].(string)
	if !ok {
		log.Printf("ERROR: config_applied message missing module_name from agent %s", agent.ID)
		return
	}

	applyStatus, _ := msg.Data["apply_status"].(string)
	applyDurationMS, _ := msg.Data["apply_duration_ms"].(float64)
	changesMade, _ := msg.Data["changes_made"].(string)
	errorMessage, _ := msg.Data["error_message"].(string)

	// Parse actual_state - can come as json.RawMessage, []byte, or string
	var actualStateJSON json.RawMessage
	if actualState, ok := msg.Data["actual_state"]; ok && actualState != nil {
		// Try to marshal whatever we got into JSON
		actualStateBytes, err := json.Marshal(actualState)
		if err != nil {
			log.Printf("ERROR: Failed to marshal actual_state: %v", err)
			return
		}
		actualStateJSON = actualStateBytes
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
		changesMade, int(applyDurationMS), "config_notification", now, now,
	)

	log.Printf("[SUCCESS] Updated actual state for agent %s module %s: status=%s, duration=%dms",
		agent.ID, moduleName, applyStatus, int(applyDurationMS))
}
