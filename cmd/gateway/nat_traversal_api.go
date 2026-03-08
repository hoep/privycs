package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// NAT TRAVERSAL REST API HANDLERS
// ============================================================================

// HandleGetNATTraversalConfig returns the global STUN/TURN configuration
// GET /api/v1/nat-traversal/config
func (g *Gateway) HandleGetNATTraversalConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cfg, err := g.GetNATTraversalConfig(ctx)
	if err != nil {
		logger.Error("Failed to get NAT traversal config: %v", err)
		http.Error(w, "Failed to get NAT traversal config", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg)
}

// HandleUpdateNATTraversalConfig updates the global STUN/TURN configuration
// PUT /api/v1/nat-traversal/config
func (g *Gateway) HandleUpdateNATTraversalConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req NATTraversalConfigUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate port ranges
	if req.STUNPort != nil && (*req.STUNPort < 1 || *req.STUNPort > 65535) {
		http.Error(w, "STUN port must be between 1 and 65535", http.StatusBadRequest)
		return
	}
	if req.TURNRelayPortMin != nil && req.TURNRelayPortMax != nil {
		if *req.TURNRelayPortMin >= *req.TURNRelayPortMax {
			http.Error(w, "Relay port min must be less than max", http.StatusBadRequest)
			return
		}
	}
	if req.TURNMaxAllocations != nil && *req.TURNMaxAllocations < 1 {
		http.Error(w, "Max allocations must be at least 1", http.StatusBadRequest)
		return
	}

	cfg, err := g.UpdateNATTraversalConfig(ctx, &req)
	if err != nil {
		logger.Error("Failed to update NAT traversal config: %v", err)
		http.Error(w, "Failed to update NAT traversal config", http.StatusInternalServerError)
		return
	}

	// Reload TURN server if it exists
	if g.natTraversalServer != nil {
		if err := g.natTraversalServer.Reload(*cfg); err != nil {
			logger.Error("Failed to reload NAT traversal server: %v", err)
			// Don't fail the API call - config is saved, server will pick up on next restart
		}
	}

	logger.Info("NAT traversal config updated: STUN=%v TURN=%v", cfg.STUNEnabled, cfg.TURNEnabled)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg)
}

// HandleGetNATTraversalStatus returns STUN/TURN server runtime status
// GET /api/v1/nat-traversal/status
func (g *Gateway) HandleGetNATTraversalStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cfg, err := g.GetNATTraversalConfig(ctx)
	if err != nil {
		http.Error(w, "Failed to get config", http.StatusInternalServerError)
		return
	}

	activeCount, totalBytes, _ := g.GetNATTraversalSessionStats(ctx)

	status := NATTraversalStatusResponse{
		ServerRunning:     g.natTraversalServer != nil && g.natTraversalServer.IsRunning(),
		STUNEnabled:       cfg.STUNEnabled,
		TURNEnabled:       cfg.TURNEnabled,
		ActiveAllocations: activeCount,
		TotalBytesRelayed: totalBytes,
	}

	if g.natTraversalServer != nil {
		status.ListenAddress = g.natTraversalServer.ListenAddress()
		status.UptimeSeconds = g.natTraversalServer.UptimeSeconds()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// HandleGenerateTURNCredential creates a time-limited TURN credential
// POST /api/v1/nat-traversal/credentials
func (g *Gateway) HandleGenerateTURNCredential(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req NATTraversalCredentialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.AgentID == "" {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	// Extract user ID from JWT context
	userID, _ := r.Context().Value("user_id").(string)
	if userID == "" {
		userID = "anonymous"
	}

	credService := NewNATTraversalCredentialService(g)
	cred, err := credService.GenerateCredential(ctx, &req, userID)
	if err != nil {
		logger.Error("Failed to generate TURN credential: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cred)
}

// HandleGetNATTraversalSessions lists active relay sessions
// GET /api/v1/nat-traversal/sessions
func (g *Gateway) HandleGetNATTraversalSessions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agentID := r.URL.Query().Get("agent_id")

	sessions, err := g.GetActiveNATTraversalSessions(ctx, agentID)
	if err != nil {
		logger.Error("Failed to get NAT traversal sessions: %v", err)
		http.Error(w, "Failed to get sessions", http.StatusInternalServerError)
		return
	}

	if sessions == nil {
		sessions = []NATTraversalSession{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"sessions": sessions,
		"count":    len(sessions),
	})
}

// HandleDeleteNATTraversalSession force-closes an active relay session
// DELETE /api/v1/nat-traversal/sessions/{id}
func (g *Gateway) HandleDeleteNATTraversalSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	sessionID := 0
	if _, err := fmt.Sscan(vars["id"], &sessionID); err != nil {
		http.Error(w, "Invalid session ID", http.StatusBadRequest)
		return
	}

	if err := g.ForceEndNATTraversalSession(ctx, sessionID); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// TODO: If TURN server tracks allocations, also revoke the allocation

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "closed"})
}

// ============================================================================
// PER-AGENT TCP TUNNEL API
// ============================================================================

// HandleGetAgentTCPTunnelConfig returns TCP tunnel config for an agent
// GET /api/v1/agents/{agent_id}/tcp-tunnel
func (g *Gateway) HandleGetAgentTCPTunnelConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agentID := mux.Vars(r)["agent_id"]

	cfg, err := g.GetNATTraversalAgentConfig(ctx, agentID)
	if err != nil {
		http.Error(w, "Failed to get TCP tunnel config", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg)
}

// HandleUpdateAgentTCPTunnelConfig updates TCP tunnel config for an agent
// PUT /api/v1/agents/{agent_id}/tcp-tunnel
func (g *Gateway) HandleUpdateAgentTCPTunnelConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agentID := mux.Vars(r)["agent_id"]

	var req struct {
		TCPTunnelEnabled bool `json:"tcp_tunnel_enabled"`
		TCPTunnelPort    int  `json:"tcp_tunnel_port"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.TCPTunnelPort < 1 || req.TCPTunnelPort > 65535 {
		req.TCPTunnelPort = 8443
	}

	cfg, err := g.UpsertNATTraversalAgentConfig(ctx, agentID, req.TCPTunnelEnabled, req.TCPTunnelPort)
	if err != nil {
		http.Error(w, "Failed to update TCP tunnel config", http.StatusInternalServerError)
		return
	}

	// Push config to agent via WebSocket
	g.pushTCPTunnelConfigToAgent(agentID, cfg)

	logger.Info("TCP tunnel config updated for agent %s: enabled=%v port=%d", agentID, cfg.TCPTunnelEnabled, cfg.TCPTunnelPort)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg)
}

// pushTCPTunnelConfigToAgent sends TCP tunnel config to agent via WebSocket
func (g *Gateway) pushTCPTunnelConfigToAgent(agentID string, cfg *NATTraversalAgentConfig) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		logger.Warning("Cannot push TCP tunnel config: agent %s not connected", agentID)
		return
	}

	msg := GatewayMessage{
		Type: "tcp_tunnel_config_sync",
		Data: map[string]interface{}{
			"tcp_tunnel_enabled": cfg.TCPTunnelEnabled,
			"tcp_tunnel_port":    cfg.TCPTunnelPort,
		},
	}

	if err := agent.SendCommand(msg); err != nil {
		logger.Error("Failed to push TCP tunnel config to agent %s: %v", agentID, err)
	}
}

