package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// KILL SWITCH WHITELIST/BLACKLIST HANDLERS
// ============================================================================
//
// This file handles whitelist and blacklist subnet management for kill switch.
//
// COMPLIANCE: CLAUDE.md
// - Admin authentication required
// - Comprehensive error handling
// - Separated from core handlers for Clean Architecture compliance

// handleAddWhitelistSubnet adds a subnet to the allowed subnets list
func (g *Gateway) handleAddWhitelistSubnet(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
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
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)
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

	log.Printf("[KillSwitch] Whitelist subnet added: interface=%d subnet=%s by=%s",
		config.InterfaceID, req.Subnet, claims.Email)
}

// handleRemoveWhitelistSubnet removes a subnet from the allowed subnets list
func (g *Gateway) handleRemoveWhitelistSubnet(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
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
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)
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

	log.Printf("[KillSwitch] Whitelist subnet removed: interface=%d subnet=%s by=%s",
		config.InterfaceID, req.Subnet, claims.Email)
}

// handleAddBlacklistSubnet adds a subnet to the blocked subnets list
func (g *Gateway) handleAddBlacklistSubnet(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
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
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)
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

	log.Printf("[KillSwitch] Blacklist subnet added: interface=%d subnet=%s by=%s",
		config.InterfaceID, req.Subnet, claims.Email)
}

// handleRemoveBlacklistSubnet removes a subnet from the blocked subnets list
func (g *Gateway) handleRemoveBlacklistSubnet(w http.ResponseWriter, r *http.Request) {
	claims, _ := GetUserClaims(r)
	vars := mux.Vars(r)
	configID := vars["id"]
	if configID == "" {
		http.Error(w, `{"error":"config id is required"}`, http.StatusBadRequest)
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
	config, err := repo.GetKillSwitchConfigByID(ctx, configID)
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

	log.Printf("[KillSwitch] Blacklist subnet removed: interface=%d subnet=%s by=%s",
		config.InterfaceID, req.Subnet, claims.Email)
}
