package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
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
	err := db.QueryRowContext(r.Context(), `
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
		respondWithError(w, http.StatusNotFound, "Module configuration not found", nil)
		return
	}

	if err != nil {
		logger.Error("Failed to query desired state: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query desired state", nil)
		return
	}

	// Update last_seen timestamp for agent
	_, _ = db.ExecContext(r.Context(), "UPDATE agent_configurations SET last_seen = NOW() WHERE agent_id = $1", agentID)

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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	db := g.dbManager.GetDB()
	now := time.Now()

	// Update agent configuration module with actual state
	_, err := db.ExecContext(r.Context(), `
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
		logger.Error("Failed to update actual state: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update actual state", nil)
		return
	}

	// Log apply action
	_, _ = db.ExecContext(r.Context(), `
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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Insert drift items
	for _, item := range req.DriftItems {
		_, err := db.ExecContext(r.Context(), `
			INSERT INTO agent_config_drift
			(agent_id, module_name, drift_type, resource_type, resource_path,
			 expected_value, actual_value, detected_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			agentID, req.ModuleName, item.DriftType, item.ResourceType, item.ResourcePath,
			item.ExpectedValue, item.ActualValue, req.DetectedAt,
		)

		if err != nil {
			logger.Error("Failed to insert drift item: %v", err)
		}
	}

	// Update module status if drift detected
	if len(req.DriftItems) > 0 {
		_, _ = db.ExecContext(r.Context(), `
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

// sendAgentCommand sends a command to an agent and returns response channel
func (g *Gateway) sendAgentCommand(agent *AgentConnection, messageType string, data map[string]interface{}) (chan *GatewayMessage, string, error) {
	requestID := fmt.Sprintf("%s-%d", messageType, time.Now().UnixNano())
	data["request_id"] = requestID

	responseChan := make(chan *GatewayMessage, 1)

	g.pendingCommandsMutex.Lock()
	g.pendingCommands[requestID] = responseChan
	g.pendingCommandsMutex.Unlock()

	msg := GatewayMessage{
		Type: messageType,
		Data: data,
	}

	if err := agent.SendMessage(msg); err != nil {
		g.pendingCommandsMutex.Lock()
		delete(g.pendingCommands, requestID)
		g.pendingCommandsMutex.Unlock()
		close(responseChan)
		return nil, "", err
	}

	return responseChan, requestID, nil
}

// cleanupPendingCommand removes pending command and closes response channel
func (g *Gateway) cleanupPendingCommand(requestID string, responseChan chan *GatewayMessage) {
	g.pendingCommandsMutex.Lock()
	delete(g.pendingCommands, requestID)
	g.pendingCommandsMutex.Unlock()
	close(responseChan)
}

// handleGetActiveFirewallRules sends request to agent to get current iptables rules
func (g *Gateway) handleGetActiveFirewallRules(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	responseChan, requestID, err := g.sendAgentCommand(agent, "get_active_firewall_rules", map[string]interface{}{})
	if err != nil {
		logger.Error("Failed to send get_active_firewall_rules request to agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", nil)
		return
	}
	defer g.cleanupPendingCommand(requestID, responseChan)

	select {
	case response := <-responseChan:
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, response.Data)
	case <-time.After(10 * time.Second):
		respondWithError(w, http.StatusGatewayTimeout, "Timeout waiting for agent response", nil)
	}
}

// handleRemoveActiveFirewallRule sends request to agent to remove an iptables rule
func (g *Gateway) handleRemoveActiveFirewallRule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req struct {
		Command string                 `json:"command"`
		Rule    map[string]interface{} `json:"rule"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	responseChan, requestID, err := g.sendAgentCommand(agent, "remove_firewall_rule", map[string]interface{}{
		"command": req.Command,
		"rule":    req.Rule,
	})
	if err != nil {
		logger.Error("Failed to send remove_firewall_rule request to agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", nil)
		return
	}
	defer g.cleanupPendingCommand(requestID, responseChan)

	select {
	case response := <-responseChan:
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, response.Data)
	case <-time.After(10 * time.Second):
		respondWithError(w, http.StatusGatewayTimeout, "Timeout waiting for agent response", nil)
	}
}
