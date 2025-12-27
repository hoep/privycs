package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// =============================================================================
// DNS CONFIGURATION API HANDLERS
// =============================================================================
//
// HTTP API endpoints for CoreDNS configuration management per Agent/Site.
// Gateway-only component (Agent receives config via WebSocket, not HTTP).
//
// ENDPOINTS (ALL REQUIRE ADMIN AUTHENTICATION):
// GET    /api/v1/sites/{agent_id}/dns        - Get DNS config for agent
// POST   /api/v1/sites/{agent_id}/dns        - Create DNS config for agent
// PUT    /api/v1/sites/{agent_id}/dns        - Update DNS config for agent
// DELETE /api/v1/sites/{agent_id}/dns        - Delete DNS config for agent
// POST   /api/v1/sites/{agent_id}/dns/sync   - Trigger manual config sync
// GET    /api/v1/dns/configs                 - List all DNS configs
// GET    /api/v1/dns/metrics                 - Get all DNS metrics
// GET    /api/v1/sites/{agent_id}/dns/metrics - Get agent DNS metrics
// GET    /api/v1/sites/{agent_id}/dns/audit  - Get agent DNS audit log
//
// COMPLIANCE (CLAUDE.md):
// - ALL endpoints require admin authentication (RequireAdmin middleware)
// - Input validation and sanitization
// - SQL injection prevention via parameterized queries
// - No hardcoded values
// - File size <400 lines

// DNSAPIHandler provides HTTP handlers for DNS configuration endpoints
type DNSAPIHandler struct {
	getDB   func() *sql.DB
	repo    *DNSRepository
	gateway *Gateway
}

// NewDNSAPIHandler creates a new DNS API handler
func NewDNSAPIHandler(getDB func() *sql.DB, gateway *Gateway) *DNSAPIHandler {
	return &DNSAPIHandler{
		getDB:   getDB,
		repo:    NewDNSRepository(getDB()),
		gateway: gateway,
	}
}

// =============================================================================
// DNS CONFIGURATION CRUD ENDPOINTS
// =============================================================================

// HandleGetDNSConfig returns DNS configuration for a specific agent
// GET /api/v1/sites/{agent_id}/dns
func (h *DNSAPIHandler) HandleGetDNSConfig(w http.ResponseWriter, r *http.Request) {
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

	config, err := h.repo.GetDNSConfigByAgentID(ctx, agentID)
	if err != nil {
		log.Printf("[ERROR] Failed to get DNS config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to retrieve DNS configuration", http.StatusInternalServerError)
		return
	}

	if config == nil {
		h.writeError(w, fmt.Sprintf("DNS configuration not found for agent: %s", agentID), http.StatusNotFound)
		return
	}

	h.writeJSON(w, &DNSConfigResponse{Success: true, Config: config})
}

// HandleCreateDNSConfig creates a new DNS configuration for an agent
// POST /api/v1/sites/{agent_id}/dns
func (h *DNSAPIHandler) HandleCreateDNSConfig(w http.ResponseWriter, r *http.Request) {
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

	var req CreateDNSConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	req.AgentID = agentID

	// Validate upstream servers
	if len(req.UpstreamServers) == 0 {
		h.writeError(w, "at least one upstream server is required", http.StatusBadRequest)
		return
	}

	// Get user from context for audit
	createdBy := getDNSUserFromContext(r)

	config, err := h.repo.CreateDNSConfig(ctx, &req, createdBy)
	if err != nil {
		log.Printf("[ERROR] Failed to create DNS config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to create DNS configuration", http.StatusInternalServerError)
		return
	}

	log.Printf("[INFO] DNS configuration created for agent %s by %v", agentID, createdBy)
	w.WriteHeader(http.StatusCreated)
	h.writeJSON(w, &DNSConfigResponse{Success: true, Config: config, Message: "DNS configuration created"})
}

// HandleUpdateDNSConfig updates an existing DNS configuration
// PUT /api/v1/sites/{agent_id}/dns
func (h *DNSAPIHandler) HandleUpdateDNSConfig(w http.ResponseWriter, r *http.Request) {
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

	var req UpdateDNSConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	updatedBy := getDNSUserFromContext(r)

	config, err := h.repo.UpdateDNSConfig(ctx, agentID, &req, updatedBy)
	if err != nil {
		log.Printf("[ERROR] Failed to update DNS config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to update DNS configuration", http.StatusInternalServerError)
		return
	}

	log.Printf("[INFO] DNS configuration updated for agent %s by %v", agentID, updatedBy)
	h.writeJSON(w, &DNSConfigResponse{Success: true, Config: config, Message: "DNS configuration updated"})
}

// HandleDeleteDNSConfig deletes a DNS configuration
// DELETE /api/v1/sites/{agent_id}/dns
func (h *DNSAPIHandler) HandleDeleteDNSConfig(w http.ResponseWriter, r *http.Request) {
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

	err := h.repo.DeleteDNSConfig(ctx, agentID)
	if err != nil {
		log.Printf("[ERROR] Failed to delete DNS config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to delete DNS configuration", http.StatusInternalServerError)
		return
	}

	log.Printf("[INFO] DNS configuration deleted for agent %s", agentID)
	h.writeJSON(w, &DNSConfigResponse{Success: true, Message: "DNS configuration deleted"})
}

// HandleListDNSConfigs returns all DNS configurations
// GET /api/v1/dns/configs
func (h *DNSAPIHandler) HandleListDNSConfigs(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	configs, err := h.repo.ListAllDNSConfigs(ctx)
	if err != nil {
		log.Printf("[ERROR] Failed to list DNS configs: %v", err)
		h.writeError(w, "failed to list DNS configurations", http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, &DNSConfigListResponse{Success: true, Configs: configs, Total: len(configs)})
}

// =============================================================================
// SYNC ENDPOINT
// =============================================================================

// HandleSyncDNSConfig triggers a manual DNS config sync to agent
// POST /api/v1/sites/{agent_id}/dns/sync
func (h *DNSAPIHandler) HandleSyncDNSConfig(w http.ResponseWriter, r *http.Request) {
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

	config, err := h.repo.GetDNSConfigByAgentID(ctx, agentID)
	if err != nil || config == nil {
		h.writeError(w, "DNS configuration not found", http.StatusNotFound)
		return
	}

	// Mark as syncing
	if err := h.repo.MarkSyncStarted(ctx, agentID); err != nil {
		log.Printf("[WARN] Failed to mark sync started for agent %s: %v", agentID, err)
	}

	// Push config to agent via WebSocket
	if h.gateway != nil {
		if err := h.gateway.PushDNSConfigToAgent(agentID); err != nil {
			log.Printf("[ERROR] Failed to push DNS config to agent %s: %v", agentID, err)
			// Mark sync as failed
			if markErr := h.repo.MarkSyncFailed(ctx, agentID, err.Error()); markErr != nil {
				log.Printf("[WARN] Failed to mark sync failed for agent %s: %v", agentID, markErr)
			}
			h.writeJSON(w, &DNSSyncResponse{
				Success:       false,
				SyncStatus:    "failed",
				ConfigVersion: config.ConfigVersion,
				Message:       fmt.Sprintf("Failed to push config to agent: %v", err),
			})
			return
		}
		log.Printf("[INFO] DNS config pushed to agent %s (config version %d)", agentID, config.ConfigVersion)
	} else {
		log.Printf("[WARN] Gateway not available, cannot push DNS config to agent %s", agentID)
	}

	h.writeJSON(w, &DNSSyncResponse{
		Success:       true,
		SyncStatus:    "syncing",
		ConfigVersion: config.ConfigVersion,
		Message:       "DNS configuration sync initiated",
	})
}

// =============================================================================
// METRICS ENDPOINTS
// =============================================================================

// HandleGetAllDNSMetrics returns latest DNS metrics for all agents
// GET /api/v1/dns/metrics
func (h *DNSAPIHandler) HandleGetAllDNSMetrics(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	metrics, err := h.repo.GetAllLatestDNSMetrics(ctx)
	if err != nil {
		log.Printf("[ERROR] Failed to get all DNS metrics: %v", err)
		h.writeError(w, "failed to retrieve DNS metrics", http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, &DNSMetricsResponse{Success: true, Metrics: metrics, Total: len(metrics)})
}

// HandleGetAgentDNSMetrics returns DNS metrics for a specific agent
// GET /api/v1/sites/{agent_id}/dns/metrics
func (h *DNSAPIHandler) HandleGetAgentDNSMetrics(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" {
		h.writeError(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	metrics, err := h.repo.GetLatestDNSMetrics(ctx, agentID)
	if err != nil {
		log.Printf("[ERROR] Failed to get DNS metrics for agent %s: %v", agentID, err)
		h.writeError(w, "failed to retrieve DNS metrics", http.StatusInternalServerError)
		return
	}

	var metricsList []DNSMetrics
	if metrics != nil {
		metricsList = []DNSMetrics{*metrics}
	}

	h.writeJSON(w, &DNSMetricsResponse{Success: true, Metrics: metricsList, Total: len(metricsList)})
}

// HandleGetAgentDNSAudit returns DNS audit log for a specific agent
// GET /api/v1/sites/{agent_id}/dns/audit
func (h *DNSAPIHandler) HandleGetAgentDNSAudit(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" {
		h.writeError(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	auditLogs, err := h.repo.GetDNSAuditLog(ctx, agentID, 100)
	if err != nil {
		log.Printf("[ERROR] Failed to get DNS audit for agent %s: %v", agentID, err)
		h.writeError(w, "failed to retrieve DNS audit log", http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, map[string]interface{}{
		"success":    true,
		"audit_logs": auditLogs,
		"total":      len(auditLogs),
	})
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

func (h *DNSAPIHandler) writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("[ERROR] Failed to encode JSON response: %v", err)
	}
}

func (h *DNSAPIHandler) writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

func getDNSUserFromContext(r *http.Request) *string {
	// Try to get user from context (set by auth middleware)
	if user, ok := r.Context().Value("user").(string); ok && user != "" {
		return &user
	}
	if userID, ok := r.Context().Value("user_id").(string); ok && userID != "" {
		return &userID
	}
	return nil
}
