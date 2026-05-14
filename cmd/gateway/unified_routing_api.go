package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// UNIFIED ROUTING API HANDLERS
// ============================================================================
//
// These endpoints provide cross-protocol routing capabilities for overlay
// clients. They enable:
//   - Unified exit selection across WireGuard and OpenVPN
//   - Protocol preference configuration
//   - Real-time exit availability and health status
//   - Routing policy management

// UnifiedRoutingRequest represents a request for exit selection
type UnifiedRoutingRequest struct {
	ClientPeerID      int                  `json:"client_peer_id"`
	Policy            UnifiedRoutingPolicy `json:"policy"`
	ProtocolPref      ProtocolPreference   `json:"protocol_preference,omitempty"`
	Region            string               `json:"region,omitempty"`
	CountryCode       string               `json:"country_code,omitempty"`
	IntervalSeconds   int                  `json:"interval_seconds,omitempty"`
	ClientInterfaceID int                  `json:"client_interface_id,omitempty"` // Interface ID for exit pool lookup
	ClientVPNType     string               `json:"client_vpn_type,omitempty"`     // wireguard or openvpn
}

// RegisterUnifiedRoutingRoutes registers all unified routing API routes
func (g *Gateway) RegisterUnifiedRoutingRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	authChain := createAuthChain(authMiddleware)

	// Select exit for a client peer
	router.HandleFunc("/api/v1/unified-routing/select",
		authChain(g.HandleUnifiedRoutingSelect)).Methods(http.MethodPost, http.MethodOptions)

	// Get all available exits for an agent (auto-selection: filters out
	// disconnected, unhealthy, and dns-only).
	router.HandleFunc("/api/v1/unified-routing/agents/{agent_id}/exits",
		authChain(g.HandleGetUnifiedExits)).Methods(http.MethodGet, http.MethodOptions)

	// Get every configured exit for UI rendering (includes disconnected,
	// degraded, and dns-only peers so the UI can display them with a
	// status indicator).
	router.HandleFunc("/api/v1/unified-routing/agents/{agent_id}/exits-ui",
		authChain(g.HandleGetUnifiedExitsForUI)).Methods(http.MethodGet, http.MethodOptions)

	// Get exits by protocol
	router.HandleFunc("/api/v1/unified-routing/agents/{agent_id}/exits/{protocol}",
		authChain(g.HandleGetExitsByProtocol)).Methods(http.MethodGet, http.MethodOptions)

	// Get exit summary (counts by protocol and country)
	router.HandleFunc("/api/v1/unified-routing/agents/{agent_id}/summary",
		authChain(g.HandleGetExitSummary)).Methods(http.MethodGet, http.MethodOptions)

	// Set routing policy for a peer
	router.HandleFunc("/api/v1/unified-routing/peers/{peer_id}/policy",
		authChain(g.HandleSetUnifiedRoutingPolicy)).Methods(http.MethodPut, http.MethodOptions)

	// Get current routing assignment for a peer
	router.HandleFunc("/api/v1/unified-routing/peers/{peer_id}/assignment",
		authChain(g.HandleGetUnifiedRoutingAssignment)).Methods(http.MethodGet, http.MethodOptions)

	// Apply routing (send to agent)
	router.HandleFunc("/api/v1/unified-routing/peers/{peer_id}/apply",
		authChain(g.HandleApplyUnifiedRouting)).Methods(http.MethodPost, http.MethodOptions)

	// Cross-protocol client endpoints (Phase 7.2 - supports both WireGuard and OpenVPN clients)
	router.HandleFunc("/api/v1/unified-routing/clients/{protocol}/{id}/select",
		authChain(g.HandleCrossProtocolSelectExit)).Methods(http.MethodPost, http.MethodOptions)
	router.HandleFunc("/api/v1/unified-routing/clients/{protocol}/{id}/policy",
		authChain(g.HandleCrossProtocolUpdatePolicy)).Methods(http.MethodPut, http.MethodOptions)
	router.HandleFunc("/api/v1/unified-routing/clients/{protocol}/{id}/assignment",
		authChain(g.HandleCrossProtocolGetAssignment)).Methods(http.MethodGet, http.MethodOptions)
	router.HandleFunc("/api/v1/unified-routing/clients/{protocol}/{id}/apply",
		authChain(g.HandleCrossProtocolApplyRouting)).Methods(http.MethodPost, http.MethodOptions)

	// Statistics and health check
	router.HandleFunc("/api/v1/unified-routing/stats",
		authChain(g.HandleCrossProtocolStats)).Methods(http.MethodGet, http.MethodOptions)
	router.HandleFunc("/api/v1/unified-routing/stats/{agent_id}",
		authChain(g.HandleCrossProtocolAgentStats)).Methods(http.MethodGet, http.MethodOptions)
	router.HandleFunc("/api/v1/unified-routing/health-check",
		authChain(g.HandleCrossProtocolHealthCheck)).Methods(http.MethodPost, http.MethodOptions)

	logger.Info("Unified Routing API endpoints registered (cross-protocol routing)")
}

// HandleUnifiedRoutingSelect handles exit selection request
func (g *Gateway) HandleUnifiedRoutingSelect(w http.ResponseWriter, r *http.Request) {
	var req UnifiedRoutingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.ClientPeerID == 0 {
		respondWithError(w, http.StatusBadRequest, "client_peer_id is required", nil)
		return
	}

	if req.Policy == "" {
		req.Policy = UnifiedPolicyLowestLatency
	}
	if req.ProtocolPref == "" {
		req.ProtocolPref = PreferAny
	}

	// Get agent ID for this peer
	agentID, err := g.getAgentIDForPeer(r.Context(), req.ClientPeerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get agent for peer", err)
		return
	}

	// Create routing engine
	engine := NewUnifiedRoutingEngine(g.dbManager.GetDB)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Try to get client interface info if not provided
	clientInterfaceID := req.ClientInterfaceID
	clientVPNType := req.ClientVPNType

	if clientInterfaceID == 0 {
		// Try to get the interface ID from the peer
		db := g.dbManager.GetDB()
		var interfaceID int

		err := db.QueryRowContext(ctx, `SELECT interface_id FROM wireguard_peers WHERE id = $1`, req.ClientPeerID).Scan(&interfaceID)
		if err == nil {
			clientInterfaceID = interfaceID
			clientVPNType = "wireguard"
		} else {
			// Try OpenVPN
			err = db.QueryRowContext(ctx, `SELECT interface_id FROM openvpn_clients WHERE id = $1`, req.ClientPeerID).Scan(&interfaceID)
			if err == nil {
				clientInterfaceID = interfaceID
				clientVPNType = "openvpn"
			}
		}
	}

	// Select exit with pool support
	exit, err := engine.SelectExitWithPool(ctx, req.ClientPeerID, agentID, req.Policy, req.ProtocolPref, clientInterfaceID, clientVPNType)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"exit":      exit,
		"policy":    req.Policy,
		"timestamp": time.Now(),
	})
}

// HandleGetUnifiedExits returns all available exits for an agent
func (g *Gateway) HandleGetUnifiedExits(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	engine := NewUnifiedRoutingEngine(g.dbManager.GetDB)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	exits, err := engine.GetAllAvailableExits(ctx, agentID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"exits":   exits,
		"count":   len(exits),
	})
}

// HandleGetUnifiedExitsForUI returns every configured exit for an agent
// including currently-disconnected, degraded, and dns-only entries. The
// Frontend domain-routing dropdown consumes this endpoint so the UI can
// resolve the name and render a live connected/disconnected indicator
// for any exit an existing routing group might reference.
func (g *Gateway) HandleGetUnifiedExitsForUI(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	engine := NewUnifiedRoutingEngine(g.dbManager.GetDB)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	exits, err := engine.GetAllExitsForUI(ctx, agentID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"exits":   exits,
		"count":   len(exits),
	})
}

// HandleGetExitsByProtocol returns exits filtered by protocol
func (g *Gateway) HandleGetExitsByProtocol(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	protocol := vars["protocol"]

	if agentID == "" || protocol == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and protocol are required", nil)
		return
	}

	var exitProtocol ExitProtocol
	switch protocol {
	case "wireguard":
		exitProtocol = ExitProtocolWireGuard
	case "openvpn":
		exitProtocol = ExitProtocolOpenVPN
	default:
		respondWithError(w, http.StatusBadRequest, "protocol must be 'wireguard' or 'openvpn'", nil)
		return
	}

	engine := NewUnifiedRoutingEngine(g.dbManager.GetDB)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	exits, err := engine.GetExitsByProtocol(ctx, agentID, exitProtocol)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"protocol": protocol,
		"exits":    exits,
		"count":    len(exits),
	})
}

// HandleGetExitSummary returns exit summary by protocol and country
func (g *Gateway) HandleGetExitSummary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	engine := NewUnifiedRoutingEngine(g.dbManager.GetDB)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	summary, err := engine.GetExitSummary(ctx, agentID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"summary": summary,
	})
}

// HandleSetUnifiedRoutingPolicy sets the routing policy for a peer
func (g *Gateway) HandleSetUnifiedRoutingPolicy(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer_id", nil)
		return
	}

	var req struct {
		Policy          string `json:"policy"`
		ProtocolPref    string `json:"protocol_preference,omitempty"`
		ExitID          int    `json:"exit_id,omitempty"`
		ExitProtocol    string `json:"exit_protocol,omitempty"`
		Region          string `json:"region,omitempty"`
		IntervalSeconds int    `json:"interval_seconds,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Get server interface ID for this peer
	var serverInterfaceID int
	err = db.QueryRowContext(ctx, `
		SELECT interface_id FROM wireguard_peers WHERE id = $1
	`, peerID).Scan(&serverInterfaceID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}

	// Update or insert routing rule
	switch req.Policy {
	case "manual":
		if req.ExitID == 0 {
			respondWithError(w, http.StatusBadRequest, "exit_id is required for manual policy", nil)
			return
		}

		// Determine which column to use based on protocol
		if req.ExitProtocol == "openvpn" {
			_, err = db.ExecContext(ctx, `
				INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, openvpn_exit_id, enabled)
				VALUES ($1, $2, 'manual', $3, true)
				ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
				DO UPDATE SET routing_policy = 'manual', openvpn_exit_id = $3, routing_provider_peer_id = NULL, updated_at = NOW()
			`, serverInterfaceID, peerID, req.ExitID)
		} else {
			_, err = db.ExecContext(ctx, `
				INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, routing_provider_peer_id, enabled)
				VALUES ($1, $2, 'manual', $3, true)
				ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
				DO UPDATE SET routing_policy = 'manual', routing_provider_peer_id = $3, openvpn_exit_id = NULL, updated_at = NOW()
			`, serverInterfaceID, peerID, req.ExitID)
		}

	case "geo_nearest", "lowest_latency":
		_, err = db.ExecContext(ctx, `
			INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, enabled)
			VALUES ($1, $2, $3, true)
			ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
			DO UPDATE SET routing_policy = $3, updated_at = NOW()
		`, serverInterfaceID, peerID, req.Policy)

	case "round_robin":
		region := req.Region
		if region == "" {
			region = "europe"
		}
		interval := req.IntervalSeconds
		if interval == 0 {
			interval = 300 // 5 minutes default
		}

		_, err = db.ExecContext(ctx, `
			INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, round_robin_region, round_robin_interval_seconds, enabled)
			VALUES ($1, $2, 'round_robin', $3, $4, true)
			ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
			DO UPDATE SET routing_policy = 'round_robin', round_robin_region = $3, round_robin_interval_seconds = $4, round_robin_current_index = 0, updated_at = NOW()
		`, serverInterfaceID, peerID, region, interval)

	default:
		respondWithError(w, http.StatusBadRequest, "Invalid policy. Must be: manual, geo, lowest_latency, round_robin", nil)
		return
	}

	if err != nil {
		logger.Error("Failed to set routing policy for peer %d: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to set routing policy", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"peer_id": peerID,
		"policy":  req.Policy,
		"message": "Routing policy updated",
	})
}

// HandleGetUnifiedRoutingAssignment returns current routing assignment for a peer
func (g *Gateway) HandleGetUnifiedRoutingAssignment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer_id", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	var policy, region string
	var wgExitID, ovpnExitID, intervalSeconds int

	err = db.QueryRowContext(ctx, `
		SELECT
			routing_policy,
			COALESCE(routing_provider_peer_id, 0),
			COALESCE(openvpn_exit_id, 0),
			COALESCE(round_robin_region, ''),
			COALESCE(round_robin_interval_seconds, 0)
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, peerID).Scan(&policy, &wgExitID, &ovpnExitID, &region, &intervalSeconds)

	if err != nil {
		// No routing rule - return default
		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"success":  true,
			"peer_id":  peerID,
			"policy":   "lowest_latency",
			"has_rule": false,
			"message":  "No routing rule configured, using default lowest_latency policy",
		})
		return
	}

	response := map[string]interface{}{
		"success":  true,
		"peer_id":  peerID,
		"policy":   policy,
		"has_rule": true,
	}

	if policy == "manual" {
		if wgExitID > 0 {
			response["exit_id"] = wgExitID
			response["exit_protocol"] = "wireguard"
		} else if ovpnExitID > 0 {
			response["exit_id"] = ovpnExitID
			response["exit_protocol"] = "openvpn"
		}
	} else if policy == "round_robin" {
		response["region"] = region
		response["interval_seconds"] = intervalSeconds
	}

	respondWithJSON(w, http.StatusOK, response)
}

// HandleApplyUnifiedRouting applies the selected routing to the agent
func (g *Gateway) HandleApplyUnifiedRouting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer_id", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Get agent ID for this peer
	agentID, err := g.getAgentIDForPeer(r.Context(), peerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get agent for peer", err)
		return
	}

	// Get routing rule for peer
	db := g.dbManager.GetDB()
	var policy string
	var wgExitID, ovpnExitID int

	err = db.QueryRowContext(ctx, `
		SELECT
			routing_policy,
			COALESCE(routing_provider_peer_id, 0),
			COALESCE(openvpn_exit_id, 0)
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, peerID).Scan(&policy, &wgExitID, &ovpnExitID)

	if err != nil {
		// No manual rule - select dynamically
		policy = "lowest_latency"
	}

	engine := NewUnifiedRoutingEngine(g.dbManager.GetDB)

	var exit *UnifiedExitSelection

	if policy == "manual" && (wgExitID > 0 || ovpnExitID > 0) {
		// Use manually assigned exit
		if wgExitID > 0 {
			exit, err = engine.getWireGuardExitDetails(ctx, wgExitID, "manual assignment")
		} else {
			exit, err = engine.getOpenVPNExitDetails(ctx, ovpnExitID, "manual assignment")
		}
	} else {
		// Select best exit based on policy
		exit, err = engine.SelectExit(ctx, peerID, agentID, UnifiedRoutingPolicy(policy), PreferAny)
	}

	if err != nil || exit == nil {
		respondWithError(w, http.StatusNotFound, "No available exit found", nil)
		return
	}

	// Send routing command to agent
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Build routing command based on protocol
	routingCmd := map[string]interface{}{
		"peer_id":       peerID,
		"exit_id":       exit.ExitID,
		"exit_name":     exit.ExitName,
		"exit_protocol": string(exit.Protocol),
		"namespace":     exit.Namespace,
		"veth_host":     exit.VethHost,
		"veth_ns":       exit.VethNs,
		"veth_subnet":   exit.VethSubnet,
		"policy":        policy,
	}

	// Send apply_unified_routing command
	msg := GatewayMessage{
		Type: "apply_unified_routing",
		Data: routingCmd,
	}

	if err := agent.SendMessage(msg); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to send routing command to agent", err)
		return
	}

	logger.Info("Applied unified routing for peer %d: exit=%s protocol=%s", peerID, exit.ExitName, exit.Protocol)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"peer_id":   peerID,
		"exit":      exit,
		"policy":    policy,
		"applied":   true,
		"timestamp": time.Now(),
	})
}

// getAgentIDForPeer returns the agent ID for a given peer
func (g *Gateway) getAgentIDForPeer(ctx context.Context, peerID int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	var agentID string
	err := db.QueryRowContext(ctx, `
		SELECT i.agent_id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID).Scan(&agentID)

	if err != nil {
		return "", err
	}

	return agentID, nil
}

// ============================================================================
// CROSS-PROTOCOL CLIENT HANDLERS (Phase 7.2)
// ============================================================================

// CrossProtocolSelectRequest is the request for cross-protocol exit selection
type CrossProtocolSelectRequest struct {
	Policy             string `json:"policy,omitempty"`              // manual, geo, lowest_latency, round_robin
	ProtocolPreference string `json:"protocol_preference,omitempty"` // wireguard, openvpn, any
	ExitID             *int   `json:"exit_id,omitempty"`             // For manual selection
	ExitProtocol       string `json:"exit_protocol,omitempty"`       // wireguard or openvpn (for manual)
}

// CrossProtocolPolicyRequest is the request for policy updates
type CrossProtocolPolicyRequest struct {
	Policy             string `json:"policy"`                        // manual, geo, lowest_latency, round_robin
	ProtocolPreference string `json:"protocol_preference,omitempty"` // wireguard, openvpn, any
	Region             string `json:"region,omitempty"`              // For round_robin/geo policies
	IntervalSeconds    int    `json:"interval_seconds,omitempty"`    // For round_robin policy
}

// HandleCrossProtocolSelectExit selects an optimal exit for a client
// POST /api/v1/unified-routing/clients/{protocol}/{id}/select
func (g *Gateway) HandleCrossProtocolSelectExit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	protocol := vars["protocol"]
	idStr := vars["id"]

	// Validate protocol
	if !IsValidClientProtocol(protocol) {
		respondWithError(w, http.StatusBadRequest, "Invalid client protocol. Must be 'wireguard' or 'openvpn'", nil)
		return
	}

	// Parse client ID
	clientID, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", err)
		return
	}

	// Parse request body
	var req CrossProtocolSelectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Allow empty body for automatic selection
		req = CrossProtocolSelectRequest{}
	}

	// Determine policy and protocol preference
	policy := UnifiedPolicyLowestLatency
	if req.Policy != "" {
		policy = UnifiedRoutingPolicy(req.Policy)
	}

	protocolPref := PreferAny
	if req.ProtocolPreference != "" {
		protocolPref = ProtocolPreference(req.ProtocolPreference)
	}

	ctx := r.Context()

	// Get routing engine
	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine == nil {
		respondWithError(w, http.StatusInternalServerError, "Routing engine not available", nil)
		return
	}

	// For manual selection with specified exit
	if req.ExitID != nil && req.ExitProtocol != "" {
		err := routingEngine.UpdateRoutingRule(
			ctx,
			clientID,
			ClientProtocol(protocol),
			*req.ExitID,
			ExitProtocol(req.ExitProtocol),
			UnifiedPolicyManual,
			protocolPref,
		)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to update routing rule", err)
			return
		}

		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"success":          true,
			"exit_id":          *req.ExitID,
			"exit_protocol":    req.ExitProtocol,
			"exit_name":        "Manual selection",
			"selection_reason": "manually_selected",
		})
		return
	}

	// Get agent ID for the client
	agentID, err := g.getAgentIDForClient(r.Context(), clientID, ClientProtocol(protocol))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Failed to find client", err)
		return
	}

	// Auto-select exit based on policy
	exit, err := routingEngine.SelectExitForClient(
		ctx,
		clientID,
		ClientProtocol(protocol),
		agentID,
		policy,
		protocolPref,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to select exit", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":          true,
		"exit_id":          exit.ExitID,
		"exit_protocol":    string(exit.Protocol),
		"exit_name":        exit.ExitName,
		"selection_reason": exit.SelectionReason,
		"latency_ms":       exit.LatencyMs,
		"region":           exit.Region,
		"country_code":     exit.CountryCode,
	})
}

// HandleCrossProtocolUpdatePolicy updates the routing policy for a client
// PUT /api/v1/unified-routing/clients/{protocol}/{id}/policy
func (g *Gateway) HandleCrossProtocolUpdatePolicy(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	protocol := vars["protocol"]
	idStr := vars["id"]

	// Validate protocol
	if !IsValidClientProtocol(protocol) {
		respondWithError(w, http.StatusBadRequest, "Invalid client protocol", nil)
		return
	}

	// Parse client ID
	clientID, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", err)
		return
	}

	// Parse request body
	var req CrossProtocolPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate policy
	if req.Policy == "" {
		respondWithError(w, http.StatusBadRequest, "Policy is required", nil)
		return
	}

	ctx := r.Context()
	db := g.dbManager.GetDB()

	// Update policy in database
	var query string
	if ClientProtocol(protocol) == ClientProtocolWireGuard {
		query = `
			UPDATE peer_routing_rules
			SET routing_policy = $1,
				protocol_preference = $2,
				round_robin_region = $3,
				round_robin_interval_seconds = $4,
				updated_at = NOW()
			WHERE peer_id = $5 AND enabled = true
		`
	} else {
		query = `
			UPDATE peer_routing_rules
			SET routing_policy = $1,
				protocol_preference = $2,
				round_robin_region = $3,
				round_robin_interval_seconds = $4,
				updated_at = NOW()
			WHERE openvpn_client_id = $5 AND enabled = true
		`
	}

	protocolPref := "any"
	if req.ProtocolPreference != "" {
		protocolPref = req.ProtocolPreference
	}

	var region interface{}
	if req.Region != "" {
		region = req.Region
	}
	var interval interface{}
	if req.IntervalSeconds > 0 {
		interval = req.IntervalSeconds
	}

	result, err := db.ExecContext(ctx, query, req.Policy, protocolPref, region, interval, clientID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update policy", err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "No routing rule found for client", nil)
		return
	}

	logger.Info("Updated routing policy for %s client %d: policy=%s, pref=%s",
		protocol, clientID, req.Policy, protocolPref)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":             true,
		"policy":              req.Policy,
		"protocol_preference": protocolPref,
		"updated_at":          time.Now().UTC().Format(time.RFC3339),
	})
}

// HandleCrossProtocolGetAssignment returns the current routing assignment for a client
// GET /api/v1/unified-routing/clients/{protocol}/{id}/assignment
func (g *Gateway) HandleCrossProtocolGetAssignment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	protocol := vars["protocol"]
	idStr := vars["id"]

	// Validate protocol
	if !IsValidClientProtocol(protocol) {
		respondWithError(w, http.StatusBadRequest, "Invalid client protocol", nil)
		return
	}

	// Parse client ID
	clientID, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", err)
		return
	}

	ctx := r.Context()
	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine == nil {
		respondWithError(w, http.StatusInternalServerError, "Routing engine not available", nil)
		return
	}

	assignment, err := routingEngine.GetRoutingAssignment(ctx, clientID, ClientProtocol(protocol))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get assignment", err)
		return
	}

	if assignment == nil {
		respondWithError(w, http.StatusNotFound, "No routing assignment found", nil)
		return
	}

	respondWithJSON(w, http.StatusOK, assignment)
}

// HandleCrossProtocolApplyRouting applies routing configuration to an agent
// POST /api/v1/unified-routing/clients/{protocol}/{id}/apply
func (g *Gateway) HandleCrossProtocolApplyRouting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	protocol := vars["protocol"]
	idStr := vars["id"]

	// Validate protocol
	if !IsValidClientProtocol(protocol) {
		respondWithError(w, http.StatusBadRequest, "Invalid client protocol", nil)
		return
	}

	// Parse client ID
	clientID, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", err)
		return
	}

	// Parse request body
	var req struct {
		ExitID        int    `json:"exit_id"`
		ExitProtocol  string `json:"exit_protocol"`
		ClientNetwork string `json:"client_network,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate required fields
	if req.ExitID == 0 || req.ExitProtocol == "" {
		respondWithError(w, http.StatusBadRequest, "exit_id and exit_protocol are required", nil)
		return
	}

	ctx := r.Context()

	// Get client details
	agentID, clientNetwork, err := g.getClientDetailsForRouting(ctx, clientID, ClientProtocol(protocol))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Failed to find client", err)
		return
	}

	if req.ClientNetwork != "" {
		clientNetwork = req.ClientNetwork
	}

	// Get routing engine
	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine == nil {
		respondWithError(w, http.StatusInternalServerError, "Routing engine not available", nil)
		return
	}

	// Get exit selection for namespace details
	exit, err := routingEngine.getExitByID(ctx, req.ExitID, ExitProtocol(req.ExitProtocol))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Failed to find exit", err)
		return
	}

	// Build and send routing command
	cmd := routingEngine.BuildRoutingCommand(
		clientID,
		ClientProtocol(protocol),
		clientNetwork,
		exit,
	)

	result, err := g.SendCommandAndWait(agentID, cmd.Command, map[string]interface{}{
		"client_id":       cmd.ClientID,
		"client_protocol": cmd.ClientProtocol,
		"client_network":  cmd.ClientNetwork,
		"exit_id":         cmd.ExitID,
		"exit_protocol":   cmd.ExitProtocol,
		"namespace":       cmd.Namespace,
		"veth_host":       cmd.VethHost,
		"veth_ns":         cmd.VethNs,
		"veth_subnet":     cmd.VethSubnet,
		"tunnel_ip":       cmd.TunnelIP,
		"overlay_mtu":     cmd.OverlayMTU,
		"request_id":      cmd.RequestID,
	}, 30*time.Second)

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to apply routing", err)
		return
	}

	success, _ := result["success"].(bool)
	if !success {
		errorMsg := "Unknown error"
		if errStr, ok := result["error"].(string); ok {
			errorMsg = errStr
		}
		respondWithError(w, http.StatusInternalServerError, "Agent failed to apply routing: "+errorMsg, nil)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":        true,
		"message":        "Routing applied successfully",
		"namespace":      cmd.Namespace,
		"client_network": cmd.ClientNetwork,
		"applied_at":     time.Now().UTC().Format(time.RFC3339),
	})
}

// HandleCrossProtocolStats returns cross-protocol routing statistics
// GET /api/v1/unified-routing/stats
func (g *Gateway) HandleCrossProtocolStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine == nil {
		respondWithError(w, http.StatusInternalServerError, "Routing engine not available", nil)
		return
	}

	stats, err := routingEngine.GetCrossProtocolStats(ctx, "")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get stats", err)
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}

// HandleCrossProtocolAgentStats returns routing statistics for a specific agent
// GET /api/v1/unified-routing/stats/{agent_id}
func (g *Gateway) HandleCrossProtocolAgentStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	ctx := r.Context()
	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine == nil {
		respondWithError(w, http.StatusInternalServerError, "Routing engine not available", nil)
		return
	}

	stats, err := routingEngine.GetCrossProtocolStats(ctx, agentID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get agent stats", err)
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}

// HandleCrossProtocolHealthCheck triggers a health check and reroute for unhealthy exits
// POST /api/v1/unified-routing/health-check
func (g *Gateway) HandleCrossProtocolHealthCheck(w http.ResponseWriter, r *http.Request) {
	// Run cross-protocol health rerouting in background
	go g.ProcessCrossProtocolHealthRerouting()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"message":    "Health check initiated",
		"started_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// getAgentIDForClient returns the agent ID for a client of any protocol
func (g *Gateway) getAgentIDForClient(ctx context.Context, clientID int, protocol ClientProtocol) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	var agentID string

	if protocol == ClientProtocolWireGuard {
		err := db.QueryRowContext(ctx, `
			SELECT i.agent_id
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE p.id = $1
		`, clientID).Scan(&agentID)
		return agentID, err
	}

	err := db.QueryRowContext(ctx, `
		SELECT i.agent_id
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1
	`, clientID).Scan(&agentID)
	return agentID, err
}

// getClientDetailsForRouting returns the agent ID and client network for a client
func (g *Gateway) getClientDetailsForRouting(ctx context.Context, clientID int, protocol ClientProtocol) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	var agentID, clientNetwork string

	if protocol == ClientProtocolWireGuard {
		err := db.QueryRowContext(ctx, `
			SELECT i.agent_id, COALESCE(p.allowed_ips, '')
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE p.id = $1
		`, clientID).Scan(&agentID, &clientNetwork)
		return agentID, clientNetwork, err
	}

	err := db.QueryRowContext(ctx, `
		SELECT i.agent_id, COALESCE(host(c.virtual_address), '')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1
	`, clientID).Scan(&agentID, &clientNetwork)
	return agentID, clientNetwork, err
}
