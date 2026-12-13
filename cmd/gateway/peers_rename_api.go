package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// PEER RENAME API - Gateway Handler for Overlay Peer Renaming
// ============================================================================
//
// This file implements the HTTP API endpoint for renaming overlay/vpn-exit peers.
// Renaming requires agent coordination to rename: namespace, config file, interface.
//
// FLOW:
// 1. Frontend sends PUT /api/v1/peers/{id}/rename with new_peer_name
// 2. Gateway validates peer exists and is overlay type (peer_type=vpn_exit)
// 3. Gateway marks peer for rename (pending_rename=true)
// 4. Gateway sends rename_overlay_namespace command to agent via WebSocket
// 5. Agent renames namespace, config, starts interface
// 6. Agent confirms success/failure
// 7. Gateway updates DB with new peer_name (or reverts pending_rename on failure)
//
// COMPLIANCE: CLAUDE.md
// - Two-phase commit pattern for safety
// - Agent confirms physical changes before DB update
// - Proper error handling and rollback

// PeerRenameRequest represents the rename request body
type PeerRenameRequest struct {
	NewPeerName string `json:"new_peer_name"`
}

// HandleRenamePeer handles PUT /api/v1/peers/{id}/rename
// This endpoint renames an overlay/vpn-exit peer including namespace and config file
func (g *Gateway) HandleRenamePeer(w http.ResponseWriter, r *http.Request) {
	if g.dbManager == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	// Get peer ID from URL
	vars := mux.Vars(r)
	peerIDStr := vars["id"]
	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	// Parse request body
	var req PeerRenameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.NewPeerName == "" {
		respondWithError(w, http.StatusBadRequest, "new_peer_name is required", nil)
		return
	}

	// Get user info from context
	userEmail := r.Context().Value(ctxKeyUserEmail)
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get peer details
	var agentID, oldPeerName, peerType string
	var interfaceID int
	var networkNamespace sql.NullString
	wgRepo := repository.NewWireGuardSQL(db)
	err = wgRepo.GetPeerRenameDetailsRow(r.Context(), peerID).
		Scan(&oldPeerName, &peerType, &interfaceID, &agentID, &networkNamespace)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to fetch peer details for rename: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Validate: only overlay/vpn-exit peers can be renamed via this endpoint
	if peerType != "vpn_exit" {
		respondWithError(w, http.StatusBadRequest, "Only vpn_exit peers can be renamed via this endpoint", nil)
		return
	}

	// Check if new name would be same as old
	if oldPeerName == req.NewPeerName {
		respondWithError(w, http.StatusBadRequest, "New peer name is same as current name", nil)
		return
	}

	// Check if new name already exists
	var existingID int
	err = wgRepo.FindPeerIDByNameRow(r.Context(), req.NewPeerName).Scan(&existingID)
	if err == nil {
		respondWithError(w, http.StatusConflict, "A peer with this name already exists", nil)
		return
	} else if err != sql.ErrNoRows {
		logger.Error("Failed to check for existing peer name: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	logger.Info("Starting rename for peer %d from '%s' to '%s'", peerID, oldPeerName, req.NewPeerName)

	// PHASE 1: Mark peer for rename
	err = wgRepo.MarkPeerPendingRename(r.Context(), peerID)
	if err != nil {
		logger.Error("Failed to mark peer %d for rename: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to initiate rename", nil)
		return
	}

	logger.Info("PHASE 1: Peer %d marked pending_rename=true", peerID)

	// PHASE 2: Send rename command to agent
	userEmailStr, _ := userEmail.(string)
	if userEmailStr == "" {
		userEmailStr = "unknown"
	}

	// TRACKED DISPATCH. The two-phase shape is preserved: PHASE 1 already set
	// pending_rename, and the new peer_name is written on the command-completion
	// hook (finalizeTrackedOverlayNamespace), not here. Tracking closes the
	// ack-lost gap that used to strand the peer pending_rename with no outcome to
	// look at.
	//
	// It is deliberately NOT DLQ-retryable: renameOverlayNamespace needs
	// old_peer_name to still exist, so replaying a rename that already applied
	// would report a hard failure for work that succeeded. See
	// dlqNeverRetryCommandTypes. Tracked and outcome-visible is the whole win here.
	//
	// The agent-offline check is no longer done inline: DispatchTrackedCommand
	// returns ErrAgentNotFound for it, handled below with the same 503 + revert.
	cmd, err := g.dispatchTrackedOverlayNamespaceRename(
		r.Context(), agentID, peerID, oldPeerName, req.NewPeerName,
		commandInitiatorID(r), userEmailStr,
	)
	if err != nil {
		logger.Error("Failed to dispatch tracked rename_overlay_namespace to agent %s: %v - reverting", agentID, err)
		_ = wgRepo.RevertPeerPendingRename(r.Context(), peerID)

		if errors.Is(err, ErrAgentNotFound) {
			respondWithError(w, http.StatusServiceUnavailable, "Agent not connected - cannot rename peer", nil)
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to send rename command to agent", err)
		}
		return
	}

	logger.Info("Sent tracked rename_overlay_namespace command (command_id: %s) to agent %s for peer %d - waiting for confirmation", cmd.ID, agentID, peerID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"message":       "Peer rename initiated - waiting for agent confirmation",
		"peer_id":       peerID,
		"old_peer_name": oldPeerName,
		"new_peer_name": req.NewPeerName,
		// request_id kept for response-shape compatibility; it now carries the
		// tracked command_id, which is the id the outcome is actually keyed by
		// (and the one GET /api/v1/commands/{id} accepts).
		"request_id": cmd.ID.String(),
	})
}

// PeerCommandContext.ExtraData is used to pass additional data to response handlers
// The rename response handler needs to know the new peer name to update the DB
