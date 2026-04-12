package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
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
	userEmail := r.Context().Value("user_email")
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get peer details
	var agentID, oldPeerName, peerType string
	var interfaceID int
	var networkNamespace sql.NullString
	err = db.QueryRowContext(r.Context(), `
		SELECT p.peer_name, p.peer_type, i.id, i.agent_id, p.network_namespace
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID).Scan(&oldPeerName, &peerType, &interfaceID, &agentID, &networkNamespace)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}
	if err != nil {
		log.Printf("[ERROR] Failed to fetch peer details for rename: %v", err)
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
	err = db.QueryRowContext(r.Context(), `SELECT id FROM wireguard_peers WHERE peer_name = $1`, req.NewPeerName).Scan(&existingID)
	if err == nil {
		respondWithError(w, http.StatusConflict, "A peer with this name already exists", nil)
		return
	} else if err != sql.ErrNoRows {
		log.Printf("[ERROR] Failed to check for existing peer name: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	log.Printf("[INFO] Starting rename for peer %d from '%s' to '%s'", peerID, oldPeerName, req.NewPeerName)

	// PHASE 1: Mark peer for rename
	_, err = db.ExecContext(r.Context(), `
		UPDATE wireguard_peers
		SET pending_rename = true, is_active = false
		WHERE id = $1
	`, peerID)
	if err != nil {
		log.Printf("[ERROR] Failed to mark peer %d for rename: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to initiate rename", nil)
		return
	}

	log.Printf("[INFO] PHASE 1: Peer %d marked pending_rename=true", peerID)

	// PHASE 2: Send rename command to agent
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		// Agent offline - revert pending_rename
		log.Printf("[ERROR] Agent %s not connected - reverting pending_rename for peer %d", agentID, peerID)
		_, _ = db.ExecContext(r.Context(), `UPDATE wireguard_peers SET pending_rename = false, is_active = true WHERE id = $1`, peerID)
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected - cannot rename peer", nil)
		return
	}

	// Create command context for tracking
	requestID := generateRequestID()
	cmdContext := &PeerCommandContext{
		RequestID:     requestID,
		PeerID:        peerID,
		InterfaceID:   interfaceID,
		InterfaceName: "", // Not needed for rename
		PublicKey:     "", // Not needed for rename
		AgentID:       agentID,
		CommandType:   "rename_overlay",
		UserEmail:     userEmail.(string),
		SentAt:        time.Now(),
	}

	// Store new name in context for response handler
	cmdContext.ExtraData = map[string]interface{}{
		"old_peer_name": oldPeerName,
		"new_peer_name": req.NewPeerName,
	}

	// Register command for response tracking
	g.peerCommandsMutex.Lock()
	if g.peerCommands == nil {
		g.peerCommands = make(map[string]*PeerCommandContext)
	}
	g.peerCommands[requestID] = cmdContext
	g.peerCommandsMutex.Unlock()

	// Send command to agent
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command": "rename_overlay_namespace",
			"args": map[string]interface{}{
				"peer_id":       peerID,
				"old_peer_name": oldPeerName,
				"new_peer_name": req.NewPeerName,
			},
		},
		RequestID: requestID,
	}

	if err := agent.SendMessage(message); err != nil {
		// Revert pending_rename flag
		log.Printf("[ERROR] Failed to send rename_overlay_namespace to agent %s: %v - reverting", agentID, err)
		_, _ = db.ExecContext(r.Context(), `UPDATE wireguard_peers SET pending_rename = false, is_active = true WHERE id = $1`, peerID)

		// Remove from tracking
		g.peerCommandsMutex.Lock()
		delete(g.peerCommands, requestID)
		g.peerCommandsMutex.Unlock()

		respondWithError(w, http.StatusInternalServerError, "Failed to send rename command to agent", err)
		return
	}

	log.Printf("[INFO] Sent rename_overlay_namespace command (request_id: %s) to agent %s for peer %d - waiting for confirmation", requestID, agentID, peerID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"message":       "Peer rename initiated - waiting for agent confirmation",
		"peer_id":       peerID,
		"old_peer_name": oldPeerName,
		"new_peer_name": req.NewPeerName,
		"request_id":    requestID,
	})
}

// PeerCommandContext.ExtraData is used to pass additional data to response handlers
// The rename response handler needs to know the new peer name to update the DB
