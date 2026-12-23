package main

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if req.PrivateKey == "" {
		respondWithError(w, http.StatusBadRequest, "private_key is required", nil)
		return
	}

	derivedPublicKey, err := wgPublicKeyOf(req.PrivateKey)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid private key format", nil)
		return
	}
	if req.PresharedKey != nil {
		if err := validateWireGuardKey(*req.PresharedKey, "preshared_key", false); err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	keyRepo := repository.NewPeerKeyImportSQL(db)
	var publicKey string
	if err := keyRepo.PeerPublicKeyRow(ctx, peerID).Scan(&publicKey); err != nil {
		respondWithError(w, http.StatusNotFound, "peer not found", nil)
		return
	}
	// A key of another peer would give a configuration that never connects.
	if derivedPublicKey != publicKey {
		respondWithError(w, http.StatusBadRequest, "this private key does not belong to the peer's public key", nil)
		return
	}

	// Encrypt private key
	encryptedPrivateKey, err := g.agentKeyManager.EncryptKey(req.PrivateKey)
	if err != nil {
		logger.Error("Failed to encrypt private key for peer %s: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "failed to encrypt private key", nil)
		return
	}

	// Encrypt preshared key if provided
	var encryptedPresharedKey *string
	if req.PresharedKey != nil && *req.PresharedKey != "" {
		encrypted, err := g.agentKeyManager.EncryptKey(*req.PresharedKey)
		if err != nil {
			logger.Error("Failed to encrypt preshared key for peer %s: %v", peerID, err)
			respondWithError(w, http.StatusInternalServerError, "failed to encrypt preshared key", nil)
			return
		}
		encryptedPresharedKey = &encrypted
	}

	// Update peer with encrypted keys
	err = keyRepo.SetPeerImportedKeys(ctx, encryptedPrivateKey, encryptedPresharedKey, peerID)
	if err != nil {
		logger.Error("Failed to update peer %s with encrypted keys: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "failed to save encrypted keys", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Private key imported and encrypted successfully",
	})

	logger.Info("Private key imported for peer %s", peerID)
}

// wgPublicKeyOf derives the public key of a WireGuard private key.
func wgPublicKeyOf(privateKey string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return "", err
	}
	key, err := ecdh.X25519().NewPrivateKey(raw)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}

// handleDeletePeerKeys deletes the stored private key of a peer
func (g *Gateway) handleDeletePeerKeys(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Check if peer exists
	var exists bool
	keyRepo := repository.NewPeerKeyImportSQL(db)
	err := keyRepo.PeerExistsRow(ctx, peerID).Scan(&exists)
	if err != nil || !exists {
		respondWithError(w, http.StatusNotFound, "peer not found", nil)
		return
	}

	err = keyRepo.ClearPeerImportedKeys(ctx, peerID)
	if err != nil {
		logger.Error("Failed to delete keys for peer %s: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "failed to delete keys", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Private key deleted successfully",
	})

	logger.Info("Keys deleted for peer %s", peerID)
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

	logger.Info("Registered peer key import and delete API routes")
}
