package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleListBypassNetworks returns bypass networks for an interface
func (g *Gateway) HandleListBypassNetworks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["interfaceId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	routingManager := NewOverlayClientRoutingManager(g)
	networks, err := routingManager.GetBypassNetworks(r.Context(), interfaceID)

	if err != nil {
		logger.Error("Failed to list bypass networks: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"networks": networks,
		"count":    len(networks),
	})
}

// AddBypassNetworkRequest represents a request to add a bypass network
type AddBypassNetworkRequest struct {
	Network     string `json:"network"` // CIDR notation: 10.0.0.0/8
	Description string `json:"description"`
	Priority    int    `json:"priority"`
}

// HandleAddBypassNetwork adds a new bypass network
func (g *Gateway) HandleAddBypassNetwork(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["interfaceId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	var req AddBypassNetworkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Network == "" {
		respondWithError(w, http.StatusBadRequest, "network is required (CIDR notation)", nil)
		return
	}

	if req.Priority == 0 {
		req.Priority = 100
	}

	routingManager := NewOverlayClientRoutingManager(g)
	networkID, err := routingManager.AddBypassNetwork(r.Context(), interfaceID, req.Network, req.Description, req.Priority)

	if err != nil {
		logger.Error("Failed to add bypass network: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Trigger bypass network update via agent
	g.triggerBypassNetworkUpdate(r.Context(), interfaceID)

	g.respondJSON(w, map[string]interface{}{
		"success":    true,
		"message":    "Bypass network added",
		"network_id": networkID,
		"network":    req.Network,
	})
}

// HandleDeleteBypassNetwork removes a bypass network
func (g *Gateway) HandleDeleteBypassNetwork(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	networkID, err := strconv.Atoi(vars["networkId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid network ID", nil)
		return
	}

	// Get interface ID before deleting (for agent notification)
	var interfaceID int
	_ = repository.NewOverlayClientRoutingSQL(g.dbManager.GetDB()).
		GetBypassNetworkInterfaceIDRow(r.Context(), networkID).Scan(&interfaceID)

	routingManager := NewOverlayClientRoutingManager(g)
	err = routingManager.DeleteBypassNetwork(r.Context(), networkID)

	if err != nil {
		logger.Error("Failed to delete bypass network: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Trigger bypass network update via agent
	if interfaceID > 0 {
		g.triggerBypassNetworkUpdate(r.Context(), interfaceID)
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Bypass network deleted",
	})
}

// HandleGetPeerGeoInfo returns geographic info for a peer's client
func (g *Gateway) HandleGetPeerGeoInfo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	var lastSeenIP, countryCode, city string
	var latitude, longitude, rttMs float64

	err = repository.NewOverlayClientRoutingSQL(g.dbManager.GetDB()).
		GetPeerGeoInfoRow(r.Context(), peerID).
		Scan(&lastSeenIP, &countryCode, &city, &latitude, &longitude, &rttMs)

	if err != nil {
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"peer_id":      peerID,
		"last_seen_ip": lastSeenIP,
		"country_code": countryCode,
		"city":         city,
		"latitude":     latitude,
		"longitude":    longitude,
		"rtt_ms":       rttMs,
	})
}

// UpdatePeerGeoRequest represents a request to update peer geo info
type UpdatePeerGeoRequest struct {
	ClientIP string `json:"client_ip"`
}

// HandleUpdatePeerGeoInfo updates geographic info for a peer
func (g *Gateway) HandleUpdatePeerGeoInfo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	var req UpdatePeerGeoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.ClientIP == "" {
		respondWithError(w, http.StatusBadRequest, "client_ip is required", nil)
		return
	}

	routingManager := NewOverlayClientRoutingManager(g)
	err = routingManager.UpdateClientGeoInfo(r.Context(), peerID, req.ClientIP)

	if err != nil {
		logger.Error("Failed to update geo info: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Geo info updated",
		"peer_id": peerID,
	})
}

// HandleListPeerBypassNetworks returns bypass or excluded networks for a specific peer
// Accepts optional query param: ?network_type=bypass|excluded (default: bypass)
func (g *Gateway) HandleListPeerBypassNetworks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	// Get network_type from query param (default: bypass)
	networkType := r.URL.Query().Get("network_type")
	if networkType == "" {
		networkType = "bypass"
	}

	routingManager := NewOverlayClientRoutingManager(g)
	networks, err := routingManager.GetPeerBypassNetworks(r.Context(), peerID, networkType)

	if err != nil {
		if err == sql.ErrNoRows {
			g.respondJSON(w, map[string]interface{}{
				"success":      true,
				"peer_id":      peerID,
				"network_type": networkType,
				"networks":     []PeerBypassNetworkEntry{},
				"count":        0,
			})
			return
		}
		logger.Error("Failed to list peer %s networks for peer %d: %v", networkType, peerID, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"peer_id":      peerID,
		"network_type": networkType,
		"networks":     networks,
		"count":        len(networks),
	})
}

// AddPeerBypassNetworkRequest represents a request to add a peer bypass or excluded network
type AddPeerBypassNetworkRequest struct {
	Network     string `json:"network"`      // CIDR notation: 192.168.1.0/24
	NetworkType string `json:"network_type"` // "bypass" (default) or "excluded"
}

// HandleAddPeerBypassNetwork adds a bypass or excluded network for a peer
func (g *Gateway) HandleAddPeerBypassNetwork(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", resolveWGPeerInterface(r.Context(), g.dbManager.GetDB(), peerID)) {
		return
	}

	var req AddPeerBypassNetworkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Network == "" {
		respondWithError(w, http.StatusBadRequest, "network is required (CIDR notation)", nil)
		return
	}

	// Default to bypass if not specified
	if req.NetworkType == "" {
		req.NetworkType = "bypass"
	}

	routingManager := NewOverlayClientRoutingManager(g)
	err = routingManager.AddPeerBypassNetwork(r.Context(), peerID, req.Network, req.NetworkType)

	if err != nil {
		logger.Error("Failed to add peer %s network: %v", req.NetworkType, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Trigger appropriate update via agent
	if req.NetworkType == "excluded" {
		g.triggerExcludedNetworkCCDUpdate(r.Context(), peerID)
	} else {
		g.triggerPeerBypassNetworkUpdate(r.Context(), peerID)
	}

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"message":      req.NetworkType + " network added",
		"peer_id":      peerID,
		"network":      req.Network,
		"network_type": req.NetworkType,
	})
}

// DeletePeerBypassNetworkRequest represents a request to delete a bypass or excluded network
type DeletePeerBypassNetworkRequest struct {
	Network     string `json:"network"`      // CIDR to remove
	NetworkType string `json:"network_type"` // "bypass" (default) or "excluded"
}

// HandleDeletePeerBypassNetwork removes a bypass or excluded network from a peer
func (g *Gateway) HandleDeletePeerBypassNetwork(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", resolveWGPeerInterface(r.Context(), g.dbManager.GetDB(), peerID)) {
		return
	}

	var req DeletePeerBypassNetworkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Network == "" {
		respondWithError(w, http.StatusBadRequest, "network is required", nil)
		return
	}

	// Default to bypass if not specified
	if req.NetworkType == "" {
		req.NetworkType = "bypass"
	}

	routingManager := NewOverlayClientRoutingManager(g)
	err = routingManager.DeletePeerBypassNetwork(r.Context(), peerID, req.Network, req.NetworkType)

	if err != nil {
		logger.Error("Failed to delete peer %s network: %v", req.NetworkType, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Trigger appropriate update via agent
	if req.NetworkType == "excluded" {
		g.triggerExcludedNetworkCCDUpdate(r.Context(), peerID)
	} else {
		g.triggerPeerBypassNetworkUpdate(r.Context(), peerID)
	}

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"message":      req.NetworkType + " network removed",
		"network_type": req.NetworkType,
	})
}
