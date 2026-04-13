package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"

	"github.com/gorilla/mux"
)

// KillSwitchHandler handles kill switch API requests
type KillSwitchHandler struct {
	gateway *Gateway
}

// NewKillSwitchHandler creates a new kill switch handler
func NewKillSwitchHandler(gateway *Gateway) *KillSwitchHandler {
	return &KillSwitchHandler{gateway: gateway}
}

// RegisterKillSwitchRoutes registers kill switch API routes with authentication
func (h *KillSwitchHandler) RegisterKillSwitchRoutes(router *mux.Router, auth *AuthMiddleware) {
	router.HandleFunc("/api/v1/killswitch/enable", auth.RequireAdmin(h.HandleEnableKillSwitch)).Methods("POST")
	router.HandleFunc("/api/v1/killswitch/disable", auth.RequireAdmin(h.HandleDisableKillSwitch)).Methods("POST")
	router.HandleFunc("/api/v1/killswitch/status/{user_id}", auth.RequireAdmin(h.HandleGetKillSwitchStatus)).Methods("GET")
}

// KillSwitchRequest represents a request to enable/disable kill switch
type KillSwitchRequest struct {
	UserID     string   `json:"user_id"`
	AgentID    string   `json:"agent_id"`
	ServerIP   string   `json:"server_ip,omitempty"`
	AllowedIPs []string `json:"allowed_ips,omitempty"`
}

// HandleEnableKillSwitch enables kill switch for a user on an agent
func (h *KillSwitchHandler) HandleEnableKillSwitch(w http.ResponseWriter, r *http.Request) {
	var req KillSwitchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	// Build command payload
	commandData := map[string]interface{}{
		"type":        "killswitch.enable",
		"server_ip":   req.ServerIP,
		"allowed_ips": req.AllowedIPs,
	}

	if err := h.gateway.SendCommandToAgent(req.AgentID, commandData); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to send kill switch command to agent", err)
		return
	}

	// Update user settings in DB if user_id provided
	if req.UserID != "" {
		h.updateKillSwitchSetting(r.Context(), req.UserID, true)
	}

	logger.Info("[KillSwitch] Enabled for agent %s (user: %s)", req.AgentID, req.UserID)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Kill switch enable command sent to agent",
	})
}

// HandleDisableKillSwitch disables kill switch for a user on an agent
func (h *KillSwitchHandler) HandleDisableKillSwitch(w http.ResponseWriter, r *http.Request) {
	var req KillSwitchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	commandData := map[string]interface{}{
		"type": "killswitch.disable",
	}

	if err := h.gateway.SendCommandToAgent(req.AgentID, commandData); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to send kill switch command to agent", err)
		return
	}

	// Update user settings in DB if user_id provided
	if req.UserID != "" {
		h.updateKillSwitchSetting(r.Context(), req.UserID, false)
	}

	logger.Info("[KillSwitch] Disabled for agent %s (user: %s)", req.AgentID, req.UserID)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Kill switch disable command sent to agent",
	})
}

// HandleGetKillSwitchStatus returns kill switch status for a user
func (h *KillSwitchHandler) HandleGetKillSwitchStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	if userID == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required", nil)
		return
	}

	db := h.gateway.connectionPool.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}

	var killSwitch bool
	err := db.QueryRowContext(r.Context(), "SELECT COALESCE(kill_switch, false) FROM user_settings WHERE user_id = $1", userID).Scan(&killSwitch)
	if err != nil {
		// User settings might not exist yet, default to false
		killSwitch = false
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"user_id":     userID,
			"kill_switch": killSwitch,
		},
	})
}

// updateKillSwitchSetting updates the kill_switch boolean in user_settings
func (h *KillSwitchHandler) updateKillSwitchSetting(ctx context.Context, userID string, enabled bool) {
	db := h.gateway.connectionPool.GetDB()
	if db == nil {
		logger.Info("[KillSwitch] Cannot update DB setting: database not available")
		return
	}

	_, err := db.ExecContext(ctx,
		"UPDATE user_settings SET kill_switch = $1, updated_at = NOW() WHERE user_id = $2",
		enabled, userID,
	)
	if err != nil {
		logger.Info("[KillSwitch] Failed to update user setting: %v", err)
	} else {
		logger.Info("[KillSwitch] Updated kill_switch=%v for user %s", enabled, userID)
	}
}

// dispatchKillSwitchToAgent is a helper to send kill switch commands from other parts of the gateway
// (e.g., when VPN disconnects and kill switch is enabled for that user)
func (g *Gateway) dispatchKillSwitchToAgent(agentID string, enable bool, serverIP string, allowedIPs []string) error {
	var cmdType string
	if enable {
		cmdType = "killswitch.enable"
	} else {
		cmdType = "killswitch.disable"
	}

	commandData := map[string]interface{}{
		"type":        cmdType,
		"server_ip":   serverIP,
		"allowed_ips": allowedIPs,
	}

	return g.SendCommandToAgent(agentID, commandData)
}

// GetFirstConnectedAgentID returns the first connected agent's ID, or empty string
func (g *Gateway) GetFirstConnectedAgentID() string {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	for id := range g.agents {
		return id
	}
	return ""
}

// KillSwitchToggleRequest is a simplified request for frontend toggle
type KillSwitchToggleRequest struct {
	UserID  string `json:"user_id"`
	Enabled bool   `json:"enabled"`
}

// HandleToggleKillSwitch is a simplified endpoint for frontend toggle
func (h *KillSwitchHandler) HandleToggleKillSwitch(w http.ResponseWriter, r *http.Request) {
	var req KillSwitchToggleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.UserID == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required", nil)
		return
	}

	// Find connected agent
	agentID := h.gateway.GetFirstConnectedAgentID()
	if agentID == "" {
		respondWithError(w, http.StatusServiceUnavailable, "No agent connected", nil)
		return
	}

	var cmdType string
	if req.Enabled {
		cmdType = "killswitch.enable"
	} else {
		cmdType = "killswitch.disable"
	}

	commandData := map[string]interface{}{
		"type": cmdType,
	}

	if err := h.gateway.SendCommandToAgent(agentID, commandData); err != nil {
		respondWithError(w, http.StatusInternalServerError,
			fmt.Sprintf("Failed to send command to agent: %v", err), err)
		return
	}

	h.updateKillSwitchSetting(r.Context(), req.UserID, req.Enabled)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Kill switch %s", map[bool]string{true: "enabled", false: "disabled"}[req.Enabled]),
	})
}
