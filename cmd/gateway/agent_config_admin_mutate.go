package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// ADMIN API ENDPOINTS (UI → Gateway)
// ============================================================================

// handleUpdateAgentConfig updates agent configuration with Two-Phase Commit
// respondJSON encodes and sends JSON response, logging any encoding errors
func (g *Gateway) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (g *Gateway) handleUpdateAgentConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	moduleName := vars["module"]

	var req UpdateConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if moduleName == "firewall_config" {
		if err := validateFirewallConfigModule(req.DesiredState); err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
	}

	userID := configChangeActor(r)

	db := g.dbManager.GetDB()

	// Get current module version (read-only query)
	var currentVersion int
	err := db.QueryRowContext(r.Context(), `
		SELECT module_version
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`,
		agentID, moduleName,
	).Scan(&currentVersion)

	newVersion := currentVersion + 1
	if err == sql.ErrNoRows {
		newVersion = 1
	} else if err != nil {
		logger.Error("Failed to query module version: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query module version", nil)
		return
	}

	// Create pending config update context (NOT in database yet!)
	pendingID := uuid.New().String()
	responseChan := make(chan *ConfigUpdateResponse, 1)

	ctx := &ConfigUpdateContext{
		AgentID:       agentID,
		ModuleName:    moduleName,
		ModuleVersion: newVersion,
		DesiredState:  req.DesiredState,
		ChangeReason:  req.ChangeReason,
		UserEmail:     userID,
		RequestedAt:   time.Now(),
		ResponseChan:  responseChan,
	}

	// Store in pending updates map
	g.pendingConfigUpdatesMutex.Lock()
	g.pendingConfigUpdates[pendingID] = ctx
	g.pendingConfigUpdatesMutex.Unlock()

	// Cleanup function. After a timeout the entry stays for a while, so a
	// late confirmation from the site is still committed (lateConfigWindow).
	defer func() {
		g.pendingConfigUpdatesMutex.Lock()
		if !ctx.TimedOut {
			delete(g.pendingConfigUpdates, pendingID)
		}
		g.pendingConfigUpdatesMutex.Unlock()
	}()

	logger.Info("Created pending config update %s for agent %s module %s (version %d)", pendingID, agentID, moduleName, newVersion)

	// Send WebSocket notification to agent with config
	if err := g.notifyAgentConfigUpdatedPending(pendingID, ctx); err != nil {
		logger.Error("Failed to send config to agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to send config to agent", err)
		return
	}

	logger.Info("Waiting for agent response (30s timeout) for pending update %s", pendingID)

	// Wait for agent response with timeout (Long Polling)
	select {
	case response := <-responseChan:
		if !response.Success {
			logger.Error("Agent failed to apply config: %s", response.Error)
			respondWithError(w, http.StatusInternalServerError, "Agent failed to apply config: "+response.Error, nil)
			return
		}

		logger.Info("Agent confirmed config application (status: %s, duration: %dms)", response.ApplyStatus, response.DurationMS)

		// NOW write to database (Two-Phase Commit - Phase 2)
		if err := g.commitConfigToDatabase(ctx, response); err != nil {
			logger.Error("Failed to commit config to database: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Config applied but failed to persist to database", nil)
			return
		}

		// Success! A partial apply (agent success with an error message) is
		// passed through as warning so the caller does not claim "all applied".
		w.Header().Set("Content-Type", "application/json")
		result := map[string]interface{}{
			"success":         true,
			"module_version":  newVersion,
			"message":         "Configuration applied successfully",
			"apply_status":    response.ApplyStatus,
			"duration_ms":     response.DurationMS,
			"changes_applied": response.ChangesApplied,
		}
		if response.Error != "" {
			result["message"] = "Configuration applied partially"
			result["warning"] = response.Error
		}
		g.respondJSON(w, result)

	case <-time.After(30 * time.Second):
		// The site may still apply the change (a slow sysctl or firewall
		// apply). Its confirmation used to be dropped, so the site ran the
		// new values while the database kept the old ones; now it is
		// committed when it arrives.
		g.pendingConfigUpdatesMutex.Lock()
		ctx.TimedOut = true
		g.pendingConfigUpdatesMutex.Unlock()
		time.AfterFunc(lateConfigWindow, func() {
			g.pendingConfigUpdatesMutex.Lock()
			delete(g.pendingConfigUpdates, pendingID)
			g.pendingConfigUpdatesMutex.Unlock()
		})
		// A confirmation that arrived in the same instant is in the channel.
		select {
		case response := <-responseChan:
			go g.commitLateConfig(pendingID, ctx, response)
		default:
		}
		logger.Error("Timeout waiting for agent response for pending update %s", pendingID)
		respondWithError(w, http.StatusRequestTimeout, "The site has not confirmed the change within 30 seconds. If it applies it later, the change is saved then; reload the page in a minute to see the result.", nil)
		return
	}
}

// handleResolveDrift resolves a drift item
func (g *Gateway) handleResolveDrift(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	driftIDStr := vars["drift_id"]

	driftID, err := strconv.Atoi(driftIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid drift ID", nil)
		return
	}

	var req ResolveDriftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	userID := configChangeActor(r)

	db := g.dbManager.GetDB()

	// Resolve drift
	result, err := db.ExecContext(r.Context(), `
		UPDATE agent_config_drift
		SET resolved_at = NOW(),
		    resolution = $1,
		    resolved_by = $2,
		    resolution_notes = $3
		WHERE id = $4 AND agent_id = $5`,
		req.Resolution, userID, req.Notes, driftID, agentID,
	)

	if err != nil {
		logger.Error("Failed to resolve drift: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to resolve drift", nil)
		return
	}

	// No drift row matched this id+agent -> nothing was resolved; report 404
	// instead of a misleading success.
	if rowsAffected, _ := result.RowsAffected(); rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Drift not found", nil)
		return
	}

	// reverted: send the module's saved configuration to the agent again, so
	// the Firewall page's rules are re-applied. Before, the drift was only
	// marked and nothing reached the agent. A rule another subsystem added is
	// not part of that configuration and stays.
	if req.Resolution == "reverted" {
		var moduleName string
		if err := db.QueryRowContext(r.Context(),
			`SELECT module_name FROM agent_config_drift WHERE id = $1`, driftID).Scan(&moduleName); err == nil {
			g.notifyAgentConfigUpdated(agentID, moduleName)
		} else {
			logger.Warning("Drift %d reverted, but its module could not be read: %v", driftID, err)
		}
	}

	// accepted_update_desired used to write the drift's actual_value into the
	// module's desired_state. Drift is reported per iptables rule, so that
	// replaced the whole firewall configuration with one rule (or null for a
	// removed rule), usually one that another subsystem (CrowdSec, VPN, access
	// rules) owns. The drift is now only marked as accepted; the desired
	// state stays as it is.
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Drift resolved successfully",
	})
}

// handleRollbackConfig rolls back a module to a previous version
func (g *Gateway) handleRollbackConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req RollbackConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Get historical config
	var historicalState json.RawMessage
	if err := db.QueryRowContext(r.Context(), `
		SELECT desired_state
		FROM agent_config_history
		WHERE agent_id = $1 AND module_name = $2 AND module_version = $3`,
		agentID, req.ModuleName, req.TargetVersion,
	).Scan(&historicalState); err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "Historical version not found", nil)
			return
		}
		logger.Error("Failed to query historical state: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query historical state", nil)
		return
	}

	// Apply rollback (create new version with old state)
	userID := configChangeActor(r)

	tx, err := db.Begin()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to begin transaction", nil)
		return
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			logger.Error("Failed to rollback transaction: %v", err)
		}
	}()

	// Get current version
	var currentVersion int
	if err := tx.QueryRowContext(r.Context(), `
		SELECT module_version FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`,
		agentID, req.ModuleName,
	).Scan(&currentVersion); err != nil {
		logger.Error("Failed to query current version: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query current version", nil)
		return
	}

	newVersion := currentVersion + 1

	// Insert rollback history
	_, err = tx.ExecContext(r.Context(), `
		INSERT INTO agent_config_history
		(agent_id, module_name, module_version, desired_state, change_type,
		 changed_by, change_reason, created_at)
		VALUES ($1, $2, $3, $4, 'rollback', $5, $6, NOW())`,
		agentID, req.ModuleName, newVersion, historicalState, userID,
		fmt.Sprintf("Rollback to version %d: %s", req.TargetVersion, req.Reason),
	)

	if err != nil {
		logger.Error("Failed to insert rollback history: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to insert rollback history", nil)
		return
	}

	// Update module with rolled-back state
	_, err = tx.ExecContext(r.Context(), `
		UPDATE agent_config_modules
		SET module_version = $1,
		    desired_state = $2,
		    status = 'pending',
		    updated_at = NOW()
		WHERE agent_id = $3 AND module_name = $4`,
		newVersion, historicalState, agentID, req.ModuleName,
	)

	if err != nil {
		logger.Error("Failed to update module for rollback: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update module for rollback", nil)
		return
	}

	if err := tx.Commit(); err != nil {
		logger.Error("Failed to commit rollback: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to commit rollback", nil)
		return
	}

	// Notify agent
	g.notifyAgentConfigUpdated(agentID, req.ModuleName)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":        true,
		"message":        fmt.Sprintf("Rolled back to version %d", req.TargetVersion),
		"module_version": newVersion,
	})
}

// configChangeActor names the signed-in user for the configuration history.
// Until v0.9.6.39 every change, drift resolution and rollback was recorded
// as "admin", whoever made it.
func configChangeActor(r *http.Request) string {
	if claims, ok := GetUserClaims(r); ok && claims != nil {
		if claims.Email != "" {
			return claims.Email
		}
		if claims.UserID != "" {
			return claims.UserID
		}
	}
	return "unknown"
}

// lateConfigWindow is how long a timed-out config change still waits for the
// site's confirmation.
const lateConfigWindow = 10 * time.Minute

// commitLateConfig stores a change the site confirmed after the HTTP request
// had timed out. A newer change of the same module that was saved meanwhile
// wins; a failed apply changes nothing.
func (g *Gateway) commitLateConfig(pendingID string, ctx *ConfigUpdateContext, response *ConfigUpdateResponse) {
	g.pendingConfigUpdatesMutex.Lock()
	delete(g.pendingConfigUpdates, pendingID)
	g.pendingConfigUpdatesMutex.Unlock()

	if response == nil || !response.Success {
		logger.Warning("Late config_applied for %s (agent %s, module %s) reports failure; nothing stored", pendingID, ctx.AgentID, ctx.ModuleName)
		return
	}
	db := g.dbManager.GetDB()
	var current int
	err := db.QueryRowContext(context.Background(),
		`SELECT module_version FROM agent_config_modules WHERE agent_id = $1 AND module_name = $2`,
		ctx.AgentID, ctx.ModuleName).Scan(&current)
	if err != nil && err != sql.ErrNoRows {
		logger.Error("Late config_applied for %s: reading the module version failed: %v", pendingID, err)
		return
	}
	if err == nil && current >= ctx.ModuleVersion {
		logger.Info("Late config_applied for %s: version %d is already stored (have %d); not overwritten", pendingID, ctx.ModuleVersion, current)
		return
	}
	// Checked again inside the transaction: a save may land in between.
	ctx.onlyIfNewer = true
	if err := g.commitConfigToDatabase(ctx, response); err != nil {
		if errors.Is(err, errConfigSuperseded) {
			logger.Info("Late config_applied for %s: a newer change was stored meanwhile; not overwritten", pendingID)
			return
		}
		logger.Error("Late config_applied for %s: storing failed: %v", pendingID, err)
		return
	}
	logger.Info("Stored config change %s confirmed late by agent %s (module %s, version %d)", pendingID, ctx.AgentID, ctx.ModuleName, ctx.ModuleVersion)
}
