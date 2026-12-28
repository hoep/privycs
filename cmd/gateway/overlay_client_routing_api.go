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

// RegisterOverlayClientRoutingRoutes registers all overlay client routing API routes
func (g *Gateway) RegisterOverlayClientRoutingRoutes(router *mux.Router) {
	authMiddleware := NewAuthMiddleware(g)

	// Exit selection and routing
	router.HandleFunc("/api/v1/overlay/routing/select-exit",
		authMiddleware.RequireAdmin(g.HandleSelectExit)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing/exits",
		authMiddleware.RequireAdmin(g.HandleListAvailableExits)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing/regions",
		authMiddleware.RequireAdmin(g.HandleListAvailableRegions)).Methods("GET", "OPTIONS")

	// Manual exit assignment
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/exit",
		authMiddleware.RequireAdmin(g.HandleSetPeerExit)).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/exit",
		authMiddleware.RequireAdmin(g.HandleGetPeerExit)).Methods("GET")
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/routing",
		authMiddleware.RequireAdmin(g.HandleGetPeerRouting)).Methods("GET", "OPTIONS")

	// Round robin configuration
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/round-robin",
		authMiddleware.RequireAdmin(g.HandleSetRoundRobin)).Methods("PUT", "OPTIONS")

	// Bypass networks (split tunneling) - Interface level
	router.HandleFunc("/api/v1/overlay/routing/interface/{interfaceId}/bypass-networks",
		authMiddleware.RequireAdmin(g.HandleListBypassNetworks)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing/interface/{interfaceId}/bypass-networks",
		authMiddleware.RequireAdmin(g.HandleAddBypassNetwork)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing/bypass-networks/{networkId}",
		authMiddleware.RequireAdmin(g.HandleDeleteBypassNetwork)).Methods("DELETE", "OPTIONS")

	// Bypass networks (split tunneling) - Peer level (uses server_networks field)
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/bypass-networks",
		authMiddleware.RequireAdmin(g.HandleListPeerBypassNetworks)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/bypass-networks",
		authMiddleware.RequireAdmin(g.HandleAddPeerBypassNetwork)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/bypass-networks",
		authMiddleware.RequireAdmin(g.HandleDeletePeerBypassNetwork)).Methods("DELETE", "OPTIONS")
	// Batch: stores a whole set and pushes to the agent ONCE. Adding a peer's 19
	// bypass networks one request at a time cost 28 seconds, because each request
	// pushed the peer's complete set and waited (see
	// HandleAddPeerBypassNetworksBatch). The single-network route above is kept for
	// one-off additions.
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/bypass-networks/batch",
		authMiddleware.RequireAdmin(g.HandleAddPeerBypassNetworksBatch)).Methods("POST", "OPTIONS")
	// Replace: the edit modals hold a DESIRED SET, and expressing that as a delete
	// per removal plus a post per addition cost one agent push each. PUT takes the
	// whole set, diffs it here and pushes once.
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/bypass-networks",
		authMiddleware.RequireAdmin(g.HandleReplacePeerBypassNetworks)).Methods("PUT")

	// Client geo info
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/geo",
		authMiddleware.RequireAdmin(g.HandleGetPeerGeoInfo)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing/peer/{peerId}/geo",
		authMiddleware.RequireAdmin(g.HandleUpdatePeerGeoInfo)).Methods("PUT", "OPTIONS")
}

// SelectExitRequest represents a request to select an exit
type SelectExitRequest struct {
	ClientPeerID        int    `json:"client_peer_id"`
	Policy              string `json:"policy"` // manual, geo, lowest_latency, round_robin
	ProviderInterfaceID int    `json:"provider_interface_id"`
	ServerInterfaceID   int    `json:"server_interface_id"` // Optional: overlay_clients interface ID
	ClientProtocol      string `json:"client_protocol"`     // wireguard, openvpn or ipsec; required when the id exists for more than one
}

// HandleSelectExit selects the best VPN exit for a client peer
// Supports both WireGuard peers and OpenVPN clients
func (g *Gateway) HandleSelectExit(w http.ResponseWriter, r *http.Request) {
	logger.Info("SelectExit: Handler called from %s", r.RemoteAddr)

	var req SelectExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("SelectExit: Invalid request body: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	logger.Debug("SelectExit: Received request: client_peer_id=%d, policy=%s, provider_interface_id=%d, server_interface_id=%d",
		req.ClientPeerID, req.Policy, req.ProviderInterfaceID, req.ServerInterfaceID)

	if req.ClientPeerID == 0 {
		logger.Error("SelectExit: client_peer_id is required")
		respondWithError(w, http.StatusBadRequest, "client_peer_id is required", nil)
		return
	}

	if req.ProviderInterfaceID == 0 {
		logger.Error("SelectExit: provider_interface_id is required (client_peer_id=%d)", req.ClientPeerID)
		respondWithError(w, http.StatusBadRequest, "provider_interface_id is required", nil)
		return
	}

	policy := RoutingPolicy(req.Policy)
	if policy == "" {
		policy = RoutingPolicyLowestLatency
	}

	ctx := r.Context()
	db := g.dbManager.GetDB()

	resolvedType, err := NewOverlayClientRoutingManager(g).ResolveClientType(ctx, req.ClientPeerID, req.ClientProtocol)
	if err != nil {
		respondClientTypeError(w, req.ClientPeerID, err)
		return
	}
	clientProtocol := string(resolvedType)

	// For IPSec and OpenVPN: override provider_interface_id with the actual
	// overlay_provider_interface_id from the connection's interface.
	// The frontend may send a generic overlay_providers interface (e.g., the first
	// one it finds), but each protocol-specific interface has its own FK to the
	// correct provider (e.g., IPSec -> WireGuard provider 2939, not OpenVPN 24).
	if clientProtocol == "ipsec" {
		actualProviderID, err := repository.NewIPSecSQL(db).GetConnectionProviderInterfaceID(ctx, req.ClientPeerID)
		if err == nil && actualProviderID > 0 {
			logger.Debug("SelectExit: Overriding provider_interface_id %d -> %d for IPSec connection %d",
				req.ProviderInterfaceID, actualProviderID, req.ClientPeerID)
			req.ProviderInterfaceID = actualProviderID
		}
	} else if clientProtocol == "openvpn" {
		actualProviderID, err := repository.NewOpenVPNSQL(db).GetClientProviderInterfaceID(ctx, req.ClientPeerID)
		if err == nil && actualProviderID > 0 {
			logger.Debug("SelectExit: Overriding provider_interface_id %d -> %d for OpenVPN client %d",
				req.ProviderInterfaceID, actualProviderID, req.ClientPeerID)
			req.ProviderInterfaceID = actualProviderID
		}
	}

	// Determine client interface ID for exit pool lookup
	clientInterfaceID := req.ServerInterfaceID
	clientVPNType := clientProtocol

	// If not explicitly provided, try to get the client's interface ID
	if clientInterfaceID == 0 {
		switch clientProtocol {
		case "wireguard":
			// Get the WireGuard interface the peer belongs to
			clientInterfaceID, _ = repository.NewWireGuardSQL(db).GetPeerInterfaceID(ctx, req.ClientPeerID)
		case "openvpn":
			// Get the OpenVPN interface the client belongs to
			clientInterfaceID, _ = repository.NewOpenVPNSQL(db).GetClientInterfaceID(ctx, req.ClientPeerID)
		case "ipsec":
			// Get the IPSec interface the connection belongs to
			clientInterfaceID, _ = repository.NewIPSecSQL(db).GetConnectionInterfaceID(ctx, req.ClientPeerID)
		}
	}

	logger.Debug("SelectExit: Using client interface %d (%s) for exit pool lookup", clientInterfaceID, clientVPNType)

	routingManager := NewOverlayClientRoutingManager(g)
	exit, err := routingManager.SelectExitForPeerWithPool(ctx, req.ClientPeerID, policy, req.ProviderInterfaceID, clientInterfaceID, clientVPNType)

	if err != nil {
		logger.Error("Failed to select exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Store the routing policy and selected exit in database
	serverInterfaceID := req.ServerInterfaceID

	switch clientProtocol {
	case "ipsec":
		// IPSec connection: get the overlay_provider_interface_id (WireGuard interface)
		// because peer_routing_rules.server_interface_id has FK to wireguard_interfaces
		var err error
		serverInterfaceID, err = repository.NewIPSecSQL(db).GetConnectionProviderInterfaceID(ctx, req.ClientPeerID)
		if err != nil {
			logger.Error("Failed to get IPSec connection overlay provider interface: %v", err)
			respondWithError(w, http.StatusBadRequest, "Failed to get client interface (no overlay provider configured for IPSec interface)", nil)
			return
		}
		logger.Debug("SelectExit: IPSec connection %d using overlay_provider_interface_id=%d", req.ClientPeerID, serverInterfaceID)

		// Upsert the routing rule for IPSec connection
		// Use different columns based on exit protocol
		exitProtocol := exit.ExitProtocol
		if exitProtocol == "" {
			exitProtocol = "wireguard"
		}

		ipsecRepo := repository.NewIPSecSQL(db)
		if exitProtocol == "openvpn" {
			err = ipsecRepo.UpsertConnectionRoutingRuleOVExit(ctx, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		} else {
			err = ipsecRepo.UpsertConnectionRoutingRuleWGExit(ctx, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		}

		if err != nil {
			logger.Error("Failed to store routing rule for IPSec connection (exit_protocol=%s, exit_id=%d): %v", exitProtocol, exit.ExitPeerID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to store routing rule", nil)
			return
		}

		logger.Info("Stored routing policy '%s' for IPSec connection %d with %s exit %d", policy, req.ClientPeerID, exitProtocol, exit.ExitPeerID)

		// Trigger routing for already-connected IPSec clients.
		// When the user sets a routing policy AFTER the client has already connected,
		// the ipsec_client_connected handler won't fire again. We must trigger routing now.
		var connVIP sql.NullString
		var connVIPv6 sql.NullString
		var connAgentID string
		var connInterfaceName string
		var isConnected bool
		connErr := repository.NewIPSecSQL(db).GetConnectionConnectionStateRow(ctx, req.ClientPeerID).Scan(
			&connVIP, &connVIPv6, &connAgentID, &connInterfaceName, &isConnected,
		)
		if connErr == nil && isConnected && connVIP.Valid && connVIP.String != "" {
			vip := connVIP.String
			vip6 := ""
			if connVIPv6.Valid {
				vip6 = connVIPv6.String
			}
			logger.Info("IPSec connection %d is already connected (vip=%s), triggering routing setup now", req.ClientPeerID, vip)
			// Outlives the request: with the request's context the setup was
			// cancelled as soon as this handler had answered.
			go g.processIPSecAutoRouting(context.WithoutCancel(ctx), connAgentID, req.ClientPeerID, vip, vip6, connInterfaceName)
		}

	case "openvpn":
		// OpenVPN client: ALWAYS get the overlay_provider_interface_id (WireGuard interface)
		// because peer_routing_rules.server_interface_id has FK to wireguard_interfaces
		// The frontend may send the OpenVPN interface ID, but we need the WireGuard provider ID
		var err error
		serverInterfaceID, err = repository.NewOpenVPNSQL(db).GetClientProviderInterfaceID(ctx, req.ClientPeerID)
		if err != nil {
			logger.Error("Failed to get OpenVPN client overlay provider interface: %v", err)
			respondWithError(w, http.StatusBadRequest, "Failed to get client interface (no overlay provider configured)", nil)
			return
		}
		logger.Debug("SelectExit: OpenVPN client %d using overlay_provider_interface_id=%d", req.ClientPeerID, serverInterfaceID)

		// Upsert the routing rule for OpenVPN client
		// Use different columns based on exit protocol (cross-protocol support)
		exitProtocol := exit.ExitProtocol
		if exitProtocol == "" {
			exitProtocol = "wireguard"
		}

		ovRepo := repository.NewOpenVPNSQL(db)
		if exitProtocol == "openvpn" {
			// OpenVPN client → OpenVPN exit
			err = ovRepo.UpsertClientRoutingRuleOVExit(ctx, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		} else {
			// OpenVPN client → WireGuard exit
			err = ovRepo.UpsertClientRoutingRuleWGExit(ctx, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		}

		if err != nil {
			logger.Error("Failed to store routing rule for OpenVPN client (exit_protocol=%s, exit_id=%d): %v", exitProtocol, exit.ExitPeerID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to store routing rule", nil)
			return
		}

		logger.Info("Stored routing policy '%s' for OpenVPN client %d with %s exit %d", policy, req.ClientPeerID, exitProtocol, exit.ExitPeerID)

	default:
		// WireGuard peer: original logic
		if serverInterfaceID == 0 {
			var err error
			serverInterfaceID, err = repository.NewWireGuardSQL(db).GetPeerInterfaceID(ctx, req.ClientPeerID)
			if err != nil {
				logger.Error("Failed to get peer interface: %v", err)
				respondWithError(w, http.StatusInternalServerError, "Failed to get peer interface", nil)
				return
			}
		}

		// Upsert the routing rule for WireGuard peer
		// Use different columns based on exit protocol (cross-protocol support)
		exitProtocol := exit.ExitProtocol
		if exitProtocol == "" {
			exitProtocol = "wireguard" // Default for backwards compatibility
		}

		wgRepo := repository.NewWireGuardSQL(db)
		if exitProtocol == "openvpn" {
			// Cross-protocol: WireGuard client using OpenVPN exit
			err = wgRepo.UpsertPeerRoutingRuleOVExit(ctx, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		} else {
			// Same-protocol: WireGuard client using WireGuard exit
			err = wgRepo.UpsertPeerRoutingRuleWGExit(ctx, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		}

		if err != nil {
			logger.Error("Failed to store routing rule: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to store routing rule", nil)
			return
		}

		logger.Info("Stored routing policy '%s' for WireGuard peer %d with %s exit %d", policy, req.ClientPeerID, exitProtocol, exit.ExitPeerID)

		// Apply the selection on the agent. A non-WireGuard exit (e.g. an
		// OpenVPN exit from the exit pool) needs the cross-protocol command;
		// without it the choice was stored but never applied, and the client
		// kept its previous exit while the page showed none.
		if exitProtocol == "wireguard" {
			g.triggerRoutingUpdate(ctx, req.ClientPeerID, exit.ExitPeerID, serverInterfaceID)
		} else if agentID, agentErr := wgRepo.GetAgentIDByPeerID(ctx, req.ClientPeerID); agentErr != nil {
			logger.Error("SelectExit: no agent for WireGuard peer %d, %s exit %d not applied: %v", req.ClientPeerID, exitProtocol, exit.ExitPeerID, agentErr)
		} else {
			g.triggerCrossProtocolRoutingForWGPeer(ctx, agentID, req.ClientPeerID, exit.ExitPeerID, exitProtocol, serverInterfaceID)
		}
	}

	g.respondJSON(w, map[string]interface{}{
		"success":         true,
		"exit":            exit,
		"policy":          string(policy),
		"client_protocol": clientProtocol,
	})
}

// HandleListAvailableExits returns all available VPN exits
func (g *Gateway) HandleListAvailableExits(w http.ResponseWriter, r *http.Request) {
	providerInterfaceID, _ := strconv.Atoi(r.URL.Query().Get("provider_interface_id"))

	if providerInterfaceID == 0 {
		// Try to find the default overlay_providers interface
		var defaultID int
		err := repository.NewOverlayClientRoutingSQL(g.dbManager.GetDB()).
			GetDefaultOverlayProviderInterfaceRow(r.Context()).Scan(&defaultID)

		if err != nil {
			respondWithError(w, http.StatusBadRequest, "provider_interface_id is required", nil)
			return
		}
		providerInterfaceID = defaultID
	}

	routingManager := NewOverlayClientRoutingManager(g)
	exits, err := routingManager.GetAvailableExits(r.Context(), providerInterfaceID)

	if err != nil {
		logger.Error("Failed to list exits: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"exits":   exits,
		"count":   len(exits),
	})
}

// HandleListAvailableRegions returns all available regions with exit counts
func (g *Gateway) HandleListAvailableRegions(w http.ResponseWriter, r *http.Request) {
	providerInterfaceID, _ := strconv.Atoi(r.URL.Query().Get("provider_interface_id"))

	if providerInterfaceID == 0 {
		var defaultID int
		_ = repository.NewOverlayClientRoutingSQL(g.dbManager.GetDB()).
			GetDefaultOverlayProviderInterfaceRow(r.Context()).Scan(&defaultID)
		providerInterfaceID = defaultID
	}

	routingManager := NewOverlayClientRoutingManager(g)
	regions, err := routingManager.GetAvailableRegions(r.Context(), providerInterfaceID)

	if err != nil {
		logger.Error("Failed to list regions: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"regions": regions,
	})
}

// SetPeerExitRequest represents a request to set manual exit
type SetPeerExitRequest struct {
	ExitPeerID        int `json:"exit_peer_id"`
	ServerInterfaceID int `json:"server_interface_id"`
}

// HandleSetPeerExit manually assigns an exit to a peer
func (g *Gateway) HandleSetPeerExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	var req SetPeerExitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.ExitPeerID == 0 {
		respondWithError(w, http.StatusBadRequest, "exit_peer_id is required", nil)
		return
	}

	if req.ServerInterfaceID == 0 {
		respondWithError(w, http.StatusBadRequest, "server_interface_id is required", nil)
		return
	}

	routingManager := NewOverlayClientRoutingManager(g)
	clientType, err := routingManager.requestClientType(r, peerID)
	if err != nil {
		respondClientTypeError(w, peerID, err)
		return
	}
	if clientType != ClientTypeWireGuard {
		if err := g.setTunnelDeviceExit(r.Context(), clientType, peerID, req.ExitPeerID); err != nil {
			respondTunnelRuleError(w, clientType, peerID, err)
			return
		}
		g.respondJSON(w, map[string]interface{}{
			"success": true, "message": "Manual exit assigned", "peer_id": peerID, "exit_peer_id": req.ExitPeerID,
		})
		return
	}
	err = routingManager.SetManualExit(r.Context(), peerID, req.ExitPeerID, req.ServerInterfaceID)

	if err != nil {
		logger.Error("Failed to set manual exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Trigger routing update via agent
	g.triggerRoutingUpdate(r.Context(), peerID, req.ExitPeerID, req.ServerInterfaceID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"message":      "Manual exit assigned",
		"peer_id":      peerID,
		"exit_peer_id": req.ExitPeerID,
	})
}

// HandleGetPeerExit returns the current exit assignment for a peer
func (g *Gateway) HandleGetPeerExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	routingManager := NewOverlayClientRoutingManager(g)
	exit, err := routingManager.selectManualExit(r.Context(), peerID)

	if err != nil {
		g.respondJSON(w, map[string]interface{}{
			"success":  true,
			"assigned": false,
			"peer_id":  peerID,
		})
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"assigned": true,
		"peer_id":  peerID,
		"exit":     exit,
	})
}

// HandleGetPeerRouting returns the complete routing configuration for a peer
// Supports both WireGuard peers and OpenVPN clients
func (g *Gateway) HandleGetPeerRouting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	clientID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	db := g.dbManager.GetDB()
	routingManager := NewOverlayClientRoutingManager(g)

	clientType, err := routingManager.requestClientType(r, clientID)
	if err != nil && !errors.Is(err, errClientNotFound) {
		respondClientTypeError(w, clientID, err)
		return
	}
	if err != nil {
		g.respondJSON(w, map[string]interface{}{
			"success":    true,
			"configured": false,
			"peer_id":    clientID,
		})
		return
	}

	// The exits this device can use. Its interface id says nothing without the protocol.
	_, providerID, err := repository.DeviceSite(r.Context(), db, string(clientType), clientID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logger.Error("Shield of %s client %d not read: %v", clientType, clientID, err)
	}

	var routingPolicy, region string
	var intervalSeconds, currentIndex int
	var exitPeerID int
	var exitPeerName, exitProtocol string

	// Build query based on client type
	routingRepo := repository.NewOverlayClientRoutingSQL(db)
	var ruleRow *sql.Row
	switch clientType {
	case ClientTypeIPSec:
		ruleRow = routingRepo.GetPeerRoutingRuleByIPSecRow(r.Context(), clientID)
	case ClientTypeOpenVPN:
		ruleRow = routingRepo.GetPeerRoutingRuleByOpenVPNRow(r.Context(), clientID)
	default:
		ruleRow = routingRepo.GetPeerRoutingRuleByPeerRow(r.Context(), clientID)
	}

	// The exit may be a WireGuard or an OpenVPN exit (exit pools, cross
	// protocol); exit_protocol says which table exit_peer_id refers to.
	err = ruleRow.Scan(&routingPolicy, &region, &intervalSeconds, &currentIndex, &exitPeerID, &exitPeerName, &exitProtocol)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logger.Error("Failed to read the routing rule of %s client %d: %v", clientType, clientID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to read the routing rule", nil)
		return
	}
	if err != nil {
		g.respondJSON(w, map[string]interface{}{
			"success":    true,
			"configured": false,
			"peer_id":    clientID,

			"provider_interface_id": providerID,
		})
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":          true,
		"configured":       true,
		"peer_id":          clientID,
		"routing_policy":   routingPolicy,
		"exit_peer_id":     exitPeerID,
		"exit_peer_name":   exitPeerName,
		"exit_protocol":    exitProtocol,
		"region":           region,
		"interval_seconds": intervalSeconds,
		"current_index":    currentIndex,

		"provider_interface_id": providerID,
	})
}

// SetRoundRobinRequest represents a request to configure round robin
type SetRoundRobinRequest struct {
	ServerInterfaceID int    `json:"server_interface_id"`
	Region            string `json:"region"` // europe, americas, asia, oceania, africa, all
	IntervalSeconds   int    `json:"interval_seconds"`
}

// HandleSetRoundRobin configures round robin routing for a peer
func (g *Gateway) HandleSetRoundRobin(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	var req SetRoundRobinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.ServerInterfaceID == 0 {
		respondWithError(w, http.StatusBadRequest, "server_interface_id is required", nil)
		return
	}

	if req.Region == "" {
		req.Region = "europe"
	}

	if req.IntervalSeconds == 0 {
		req.IntervalSeconds = 300 // 5 minutes default
	}

	routingManager := NewOverlayClientRoutingManager(g)
	clientType, err := routingManager.requestClientType(r, peerID)
	if err != nil {
		respondClientTypeError(w, peerID, err)
		return
	}
	if clientType != ClientTypeWireGuard {
		if err := g.setTunnelDeviceRoundRobin(r.Context(), clientType, peerID, req.Region, req.IntervalSeconds); err != nil {
			respondTunnelRuleError(w, clientType, peerID, err)
			return
		}
	} else {
		err = routingManager.SetRoundRobinConfig(r.Context(), peerID, req.ServerInterfaceID, req.Region, req.IntervalSeconds)
	}

	if err != nil {
		logger.Error("Failed to set round robin config: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":          true,
		"message":          "Round robin configured",
		"peer_id":          peerID,
		"region":           req.Region,
		"interval_seconds": req.IntervalSeconds,
	})
}
