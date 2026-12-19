package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// =============================================================================
// LOG ROTATION API HANDLERS
// =============================================================================
//
// HTTP API endpoints for Log Rotation configuration management per Agent/Site.
// Gateway-only component (Agent receives config via WebSocket, not HTTP).
//
// ENDPOINTS (ALL REQUIRE ADMIN AUTHENTICATION):
// GET    /api/v1/sites/{agent_id}/log-rotation       - Get config for agent
// PUT    /api/v1/sites/{agent_id}/log-rotation       - Update config for agent
// DELETE /api/v1/sites/{agent_id}/log-rotation       - Delete config for agent
// POST   /api/v1/sites/{agent_id}/log-rotation/sync  - Trigger manual sync
// GET    /api/v1/sites/{agent_id}/log-rotation/status - Get rotation status
//
// COMPLIANCE (CLAUDE.md):
// - ALL endpoints require admin authentication (RequireAdmin middleware)
// - Input validation and sanitization
// - SQL injection prevention via parameterized queries
// - No hardcoded values

// LogRotationAPIHandler provides HTTP handlers for log rotation endpoints
type LogRotationAPIHandler struct {
	getDB   func() *sql.DB
	repo    *LogRotationRepository
	gateway *Gateway
}

// NewLogRotationAPIHandler creates a new log rotation API handler
func NewLogRotationAPIHandler(getDB func() *sql.DB, gateway *Gateway) *LogRotationAPIHandler {
	return &LogRotationAPIHandler{
		getDB:   getDB,
		repo:    NewLogRotationRepository(getDB()),
		gateway: gateway,
	}
}

// =============================================================================
// CONFIGURATION CRUD ENDPOINTS
// =============================================================================

// HandleGetLogRotationConfig returns log rotation config for a specific agent
// GET /api/v1/sites/{agent_id}/log-rotation
func (h *LogRotationAPIHandler) HandleGetLogRotationConfig(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" {
		h.writeError(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	if !isValidAgentID(agentID) {
		h.writeError(w, "invalid agent_id format", http.StatusBadRequest)
		return
	}

	config, err := h.repo.GetLogRotationConfig(ctx, agentID)
	if err != nil {
		logger.Error("Failed to get log rotation config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to retrieve log rotation configuration", http.StatusInternalServerError)
		return
	}

	// Get sync status from DB
	syncStatus, err := h.repo.GetSyncStatus(ctx, agentID)
	if err != nil {
		logger.Warning("Failed to get sync status for agent %s: %v", agentID, err)
	}

	if config == nil {
		// Return default config if none exists
		config = DefaultLogRotationConfig()
	}

	statusMessage, err := h.repo.GetStatusMessage(ctx, agentID)
	if err != nil {
		logger.Warning("Failed to get log rotation status message for agent %s: %v", agentID, err)
	}

	response := map[string]interface{}{
		"success":        true,
		"config":         config,
		"sync_status":    syncStatus,
		"status_message": statusMessage,
	}

	h.writeJSON(w, response)
}

// HandleUpdateLogRotationConfig updates log rotation config for an agent
// PUT /api/v1/sites/{agent_id}/log-rotation
func (h *LogRotationAPIHandler) HandleUpdateLogRotationConfig(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" {
		h.writeError(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	if !isValidAgentID(agentID) {
		h.writeError(w, "invalid agent_id format", http.StatusBadRequest)
		return
	}

	var req LogRotationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Validate configurations
	if req.CrowdSec != nil {
		if err := req.CrowdSec.Validate(); err != nil {
			h.writeError(w, "invalid crowdsec config: "+err.Error(), http.StatusBadRequest)
			return
		}
	}
	if req.Suricata != nil {
		if err := req.Suricata.Validate(); err != nil {
			h.writeError(w, "invalid suricata config: "+err.Error(), http.StatusBadRequest)
			return
		}
	}
	if req.Privycs != nil {
		if err := req.Privycs.Validate(); err != nil {
			h.writeError(w, "invalid privycs config: "+err.Error(), http.StatusBadRequest)
			return
		}
	}

	// Get user from context
	updatedBy := getLogRotationUserFromContext(r)

	// Build full config
	config := &LogRotationFullConfig{
		CrowdSec:  req.CrowdSec,
		Suricata:  req.Suricata,
		Privycs:   req.Privycs,
		UpdatedAt: time.Now(),
		UpdatedBy: updatedBy,
	}

	// Update in database
	newVersion, err := h.repo.UpdateLogRotationConfig(ctx, agentID, config, updatedBy)
	if err != nil {
		logger.Error("Failed to update log rotation config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to update log rotation configuration", http.StatusInternalServerError)
		return
	}

	config.Version = newVersion

	// Trigger sync to agent via WebSocket
	if h.gateway != nil {
		go h.syncConfigToAgent(agentID, config)
	}

	logger.Info("Log rotation config updated for agent %s (version %d) by %s", agentID, newVersion, updatedBy)
	h.writeJSON(w, &LogRotationResponse{
		Success: true,
		Config:  config,
		Message: "Log rotation configuration updated",
	})
}

// HandleDeleteLogRotationConfig deletes log rotation config for an agent
// DELETE /api/v1/sites/{agent_id}/log-rotation
func (h *LogRotationAPIHandler) HandleDeleteLogRotationConfig(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" {
		h.writeError(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	if !isValidAgentID(agentID) {
		h.writeError(w, "invalid agent_id format", http.StatusBadRequest)
		return
	}

	err := h.repo.DeleteLogRotationConfig(ctx, agentID)
	if err != nil {
		logger.Error("Failed to delete log rotation config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to delete log rotation configuration", http.StatusInternalServerError)
		return
	}

	logger.Info("Log rotation config deleted for agent %s", agentID)
	h.writeJSON(w, &LogRotationResponse{
		Success: true,
		Message: "Log rotation configuration deleted",
	})
}

// =============================================================================
// SYNC ENDPOINT
// =============================================================================

// HandleSyncLogRotationConfig triggers a manual sync to agent
// POST /api/v1/sites/{agent_id}/log-rotation/sync
func (h *LogRotationAPIHandler) HandleSyncLogRotationConfig(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" {
		h.writeError(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	if !isValidAgentID(agentID) {
		h.writeError(w, "invalid agent_id format", http.StatusBadRequest)
		return
	}

	config, err := h.repo.GetLogRotationConfig(ctx, agentID)
	if err != nil || config == nil {
		h.writeError(w, "log rotation configuration not found", http.StatusNotFound)
		return
	}

	// Trigger sync via WebSocket
	if h.gateway != nil {
		go h.syncConfigToAgent(agentID, config)
	}

	logger.Info("Log rotation sync triggered for agent %s (version %d)", agentID, config.Version)
	h.writeJSON(w, map[string]interface{}{
		"success":        true,
		"message":        "Log rotation sync initiated",
		"config_version": config.Version,
	})
}

// HandleGetLogRotationStatus returns rotation status for an agent
// GET /api/v1/sites/{agent_id}/log-rotation/status
func (h *LogRotationAPIHandler) HandleGetLogRotationStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" {
		h.writeError(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	if !isValidAgentID(agentID) {
		h.writeError(w, "invalid agent_id format", http.StatusBadRequest)
		return
	}

	// Get current config
	config, err := h.repo.GetLogRotationConfig(ctx, agentID)
	if err != nil {
		logger.Error("Failed to get log rotation config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to retrieve configuration", http.StatusInternalServerError)
		return
	}

	// Get applied config
	appliedConfig, _ := h.repo.GetAppliedLogRotationConfig(ctx, agentID)

	// Build status response
	status := make(map[string]*LogRotationServiceStatus)

	if config != nil {
		if config.CrowdSec != nil && config.CrowdSec.Enabled {
			status["crowdsec"] = &LogRotationServiceStatus{
				ServiceName:  "crowdsec",
				ConfigFile:   "/etc/logrotate.d/crowdsec",
				ConfigExists: appliedConfig != nil && appliedConfig.CrowdSec != nil,
				Status:       getServiceSyncStatus(config.CrowdSec, appliedConfig),
			}
		}
		if config.Suricata != nil && config.Suricata.Enabled {
			status["suricata"] = &LogRotationServiceStatus{
				ServiceName:  "suricata",
				ConfigFile:   "/etc/logrotate.d/suricata",
				ConfigExists: appliedConfig != nil && appliedConfig.Suricata != nil,
				Status:       getServiceSyncStatus(config.Suricata, appliedConfig),
			}
		}
	}

	h.writeJSON(w, &LogRotationStatusResponse{
		Success: true,
		Status:  status,
	})
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

func (h *LogRotationAPIHandler) writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (h *LogRotationAPIHandler) writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(&LogRotationResponse{
		Success: false,
		Error:   message,
	})
}

func getLogRotationUserFromContext(r *http.Request) string {
	// The auth middleware stores only the JWT claims in the context; the
	// plain user keys below are never set by it, so every change used to be
	// recorded as "system".
	if claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims); ok && claims != nil {
		if claims.Email != "" {
			return claims.Email
		}
		if claims.UserID != "" {
			return claims.UserID
		}
	}
	if user, ok := r.Context().Value(ctxKeyUser).(string); ok && user != "" {
		return user
	}
	if userID, ok := r.Context().Value(ctxKeyUserID).(string); ok && userID != "" {
		return userID
	}
	return "system"
}

func getServiceSyncStatus(desired *LogRotationServiceConfig, applied *LogRotationFullConfig) string {
	if applied == nil {
		return "pending"
	}
	if desired == nil {
		return "unknown"
	}
	// Could implement deep comparison here
	return "synced"
}

// syncConfigToAgent sends the config to agent via WebSocket
func (h *LogRotationAPIHandler) syncConfigToAgent(agentID string, config *LogRotationFullConfig) {
	if h.gateway == nil {
		logger.Warning("Gateway not available for log rotation sync to agent %s", agentID)
		return
	}

	// Build sync message
	msg := &LogRotationSyncMessage{
		Type:          MessageTypeLogRotationConfigSync,
		AgentID:       agentID,
		Timestamp:     time.Now(),
		ConfigVersion: config.Version,
		CrowdSec:      config.CrowdSec,
		Suricata:      config.Suricata,
		Privycs:       config.Privycs,
	}

	// Send via WebSocket
	if err := h.gateway.SendLogRotationSync(agentID, msg); err != nil {
		logger.Error("Failed to send log rotation sync to agent %s: %v", agentID, err)
	} else {
		logger.Info("Log rotation sync sent to agent %s (version %d)", agentID, config.Version)
	}
}
