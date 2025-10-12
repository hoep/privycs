package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// SERVICE MANAGEMENT HTTP HANDLERS
// ============================================================================
// This file contains HTTP handlers for CrowdSec service control operations
// Admins can start, stop, restart, enable, disable, and deploy CrowdSec

// handleCrowdSecServiceStart starts the CrowdSec service
func (g *Gateway) handleCrowdSecServiceStart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to start CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "start")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// handleCrowdSecServiceStop stops the CrowdSec service
func (g *Gateway) handleCrowdSecServiceStop(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to stop CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "stop")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// handleCrowdSecServiceRestart restarts the CrowdSec service
func (g *Gateway) handleCrowdSecServiceRestart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to restart CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "restart")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// handleCrowdSecServiceEnable enables the CrowdSec service (start on boot)
func (g *Gateway) handleCrowdSecServiceEnable(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to enable CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "enable")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// handleCrowdSecServiceDisable disables the CrowdSec service (do not start on boot)
func (g *Gateway) handleCrowdSecServiceDisable(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to disable CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "disable")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// CrowdSecDeployRequest represents the deployment configuration request
type CrowdSecDeployRequest struct {
	ConfigureIPSet bool `json:"configure_ipset"`
	StartService   bool `json:"start_service"`
}

// handleCrowdSecDeploy installs and configures CrowdSec on the agent
func (g *Gateway) handleCrowdSecDeploy(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to deploy CrowdSec on agent %s", agentID)

	// Parse request body
	req, err := g.parseCrowdSecDeployRequest(r)
	if err != nil {
		log.Printf("ERROR: Failed to parse deploy request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Find agent connection
	agent, exists := g.lookupAgent(agentID)
	if !exists {
		g.respondAgentNotFound(w, agentID)
		return
	}

	// Send deploy command to agent
	if err := g.sendCrowdSecDeployCommand(agent, agentID, req); err != nil {
		g.respondDeployCommandFailed(w, agentID, err)
		return
	}

	log.Printf("INFO: Sent CrowdSec deploy command to agent %s (configure_ipset=%v, start_service=%v)",
		agentID, req.ConfigureIPSet, req.StartService)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "CrowdSec deployment initiated",
	})
}

// parseCrowdSecDeployRequest parses and validates the deployment request body
func (g *Gateway) parseCrowdSecDeployRequest(r *http.Request) (*CrowdSecDeployRequest, error) {
	var req CrowdSecDeployRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}
	return &req, nil
}

// lookupAgent finds the agent connection by ID
func (g *Gateway) lookupAgent(agentID string) (*AgentConnection, bool) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()
	return agent, exists
}

// respondAgentNotFound sends a 404 response when agent is not found
func (g *Gateway) respondAgentNotFound(w http.ResponseWriter, agentID string) {
	log.Printf("ERROR: Agent %s not connected", agentID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": "Agent not connected",
	})
}

// respondDeployCommandFailed sends a 500 response when deploy command fails
func (g *Gateway) respondDeployCommandFailed(w http.ResponseWriter, agentID string, err error) {
	log.Printf("ERROR: Failed to send CrowdSec deploy command to agent %s: %v", agentID, err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": fmt.Sprintf("Failed to send deploy command: %v", err),
	})
}

// sendCrowdSecDeployCommand sends the deployment command via WebSocket
func (g *Gateway) sendCrowdSecDeployCommand(agent *AgentConnection, agentID string, req *CrowdSecDeployRequest) error {
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command":         "crowdsec_deploy",
			"configure_ipset": req.ConfigureIPSet,
			"start_service":   req.StartService,
		},
	}

	if err := agent.Conn.WriteJSON(message); err != nil {
		return fmt.Errorf("WebSocket write failed: %w", err)
	}

	return nil
}

// sendCrowdSecServiceCommand sends a service management command to the agent via WebSocket
func (g *Gateway) sendCrowdSecServiceCommand(agentID string, action string) (bool, string) {
	// Find agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("ERROR: Agent %s not connected", agentID)
		return false, "Agent not connected"
	}

	// Send WebSocket command to agent
	message := GatewayMessage{
		Type: "crowdsec_service_control",
		Data: map[string]interface{}{
			"action":  action,
			"sent_at": time.Now().Format(time.RFC3339),
		},
	}

	if err := agent.Conn.WriteJSON(message); err != nil {
		log.Printf("ERROR: Failed to send CrowdSec service command to agent %s: %v", agentID, err)
		return false, fmt.Sprintf("Failed to send command: %v", err)
	}

	log.Printf("INFO: Sent CrowdSec service %s command to agent %s", action, agentID)
	return true, fmt.Sprintf("CrowdSec service %s command sent successfully", action)
}
