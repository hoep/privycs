package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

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

// ============================================================================
// MULTI-INTERFACE TCP TUNNELS API
// ============================================================================

// HandleGetTCPTunnels returns all TCP tunnels for an agent
// GET /api/v1/agents/{agent_id}/tcp-tunnels
func (g *Gateway) HandleGetTCPTunnels(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agentID := mux.Vars(r)["agent_id"]

	tunnels, err := g.GetTCPTunnels(ctx, agentID)
	if err != nil {
		http.Error(w, "Failed to get TCP tunnels", http.StatusInternalServerError)
		return
	}
	if tunnels == nil {
		tunnels = []TCPTunnel{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tunnels)
}

// HandleCreateTCPTunnel creates a new TCP tunnel for a WireGuard interface
// POST /api/v1/agents/{agent_id}/tcp-tunnels
func (g *Gateway) HandleCreateTCPTunnel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agentID := mux.Vars(r)["agent_id"]

	var req struct {
		InterfaceID int `json:"interface_id"`
		TCPPort     int `json:"tcp_port,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.InterfaceID <= 0 {
		http.Error(w, "interface_id is required", http.StatusBadRequest)
		return
	}

	// Look up interface details
	db := g.dbManager.GetDB()
	var ifName string
	var listenPort int
	err := db.QueryRowContext(ctx, `
		SELECT interface_name, COALESCE(listen_port, 51820)
		FROM wireguard_interfaces
		WHERE id = $1 AND agent_id = $2
	`, req.InterfaceID, agentID).Scan(&ifName, &listenPort)
	if err != nil {
		http.Error(w, "Interface not found for this agent", http.StatusNotFound)
		return
	}

	// Use specified TCP port or auto-assign next available
	tcpPort := req.TCPPort
	if tcpPort < 1 || tcpPort > 65535 {
		tcpPort, err = g.GetNextAvailableTCPPort(ctx, agentID)
		if err != nil {
			http.Error(w, "Failed to allocate TCP port", http.StatusInternalServerError)
			return
		}
	}

	tunnel := &TCPTunnel{
		AgentID:       agentID,
		InterfaceID:   req.InterfaceID,
		InterfaceName: ifName,
		TCPPort:       tcpPort,
		WGPort:        listenPort,
		Enabled:       true,
	}

	if err := g.CreateTCPTunnel(ctx, tunnel); err != nil {
		http.Error(w, "Failed to create TCP tunnel", http.StatusInternalServerError)
		return
	}

	// Push all tunnels to agent
	g.pushTCPTunnelsToAgent(agentID)

	logger.Info("TCP tunnel created for agent %s: interface %s (:%d) -> TCP :%d", agentID, ifName, listenPort, tcpPort)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tunnel)
}

// HandleUpdateTCPTunnel toggles a TCP tunnel enabled/disabled
// PUT /api/v1/tcp-tunnels/{id}
func (g *Gateway) HandleUpdateTCPTunnel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := mux.Vars(r)["id"]
	id := 0
	fmt.Sscan(idStr, &id)

	var req struct {
		Enabled *bool `json:"enabled,omitempty"`
		TCPPort *int  `json:"tcp_port,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.TCPPort != nil && (*req.TCPPort < 1 || *req.TCPPort > 65535) {
		http.Error(w, "TCP port must be between 1 and 65535", http.StatusBadRequest)
		return
	}

	if err := g.UpdateTCPTunnel(ctx, id, req.Enabled, req.TCPPort); err != nil {
		http.Error(w, "Failed to update TCP tunnel", http.StatusInternalServerError)
		return
	}

	// Find agent_id for this tunnel to push config
	db := g.dbManager.GetDB()
	var agentID string
	db.QueryRowContext(ctx, `SELECT agent_id FROM tcp_tunnels WHERE id = $1`, id).Scan(&agentID)
	if agentID != "" {
		g.pushTCPTunnelsToAgent(agentID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// HandleDeleteTCPTunnel removes a TCP tunnel
// DELETE /api/v1/tcp-tunnels/{id}
func (g *Gateway) HandleDeleteTCPTunnel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := mux.Vars(r)["id"]
	id := 0
	fmt.Sscan(idStr, &id)

	// Find agent_id before deletion
	db := g.dbManager.GetDB()
	var agentID string
	db.QueryRowContext(ctx, `SELECT agent_id FROM tcp_tunnels WHERE id = $1`, id).Scan(&agentID)

	if err := g.DeleteTCPTunnel(ctx, id); err != nil {
		http.Error(w, "Failed to delete TCP tunnel", http.StatusInternalServerError)
		return
	}

	if agentID != "" {
		g.pushTCPTunnelsToAgent(agentID)
	}

	w.WriteHeader(http.StatusNoContent)
}

// pushTCPTunnelsToAgent sends all TCP tunnel configs to agent via WebSocket
func (g *Gateway) pushTCPTunnelsToAgent(agentID string) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tunnels, err := g.GetTCPTunnels(ctx, agentID)
	if err != nil {
		logger.Error("Failed to get TCP tunnels for push to agent %s: %v", agentID, err)
		return
	}

	// Convert to serializable list
	tunnelList := make([]map[string]interface{}, 0, len(tunnels))
	for _, t := range tunnels {
		if t.Enabled {
			tunnelList = append(tunnelList, map[string]interface{}{
				"tcp_port":       t.TCPPort,
				"wg_port":        t.WGPort,
				"interface_name": t.InterfaceName,
			})
		}
	}

	msg := GatewayMessage{
		Type: "tcp_tunnels_sync",
		Data: map[string]interface{}{
			"tunnels": tunnelList,
		},
	}

	if err := agent.SendCommand(msg); err != nil {
		logger.Error("Failed to push TCP tunnels to agent %s: %v", agentID, err)
	}
}

