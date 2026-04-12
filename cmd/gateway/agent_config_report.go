package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// handleAgentConfigReport handles actual state reports from agents

func (g *Gateway) handleAgentConfigReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req ReportActualStateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[ERROR] Failed to decode actual state report from agent %s: %v", agentID, err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate agent ID matches
	if req.AgentID != agentID {
		log.Printf("[ERROR] Agent ID mismatch in report: URL=%s, Body=%s", agentID, req.AgentID)
		respondWithError(w, http.StatusBadRequest, "Agent ID mismatch", nil)
		return
	}

	log.Printf("[INFO] Received actual state report from agent %s - module: %s, status: %s, duration: %dms",
		agentID, req.ModuleName, req.ApplyStatus, req.ApplyDurationMS)

	// Update agent config module in database
	if err := g.updateAgentActualState(&req); err != nil {
		log.Printf("[ERROR] Failed to update actual state in database: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update actual state", nil)
		return
	}

	// Log apply action
	if err := g.logAgentApplyAction(&req); err != nil {
		log.Printf("[ERROR] Failed to log apply action: %v", err)
		// Don't fail the request - logging is secondary
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Actual state report received and processed",
	})
}

// updateAgentActualState updates the agent_config_modules table with actual state
func (g *Gateway) updateAgentActualState(req *ReportActualStateRequest) error {
	db := g.dbManager.GetDB()

	now := time.Now()
	statusMessage := "Successfully applied"
	if req.ApplyStatus != "success" {
		statusMessage = "Failed to apply"
	}

	// Update agent_config_modules with actual state
	query := `
		UPDATE agent_config_modules
		SET
			applied_state = $1,
			status = $2,
			apply_status_message = $3,
			last_applied_at = $4,
			updated_at = $5
		WHERE agent_id = $6 AND module_name = $7
	`

	result, err := db.ExecContext(context.Background(), query,
		req.ActualState,
		req.ApplyStatus,
		statusMessage,
		now,
		now,
		req.AgentID,
		req.ModuleName,
	)

	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		log.Printf("[WARNING] No rows updated for agent %s module %s - module may not exist", req.AgentID, req.ModuleName)
	}

	log.Printf("[SUCCESS] Updated actual state for agent %s module %s", req.AgentID, req.ModuleName)
	return nil
}

// logAgentApplyAction logs the apply action to agent_apply_actions table
func (g *Gateway) logAgentApplyAction(req *ReportActualStateRequest) error {
	db := g.dbManager.GetDB()

	now := time.Now()

	query := `
		INSERT INTO agent_apply_actions (
			agent_id, module_name, action_type, action_status,
			changes_applied, execution_time_ms, error_message,
			triggered_by, started_at, completed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		)
	`

	errorMessage := ""
	if req.ApplyStatus != "success" {
		// Try to extract error from changes_applied or use default
		var changesMap map[string]interface{}
		if err := json.Unmarshal(req.ChangesApplied, &changesMap); err == nil {
			if errMsg, ok := changesMap["error_message"].(string); ok {
				errorMessage = errMsg
			}
		}
		if errorMessage == "" {
			errorMessage = "Apply failed - see agent logs"
		}
	}

	_, err := db.ExecContext(context.Background(), query,
		req.AgentID,
		req.ModuleName,
		"apply_config",
		req.ApplyStatus,
		req.ChangesApplied,
		req.ApplyDurationMS,
		errorMessage,
		"gateway",
		now.Add(-time.Duration(req.ApplyDurationMS)*time.Millisecond), // Calculate start time
		now,
	)

	return err
}
