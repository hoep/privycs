package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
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
		respondWithError(w, http.StatusInternalServerError, "Failed to get NAT traversal config", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cfg)
}

// HandleUpdateNATTraversalConfig updates the global STUN/TURN configuration
// PUT /api/v1/nat-traversal/config
func (g *Gateway) HandleUpdateNATTraversalConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req NATTraversalConfigUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Each value on its own first (no database needed), then the values as
	// they will be after the update.
	if msg := validateNATConfigValues(&req); msg != "" {
		respondWithError(w, http.StatusBadRequest, msg, nil)
		return
	}
	current, err := g.GetNATTraversalConfig(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get NAT traversal config", nil)
		return
	}
	if msg := validateNATConfigUpdate(&req, current); msg != "" {
		respondWithError(w, http.StatusBadRequest, msg, nil)
		return
	}

	cfg, err := g.UpdateNATTraversalConfig(ctx, &req)
	if err != nil {
		logger.Error("Failed to update NAT traversal config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update NAT traversal config", nil)
		return
	}

	// Apply it. A server that cannot start is reported, not hidden: the
	// settings are saved, but nothing answers on the STUN/TURN port.
	if g.natTraversalServer != nil {
		if err := g.natTraversalServer.Reload(*cfg); err != nil {
			logger.Error("Failed to reload NAT traversal server: %v", err)
			respondWithError(w, http.StatusInternalServerError,
				"Settings saved, but the STUN/TURN server could not start: "+err.Error(), nil)
			return
		}
	}

	logger.Info("NAT traversal config updated: STUN=%v TURN=%v", cfg.STUNEnabled, cfg.TURNEnabled)
	resp := struct {
		*NATTraversalConfig
		Warning string `json:"warning,omitempty"`
	}{NATTraversalConfig: cfg}
	if g.natTraversalServer != nil && cfg.TURNEnabled && cfg.TURNTLSEnabled {
		if _, tlsErr := g.natTraversalServer.TLSStatus(); tlsErr != "" {
			resp.Warning = "TURN over TLS is not running: " + tlsErr
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// validateNATConfigValues checks each value of the request on its own;
// "" when they are valid.
func validateNATConfigValues(req *NATTraversalConfigUpdateRequest) string {
	inRange := func(p *int, lo, hi int) bool { return p == nil || (*p >= lo && *p <= hi) }
	switch {
	case !inRange(req.STUNPort, 1, 65535):
		return "STUN port must be between 1 and 65535"
	case !inRange(req.TURNTLSPort, 1, 65535):
		return "TLS port must be between 1 and 65535"
	case !inRange(req.TURNRelayPortMin, 1024, 65535), !inRange(req.TURNRelayPortMax, 1024, 65535):
		return "Relay ports must be between 1024 and 65535"
	case req.TURNRelayPortMin != nil && req.TURNRelayPortMax != nil && *req.TURNRelayPortMin >= *req.TURNRelayPortMax:
		return "Relay port min must be less than max"
	case req.TURNMaxAllocations != nil && *req.TURNMaxAllocations < 1:
		return "Max allocations must be at least 1"
	case !inRange(req.TURNCredentialTTLSeconds, 300, 604800):
		return "Credential TTL must be between 300 and 604800 seconds"
	}
	return ""
}

// validateNATConfigUpdate checks the settings as they will be after the
// update (stored values merged with the request); "" when they are valid.
func validateNATConfigUpdate(req *NATTraversalConfigUpdateRequest, cur *NATTraversalConfig) string {
	pick := func(p *int, v int) int {
		if p != nil {
			return *p
		}
		return v
	}
	stunPort := pick(req.STUNPort, cur.STUNPort)
	tlsPort := pick(req.TURNTLSPort, cur.TURNTLSPort)
	relayMin := pick(req.TURNRelayPortMin, cur.TURNRelayPortMin)
	relayMax := pick(req.TURNRelayPortMax, cur.TURNRelayPortMax)
	switch {
	case stunPort < 1 || stunPort > 65535:
		return "STUN port must be between 1 and 65535"
	case tlsPort < 1 || tlsPort > 65535:
		return "TLS port must be between 1 and 65535"
	case tlsPort == stunPort:
		return "TLS port must differ from the STUN port"
	case relayMin < 1024 || relayMax > 65535:
		return "Relay ports must be between 1024 and 65535"
	case relayMin >= relayMax:
		return "Relay port min must be less than max"
	case (stunPort >= relayMin && stunPort <= relayMax) || (tlsPort >= relayMin && tlsPort <= relayMax):
		return "STUN and TLS ports must lie outside the relay port range"
	case pick(req.TURNMaxAllocations, cur.TURNMaxAllocations) < 1:
		return "Max allocations must be at least 1"
	}
	if ttl := pick(req.TURNCredentialTTLSeconds, cur.TURNCredentialTTLSeconds); ttl < 300 || ttl > 604800 {
		return "Credential TTL must be between 300 and 604800 seconds"
	}
	if req.TURNExternalIP != nil && *req.TURNExternalIP != "" {
		if ip := net.ParseIP(*req.TURNExternalIP); ip == nil || ip.To4() == nil {
			return "External IP must be an IPv4 address"
		}
	}
	if req.TURNTLSHostname != nil {
		h := strings.ToLower(strings.TrimSpace(*req.TURNTLSHostname))
		*req.TURNTLSHostname = h
		if h != "" && (net.ParseIP(h) != nil || !isValidFQDN(h)) {
			return "TLS hostname must be a DNS name, for example turn.example.com"
		}
	}
	tlsOn := cur.TURNTLSEnabled
	if req.TURNTLSEnabled != nil {
		tlsOn = *req.TURNTLSEnabled
	}
	host := cur.TURNTLSHostname
	if req.TURNTLSHostname != nil {
		host = *req.TURNTLSHostname
	}
	if tlsOn && host == "" {
		return "TURN over TLS needs a TLS hostname"
	}
	return ""
}

// HandleGetNATTraversalStatus returns STUN/TURN server runtime status
// GET /api/v1/nat-traversal/status
func (g *Gateway) HandleGetNATTraversalStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cfg, err := g.GetNATTraversalConfig(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get config", nil)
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
		status.TLSAddress, status.TLSError = g.natTraversalServer.TLSStatus()
		status.TLSRunning = status.TLSAddress != ""
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}

// HandleGenerateTURNCredential creates a time-limited TURN credential
// POST /api/v1/nat-traversal/credentials
func (g *Gateway) HandleGenerateTURNCredential(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req NATTraversalCredentialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}
	// The server refuses TURN while it is switched off; a credential would
	// be useless.
	if cfg, err := g.GetNATTraversalConfig(ctx); err != nil || !cfg.TURNEnabled {
		respondWithError(w, http.StatusConflict, "TURN is switched off", nil)
		return
	}

	// Extract user ID from JWT context
	userID, _ := r.Context().Value(ctxKeyUserID).(string)
	if userID == "" {
		userID = "anonymous"
	}

	credService := NewNATTraversalCredentialService(g)
	cred, err := credService.GenerateCredential(ctx, &req, userID)
	if err != nil {
		logger.Error("Failed to generate TURN credential: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cred)
}

// HandleGetNATTraversalSessions lists active relay sessions
// GET /api/v1/nat-traversal/sessions
func (g *Gateway) HandleGetNATTraversalSessions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agentID := r.URL.Query().Get("agent_id")

	sessions, err := g.GetActiveNATTraversalSessions(ctx, agentID)
	if err != nil {
		logger.Error("Failed to get NAT traversal sessions: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get sessions", nil)
		return
	}

	if sessions == nil {
		sessions = []NATTraversalSession{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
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
		respondWithError(w, http.StatusBadRequest, "Invalid session ID", nil)
		return
	}

	if err := g.ForceEndNATTraversalSession(ctx, sessionID); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error(), err)
		return
	}

	// TODO: If TURN server tracks allocations, also revoke the allocation

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "closed"})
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
		respondWithError(w, http.StatusInternalServerError, "Failed to get TCP tunnel config", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cfg)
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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.TCPTunnelPort < 1 || req.TCPTunnelPort > 65535 {
		req.TCPTunnelPort = 8443
	}

	cfg, err := g.UpsertNATTraversalAgentConfig(ctx, agentID, req.TCPTunnelEnabled, req.TCPTunnelPort)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update TCP tunnel config", nil)
		return
	}

	// Push config to agent via WebSocket
	g.pushTCPTunnelConfigToAgent(agentID, cfg)

	logger.Info("TCP tunnel config updated for agent %s: enabled=%v port=%d", agentID, cfg.TCPTunnelEnabled, cfg.TCPTunnelPort)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cfg)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to get TCP tunnels", nil)
		return
	}
	if tunnels == nil {
		tunnels = []TCPTunnel{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tunnels)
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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.InterfaceID <= 0 {
		respondWithError(w, http.StatusBadRequest, "interface_id is required", nil)
		return
	}

	// Look up interface details
	ifName, listenPort, err := repository.NewNATTraversalSQL(g.dbManager.GetDB()).
		GetInterfaceNameAndPort(ctx, req.InterfaceID, agentID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Interface not found for this agent", nil)
		return
	}

	// Use specified TCP port or auto-assign next available
	tcpPort := req.TCPPort
	if tcpPort < 1 || tcpPort > 65535 {
		tcpPort, err = g.GetNextAvailableTCPPort(ctx, agentID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to allocate TCP port", nil)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to create TCP tunnel", nil)
		return
	}

	// Push all tunnels to agent
	g.pushTCPTunnelsToAgent(agentID)

	logger.Info("TCP tunnel created for agent %s: interface %s (:%d) -> TCP :%d", agentID, ifName, listenPort, tcpPort)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(tunnel)
}

// HandleUpdateTCPTunnel toggles a TCP tunnel enabled/disabled
// PUT /api/v1/tcp-tunnels/{id}
func (g *Gateway) HandleUpdateTCPTunnel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := mux.Vars(r)["id"]
	id := 0
	_, _ = fmt.Sscan(idStr, &id)

	var req struct {
		Enabled *bool `json:"enabled,omitempty"`
		TCPPort *int  `json:"tcp_port,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.TCPPort != nil && (*req.TCPPort < 1 || *req.TCPPort > 65535) {
		respondWithError(w, http.StatusBadRequest, "TCP port must be between 1 and 65535", nil)
		return
	}

	if err := g.UpdateTCPTunnel(ctx, id, req.Enabled, req.TCPPort); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update TCP tunnel", nil)
		return
	}

	// Find agent_id for this tunnel to push config
	db := g.dbManager.GetDB()
	agentID, _ := repository.NewNATTraversalSQL(db).GetTunnelAgentID(ctx, id)
	if agentID != "" {
		g.pushTCPTunnelsToAgent(agentID)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// HandleDeleteTCPTunnel removes a TCP tunnel
// DELETE /api/v1/tcp-tunnels/{id}
func (g *Gateway) HandleDeleteTCPTunnel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := mux.Vars(r)["id"]
	id := 0
	_, _ = fmt.Sscan(idStr, &id)

	// Find agent_id before deletion
	db := g.dbManager.GetDB()
	agentID, _ := repository.NewNATTraversalSQL(db).GetTunnelAgentID(ctx, id)

	if err := g.DeleteTCPTunnel(ctx, id); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete TCP tunnel", nil)
		return
	}

	if agentID != "" {
		g.pushTCPTunnelsToAgent(agentID)
	}

	w.WriteHeader(http.StatusNoContent)
}

// pushTCPTunnelsToAgent sends all TCP tunnel configs to an agent on the TRACKED
// path.
//
// It used to be fire-and-forget: it sent the frame and logged on error. The agent
// handler is a full-state RECONCILE that stops every tunnel absent from the list,
// so a lost push had two silent faces -- a tunnel the database says exists never
// starts, or one the operator just deleted keeps running. Every caller
// (create/update/delete) had already committed its row and answered the HTTP
// request, so neither drift was visible anywhere. Nothing repaired it: TCP tunnels
// are push-only with no periodic reconciler.
//
// The command is now persisted BEFORE it leaves the gateway and its outcome is
// recorded, which makes a lost push a real, retryable outcome behind the
// TCPTunnelsSyncIntentHolds fence.
//
// RULE D: every caller writes its tunnel row and commits BEFORE calling this, and
// none writes expected state afterwards -- which is both why the ordering is safe
// against the inline completion hook and why the fence has a durable row to
// re-read. The silent-return-when-offline behaviour is preserved exactly.
func (g *Gateway) pushTCPTunnelsToAgent(agentID string) {
	g.agentsMutex.RLock()
	_, exists := g.agents[agentID]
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

	// The enabled-only projection lives in tcpTunnelsCommandPayload, which the DLQ
	// fence re-derives with. Building the list here again would let the two drift.
	if _, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeTCPTunnelsSync,
		Payload:     tcpTunnelsCommandPayload(tunnels),
		AgentID:     agentID,
		UserID:      trackedRouterPushInitiatorUserID,
		Username:    trackedRouterPushInitiatorUsername,
	}); err != nil {
		logger.Error("Failed to push TCP tunnels to agent %s: %v", agentID, err)
	}
}
