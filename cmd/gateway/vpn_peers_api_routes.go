package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// RegisterVPNPeersRoutes registers VPN peers API routes
func (h *NetworkAccessAPIHandler) RegisterVPNPeersRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/vpn/peers", h.CreateVPNPeer).Methods("POST")
	router.HandleFunc("/api/v1/vpn/peers/{peer_id:[0-9a-fA-F-]{8,}}", h.GetVPNPeer).Methods("GET")
	router.HandleFunc("/api/v1/vpn/peers/{peer_id:[0-9a-fA-F-]{8,}}", h.UpdateVPNPeer).Methods("PUT")
	router.HandleFunc("/api/v1/vpn/peers/{peer_id:[0-9a-fA-F-]{8,}}", h.DeleteVPNPeer).Methods("DELETE")
	router.HandleFunc("/api/v1/vpn/users/{user_id}/peers", h.ListUserVPNPeers).Methods("GET")
	router.HandleFunc("/api/v1/vpn/interfaces/{interface_id}/peers", h.ListInterfaceVPNPeers).Methods("GET")
}

// VPNPeerAPIRequest represents the HTTP API request to create a VPN peer
type VPNPeerAPIRequest struct {
	PeerName            string   `json:"peer_name"`
	UserID              *string  `json:"user_id,omitempty"`
	InterfaceID         int      `json:"interface_id"`
	PeerType            string   `json:"peer_type"`
	PublicKey           *string  `json:"public_key,omitempty"`
	PresharedKey        *string  `json:"preshared_key,omitempty"`
	VPNIP               string   `json:"vpn_ip"`
	AllowedIPs          []string `json:"allowed_ips,omitempty"`
	Endpoint            *string  `json:"endpoint,omitempty"`
	PersistentKeepalive int      `json:"persistent_keepalive,omitempty"`
}

// CreateVPNPeer creates a new VPN peer
func (h *NetworkAccessAPIHandler) CreateVPNPeer(w http.ResponseWriter, r *http.Request) {
	var req VPNPeerAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.PeerName == "" {
		respondWithError(w, http.StatusBadRequest, "peer_name is required", nil)
		return
	}

	if req.InterfaceID == 0 {
		respondWithError(w, http.StatusBadRequest, "interface_id is required", nil)
		return
	}

	if req.VPNIP == "" {
		respondWithError(w, http.StatusBadRequest, "vpn_ip is required", nil)
		return
	}

	authenticatedUserID := r.Context().Value("user_id")
	var createdBy *string
	if authenticatedUserID != nil {
		userIDStr := authenticatedUserID.(string)
		createdBy = &userIDStr
	}

	peerReq := &repository.CreateVPNPeerRequest{
		PeerName:            req.PeerName,
		UserID:              req.UserID,
		InterfaceID:         req.InterfaceID,
		PeerType:            req.PeerType,
		PublicKey:           req.PublicKey,
		PresharedKey:        req.PresharedKey,
		VPNIP:               req.VPNIP,
		AllowedIPs:          req.AllowedIPs,
		Endpoint:            req.Endpoint,
		PersistentKeepalive: req.PersistentKeepalive,
		CreatedBy:           createdBy,
	}

	peer, err := h.peersRepo.CreateVPNPeer(r.Context(), peerReq)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create VPN peer", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "VPN peer created successfully",
		"data":    peer,
	})
}

// GetVPNPeer retrieves a VPN peer by ID
func (h *NetworkAccessAPIHandler) GetVPNPeer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	peer, err := h.peersRepo.GetVPNPeer(r.Context(), peerID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "VPN peer not found", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    peer,
	})
}

// UpdateVPNPeer updates a VPN peer
func (h *NetworkAccessAPIHandler) UpdateVPNPeer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	var req VPNPeerAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	peerReq := &repository.CreateVPNPeerRequest{
		PeerName:            req.PeerName,
		UserID:              req.UserID,
		InterfaceID:         req.InterfaceID,
		PeerType:            req.PeerType,
		PublicKey:           req.PublicKey,
		PresharedKey:        req.PresharedKey,
		VPNIP:               req.VPNIP,
		AllowedIPs:          req.AllowedIPs,
		Endpoint:            req.Endpoint,
		PersistentKeepalive: req.PersistentKeepalive,
	}

	peer, err := h.peersRepo.UpdateVPNPeer(r.Context(), peerID, peerReq)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update VPN peer", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "VPN peer updated successfully",
		"data":    peer,
	})
}

// DeleteVPNPeer deletes a VPN peer
func (h *NetworkAccessAPIHandler) DeleteVPNPeer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	err := h.peersRepo.DeleteVPNPeer(r.Context(), peerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete VPN peer", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "VPN peer deleted successfully",
	})
}

// ListUserVPNPeers lists all VPN peers for a user
func (h *NetworkAccessAPIHandler) ListUserVPNPeers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	peers, err := h.peersRepo.ListUserPeers(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list user VPN peers", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    peers,
		"count":   len(peers),
	})
}

// ListInterfaceVPNPeers lists all VPN peers on an interface
func (h *NetworkAccessAPIHandler) ListInterfaceVPNPeers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["interface_id"]

	// Convert interfaceID to int
	var intID int
	if _, err := fmt.Sscanf(interfaceID, "%d", &intID); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface_id", err)
		return
	}

	peers, err := h.peersRepo.ListInterfacePeers(r.Context(), intID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list interface VPN peers", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    peers,
		"count":   len(peers),
	})
}
