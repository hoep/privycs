package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// CONNECT CLIENT ENROLLMENT API
// ============================================================================
// Provides one-command enrollment for privycs-connect clients.
// Flow: Admin creates token -> User runs "privycs-connect enroll <token>"
// -> Gateway auto-provisions peer, returns full config + JWT for reconnect.

// HandleCreateConnectEnrollmentToken creates a new enrollment token
// POST /api/v1/connect/enrollment-tokens
func (g *Gateway) HandleCreateConnectEnrollmentToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		Label          string `json:"label"`
		InterfaceID    int    `json:"interface_id"`
		PeerType       string `json:"peer_type"`
		TunnelType     string `json:"tunnel_type"`
		ServerNetworks string `json:"server_networks"`
		DNSOverride    string `json:"dns_override"`
		ExpiresInHours int    `json:"expires_in_hours"`
		MaxUses        int    `json:"max_uses"`
		// Router mode (route-only VPN router advertising a downstream LAN).
		RouterMode       bool   `json:"router_mode"`
		AdvertisedRoutes string `json:"advertised_routes"`
		RouterNAT        bool   `json:"router_nat"`
		// UserID: optional owner of the enrolled devices (network access grants).
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if ve := services.ValidateConnectEnrollmentTokenCreate(req.Label, req.InterfaceID); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	// Router mode requires at least one valid advertised subnet (dual-stack CIDRs).
	req.AdvertisedRoutes = normalizeCIDRList(req.AdvertisedRoutes)
	if req.RouterMode {
		if err := validateAdvertisedRoutes(req.AdvertisedRoutes); err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
	} else {
		// Ignore stray router fields when the toggle is off.
		req.AdvertisedRoutes = ""
		req.RouterNAT = false
	}

	req.UserID = strings.TrimSpace(req.UserID)
	if req.UserID != "" && !g.connectTokenUserExists(ctx, req.UserID) {
		respondWithError(w, http.StatusBadRequest, "Unknown user", nil)
		return
	}

	req.PeerType, req.TunnelType, req.ExpiresInHours, req.MaxUses =
		services.DefaultConnectEnrollmentTokenFields(req.PeerType, req.TunnelType, req.ExpiresInHours, req.MaxUses)

	req.ServerNetworks = normalizeCIDRList(req.ServerNetworks)
	req.DNSOverride = normalizeCIDRList(req.DNSOverride)
	if msg := validateConnectTokenTunnel(req.TunnelType, req.ServerNetworks, req.DNSOverride, req.RouterMode); msg != "" {
		respondWithError(w, http.StatusBadRequest, msg, nil)
		return
	}
	if !g.requireConnectTokenInterface(ctx, w, req.InterfaceID) {
		return
	}

	// Get user ID from context
	var createdBy *string
	if userID, ok := r.Context().Value(ctxKeyUserID).(string); ok && userID != "" {
		createdBy = &userID
	}

	token := &ConnectEnrollmentToken{
		Label:            req.Label,
		InterfaceID:      req.InterfaceID,
		PeerType:         req.PeerType,
		TunnelType:       req.TunnelType,
		ServerNetworks:   req.ServerNetworks,
		DNSOverride:      req.DNSOverride,
		ExpiresAt:        time.Now().Add(time.Duration(req.ExpiresInHours) * time.Hour),
		MaxUses:          req.MaxUses,
		CreatedBy:        createdBy,
		RouterMode:       req.RouterMode,
		AdvertisedRoutes: req.AdvertisedRoutes,
		RouterNAT:        req.RouterNAT,
		UserID:           req.UserID,
	}

	if err := g.CreateConnectEnrollmentToken(ctx, token); err != nil {
		logger.Error("Failed to create connect enrollment token: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create enrollment token", nil)
		return
	}

	logger.Info("Connect enrollment token created: label=%s interface=%d max_uses=%d", req.Label, req.InterfaceID, req.MaxUses)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(token)
}

// HandleGetConnectEnrollmentTokens lists enrollment tokens
// GET /api/v1/connect/enrollment-tokens?interface_id=123
func (g *Gateway) HandleGetConnectEnrollmentTokens(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	interfaceID := 0
	if idStr := r.URL.Query().Get("interface_id"); idStr != "" {
		interfaceID, _ = strconv.Atoi(idStr)
	}

	tokens, err := g.GetConnectEnrollmentTokens(ctx, interfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list enrollment tokens", nil)
		return
	}

	if tokens == nil {
		tokens = []ConnectEnrollmentToken{}
	}

	// A token is shown once, when it is created; the list carries only the
	// hint GetConnectEnrollmentTokens sets.

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tokens)
}

// HandleRevokeConnectEnrollmentToken revokes or permanently deletes a token
// DELETE /api/v1/connect/enrollment-tokens/{id}
// DELETE /api/v1/connect/enrollment-tokens/{id}?permanent=true
func (g *Gateway) HandleRevokeConnectEnrollmentToken(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	if id <= 0 {
		respondWithError(w, http.StatusBadRequest, "Invalid token ID", nil)
		return
	}

	if r.URL.Query().Get("permanent") == "true" {
		if err := g.DeleteConnectEnrollmentToken(r.Context(), id); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to delete token", nil)
			return
		}
	} else {
		if err := g.RevokeConnectEnrollmentToken(r.Context(), id); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to revoke token", nil)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleConnectEnroll processes enrollment from privycs-connect client
// POST /api/v1/connect/enroll (NO AUTH REQUIRED - token-based)
func (g *Gateway) HandleConnectEnroll(w http.ResponseWriter, r *http.Request) {
	var req ConnectEnrollmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondConnectError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Token == "" {
		respondConnectError(w, http.StatusBadRequest, "token is required")
		return
	}

	d, err := g.enrollConnectDevice(r, req.Token, req.Hostname, req.OS, req.Arch, nil)
	if err != nil {
		respondConnectEnrollFailure(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// #nosec G117 -- enrollment intentionally returns the connect token to the enrolling client
	_ = json.NewEncoder(w).Encode(ConnectEnrollmentResponse{
		Success:  true,
		PeerID:   d.peerID,
		AgentID:  d.agentID,
		Config:   *d.wireguard,
		NATInfo:  d.natInfo,
		JWTToken: d.jwt,
		Router:   d.router,
	})

	logger.Info("Connect enrollment complete: peer=%d hostname=%s endpoint=%s", d.peerID, req.Hostname, d.wireguard.Peer.Endpoint)
}

// HandleConnectRefresh refreshes NAT traversal credentials for an enrolled client
// GET /api/v1/connect/refresh (Auth: connect JWT)
func (g *Gateway) HandleConnectRefresh(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract and validate connect JWT from Authorization header
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		respondWithError(w, http.StatusUnauthorized, "missing authorization", nil)
		return
	}
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

	peerID, err := g.ValidateConnectClientJWT(ctx, tokenStr)
	if err != nil {
		respondConnectError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Get agent_id for this peer
	var agentID string
	err = repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).
		GetAgentIDByPeerRow(ctx, peerID).Scan(&agentID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "peer not found", nil)
		return
	}

	serverEndpoint := g.resolveServerEndpoint(ctx, agentID, r)
	natInfo := g.buildNATTraversalInfo(ctx, agentID, strconv.Itoa(peerID), serverEndpoint)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ConnectRefreshResponse{NATInfo: natInfo})
}

// ============================================================================
// Helper functions
// ============================================================================

// allocateNextPeerIP finds the next free IPv4 (and optionally IPv6) for a peer on an interface
func (g *Gateway) allocateNextPeerIP(ctx context.Context, interfaceID int, address string) (string, error) {
	db := g.dbManager.GetDB()

	// Parse interface address to get subnet
	addresses := strings.Split(address, ",")
	var interfaceIP string
	for _, addr := range addresses {
		addr = strings.TrimSpace(addr)
		if addr != "" && !strings.Contains(addr, ":") {
			interfaceIP = addr
			break
		}
	}
	if interfaceIP == "" {
		return "", fmt.Errorf("no IPv4 address configured on interface")
	}

	// Get all used IPs. An incomplete list is an error too: it would hand out
	// an address that is in use.
	allAllowedIPs, err := repository.NewWireGuardSQL(db).ListInterfaceAllowedIPs(ctx, interfaceID)
	if err != nil {
		return "", err
	}

	targets, err := portForwardTargets(ctx, db)
	if err != nil {
		return "", err
	}
	usedIPs := maps.Clone(targets)
	for _, allowedIPs := range allAllowedIPs {
		for _, ip := range strings.Split(allowedIPs, ",") {
			ip = strings.TrimSpace(ip)
			if ip != "" && !strings.Contains(ip, ":") {
				usedIPs[strings.Split(ip, "/")[0]] = true
			}
		}
	}

	nextIP := findNextFreeIPv4(interfaceIP, usedIPs)
	if nextIP == "" {
		return "", fmt.Errorf("no free IP addresses available in subnet")
	}

	// IPv6 dual-stack (additive): if the interface carries an IPv6 prefix in its
	// address field, allocate a matching v6 host and return it comma-appended.
	// v4-only interfaces are unaffected -- no v6 is appended, so existing clients
	// keep receiving a pure-v4 peer_address.
	var interfaceIPv6 string
	for _, addr := range addresses {
		addr = strings.TrimSpace(addr)
		if addr != "" && strings.Contains(addr, ":") {
			interfaceIPv6 = addr
			break
		}
	}
	if interfaceIPv6 != "" {
		usedIPv6 := maps.Clone(targets)
		for _, allowedIPs := range allAllowedIPs {
			for _, ip := range strings.Split(allowedIPs, ",") {
				ip = strings.TrimSpace(ip)
				if ip != "" && strings.Contains(ip, ":") {
					usedIPv6[strings.Split(ip, "/")[0]] = true
				}
			}
		}
		if nextV6 := findNextFreeIPv6(interfaceIPv6, usedIPv6); nextV6 != "" {
			nextIP = nextIP + ", " + nextV6
		}
	}

	return nextIP, nil
}

// bareTunnelIPs strips the CIDR mask from each comma-separated address while
// preserving dual-stack ordering, e.g. "10.0.0.5/32, fd00::5/128" -> "10.0.0.5,
// fd00::5". For a v4-only input it returns exactly the previous single-IP value,
// so existing behavior is unchanged.
func bareTunnelIPs(addrList string) string {
	parts := strings.Split(addrList, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, strings.Split(p, "/")[0])
	}
	return strings.Join(out, ", ")
}

// siteHasPublicAddress tells whether a site's public FQDN or IPv4 is set.
func (g *Gateway) siteHasPublicAddress(ctx context.Context, agentID string) bool {
	var fqdn, ipv4 string
	err := repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).
		GetAgentPublicEndpointRow(ctx, agentID).Scan(&fqdn, &ipv4)
	return err == nil && (fqdn != "" || ipv4 != "")
}

// resolveServerEndpoint determines the best endpoint for client config
func (g *Gateway) resolveServerEndpoint(ctx context.Context, agentID string, r *http.Request) string {
	var fqdn, ipv4 string
	_ = repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).
		GetAgentPublicEndpointRow(ctx, agentID).Scan(&fqdn, &ipv4)

	if fqdn != "" {
		return fqdn
	}
	if ipv4 != "" {
		return ipv4
	}
	// Fallback: use request host
	host := r.Host
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		host = host[:idx]
	}
	return host
}

// resolveDNS determines the DNS servers for client config
func (g *Gateway) resolveDNS(ctx context.Context, agentID, override string) string {
	if override != "" {
		return override
	}
	var primary, secondary string
	_ = repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).
		GetAgentDNSRow(ctx, agentID).Scan(&primary, &secondary)

	if primary != "" && secondary != "" {
		return primary + ", " + secondary
	}
	if primary != "" {
		return primary
	}
	return "1.1.1.1, 8.8.8.8"
}

// issueConnectJWT / extractPeerIDFromJWT / verifyConnectJWT moved to
// internal/gateway/services (connect_token_service.go).
