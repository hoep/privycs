package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// SERVICE MANAGEMENT HTTP HANDLERS
// ============================================================================
// This file contains HTTP handlers for CrowdSec service control operations
// Admins can start, stop, restart, enable, disable, and deploy CrowdSec

// serviceCommandTimeout covers a slow stop: systemd kills a service that does
// not end by itself after 90 seconds.
const serviceCommandTimeout = 100 * time.Second

// handleCrowdSecServiceStart starts the CrowdSec service
func (g *Gateway) handleCrowdSecServiceStart(w http.ResponseWriter, r *http.Request) {
	g.crowdSecServiceAction(w, r, "start", "CrowdSec is running")
}

// handleCrowdSecServiceStop stops the CrowdSec service
func (g *Gateway) handleCrowdSecServiceStop(w http.ResponseWriter, r *http.Request) {
	g.crowdSecServiceAction(w, r, "stop", "CrowdSec is stopped")
}

// handleCrowdSecServiceRestart restarts the CrowdSec service
func (g *Gateway) handleCrowdSecServiceRestart(w http.ResponseWriter, r *http.Request) {
	g.crowdSecServiceAction(w, r, "restart", "CrowdSec was restarted")
}

// handleCrowdSecServiceEnable enables the CrowdSec service (start on boot)
func (g *Gateway) handleCrowdSecServiceEnable(w http.ResponseWriter, r *http.Request) {
	g.crowdSecServiceAction(w, r, "enable", "CrowdSec starts with the site")
}

// handleCrowdSecServiceDisable disables the CrowdSec service (do not start on boot)
func (g *Gateway) handleCrowdSecServiceDisable(w http.ResponseWriter, r *http.Request) {
	g.crowdSecServiceAction(w, r, "disable", "CrowdSec no longer starts with the site")
}

// crowdSecServiceAction has the site run the action and answers with the
// outcome. It used to report success as soon as the message was sent.
func (g *Gateway) crowdSecServiceAction(w http.ResponseWriter, r *http.Request, action, done string) {
	agentID := mux.Vars(r)["agent_id"]
	_, err := g.SendCommandAndWait(agentID, "crowdsec_service", map[string]interface{}{"action": action}, serviceCommandTimeout)
	if isAgentOffline(err) {
		respondSiteOffline(w)
		return
	}
	if err != nil {
		logger.Error("CrowdSec service %s failed on agent %s: %v", action, agentID, err)
		respondWithError(w, http.StatusBadGateway, "The site could not "+action+" CrowdSec: "+commandFailure(err), err)
		return
	}
	logger.Info("CrowdSec service %s confirmed by agent %s", action, agentID)
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"success": true, "message": done})
}

// commandFailure is the reason the site gave, without our own prefix.
func commandFailure(err error) string {
	return strings.TrimPrefix(err.Error(), "agent command failed: ")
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

	logger.Info("Received request to deploy CrowdSec on agent %s", agentID)

	// Parse request body
	req, err := g.parseCrowdSecDeployRequest(r)
	if err != nil {
		logger.Error("Failed to parse deploy request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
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

	logger.Info("Sent CrowdSec deploy command to agent %s (configure_ipset=%v, start_service=%v)",
		agentID, req.ConfigureIPSet, req.StartService)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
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

// respondAgentNotFound answers 409 site_offline when the agent is not connected
func (g *Gateway) respondAgentNotFound(w http.ResponseWriter, agentID string) {
	logger.Error("Agent %s not connected", agentID)
	respondSiteOffline(w)
}

// respondDeployCommandFailed sends a 500 response when deploy command fails
func (g *Gateway) respondDeployCommandFailed(w http.ResponseWriter, agentID string, err error) {
	logger.Error("Failed to send CrowdSec deploy command to agent %s: %v", agentID, err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	g.respondJSON(w, map[string]interface{}{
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

	if err := agent.SendMessage(message); err != nil {
		return fmt.Errorf("WebSocket write failed: %w", err)
	}

	return nil
}
