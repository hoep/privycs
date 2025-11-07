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
// PEER PRIVATE KEY IMPORT API
// ============================================================================
//
// This API allows importing private keys for existing peers, enabling
// the client config download feature for peers that were created with
// client-generated keys.
//
// SECURITY: Admin authentication required
// COMPLIANCE: CLAUDE.md - Keys are encrypted before storage

// ImportPrivateKeyRequest represents request to import a peer's private key
type ImportPrivateKeyRequest struct {
	PrivateKey   string  `json:"private_key"`
	PresharedKey *string `json:"preshared_key,omitempty"`
}

// handleImportPeerPrivateKey imports and encrypts a peer's private key
func (g *Gateway) handleImportPeerPrivateKey(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	var req ImportPrivateKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.PrivateKey == "" {
		http.Error(w, `{"error":"private_key is required"}`, http.StatusBadRequest)
		return
	}

	// Validate private key format (base64, 44 chars for WireGuard)
	if len(req.PrivateKey) != 44 {
		http.Error(w, `{"error":"invalid private key format"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Check if peer exists
	var exists bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM wireguard_peers WHERE id = $1)", peerID).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, `{"error":"peer not found"}`, http.StatusNotFound)
		return
	}

	// Encrypt private key
	encryptedPrivateKey, err := g.agentKeyManager.EncryptKey(req.PrivateKey)
	if err != nil {
		log.Printf("[ERROR] Failed to encrypt private key for peer %s: %v", peerID, err)
		http.Error(w, `{"error":"failed to encrypt private key"}`, http.StatusInternalServerError)
		return
	}

	// Encrypt preshared key if provided
	var encryptedPresharedKey *string
	if req.PresharedKey != nil && *req.PresharedKey != "" {
		encrypted, err := g.agentKeyManager.EncryptKey(*req.PresharedKey)
		if err != nil {
			log.Printf("[ERROR] Failed to encrypt preshared key for peer %s: %v", peerID, err)
			http.Error(w, `{"error":"failed to encrypt preshared key"}`, http.StatusInternalServerError)
			return
		}
		encryptedPresharedKey = &encrypted
	}

	// Update peer with encrypted keys
	updateQuery := `
		UPDATE wireguard_peers
		SET
			private_key_encrypted = $1,
			preshared_key_encrypted = $2,
			updated_at = NOW()
		WHERE id = $3
	`

	_, err = db.ExecContext(ctx, updateQuery, encryptedPrivateKey, encryptedPresharedKey, peerID)
	if err != nil {
		log.Printf("[ERROR] Failed to update peer %s with encrypted keys: %v", peerID, err)
		http.Error(w, `{"error":"failed to save encrypted keys"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Private key imported and encrypted successfully",
	})

	log.Printf("[INFO] Private key imported for peer %s", peerID)
}

// handleDeletePeerKeys deletes imported private and preshared keys for a peer
func (g *Gateway) handleDeletePeerKeys(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Check if peer exists
	var exists bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM wireguard_peers WHERE id = $1)", peerID).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, `{"error":"peer not found"}`, http.StatusNotFound)
		return
	}

	// Delete encrypted keys by setting them to NULL
	updateQuery := `
		UPDATE wireguard_peers
		SET
			private_key_encrypted = NULL,
			preshared_key_encrypted = NULL,
			updated_at = NOW()
		WHERE id = $1
	`

	_, err = db.ExecContext(ctx, updateQuery, peerID)
	if err != nil {
		log.Printf("[ERROR] Failed to delete keys for peer %s: %v", peerID, err)
		http.Error(w, `{"error":"failed to delete keys"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Private and preshared keys deleted successfully",
	})

	log.Printf("[INFO] Keys deleted for peer %s", peerID)
}

// RegisterPeerKeyImportRoutes registers the key import API routes
func (g *Gateway) RegisterPeerKeyImportRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/wireguard/peers/{peer_id}/import-key",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleImportPeerPrivateKey))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/wireguard/peers/{peer_id}/delete-keys",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleDeletePeerKeys))))).Methods("DELETE", "OPTIONS")

	log.Printf("[INFO] Registered peer key import and delete API routes")
}
