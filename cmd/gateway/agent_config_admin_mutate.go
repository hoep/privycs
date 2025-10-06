package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// ============================================================================
// ADMIN API ENDPOINTS (UI → Gateway)
// ============================================================================

// handleUpdateAgentConfig updates agent configuration
func (g *Gateway) handleUpdateAgentConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	moduleName := vars["module"]

	var req UpdateConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := "admin" // TODO: Extract from JWT token

	db := g.dbManager.GetDB()
	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Failed to begin transaction", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			log.Printf("ERROR: Failed to rollback transaction: %v", err)
		}
	}()

	// Get current module version
	var currentVersion int
	var oldDesiredState json.RawMessage
	err = tx.QueryRow(`
		SELECT module_version, desired_state
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`,
		agentID, moduleName,
	).Scan(&currentVersion, &oldDesiredState)

	newVersion := currentVersion + 1
	moduleExists := true

	if err == sql.ErrNoRows {
		newVersion = 1
		moduleExists = false
	} else if err != nil {
		log.Printf("ERROR: Failed to query module version: %v", err)
		http.Error(w, "Failed to query module version", http.StatusInternalServerError)
		return
	}

	// Update or insert module configuration
	if moduleExists {
		_, err = tx.Exec(`
			UPDATE agent_config_modules
			SET module_version = $1,
			    desired_state = $2,
			    status = 'pending',
			    updated_at = NOW()
			WHERE agent_id = $3 AND module_name = $4`,
			newVersion, req.DesiredState, agentID, moduleName,
		)
	} else {
		// Ensure agent configuration exists
		_, _ = tx.Exec(`
			INSERT INTO agent_configurations (agent_id, status)
			VALUES ($1, 'active')
			ON CONFLICT (agent_id) DO NOTHING`, agentID,
		)

		// Insert new module
		_, err = tx.Exec(`
			INSERT INTO agent_config_modules
			(agent_id, module_name, module_version, desired_state, status, auto_apply, created_at, updated_at)
			VALUES ($1, $2, $3, $4, 'pending', true, NOW(), NOW())`,
			agentID, moduleName, newVersion, req.DesiredState,
		)
	}

	if err != nil {
		log.Printf("ERROR: Failed to update module: %v", err)
		http.Error(w, "Failed to update module", http.StatusInternalServerError)
		return
	}

	// Insert into history
	var appliedStateValue interface{}
	if len(oldDesiredState) > 0 {
		appliedStateValue = oldDesiredState
	} else {
		appliedStateValue = nil
	}

	_, err = tx.Exec(`
		INSERT INTO agent_config_history
		(agent_id, module_name, module_version, desired_state, applied_state,
		 change_type, changed_by, change_reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())`,
		agentID, moduleName, newVersion, req.DesiredState, appliedStateValue,
		"update", userID, req.ChangeReason,
	)

	if err != nil {
		log.Printf("ERROR: Failed to insert history: %v", err)
		http.Error(w, "Failed to insert history", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		log.Printf("ERROR: Failed to commit transaction: %v", err)
		http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	// Send WebSocket notification if requested
	if req.NotifyAgent {
		g.notifyAgentConfigUpdated(agentID, moduleName)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success":        true,
		"module_version": newVersion,
		"message":        "Configuration updated successfully",
	}); err != nil {
		log.Printf("ERROR: Failed to encode response: %v", err)
	}
}

// handleResolveDrift resolves a drift item
func (g *Gateway) handleResolveDrift(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	driftIDStr := vars["drift_id"]

	driftID, err := strconv.Atoi(driftIDStr)
	if err != nil {
		http.Error(w, "Invalid drift ID", http.StatusBadRequest)
		return
	}

	var req ResolveDriftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := "admin" // TODO: Extract from JWT token

	db := g.dbManager.GetDB()

	// Resolve drift
	_, err = db.Exec(`
		UPDATE agent_config_drift
		SET resolved_at = NOW(),
		    resolution = $1,
		    resolved_by = $2,
		    resolution_notes = $3
		WHERE id = $4 AND agent_id = $5`,
		req.Resolution, userID, req.Notes, driftID, agentID,
	)

	if err != nil {
		log.Printf("ERROR: Failed to resolve drift: %v", err)
		http.Error(w, "Failed to resolve drift", http.StatusInternalServerError)
		return
	}

	// If accepted_update_desired, merge actual value into desired state
	if req.Resolution == "accepted_update_desired" {
		// Get drift details
		var moduleName string
		var actualValue json.RawMessage
		if err := db.QueryRow(`
			SELECT agent_id, module_name, actual_value
			FROM agent_config_drift
			WHERE id = $1`, driftID,
		).Scan(&agentID, &moduleName, &actualValue); err != nil {
			log.Printf("ERROR: Failed to query drift details: %v", err)
		} else {
			// TODO: Implement merge logic to update desired_state with actual_value
			log.Printf("INFO: Would merge actual value into desired state for %s/%s", agentID, moduleName)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Drift resolved successfully",
	}); err != nil {
		log.Printf("ERROR: Failed to encode response: %v", err)
	}
}

// handleRollbackConfig rolls back a module to a previous version
func (g *Gateway) handleRollbackConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req RollbackConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	db := g.dbManager.GetDB()

	// Get historical config
	var historicalState json.RawMessage
	if err := db.QueryRow(`
		SELECT desired_state
		FROM agent_config_history
		WHERE agent_id = $1 AND module_name = $2 AND module_version = $3`,
		agentID, req.ModuleName, req.TargetVersion,
	).Scan(&historicalState); err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Historical version not found", http.StatusNotFound)
			return
		}
		log.Printf("ERROR: Failed to query historical state: %v", err)
		http.Error(w, "Failed to query historical state", http.StatusInternalServerError)
		return
	}

	// Apply rollback (create new version with old state)
	userID := "admin" // TODO: Extract from JWT token

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Failed to begin transaction", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			log.Printf("ERROR: Failed to rollback transaction: %v", err)
		}
	}()

	// Get current version
	var currentVersion int
	if err := tx.QueryRow(`
		SELECT module_version FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`,
		agentID, req.ModuleName,
	).Scan(&currentVersion); err != nil {
		log.Printf("ERROR: Failed to query current version: %v", err)
		http.Error(w, "Failed to query current version", http.StatusInternalServerError)
		return
	}

	newVersion := currentVersion + 1

	// Insert rollback history
	_, err = tx.Exec(`
		INSERT INTO agent_config_history
		(agent_id, module_name, module_version, desired_state, change_type,
		 changed_by, change_reason, created_at)
		VALUES ($1, $2, $3, $4, 'rollback', $5, $6, NOW())`,
		agentID, req.ModuleName, newVersion, historicalState, userID,
		fmt.Sprintf("Rollback to version %d: %s", req.TargetVersion, req.Reason),
	)

	if err != nil {
		log.Printf("ERROR: Failed to insert rollback history: %v", err)
		http.Error(w, "Failed to insert rollback history", http.StatusInternalServerError)
		return
	}

	// Update module with rolled-back state
	_, err = tx.Exec(`
		UPDATE agent_config_modules
		SET module_version = $1,
		    desired_state = $2,
		    status = 'pending',
		    updated_at = NOW()
		WHERE agent_id = $3 AND module_name = $4`,
		newVersion, historicalState, agentID, req.ModuleName,
	)

	if err != nil {
		log.Printf("ERROR: Failed to update module for rollback: %v", err)
		http.Error(w, "Failed to update module for rollback", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		log.Printf("ERROR: Failed to commit rollback: %v", err)
		http.Error(w, "Failed to commit rollback", http.StatusInternalServerError)
		return
	}

	// Notify agent
	g.notifyAgentConfigUpdated(agentID, req.ModuleName)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success":        true,
		"message":        fmt.Sprintf("Rolled back to version %d", req.TargetVersion),
		"module_version": newVersion,
	}); err != nil {
		log.Printf("ERROR: Failed to encode response: %v", err)
	}
}
