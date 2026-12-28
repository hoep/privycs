package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/logger"
)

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
// Step 5 is not advisory. A peer that exists in the database but not on the
// interface is a peer the operator sees as configured and which can never
// connect, so the creation is only reported as successful once the agent has
// confirmed the peer is on the live interface. When it has not, the row is
// rolled back (or, where the agent cannot confirm the removal, kept and flagged
// pending_deletion) and the caller is told. The database and the running
// interface are never allowed to disagree silently in either direction.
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

	// Peer-name char/placeholder validation extracted to services; the plain
	// message is JSON-wrapped here exactly as before.
	if ve := services.ValidatePeerNameChars(req.PeerName); ve != nil {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"`+ve.Msg+`"}`, nil)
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
	err = repository.NewWireGuardSQL(db).
		GetInterfaceAgentNameObfuscationRow(ctx, interfaceID).
		Scan(&agentID, &interfaceName, &interfaceObfuscationEnabled)

	if err != nil {
		logger.Error("Failed to get interface: %v", err)
		respondWithError(w, http.StatusNotFound, `{"success":false,"error":"interface not found"}`, nil)
		return
	}

	// A managed twin clone is written only by the twin engine; for a twin's
	// source this schedules the sync that brings the peer to the clone.
	if !g.enforceNotManagedTwinClone(ctx, w, "wireguard", interfaceID) {
		return
	}

	req.AllowedIPs, err = checkAPIPeerAllowedIPs(ctx, db, interfaceID, req.AllowedIPs)
	if err != nil {
		var input wgPeerInputError
		if errors.As(err, &input) {
			respondWithError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
		logger.Error("[PeerCreate] Failed to check the addresses of the new peer: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to check the peer's addresses", nil)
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

	err = repository.NewWireGuardSQL(db).InsertPeerWithObfuscationRow(ctx,
		interfaceID, publicKey, req.PeerName, presharedKeyEncrypted,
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
	// peer.add writes the interface's config file and applies it with the tool
	// of the interface's kind. The former add_wireguard_peer only ran "wg set":
	// it dropped the preshared key the client's config carries, so the peer never
	// connected, was gone after a restart, and failed on AmneziaWG interfaces.
	addPeerArgs := map[string]interface{}{
		"interface_name":       interfaceName,
		"public_key":           publicKey,
		"wg_interface_ip":      req.AllowedIPs[0],
		"allowed_ips":          req.AllowedIPs,
		"preshared_key":        presharedKey,
		"persistent_keepalive": req.PersistentKeepalive,
		"obfuscation_enabled":  interfaceObfuscationEnabled,
	}

	// Whether the frame could have reached the agent is decided BEFORE it is
	// sent, never from the failure. An agent that applied the peer and then died
	// looks "not connected" afterwards, and deleting the row on that basis would
	// leave the peer LIVE on the interface with no record of it anywhere.
	mayBeOnAgent := g.GetAgentByID(agentID) != nil

	if _, err = g.SendCommandAndWait(agentID, "peer.add", addPeerArgs, 30*time.Second); err != nil {
		logger.Error("[PeerCreate] Failed to add peer '%s' to running interface %s on agent %s: %v",
			req.PeerName, interfaceName, agentID, err)

		// The peer is NOT on the interface (or its state is unknown). Keeping the
		// row and reporting success would hand the operator a peer that looks
		// configured and can never connect, with only a log line to show for it.
		// Compensate instead: rollbackPeerCreation drops the row when the command
		// provably never reached the agent, and otherwise has the agent remove the
		// peer first -- keeping the row flagged pending_deletion + in_config_file
		// =false when that removal cannot be confirmed, so it stays visible and
		// retryable rather than silently diverging from the live interface.
		g.rollbackPeerCreation(ctx, peerID, interfaceID, agentID, interfaceName, publicKey, mayBeOnAgent)

		status := http.StatusInternalServerError
		if errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		respondWithError(w, status, fmt.Sprintf(
			`{"success":false,"error":"peer was not added to the running interface: %v"}`, err), nil)
		return
	}

	logger.Info("[PeerCreate] Successfully added peer '%s' to running interface %s", req.PeerName, interfaceName)

	// The agent confirmed the peer is on the live interface -- record that, so the
	// row and the interface agree. Without this the row keeps the INSERT default
	// in_config_file=false, and the delete path treats such peers as ORPHANED and
	// drops the row WITHOUT asking the agent to remove the peer, which would leave
	// it live on the interface with nothing left in the database to remove it by.
	if err := repository.NewWireGuardSQL(db).SetPeerInConfigFile(ctx, peerID, true); err != nil {
		logger.Error("[PeerCreate] Peer %d is on interface %s but marking in_config_file=true failed: %v"+
			" - the next WireGuard sync re-derives the flag from the agent's reported peers",
			peerID, interfaceName, err)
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

// checkAPIPeerAllowedIPs returns the entries in their normal form. They end up
// in the interface's config file, so only real networks may pass; an entry of
// another peer would silently be taken away from that peer.
func checkAPIPeerAllowedIPs(ctx context.Context, db *sql.DB, interfaceID int, entries []string) ([]string, error) {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		p, err := parseWGPrefix(e)
		if err != nil {
			return nil, wgPeerInputError{fmt.Errorf("allowed_ips: %q is not a valid address or network", e)}
		}
		if p.Bits() == 0 {
			return nil, wgPeerInputError{fmt.Errorf("allowed_ips: %s would send all traffic of the site to this peer", p)}
		}
		out = append(out, p.Masked().String())
	}
	return out, checkWGPeerEntriesFree(ctx, db, interfaceID, 0, out)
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
