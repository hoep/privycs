package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/logger"
)

// Placeholder pattern for peer name validation (shared with interfaces_peers_api.go)
var peerNamePlaceholderPattern = regexp.MustCompile(`(?i)(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|<.*>|\[.*\])`)

// ============================================================================
// WIREGUARD PEER CREATION API WITH AUTO KEY GENERATION
// ============================================================================
//
// This API creates WireGuard peers with automatic server-side key generation
// for maximum convenience and immediate config download capability.
//
// Flow:
// 1. Request peer creation (peer_name, allowed_ips)
// 2. Gateway requests Agent to generate WireGuard keypair
// 3. Gateway encrypts keys with Agent Encryption Key
// 4. Gateway stores peer in wireguard_peers table
// 5. Gateway adds peer to running interface via Agent command
// 6. Return peer data with config download capability
//
// SECURITY: Admin authentication required
// COMPLIANCE: CLAUDE.md - All keys encrypted before storage

// CreateWireGuardPeerRequest represents the API request to create a peer
type CreateWireGuardPeerRequest struct {
	PeerName            string   `json:"peer_name"`
	AllowedIPs          []string `json:"allowed_ips"`          // e.g. ["10.100.110.5/32", "fd42:42:42::5/128"]
	PersistentKeepalive int      `json:"persistent_keepalive"` // default: 25
	PeerType            string   `json:"peer_type"`            // default: "client"

	// Optional per-peer override of Jc/Jmin/Jmax for AWG-enabled
	// interfaces. Only meaningful when the parent interface has
	// obfuscation_enabled=true; ignored otherwise. Custom UnmarshalJSON
	// on AWGPeerObfuscationOverrides rejects any non-Jc/Jmin/Jmax key
	// at decode time so invalid payloads return 400 BadRequest cleanly
	// instead of silently corrupting tunnel-wide config.
	ObfuscationOverrides *entities.AWGPeerObfuscationOverrides `json:"obfuscation_overrides,omitempty"`
}

// CreateWireGuardPeerResponse represents the API response
type CreateWireGuardPeerResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Peer    *struct {
		ID                  int      `json:"id"`
		PeerName            string   `json:"peer_name"`
		PublicKey           string   `json:"public_key"`
		AllowedIPs          []string `json:"allowed_ips"`
		PersistentKeepalive int      `json:"persistent_keepalive"`
		PeerType            string   `json:"peer_type"`
		InterfaceID         int      `json:"interface_id"`
		CanDownloadConfig   bool     `json:"can_download_config"` // Always true for auto-generated keys
	} `json:"peer,omitempty"`
}

// handleCreateWireGuardPeer creates a new WireGuard peer with auto-generated keys
func (g *Gateway) handleCreateWireGuardPeer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceIDStr := vars["interface_id"]
	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"invalid interface_id"}`, nil)
		return
	}

	var req CreateWireGuardPeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"invalid request body"}`, nil)
		return
	}

	// Validate required fields
	if req.PeerName == "" {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"peer_name is required"}`, nil)
		return
	}

	// Validate peer name for placeholder patterns and invalid characters
	if strings.ContainsAny(req.PeerName, "<>\"'\\;&|`$(){}[]") {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"peer_name contains invalid characters"}`, nil)
		return
	}
	if peerNamePlaceholderPattern.MatchString(req.PeerName) {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"peer_name appears to be a placeholder - please provide a meaningful name"}`, nil)
		return
	}

	if len(req.AllowedIPs) == 0 {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"allowed_ips is required"}`, nil)
		return
	}

	// Set defaults
	if req.PersistentKeepalive == 0 {
		req.PersistentKeepalive = 25
	}
	if req.PeerType == "" {
		req.PeerType = "client"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	// Get interface details to find agent_id
	db := g.dbManager.GetDB()
	var agentID, interfaceName string
	var interfaceObfuscationEnabled bool
	err = db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(obfuscation_enabled, false)
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&agentID, &interfaceName, &interfaceObfuscationEnabled)

	if err != nil {
		logger.Error("Failed to get interface: %v", err)
		respondWithError(w, http.StatusNotFound, `{"success":false,"error":"interface not found"}`, nil)
		return
	}

	// Reject per-peer AWG override on a vanilla-WG parent. The Jc/Jmin/
	// Jmax override only makes sense when the interface itself runs
	// awg-quick — storing it against a vanilla-WG peer would silently
	// inflate the peer's .conf with fields the client cannot use, and
	// confuses downstream tooling that expects "obfuscation overrides
	// imply obfuscated interface". Frontend already gates the section
	// behind `obfuscation_enabled` of the parent; this is the API-level
	// belt to that braces.
	if !interfaceObfuscationEnabled && req.ObfuscationOverrides != nil && !req.ObfuscationOverrides.IsEmpty() {
		respondWithError(w, http.StatusBadRequest,
			`{"success":false,"error":"obfuscation_overrides may only be set when the parent interface has obfuscation_enabled=true"}`, nil)
		return
	}

	// Step 1: Generate WireGuard keypair via Agent
	logger.Info("[PeerCreate] Generating WireGuard keypair for peer '%s' on interface %s", req.PeerName, interfaceName)
	privateKey, publicKey, presharedKey, err := g.GenerateWireGuardKeypair(agentID)
	if err != nil {
		logger.Error("Failed to generate keypair: %v", err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf(`{"success":false,"error":"failed to generate keys: %v"}`, err), nil)
		return
	}

	logger.Info("[PeerCreate] Generated keys for peer '%s': public_key=%s", req.PeerName, publicKey)

	// Step 2: Encrypt keys with Agent Encryption Key
	privateKeyEncrypted, err := encryptWithAgentKey(g.agentKeyManager, agentID, privateKey)
	if err != nil {
		logger.Error("Failed to encrypt private key: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to encrypt private key"}`, nil)
		return
	}

	presharedKeyEncrypted, err := encryptWithAgentKey(g.agentKeyManager, agentID, presharedKey)
	if err != nil {
		logger.Error("Failed to encrypt preshared key: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to encrypt preshared key"}`, nil)
		return
	}

	// Step 3: Store peer in database
	var peerID int
	allowedIPsStr := ""
	for i, ip := range req.AllowedIPs {
		if i > 0 {
			allowedIPsStr += ","
		}
		allowedIPsStr += ip
	}

	// Per-peer AWG override (Jc/Jmin/Jmax). serializeObfuscationOverrides
	// returns nil when the request omits / clears the override; the DB
	// then stores SQL NULL meaning "peer inherits the parent interface
	// obfuscation_config unchanged". Custom UnmarshalJSON has already
	// rejected any non-Jc/Jmin/Jmax field on the request side.
	obfOverridesJSON, awgErr := serializeObfuscationOverrides(req.ObfuscationOverrides)
	if awgErr != nil {
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf(`{"success":false,"error":%q}`, awgErr.Error()), nil)
		return
	}
	var obfOverridesArg interface{}
	if obfOverridesJSON != nil {
		obfOverridesArg = obfOverridesJSON
	} else {
		obfOverridesArg = nil
	}

	err = db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, preshared_key_encrypted,
			allowed_ips, persistent_keepalive, peer_type,
			private_key_encrypted, encryption_method,
			obfuscation_overrides,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb, NOW(), NOW())
		RETURNING id
	`, interfaceID, publicKey, req.PeerName, presharedKeyEncrypted,
		allowedIPsStr, req.PersistentKeepalive, req.PeerType,
		privateKeyEncrypted, "aes-256-gcm",
		obfOverridesArg).Scan(&peerID)

	if err != nil {
		logger.Error("Failed to insert peer into database: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to create peer in database"}`, nil)
		return
	}

	logger.Info("[PeerCreate] Stored peer '%s' in database with ID %d", req.PeerName, peerID)

	// Step 4: Add peer to running interface via Agent command
	logger.Info("[PeerCreate] Adding peer '%s' to running interface %s on agent %s", req.PeerName, interfaceName, agentID)
	addPeerArgs := map[string]interface{}{
		"interface":            interfaceName,
		"public_key":           publicKey,
		"allowed_ips":          allowedIPsStr,
		"preshared_key":        presharedKey,
		"persistent_keepalive": req.PersistentKeepalive,
	}

	_, err = g.SendCommandAndWait(agentID, "add_wireguard_peer", addPeerArgs, 30*time.Second)
	if err != nil {
		logger.Warning("Failed to add peer to running interface (peer still saved in DB): %v", err)
		// Don't fail the request - peer is saved, user can restart interface manually
	} else {
		logger.Info("[PeerCreate] Successfully added peer '%s' to running interface %s", req.PeerName, interfaceName)
	}

	// Step 5: Return success response
	response := CreateWireGuardPeerResponse{
		Success: true,
		Message: "Peer created successfully with auto-generated keys",
	}
	response.Peer = &struct {
		ID                  int      `json:"id"`
		PeerName            string   `json:"peer_name"`
		PublicKey           string   `json:"public_key"`
		AllowedIPs          []string `json:"allowed_ips"`
		PersistentKeepalive int      `json:"persistent_keepalive"`
		PeerType            string   `json:"peer_type"`
		InterfaceID         int      `json:"interface_id"`
		CanDownloadConfig   bool     `json:"can_download_config"`
	}{
		ID:                  peerID,
		PeerName:            req.PeerName,
		PublicKey:           publicKey,
		AllowedIPs:          req.AllowedIPs,
		PersistentKeepalive: req.PersistentKeepalive,
		PeerType:            req.PeerType,
		InterfaceID:         interfaceID,
		CanDownloadConfig:   true, // Always true for auto-generated keys
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

	logger.Info("[PeerCreate] Peer '%s' created successfully with auto-generated keys (ID: %d)", req.PeerName, peerID)
}

// encryptWithAgentKey is a helper to encrypt data using agent's encryption key
func encryptWithAgentKey(km *AgentKeyManager, agentID, plaintext string) (string, error) {
	// For now, we encrypt with master key which works for both decryption paths
	// (DecryptWithAgentKey tries agent key first, then falls back to master key)
	// TODO: Implement proper agent-key-specific encryption for cleaner separation
	return km.EncryptKey(plaintext)
}

// RegisterWireGuardPeerCreateRoutes registers peer creation API routes
func (g *Gateway) RegisterWireGuardPeerCreateRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/wireguard/interfaces/{interface_id}/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleCreateWireGuardPeer))))).Methods("POST", "OPTIONS")

	logger.Info("Registered WireGuard peer creation API routes")
}
