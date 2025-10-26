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
	g.respondJSON(w, module)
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
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Actual state updated successfully",
	})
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
	g.respondJSON(w, map[string]interface{}{
		"success":     true,
		"drift_count": len(req.DriftItems),
	})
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
}
