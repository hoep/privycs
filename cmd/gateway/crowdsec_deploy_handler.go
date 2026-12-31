package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// CrowdSecDeploySessionManager manages WebSocket sessions for CrowdSec deployment progress
// Same architecture as SuricataSessionManager
type CrowdSecDeploySessionManager struct {
	*SuricataSessionManager // Embed - same data structure and methods
}

// NewCrowdSecDeploySessionManager creates a new CrowdSec deploy session manager
func NewCrowdSecDeploySessionManager() *CrowdSecDeploySessionManager {
	return &CrowdSecDeploySessionManager{
		SuricataSessionManager: NewSuricataSessionManager(),
	}
}

// handleCrowdSecInstallProgress handles real-time deployment progress from the agent
func (g *Gateway) handleCrowdSecInstallProgress(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	step, _ := msg.Data["step"].(string)
	progress, _ := msg.Data["progress"].(float64)
	logMsg, _ := msg.Data["log"].(string)
	status, _ := msg.Data["status"].(string)
	errorMsg, _ := msg.Data["error"].(string)

	validSteps := map[string]bool{
		"check": true, "packages": true, "bouncer": true,
		"config": true, "collections": true, "service": true, "verify": true,
	}

	if !validSteps[step] {
		logger.Error("Invalid CrowdSec install step from agent %s: %s", agentID, step)
		return
	}

	if status == "error" {
		logger.Error("CrowdSec installation failed on agent %s at step %s: %s", agentID, step, errorMsg)
	} else {
		logger.Info("[PROGRESS] CrowdSec installation on agent %s: step=%s, progress=%d%%, status=%s",
			agentID, step, int(progress), status)
	}

	// Broadcast to the specific WebSocket session
	progressMessage := map[string]interface{}{
		"type":      "crowdsec_install_progress",
		"agent_id":  agentID,
		"step":      step,
		"progress":  int(progress),
		"log":       logMsg,
		"status":    status,
		"error":     errorMsg,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	if g.crowdsecSessionManager != nil {
		if err := g.crowdsecSessionManager.BroadcastToAgentSession(agentID, progressMessage); err != nil {
			logger.Error("Failed to broadcast CrowdSec progress to session: %v", err)
		}
	}
}

// RegisterCrowdSecDeployRoutes adds CrowdSec deployment streaming routes
func (g *Gateway) RegisterCrowdSecDeployRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// CrowdSec deploy with session-based progress streaming
	router.Handle("/api/v1/admin/crowdsec/deploy",
		authMiddleware.RequireAdmin(http.HandlerFunc(g.handleCrowdSecDeployWithSession))).Methods("POST")

	// WebSocket stream for CrowdSec deployment progress
	router.HandleFunc("/api/v1/admin/crowdsec/stream/{session_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(g.handleCrowdSecInstallStream)))).Methods("GET", "OPTIONS")

	logger.Info("CrowdSec deployment streaming endpoints registered")
}

// handleCrowdSecDeployWithSession starts a CrowdSec deployment and returns a session ID for progress streaming
func (g *Gateway) handleCrowdSecDeployWithSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AgentID        string `json:"agent_id"`
		ConfigureIPSet bool   `json:"configure_ipset"`
		StartService   bool   `json:"start_service"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"Invalid JSON"}`, nil)
		return
	}

	if req.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"agent_id is required"}`, nil)
		return
	}

	// Check agent is connected
	g.agentsMutex.RLock()
	agent, exists := g.agents[req.AgentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		respondSiteOffline(w)
		return
	}

	// Generate session ID
	sessionID := generateSessionID()

	// Register agent-session mapping
	if g.crowdsecSessionManager != nil {
		g.crowdsecSessionManager.RegisterAgentSession(req.AgentID, sessionID)
	}

	// Send deploy command to agent
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "crowdsec_deploy",
			"arguments": map[string]interface{}{
				"configure_ipset": req.ConfigureIPSet,
				"start_service":   req.StartService,
				"session_id":      sessionID,
			},
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"Failed to send command to agent"}`, nil)
		return
	}

	logger.Info("[CrowdSec Deploy] Initiated deployment for agent %s, session %s", req.AgentID, sessionID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"session_id": sessionID,
		"message":    "CrowdSec deployment initiated",
	})
}

// handleCrowdSecInstallStream handles WebSocket connections for CrowdSec deploy progress
func (g *Gateway) handleCrowdSecInstallStream(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["session_id"]

	if sessionID == "" {
		respondWithError(w, http.StatusBadRequest, "session_id required", nil)
		return
	}

	// Authenticate the WebSocket handshake via the httpOnly auth-token cookie (the
	// browser sends it automatically on the same-origin upgrade), falling back to a
	// ?token= query param for backward compatibility.
	claims, err := g.validateStreamAuth(r)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "authentication required", nil)
		return
	}
	if claims.Role != "admin" {
		respondWithError(w, http.StatusForbidden, "Insufficient permissions for this endpoint", nil)
		return
	}

	// Upgrade to WebSocket
	upgrader := websocket.Upgrader{
		CheckOrigin: checkOrigin,
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Info("[CrowdSec Stream] Failed to upgrade WebSocket: %v", err)
		return
	}
	defer func() { _ = conn.Close() }()

	logger.Info("[CrowdSec Stream] Client connected for session %s", sessionID)

	// Register session
	if g.crowdsecSessionManager != nil {
		g.crowdsecSessionManager.RegisterSession(sessionID, conn)
		defer g.crowdsecSessionManager.UnregisterSession(sessionID)
	}

	// Send initial message
	_ = conn.WriteJSON(map[string]interface{}{
		"type":       "connected",
		"session_id": sessionID,
		"timestamp":  time.Now().Format(time.RFC3339),
	})

	// Keep connection alive (read messages from client until disconnect)
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			logger.Info("[CrowdSec Stream] Client disconnected for session %s: %v", sessionID, err)
			break
		}
	}
}
