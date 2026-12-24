package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// CROWDSEC WHITELIST API
// ============================================================================
// Admin-initiated whitelist changes (a human clicked a button and is waiting for
// the answer):
// 1. API handler writes the entry to the DB - that is the DESIRED whitelist and
//    it is true the moment it is written.
// 2. The whitelist is pushed to the agent and the handler WAITS for the agent to
//    report the outcome. Whether the entry is IN FORCE on the host is a different
//    fact from whether it is stored, and the operator is told which one they got.
// 3. If the agent never confirms, the API answers 502: the entry is stored but
//    NOT applied. Previously this was fire-and-forget and every failure -- offline
//    agent, unwritable parser file -- was reported to the operator as success.
//
// The background reconcilers (crowdsec_s2s_whitelist_reconcile.go,
// crowdsec_wg_client_whitelist_reconcile.go) keep using the asynchronous
// sendWhitelistSyncCommand: they are worker loops, and blocking them on a
// round-trip to a possibly-offline agent would stall the loop. They re-push the
// whitelist on their own schedule, which is what eventually repairs an entry that
// could not be applied while the agent was away.

// whitelistSyncTimeout bounds the wait for an agent to apply the whitelist. The
// agent writes the parser file, reloads CrowdSec and restarts the firewall
// bouncer before it answers, so this needs more headroom than a plain cscli call
// -- while still staying below the HTTP server's write timeout.
const whitelistSyncTimeout = 45 * time.Second

// ============================================================================
// API HANDLERS
// ============================================================================

// handleGetWhitelistEntries returns all whitelist entries for an agent
func (g *Gateway) handleGetWhitelistEntries(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	svc := services.NewWhitelistService(repository.NewWhitelistRepository(g.dbManager.GetDB))
	entries, err := svc.GetEntries(r.Context(), agentID)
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

	// Recorded as the creator: the signed-in user. It used to come from the
	// client-supplied X-User-Email header, so anyone could name anyone.
	username := configChangeActor(r)

	svc := services.NewWhitelistService(repository.NewWhitelistRepository(g.dbManager.GetDB))
	entry, isCIDR, err := svc.CreateEntry(r.Context(), agentID, username, req.CIDRNotation, req.Reason)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			respondWithError(w, http.StatusBadRequest, ve.Msg, ve.Err)
			return
		}
		logger.Error("Failed to create whitelist entry for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create whitelist entry", nil)
		return
	}

	logger.Info("[SUCCESS] Whitelist entry created for agent %s (IP/CIDR: %s)", agentID, req.CIDRNotation)

	// Broadcast update to frontend
	g.broadcastWhitelistUpdate(agentID, "created", entry)

	if req.DeferSync {
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": fmt.Sprintf("Whitelist entry stored: %s", req.CIDRNotation),
			"entry":   entry,
			"is_cidr": isCIDR,
			"applied": false,
		})
		return
	}

	// Push to the agent and WAIT: the operator must learn now if the entry is
	// stored but not in force.
	if err := syncWhitelistToAgentAndWait(r.Context(), g, agentID); err != nil {
		logger.Error("Whitelist entry for agent %s stored but NOT applied: %v", agentID, err)
		respondWhitelistNotApplied(w, g, fmt.Sprintf("Whitelist entry %s was stored but NOT applied on the agent", req.CIDRNotation), entry, err)
		return
	}

	// Return success
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Whitelist entry added: %s", req.CIDRNotation),
		"entry":   entry,
		"is_cidr": isCIDR,
		"applied": true,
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

	svc := services.NewWhitelistService(repository.NewWhitelistRepository(g.dbManager.GetDB))
	entry, err := svc.UpdateEntry(r.Context(), entryID, agentID, req.CIDRNotation, req.Reason)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			respondWithError(w, http.StatusBadRequest, ve.Msg, ve.Err)
			return
		}
		logger.Error("Failed to update whitelist entry %d for agent %s: %v", entryID, agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update whitelist entry", nil)
		return
	}

	logger.Info("[SUCCESS] Whitelist entry updated for agent %s (ID: %d)", agentID, entryID)

	// Broadcast update to frontend
	g.broadcastWhitelistUpdate(agentID, "updated", entry)

	// Push to the agent and WAIT
	if err := syncWhitelistToAgentAndWait(r.Context(), g, agentID); err != nil {
		logger.Error("Whitelist update for agent %s stored but NOT applied: %v", agentID, err)
		respondWhitelistNotApplied(w, g, "Whitelist entry was updated but NOT applied on the agent", entry, err)
		return
	}

	// Return success
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Whitelist entry updated",
		"entry":   entry,
		"applied": true,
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
	svc := services.NewWhitelistService(repository.NewWhitelistRepository(g.dbManager.GetDB))
	if err := svc.DeleteEntry(r.Context(), entryID, agentID); err != nil {
		logger.Error("Failed to delete whitelist entry %d for agent %s: %v", entryID, agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete whitelist entry", nil)
		return
	}

	logger.Info("[SUCCESS] Whitelist entry deleted for agent %s (ID: %d)", agentID, entryID)

	// Broadcast update to frontend
	g.broadcastWhitelistUpdate(agentID, "deleted", nil)

	// Push the shortened whitelist to the agent and WAIT. A delete that never
	// reaches the agent leaves the IP whitelisted on the host - the operator has
	// to know that the exemption is still in force.
	if err := syncWhitelistToAgentAndWait(r.Context(), g, agentID); err != nil {
		logger.Error("Whitelist deletion for agent %s stored but NOT applied: %v", agentID, err)
		respondWhitelistNotApplied(w, g, "Whitelist entry was deleted but the agent still has it - the IP remains whitelisted on the host", nil, err)
		return
	}

	// Return success
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Whitelist entry deleted",
		"applied": true,
	})
}

// handleTriggerWhitelistSync manually triggers whitelist sync
func (g *Gateway) handleTriggerWhitelistSync(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// The operator explicitly asked for a sync and is waiting for the result:
	// report what the agent actually did, not that a message was written to a
	// socket.
	if err := syncWhitelistToAgentAndWait(r.Context(), g, agentID); err != nil {
		logger.Error("Whitelist sync for agent %s FAILED: %v", agentID, err)
		respondWithError(w, http.StatusBadGateway, "Whitelist sync failed: the agent did not apply the whitelist", err)
		return
	}

	// Broadcast sync event to frontend
	g.broadcastWhitelistUpdate(agentID, "synced", nil)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Whitelist applied on agent",
	})
}

// respondWhitelistNotApplied answers an admin whitelist change that was stored in
// the database but could NOT be applied on the agent. The entry stays in the DB:
// it is the desired whitelist, the reconcilers re-push it, and the operator would
// otherwise silently lose their input. What must not survive is the claim that it
// is in force - hence 502 plus applied=false.
func respondWhitelistNotApplied(w http.ResponseWriter, g *Gateway, message string, entry interface{}, err error) {
	response := map[string]interface{}{
		"success": false,
		"stored":  true,
		"applied": false,
		"message": message,
		"error":   err.Error(),
	}
	if entry != nil {
		response["entry"] = entry
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	g.respondJSON(w, response)
}

// ============================================================================
// WEBSOCKET COMMUNICATION
// ============================================================================

// syncWhitelistToAgentAndWait pushes the whitelist to the agent and BLOCKS until
// the agent reports the outcome. It returns nil ONLY when the agent confirmed it
// wrote the whitelist parser; any other case -- agent not connected, no reply
// within the timeout, unreadable reply, explicit failure -- returns an error.
//
// This is the ADMIN path (a human is waiting for the response). Background
// reconcilers must keep using the asynchronous sendWhitelistSyncCommand below.
func syncWhitelistToAgentAndWait(ctx context.Context, g *Gateway, agentID string) error {
	// LOCAL SYSTEM AGENT: direct file operation, already synchronous and already
	// returns a real error.
	if g.systemAgentManager != nil && g.systemAgentManager.IsLocalAgent(agentID) {
		if err := g.systemAgentManager.HandleLocalConfig(agentID, "crowdsec_whitelist", nil); err != nil {
			return fmt.Errorf("local whitelist update failed for system agent %s: %w", agentID, err)
		}
		logger.Info("[WHITELIST] Local whitelist applied for system agent %s", agentID)
		return nil
	}

	// REMOTE AGENT: WebSocket command with a synchronous round-trip.
	// The sync_id is minted BEFORE the entries are read, so the confirmed reply
	// can never promote an entry written after this snapshot.
	syncID := newWhitelistSyncID(time.Now())
	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	entries, err := repo.GetAllEntries(ctx, agentID)
	if err != nil {
		return fmt.Errorf("failed to read whitelist entries for agent %s: %w", agentID, err)
	}

	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("agent %s is not connected", agentID)
	}

	msg := GatewayMessage{
		Type:      MessageTypeCommand,
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "crowdsec_whitelist_sync",
			"sync_id": syncID,
			"entries": entries,
		},
		RequestID: fmt.Sprintf("crowdsec-whitelist-sync-%d", time.Now().UnixNano()),
	}

	response, err := g.sendCommandWithTimeout(agent, msg, whitelistSyncTimeout)
	if err != nil {
		return fmt.Errorf("agent %s did not acknowledge the whitelist sync: %w", agentID, err)
	}
	if response == nil || response.Data == nil {
		return fmt.Errorf("agent %s returned an empty whitelist sync response", agentID)
	}

	success, ok := response.Data["success"].(bool)
	if !ok {
		return fmt.Errorf("agent %s returned a whitelist sync response without a success flag", agentID)
	}
	if !success {
		if errMsg, _ := response.Data["error"].(string); errMsg != "" {
			return fmt.Errorf("agent %s rejected the whitelist sync: %s", agentID, errMsg)
		}
		return fmt.Errorf("agent %s reported the whitelist sync as failed without an error message", agentID)
	}
	// A site without CrowdSec answers success (the automatic sync on every
	// reconnect must not alarm) but says so: the whitelist is not applied there.
	if res, ok := response.Data["result"].(map[string]interface{}); ok {
		if installed, ok := res["crowdsec_installed"].(bool); ok && !installed {
			return fmt.Errorf("CrowdSec is not installed on agent %s, so the whitelist cannot be applied there", agentID)
		}
	}

	logger.Info("[WHITELIST] Sync confirmed by agent %s (%d entries)", agentID, len(entries))
	return nil
}

// sendWhitelistSyncCommand sends the whitelist sync command to an agent WITHOUT
// waiting for the result. It is the asynchronous path, reserved for the
// background reconcilers (s2s peers, WireGuard clients) that run on worker loops
// and must never block on a round-trip to a possibly-offline agent. Admin
// handlers must use syncWhitelistToAgentAndWait instead: they have an operator
// waiting for an honest answer.
// Supports System Agent Detection - local file operations for system agents.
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

	// Get all active entries for this agent (sync_id minted first, see
	// syncWhitelistToAgentAndWait)
	syncID := newWhitelistSyncID(time.Now())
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
		"sync_id": syncID,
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
	// DeferSync only stores the entry. An import adds many entries and pushes
	// them once with .../whitelist/sync instead of restarting the firewall
	// bouncer of the site for each of them.
	DeferSync bool `json:"defer_sync"`
}
