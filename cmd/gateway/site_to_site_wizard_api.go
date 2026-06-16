package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// s2sTransitPool is the reserved /16 from which a dedicated transit /30 is
// carved for each site-to-site link. A routing WireGuard interface must use a
// transit tunnel IP (not the LAN subnet) as its Address; otherwise the
// interface claims the LAN and traffic never enters the tunnel.
const s2sTransitPool = "10.255.0.0/16"

// SiteToSiteWizardHandler handles quick site-to-site link creation
type SiteToSiteWizardHandler struct {
	gateway *Gateway
}

// NewSiteToSiteWizardHandler creates a new wizard handler
func NewSiteToSiteWizardHandler(gateway *Gateway) *SiteToSiteWizardHandler {
	return &SiteToSiteWizardHandler{gateway: gateway}
}

// allocateTransitSubnet returns the first unused /30 inside s2sTransitPool.
// Each site-to-site link gets a dedicated /30 transit tunnel (A = base+1,
// B = base+2). The used set is read from non-deleted links.
func (h *SiteToSiteWizardHandler) allocateTransitSubnet(ctx context.Context) (string, error) {
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	rows, err := s2s.ListUsedTransitSubnetsRows(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to read used transit subnets: %w", err)
	}
	defer rows.Close()

	used := make(map[string]bool)
	for rows.Next() {
		var subnet string
		if err := rows.Scan(&subnet); err == nil {
			subnet = strings.TrimSpace(subnet)
			if subnet != "" {
				// Normalize to canonical /30 prefix string for set membership.
				if p, perr := netip.ParsePrefix(subnet); perr == nil {
					used[p.Masked().String()] = true
				} else {
					used[subnet] = true
				}
			}
		}
	}

	pool, err := netip.ParsePrefix(s2sTransitPool)
	if err != nil {
		return "", fmt.Errorf("invalid transit pool %q: %w", s2sTransitPool, err)
	}
	pool = pool.Masked()
	base := pool.Addr() // 10.255.0.0

	// Iterate /30 blocks: last octet steps of 4, rolling into the third octet.
	// 10.255.0.0/30, 10.255.0.4/30, ..., 10.255.0.252/30, 10.255.1.0/30, ...
	addr := base
	for pool.Contains(addr) {
		candidate := netip.PrefixFrom(addr, 30).Masked()
		if !used[candidate.String()] {
			return candidate.String(), nil
		}
		// Advance by 4 addresses (one /30 block).
		next := addr
		for i := 0; i < 4; i++ {
			next = next.Next()
		}
		if !next.IsValid() {
			break
		}
		addr = next
	}

	return "", fmt.Errorf("transit pool %s exhausted", s2sTransitPool)
}

// validateTunnelAddresses checks that the two site tunnel addresses (host CIDRs
// like "10.100.50.254/24") sit in the SAME virtual tunnel network, with the same
// prefix length and distinct host IPs. Returns the shared tunnel network (the
// masked prefix, e.g. "10.100.50.0/24") on success.
func validateTunnelAddresses(aCIDR, bCIDR string) (string, error) {
	aPfx, err := netip.ParsePrefix(strings.TrimSpace(aCIDR))
	if err != nil {
		return "", fmt.Errorf("invalid site A tunnel address %q: %v", aCIDR, err)
	}
	bPfx, err := netip.ParsePrefix(strings.TrimSpace(bCIDR))
	if err != nil {
		return "", fmt.Errorf("invalid site B tunnel address %q: %v", bCIDR, err)
	}
	if aPfx.Addr().Is4() != bPfx.Addr().Is4() {
		return "", fmt.Errorf("tunnel addresses must be the same IP family")
	}
	if aPfx.Bits() != bPfx.Bits() {
		return "", fmt.Errorf("tunnel prefix lengths differ (/%d vs /%d); both sides must share one network", aPfx.Bits(), bPfx.Bits())
	}
	if aPfx.Masked() != bPfx.Masked() {
		return "", fmt.Errorf("tunnel addresses %s and %s are not in the same network", aCIDR, bCIDR)
	}
	if aPfx.Addr() == bPfx.Addr() {
		return "", fmt.Errorf("both sides have the same tunnel IP %s; they must differ", aPfx.Addr())
	}
	return aPfx.Masked().String(), nil
}

// RegisterSiteToSiteRoutes registers all site-to-site wizard routes
func (h *SiteToSiteWizardHandler) RegisterSiteToSiteRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.Handle("/api/v1/site-to-site/quick-link", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleCreateQuickLink))).Methods("POST")
	router.Handle("/api/v1/site-to-site/links", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleListLinks))).Methods("GET")
	router.Handle("/api/v1/site-to-site/links/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleGetLink))).Methods("GET")
	router.Handle("/api/v1/site-to-site/links/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleUpdateLink))).Methods("PUT")
	router.Handle("/api/v1/site-to-site/links/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleDeleteLink))).Methods("DELETE")
	router.Handle("/api/v1/site-to-site/available-agents", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleAvailableAgents))).Methods("GET")
	router.Handle("/api/v1/site-to-site/suggest-subnet", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleSuggestSubnet))).Methods("GET")

	logger.Info("Site-to-Site wizard API endpoints registered")
}

func (h *SiteToSiteWizardHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *SiteToSiteWizardHandler) sendError(w http.ResponseWriter, status int, message string) {
	h.sendJSON(w, status, map[string]interface{}{"success": false, "error": message})
}

// --- Quick Link Creation (the main wizard endpoint) ---

type quickLinkRequest struct {
	SiteA struct {
		AgentID string `json:"agent_id"`
		// Subnet holds this side's TUNNEL ADDRESS as a CIDR, e.g. "10.100.50.254/24".
		// The host part is this gateway's tunnel IP; the prefix defines the shared
		// virtual tunnel network (both sides must be in the same network).
		Subnet      string   `json:"tunnel_address"`
		LANNetworks []string `json:"lan_networks"`
	} `json:"site_a"`
	SiteB struct {
		AgentID     string   `json:"agent_id"`
		Subnet      string   `json:"tunnel_address"`
		LANNetworks []string `json:"lan_networks"`
	} `json:"site_b"`
	// ServerSide is "a" (default) or "b": the server LISTENS (ListenPort, no peer
	// Endpoint); the other side is the CLIENT (sets the server's Endpoint + a
	// PersistentKeepalive and initiates the handshake).
	ServerSide          string `json:"server_side"`
	LinkName            string `json:"link_name"`
	PersistentKeepalive int    `json:"persistent_keepalive"`
	MTU                 int    `json:"mtu"`
}

func (h *SiteToSiteWizardHandler) handleCreateQuickLink(w http.ResponseWriter, r *http.Request) {
	var req quickLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Validate
	if req.SiteA.AgentID == "" || req.SiteB.AgentID == "" {
		h.sendError(w, http.StatusBadRequest, "Both site_a.agent_id and site_b.agent_id are required")
		return
	}
	if req.SiteA.AgentID == req.SiteB.AgentID {
		h.sendError(w, http.StatusBadRequest, "Cannot link an agent to itself")
		return
	}
	if req.SiteA.Subnet == "" || req.SiteB.Subnet == "" {
		h.sendError(w, http.StatusBadRequest, "Both tunnel addresses are required (e.g. 10.100.50.254/24)")
		return
	}
	if _, err := validateTunnelAddresses(req.SiteA.Subnet, req.SiteB.Subnet); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ServerSide != "a" && req.ServerSide != "b" {
		req.ServerSide = "a"
	}
	if req.LinkName == "" {
		req.LinkName = "s2s-link"
	}
	if req.PersistentKeepalive <= 0 {
		req.PersistentKeepalive = 25
	}
	if req.MTU <= 0 {
		req.MTU = 1420
	}

	// Check agents connected
	h.gateway.agentsMutex.RLock()
	agentA, existsA := h.gateway.agents[req.SiteA.AgentID]
	agentB, existsB := h.gateway.agents[req.SiteB.AgentID]
	h.gateway.agentsMutex.RUnlock()

	if !existsA || agentA == nil {
		h.sendError(w, http.StatusBadRequest, "Site A agent not connected: "+req.SiteA.AgentID)
		return
	}
	if !existsB || agentB == nil {
		h.sendError(w, http.StatusBadRequest, "Site B agent not connected: "+req.SiteB.AgentID)
		return
	}

	// Create tracking record
	ctx := r.Context()
	db := h.gateway.connectionPool.GetDB()

	linkID, err := repository.NewSiteToSiteSQL(db).InsertLink(ctx, req.LinkName,
		req.SiteA.AgentID, req.SiteA.Subnet, strings.Join(req.SiteA.LANNetworks, ","),
		req.SiteB.AgentID, req.SiteB.Subnet, strings.Join(req.SiteB.LANNetworks, ","), req.ServerSide)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to create link record: "+err.Error())
		return
	}

	// Deploy asynchronously and return immediately
	go h.deployQuickLink(linkID, req, agentA, agentB)

	h.sendJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"link_id": linkID,
		"message": "Site-to-site link deployment started",
	})
}

func (h *SiteToSiteWizardHandler) deployQuickLink(linkID string, req quickLinkRequest, agentA, agentB *AgentConnection) {
	ctx := context.Background()
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())

	updateStatus := func(status, errMsg string) {
		_ = s2s.UpdateLinkStatus(ctx, status, errMsg, linkID)
	}

	// Sanitize link name for interface naming (max 15 chars for Linux interfaces)
	ifaceName := sanitizeInterfaceName(req.LinkName)

	// Step 1: Detect endpoints (public IPs)
	endpointA := h.detectEndpoint(req.SiteA.AgentID)
	endpointB := h.detectEndpoint(req.SiteB.AgentID)
	if endpointA == "" || endpointB == "" {
		updateStatus("error", "Failed to detect public IP for one or both agents")
		return
	}

	// Step 2: Find available ports
	portA := h.findAvailablePort(req.SiteA.AgentID)
	portB := h.findAvailablePort(req.SiteB.AgentID)

	// Step 3: Generate WireGuard keys on both agents
	privKeyA, pubKeyA, err := h.generateKeysOnAgent(agentA)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate keys on Site A: %v", err))
		return
	}
	privKeyB, pubKeyB, err := h.generateKeysOnAgent(agentB)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate keys on Site B: %v", err))
		return
	}

	// Step 3b: Parse the user-defined tunnel addresses. Each side's Address is its
	// gateway IP within the SHARED virtual tunnel network (e.g. 10.100.50.254/24),
	// not a LAN subnet. Both sides live in the same network (validated earlier).
	addrA, errA := netip.ParsePrefix(strings.TrimSpace(req.SiteA.Subnet))
	addrB, errB := netip.ParsePrefix(strings.TrimSpace(req.SiteB.Subnet))
	if errA != nil || errB != nil {
		updateStatus("error", fmt.Sprintf("Invalid tunnel address (A=%q B=%q)", req.SiteA.Subnet, req.SiteB.Subnet))
		return
	}
	tunnelNet := addrA.Masked().String()     // the shared virtual network, e.g. 10.100.50.0/24
	peerAIP := addrA.Addr().String() + "/32" // A's tunnel IP as a host route
	peerBIP := addrB.Addr().String() + "/32" // B's tunnel IP as a host route
	aIsServer := req.ServerSide == "a"       // the server listens; the client dials it

	// Step 4: Deploy Site A's interface + peer (Site B as peer). Address is A's
	// full tunnel CIDR so both interfaces are visibly in the same network. The
	// per-side deploy logic is shared with handleUpdateLink via deployLinkSide.
	ifaceIDA, err := h.deployLinkSide(ctx, linkSideParams{
		localAgent:      agentA,
		localAgentID:    req.SiteA.AgentID,
		remoteAgentID:   req.SiteB.AgentID,
		ifaceName:       ifaceName,
		listenPort:      portA,
		localPrivKey:    privKeyA,
		localPubKey:     pubKeyA,
		localTransitIP:  req.SiteA.Subnet,
		mtu:             req.MTU,
		linkName:        req.LinkName,
		peerPubKey:      pubKeyB,
		peerEndpoint:    fmt.Sprintf("%s:%d", endpointB, portB),
		peerTransitIP:   peerBIP,
		peerLANNetworks: req.SiteB.LANNetworks,
		keepalive:       req.PersistentKeepalive,
		isServer:        aIsServer,
	})
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to deploy Site A: %v", err))
		return
	}

	// Step 5: Deploy Site B's interface + peer (Site A as peer).
	ifaceIDB, err := h.deployLinkSide(ctx, linkSideParams{
		localAgent:      agentB,
		localAgentID:    req.SiteB.AgentID,
		remoteAgentID:   req.SiteA.AgentID,
		ifaceName:       ifaceName,
		listenPort:      portB,
		localPrivKey:    privKeyB,
		localPubKey:     pubKeyB,
		localTransitIP:  req.SiteB.Subnet,
		mtu:             req.MTU,
		linkName:        req.LinkName,
		peerPubKey:      pubKeyA,
		peerEndpoint:    fmt.Sprintf("%s:%d", endpointA, portA),
		peerTransitIP:   peerAIP,
		peerLANNetworks: req.SiteA.LANNetworks,
		keepalive:       req.PersistentKeepalive,
		isServer:        !aIsServer,
	})
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to deploy Site B: %v", err))
		return
	}

	// Update link with interface IDs and the shared tunnel network.
	_ = s2s.UpdateLinkInterfaceIDs(ctx, ifaceIDA, ifaceIDB, linkID)
	_ = s2s.UpdateLinkTransit(ctx, tunnelNet, linkID)

	// Step 6: Finalize status from an actual handshake observation (not a blind
	// sleep). Both peers were added successfully above.
	h.finalizeLinkStatus(ctx, linkID, ifaceIDA, pubKeyB, ifaceIDB, pubKeyA)

	// Step 7: Broadcast the updated active-link count to the frontend.
	h.broadcastS2SCount(ctx)

	logger.Info("[S2S Wizard] Link %s deployed: %s <-> %s", req.LinkName, req.SiteA.AgentID, req.SiteB.AgentID)
}

// linkSideParams carries everything needed to (re)deploy ONE side of a
// site-to-site link: the local routing interface plus the single remote peer.
type linkSideParams struct {
	localAgent     *AgentConnection
	localAgentID   string
	remoteAgentID  string // the OTHER side's agent (used to name the remote peer)
	ifaceName      string
	listenPort     int
	localPrivKey   string
	localPubKey    string
	localTransitIP string // this side's transit /32 (interface Address)
	mtu            int
	linkName       string

	peerPubKey      string
	peerEndpoint    string // the remote (server) endpoint; only written to the .conf when this side is the client
	peerTransitIP   string // remote side's tunnel /32 (prepended to AllowedIPs)
	peerLANNetworks []string
	keepalive       int
	isServer        bool // this side LISTENS (no peer Endpoint/keepalive in its .conf); else it dials the server
}

// deployLinkSide deploys one side of a site-to-site link: it pushes the routing
// interface config (Address = this side's transit /32) and (re)applies the
// single remote peer's AllowedIPs (peer-transit/32 + peer subnet + peer LANs).
// Both deployInterface and addPeerOnAgent are idempotent, so this is safe to
// re-run on edit. Returns the local interface DB id.
func (h *SiteToSiteWizardHandler) deployLinkSide(ctx context.Context, p linkSideParams) (int, error) {
	// AllowedIPs for the single remote peer: its tunnel /32 (so the tunnel link IP
	// is routed) plus the networks behind it. The shared tunnel network itself is
	// covered by this interface's own Address prefix.
	allowedIPs := p.peerTransitIP
	if len(p.peerLANNetworks) > 0 {
		allowedIPs += "," + strings.Join(p.peerLANNetworks, ",")
	}

	config := InterfaceCreateRequest{
		AgentID:       p.localAgentID,
		InterfaceName: p.ifaceName,
		InterfaceType: "wireguard",
		InterfaceRole: "routing",
		InterfaceMode: "server",
		ListenPort:    p.listenPort,
		PrivateKey:    p.localPrivKey,
		PublicKey:     p.localPubKey,
		Address:       []string{p.localTransitIP},
		MTU:           p.mtu,
		Autostart:     true,
		Description:   fmt.Sprintf("Site-to-Site: %s", p.linkName),
	}

	// Persist the remote peer INSIDE the interface config (survives the agent's
	// config-file sync; a wg-set-only peer is dropped on sync and never connects).
	// Server/client asymmetry: the SERVER side waits, so its peer (the client) gets
	// no Endpoint/keepalive in the .conf; the CLIENT side dials the server.
	var peerConfig string
	if p.isServer {
		peerConfig = fmt.Sprintf("[Peer]\nPublicKey = %s\nAllowedIPs = %s\n",
			p.peerPubKey, allowedIPs)
	} else {
		keepalive := p.keepalive
		if keepalive <= 0 {
			keepalive = 25
		}
		peerConfig = fmt.Sprintf("[Peer]\nPublicKey = %s\nEndpoint = %s\nAllowedIPs = %s\nPersistentKeepalive = %d\n",
			p.peerPubKey, p.peerEndpoint, allowedIPs, keepalive)
	}

	ifaceID, err := h.deployInterface(ctx, p.localAgent, config, peerConfig)
	if err != nil {
		return 0, fmt.Errorf("interface deploy failed: %w", err)
	}

	// Upsert the peer (DB record + idempotent wg set) so status/finalize see it
	// immediately, before the agent's async config sync reports it.
	if err := h.addPeerOnAgent(p.localAgent, p.ifaceName, p.peerPubKey, p.peerEndpoint, allowedIPs, p.keepalive, ifaceID, s2sPeerName(p.linkName, p.remoteAgentID)); err != nil {
		return 0, fmt.Errorf("peer apply failed: %w", err)
	}

	return ifaceID, nil
}

// finalizeLinkStatus sets the link status based on an ACTUAL WireGuard
// handshake observation rather than a blind sleep.
//
// The gateway has no on-demand "wg show" command to an agent; agents stream
// peer metrics (latest handshake) over the WebSocket every ~5-30s, and the
// metrics writer updates wireguard_peers.last_handshake / is_connected. We poll
// that table for up to ~15s. If a recent handshake (within s2sHandshakeWindow)
// is observed on EITHER side, the tunnel is up -> "connected". Otherwise we do
// NOT claim a false "connected": the peers were added successfully, so we leave
// the link in "deploying" with an explanatory note. A later metrics cycle plus
// the standard peer-status pipeline reflects the eventual handshake; an edit or
// re-deploy will re-run this check.
func (h *SiteToSiteWizardHandler) finalizeLinkStatus(ctx context.Context, linkID string, ifaceIDA int, peerPubKeyA string, ifaceIDB int, peerPubKeyB string) {
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())

	const (
		s2sHandshakeWindow = 3 * time.Minute // a handshake newer than this == live
		pollTimeout        = 15 * time.Second
		pollInterval       = 2 * time.Second
	)

	deadline := time.Now().Add(pollTimeout)
	for {
		if h.peerHandshakeRecent(ctx, s2s, ifaceIDA, peerPubKeyA, s2sHandshakeWindow) ||
			h.peerHandshakeRecent(ctx, s2s, ifaceIDB, peerPubKeyB, s2sHandshakeWindow) {
			_ = s2s.UpdateLinkStatus(ctx, "connected", "", linkID)
			return
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(pollInterval)
	}

	// No handshake observed within the poll window. Peers were applied
	// successfully; the tunnel may simply not have completed its first
	// handshake yet (or metrics have not been reported). Do NOT report a false
	// "connected".
	_ = s2s.UpdateLinkStatus(ctx, "deploying",
		"Interfaces and peers deployed; awaiting first WireGuard handshake", linkID)
}

// peerHandshakeRecent reports whether the given peer (interface_id + public_key)
// currently shows a handshake newer than window in wireguard_peers.
func (h *SiteToSiteWizardHandler) peerHandshakeRecent(ctx context.Context, s2s *repository.SiteToSiteSQL, interfaceID int, pubKey string, window time.Duration) bool {
	if interfaceID == 0 || pubKey == "" {
		return false
	}
	var isConnected bool
	var lastHandshake sql.NullTime
	if err := s2s.GetPeerHandshakeRow(ctx, interfaceID, pubKey).Scan(&isConnected, &lastHandshake); err != nil {
		return false
	}
	if isConnected {
		return true
	}
	if lastHandshake.Valid && time.Since(lastHandshake.Time) <= window {
		return true
	}
	return false
}

// broadcastS2SCount pushes the current active (non-deleted) site-to-site link
// count to all connected frontend clients via the shared frontend hub.
func (h *SiteToSiteWizardHandler) broadcastS2SCount(ctx context.Context) {
	count, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).CountActiveLinks(ctx)
	if err != nil {
		logger.Info("[S2S Wizard] Warning: failed to count active links for broadcast: %v", err)
		return
	}
	h.gateway.BroadcastToFrontendClients(map[string]interface{}{
		"type": "site_to_site_count",
		"data": map[string]interface{}{
			"count":     count,
			"timestamp": time.Now().Unix(),
		},
	})
}

// --- Helper Functions ---

func (h *SiteToSiteWizardHandler) detectEndpoint(agentID string) string {
	ip, _ := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).GetAgentEndpointIP(context.Background(), agentID)
	if ip != "" {
		return ip
	}
	// Fallback: use WebSocket remote address
	h.gateway.agentsMutex.RLock()
	agent, exists := h.gateway.agents[agentID]
	h.gateway.agentsMutex.RUnlock()
	if exists && agent != nil && agent.Conn != nil {
		addr := agent.Conn.RemoteAddr().String()
		// Strip port
		if idx := strings.LastIndex(addr, ":"); idx >= 0 {
			return addr[:idx]
		}
		return addr
	}
	return ""
}

func (h *SiteToSiteWizardHandler) findAvailablePort(agentID string) int {
	// Find ports already used by this agent
	rows, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).ListUsedPortsRows(context.Background(), agentID)
	if err != nil {
		return 51830
	}
	defer rows.Close()

	usedPorts := make(map[int]bool)
	for rows.Next() {
		var port int
		if err := rows.Scan(&port); err == nil {
			usedPorts[port] = true
		}
	}

	// Find first available port starting from 51830
	for port := 51830; port < 52000; port++ {
		if !usedPorts[port] {
			return port
		}
	}
	return 51830
}

func (h *SiteToSiteWizardHandler) generateKeysOnAgent(agent *AgentConnection) (string, string, error) {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command":   "generate_wireguard_keypair",
			"arguments": map[string]interface{}{},
		},
		RequestID: fmt.Sprintf("genkey-%s-%d", agent.ID, time.Now().UnixNano()),
	}

	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 10*time.Second)
	if err != nil {
		return "", "", fmt.Errorf("key generation command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return "", "", fmt.Errorf("key generation failed: %s", errMsg)
	}

	result, _ := response.Data["result"].(map[string]interface{})
	if result == nil {
		return "", "", fmt.Errorf("no key data in response")
	}

	privKey, _ := result["private_key"].(string)
	pubKey, _ := result["public_key"].(string)
	if privKey == "" || pubKey == "" {
		return "", "", fmt.Errorf("empty keys in response")
	}

	return privKey, pubKey, nil
}

func (h *SiteToSiteWizardHandler) deployInterface(ctx context.Context, agent *AgentConnection, req InterfaceCreateRequest, peerConfig string) (int, error) {
	// Build WireGuard config with role/mode awareness
	configContent, err := h.gateway.buildWireGuardConfigWithRoleMode(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("config generation failed: %w", err)
	}

	// Append the [Peer] block so the peer is PERSISTED in the interface .conf.
	// The agent reconciles the live interface against its config file, so a peer
	// added only via `wg set` is dropped on the next sync and never handshakes.
	// This mirrors how shielded-client peers are deployed (peer in the config).
	if peerConfig != "" {
		if !strings.HasSuffix(configContent, "\n") {
			configContent += "\n"
		}
		configContent += "\n" + peerConfig
	}

	// Send to agent
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "update_wireguard_config",
			"arguments": map[string]interface{}{
				"interface":           req.InterfaceName,
				"config":              configContent,
				"obfuscation_enabled": req.ObfuscationEnabled,
			},
		},
		RequestID: fmt.Sprintf("deploy-iface-%s-%d", req.InterfaceName, time.Now().UnixNano()),
	}

	// 90s (not 30s): a routing-interface deploy on a slow/new agent can apply the
	// config and complete the handshake but take >30s to return its response,
	// which falsely failed the link even though the tunnel was up. The deploy runs
	// in a background goroutine, so a longer timeout does not block the UI.
	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 90*time.Second)
	if err != nil {
		return 0, fmt.Errorf("deploy command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return 0, fmt.Errorf("agent deploy failed: %s", errMsg)
	}

	// Encrypt private key for DB storage
	encryptedKey := req.PrivateKey
	if h.gateway.agentKeyManager != nil {
		if encrypted, err := h.gateway.agentKeyManager.EncryptKey(req.PrivateKey); err == nil {
			encryptedKey = encrypted
		}
	}

	// Upsert to database
	iface := &WireGuardInterface{
		AgentID:       req.AgentID,
		InterfaceName: req.InterfaceName,
		InterfaceType: "wireguard",
		InterfaceRole: "routing",
		InterfaceMode: "server",
		ListenPort:    req.ListenPort,
		Address:       strings.Join(req.Address, ","),
		PrivateKey:    encryptedKey,
		PublicKey:     req.PublicKey,
		Status:        "active",
	}

	result, err := h.gateway.dbManager.UpsertWireGuardInterface(iface)
	if err != nil {
		return 0, fmt.Errorf("DB upsert failed: %w", err)
	}

	return result.ID, nil
}

func (h *SiteToSiteWizardHandler) addPeerOnAgent(agent *AgentConnection, ifaceName, pubKey, endpoint, allowedIPs string, keepalive int, interfaceID int, peerName string) error {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "add_wireguard_peer",
			"arguments": map[string]interface{}{
				"interface":            ifaceName,
				"public_key":           pubKey,
				"endpoint":             endpoint,
				"allowed_ips":          allowedIPs,
				"persistent_keepalive": fmt.Sprintf("%d", keepalive),
			},
		},
		RequestID: fmt.Sprintf("add-peer-%s-%d", ifaceName, time.Now().UnixNano()),
	}

	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		return fmt.Errorf("add peer command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return fmt.Errorf("agent add peer failed: %s", errMsg)
	}

	// Insert/update the peer in the database, then prune any superseded routing
	// peers on this interface. A re-deploy/edit regenerates the WireGuard keys,
	// so the new peer has a new public key; without pruning, the old (now dead)
	// peer rows accumulate on the interface and pollute the UI. The agent's
	// config-file reconciliation already drops them on its side -- this keeps the
	// DB consistent with it.
	s2sRepo := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	if peerName == "" {
		peerName = "Site-to-Site Peer"
	}
	if err = s2sRepo.UpsertS2SPeer(context.Background(), interfaceID, pubKey, peerName, endpoint, allowedIPs, keepalive); err != nil {
		logger.Info("[S2S Wizard] Warning: DB peer insert failed (non-critical, sync will fix): %v", err)
	}
	if n, perr := s2sRepo.PruneStaleS2SPeers(context.Background(), interfaceID, pubKey); perr != nil {
		logger.Info("[S2S Wizard] Warning: pruning stale S2S peers on interface %d failed: %v", interfaceID, perr)
	} else if n > 0 {
		logger.Info("[S2S Wizard] Pruned %d superseded S2S peer(s) on interface %d", n, interfaceID)
	}

	return nil
}

// s2sPeerName builds a human-readable name for a site-to-site routing peer from
// the link name and the remote agent it connects to, e.g. "DC1-DC2 -> nbg".
// Falls back gracefully when either part is empty.
func s2sPeerName(linkName, remoteAgentID string) string {
	remote := strings.TrimPrefix(remoteAgentID, "agent-privycs-")
	remote = strings.TrimPrefix(remote, "agent-")
	switch {
	case linkName != "" && remote != "":
		return fmt.Sprintf("%s → %s", linkName, remote)
	case linkName != "":
		return linkName
	case remote != "":
		return "S2S → " + remote
	default:
		return "Site-to-Site Peer"
	}
}

func sanitizeInterfaceName(name string) string {
	// Linux interface names max 15 chars, only alphanumeric + underscore
	sanitized := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, name)
	if len(sanitized) > 12 {
		sanitized = sanitized[:12]
	}
	return "wg_" + sanitized
}

// --- List Links ---

func (h *SiteToSiteWizardHandler) handleListLinks(w http.ResponseWriter, r *http.Request) {
	rows, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).ListLinksRows(r.Context())
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query links: "+err.Error())
		return
	}
	defer rows.Close()

	splitCSV := func(s string) []string {
		out := []string{}
		for _, p := range strings.Split(s, ",") {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		return out
	}

	// Per-link live stats from the WireGuard peer(s) on the link's interface:
	// real latency (ms) and cumulative transfer (rx/tx). The topology + links UI
	// uses these instead of placeholders.
	type linkStat struct {
		latency       float64
		rxBytes       int64
		txBytes       int64
		peerConnected bool
	}
	statsByLink := map[string]linkStat{}
	if statRows, statErr := h.gateway.connectionPool.GetDB().QueryContext(r.Context(), `
		SELECT l.id::text,
		       COALESCE(MAX(p.latency_ms), 0),
		       COALESCE(SUM(p.rx_bytes), 0),
		       COALESCE(SUM(p.tx_bytes), 0),
		       COALESCE(BOOL_OR(p.is_connected), false)
		FROM site_to_site_links l
		JOIN wireguard_peers p ON p.interface_id = l.site_a_interface_id
		GROUP BY l.id`); statErr == nil {
		defer statRows.Close()
		for statRows.Next() {
			var lid string
			var st linkStat
			if statRows.Scan(&lid, &st.latency, &st.rxBytes, &st.txBytes, &st.peerConnected) == nil {
				statsByLink[lid] = st
			}
		}
	}

	var links []map[string]interface{}
	for rows.Next() {
		var id, linkName, aAgent, aSubnet, aLAN, bAgent, bSubnet, bLAN, status, errMsg, createdAt, aHost, bHost, serverSide string
		var transitSubnet sql.NullString
		if err := rows.Scan(&id, &linkName, &aAgent, &aSubnet, &aLAN, &bAgent, &bSubnet, &bLAN, &status, &errMsg, &createdAt, &aHost, &bHost, &transitSubnet, &serverSide); err != nil {
			continue
		}
		linkMap := map[string]interface{}{
			"id":                  id,
			"link_name":           linkName,
			"site_a_agent_id":     aAgent,
			"site_a_hostname":     aHost,
			"site_a_subnet":       aSubnet,
			"site_a_lan_networks": splitCSV(aLAN),
			"site_b_agent_id":     bAgent,
			"site_b_hostname":     bHost,
			"site_b_subnet":       bSubnet,
			"site_b_lan_networks": splitCSV(bLAN),
			"transit_subnet":      transitSubnet.String,
			"server_side":         serverSide,
			"status":              status,
			"error_message":       errMsg,
			"created_at":          createdAt,
		}
		if st, ok := statsByLink[id]; ok {
			linkMap["latency_ms"] = st.latency
			linkMap["rx_bytes"] = st.rxBytes
			linkMap["tx_bytes"] = st.txBytes
			linkMap["peer_connected"] = st.peerConnected
		}
		links = append(links, linkMap)
	}
	if links == nil {
		links = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"links":   links,
	})
}

// --- Get Link ---

func (h *SiteToSiteWizardHandler) handleGetLink(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]

	var linkName, aAgent, aSubnet, bAgent, bSubnet, status, errMsg, createdAt string
	var aIfaceID, bIfaceID sql.NullInt64
	var transitSubnet sql.NullString
	err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).GetLinkRow(r.Context(), linkID).Scan(
		&linkName, &aAgent, &aSubnet, &aIfaceID, &bAgent, &bSubnet, &bIfaceID, &status, &errMsg, &createdAt, &transitSubnet)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Link not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get link: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"link": map[string]interface{}{
			"id":                  linkID,
			"link_name":           linkName,
			"site_a_agent_id":     aAgent,
			"site_a_subnet":       aSubnet,
			"site_a_interface_id": aIfaceID.Int64,
			"site_b_agent_id":     bAgent,
			"site_b_subnet":       bSubnet,
			"site_b_interface_id": bIfaceID.Int64,
			"transit_subnet":      transitSubnet.String,
			"status":              status,
			"error_message":       errMsg,
			"created_at":          createdAt,
		},
	})
}

// --- Update / Edit Link ---

// handleUpdateLink re-deploys an existing site-to-site link with edited subnets,
// LAN networks and/or link name. The transit /30 is NOT reallocated: the stored
// transit_subnet is re-used so the tunnel link IPs stay stable. The interface
// name also stays as originally created (a rename is out of scope); only the
// interface config and peer AllowedIPs are updated.
func (h *SiteToSiteWizardHandler) handleUpdateLink(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]
	ctx := r.Context()

	var req quickLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if req.SiteA.Subnet == "" || req.SiteB.Subnet == "" {
		h.sendError(w, http.StatusBadRequest, "Both tunnel addresses are required (e.g. 10.100.50.254/24)")
		return
	}
	if _, err := validateTunnelAddresses(req.SiteA.Subnet, req.SiteB.Subnet); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ServerSide != "a" && req.ServerSide != "b" {
		req.ServerSide = "a"
	}
	if req.PersistentKeepalive <= 0 {
		req.PersistentKeepalive = 25
	}
	if req.MTU <= 0 {
		req.MTU = 1420
	}

	db := h.gateway.connectionPool.GetDB()
	s2s := repository.NewSiteToSiteSQL(db)

	// Load existing link context: agents, interface IDs, original name, transit.
	var aAgent, bAgent, origLinkName, transitSubnet string
	var aIfaceID, bIfaceID sql.NullInt64
	err := s2s.GetLinkEditContextRow(ctx, linkID).Scan(
		&aAgent, &aIfaceID, &bAgent, &bIfaceID, &origLinkName, &transitSubnet)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Link not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to load link: "+err.Error())
		return
	}

	if req.LinkName == "" {
		req.LinkName = origLinkName
	}

	// Re-use the LIVE interface name from the actually-deployed interface (by id)
	// rather than re-deriving it from the link name. A link rename must NOT change
	// the WireGuard interface name: deriving it from a renamed link produced a
	// differently-named interface (e.g. "FSN - HEL" -> wg_FSN___HEL, later renamed
	// "DC1-DC3" -> wg_DC1_DC3) that collided with the old interface's routes on
	// re-deploy ("RTNETLINK answers: File exists"). Fall back to the link-derived
	// name only if the interface row can't be read.
	ifaceName := sanitizeInterfaceName(origLinkName)
	if aIfaceID.Valid {
		if liveName, nerr := s2s.GetInterfaceNameByID(ctx, int(aIfaceID.Int64)); nerr == nil && liveName != "" {
			ifaceName = liveName
		}
	}

	// Tunnel addresses + server/client role come from the request now
	// (redeployLink parses them); the stored transit network is informational.
	_ = transitSubnet

	// Both agents must be connected.
	h.gateway.agentsMutex.RLock()
	agentA, existsA := h.gateway.agents[aAgent]
	agentB, existsB := h.gateway.agents[bAgent]
	h.gateway.agentsMutex.RUnlock()
	if !existsA || agentA == nil {
		h.sendError(w, http.StatusBadRequest, "Site A agent not connected: "+aAgent)
		return
	}
	if !existsB || agentB == nil {
		h.sendError(w, http.StatusBadRequest, "Site B agent not connected: "+bAgent)
		return
	}
	if !aIfaceID.Valid || !bIfaceID.Valid {
		h.sendError(w, http.StatusBadRequest, "Link interfaces not fully deployed; cannot edit (re-create the link)")
		return
	}

	// Re-deploy asynchronously (peers only -- existing keys/ports preserved) and
	// return the updated link immediately.
	go h.redeployLink(linkID, ifaceName, aAgent, bAgent, agentA, agentB, int(aIfaceID.Int64), int(bIfaceID.Int64), req)

	// Persist the edited values immediately so a follow-up GET reflects them.
	if err := s2s.UpdateLinkFields(ctx, linkID, req.LinkName,
		req.SiteA.Subnet, strings.Join(req.SiteA.LANNetworks, ","),
		req.SiteB.Subnet, strings.Join(req.SiteB.LANNetworks, ","), req.ServerSide); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to persist link fields: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Site-to-site link update started",
		"link": map[string]interface{}{
			"id":                  linkID,
			"link_name":           req.LinkName,
			"site_a_agent_id":     aAgent,
			"site_a_subnet":       req.SiteA.Subnet,
			"site_a_lan_networks": req.SiteA.LANNetworks,
			"site_a_interface_id": aIfaceID.Int64,
			"site_b_agent_id":     bAgent,
			"site_b_subnet":       req.SiteB.Subnet,
			"site_b_lan_networks": req.SiteB.LANNetworks,
			"site_b_interface_id": bIfaceID.Int64,
			"transit_subnet":      transitSubnet,
			"status":              "deploying",
		},
	})
}

// loadInterfaceDeployInfo returns a WireGuard interface's existing (decrypted)
// private key, public key and listen port -- used on edit to RE-DEPLOY the
// interface config (with the peer) using the SAME keys, so the peer persists in
// the .conf and the tunnel stays up. Regenerating keys would orphan the peer.
func (h *SiteToSiteWizardHandler) loadInterfaceDeployInfo(ctx context.Context, interfaceID int) (privKey, pubKey string, port int, err error) {
	var encPriv string
	err = repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).
		GetInterfacePeerInfoRow(ctx, interfaceID).Scan(&encPriv, &pubKey, &port)
	if err != nil {
		return "", "", 0, err
	}
	privKey = encPriv
	if h.gateway.agentKeyManager != nil {
		if dec, derr := h.gateway.agentKeyManager.decryptKey(encPriv); derr == nil {
			privKey = dec
		}
	}
	return privKey, pubKey, port, nil
}

// redeployLink re-deploys both sides of an edited link (the routed subnets/LANs
// changed) via deployLinkSide, reusing the EXISTING interface keys + ports so the
// peer is PERSISTED in the .conf (a wg-set-only peer is dropped by the agent's
// config-file sync and never connects). The transit /32s are unchanged.
func (h *SiteToSiteWizardHandler) redeployLink(linkID, ifaceName, aAgentID, bAgentID string, agentA, agentB *AgentConnection, ifaceIDA, ifaceIDB int, req quickLinkRequest) {
	ctx := context.Background()
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	updateStatus := func(status, errMsg string) { _ = s2s.UpdateLinkStatus(ctx, status, errMsg, linkID) }

	updateStatus("deploying", "")

	endpointA := h.detectEndpoint(aAgentID)
	endpointB := h.detectEndpoint(bAgentID)
	if endpointA == "" || endpointB == "" {
		updateStatus("error", "Failed to detect public IP for one or both agents")
		return
	}
	portA := h.findAvailablePort(aAgentID)
	portB := h.findAvailablePort(bAgentID)

	// Regenerate fresh keypairs and re-run the (proven) create path. Keys are
	// re-exchanged -> a brief re-handshake on edit, but reliable: it avoids
	// round-tripping the stored encrypted interface key, and deployLinkSide
	// persists the peer in the .conf.
	privKeyA, pubKeyA, err := h.generateKeysOnAgent(agentA)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate keys on Site A: %v", err))
		return
	}
	privKeyB, pubKeyB, err := h.generateKeysOnAgent(agentB)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate keys on Site B: %v", err))
		return
	}

	// Tunnel addresses come from the (edited) request; derive each side's /32 + role.
	addrA, errA := netip.ParsePrefix(strings.TrimSpace(req.SiteA.Subnet))
	addrB, errB := netip.ParsePrefix(strings.TrimSpace(req.SiteB.Subnet))
	if errA != nil || errB != nil {
		updateStatus("error", fmt.Sprintf("Invalid tunnel address (A=%q B=%q)", req.SiteA.Subnet, req.SiteB.Subnet))
		return
	}
	peerAIP := addrA.Addr().String() + "/32"
	peerBIP := addrB.Addr().String() + "/32"
	aIsServer := req.ServerSide == "a"

	if _, err := h.deployLinkSide(ctx, linkSideParams{
		localAgent: agentA, localAgentID: aAgentID, ifaceName: ifaceName, listenPort: portA,
		localPrivKey: privKeyA, localPubKey: pubKeyA, localTransitIP: req.SiteA.Subnet, mtu: req.MTU, linkName: req.LinkName,
		peerPubKey: pubKeyB, peerEndpoint: fmt.Sprintf("%s:%d", endpointB, portB), peerTransitIP: peerBIP,
		peerLANNetworks: req.SiteB.LANNetworks, keepalive: req.PersistentKeepalive, isServer: aIsServer,
	}); err != nil {
		updateStatus("error", fmt.Sprintf("Failed to re-deploy Site A: %v", err))
		return
	}

	if _, err := h.deployLinkSide(ctx, linkSideParams{
		localAgent: agentB, localAgentID: bAgentID, ifaceName: ifaceName, listenPort: portB,
		localPrivKey: privKeyB, localPubKey: pubKeyB, localTransitIP: req.SiteB.Subnet, mtu: req.MTU, linkName: req.LinkName,
		peerPubKey: pubKeyA, peerEndpoint: fmt.Sprintf("%s:%d", endpointA, portA), peerTransitIP: peerAIP,
		peerLANNetworks: req.SiteA.LANNetworks, keepalive: req.PersistentKeepalive, isServer: !aIsServer,
	}); err != nil {
		updateStatus("error", fmt.Sprintf("Failed to re-deploy Site B: %v", err))
		return
	}

	h.finalizeLinkStatus(ctx, linkID, ifaceIDA, pubKeyB, ifaceIDB, pubKeyA)
	h.broadcastS2SCount(ctx)

	logger.Info("[S2S Wizard] Link %s re-deployed (edit): %s <-> %s", req.LinkName, aAgentID, bAgentID)
}

// --- Delete Link ---

func (h *SiteToSiteWizardHandler) handleDeleteLink(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]
	db := h.gateway.connectionPool.GetDB()

	// Get link details for cleanup
	var aAgent, bAgent, ifaceName string
	var aIfaceID, bIfaceID sql.NullInt64
	err := repository.NewSiteToSiteSQL(db).GetLinkForDeleteRow(r.Context(), linkID).Scan(
		&aAgent, &bAgent, &aIfaceID, &bIfaceID, &ifaceName)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Link not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get link: "+err.Error())
		return
	}

	sanitizedName := sanitizeInterfaceName(ifaceName)

	// Delete interfaces on both agents
	h.gateway.agentsMutex.RLock()
	agentA := h.gateway.agents[aAgent]
	agentB := h.gateway.agents[bAgent]
	h.gateway.agentsMutex.RUnlock()

	if agentA != nil {
		h.deleteInterfaceOnAgent(agentA, sanitizedName)
	}
	if agentB != nil {
		h.deleteInterfaceOnAgent(agentB, sanitizedName)
	}

	// Clean up database
	if aIfaceID.Valid {
		wgRepo := repository.NewWireGuardSQL(db)
		_ = wgRepo.DeletePeersByInterfaceID(r.Context(), int(aIfaceID.Int64))
		_ = wgRepo.DeleteInterface(r.Context(), int(aIfaceID.Int64))
	}
	if bIfaceID.Valid {
		wgRepo := repository.NewWireGuardSQL(db)
		_ = wgRepo.DeletePeersByInterfaceID(r.Context(), int(bIfaceID.Int64))
		_ = wgRepo.DeleteInterface(r.Context(), int(bIfaceID.Int64))
	}

	// Mark link as deleted
	_ = repository.NewSiteToSiteSQL(db).MarkLinkDeleted(r.Context(), linkID)

	// Broadcast the updated active-link count to the frontend.
	h.broadcastS2SCount(r.Context())

	logger.Info("[S2S Wizard] Link %s deleted", linkID)
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Site-to-site link deleted",
	})
}

func (h *SiteToSiteWizardHandler) deleteInterfaceOnAgent(agent *AgentConnection, ifaceName string) {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "delete_wireguard_interface",
			"arguments": map[string]interface{}{
				"interface": ifaceName,
			},
		},
		RequestID: fmt.Sprintf("del-iface-%s-%d", ifaceName, time.Now().UnixNano()),
	}
	if _, err := h.gateway.sendCommandWithTimeout(agent, msg, 15*time.Second); err != nil {
		logger.Info("[S2S Wizard] Warning: Failed to delete interface %s on agent %s: %v", ifaceName, agent.ID, err)
	}
}

// --- Available Agents ---

func (h *SiteToSiteWizardHandler) handleAvailableAgents(w http.ResponseWriter, r *http.Request) {
	h.gateway.agentsMutex.RLock()
	defer h.gateway.agentsMutex.RUnlock()

	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	var agents []map[string]interface{}

	for id, agent := range h.gateway.agents {
		if agent == nil {
			continue
		}
		hostname, publicIP, _ := s2s.GetAgentHostnameAndIP(r.Context(), id)

		agents = append(agents, map[string]interface{}{
			"agent_id":  id,
			"hostname":  hostname,
			"public_ip": publicIP,
			"connected": true,
		})
	}
	if agents == nil {
		agents = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"agents":  agents,
	})
}

// --- Suggest Subnet ---

func (h *SiteToSiteWizardHandler) handleSuggestSubnet(w http.ResponseWriter, r *http.Request) {
	// Find used subnets
	rows, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).ListInterfaceAddressesRows(r.Context())
	if err != nil {
		h.sendJSON(w, http.StatusOK, map[string]interface{}{"success": true, "subnet": "10.100.50.0/24"})
		return
	}
	defer rows.Close()

	usedThirdOctets := make(map[int]bool)
	for rows.Next() {
		var addr string
		if err := rows.Scan(&addr); err == nil {
			// Parse "10.100.X.0/24" to extract X
			parts := strings.Split(strings.Split(addr, "/")[0], ".")
			if len(parts) >= 3 && parts[0] == "10" && parts[1] == "100" {
				var octet int
				if _, err := fmt.Sscanf(parts[2], "%d", &octet); err == nil {
					usedThirdOctets[octet] = true
				}
			}
		}
	}

	// Find next available in 10.100.x.0/24 range
	for i := 50; i < 250; i++ {
		if !usedThirdOctets[i] {
			h.sendJSON(w, http.StatusOK, map[string]interface{}{
				"success": true,
				"subnet":  fmt.Sprintf("10.100.%d.0/24", i),
			})
			return
		}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"subnet":  "10.100.50.0/24",
	})
}
