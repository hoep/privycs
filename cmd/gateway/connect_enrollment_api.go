package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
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
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Label == "" || req.InterfaceID <= 0 {
		respondWithError(w, http.StatusBadRequest, "label and interface_id are required", nil)
		return
	}

	if req.PeerType == "" {
		req.PeerType = "connect_client"
	}
	if req.TunnelType == "" {
		req.TunnelType = "full"
	}
	if req.ExpiresInHours <= 0 {
		req.ExpiresInHours = 24
	}
	if req.MaxUses <= 0 {
		req.MaxUses = 1
	}

	// Get user ID from context
	var createdBy *string
	if userID, ok := r.Context().Value("user_id").(string); ok && userID != "" {
		createdBy = &userID
	}

	token := &ConnectEnrollmentToken{
		Label:          req.Label,
		InterfaceID:    req.InterfaceID,
		PeerType:       req.PeerType,
		TunnelType:     req.TunnelType,
		ServerNetworks: req.ServerNetworks,
		DNSOverride:    req.DNSOverride,
		ExpiresAt:      time.Now().Add(time.Duration(req.ExpiresInHours) * time.Hour),
		MaxUses:        req.MaxUses,
		CreatedBy:      createdBy,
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
	var agentID, ifaceName, address, serverPublicKey string
	var listenPort int
	err = db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(address, ''), COALESCE(listen_port, 51820), COALESCE(public_key, '')
		FROM wireguard_interfaces
		WHERE id = $1
	`, token.InterfaceID).Scan(&agentID, &ifaceName, &address, &listenPort, &serverPublicKey)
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
	peerName := fmt.Sprintf("connect-%s", sanitizeAgentID(req.Hostname))
	allowedIPs := nextIP // e.g. "10.100.110.5/32"

	// 7. Insert peer into database
	var peerID int
	err = db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, preshared_key_encrypted,
			allowed_ips, persistent_keepalive, peer_type,
			private_key_encrypted, encryption_method,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		RETURNING id
	`, token.InterfaceID, publicKey, peerName, presharedKeyEncrypted,
		allowedIPs, 25, token.PeerType,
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
		_, _ = db.ExecContext(ctx, `
			UPDATE wireguard_peers
			SET connected_ip = COALESCE(NULLIF($1, ''), connected_ip),
			    last_seen_ip = COALESCE(NULLIF($1, ''), last_seen_ip),
			    server_networks = COALESCE(NULLIF($2, ''), server_networks)
			WHERE id = $3
		`, clientIP, token.ServerNetworks, peerID)

		// GeoIP lookup for country flag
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
	parentObfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, token.InterfaceID)
	addPeerArgs := map[string]interface{}{
		"interface_name":       ifaceName,
		"public_key":           publicKey,
		"wg_interface_ip":      strings.Split(allowedIPs, "/")[0],
		"allowed_ips":          []string{allowedIPs},
		"preshared_key":        presharedKey,
		"persistent_keepalive": 25,
		"obfuscation_enabled":  parentObfEnabled,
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
		connectJWT, _ = issueConnectJWT(peerID, agentID, jwtSecret)
	}

	// 11. Determine server endpoint and DNS
	serverEndpoint := g.resolveServerEndpoint(ctx, agentID, r)
	dns := g.resolveDNS(ctx, agentID, token.DNSOverride)

	// 12. Determine AllowedIPs for client config
	clientAllowedIPs := "0.0.0.0/0, ::/0" // Full tunnel default
	if token.TunnelType == "split" && token.ServerNetworks != "" {
		clientAllowedIPs = token.ServerNetworks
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
				Address:     strings.Split(nextIP, "/")[0] + "/32",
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
	db := g.dbManager.GetDB()
	var agentID string
	err = db.QueryRowContext(ctx, `
		SELECT i.agent_id FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1
	`, peerID).Scan(&agentID)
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

	return nextIP, nil
}

// resolveServerEndpoint determines the best endpoint for client config
func (g *Gateway) resolveServerEndpoint(ctx context.Context, agentID string, r *http.Request) string {
	db := g.dbManager.GetDB()
	var fqdn, ipv4 string
	_ = db.QueryRowContext(ctx, `
		SELECT COALESCE(public_fqdn, ''), COALESCE(public_ipv4, '')
		FROM agent_configurations WHERE agent_id = $1
	`, agentID).Scan(&fqdn, &ipv4)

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
	db := g.dbManager.GetDB()
	var primary, secondary string
	_ = db.QueryRowContext(ctx, `
		SELECT COALESCE(dns_ipv4_primary, ''), COALESCE(dns_ipv4_secondary, '')
		FROM agent_configurations WHERE agent_id = $1
	`, agentID).Scan(&primary, &secondary)

	if primary != "" && secondary != "" {
		return primary + ", " + secondary
	}
	if primary != "" {
		return primary
	}
	return "1.1.1.1, 8.8.8.8"
}

// issueConnectJWT creates a JWT for a connect client
func issueConnectJWT(peerID int, agentID, jwtSecret string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"peer_id":  peerID,
		"agent_id": agentID,
		"iss":      "privycs-gateway",
		"iat":      now.Unix(),
		"exp":      now.Add(365 * 24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

// extractPeerIDFromJWT extracts peer_id from an unverified JWT
func extractPeerIDFromJWT(tokenString string) (int, error) {
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	claims := jwt.MapClaims{}
	_, _, err := parser.ParseUnverified(tokenString, claims)
	if err != nil {
		return 0, fmt.Errorf("failed to parse JWT: %w", err)
	}
	peerIDFloat, ok := claims["peer_id"].(float64)
	if !ok {
		return 0, fmt.Errorf("JWT missing peer_id claim")
	}
	return int(peerIDFloat), nil
}

// verifyConnectJWT verifies a connect client JWT signature
func verifyConnectJWT(tokenString, jwtSecret string) error {
	_, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})
	return err
}

// hmacSHA256 computes HMAC-SHA256 (used for TURN credential compatibility)
func hmacSHA256(message, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
