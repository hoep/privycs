package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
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
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	var req ConnectEnrollmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"invalid request body"}`, nil)
		return
	}

	if req.Token == "" {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"token is required"}`, nil)
		return
	}

	// 1. Validate and consume token
	token, err := g.ValidateAndConsumeConnectToken(ctx, req.Token)
	if err != nil {
		logger.Warning("Connect enrollment failed: %v", err)
		respondWithError(w, http.StatusForbidden, fmt.Sprintf(`{"success":false,"error":"%s"}`, err.Error()), nil)
		return
	}

	logger.Info("Connect enrollment: token valid for interface %d (%s), hostname=%s", token.InterfaceID, token.InterfaceName, req.Hostname)

	// 2. Get interface details (agent_id, address, listen_port, server public key)
	db := g.dbManager.GetDB()
	enrollRepo := repository.NewConnectEnrollmentSQL(db)
	var agentID, ifaceName, address, serverPublicKey string
	var listenPort int
	err = enrollRepo.GetInterfaceForEnrollmentRow(ctx, token.InterfaceID).
		Scan(&agentID, &ifaceName, &address, &listenPort, &serverPublicKey)
	if err != nil {
		logger.Error("Connect enrollment: interface %d not found: %v", token.InterfaceID, err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"interface not found"}`, nil)
		return
	}

	// 3. Allocate next free IP
	nextIP, err := g.allocateNextPeerIP(ctx, token.InterfaceID, address)
	if err != nil {
		logger.Error("Connect enrollment: IP allocation failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to allocate IP address"}`, nil)
		return
	}

	// 4. Generate WireGuard keypair via agent
	privateKey, publicKey, presharedKey, err := g.GenerateWireGuardKeypair(agentID)
	if err != nil {
		// Fallback: generate locally on gateway
		logger.Warning("Connect enrollment: agent keygen failed, generating locally: %v", err)
		privateKey, err = generateWireGuardPrivateKey()
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to generate keys"}`, nil)
			return
		}
		publicKey, err = deriveWireGuardPublicKey(privateKey)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to derive public key"}`, nil)
			return
		}
		presharedKey, err = generateWireGuardPresharedKey()
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to generate preshared key"}`, nil)
			return
		}
	}

	// 5. Encrypt keys for storage
	privateKeyEncrypted, err := encryptWithAgentKey(g.agentKeyManager, agentID, privateKey)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to encrypt keys"}`, nil)
		return
	}
	presharedKeyEncrypted, err := encryptWithAgentKey(g.agentKeyManager, agentID, presharedKey)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to encrypt keys"}`, nil)
		return
	}

	// 6. Determine peer name and allowed IPs
	peerName := fmt.Sprintf("connect-%s", services.SanitizeAgentID(req.Hostname))
	allowedIPs := nextIP // e.g. "10.100.110.5/32"
	// Router mode: append the advertised downstream subnet(s) so WireGuard
	// crypto-routing sends that LAN's traffic to this peer (route-only).
	serverAllowedIPs := routerModeServerAllowedIPs(allowedIPs, token)

	// 7. Insert peer into database
	var peerID int
	err = enrollRepo.InsertEnrollmentPeerRow(ctx,
		token.InterfaceID, publicKey, peerName, presharedKeyEncrypted,
		serverAllowedIPs, 25, token.PeerType,
		privateKeyEncrypted, "aes-256-gcm").Scan(&peerID)
	if err != nil {
		logger.Error("Connect enrollment: failed to create peer: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to create peer"}`, nil)
		return
	}

	logger.Info("Connect enrollment: peer %d created (name=%s, ip=%s, interface=%s)", peerID, peerName, allowedIPs, ifaceName)

	// 7b. Set server_networks, country_code, connected_ip from enrollment context
	clientIP := getClientIP(r)
	// Strip port from IP if present (e.g., "1.2.3.4:12345" -> "1.2.3.4")
	if host, _, err := net.SplitHostPort(clientIP); err == nil {
		clientIP = host
	}
	if clientIP != "" || token.ServerNetworks != "" {
		_ = enrollRepo.SetPeerEnrollmentContext(ctx, clientIP, token.ServerNetworks, peerID)

		// GeoIP lookup for country flag (v1)
		if clientIP != "" {
			go func(ip string, pid int) {
				geo := NewGeoIPLookup()
				info := geo.Lookup(ip)
				if info != nil && info.CountryCode != "" {
					_ = repository.NewWireGuardSQL(db).SetPeerCountryCode(r.Context(), pid, info.CountryCode)
					logger.Info("Connect enrollment: peer %d geo: %s (%s)", pid, info.CountryCode, ip)
				}
			}(clientIP, peerID)
		}
	}

	// 8. Add peer to running WireGuard interface via agent.
	// Use peer.add (not add_wireguard_peer) so the peer is written to the
	// config file on disk and survives agent restarts. add_wireguard_peer only
	// calls "wg set" which is runtime-only and doesn't persist.
	// obfuscation_enabled tells the agent whether to use /etc/amnezia/
	// amneziawg/ + awg syncconf or /etc/wireguard/ + wg syncconf.
	// Router mode: mark the peer as infrastructure (user_id='system') and record
	// the advertised subnets in peer_networks so the ACL grants the LAN.
	g.finalizeRouterModePeer(ctx, peerID, token)
	g.applyConnectTokenOwner(ctx, peerID, token)

	parentObfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, token.InterfaceID)
	addPeerArgs := map[string]interface{}{
		"interface_name":       ifaceName,
		"public_key":           publicKey,
		"wg_interface_ip":      bareTunnelIPs(allowedIPs),
		"allowed_ips":          []string{serverAllowedIPs},
		"preshared_key":        presharedKey,
		"persistent_keepalive": 25,
		"obfuscation_enabled":  parentObfEnabled,
	}
	// Mark the row as on the interface BEFORE dispatching: a delete reads the
	// flag, and a row left at the INSERT default false was treated as orphaned
	// and dropped without removing the device from the interface.
	if flagErr := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetPeerInConfigFile(ctx, peerID, true); flagErr != nil {
		logger.Error("Connect enrollment: peer %d in_config_file=true failed: %v - the next WireGuard sync corrects it", peerID, flagErr)
	}
	_, err = g.SendCommandAndWait(agentID, "peer.add", addPeerArgs, 30*time.Second)
	if err != nil {
		logger.Warning("Connect enrollment: failed to add peer to running interface (peer saved in DB): %v", err)
	}

	// 8b. Auto-create overlay routing if interface is overlay_clients (Shield).
	// This triggers the same auto-routing that peer_connected would, but at
	// enrollment time so routing is active before the client even connects.
	// Use background context: the HTTP request context gets cancelled after response,
	// which would abort the DB queries in the goroutine.
	bgCtx := r.Context()
	go g.autoCreateWireGuardRoutingRule(bgCtx, agentID, peerID, peerName, token.InterfaceID, "")

	// 9. Create client JWT credentials for reconnect/refresh
	jwtSecret, err := g.CreateConnectClientCredential(ctx, peerID, req.Hostname, req.OS, req.Arch, &token.ID)
	if err != nil {
		logger.Error("Connect enrollment: failed to create client credentials: %v", err)
		// Non-fatal: enrollment succeeded, client just can't auto-refresh
	}

	// 10. Issue JWT for this client
	connectJWT := ""
	if jwtSecret != "" {
		connectJWT, _ = services.IssueConnectJWT(peerID, agentID, jwtSecret)
	}

	// 11. Determine server endpoint and DNS
	serverEndpoint := g.resolveServerEndpoint(ctx, agentID, r)
	dns := g.resolveDNS(ctx, agentID, token.DNSOverride)

	// 12. Determine AllowedIPs for client config
	clientAllowedIPs := "0.0.0.0/0, ::/0" // Full tunnel default
	if token.TunnelType == "split" && token.ServerNetworks != "" {
		clientAllowedIPs = token.ServerNetworks
	}
	// Router mode overrides this: the router routes only the VPN subnet(s) into
	// the tunnel (return path), never a default route.
	clientAllowedIPs, routerCfg := routerModeClientConfig(token, address, clientAllowedIPs)
	// Subtract excluded networks so enrolled clients match the download paths.
	clientAllowedIPs, err = g.computeWGAllowedIPsWithExclusions(ctx, strconv.Itoa(peerID), "", clientAllowedIPs)
	if err != nil {
		logger.Error("Connect enrollment: %v (enrollment aborted)", err)
		respondWithError(w, http.StatusInternalServerError, "Cannot read the excluded networks", nil)
		return
	}

	// 13. Build NAT traversal info
	natInfo := g.buildNATTraversalInfo(ctx, agentID, strconv.Itoa(peerID), serverEndpoint)

	// AmneziaWG: resolve merged Jc/Jmin/Jmax/S/H/I lines (per-peer override
	// on top of interface defaults). Empty for vanilla-WG interfaces so the
	// generated .conf stays byte-identical to pre-AWG output.
	awgLines := g.resolveAWGObfuscationLines(ctx, token.InterfaceID, peerID)

	// 14. Build response
	resp := ConnectEnrollmentResponse{
		Success: true,
		PeerID:  peerID,
		AgentID: agentID,
		Config: ConnectWireGuardConfig{
			Interface: ConnectInterfaceConfig{
				PrivateKey:  privateKey,
				Address:     nextIP, // dual-stack-safe: nextIP already carries /32 (v4) and /128 (v6) per part
				DNS:         dns,
				Obfuscation: awgLines,
			},
			Peer: ConnectPeerConfig{
				PublicKey:           serverPublicKey,
				PresharedKey:        presharedKey,
				Endpoint:            fmt.Sprintf("%s:%d", serverEndpoint, listenPort),
				AllowedIPs:          clientAllowedIPs,
				PersistentKeepalive: 25,
			},
		},
		NATInfo:  natInfo,
		JWTToken: connectJWT,
		Router:   routerCfg,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// #nosec G117 -- enrollment intentionally returns the connect token to the enrolling client
	_ = json.NewEncoder(w).Encode(resp)

	logger.Info("Connect enrollment complete: peer=%d hostname=%s endpoint=%s:%d", peerID, req.Hostname, serverEndpoint, listenPort)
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
		respondWithError(w, http.StatusUnauthorized, fmt.Sprintf(`{"error":"%s"}`, err.Error()), nil)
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

	// Get all used IPs. The repo distinguishes query-failure (nil slice +
	// err) from partial-read (non-nil slice + err) so the WOULD-500[P1-5]
	// marker below can fire only on partial-read.
	allAllowedIPs, allowedErr := repository.NewWireGuardSQL(db).ListInterfaceAllowedIPs(ctx, interfaceID)
	if allowedErr != nil && allAllowedIPs == nil {
		return "", allowedErr
	}

	usedIPs := make(map[string]bool)
	for _, allowedIPs := range allAllowedIPs {
		for _, ip := range strings.Split(allowedIPs, ",") {
			ip = strings.TrimSpace(ip)
			if ip != "" && !strings.Contains(ip, ":") {
				usedIPs[strings.Split(ip, "/")[0]] = true
			}
		}
	}

	// Production-readiness finding P1-5 (Iteration 3 Phase A, log-only):
	// A partial-read error during iteration would cause findNextFreeIPv4
	// to pick an address that is actually in use by a peer we failed to
	// enumerate, producing a subtle IP collision during enrollment. The
	// WOULD-500 marker observes whether the repo's rows.Err() ever fires;
	// Phase B will promote to a hard error return.
	if allowedErr != nil {
		logger.Warning("WOULD-500[P1-5]: enrollment IP scan rows.Err()=%v after scanning %d used IPs — Phase A observation",
			allowedErr, len(usedIPs))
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
		usedIPv6 := make(map[string]bool)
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
