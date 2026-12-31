package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

	// Push the new bypass network to the agent and WAIT for its answer.
	//
	// This is an admin-initiated action on an HTTP goroutine: the operator is
	// sitting in front of the response, so a synchronous wait is both safe (no
	// hot path, no agent message-queue worker is blocked) and required -- the
	// operator must learn NOW that the rule was not installed. Reporting
	// "Bypass network added" for a command the agent rejected is exactly the
	// lie this endpoint used to tell: the row exists, the ip rule does not, and
	// the client keeps sending that network through the tunnel.
	//
	// The row is deliberately KEPT on failure: it is the desired configuration
	// and the re-apply paths (peer connect, sync) read it. What must not
	// survive is the claim that it is live.
	if err := g.triggerBypassNetworkUpdate(r.Context(), interfaceID); err != nil {
		logger.Error("Bypass network %d stored for interface %d, but the agent did not apply it: %v", networkID, interfaceID, err)
		respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success":    false,
			"applied":    false,
			"message":    "Bypass network was SAVED to the database, but the agent did NOT apply it - the routing rule is not live and traffic to this network still goes through the tunnel",
			"network_id": networkID,
			"network":    req.Network,
			"error":      err.Error(),
		})
		return
	}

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

	// Get interface ID before deleting (for agent notification). sql.ErrNoRows
	// means the network is already gone: a benign idempotent no-op, nothing to
	// withdraw from the agent. Any OTHER lookup error means we cannot tell the
	// agent which interface to re-apply, and that is not benign - the ip rule
	// stays installed while the database says the exception is gone.
	var interfaceID int
	lookupErr := repository.NewOverlayClientRoutingSQL(g.dbManager.GetDB()).
		GetBypassNetworkInterfaceIDRow(r.Context(), networkID).Scan(&interfaceID)

	routingManager := NewOverlayClientRoutingManager(g)
	err = routingManager.DeleteBypassNetwork(r.Context(), networkID)

	if err != nil {
		logger.Error("Failed to delete bypass network: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Withdraw the network on the agent and WAIT for its answer. Admin-initiated,
	// HTTP goroutine: the synchronous wait is safe and the operator learns
	// immediately if the rule is still live. A deletion the agent never applied
	// is the more dangerous direction of this bug -- the database says the
	// traffic is tunnelled again while it still bypasses the tunnel.
	switch {
	case interfaceID > 0:
		if triggerErr := g.triggerBypassNetworkUpdate(r.Context(), interfaceID); triggerErr != nil {
			logger.Error("Bypass network %d deleted from the database, but the agent did not withdraw it on interface %d: %v", networkID, interfaceID, triggerErr)
			respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
				"success":      false,
				"applied":      false,
				"message":      "Bypass network was DELETED from the database, but the agent did NOT withdraw it - the routing rule is still live and traffic to this network still bypasses the tunnel",
				"interface_id": interfaceID,
				"error":        triggerErr.Error(),
			})
			return
		}
	case lookupErr != nil && !errors.Is(lookupErr, sql.ErrNoRows):
		logger.Error("Bypass network %d deleted from the database, but its interface could not be resolved, so no agent was updated: %v", networkID, lookupErr)
		respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success": false,
			"applied": false,
			"message": "Bypass network was DELETED from the database, but its interface could not be resolved, so NO agent was updated - the routing rule may still be live",
			"error":   lookupErr.Error(),
		})
		return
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
	clientType, err := routingManager.requestClientType(r, peerID)
	var networks []PeerBypassNetworkEntry
	switch {
	case errors.Is(err, errClientNotFound):
		err = sql.ErrNoRows // answered as an empty list below
	case err != nil:
		respondClientTypeError(w, peerID, err)
		return
	default:
		networks, err = routingManager.GetPeerBypassNetworks(r.Context(), clientType, peerID, networkType)
	}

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
	clientType, err := routingManager.requestClientType(r, peerID)
	if err != nil {
		respondClientTypeError(w, peerID, err)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, string(clientType), clientInterfaceID(r.Context(), g.dbManager.GetDB(), clientType, peerID)) {
		return
	}
	err = routingManager.AddPeerBypassNetwork(r.Context(), clientType, peerID, req.Network, req.NetworkType)

	if err != nil {
		logger.Error("Failed to add peer %s network: %v", req.NetworkType, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Push the change to the agent and WAIT. Admin-initiated on an HTTP
	// goroutine, so blocking is safe, and the operator must not be told the
	// client's routing changed when it did not: an unapplied "excluded" network
	// leaves the client on a full tunnel without its net_gateway exception, an
	// unapplied "bypass" network leaves the ip rule missing. Both used to be
	// reported as success.
	if applyErr := g.applyPeerNetworkChange(r.Context(), clientType, peerID, req.NetworkType); applyErr != nil {
		logger.Error("Peer %s network %s stored for peer %d, but the agent did not apply it: %v", req.NetworkType, req.Network, peerID, applyErr)
		respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success":      false,
			"applied":      false,
			"message":      "The " + req.NetworkType + " network was SAVED to the database, but the agent did NOT apply it - the client's live routing is unchanged",
			"peer_id":      peerID,
			"network":      req.Network,
			"network_type": req.NetworkType,
			"error":        applyErr.Error(),
		})
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"message":      req.NetworkType + " network added",
		"peer_id":      peerID,
		"network":      req.Network,
		"network_type": req.NetworkType,
	})
}

// applyPeerNetworkChange pushes a peer's changed networks to the agent and waits
// for the agent's answer, returning the agent's own error when the change was not
// applied.
//
// "excluded" networks are client-side net_gateway exceptions and live in the
// OpenVPN CCD file; "bypass" networks are server-side ip rules. The two are
// pushed by different commands, which is the only reason this branch exists.
//
// Honest caveat about the nil return: for IPSec clients
// triggerPeerBypassNetworkUpdate hands off to replaceIPSecBypassNetworksAsync,
// which dispatches asynchronously, so nil there means "dispatched", not
// "applied". Its failure is not lost -- it is escalated through
// reportOverlayRoutingFailure as an operator notification -- but it cannot reach
// this HTTP response. The callers therefore report the DATABASE change on
// success and never claim the agent confirmed it; only the failure path, where
// the agent's answer IS available, speaks about the live state.
func (g *Gateway) applyPeerNetworkChange(ctx context.Context, clientType ClientType, peerID int, networkType string) error {
	if networkType == "excluded" {
		switch clientType {
		case ClientTypeOpenVPN:
			return g.triggerExcludedNetworkCCDUpdate(ctx, peerID)
		case ClientTypeWireGuard:
			// Only the client's own configuration carries its excluded
			// networks; there is nothing to change on the site.
			return nil
		}
	}
	return g.triggerPeerBypassNetworkUpdate(ctx, clientType, peerID)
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
	clientType, err := routingManager.requestClientType(r, peerID)
	if err != nil {
		respondClientTypeError(w, peerID, err)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, string(clientType), clientInterfaceID(r.Context(), g.dbManager.GetDB(), clientType, peerID)) {
		return
	}
	err = routingManager.DeletePeerBypassNetwork(r.Context(), clientType, peerID, req.Network, req.NetworkType)

	if err != nil {
		logger.Error("Failed to delete peer %s network: %v", req.NetworkType, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Withdraw the network on the agent and WAIT. A removal the agent never
	// applied is the dangerous direction: the database says the exception is
	// gone while the ip rule (bypass) or the CCD net_gateway route (excluded) is
	// still live, so the traffic the operator just re-tunnelled keeps leaving
	// outside the tunnel.
	if applyErr := g.applyPeerNetworkChange(r.Context(), clientType, peerID, req.NetworkType); applyErr != nil {
		logger.Error("Peer %s network %s deleted for peer %d, but the agent did not withdraw it: %v", req.NetworkType, req.Network, peerID, applyErr)
		respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success":      false,
			"applied":      false,
			"message":      "The " + req.NetworkType + " network was DELETED from the database, but the agent did NOT withdraw it - the client's live routing still carries the removed exception",
			"peer_id":      peerID,
			"network":      req.Network,
			"network_type": req.NetworkType,
			"error":        applyErr.Error(),
		})
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"message":      req.NetworkType + " network removed",
		"network_type": req.NetworkType,
	})
}
