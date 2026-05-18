package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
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
	ClientProtocol      string `json:"client_protocol"`     // wireguard or openvpn (optional, auto-detected if not provided)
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

	// Auto-detect client protocol if not provided
	clientProtocol := req.ClientProtocol
	if clientProtocol == "" {
		// Try WireGuard first
		var wgExists bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM wireguard_peers WHERE id = $1)`, req.ClientPeerID).Scan(&wgExists)
		if err == nil && wgExists {
			clientProtocol = "wireguard"
		} else {
			// Check OpenVPN
			var ovpnExists bool
			err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM openvpn_clients WHERE id = $1)`, req.ClientPeerID).Scan(&ovpnExists)
			if err == nil && ovpnExists {
				clientProtocol = "openvpn"
			} else {
				// Check IPSec
				var ipsecExists bool
				err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM ipsec_connections WHERE id = $1)`, req.ClientPeerID).Scan(&ipsecExists)
				if err == nil && ipsecExists {
					clientProtocol = "ipsec"
				}
			}
		}
	}

	if clientProtocol == "" {
		respondWithError(w, http.StatusBadRequest, "Client not found in wireguard_peers, openvpn_clients, or ipsec_connections", nil)
		return
	}

	// For IPSec and OpenVPN: override provider_interface_id with the actual
	// overlay_provider_interface_id from the connection's interface.
	// The frontend may send a generic overlay_providers interface (e.g., the first
	// one it finds), but each protocol-specific interface has its own FK to the
	// correct provider (e.g., IPSec -> WireGuard provider 2939, not OpenVPN 24).
	if clientProtocol == "ipsec" {
		var actualProviderID int
		err := db.QueryRowContext(ctx, `
			SELECT ii.overlay_provider_interface_id
			FROM ipsec_connections ic
			JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
			WHERE ic.id = $1 AND ii.overlay_provider_interface_id IS NOT NULL
		`, req.ClientPeerID).Scan(&actualProviderID)
		if err == nil && actualProviderID > 0 {
			logger.Debug("SelectExit: Overriding provider_interface_id %d -> %d for IPSec connection %d",
				req.ProviderInterfaceID, actualProviderID, req.ClientPeerID)
			req.ProviderInterfaceID = actualProviderID
		}
	} else if clientProtocol == "openvpn" {
		var actualProviderID int
		err := db.QueryRowContext(ctx, `
			SELECT oi.overlay_provider_interface_id
			FROM openvpn_clients oc
			JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
			WHERE oc.id = $1 AND oi.overlay_provider_interface_id IS NOT NULL
		`, req.ClientPeerID).Scan(&actualProviderID)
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
		if clientProtocol == "wireguard" {
			// Get the WireGuard interface the peer belongs to
			_ = db.QueryRowContext(ctx, `
				SELECT interface_id FROM wireguard_peers WHERE id = $1
			`, req.ClientPeerID).Scan(&clientInterfaceID)
		} else if clientProtocol == "openvpn" {
			// Get the OpenVPN interface the client belongs to
			_ = db.QueryRowContext(ctx, `
				SELECT interface_id FROM openvpn_clients WHERE id = $1
			`, req.ClientPeerID).Scan(&clientInterfaceID)
		} else if clientProtocol == "ipsec" {
			// Get the IPSec interface the connection belongs to
			_ = db.QueryRowContext(ctx, `
				SELECT interface_id FROM ipsec_connections WHERE id = $1
			`, req.ClientPeerID).Scan(&clientInterfaceID)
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

	if clientProtocol == "ipsec" {
		// IPSec connection: get the overlay_provider_interface_id (WireGuard interface)
		// because peer_routing_rules.server_interface_id has FK to wireguard_interfaces
		err := db.QueryRowContext(ctx, `
			SELECT i.overlay_provider_interface_id
			FROM ipsec_connections c
			JOIN ipsec_interfaces i ON c.interface_id = i.id
			WHERE c.id = $1 AND i.overlay_provider_interface_id IS NOT NULL
		`, req.ClientPeerID).Scan(&serverInterfaceID)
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

		if exitProtocol == "openvpn" {
			_, err = db.ExecContext(ctx, `
				INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, openvpn_exit_id, routing_policy, client_protocol, exit_protocol, enabled)
				VALUES ($1, $2, $3, $4, 'ipsec', 'openvpn', true)
				ON CONFLICT (ipsec_connection_id) WHERE ipsec_connection_id IS NOT NULL AND enabled = true
				DO UPDATE SET openvpn_exit_id = $3, routing_provider_peer_id = NULL, routing_policy = $4, exit_protocol = 'openvpn', server_interface_id = $1, updated_at = NOW()
			`, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		} else {
			_, err = db.ExecContext(ctx, `
				INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled)
				VALUES ($1, $2, $3, $4, 'ipsec', 'wireguard', true)
				ON CONFLICT (ipsec_connection_id) WHERE ipsec_connection_id IS NOT NULL AND enabled = true
				DO UPDATE SET routing_provider_peer_id = $3, openvpn_exit_id = NULL, routing_policy = $4, exit_protocol = 'wireguard', server_interface_id = $1, updated_at = NOW()
			`, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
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
		connErr := db.QueryRowContext(ctx, `
			SELECT ic.virtual_ip, ic.virtual_ip_ipv6, ii.agent_id, ii.interface_name, ic.is_connected
			FROM ipsec_connections ic
			JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
			WHERE ic.id = $1
		`, req.ClientPeerID).Scan(&connVIP, &connVIPv6, &connAgentID, &connInterfaceName, &isConnected)
		if connErr == nil && isConnected && connVIP.Valid && connVIP.String != "" {
			vip := connVIP.String
			vip6 := ""
			if connVIPv6.Valid {
				vip6 = connVIPv6.String
			}
			logger.Info("IPSec connection %d is already connected (vip=%s), triggering routing setup now", req.ClientPeerID, vip)
			go g.processIPSecAutoRouting(r.Context(), connAgentID, req.ClientPeerID, vip, vip6, connInterfaceName)
		}

	} else if clientProtocol == "openvpn" {
		// OpenVPN client: ALWAYS get the overlay_provider_interface_id (WireGuard interface)
		// because peer_routing_rules.server_interface_id has FK to wireguard_interfaces
		// The frontend may send the OpenVPN interface ID, but we need the WireGuard provider ID
		err := db.QueryRowContext(ctx, `
			SELECT i.overlay_provider_interface_id
			FROM openvpn_clients c
			JOIN openvpn_interfaces i ON c.interface_id = i.id
			WHERE c.id = $1 AND i.overlay_provider_interface_id IS NOT NULL
		`, req.ClientPeerID).Scan(&serverInterfaceID)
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

		if exitProtocol == "openvpn" {
			// OpenVPN client → OpenVPN exit
			_, err = db.ExecContext(ctx, `
				INSERT INTO peer_routing_rules (server_interface_id, openvpn_client_id, openvpn_exit_id, routing_policy, client_protocol, exit_protocol, enabled)
				VALUES ($1, $2, $3, $4, 'openvpn', 'openvpn', true)
				ON CONFLICT (openvpn_client_id) WHERE openvpn_client_id IS NOT NULL AND enabled = true
				DO UPDATE SET openvpn_exit_id = $3, routing_provider_peer_id = NULL, routing_policy = $4, exit_protocol = 'openvpn', server_interface_id = $1, updated_at = NOW()
			`, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		} else {
			// OpenVPN client → WireGuard exit
			_, err = db.ExecContext(ctx, `
				INSERT INTO peer_routing_rules (server_interface_id, openvpn_client_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled)
				VALUES ($1, $2, $3, $4, 'openvpn', 'wireguard', true)
				ON CONFLICT (openvpn_client_id) WHERE openvpn_client_id IS NOT NULL AND enabled = true
				DO UPDATE SET routing_provider_peer_id = $3, openvpn_exit_id = NULL, routing_policy = $4, exit_protocol = 'wireguard', server_interface_id = $1, updated_at = NOW()
			`, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		}

		if err != nil {
			logger.Error("Failed to store routing rule for OpenVPN client (exit_protocol=%s, exit_id=%d): %v", exitProtocol, exit.ExitPeerID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to store routing rule", nil)
			return
		}

		logger.Info("Stored routing policy '%s' for OpenVPN client %d with %s exit %d", policy, req.ClientPeerID, exitProtocol, exit.ExitPeerID)

	} else {
		// WireGuard peer: original logic
		if serverInterfaceID == 0 {
			err := db.QueryRowContext(ctx, `
				SELECT interface_id FROM wireguard_peers WHERE id = $1
			`, req.ClientPeerID).Scan(&serverInterfaceID)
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

		if exitProtocol == "openvpn" {
			// Cross-protocol: WireGuard client using OpenVPN exit
			_, err = db.ExecContext(ctx, `
				INSERT INTO peer_routing_rules (server_interface_id, peer_id, openvpn_exit_id, routing_policy, client_protocol, exit_protocol, enabled)
				VALUES ($1, $2, $3, $4, 'wireguard', 'openvpn', true)
				ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
				DO UPDATE SET openvpn_exit_id = $3, routing_provider_peer_id = NULL, routing_policy = $4, exit_protocol = 'openvpn', updated_at = NOW()
			`, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		} else {
			// Same-protocol: WireGuard client using WireGuard exit
			_, err = db.ExecContext(ctx, `
				INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled)
				VALUES ($1, $2, $3, $4, 'wireguard', 'wireguard', true)
				ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
				DO UPDATE SET routing_provider_peer_id = $3, openvpn_exit_id = NULL, routing_policy = $4, exit_protocol = 'wireguard', updated_at = NOW()
			`, serverInterfaceID, req.ClientPeerID, exit.ExitPeerID, string(policy))
		}

		if err != nil {
			logger.Error("Failed to store routing rule: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to store routing rule", nil)
			return
		}

		logger.Info("Stored routing policy '%s' for WireGuard peer %d with %s exit %d", policy, req.ClientPeerID, exitProtocol, exit.ExitPeerID)

		// Trigger routing update via agent (only for WireGuard, OpenVPN uses different mechanism)
		if exitProtocol == "wireguard" {
			g.triggerRoutingUpdate(ctx, req.ClientPeerID, exit.ExitPeerID, serverInterfaceID)
		}
		// TODO: Add OpenVPN exit routing trigger for cross-protocol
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
		err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
			SELECT id FROM wireguard_interfaces
			WHERE interface_role = 'overlay_providers'
			ORDER BY id ASC
			LIMIT 1
		`).Scan(&defaultID)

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
		_ = g.dbManager.GetDB().QueryRowContext(r.Context(), `
			SELECT id FROM wireguard_interfaces
			WHERE interface_role = 'overlay_providers'
			ORDER BY id ASC
			LIMIT 1
		`).Scan(&defaultID)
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

	// Detect client type
	clientType, exists := routingManager.DetectClientType(r.Context(), clientID)
	if !exists {
		g.respondJSON(w, map[string]interface{}{
			"success":    true,
			"configured": false,
			"peer_id":    clientID,
		})
		return
	}

	var routingPolicy, region string
	var intervalSeconds, currentIndex int
	var exitPeerID int
	var exitPeerName string

	// Build query based on client type
	var query string
	if clientType == ClientTypeIPSec {
		query = `
			SELECT
				COALESCE(prr.routing_policy, 'lowest_latency'),
				COALESCE(prr.round_robin_region, ''),
				COALESCE(prr.round_robin_interval_seconds, 300),
				COALESCE(prr.round_robin_current_index, 0),
				COALESCE(prr.routing_provider_peer_id, 0),
				COALESCE(ep.peer_name, '')
			FROM peer_routing_rules prr
			LEFT JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
			WHERE prr.ipsec_connection_id = $1 AND prr.enabled = true
			LIMIT 1
		`
	} else if clientType == ClientTypeOpenVPN {
		query = `
			SELECT
				COALESCE(prr.routing_policy, 'lowest_latency'),
				COALESCE(prr.round_robin_region, ''),
				COALESCE(prr.round_robin_interval_seconds, 300),
				COALESCE(prr.round_robin_current_index, 0),
				COALESCE(prr.routing_provider_peer_id, 0),
				COALESCE(ep.peer_name, '')
			FROM peer_routing_rules prr
			LEFT JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
			WHERE prr.openvpn_client_id = $1 AND prr.enabled = true
			LIMIT 1
		`
	} else {
		query = `
			SELECT
				COALESCE(prr.routing_policy, 'lowest_latency'),
				COALESCE(prr.round_robin_region, ''),
				COALESCE(prr.round_robin_interval_seconds, 300),
				COALESCE(prr.round_robin_current_index, 0),
				COALESCE(prr.routing_provider_peer_id, 0),
				COALESCE(ep.peer_name, '')
			FROM peer_routing_rules prr
			LEFT JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
			WHERE prr.peer_id = $1 AND prr.enabled = true
			LIMIT 1
		`
	}

	err = db.QueryRowContext(r.Context(), query, clientID).Scan(&routingPolicy, &region, &intervalSeconds, &currentIndex, &exitPeerID, &exitPeerName)

	if err != nil {
		g.respondJSON(w, map[string]interface{}{
			"success":    true,
			"configured": false,
			"peer_id":    clientID,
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
		"region":           region,
		"interval_seconds": intervalSeconds,
		"current_index":    currentIndex,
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
	err = routingManager.SetRoundRobinConfig(r.Context(), peerID, req.ServerInterfaceID, req.Region, req.IntervalSeconds)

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
	_ = g.dbManager.GetDB().QueryRowContext(r.Context(),
		`SELECT interface_id FROM overlay_bypass_networks WHERE id = $1`, networkID).Scan(&interfaceID)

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

	db := g.dbManager.GetDB()

	var lastSeenIP, countryCode, city string
	var latitude, longitude, rttMs float64

	err = db.QueryRowContext(r.Context(), `
		SELECT
			COALESCE(last_seen_ip::text, ''),
			COALESCE(client_country_code, ''),
			COALESCE(client_city, ''),
			COALESCE(client_latitude, 0),
			COALESCE(client_longitude, 0),
			COALESCE(client_rtt_ms, 0)
		FROM wireguard_peers
		WHERE id = $1
	`, peerID).Scan(&lastSeenIP, &countryCode, &city, &latitude, &longitude, &rttMs)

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

// triggerRoutingUpdate sends a WebSocket command to the agent to update routing
func (g *Gateway) triggerRoutingUpdate(ctx context.Context, clientPeerID, exitPeerID, serverInterfaceID int) {
	// Get agent ID for this interface
	var agentID string
	err := g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT agent_id FROM wireguard_interfaces WHERE id = $1
	`, serverInterfaceID).Scan(&agentID)

	if err != nil {
		logger.Error("Failed to get agent ID for routing update: %v", err)
		return
	}

	// Get interface, peer details for the routing command.
	// We need BOTH the single wg_interface_ip (for the IPv4-only routing
	// setup command) AND the full allowed_ips string (so bypass network
	// commands carry the client's v6 address too — otherwise the agent
	// can't install IPv6 bypass rules because v4/v6 family mismatch
	// silently drops them).
	var interfaceName string
	var exitNamespace string
	var wgInterfaceIP, allowedIPs sql.NullString

	var interfaceDNS sql.NullString
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT
			i.interface_name,
			COALESCE(ep.network_namespace, CONCAT('ns-', ep.peer_name)),
			cp.wg_interface_ip,
			cp.allowed_ips,
			i.dns
		FROM wireguard_interfaces i
		JOIN wireguard_peers cp ON cp.interface_id = i.id
		JOIN wireguard_peers ep ON ep.id = $1
		WHERE cp.id = $2
	`, exitPeerID, clientPeerID).Scan(&interfaceName, &exitNamespace, &wgInterfaceIP, &allowedIPs, &interfaceDNS)

	if err != nil {
		// CRITICAL — cross-protocol case (exit is OpenVPN/IPSec, not WireGuard):
		// the JOIN on `wireguard_peers ep ON ep.id = exitPeerID` matches no row
		// when exitPeerID is actually an openvpn_overlay_exits.id or similar.
		// The triggerRoutingUpdate path was WG-exit-only. Loud error so the
		// silent-fail that left cross-protocol peers without ip rules stops
		// being invisible. TODO: implement cross-protocol routing setup
		// (separate command path; agent already has the namespace-resolution
		// logic for OpenVPN exits via openvpn_overlay_exits table).
		if err == sql.ErrNoRows {
			logger.Error("[triggerRoutingUpdate] Cross-protocol routing not wired: client_peer=%d, exit_peer=%d not found in wireguard_peers (exit likely OpenVPN/IPSec). No setup_overlay_client_routing command sent. Workaround: assign a WireGuard exit instead.", clientPeerID, exitPeerID)
		} else {
			logger.Error("Failed to get routing details: %v", err)
		}
		return
	}

	// v0.8.2.1: pushed-DNS list for the per-client /32 pin. Without this,
	// shielded clients with empty Bypass would route DNS-to-internal-IP
	// through the exit veth (where the gateway DNS is unreachable) and
	// see "DNS server unreachable / internet dead". The interface's `dns`
	// column is the source of truth for what we tell the client to use.
	pushedDNS := splitCommaSpace(interfaceDNS.String)

	// For the single-IPv4 routing-setup command prefer wg_interface_ip,
	// fall back to allowed_ips (matches the previous COALESCE behavior).
	peerAllowedIP := wgInterfaceIP.String
	if peerAllowedIP == "" {
		peerAllowedIP = allowedIPs.String
	}

	// Extract client IPv4 for the setup command (strip /32 suffix, take
	// only the v4 segment if the string has both families).
	clientIP := peerAllowedIP
	if commaIdx := strings.Index(clientIP, ","); commaIdx != -1 {
		clientIP = clientIP[:commaIdx]
	}
	if idx := strings.Index(clientIP, "/"); idx != -1 {
		clientIP = clientIP[:idx]
	}

	// For the bypass-networks command we want the full allowed_ips string
	// so the agent sees both v4 and v6 client addresses and can install
	// bypass rules in both families. Fall back to whatever we resolved
	// above when allowed_ips is NULL.
	bypassPeerAllowedIP := allowedIPs.String
	if bypassPeerAllowedIP == "" {
		bypassPeerAllowedIP = peerAllowedIP
	}

	// Send WebSocket command to agent for routing setup
	cmd := map[string]interface{}{
		"command": "setup_overlay_client_routing",
		"args": map[string]interface{}{
			"client_peer_id":      clientPeerID,
			"exit_peer_id":        exitPeerID,
			"client_interface":    interfaceName,
			"client_allowed_ip":   clientIP, // Add client IP to avoid lookup confusion
			"exit_namespace":      exitNamespace,
			"server_interface_id": serverInterfaceID,
			"pushed_dns":          pushedDNS,
		},
	}

	g.sendOverlayRoutingCommand(agentID, cmd)

	// Get all bypass networks for this peer (from peer_bypass_networks table + interface level)
	routingManager := NewOverlayClientRoutingManager(g)
	cleanNetworks, err := routingManager.GetAllBypassNetworksForPeer(ctx, clientPeerID)
	if err == nil && len(cleanNetworks) > 0 {
		bypassCmd := map[string]interface{}{
			"command": "update_peer_bypass_networks",
			"args": map[string]interface{}{
				"peer_id":         clientPeerID,
				"interface_name":  interfaceName,
				"peer_allowed_ip": bypassPeerAllowedIP,
				"networks":        cleanNetworks,
			},
		}

		g.sendOverlayRoutingCommand(agentID, bypassCmd)
		logger.Info("Sent bypass networks for peer %d: %d networks", clientPeerID, len(cleanNetworks))
	}
}

// triggerBypassNetworkUpdate sends a WebSocket command to update bypass networks
func (g *Gateway) triggerBypassNetworkUpdate(ctx context.Context, interfaceID int) {
	// Get agent ID and bypass networks
	var agentID, interfaceName string
	err := g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1
	`, interfaceID).Scan(&agentID, &interfaceName)

	if err != nil {
		logger.Error("Failed to get agent ID for bypass update: %v", err)
		return
	}

	routingManager := NewOverlayClientRoutingManager(g)
	networks, err := routingManager.GetBypassNetworks(ctx, interfaceID)
	if err != nil {
		logger.Error("Failed to get bypass networks: %v", err)
		return
	}

	// Convert to simple string list
	var networkCIDRs []string
	for _, n := range networks {
		if n.Enabled {
			networkCIDRs = append(networkCIDRs, n.Network)
		}
	}

	// Send WebSocket command to agent
	cmd := map[string]interface{}{
		"command": "update_bypass_networks",
		"args": map[string]interface{}{
			"interface_id":   interfaceID,
			"interface_name": interfaceName,
			"networks":       networkCIDRs,
		},
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
}

// splitCommaSpace splits a freeform list separator-tolerant: comma, whitespace,
// or any mix. Used to normalise the WireGuard `dns` text column (which can be
// "1.1.1.1, 8.8.8.8" or "1.1.1.1 8.8.8.8") into a clean []string for the
// pushed-DNS pin arg. Empty input returns nil.
func splitCommaSpace(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// sendOverlayRoutingCommand sends a routing command to an agent via WebSocket
func (g *Gateway) sendOverlayRoutingCommand(agentID string, cmd map[string]interface{}) {
	cmdName, _ := cmd["command"].(string)
	logger.Info("Sending overlay routing command to agent %s: %s", agentID, cmdName)

	if err := g.SendCommandToAgent(agentID, cmd); err != nil {
		logger.Error("Failed to send overlay routing command to agent %s: %v", agentID, err)
	} else {
		logger.Debug("Overlay routing command sent successfully: %s", cmdName)
	}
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

// triggerPeerBypassNetworkUpdate sends a WebSocket command to update peer bypass networks
// Supports both WireGuard peers and OpenVPN clients
func (g *Gateway) triggerPeerBypassNetworkUpdate(ctx context.Context, clientID int) {
	db := g.dbManager.GetDB()
	routingManager := NewOverlayClientRoutingManager(g)

	// Detect client type
	clientType, exists := routingManager.DetectClientType(ctx, clientID)
	if !exists {
		logger.Error("Failed to detect client type for bypass update: client %d not found", clientID)
		return
	}

	var agentID, interfaceName, clientAllowedIPs string

	if clientType == ClientTypeIPSec {
		// Get IPSec connection details - use virtual_ip as clientAllowedIPs,
		// and virtual_ip_ipv6 so IPv6 bypass rules get the correct source.
		var clientIPv6Raw sql.NullString
		err := db.QueryRowContext(ctx, `
			SELECT ii.agent_id, ii.interface_name, COALESCE(ic.virtual_ip, ''), ic.virtual_ip_ipv6
			FROM ipsec_connections ic
			JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
			WHERE ic.id = $1
		`, clientID).Scan(&agentID, &interfaceName, &clientAllowedIPs, &clientIPv6Raw)

		if err != nil {
			logger.Error("Failed to get IPSec connection details for bypass update: %v", err)
			return
		}

		// For IPSec, use the dedicated IPSec bypass sync instead
		if clientAllowedIPs != "" {
			clientV6 := ""
			if clientIPv6Raw.Valid {
				clientV6 = clientIPv6Raw.String
				if idx := strings.Index(clientV6, "/"); idx != -1 {
					clientV6 = clientV6[:idx]
				}
			}
			g.sendIPSecBypassNetworksToAgent(ctx, clientID, clientAllowedIPs, clientV6, agentID)
		}
		return
	} else if clientType == ClientTypeOpenVPN {
		// Get OpenVPN client details
		err := db.QueryRowContext(ctx, `
			SELECT i.agent_id, i.interface_name, COALESCE(host(c.virtual_address)::text, '')
			FROM openvpn_clients c
			JOIN openvpn_interfaces i ON c.interface_id = i.id
			WHERE c.id = $1
		`, clientID).Scan(&agentID, &interfaceName, &clientAllowedIPs)

		if err != nil {
			logger.Error("Failed to get OpenVPN client details for bypass update: %v", err)
			return
		}
	} else {
		// Get WireGuard peer details
		err := db.QueryRowContext(ctx, `
			SELECT i.agent_id, i.interface_name, p.allowed_ips
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE p.id = $1
		`, clientID).Scan(&agentID, &interfaceName, &clientAllowedIPs)

		if err != nil {
			logger.Error("Failed to get WireGuard peer details for bypass update: %v", err)
			return
		}
	}

	networks, err := routingManager.GetPeerBypassNetworks(ctx, clientID)
	if err != nil {
		logger.Error("Failed to get peer bypass networks: %v", err)
		return
	}

	// Convert to simple string list
	var networkCIDRs []string
	for _, n := range networks {
		if n.Enabled {
			networkCIDRs = append(networkCIDRs, n.Network)
		}
	}

	// Send WebSocket command to agent
	cmd := map[string]interface{}{
		"command": "update_peer_bypass_networks",
		"args": map[string]interface{}{
			"peer_id":         clientID,
			"client_type":     string(clientType),
			"interface_name":  interfaceName,
			"peer_allowed_ip": clientAllowedIPs,
			"networks":        networkCIDRs,
		},
	}

	g.sendOverlayRoutingCommand(agentID, cmd)
}

// triggerExcludedNetworkCCDUpdate fetches excluded networks for an OpenVPN client
// and sends a full CCD update command to the agent so the CCD file includes
// push "route X.X.X.X MASK net_gateway" directives
func (g *Gateway) triggerExcludedNetworkCCDUpdate(ctx context.Context, clientID int) {
	db := g.dbManager.GetDB()

	// Get OpenVPN client details
	var clientName, interfaceName, agentID, interfaceRole string
	var assignedIP sql.NullString
	var persistentTunnel bool
	var interfaceID int

	err := db.QueryRowContext(ctx, `
		SELECT c.client_name, i.interface_name, i.agent_id, c.assigned_ip,
		       c.persistent_tunnel, c.interface_id, i.interface_role
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1
	`, clientID).Scan(&clientName, &interfaceName, &agentID, &assignedIP, &persistentTunnel, &interfaceID, &interfaceRole)

	if err != nil {
		logger.Error("Failed to get OpenVPN client details for excluded network CCD update: %v", err)
		return
	}

	// Get push_routes and iroutes from client
	var pushRoutesRaw, iroutesRaw sql.NullString
	pushRoutesErr := db.QueryRowContext(ctx, `
		SELECT
			array_to_string(push_routes, ','),
			array_to_string(iroute, ',')
		FROM openvpn_clients WHERE id = $1
	`, clientID).Scan(&pushRoutesRaw, &iroutesRaw)
	if pushRoutesErr != nil {
		logger.Error("Failed to get push_routes for client %d: %v", clientID, pushRoutesErr)
	}

	// Get interface DNS servers and resolve with agent's CoreDNS IP
	var pushDNSRaw sql.NullString
	var ifacePushDNS []string
	_ = db.QueryRowContext(ctx, `
		SELECT array_to_string(push_dns, ',')
		FROM openvpn_interfaces WHERE id = $1
	`, interfaceID).Scan(&pushDNSRaw)
	if pushDNSRaw.Valid && pushDNSRaw.String != "" {
		for _, dns := range strings.Split(pushDNSRaw.String, ",") {
			dns = strings.TrimSpace(dns)
			if dns != "" {
				ifacePushDNS = append(ifacePushDNS, dns)
			}
		}
	}
	// Prepend agent's own CoreDNS IP for internal domain resolution
	resolvedDNS := g.resolveOpenVPNPushDNS(ctx, ifacePushDNS, agentID)
	pushDNSRaw = sql.NullString{String: strings.Join(resolvedDNS, ","), Valid: len(resolvedDNS) > 0}

	// Get excluded networks
	routingManager := NewOverlayClientRoutingManager(g)
	excludedNetworks, err := routingManager.GetPeerBypassNetworks(ctx, clientID, "excluded")
	if err != nil {
		logger.Error("Failed to get excluded networks for CCD update: %v", err)
		return
	}

	var excludedCIDRs []string
	for _, n := range excludedNetworks {
		if n.Enabled {
			excludedCIDRs = append(excludedCIDRs, n.Network)
		}
	}

	// Build CCD command data
	ccdData := map[string]interface{}{
		"command":           "openvpn_update_client_ccd",
		"interface_name":    interfaceName,
		"client_name":       clientName,
		"persistent_tunnel": persistentTunnel,
	}

	if assignedIP.Valid && assignedIP.String != "" {
		ccdData["assigned_ip"] = assignedIP.String
		for k, v := range g.buildOpenVPNCCDIPv6Fields(ctx, interfaceID, assignedIP.String) {
			ccdData[k] = v
		}
	}
	if pushRoutesRaw.Valid && pushRoutesRaw.String != "" {
		ccdData["push_routes"] = pushRoutesRaw.String
	}

	// For overlay_clients: if the client has no push_routes, use the interface's
	// push_routes (server_networks). These are the networks that should be routed
	// through the tunnel via the overlay exit.
	if interfaceRole == "overlay_clients" {
		if _, hasPR := ccdData["push_routes"]; !hasPR {
			var ifacePushRoutes sql.NullString
			_ = db.QueryRowContext(ctx, `
				SELECT array_to_string(push_routes, ',')
				FROM openvpn_interfaces WHERE id = $1
			`, interfaceID).Scan(&ifacePushRoutes)
			if ifacePushRoutes.Valid && ifacePushRoutes.String != "" {
				ccdData["push_routes"] = ifacePushRoutes.String
				logger.Debug("Using interface push_routes for overlay_client CCD: %s", ifacePushRoutes.String)
			} else {
				// No explicit routes — use 0.0.0.0/0 (full tunnel via overlay)
				ccdData["push_routes"] = "0.0.0.0/1,128.0.0.0/1"
				logger.Debug("Using full-tunnel routes for overlay_client CCD (no interface push_routes)")
			}
		}
	}

	if iroutesRaw.Valid && iroutesRaw.String != "" {
		ccdData["iroutes"] = iroutesRaw.String
	}
	// Read redirect-gateway from server config (push-reset in CCD clears it)
	if rgw := readRedirectGatewayFromConfig(interfaceName); rgw != "" {
		ccdData["redirect_gateway"] = rgw
	}
	// For overlay_clients: always push redirect-gateway
	if interfaceRole == "overlay_clients" {
		if _, hasRGW := ccdData["redirect_gateway"]; !hasRGW {
			ccdData["redirect_gateway"] = "redirect-gateway def1 bypass-dhcp"
		}
	}
	if pushDNSRaw.Valid && pushDNSRaw.String != "" {
		ccdData["push_dns"] = pushDNSRaw.String
	}
	if len(excludedCIDRs) > 0 {
		ccdData["excluded_networks"] = strings.Join(excludedCIDRs, ",")
	}
	// Pass interface_role for MTU optimization (overlay_clients need reduced MTU)
	ccdData["interface_role"] = interfaceRole

	if err := g.SendCommandToAgent(agentID, ccdData); err != nil {
		logger.Error("Failed to send excluded network CCD update to agent: %v", err)
	} else {
		logger.Info("Excluded network CCD update sent for client %s: %d networks", clientName, len(excludedCIDRs))
	}
}
