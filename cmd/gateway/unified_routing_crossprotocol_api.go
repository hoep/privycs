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

	// Update policy in database (cross-protocol: peer_routing_rules
	// keys on peer_id for WG, openvpn_client_id for OpenVPN). The
	// SET clause is identical -- only the WHERE-column changes,
	// hence the two distinct repository methods.
	var rowsAffected int64
	if ClientProtocol(protocol) == ClientProtocolWireGuard {
		rowsAffected, err = repository.NewWireGuardSQL(db).UpdateRoutingPolicyByPeerID(ctx, req.Policy, protocolPref, region, interval, clientID)
	} else {
		rowsAffected, err = repository.NewOpenVPNSQL(db).UpdateRoutingPolicyByClientID(ctx, req.Policy, protocolPref, region, interval, clientID)
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update policy", err)
		return
	}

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
	if protocol == ClientProtocolWireGuard {
		return repository.NewWireGuardSQL(db).GetAgentIDByPeerID(ctx, clientID)
	}
	return repository.NewOpenVPNSQL(db).GetAgentIDByClientID(ctx, clientID)
}

// getClientDetailsForRouting returns the agent ID and client network for a client
func (g *Gateway) getClientDetailsForRouting(ctx context.Context, clientID int, protocol ClientProtocol) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	if protocol == ClientProtocolWireGuard {
		return repository.NewWireGuardSQL(db).GetAgentIDAndAllowedIPsByPeerID(ctx, clientID)
	}
	return repository.NewOpenVPNSQL(db).GetAgentIDAndVirtualAddressByClientID(ctx, clientID)
}
