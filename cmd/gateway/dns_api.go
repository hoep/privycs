package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
// Extended to also return dns_server_mode and dns_ipv4_primary/secondary from agent_configurations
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
		logger.Error("Failed to get DNS config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to retrieve DNS configuration", http.StatusInternalServerError)
		return
	}

	if config == nil {
		h.writeError(w, fmt.Sprintf("DNS configuration not found for agent: %s", agentID), http.StatusNotFound)
		return
	}

	// Also fetch dns_server_mode and DNS servers from agent_configurations
	var dnsServerMode string
	var dnsPrimary, dnsSecondary sql.NullString
	err = repository.NewDNSAgentConfigSQL(h.getDB()).
		GetAgentDNSModeAndServersRow(ctx, agentID).Scan(&dnsServerMode, &dnsPrimary, &dnsSecondary)
	if err != nil {
		// Not fatal - agent_configurations row might not exist yet
		dnsServerMode = "custom"
	}

	response := map[string]interface{}{
		"success":            true,
		"config":             config,
		"dns_server_mode":    dnsServerMode,
		"dns_ipv4_primary":   dnsPrimary.String,
		"dns_ipv4_secondary": dnsSecondary.String,
	}

	h.writeJSON(w, response)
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
		logger.Error("Failed to create DNS config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to create DNS configuration", http.StatusInternalServerError)
		return
	}

	logger.Info("DNS configuration created for agent %s by %v", agentID, createdBy)
	w.WriteHeader(http.StatusCreated)
	h.writeJSON(w, &DNSConfigResponse{Success: true, Config: config, Message: "DNS configuration created"})
}

// HandleUpdateDNSConfig updates an existing DNS configuration
// PUT /api/v1/sites/{agent_id}/dns
// Also accepts dns_server_mode, custom_dns_primary, custom_dns_secondary to update agent_configurations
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

	// Decode into a map first to handle both CoreDNS config and DNS server mode fields
	var rawReq map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&rawReq); err != nil {
		h.writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Extract dns_server_mode fields (handled separately from CoreDNS config)
	dnsServerMode, hasMode := rawReq["dns_server_mode"].(string)
	customDNSPrimary, _ := rawReq["custom_dns_primary"].(string)
	customDNSSecondary, _ := rawReq["custom_dns_secondary"].(string)

	// Remove dns_server fields before passing to CoreDNS config update
	delete(rawReq, "dns_server_mode")
	delete(rawReq, "custom_dns_primary")
	delete(rawReq, "custom_dns_secondary")

	// Re-encode remaining fields for CoreDNS config update
	reqJSON, _ := json.Marshal(rawReq)
	var req UpdateDNSConfigRequest
	if err := json.Unmarshal(reqJSON, &req); err != nil {
		h.writeError(w, "invalid DNS configuration: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateDNSConfigUpdate(&req, dnsServerMode, customDNSPrimary, customDNSSecondary); err != nil {
		h.writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedBy := getDNSUserFromContext(r)

	// Ensure a DNS configuration row exists for this agent (auto-create with defaults if missing)
	h.repo.EnsureDNSConfigExists(ctx, agentID, updatedBy)

	// Only update CoreDNS config if there are fields to update (not just dns_server_mode)
	var config *DNSConfiguration
	if len(rawReq) > 0 {
		var err error
		config, err = h.repo.UpdateDNSConfig(ctx, agentID, &req, updatedBy)
		if err != nil {
			logger.Error("Failed to update DNS config for agent %s: %v", agentID, err)
			h.writeError(w, "failed to update DNS configuration", http.StatusInternalServerError)
			return
		}
	} else {
		// No CoreDNS fields - just fetch the current config for the response
		config, _ = h.repo.GetDNSConfigByAgentID(ctx, agentID)
	}

	// Update dns_server_mode and DNS servers in agent_configurations if provided
	if hasMode && (dnsServerMode == "privycs" || dnsServerMode == "custom") {
		if dnsServerMode == "privycs" {
			// Look up agent's own IP and set it as the DNS server
			// Try agent_public_ip first, fall back to the agent's internal IP from connected agents
			var agentIP sql.NullString
			_ = repository.NewDNSAgentConfigSQL(h.getDB()).
				GetAgentPublicIPRow(ctx, agentID).Scan(&agentIP)
			if agentIP.Valid && agentIP.String != "" {
				customDNSPrimary = agentIP.String
			} else {
				// Fallback: use the agent's internal IP from connected agent state
				h.gateway.agentsMutex.RLock()
				if agent, ok := h.gateway.agents[agentID]; ok && agent.RemoteAddr != "" {
					// RemoteAddr is "ip:port", extract just the IP
					parts := strings.SplitN(agent.RemoteAddr, ":", 2)
					if len(parts) > 0 && parts[0] != "" {
						customDNSPrimary = parts[0]
					}
				}
				h.gateway.agentsMutex.RUnlock()

				// Final fallback: try wireguard_interfaces address for this agent
				if customDNSPrimary == "" {
					var wgAddr sql.NullString
					_ = repository.NewDNSAgentConfigSQL(h.getDB()).
						GetActiveInterfaceAddressRow(ctx, agentID).Scan(&wgAddr)
					if wgAddr.Valid && wgAddr.String != "" {
						// Address format is "10.100.10.150/24", strip the mask
						if idx := strings.Index(wgAddr.String, "/"); idx > 0 {
							customDNSPrimary = wgAddr.String[:idx]
						} else {
							customDNSPrimary = wgAddr.String
						}
					}
				}
			}
			customDNSSecondary = ""
		}
		modeErr := repository.NewDNSAgentConfigSQL(h.getDB()).SetAgentDNSMode(ctx,
			dnsServerMode, customDNSPrimary, customDNSSecondary, agentID)
		if modeErr != nil {
			logger.Warning("Failed to update dns_server_mode for agent %s: %v", agentID, modeErr)
		} else {
			logger.Info("DNS server mode updated for agent %s: mode=%s, primary=%s",
				agentID, dnsServerMode, customDNSPrimary)
		}
	}

	logger.Info("DNS configuration updated for agent %s by %v", agentID, updatedBy)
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
		logger.Error("Failed to delete DNS config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to delete DNS configuration", http.StatusInternalServerError)
		return
	}

	logger.Info("DNS configuration deleted for agent %s", agentID)
	h.writeJSON(w, &DNSConfigResponse{Success: true, Message: "DNS configuration deleted"})
}

// HandleListDNSConfigs returns all DNS configurations
// GET /api/v1/dns/configs
func (h *DNSAPIHandler) HandleListDNSConfigs(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	configs, err := h.repo.ListAllDNSConfigs(ctx)
	if err != nil {
		logger.Error("Failed to list DNS configs: %v", err)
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

	// Re-push the DNS blocklist config alongside the DNS sync so a reconnected or
	// re-synced agent re-applies it (the agent also persists it).
	//
	// This path re-pushes the row exactly as stored and writes nothing afterwards,
	// so it is RULE-D clean and its payload is by construction identical to what the
	// fence re-derives.
	if h.gateway != nil {
		if blCfg, blErr := getDNSBlocklistConfig(ctx, h.getDB(), agentID); blErr == nil {
			h.gateway.PushDNSBlocklistConfigToAgent(ctx, agentID, blCfg)
		}
	}

	// Check DNS server mode - only push CoreDNS config if mode is "privycs"
	// For "custom" mode, CoreDNS is not needed - just update the DNS server addresses
	var dnsMode string
	_ = repository.NewDNSAgentConfigSQL(h.getDB()).
		GetAgentDNSModeRow(ctx, agentID).Scan(&dnsMode)

	if dnsMode == "privycs" {
		// Mark as syncing
		if err := h.repo.MarkSyncStarted(ctx, agentID); err != nil {
			logger.Warning("Failed to mark sync started for agent %s: %v", agentID, err)
		}

		// Push CoreDNS config to agent via WebSocket
		if h.gateway != nil {
			if err := h.gateway.PushDNSConfigToAgent(agentID); err != nil {
				logger.Error("Failed to push DNS config to agent %s: %v", agentID, err)
				if markErr := h.repo.MarkSyncFailed(ctx, agentID, err.Error()); markErr != nil {
					logger.Warning("Failed to mark sync failed for agent %s: %v", agentID, markErr)
				}
				h.writeJSON(w, &DNSSyncResponse{
					Success:       false,
					SyncStatus:    "failed",
					ConfigVersion: config.ConfigVersion,
					Message:       fmt.Sprintf("Failed to push config to agent: %v", err),
				})
				return
			}
			logger.Info("DNS config pushed to agent %s (config version %d)", agentID, config.ConfigVersion)
		}
	} else {
		// Custom DNS mode - mark as synced (no CoreDNS push needed)
		if markErr := h.repo.MarkSyncCompleted(ctx, agentID); markErr != nil {
			logger.Warning("Failed to mark sync complete for agent %s: %v", agentID, markErr)
		}
		logger.Info("DNS custom mode - no CoreDNS push needed for agent %s", agentID)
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
		logger.Error("Failed to get all DNS metrics: %v", err)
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
		logger.Error("Failed to get DNS metrics for agent %s: %v", agentID, err)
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
		logger.Error("Failed to get DNS audit for agent %s: %v", agentID, err)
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
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (h *DNSAPIHandler) writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

// HandleDNSTest runs a DNS resolution test via the agent
// POST /api/v1/sites/{agent_id}/dns/test
func (h *DNSAPIHandler) HandleDNSTest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" || !isValidAgentID(agentID) {
		h.writeError(w, "invalid agent_id", http.StatusBadRequest)
		return
	}

	var req struct {
		DNSServer  string `json:"dns_server"`
		TestDomain string `json:"test_domain"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.DNSServer == "" {
		h.writeError(w, "dns_server is required", http.StatusBadRequest)
		return
	}
	if req.TestDomain == "" {
		req.TestDomain = "google.com"
	}

	if h.gateway == nil {
		h.writeError(w, "gateway not available", http.StatusServiceUnavailable)
		return
	}

	result, err := h.gateway.SendDNSTestToAgent(agentID, req.DNSServer, req.TestDomain)
	if err != nil {
		logger.Error("DNS test failed for agent %s: %v", agentID, err)
		h.writeJSON(w, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	h.writeJSON(w, result)
}

func getDNSUserFromContext(r *http.Request) *string {
	// Try to get user from context (set by auth middleware)
	if user, ok := r.Context().Value(ctxKeyUser).(string); ok && user != "" {
		return &user
	}
	if userID, ok := r.Context().Value(ctxKeyUserID).(string); ok && userID != "" {
		return &userID
	}
	return nil
}
