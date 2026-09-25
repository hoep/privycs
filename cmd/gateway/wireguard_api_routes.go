package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// WireGuardAPIHandler handles HTTP API requests for WireGuard management
type WireGuardAPIHandler struct {
	integration *WireGuardIntegration
	peersRepo   *repository.VPNPeersRepository
}

// NewWireGuardAPIHandler creates a new WireGuard API handler
func NewWireGuardAPIHandler(integration *WireGuardIntegration, peersRepo *repository.VPNPeersRepository) *WireGuardAPIHandler {
	return &WireGuardAPIHandler{
		integration: integration,
		peersRepo:   peersRepo,
	}
}

// RegisterWireGuardRoutes registers WireGuard API routes with authentication
func (h *WireGuardAPIHandler) RegisterWireGuardRoutes(router *mux.Router, auth *AuthMiddleware) {
	// Authenticated user routes (users can get their own config)
	router.HandleFunc("/api/v1/wireguard/users/{user_id}/config", auth.RequireAdmin(h.GenerateUserConfig)).Methods("GET")
	router.HandleFunc("/api/v1/wireguard/users/{user_id}/config/download", auth.RequireAdmin(h.DownloadUserConfig)).Methods("GET")

	// Admin-only routes
	router.HandleFunc("/api/v1/wireguard/keypair", auth.RequireAdmin(h.GenerateKeyPair)).Methods("POST")
	router.HandleFunc("/api/v1/wireguard/interfaces/{interface_id}/sync", auth.RequireAdmin(h.SyncInterfacePeers)).Methods("POST")
	router.HandleFunc("/api/v1/wireguard/interfaces/{interface_id}/status", auth.RequireAPIAccess(h.GetInterfaceStatus)).Methods("GET")

	// System/agent-only routes (hooks called by agent, not browser)
	router.HandleFunc("/api/v1/vpn/peers/lookup", auth.RequireSystemOrAdmin(h.LookupPeerByPublicKey)).Methods("GET")
	router.HandleFunc("/api/v1/vpn/peers/handshake", auth.RequireSystemOrAdmin(h.UpdatePeerHandshake)).Methods("PATCH")
	router.HandleFunc("/api/v1/wireguard/hooks/connect", auth.RequireSystemOrAdmin(h.HandlePeerConnectHook)).Methods("POST")
	router.HandleFunc("/api/v1/wireguard/hooks/disconnect", auth.RequireSystemOrAdmin(h.HandlePeerDisconnectHook)).Methods("POST")
}

// GenerateUserConfig generates a WireGuard client configuration for a user
func (h *WireGuardAPIHandler) GenerateUserConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	// Get interface_id from query params (default to 1)
	interfaceID := 1
	if idStr := r.URL.Query().Get("interface_id"); idStr != "" {
		if _, err := fmt.Sscanf(idStr, "%d", &interfaceID); err != nil {
			logger.Warning("Failed to parse parameter: %v", err)
		}
	}

	config, err := h.integration.GenerateClientConfig(r.Context(), userID, interfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate client config", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]string{
			"config": config,
		},
	})
}

// DownloadUserConfig downloads a WireGuard client configuration as a .conf file
func (h *WireGuardAPIHandler) DownloadUserConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	// Get interface_id from query params (default to 1)
	interfaceID := 1
	if idStr := r.URL.Query().Get("interface_id"); idStr != "" {
		if _, err := fmt.Sscanf(idStr, "%d", &interfaceID); err != nil {
			logger.Warning("Failed to parse parameter: %v", err)
		}
	}

	config, err := h.integration.GenerateClientConfig(r.Context(), userID, interfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate client config", err)
		return
	}

	// Set headers for file download
	filename := fmt.Sprintf("wireguard-%s.conf", userID)
	w.Header().Set("Content-Type", "application/x-wireguard-profile")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(config)); err != nil {
		logger.Warning("Failed to write config data: %v", err)
	}
}

// GenerateKeyPair generates a WireGuard key pair
func (h *WireGuardAPIHandler) GenerateKeyPair(w http.ResponseWriter, r *http.Request) {
	privateKey, publicKey, err := h.integration.GenerateKeyPair(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate key pair", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]string{
			"private_key": privateKey,
			"public_key":  publicKey,
		},
	})
}

// LookupPeerByPublicKey looks up a peer by public key (used by connection hooks)
func (h *WireGuardAPIHandler) LookupPeerByPublicKey(w http.ResponseWriter, r *http.Request) {
	publicKey := r.URL.Query().Get("public_key")
	if publicKey == "" {
		respondWithError(w, http.StatusBadRequest, "public_key query parameter is required", nil)
		return
	}

	interfaceID := 1
	if idStr := r.URL.Query().Get("interface_id"); idStr != "" {
		if _, err := fmt.Sscanf(idStr, "%d", &interfaceID); err != nil {
			logger.Warning("Failed to parse parameter: %v", err)
		}
	}

	peer, err := h.peersRepo.GetPeerByPublicKey(r.Context(), interfaceID, publicKey)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Peer not found", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    peer,
	})
}

// UpdatePeerHandshakeRequest represents a request to update peer handshake time
type UpdatePeerHandshakeRequest struct {
	PublicKey     string    `json:"public_key"`
	InterfaceID   int       `json:"interface_id"`
	HandshakeTime time.Time `json:"handshake_time"`
}

// UpdatePeerHandshake updates the last handshake time for a peer (used by connection hooks)
func (h *WireGuardAPIHandler) UpdatePeerHandshake(w http.ResponseWriter, r *http.Request) {
	var req UpdatePeerHandshakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.PublicKey == "" {
		respondWithError(w, http.StatusBadRequest, "public_key is required", nil)
		return
	}

	if req.InterfaceID == 0 {
		req.InterfaceID = 1
	}

	if req.HandshakeTime.IsZero() {
		req.HandshakeTime = time.Now()
	}

	err := h.peersRepo.UpdateLastHandshakeByPublicKey(r.Context(), req.InterfaceID, req.PublicKey, req.HandshakeTime)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update handshake time", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Handshake time updated successfully",
	})
}

// SyncInterfacePeers synchronizes all peers on an interface
func (h *WireGuardAPIHandler) SyncInterfacePeers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["interface_id"]

	var intID int
	if _, err := fmt.Sscanf(interfaceID, "%d", &intID); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface_id", err)
		return
	}

	err := h.integration.SyncAllPeers(r.Context(), intID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to sync interface peers", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Interface peers synchronized successfully",
	})
}

// GetInterfaceStatus gets the status of a WireGuard interface
func (h *WireGuardAPIHandler) GetInterfaceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["interface_id"]

	var intID int
	if _, err := fmt.Sscanf(interfaceID, "%d", &intID); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface_id", err)
		return
	}

	// Get interface name (would typically come from database)
	interfaceName := fmt.Sprintf("wg%d", intID)

	status, err := h.integration.GetInterfaceStatus(r.Context(), interfaceName)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get interface status", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    status,
	})
}

// PeerConnectHookRequest represents a hook request for peer connection
type PeerConnectHookRequest struct {
	InterfaceID int    `json:"interface_id"`
	PublicKey   string `json:"public_key"`
	Endpoint    string `json:"endpoint,omitempty"`
}

// HandlePeerConnectHook handles the peer connect hook
func (h *WireGuardAPIHandler) HandlePeerConnectHook(w http.ResponseWriter, r *http.Request) {
	var req PeerConnectHookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.PublicKey == "" {
		respondWithError(w, http.StatusBadRequest, "public_key is required", nil)
		return
	}

	if req.InterfaceID == 0 {
		req.InterfaceID = 1
	}

	err := h.integration.HandlePeerConnect(r.Context(), req.InterfaceID, req.PublicKey)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to handle peer connect", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Peer connected successfully, firewall rules applied",
	})
}

// PeerDisconnectHookRequest represents a hook request for peer disconnection
type PeerDisconnectHookRequest struct {
	InterfaceID int    `json:"interface_id"`
	PublicKey   string `json:"public_key"`
}

// HandlePeerDisconnectHook handles the peer disconnect hook
func (h *WireGuardAPIHandler) HandlePeerDisconnectHook(w http.ResponseWriter, r *http.Request) {
	var req PeerDisconnectHookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.PublicKey == "" {
		respondWithError(w, http.StatusBadRequest, "public_key is required", nil)
		return
	}

	if req.InterfaceID == 0 {
		req.InterfaceID = 1
	}

	err := h.integration.HandlePeerDisconnect(r.Context(), req.InterfaceID, req.PublicKey)
	if err != nil {
		// Log error but don't fail on disconnect
		fmt.Printf("Warning: failed to handle peer disconnect: %v\n", err)
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Peer disconnected successfully",
	})
}
