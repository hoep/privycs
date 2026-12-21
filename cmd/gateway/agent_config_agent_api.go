package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AGENT-FACING API ENDPOINTS (Agent → Gateway)
// ============================================================================

// handleGetDesiredState returns the desired configuration state for a module

func (g *Gateway) handleGetDesiredState(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	moduleName := vars["module"]

	configRepo := repository.NewAgentConfigDriftSQL(g.dbManager.GetDB())

	// Get desired state for module
	var module AgentConfigModule
	err := configRepo.GetAgentConfigModuleRow(r.Context(), agentID, moduleName).Scan(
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
	_ = configRepo.TouchAgentLastSeen(r.Context(), agentID)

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

	configRepo := repository.NewAgentConfigDriftSQL(g.dbManager.GetDB())
	now := time.Now()

	// Update agent configuration module with actual state
	err := configRepo.UpdateModuleAppliedState(r.Context(),
		req.ActualState, req.ApplyStatus, "", now, now, agentID, moduleName,
	)

	if err != nil {
		logger.Error("Failed to update actual state: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update actual state", nil)
		return
	}

	// Log apply action
	_ = configRepo.InsertApplyAction(r.Context(),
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

	configRepo := repository.NewAgentConfigDriftSQL(g.dbManager.GetDB())

	// Insert drift items
	for _, item := range req.DriftItems {
		err := configRepo.InsertDriftItemBasic(r.Context(),
			agentID, req.ModuleName, item.DriftType, item.ResourceType, item.ResourcePath,
			item.ExpectedValue, item.ActualValue, req.DetectedAt,
		)

		if err != nil {
			logger.Error("Failed to insert drift item: %v", err)
		}
	}

	// Update module status if drift detected
	if len(req.DriftItems) > 0 {
		_ = configRepo.SetModuleDriftDetectedAt(r.Context(), req.DetectedAt, agentID, req.ModuleName)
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
		respondSiteOffline(w)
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
		respondSiteOffline(w)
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
		// The agent's refusal came back as 200 and the console removed the
		// row and reported success.
		if ok, present := response.Data["success"].(bool); present && !ok {
			msg, _ := response.Data["error"].(string)
			if msg == "" {
				msg = "the site could not remove the rule"
			}
			respondWithError(w, http.StatusBadGateway, msg, nil)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, response.Data)
	case <-time.After(10 * time.Second):
		respondWithError(w, http.StatusGatewayTimeout, "Timeout waiting for agent response", nil)
	}
}
