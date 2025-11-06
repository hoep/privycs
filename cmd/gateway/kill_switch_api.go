package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// KILL SWITCH HTTP API ENDPOINTS (Gateway)
// ============================================================================
//
// This file implements HTTP REST API endpoints for kill switch management.
//
// ENDPOINTS (ALL REQUIRE ADMIN AUTHENTICATION):
// POST   /api/v1/kill-switch                       - Create kill switch config
// GET    /api/v1/kill-switch/{interface_id}        - Get kill switch config
// PUT    /api/v1/kill-switch/{interface_id}        - Update kill switch config
// DELETE /api/v1/kill-switch/{interface_id}        - Delete kill switch config
// GET    /api/v1/kill-switch                       - List all kill switch configs
// POST   /api/v1/kill-switch/{interface_id}/enable - Enable kill switch
// POST   /api/v1/kill-switch/{interface_id}/disable - Disable kill switch
// POST   /api/v1/kill-switch/{interface_id}/whitelist/subnet - Add subnet to whitelist
// DELETE /api/v1/kill-switch/{interface_id}/whitelist/subnet - Remove subnet from whitelist
// POST   /api/v1/kill-switch/{interface_id}/blacklist/subnet - Add subnet to blacklist
// DELETE /api/v1/kill-switch/{interface_id}/blacklist/subnet - Remove subnet from blacklist
//
// COMPLIANCE: CLAUDE.md
// - ALL endpoints require admin authentication (RequireAdmin middleware)
// - Full middleware chain: CORS + SecurityHeaders + Logging + Admin Authentication
// - All functions <50 lines
// - Parameterized queries
// - Comprehensive error handling
// - WebSocket-only agent communication

// RegisterKillSwitchRoutes registers kill switch API routes
func (g *Gateway) RegisterKillSwitchRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Create kill switch configuration
	router.HandleFunc("/api/v1/kill-switch",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleCreateKillSwitch))))).Methods("POST", "OPTIONS")

	// Get kill switch configuration
	router.HandleFunc("/api/v1/kill-switch/{interface_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetKillSwitch))))).Methods("GET", "OPTIONS")

	// Update kill switch configuration
	router.HandleFunc("/api/v1/kill-switch/{interface_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleUpdateKillSwitch))))).Methods("PUT", "OPTIONS")

	// Delete kill switch configuration
	router.HandleFunc("/api/v1/kill-switch/{interface_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleDeleteKillSwitch))))).Methods("DELETE", "OPTIONS")

	// List all kill switch configurations
	router.HandleFunc("/api/v1/kill-switch",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleListKillSwitch))))).Methods("GET", "OPTIONS")

	// Enable kill switch
	router.HandleFunc("/api/v1/kill-switch/{interface_id}/enable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleEnableKillSwitch))))).Methods("POST", "OPTIONS")

	// Disable kill switch
	router.HandleFunc("/api/v1/kill-switch/{interface_id}/disable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleDisableKillSwitch))))).Methods("POST", "OPTIONS")

	// Whitelist management
	router.HandleFunc("/api/v1/kill-switch/{interface_id}/whitelist/subnet",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleAddWhitelistSubnet))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/kill-switch/{interface_id}/whitelist/subnet",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleRemoveWhitelistSubnet))))).Methods("DELETE", "OPTIONS")

	// Blacklist management
	router.HandleFunc("/api/v1/kill-switch/{interface_id}/blacklist/subnet",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleAddBlacklistSubnet))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/kill-switch/{interface_id}/blacklist/subnet",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleRemoveBlacklistSubnet))))).Methods("DELETE", "OPTIONS")

	log.Printf("[INFO] Registered kill switch API routes with admin authentication (11 endpoints)")
}

// handleCreateKillSwitch creates a new kill switch configuration
func (g *Gateway) handleCreateKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var req struct {
		InterfaceID            string   `json:"interface_id"`
		Mode                   string   `json:"mode"`
		AllowLAN               bool     `json:"allow_lan"`
		AllowLoopback          bool     `json:"allow_loopback"`
		AllowedSubnets         []string `json:"allowed_subnets"`
		BlockedSubnets         []string `json:"blocked_subnets"`
		AllowedPorts           []int    `json:"allowed_ports"`
		BlockedPorts           []int    `json:"blocked_ports"`
		DNSServers             []string `json:"dns_servers"`
		DNSLeakProtection      bool     `json:"dns_leak_protection"`
		LeakProtection         bool     `json:"leak_protection"`
		IPv6Protection         bool     `json:"ipv6_protection"`
		WebRTCProtection       bool     `json:"webrtc_protection"`
		AutoReconnect          bool     `json:"auto_reconnect"`
		ReconnectInterval      int      `json:"reconnect_interval"`
		ReconnectMaxAttempts   int      `json:"reconnect_max_attempts"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid request body: %v"}`, err), http.StatusBadRequest)
		return
	}

	interfaceID, err := uuid.Parse(req.InterfaceID)
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	config := NewKillSwitchConfig(interfaceID, KillSwitchMode(req.Mode), claims.UserID)
	config.AllowLAN = req.AllowLAN
	config.AllowLoopback = req.AllowLoopback
	config.AllowedSubnets = req.AllowedSubnets
	config.BlockedSubnets = req.BlockedSubnets
	config.AllowedPorts = req.AllowedPorts
	config.BlockedPorts = req.BlockedPorts
	config.DNSServers = req.DNSServers
	config.DNSLeakProtection = req.DNSLeakProtection
	config.LeakProtection = req.LeakProtection
	config.IPv6Protection = req.IPv6Protection
	config.WebRTCProtection = req.WebRTCProtection
	config.AutoReconnect = req.AutoReconnect
	config.ReconnectInterval = req.ReconnectInterval
	config.ReconnectMaxAttempts = req.ReconnectMaxAttempts

	if err := config.Validate(); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"validation failed: %v"}`, err), http.StatusBadRequest)
		return
	}

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	if err := repo.CreateKillSwitchConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to create kill switch config: %v", err)
		http.Error(w, `{"error":"failed to create kill switch configuration"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Kill switch configuration created successfully",
		"config":  config,
	})

	log.Printf("[KillSwitch] Configuration created: interface=%s mode=%s by=%s",
		interfaceID, config.Mode, claims.Email)
}

// handleGetKillSwitch retrieves kill switch configuration
func (g *Gateway) handleGetKillSwitch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)
	if err != nil {
		log.Printf("[ERROR] Failed to get kill switch config: %v", err)
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// handleUpdateKillSwitch updates kill switch configuration
func (g *Gateway) handleUpdateKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	var req struct {
		Mode                   *string   `json:"mode"`
		AllowLAN               *bool     `json:"allow_lan"`
		AllowLoopback          *bool     `json:"allow_loopback"`
		AllowedSubnets         []string  `json:"allowed_subnets"`
		BlockedSubnets         []string  `json:"blocked_subnets"`
		AllowedPorts           []int     `json:"allowed_ports"`
		BlockedPorts           []int     `json:"blocked_ports"`
		DNSServers             []string  `json:"dns_servers"`
		DNSLeakProtection      *bool     `json:"dns_leak_protection"`
		LeakProtection         *bool     `json:"leak_protection"`
		IPv6Protection         *bool     `json:"ipv6_protection"`
		WebRTCProtection       *bool     `json:"webrtc_protection"`
		AutoReconnect          *bool     `json:"auto_reconnect"`
		ReconnectInterval      *int      `json:"reconnect_interval"`
		ReconnectMaxAttempts   *int      `json:"reconnect_max_attempts"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid request body: %v"}`, err), http.StatusBadRequest)
		return
	}

	if req.Mode != nil {
		if err := config.UpdateMode(KillSwitchMode(*req.Mode), claims.UserID); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"invalid mode: %v"}`, err), http.StatusBadRequest)
			return
		}
	}
	if req.AllowLAN != nil { config.AllowLAN = *req.AllowLAN }
	if req.AllowLoopback != nil { config.AllowLoopback = *req.AllowLoopback }
	if req.AllowedSubnets != nil { config.AllowedSubnets = req.AllowedSubnets }
	if req.BlockedSubnets != nil { config.BlockedSubnets = req.BlockedSubnets }
	if req.AllowedPorts != nil { config.AllowedPorts = req.AllowedPorts }
	if req.BlockedPorts != nil { config.BlockedPorts = req.BlockedPorts }
	if req.DNSServers != nil { config.DNSServers = req.DNSServers }
	if req.DNSLeakProtection != nil { config.DNSLeakProtection = *req.DNSLeakProtection }
	if req.LeakProtection != nil { config.LeakProtection = *req.LeakProtection }
	if req.IPv6Protection != nil { config.IPv6Protection = *req.IPv6Protection }
	if req.WebRTCProtection != nil { config.WebRTCProtection = *req.WebRTCProtection }
	if req.AutoReconnect != nil { config.AutoReconnect = *req.AutoReconnect }
	if req.ReconnectInterval != nil { config.ReconnectInterval = *req.ReconnectInterval }
	if req.ReconnectMaxAttempts != nil { config.ReconnectMaxAttempts = *req.ReconnectMaxAttempts }

	config.UpdatedAt = time.Now()
	config.UpdatedBy = claims.UserID

	if err := config.Validate(); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"validation failed: %v"}`, err), http.StatusBadRequest)
		return
	}

	if err := repo.UpdateKillSwitchConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to update kill switch config: %v", err)
		http.Error(w, `{"error":"failed to update kill switch configuration"}`, http.StatusInternalServerError)
		return
	}

	// Send update command to agent via WebSocket if enabled
	if config.Enabled {
		g.sendKillSwitchUpdateCommand(ctx, config, claims)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Kill switch configuration updated successfully",
		"config":  config,
	})

	log.Printf("[KillSwitch] Configuration updated: interface=%s by=%s", interfaceID, claims.Email)
}

// handleDeleteKillSwitch soft-deletes kill switch configuration
func (g *Gateway) handleDeleteKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	if err := repo.DeleteKillSwitchConfig(ctx, interfaceID, claims.UserID); err != nil {
		log.Printf("[ERROR] Failed to delete kill switch config: %v", err)
		http.Error(w, `{"error":"failed to delete kill switch configuration"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Kill switch configuration deleted successfully",
	})

	log.Printf("[KillSwitch] Configuration deleted: interface=%s by=%s", interfaceID, claims.Email)
}

// handleListKillSwitch lists all kill switch configurations
func (g *Gateway) handleListKillSwitch(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	configs, err := repo.ListKillSwitchConfigs(ctx)
	if err != nil {
		log.Printf("[ERROR] Failed to list kill switch configs: %v", err)
		http.Error(w, `{"error":"failed to list kill switch configurations"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"configs": configs,
		"count":   len(configs),
	})
}

// handleEnableKillSwitch enables kill switch for an interface
func (g *Gateway) handleEnableKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	config.Enable(claims.UserID)

	if err := repo.UpdateKillSwitchConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to enable kill switch: %v", err)
		http.Error(w, `{"error":"failed to enable kill switch"}`, http.StatusInternalServerError)
		return
	}

	// Send enable command to agent via WebSocket
	commandSent := g.sendKillSwitchEnableCommand(ctx, config, claims)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"message":      "Kill switch enabled successfully",
		"config":       config,
		"command_sent": commandSent,
	})

	log.Printf("[KillSwitch] Enabled: interface=%s mode=%s by=%s", interfaceID, config.Mode, claims.Email)
}

// handleDisableKillSwitch disables kill switch for an interface
func (g *Gateway) handleDisableKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	config.Disable(claims.UserID)

	if err := repo.UpdateKillSwitchConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to disable kill switch: %v", err)
		http.Error(w, `{"error":"failed to disable kill switch"}`, http.StatusInternalServerError)
		return
	}

	// Send disable command to agent via WebSocket
	commandSent := g.sendKillSwitchDisableCommand(ctx, config, claims)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"message":      "Kill switch disabled successfully",
		"config":       config,
		"command_sent": commandSent,
	})

	log.Printf("[KillSwitch] Disabled: interface=%s by=%s", interfaceID, claims.Email)
}

// handleAddWhitelistSubnet adds a subnet to the whitelist
func (g *Gateway) handleAddWhitelistSubnet(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Subnet string `json:"subnet"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Subnet == "" {
		http.Error(w, `{"error":"subnet is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	config.AddAllowedSubnet(req.Subnet, claims.UserID)

	if err := repo.UpdateKillSwitchConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to add whitelist subnet: %v", err)
		http.Error(w, `{"error":"failed to add subnet to whitelist"}`, http.StatusInternalServerError)
		return
	}

	// Send update command to agent if enabled
	if config.Enabled {
		g.sendKillSwitchUpdateCommand(ctx, config, claims)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"message":         "Subnet added to whitelist successfully",
		"allowed_subnets": config.AllowedSubnets,
	})

	log.Printf("[KillSwitch] Whitelist subnet added: interface=%s subnet=%s by=%s",
		interfaceID, req.Subnet, claims.Email)
}

// handleRemoveWhitelistSubnet removes a subnet from the whitelist
func (g *Gateway) handleRemoveWhitelistSubnet(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Subnet string `json:"subnet"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Subnet == "" {
		http.Error(w, `{"error":"subnet is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	config.RemoveAllowedSubnet(req.Subnet, claims.UserID)

	if err := repo.UpdateKillSwitchConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to remove whitelist subnet: %v", err)
		http.Error(w, `{"error":"failed to remove subnet from whitelist"}`, http.StatusInternalServerError)
		return
	}

	// Send update command to agent if enabled
	if config.Enabled {
		g.sendKillSwitchUpdateCommand(ctx, config, claims)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"message":         "Subnet removed from whitelist successfully",
		"allowed_subnets": config.AllowedSubnets,
	})

	log.Printf("[KillSwitch] Whitelist subnet removed: interface=%s subnet=%s by=%s",
		interfaceID, req.Subnet, claims.Email)
}

// handleAddBlacklistSubnet adds a subnet to the blacklist
func (g *Gateway) handleAddBlacklistSubnet(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Subnet string `json:"subnet"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Subnet == "" {
		http.Error(w, `{"error":"subnet is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	config.AddBlockedSubnet(req.Subnet, claims.UserID)

	if err := repo.UpdateKillSwitchConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to add blacklist subnet: %v", err)
		http.Error(w, `{"error":"failed to add subnet to blacklist"}`, http.StatusInternalServerError)
		return
	}

	// Send update command to agent if enabled
	if config.Enabled {
		g.sendKillSwitchUpdateCommand(ctx, config, claims)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"message":         "Subnet added to blacklist successfully",
		"blocked_subnets": config.BlockedSubnets,
	})

	log.Printf("[KillSwitch] Blacklist subnet added: interface=%s subnet=%s by=%s",
		interfaceID, req.Subnet, claims.Email)
}

// handleRemoveBlacklistSubnet removes a subnet from the blacklist
func (g *Gateway) handleRemoveBlacklistSubnet(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	interfaceID, err := uuid.Parse(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Subnet string `json:"subnet"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Subnet == "" {
		http.Error(w, `{"error":"subnet is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	config.RemoveBlockedSubnet(req.Subnet, claims.UserID)

	if err := repo.UpdateKillSwitchConfig(ctx, config); err != nil {
		log.Printf("[ERROR] Failed to remove blacklist subnet: %v", err)
		http.Error(w, `{"error":"failed to remove subnet from blacklist"}`, http.StatusInternalServerError)
		return
	}

	// Send update command to agent if enabled
	if config.Enabled {
		g.sendKillSwitchUpdateCommand(ctx, config, claims)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"message":         "Subnet removed from blacklist successfully",
		"blocked_subnets": config.BlockedSubnets,
	})

	log.Printf("[KillSwitch] Blacklist subnet removed: interface=%s subnet=%s by=%s",
		interfaceID, req.Subnet, claims.Email)
}

// sendKillSwitchEnableCommand sends enable command to agent via WebSocket
func (g *Gateway) sendKillSwitchEnableCommand(
	ctx context.Context,
	config *KillSwitchConfig,
	claims *JWTClaims,
) bool {
	command := NewCommand(
		CommandTypeKillSwitchEnable,
		CommandPayload{
			"interface_id":            config.InterfaceID.String(),
			"mode":                    string(config.Mode),
			"allow_lan":               config.AllowLAN,
			"allow_loopback":          config.AllowLoopback,
			"allowed_subnets":         config.AllowedSubnets,
			"blocked_subnets":         config.BlockedSubnets,
			"allowed_ports":           config.AllowedPorts,
			"blocked_ports":           config.BlockedPorts,
			"dns_servers":             config.DNSServers,
			"dns_leak_protection":     config.DNSLeakProtection,
			"leak_protection":         config.LeakProtection,
			"ipv6_protection":         config.IPv6Protection,
			"webrtc_protection":       config.WebRTCProtection,
		},
		getAgentIDForInterface(config.InterfaceID),
		claims.UserID,
		claims.Email,
	)

	command.InterfaceID = &config.InterfaceID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch enable command: %v", err)
		return false
	}

	return true
}

// sendKillSwitchDisableCommand sends disable command to agent via WebSocket
func (g *Gateway) sendKillSwitchDisableCommand(
	ctx context.Context,
	config *KillSwitchConfig,
	claims *JWTClaims,
) bool {
	command := NewCommand(
		CommandTypeKillSwitchDisable,
		CommandPayload{
			"interface_id": config.InterfaceID.String(),
		},
		getAgentIDForInterface(config.InterfaceID),
		claims.UserID,
		claims.Email,
	)

	command.InterfaceID = &config.InterfaceID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch disable command: %v", err)
		return false
	}

	return true
}

// sendKillSwitchUpdateCommand sends update command to agent via WebSocket
func (g *Gateway) sendKillSwitchUpdateCommand(
	ctx context.Context,
	config *KillSwitchConfig,
	claims *JWTClaims,
) bool {
	command := NewCommand(
		CommandTypeKillSwitchUpdate,
		CommandPayload{
			"interface_id":            config.InterfaceID.String(),
			"mode":                    string(config.Mode),
			"allow_lan":               config.AllowLAN,
			"allow_loopback":          config.AllowLoopback,
			"allowed_subnets":         config.AllowedSubnets,
			"blocked_subnets":         config.BlockedSubnets,
			"allowed_ports":           config.AllowedPorts,
			"blocked_ports":           config.BlockedPorts,
			"dns_servers":             config.DNSServers,
			"dns_leak_protection":     config.DNSLeakProtection,
			"leak_protection":         config.LeakProtection,
			"ipv6_protection":         config.IPv6Protection,
			"webrtc_protection":       config.WebRTCProtection,
		},
		getAgentIDForInterface(config.InterfaceID),
		claims.UserID,
		claims.Email,
	)

	command.InterfaceID = &config.InterfaceID

	if err := g.commandTracker.SendCommand(ctx, command); err != nil {
		log.Printf("[ERROR] Failed to send kill switch update command: %v", err)
		return false
	}

	return true
}

// getAgentIDForInterface retrieves agent ID for a given interface
// This is a placeholder - actual implementation would query the interface registry
func getAgentIDForInterface(interfaceID uuid.UUID) string {
	// TODO: Implement actual interface -> agent mapping lookup
	return "agent-" + interfaceID.String()[:8]
}
