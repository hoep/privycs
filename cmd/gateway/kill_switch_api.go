package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// KILL SWITCH HTTP API HANDLERS (Gateway)
// ============================================================================
//
// This file implements HTTP REST API handlers for kill switch management.
// Route registration is in kill_switch_routes.go
//
// ENDPOINTS (ALL REQUIRE ADMIN AUTHENTICATION):
// POST   /api/v1/kill-switch                       - Create kill switch config
// GET    /api/v1/kill-switch/interface/{id}        - Get kill switch by interface ID
// GET    /api/v1/kill-switch/{id}                  - Get kill switch by config ID
// PUT    /api/v1/kill-switch/{id}                  - Update kill switch config
// DELETE /api/v1/kill-switch/{id}                  - Delete kill switch config
// GET    /api/v1/kill-switch                       - List all kill switch configs
// POST   /api/v1/kill-switch/{id}/enable           - Enable kill switch
// POST   /api/v1/kill-switch/{id}/disable          - Disable kill switch
// POST   /api/v1/kill-switch/{id}/whitelist/subnet - Add subnet to whitelist
// DELETE /api/v1/kill-switch/{id}/whitelist/subnet - Remove subnet from whitelist
// POST   /api/v1/kill-switch/{id}/blacklist/subnet - Add subnet to blacklist
// DELETE /api/v1/kill-switch/{id}/blacklist/subnet - Remove subnet from blacklist
//
// COMPLIANCE: CLAUDE.md
// - ALL endpoints require admin authentication (RequireAdmin middleware)
// - All functions <50 lines where possible
// - Parameterized queries
// - Comprehensive error handling
// - WebSocket-only agent communication

// handleCreateKillSwitch creates a new kill switch configuration
func (g *Gateway) handleCreateKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var req struct {
		InterfaceID          int      `json:"interface_id"`
		Mode                 string   `json:"mode"`
		AllowLAN             bool     `json:"allow_lan"`
		AllowLoopback        bool     `json:"allow_loopback"`
		AllowedSubnets       []string `json:"allowed_subnets"`
		BlockedSubnets       []string `json:"blocked_subnets"`
		AllowedPorts         []int    `json:"allowed_ports"`
		BlockedPorts         []int    `json:"blocked_ports"`
		DNSServers           []string `json:"dns_servers"`
		DNSLeakProtection    bool     `json:"dns_leak_protection"`
		LeakProtection       bool     `json:"leak_protection"`
		IPv6Protection       bool     `json:"ipv6_protection"`
		WebRTCProtection     bool     `json:"webrtc_protection"`
		AutoReconnect        bool     `json:"auto_reconnect"`
		ReconnectInterval    int      `json:"reconnect_interval"`
		ReconnectMaxAttempts int      `json:"reconnect_max_attempts"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid request body: %v"}`, err), http.StatusBadRequest)
		return
	}

	if req.InterfaceID == 0 {
		http.Error(w, `{"error":"interface_id is required"}`, http.StatusBadRequest)
		return
	}

	config := NewKillSwitchConfig(req.InterfaceID, KillSwitchMode(req.Mode), claims.UserID)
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

	log.Printf("[KillSwitch] Configuration created: interface=%d mode=%s by=%s",
		config.InterfaceID, config.Mode, claims.Email)
}

// handleGetKillSwitchByInterface retrieves kill switch configuration by interface ID
func (g *Gateway) handleGetKillSwitchByInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["interface_id"])
	if err != nil {
		http.Error(w, `{"error":"invalid interface_id format"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfig(ctx, interfaceID)

	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		// Return null config instead of 404 - this is expected when no config exists yet
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"config":  nil,
			"message": "No kill switch configuration found for this interface",
		})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// handleGetKillSwitchByID retrieves kill switch configuration by config UUID
func (g *Gateway) handleGetKillSwitchByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)

	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// handleUpdateKillSwitch updates kill switch configuration
func (g *Gateway) handleUpdateKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	var req struct {
		Mode                 *string  `json:"mode"`
		AllowLAN             *bool    `json:"allow_lan"`
		AllowLoopback        *bool    `json:"allow_loopback"`
		AllowedSubnets       []string `json:"allowed_subnets"`
		BlockedSubnets       []string `json:"blocked_subnets"`
		AllowedPorts         []int    `json:"allowed_ports"`
		BlockedPorts         []int    `json:"blocked_ports"`
		DNSServers           []string `json:"dns_servers"`
		DNSLeakProtection    *bool    `json:"dns_leak_protection"`
		LeakProtection       *bool    `json:"leak_protection"`
		IPv6Protection       *bool    `json:"ipv6_protection"`
		WebRTCProtection     *bool    `json:"webrtc_protection"`
		AutoReconnect        *bool    `json:"auto_reconnect"`
		ReconnectInterval    *int     `json:"reconnect_interval"`
		ReconnectMaxAttempts *int     `json:"reconnect_max_attempts"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid request body: %v"}`, err), http.StatusBadRequest)
		return
	}

	if err := g.applyKillSwitchUpdates(config, &req, claims.UserID); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusBadRequest)
		return
	}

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

	log.Printf("[KillSwitch] Configuration updated: interface=%d by=%s", config.InterfaceID, claims.Email)
}

// applyKillSwitchUpdates applies update request fields to config
func (g *Gateway) applyKillSwitchUpdates(config *KillSwitchConfig, req *struct {
	Mode                 *string  `json:"mode"`
	AllowLAN             *bool    `json:"allow_lan"`
	AllowLoopback        *bool    `json:"allow_loopback"`
	AllowedSubnets       []string `json:"allowed_subnets"`
	BlockedSubnets       []string `json:"blocked_subnets"`
	AllowedPorts         []int    `json:"allowed_ports"`
	BlockedPorts         []int    `json:"blocked_ports"`
	DNSServers           []string `json:"dns_servers"`
	DNSLeakProtection    *bool    `json:"dns_leak_protection"`
	LeakProtection       *bool    `json:"leak_protection"`
	IPv6Protection       *bool    `json:"ipv6_protection"`
	WebRTCProtection     *bool    `json:"webrtc_protection"`
	AutoReconnect        *bool    `json:"auto_reconnect"`
	ReconnectInterval    *int     `json:"reconnect_interval"`
	ReconnectMaxAttempts *int     `json:"reconnect_max_attempts"`
}, userID string) error {
	if req.Mode != nil {
		if err := config.UpdateMode(KillSwitchMode(*req.Mode), userID); err != nil {
			return fmt.Errorf("invalid mode: %v", err)
		}
	}
	if req.AllowLAN != nil {
		config.AllowLAN = *req.AllowLAN
	}
	if req.AllowLoopback != nil {
		config.AllowLoopback = *req.AllowLoopback
	}
	if req.AllowedSubnets != nil {
		config.AllowedSubnets = req.AllowedSubnets
	}
	if req.BlockedSubnets != nil {
		config.BlockedSubnets = req.BlockedSubnets
	}
	if req.AllowedPorts != nil {
		config.AllowedPorts = req.AllowedPorts
	}
	if req.BlockedPorts != nil {
		config.BlockedPorts = req.BlockedPorts
	}
	if req.DNSServers != nil {
		config.DNSServers = req.DNSServers
	}
	if req.DNSLeakProtection != nil {
		config.DNSLeakProtection = *req.DNSLeakProtection
	}
	if req.LeakProtection != nil {
		config.LeakProtection = *req.LeakProtection
	}
	if req.IPv6Protection != nil {
		config.IPv6Protection = *req.IPv6Protection
	}
	if req.WebRTCProtection != nil {
		config.WebRTCProtection = *req.WebRTCProtection
	}
	if req.AutoReconnect != nil {
		config.AutoReconnect = *req.AutoReconnect
	}
	if req.ReconnectInterval != nil {
		config.ReconnectInterval = *req.ReconnectInterval
	}
	if req.ReconnectMaxAttempts != nil {
		config.ReconnectMaxAttempts = *req.ReconnectMaxAttempts
	}
	config.UpdatedAt = time.Now()
	config.UpdatedBy = userID
	return nil
}

// handleDeleteKillSwitch soft-deletes kill switch configuration
func (g *Gateway) handleDeleteKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)
	if err != nil {
		http.Error(w, `{"error":"kill switch configuration not found"}`, http.StatusNotFound)
		return
	}

	if err := repo.DeleteKillSwitchConfig(ctx, config.InterfaceID, claims.UserID); err != nil {
		log.Printf("[ERROR] Failed to delete kill switch config: %v", err)
		http.Error(w, `{"error":"failed to delete kill switch configuration"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Kill switch configuration deleted successfully",
	})

	log.Printf("[KillSwitch] Configuration deleted: interface=%d by=%s", config.InterfaceID, claims.Email)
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
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)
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

	log.Printf("[KillSwitch] Enabled: interface=%d mode=%s by=%s", config.InterfaceID, config.Mode, claims.Email)
}

// handleDisableKillSwitch disables kill switch for an interface
func (g *Gateway) handleDisableKillSwitch(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewKillSwitchRepository(g.dbManager.GetDB())
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)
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

	log.Printf("[KillSwitch] Disabled: interface=%d by=%s", config.InterfaceID, claims.Email)
}

// Whitelist/blacklist handlers moved to kill_switch_whitelist_handlers.go
// WebSocket command functions moved to kill_switch_commands.go
