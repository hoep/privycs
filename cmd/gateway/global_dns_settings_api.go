package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// GLOBAL DNS SETTINGS API
// ============================================================================
//
// REST API endpoints for system-wide DNS configuration management.
//
// ENDPOINTS:
// GET  /api/v1/settings/dns  -> getGlobalDNSSettings
// PUT  /api/v1/settings/dns  -> updateGlobalDNSSettings
//
// On update, triggers re-sync to all connected agents so CoreDNS picks up
// the new domain suffix and internal records.

// GlobalDNSSettingsAPIHandler handles global DNS settings API requests
type GlobalDNSSettingsAPIHandler struct {
	getDB   func() *sql.DB
	gateway *Gateway
}

// NewGlobalDNSSettingsAPIHandler creates a new handler
func NewGlobalDNSSettingsAPIHandler(getDB func() *sql.DB, gateway *Gateway) *GlobalDNSSettingsAPIHandler {
	return &GlobalDNSSettingsAPIHandler{
		getDB:   getDB,
		gateway: gateway,
	}
}

// RegisterGlobalDNSSettingsRoutes registers the global DNS settings API routes
func RegisterGlobalDNSSettingsRoutes(router *mux.Router, getDB func() *sql.DB, authMiddleware *AuthMiddleware, gateway *Gateway) {
	handler := NewGlobalDNSSettingsAPIHandler(getDB, gateway)

	// GET /api/v1/settings/dns
	router.HandleFunc("/api/v1/settings/dns",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleGetGlobalDNSSettings))))).Methods("GET", "OPTIONS")

	// PUT /api/v1/settings/dns
	router.HandleFunc("/api/v1/settings/dns",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleUpdateGlobalDNSSettings))))).Methods("PUT", "OPTIONS")
}

// HandleGetGlobalDNSSettings returns the current global DNS settings
func (h *GlobalDNSSettingsAPIHandler) HandleGetGlobalDNSSettings(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	settings, err := GetGlobalDNSSettings(ctx, h.getDB())
	if err != nil {
		logger.Error("Failed to get global DNS settings: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "Failed to retrieve DNS settings",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"settings": settings,
	})
}

// HandleUpdateGlobalDNSSettings updates the global DNS settings and triggers re-sync
func (h *GlobalDNSSettingsAPIHandler) HandleUpdateGlobalDNSSettings(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	var settings GlobalDNSSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "Invalid request body: " + err.Error(),
		})
		return
	}

	// Ensure internal_dns_records is not nil
	if settings.InternalDNSRecords == nil {
		settings.InternalDNSRecords = []InternalDNSRecord{}
	}

	if err := UpdateGlobalDNSSettings(ctx, h.getDB(), &settings); err != nil {
		logger.Error("Failed to update global DNS settings: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// Propagate coredns_port and bind_mode to all per-agent dns_configurations
	// This ensures the global settings override per-agent values
	if err := repository.NewGlobalDNSSettingsSQL(h.getDB()).
		PropagatePortAndBindMode(ctx, settings.CoreDNSPort, settings.BindMode); err != nil {
		logger.Error("Failed to propagate global DNS port/bind_mode to per-agent configs: %v", err)
		// The global row is saved but the sites keep their old port and bind
		// mode; say so instead of reporting a full success, and do not push.
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"applied": false,
			"message": "DNS settings saved, but the CoreDNS port and bind mode could not be applied to the sites: " + err.Error(),
		})
		return
	} else {
		logger.Info("Propagated coredns_port=%d, bind_mode=%s to all per-agent DNS configs",
			settings.CoreDNSPort, settings.BindMode)
	}

	// Trigger re-sync to all connected agents
	// This pushes the updated domain suffix + internal records to CoreDNS
	go h.triggerDNSResyncToAllAgents()

	// Also trigger service DNS re-sync so agents get the updated domain suffix
	go h.gateway.syncServiceDNSToAllAgents()

	// Rebuild Web PKI Nginx config (generates certs for new suffixes + updates Nginx)
	go h.gateway.rebuildWebPKINginx()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"applied": true,
		"message": "DNS settings updated successfully",
	})
}

// triggerDNSResyncToAllAgents pushes DNS config to all connected agents
func (h *GlobalDNSSettingsAPIHandler) triggerDNSResyncToAllAgents() {
	h.gateway.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(h.gateway.agents))
	for id := range h.gateway.agents {
		agentIDs = append(agentIDs, id)
	}
	h.gateway.agentsMutex.RUnlock()

	for _, agentID := range agentIDs {
		if err := h.gateway.PushDNSConfigToAgent(agentID); err != nil {
			logger.Error("Failed to re-sync DNS config to agent %s after settings update: %v", agentID, err)
		}
	}

	logger.Info("DNS re-sync triggered to %d agents after global settings update", len(agentIDs))
}
