package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// ============================================================================
// WEBSOCKET NOTIFICATION HELPER - TWO-PHASE COMMIT
// ============================================================================

// notifyAgentConfigUpdated sends config update to agent from database (legacy/rollback support)
func (g *Gateway) notifyAgentConfigUpdated(agentID, moduleName string) {
	// Fetch the desired_state from database
	db := g.dbManager.GetDB()

	var desiredState json.RawMessage
	var moduleVersion int
	var autoApply bool

	err := db.QueryRowContext(context.Background(), `
		SELECT desired_state, module_version, auto_apply
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2
	`, agentID, moduleName).Scan(&desiredState, &moduleVersion, &autoApply)

	if err != nil {
		log.Printf("ERROR: Failed to fetch config for agent %s module %s: %v", agentID, moduleName, err)
		return
	}

	// Find agent connection
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	for _, agent := range g.agents {
		if agent.ID == agentID {
			// Send config via WebSocket WITHOUT pending_id (legacy behavior)
			message := GatewayMessage{
				Type:      "config_updated",
				AgentID:   agentID,
				Timestamp: time.Now(),
				Data: map[string]interface{}{
					"module_name":    moduleName,
					"module_version": moduleVersion,
					"desired_state":  desiredState,
					"auto_apply":     autoApply,
					// NO pending_id - agent will use legacy DB write path
				},
			}

			if err := agent.SendMessage(message); err != nil {
				log.Printf("ERROR: Failed to send config_updated notification to agent %s: %v", agentID, err)
			} else {
				log.Printf("INFO: Sent config_updated notification (legacy mode) to agent %s for module %s (version %d) via WebSocket", agentID, moduleName, moduleVersion)
			}
			break
		}
	}
}

// notifyAgentConfigUpdatedPending sends pending config update to agent (Two-Phase Commit - Phase 1)
func (g *Gateway) notifyAgentConfigUpdatedPending(pendingID string, ctx *ConfigUpdateContext) error {
	// Find agent connection
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	for _, agent := range g.agents {
		if agent.ID == ctx.AgentID {
			// Send full config via WebSocket with pending_id
			message := GatewayMessage{
				Type:      "config_updated",
				AgentID:   ctx.AgentID,
				Timestamp: time.Now(),
				Data: map[string]interface{}{
					"pending_id":     pendingID, // Two-Phase Commit tracking
					"module_name":    ctx.ModuleName,
					"module_version": ctx.ModuleVersion,
					"desired_state":  ctx.DesiredState,
					"auto_apply":     true,
				},
			}

			if err := agent.SendMessage(message); err != nil {
				return fmt.Errorf("failed to send WebSocket message: %w", err)
			}

			log.Printf("INFO: Sent pending config update %s to agent %s for module %s (version %d) via WebSocket", pendingID, ctx.AgentID, ctx.ModuleName, ctx.ModuleVersion)
			return nil
		}
	}

	return fmt.Errorf("agent %s not connected", ctx.AgentID)
}

// commitConfigToDatabase writes config to database after agent confirmation (Two-Phase Commit - Phase 2)
func (g *Gateway) commitConfigToDatabase(ctx *ConfigUpdateContext, response *ConfigUpdateResponse) error {
	db := g.dbManager.GetDB()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			log.Printf("ERROR: Failed to rollback transaction: %v", err)
		}
	}()

	// Check if module exists
	var currentVersion int
	var oldDesiredState json.RawMessage
	err = tx.QueryRowContext(context.Background(), `
		SELECT module_version, desired_state
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`,
		ctx.AgentID, ctx.ModuleName,
	).Scan(&currentVersion, &oldDesiredState)

	moduleExists := (err != sql.ErrNoRows)

	// Determine applied_state: use actual_state from agent if available, otherwise desired_state
	appliedState := ctx.DesiredState
	if len(response.ActualState) > 0 {
		appliedState = response.ActualState
		log.Printf("INFO: Using actual_state (%d bytes) from agent for applied_state", len(appliedState))
	} else {
		log.Printf("WARNING: No actual_state from agent, using desired_state for applied_state")
	}

	// Update or insert module configuration
	if moduleExists {
		_, err = tx.ExecContext(context.Background(), `
			UPDATE agent_config_modules
			SET module_version = $1,
			    desired_state = $2,
			    applied_state = $3,
			    status = $4,
			    apply_status_message = $5,
			    last_applied_at = NOW(),
			    updated_at = NOW()
			WHERE agent_id = $6 AND module_name = $7`,
			ctx.ModuleVersion, ctx.DesiredState, appliedState, "applied", response.ApplyStatus,
			ctx.AgentID, ctx.ModuleName,
		)
	} else {
		// Ensure agent configuration exists
		_, _ = tx.ExecContext(context.Background(), `
			INSERT INTO agent_configurations (agent_id, status)
			VALUES ($1, 'active')
			ON CONFLICT (agent_id) DO NOTHING`, ctx.AgentID,
		)

		// Insert new module
		_, err = tx.ExecContext(context.Background(), `
			INSERT INTO agent_config_modules
			(agent_id, module_name, module_version, desired_state, applied_state, status,
			 apply_status_message, auto_apply, last_applied_at, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, true, NOW(), NOW(), NOW())`,
			ctx.AgentID, ctx.ModuleName, ctx.ModuleVersion, ctx.DesiredState, appliedState,
			"applied", response.ApplyStatus,
		)
	}

	if err != nil {
		return fmt.Errorf("failed to update/insert module: %w", err)
	}

	// Insert into history
	var appliedStateValue interface{}
	if len(oldDesiredState) > 0 {
		appliedStateValue = oldDesiredState
	} else {
		appliedStateValue = nil
	}

	_, err = tx.ExecContext(context.Background(), `
		INSERT INTO agent_config_history
		(agent_id, module_name, module_version, desired_state, applied_state,
		 change_type, changed_by, change_reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())`,
		ctx.AgentID, ctx.ModuleName, ctx.ModuleVersion, ctx.DesiredState, appliedStateValue,
		"update", ctx.UserEmail, ctx.ChangeReason,
	)

	if err != nil {
		return fmt.Errorf("failed to insert history: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("SUCCESS: Committed config to database for agent %s module %s (version %d)", ctx.AgentID, ctx.ModuleName, ctx.ModuleVersion)
	return nil
}
