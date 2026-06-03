package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// CROWDSEC WHITELIST API - EXACT MANUAL BAN PATTERN (FIRE-AND-FORGET)
// ============================================================================
// This file uses EXACTLY the same pattern as Manual Ban implementation:
// 1. API Handler creates entry in DB
// 2. Broadcast update to Frontend
// 3. DIRECT SendCommandToAgent call (NO queue, NO worker, NO response tracking)

// ============================================================================
// API HANDLERS
// ============================================================================

// handleGetWhitelistEntries returns all whitelist entries for an agent
func (g *Gateway) handleGetWhitelistEntries(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	entries, err := repo.GetAllEntries(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to get whitelist entries for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Failed to get whitelist entries",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"entries": entries,
	})
}

// handleAddWhitelistEntry adds a new whitelist entry
func (g *Gateway) handleAddWhitelistEntry(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req WhitelistEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate CIDR notation
	isIP, isCIDR, err := security.ValidateIPOrCIDR(req.CIDRNotation)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid IP/CIDR", err)
		return
	}

	// Determine whitelist type
	whitelistType := "cidr"
	if isIP {
		whitelistType = "ip"
	}

	// Get username from request
	username := r.Header.Get("X-User-Email")
	if username == "" {
		username = "admin"
	}

	// Create entry
	entry := &repository.WhitelistEntry{
		AgentID:       agentID,
		IPAddress:     req.CIDRNotation,
		CIDRNotation:  req.CIDRNotation,
		WhitelistType: whitelistType,
		Reason:        &req.Reason,
		CreatedBy:     &username,
		CreatedAt:     time.Now(),
		IsActive:      true,
	}

	// Store in database
	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	if err := repo.CreateEntry(r.Context(), entry); err != nil {
		logger.Error("Failed to create whitelist entry for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create whitelist entry", nil)
		return
	}

	logger.Info("[SUCCESS] Whitelist entry created for agent %s (IP/CIDR: %s)", agentID, req.CIDRNotation)

	// Broadcast update to frontend
	g.broadcastWhitelistUpdate(agentID, "created", entry)

	// DIRECT SendCommandToAgent call - EXACT manual ban pattern
	sendWhitelistSyncCommand(r.Context(), g, agentID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Whitelist entry added: %s", req.CIDRNotation),
		"entry":   entry,
		"is_cidr": isCIDR,
	})
}

// handleUpdateWhitelistEntry updates an existing whitelist entry
func (g *Gateway) handleUpdateWhitelistEntry(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	entryIDStr := vars["entry_id"]

	entryID, err := strconv.ParseInt(entryIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid entry ID", nil)
		return
	}

	var req WhitelistEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate CIDR notation
	isIP, _, err := security.ValidateIPOrCIDR(req.CIDRNotation)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid IP/CIDR", err)
		return
	}

	// Determine whitelist type
	whitelistType := "cidr"
	if isIP {
		whitelistType = "ip"
	}

	// Update entry
	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	updatedAt := time.Now()
	entry := &repository.WhitelistEntry{
		ID:            entryID,
		AgentID:       agentID,
		IPAddress:     req.CIDRNotation,
		CIDRNotation:  req.CIDRNotation,
		WhitelistType: whitelistType,
		Reason:        &req.Reason,
		UpdatedAt:     &updatedAt,
		IsActive:      true,
	}

	if err := repo.UpdateEntry(r.Context(), entry); err != nil {
		logger.Error("Failed to update whitelist entry %d for agent %s: %v", entryID, agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update whitelist entry", nil)
		return
	}

	logger.Info("[SUCCESS] Whitelist entry updated for agent %s (ID: %d)", agentID, entryID)

	// Broadcast update to frontend
	g.broadcastWhitelistUpdate(agentID, "updated", entry)

	// DIRECT SendCommandToAgent call - EXACT manual ban pattern
	sendWhitelistSyncCommand(r.Context(), g, agentID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Whitelist entry updated",
		"entry":   entry,
	})
}

// handleDeleteWhitelistEntry deletes a whitelist entry
func (g *Gateway) handleDeleteWhitelistEntry(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	entryIDStr := vars["entry_id"]

	entryID, err := strconv.ParseInt(entryIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid entry ID", nil)
		return
	}

	// Delete from database
	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	if err := repo.DeleteEntryByID(r.Context(), entryID, agentID); err != nil {
		logger.Error("Failed to delete whitelist entry %d for agent %s: %v", entryID, agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete whitelist entry", nil)
		return
	}

	logger.Info("[SUCCESS] Whitelist entry deleted for agent %s (ID: %d)", agentID, entryID)

	// Broadcast update to frontend
	g.broadcastWhitelistUpdate(agentID, "deleted", nil)

	// DIRECT SendCommandToAgent call - EXACT manual ban pattern
	sendWhitelistSyncCommand(r.Context(), g, agentID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Whitelist entry deleted",
	})
}

// handleTriggerWhitelistSync manually triggers whitelist sync
func (g *Gateway) handleTriggerWhitelistSync(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// DIRECT SendCommandToAgent call - EXACT manual ban pattern
	sendWhitelistSyncCommand(r.Context(), g, agentID)

	// Broadcast sync event to frontend
	g.broadcastWhitelistUpdate(agentID, "synced", nil)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Whitelist sync triggered",
	})
}

// ============================================================================
// WEBSOCKET COMMUNICATION - EXACT MANUAL BAN PATTERN (FIRE-AND-FORGET)
// ============================================================================

// sendWhitelistSyncCommand sends whitelist sync command to agent
// Uses EXACT same pattern as sendBlockCommandToAgent in manual ban
// NEW: Supports System Agent Detection - local file operations for system agents
func sendWhitelistSyncCommand(ctx context.Context, g *Gateway, agentID string) {
	// NEW: System Agent Detection - handle local vs remote agents differently
	if g.systemAgentManager != nil && g.systemAgentManager.IsLocalAgent(agentID) {
		// LOCAL SYSTEM AGENT: Direct file operation (no WebSocket)
		logger.Info("[WHITELIST] System agent detected (%s) - performing local file operation", agentID)

		if err := g.systemAgentManager.HandleLocalConfig(agentID, "crowdsec_whitelist", nil); err != nil {
			logger.Error("Failed to update local whitelist for system agent %s: %v", agentID, err)
			return
		}

		logger.Info("[WHITELIST] Local whitelist updated successfully for system agent %s", agentID)
		return
	}

	// REMOTE AGENT: WebSocket command (existing pattern)
	logger.Info("[WHITELIST] Remote agent detected (%s) - sending WebSocket command", agentID)

	// Get all active entries for this agent
	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	entries, err := repo.GetAllEntries(ctx, agentID)
	if err != nil {
		logger.Error("Failed to get whitelist entries for sync: %v", err)
		return
	}

	// DIRECT SendCommandToAgent call - NO queue, NO worker, NO response tracking
	// EXACTLY like manual ban: sendBlockCommandToAgent(g, agentID, req)
	err = g.SendCommandToAgent(agentID, map[string]interface{}{
		"command": "crowdsec_whitelist_sync",
		"entries": entries,
	})

	if err != nil {
		logger.Error("Failed to send whitelist sync command to agent %s: %v", agentID, err)
		return
	}

	logger.Info("[WHITELIST] Sync command sent to remote agent %s (%d entries)", agentID, len(entries))
}

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================

// WhitelistEntryRequest represents API request for whitelist entry
type WhitelistEntryRequest struct {
	CIDRNotation string `json:"cidr_notation"`
	Reason       string `json:"reason"`
}
