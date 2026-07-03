package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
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
		interfaceID, err := repository.NewWireGuardSQL(db).GetPeerInterfaceID(ctx, req.ClientPeerID)
		if err == nil {
			clientInterfaceID = interfaceID
			clientVPNType = "wireguard"
		} else {
			// Try OpenVPN
			interfaceID, err = repository.NewOpenVPNSQL(db).GetClientInterfaceID(ctx, req.ClientPeerID)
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
	serverInterfaceID, err := repository.NewWireGuardSQL(db).GetPeerInterfaceID(ctx, peerID)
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
		wgRepo := repository.NewWireGuardSQL(db)
		if req.ExitProtocol == "openvpn" {
			err = wgRepo.UpsertManualRoutingRuleOpenVPN(ctx, serverInterfaceID, peerID, req.ExitID)
		} else {
			err = wgRepo.UpsertManualRoutingRuleWG(ctx, serverInterfaceID, peerID, req.ExitID)
		}

	case "geo_nearest", "lowest_latency":
		err = repository.NewWireGuardSQL(db).UpsertPolicyOnlyRoutingRule(ctx, serverInterfaceID, peerID, req.Policy)

	case "round_robin":
		region := req.Region
		if region == "" {
			region = "europe"
		}
		interval := req.IntervalSeconds
		if interval == 0 {
			interval = 300 // 5 minutes default
		}

		err = repository.NewWireGuardSQL(db).UpsertRoundRobinFullRoutingRule(ctx, serverInterfaceID, peerID, region, interval)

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

	err = repository.NewWireGuardSQL(db).GetRoutingAssignmentFullRow(ctx, peerID).Scan(
		&policy, &wgExitID, &ovpnExitID, &region, &intervalSeconds,
	)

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

	err = repository.NewWireGuardSQL(db).GetRoutingRulePolicyAndExitsRow(ctx, peerID).Scan(
		&policy, &wgExitID, &ovpnExitID,
	)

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

	return repository.NewWireGuardSQL(g.dbManager.GetDB()).GetAgentIDByPeerID(ctx, peerID)
}
