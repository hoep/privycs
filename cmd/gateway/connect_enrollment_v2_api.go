package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/logger"
	qrcode "github.com/skip2/go-qrcode"
)

// ============================================================================
// CONNECT V2 ENROLLMENT API
// ============================================================================
// Multi-protocol enrollment: returns WireGuard + OpenVPN + IPSec configs in
// a single response. Clients can switch protocols without re-enrolling.

// HandleConnectEnrollV2 processes multi-protocol enrollment
// POST /api/v1/connect/enroll/v2 (NO AUTH - token-based)
func (g *Gateway) HandleConnectEnrollV2(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	var req ConnectEnrollmentV2Request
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
		logger.Warning("Connect v2 enrollment failed: %v", err)
		respondWithError(w, http.StatusForbidden, fmt.Sprintf(`{"success":false,"error":"%s"}`, err.Error()), nil)
		return
	}

	logger.Info("Connect v2 enrollment: token valid for interface %d (%s), hostname=%s", token.InterfaceID, token.InterfaceName, req.Hostname)

	// 2. Get WireGuard interface details
	db := g.dbManager.GetDB()
	wgRepo := repository.NewWireGuardSQL(db)
	var agentID, ifaceName, address, serverPublicKey string
	var listenPort int
	err = wgRepo.GetInterfaceForEnrollmentRow(ctx, token.InterfaceID).Scan(
		&agentID, &ifaceName, &address, &listenPort, &serverPublicKey,
	)
	if err != nil {
		logger.Error("Connect v2 enrollment: interface %d not found: %v", token.InterfaceID, err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"interface not found"}`, nil)
		return
	}

	// 3. Detect available protocols on this agent
	availableProtocols := g.detectAvailableProtocols(ctx, agentID)

	// 4. Provision WireGuard peer (same as v1)
	nextIP, err := g.allocateNextPeerIP(ctx, token.InterfaceID, address)
	if err != nil {
		logger.Error("Connect v2 enrollment: IP allocation failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to allocate IP address"}`, nil)
		return
	}

	privateKey, publicKey, presharedKey, err := g.GenerateWireGuardKeypair(agentID)
	if err != nil {
		logger.Warning("Connect v2 enrollment: agent keygen failed, generating locally: %v", err)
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

	// 6. Insert WireGuard peer
	peerName := fmt.Sprintf("connect-%s", services.SanitizeAgentID(req.Hostname))
	allowedIPs := nextIP
	// Router mode: append the advertised downstream subnet(s) to the server-side
	// AllowedIPs so crypto-routing sends that LAN's traffic to this peer.
	serverAllowedIPs := routerModeServerAllowedIPs(allowedIPs, token)

	var peerID int
	err = wgRepo.InsertPeerForEnrollmentRow(ctx,
		token.InterfaceID, publicKey, peerName, presharedKeyEncrypted,
		serverAllowedIPs, 25, token.PeerType,
		privateKeyEncrypted, "aes-256-gcm",
	).Scan(&peerID)
	if err != nil {
		logger.Error("Connect v2 enrollment: failed to create peer: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to create peer"}`, nil)
		return
	}

	logger.Info("Connect v2 enrollment: WireGuard peer %d created (name=%s, ip=%s)", peerID, peerName, allowedIPs)

	// 7. Set metadata (country, server networks, connected IP)
	clientIP := getClientIP(r)
	if host, _, err := net.SplitHostPort(clientIP); err == nil {
		clientIP = host
	}
	if clientIP != "" || token.ServerNetworks != "" {
		_ = wgRepo.UpdatePeerEnrollmentMetadata(ctx, clientIP, token.ServerNetworks, peerID)

		if clientIP != "" {
			go func(ip string, pid int) {
				geo := NewGeoIPLookup()
				info := geo.Lookup(ip)
				if info != nil && info.CountryCode != "" {
					_ = repository.NewWireGuardSQL(db).SetPeerCountryCode(r.Context(), pid, info.CountryCode)
				}
			}(clientIP, peerID)
		}
	}

	// 8. Add peer to running WireGuard interface. obfuscation_enabled
	// tells the agent whether to write to /etc/amnezia/amneziawg/ +
	// awg syncconf (AWG) or /etc/wireguard/ + wg syncconf (vanilla).
	// Router mode: mark peer as infrastructure (user_id='system') + record subnets.
	g.finalizeRouterModePeer(ctx, peerID, token)
	g.applyConnectTokenOwner(ctx, peerID, token)

	parentObfEnabled, _ := wgRepo.GetInterfaceObfuscationEnabled(ctx, token.InterfaceID)
	addPeerArgs := map[string]interface{}{
		"interface_name":       ifaceName,
		"public_key":           publicKey,
		"wg_interface_ip":      bareTunnelIPs(allowedIPs),
		"allowed_ips":          []string{serverAllowedIPs},
		"preshared_key":        presharedKey,
		"persistent_keepalive": 25,
		"obfuscation_enabled":  parentObfEnabled,
	}
	// The peer row alone is inert: until the agent has added the peer to the
	// live interface, the WireGuard config handed back below cannot complete a
	// handshake. Reporting enrollment success on top of a swallowed error here
	// hands the user a config that can never connect, so this is terminal.
	// The peer row is deliberately NOT deleted -- the command may have been
	// applied and only its reply lost, and deleting live routing state blind is
	// how production breaks. It is logged with its id for cleanup instead.
	// Mark the row as on the interface BEFORE dispatching: a delete reads the
	// flag, and a row left at the INSERT default false was treated as orphaned
	// and dropped without removing the device from the interface.
	if flagErr := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetPeerInConfigFile(ctx, peerID, true); flagErr != nil {
		logger.Error("Connect enrollment: peer %d in_config_file=true failed: %v - the next WireGuard sync corrects it", peerID, flagErr)
	}
	_, err = g.SendCommandAndWait(agentID, "peer.add", addPeerArgs, 30*time.Second)
	if err != nil {
		logger.Error("Connect v2: peer %d could not be added to running interface %s: %v (enrollment aborted)",
			peerID, ifaceName, err)
		respondWithError(w, http.StatusInternalServerError,
			`{"success":false,"error":"failed to add peer to the running WireGuard interface"}`, nil)
		return
	}

	// Auto-create overlay routing
	bgCtx := r.Context()
	go g.autoCreateWireGuardRoutingRule(bgCtx, agentID, peerID, peerName, token.InterfaceID, "")

	// 9. Create JWT credentials. Without them the client has no way to reach
	// /api/v1/connect/config later, so a failure here is a failed enrollment --
	// it must not be logged and then reported as success with an empty token.
	jwtSecret, err := g.CreateConnectClientCredential(ctx, peerID, req.Hostname, req.OS, req.Arch, &token.ID)
	if err != nil || jwtSecret == "" {
		logger.Error("Connect v2: failed to create client credentials for peer %d: %v (enrollment aborted)", peerID, err)
		respondWithError(w, http.StatusInternalServerError,
			`{"success":false,"error":"failed to create client credentials"}`, nil)
		return
	}

	connectJWT, err := services.IssueConnectJWT(peerID, agentID, jwtSecret)
	if err != nil {
		logger.Error("Connect v2: failed to issue connect JWT for peer %d: %v (enrollment aborted)", peerID, err)
		respondWithError(w, http.StatusInternalServerError,
			`{"success":false,"error":"failed to issue client token"}`, nil)
		return
	}

	// 10. Build WireGuard config
	serverEndpoint := g.resolveServerEndpoint(ctx, agentID, r)
	dns := g.resolveDNS(ctx, agentID, token.DNSOverride)
	clientAllowedIPs := "0.0.0.0/0, ::/0"
	if token.TunnelType == "split" && token.ServerNetworks != "" {
		clientAllowedIPs = token.ServerNetworks
	}
	// Router mode overrides this: route only the VPN subnet(s) into the tunnel.
	clientAllowedIPs, routerCfg := routerModeClientConfig(token, address, clientAllowedIPs)
	// Subtract excluded networks so enrolled clients match the download paths.
	clientAllowedIPs, err = g.computeWGAllowedIPsWithExclusions(ctx, strconv.Itoa(peerID), "", clientAllowedIPs)
	if err != nil {
		logger.Error("Connect enrollment: %v (enrollment aborted)", err)
		respondWithError(w, http.StatusInternalServerError, "Cannot read the excluded networks", nil)
		return
	}

	natInfo := g.buildNATTraversalInfo(ctx, agentID, strconv.Itoa(peerID), serverEndpoint)

	// AmneziaWG: resolve merged Jc/Jmin/Jmax/S/H/I lines (per-peer override
	// on top of interface defaults). Empty string for vanilla WG interfaces,
	// so the client's generated .conf stays byte-identical to pre-AWG.
	awgLines := g.resolveAWGObfuscationLines(ctx, token.InterfaceID, peerID)

	wgConfig := &ConnectWireGuardConfig{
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
	}

	// 11. Build response
	resp := ConnectEnrollmentV2Response{
		Success:            true,
		PeerID:             peerID,
		AgentID:            agentID,
		AvailableProtocols: availableProtocols,
		DefaultProtocol:    "wireguard",
		WireGuard:          wgConfig,
		NATInfo:            natInfo,
		JWTToken:           connectJWT,
		EnrolledAt:         time.Now(),
		Router:             routerCfg,
	}

	// 12. Auto-provision OpenVPN client if available.
	//
	// A failure here fails the ENROLLMENT. It used to be a Warning that fell
	// through to a 201 carrying a certificate-less .ovpn: the user got a config
	// that could never connect and no indication that anything had gone wrong,
	// so the fault landed on their network rather than on the enrollment.
	if containsProtocol(availableProtocols, "openvpn") {
		ovpnCfg, err := g.provisionConnectOpenVPN(ctx, agentID, peerName, token, serverEndpoint)
		if err != nil {
			logger.Error("Connect v2: OpenVPN provisioning failed for peer %d: %v (enrollment aborted)", peerID, err)
			respondWithError(w, http.StatusInternalServerError,
				`{"success":false,"error":"OpenVPN provisioning failed: no client certificate was generated"}`, nil)
			return
		}
		resp.OpenVPN = ovpnCfg
	}

	// 13. Auto-provision IPSec connection if available.
	//
	// provisionConnectIPSec no longer returns a connection whose certificate
	// material is missing. When it fails, the protocol is dropped from the
	// advertised list as well: telling the client "ipsec is available" while
	// handing it nothing (or an empty cert bundle) is the same lie in a
	// quieter form. WireGuard and OpenVPN remain usable.
	if containsProtocol(availableProtocols, "ipsec") {
		ipsecCfg, err := g.provisionConnectIPSec(ctx, agentID, peerName, token, serverEndpoint, req.OS)
		if err != nil {
			logger.Error("Connect v2: IPSec provisioning failed for peer %d: %v (ipsec not offered to this client)", peerID, err)
			resp.AvailableProtocols = withoutProtocol(resp.AvailableProtocols, "ipsec")
		} else {
			resp.IPSec = ipsecCfg
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// #nosec G117 -- enrollment intentionally returns the connect token to the enrolling client
	_ = json.NewEncoder(w).Encode(resp)

	logger.Info("Connect v2 enrollment complete: peer=%d protocols=%v hostname=%s", peerID, availableProtocols, req.Hostname)
}

// HandleConnectGetConfig returns config for a specific protocol
// GET /api/v1/connect/config/{protocol} (Auth: connect JWT)
func (g *Gateway) HandleConnectGetConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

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

	protocol := mux.Vars(r)["protocol"]
	if protocol == "" {
		respondWithError(w, http.StatusBadRequest, "protocol is required", nil)
		return
	}

	db := g.dbManager.GetDB()
	var agentID string
	var interfaceID int
	err = repository.NewWireGuardSQL(db).GetPeerAgentAndInterfaceRow(ctx, peerID).Scan(&agentID, &interfaceID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "peer not found", nil)
		return
	}

	serverEndpoint := g.resolveServerEndpoint(ctx, agentID, r)
	resp := ConnectConfigResponse{Protocol: protocol}

	switch protocol {
	case "wireguard":
		cfg, err := g.getConnectWireGuardConfig(ctx, peerID, agentID, interfaceID, serverEndpoint)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error(), nil)
			return
		}
		resp.WireGuard = cfg
		resp.NATInfo = g.buildNATTraversalInfo(ctx, agentID, strconv.Itoa(peerID), serverEndpoint)

	case "openvpn":
		cfg, err := g.getConnectOpenVPNConfig(ctx, peerID, agentID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error(), nil)
			return
		}
		resp.OpenVPN = cfg

	case "ipsec":
		cfg, err := g.getConnectIPSecConfig(ctx, peerID, agentID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error(), nil)
			return
		}
		resp.IPSec = cfg

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol: "+protocol, nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// HandleConnectEnrollQR generates a QR code for enrollment
// POST /api/v1/connect/enroll/qr (Auth required - admin)
func (g *Gateway) HandleConnectEnrollQR(w http.ResponseWriter, r *http.Request) {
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
		GatewayURL     string `json:"gateway_url"`
		Size           int    `json:"size"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if req.Label == "" || req.InterfaceID <= 0 {
		respondWithError(w, http.StatusBadRequest, "label and interface_id required", nil)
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
	if req.Size <= 0 || req.Size > 1024 {
		req.Size = 256
	}

	var createdBy *string
	if userID, ok := r.Context().Value(ctxKeyUserID).(string); ok && userID != "" {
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
		respondWithError(w, http.StatusInternalServerError, "failed to create enrollment token", nil)
		return
	}

	// Build enrollment URL
	gatewayURL := req.GatewayURL
	if gatewayURL == "" {
		// Try to detect from request
		scheme := "https"
		if r.TLS == nil {
			scheme = "http"
		}
		gatewayURL = fmt.Sprintf("%s://%s", scheme, r.Host)
	}

	enrollURL := fmt.Sprintf("privycs://enroll?gateway=%s&token=%s", gatewayURL, token.Token)

	// Generate QR code
	png, err := qrcode.Encode(enrollURL, qrcode.Medium, req.Size)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to generate QR code", nil)
		return
	}

	b64 := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)

	resp := ConnectQREnrollmentResponse{
		QRCodeBase64: b64,
		QRCodeURL:    enrollURL,
		Token:        token.Token,
		ExpiresAt:    token.ExpiresAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)

	logger.Info("Connect QR enrollment token created: label=%s url=%s", req.Label, enrollURL)
}

// HandleConnectGetGateways returns available gateways for multi-gateway enrollment
// GET /api/v1/connect/gateways (Auth: connect JWT)
func (g *Gateway) HandleConnectGetGateways(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Auth: either connect JWT or standard auth.
	//
	// Production-readiness finding P0-1 (Iteration 3 Phase A, log-only):
	// The previous code only reached the Bearer-validation branch when
	// the header was present; a request with no Authorization header
	// at all fell through the whole if-block unauthenticated and still
	// received the full gateway list. This block now logs a
	// WOULD-REJECT marker for every request that would be refused
	// once Phase B flips to enforcement, WITHOUT changing the
	// current response — deployments keep working exactly as before
	// while telemetry accumulates on whether any legitimate caller
	// reaches this endpoint without a token.
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		logger.Warning("WOULD-REJECT[P0-1]: unauth request from %s ua=%q path=%s — Phase A observation, current behaviour unchanged",
			r.RemoteAddr, r.Header.Get("User-Agent"), r.URL.Path)
		// FALLTHROUGH — behaviour unchanged in Phase A
	}
	if strings.HasPrefix(authHeader, "Bearer ") {
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		_, err := g.ValidateConnectClientJWT(ctx, tokenStr)
		if err != nil {
			// Try standard auth - if middleware already validated, proceed
			if _, ok := r.Context().Value(ctxKeyUserID).(string); !ok {
				respondWithError(w, http.StatusUnauthorized, "invalid authorization", nil)
				return
			}
		}
	}

	// SQL behind AgentRepository.ListActive as of Phase 2.2b. The interface
	// preserves the two-tier error contract the original site had:
	//   - non-nil err with nil slice -> query failure (respond 500).
	//   - non-nil err with non-nil slice -> partial-read on rows.Err(),
	//     log the WOULD-500[P1-5] marker and continue with the partial
	//     accumulation (Production-readiness Phase A observation).
	agentRepo := repository.NewAgentSQL(g.dbManager.GetDB())
	activeAgents, queryErr := agentRepo.ListActive(ctx)
	if queryErr != nil && activeAgents == nil {
		respondWithError(w, http.StatusInternalServerError, "failed to query gateways", nil)
		return
	}

	// Snapshot the set of currently connected agent IDs under the map
	// lock. Reading g.agents without holding g.agentsMutex races with
	// the WebSocket connect / disconnect handlers that write the map
	// from different goroutines — Go's runtime would detect the
	// concurrent map access and crash the process with
	// "fatal error: concurrent map read and map write". The snapshot
	// pattern (read everything under lock, then iterate freely) is the
	// same approach used in agent_manager.go:242-249.
	g.agentsMutex.RLock()
	connectedAgents := make(map[string]struct{}, len(g.agents))
	for id := range g.agents {
		connectedAgents[id] = struct{}{}
	}
	g.agentsMutex.RUnlock()

	gateways := make([]ConnectGatewayInfo, 0, len(activeAgents))
	for _, a := range activeAgents {
		gw := ConnectGatewayInfo{
			AgentID:     a.AgentID,
			Name:        a.DisplayName,
			FQDN:        a.FQDN,
			IPv4:        a.IPv4,
			CountryCode: a.CountryCode,
		}
		gw.Protocols = g.detectAvailableProtocols(ctx, gw.AgentID)
		_, gw.IsConnected = connectedAgents[gw.AgentID]
		gateways = append(gateways, gw)
	}

	// Production-readiness finding P1-5 (Iteration 3 Phase A, log-only):
	// A partial-read error during rows.Next() iteration is silently
	// swallowed and the handler returns whatever it accumulated with
	// HTTP 200. WOULD-500 marker lets us observe whether rows.Err() ever
	// fires under real load. Phase B will promote this to an actual 500
	// response.
	if queryErr != nil {
		logger.Warning("WOULD-500[P1-5]: HandleConnectGetGateways rows.Err()=%v after returning %d gateways — Phase A observation",
			queryErr, len(gateways))
	}

	if gateways == nil {
		gateways = []ConnectGatewayInfo{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(gateways)
}

// ============================================================================
// Protocol Detection and Provisioning Helpers
// ============================================================================

// detectAvailableProtocols checks which VPN protocols are configured on an agent
func (g *Gateway) detectAvailableProtocols(ctx context.Context, agentID string) []string {
	db := g.dbManager.GetDB()
	protocols := []string{"wireguard"} // Always available (base protocol)

	// Check for OpenVPN interfaces
	ovpnCount, _ := repository.NewOpenVPNSQL(db).CountEnabledInterfacesByAgent(ctx, agentID)
	if ovpnCount > 0 {
		protocols = append(protocols, "openvpn")
	}

	// Check for IPSec interfaces
	ipsecCount, _ := repository.NewIPSecSQL(db).CountEnabledInterfacesByAgent(ctx, agentID)
	if ipsecCount > 0 {
		protocols = append(protocols, "ipsec")
	}

	return protocols
}

// connectOpenVPNClientType marks clients created by the Connect enrollment flow.
// connectOpenVPNCertDays is the client-certificate lifetime, identical to the
// one HandleCreateOpenVPNClient requests from the agent.
const (
	connectOpenVPNClientType  = "connect"
	connectOpenVPNCertDays    = 365
	connectOpenVPNCertTimeout = 60 * time.Second
)

// provisionConnectOpenVPN auto-provisions an OpenVPN client for enrollment.
//
// The certificate is issued by the AGENT via the "openvpn_create_client"
// command -- the same command (and the same payload) HandleCreateOpenVPNClient
// in openvpn_clients_lifecycle.go uses. The agent cannot issue a certificate
// from an interface_id: it keys its PKI and server config off the interface
// NAME, and the CA private key lives encrypted in the gateway DB and must be
// decrypted gateway-side and shipped with the command.
//
// This used to dispatch "openvpn_client_sync" with {interface_id, client_id,
// client_name, action} -- a command no agent implements, and none can: the
// payload carries neither the interface name nor any CA material. The dispatch
// error was logged as a Warning and swallowed, the .ovpn was then generated
// from a client row with NO certificate in it, and enrollment returned SUCCESS.
// The user downloaded a config that can never connect and had no way to know.
//
// Every failure below is therefore terminal: the half-created client row is
// removed again and the error is returned to the caller. A .ovpn that cannot
// connect is worse than an honest error -- the user blames their network, not
// the enrollment.
func (g *Gateway) provisionConnectOpenVPN(ctx context.Context, agentID, clientName string, token *ConnectEnrollmentToken, serverEndpoint string) (*ConnectOpenVPNConfig, error) {
	db := g.dbManager.GetDB()

	// Find a suitable OpenVPN interface on this agent
	var ovpnIfaceID int
	var ovpnPort int
	var ovpnProtocol string
	err := repository.NewOpenVPNSQL(db).FirstEnabledInterfaceByAgentRow(ctx, agentID).Scan(
		&ovpnIfaceID, &ovpnPort, &ovpnProtocol,
	)
	if err != nil {
		return nil, fmt.Errorf("no OpenVPN interface found: %w", err)
	}

	// The cert command needs the interface NAME (and CA id / TLS mode), which
	// the enrollment path only has as an id. A failed lookup is a hard failure:
	// without it no certificate can be issued at all.
	iface, err := NewOpenVPNInterfacesRepository(db).GetByID(ctx, ovpnIfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to load OpenVPN interface %d: %w", ovpnIfaceID, err)
	}

	// Create OpenVPN client via the repository
	clientRepo := NewOpenVPNClientsRepository(db)
	client, err := clientRepo.Create(ctx, &CreateOpenVPNClientRequest{
		InterfaceID:      ovpnIfaceID,
		ClientName:       clientName,
		ClientType:       connectOpenVPNClientType,
		PersistentTunnel: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenVPN client: %w", err)
	}

	// Certificate generation. On ANY failure the client row is removed again so
	// that no certificate-less client is left behind for the /connect/config
	// endpoint (or the admin UI) to hand out later as a working config.
	if certErr := g.issueConnectOpenVPNClientCert(ctx, iface, client.ID, clientName); certErr != nil {
		if delErr := clientRepo.Delete(ctx, client.ID); delErr != nil {
			logger.Error("Connect v2: could not remove OpenVPN client %d after certificate failure: %v", client.ID, delErr)
		}
		return nil, fmt.Errorf("certificate generation failed: %w", certErr)
	}

	// Generate the .ovpn -- now guaranteed to embed a real certificate.
	configFile, err := NewOpenVPNConfigGenerator(db, g.agentKeyManager).GenerateClientConfig(ctx, client.ID)
	if err != nil {
		if delErr := clientRepo.Delete(ctx, client.ID); delErr != nil {
			logger.Error("Connect v2: could not remove OpenVPN client %d after config failure: %v", client.ID, delErr)
		}
		return nil, fmt.Errorf("failed to generate .ovpn config: %w", err)
	}
	if strings.TrimSpace(configFile) == "" {
		if delErr := clientRepo.Delete(ctx, client.ID); delErr != nil {
			logger.Error("Connect v2: could not remove OpenVPN client %d after empty config: %v", client.ID, delErr)
		}
		return nil, fmt.Errorf("generated .ovpn config is empty")
	}

	logger.Info("Connect v2: OpenVPN client %d (%s) provisioned with certificate on interface %s",
		client.ID, clientName, iface.InterfaceName)

	return &ConnectOpenVPNConfig{
		ClientID:   client.ID,
		ConfigFile: configFile,
		Protocol:   ovpnProtocol,
		Port:       ovpnPort,
		Endpoint:   serverEndpoint,
	}, nil
}

// issueConnectOpenVPNClientCert asks the agent to issue the client certificate
// and persists it on the client row. The request shape is the one the gateway
// already uses in HandleCreateOpenVPNClient (openvpn_clients_lifecycle.go) and
// regenerateOpenVPNClientCertForRename: interface_name + ca_cert + ca_key
// (decrypted gateway-side) + days_valid + tls_mode + tls_crypt_v2_server_key.
// The agent side (generateOpenVPNClientCertCommand) is the single source of
// truth for the actual X.509 issuance.
//
// It returns an error for every outcome in which no usable certificate reached
// the DB. Nothing here degrades to a warning: the caller must be able to trust
// that a nil error means the client really can connect.
func (g *Gateway) issueConnectOpenVPNClientCert(ctx context.Context, iface *OpenVPNInterface, clientID int, clientName string) error {
	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", iface.AgentID)
	}
	if iface.CAID == nil {
		return fmt.Errorf("interface %s has no CA configured", iface.InterfaceName)
	}
	if g.agentKeyManager == nil {
		return fmt.Errorf("key manager unavailable, cannot protect the client private key")
	}

	ca, err := NewOpenVPNCARepository(g.dbManager.GetDB()).GetByID(ctx, *iface.CAID)
	if err != nil {
		return fmt.Errorf("failed to load CA %d: %w", *iface.CAID, err)
	}

	// CA key: decrypted tolerantly -- handles plaintext PEM as well as
	// master-key and agent-key envelopes (key_material.go).
	caKey := g.decryptKeyMaterial(ca.AgentID, ca.CAKeyEncrypted)
	if caKey == "" {
		return fmt.Errorf("CA %d private key is unavailable (decryption produced nothing)", *iface.CAID)
	}

	// TLS-Crypt-v2: pass the mode + decrypted interface server (wrapping) key so
	// the agent can derive the per-client control-channel key during issuance.
	tlsCryptV2ServerKey := ""
	if iface.TLSMode == "tls-crypt-v2" && iface.TLSCryptV2ServerKey != nil && *iface.TLSCryptV2ServerKey != "" {
		tlsCryptV2ServerKey = g.decryptKeyMaterial(iface.AgentID, *iface.TLSCryptV2ServerKey)
	}

	msg := GatewayMessage{
		Type:      "openvpn_create_client",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name":          iface.InterfaceName,
			"client_name":             clientName,
			"client_type":             connectOpenVPNClientType,
			"ca_id":                   *iface.CAID,
			"ca_cert":                 ca.CACert,
			"ca_key":                  caKey,
			"days_valid":              connectOpenVPNCertDays,
			"tls_mode":                iface.TLSMode,
			"tls_crypt_v2_server_key": tlsCryptV2ServerKey,
		},
	}

	logger.Info("Connect v2: requesting OpenVPN certificate for client %s on interface %s", clientName, iface.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, connectOpenVPNCertTimeout)
	if err != nil {
		return fmt.Errorf("agent certificate generation: %w", err)
	}
	if resp == nil || resp.Data == nil {
		return fmt.Errorf("empty response from agent")
	}
	if success, _ := resp.Data["success"].(bool); !success {
		errMsg, _ := resp.Data["error"].(string)
		if errMsg == "" {
			errMsg = "no error message"
		}
		return fmt.Errorf("agent reported failure: %s", errMsg)
	}
	result, ok := resp.Data["result"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid response shape from agent")
	}

	certPEM, _ := result["certificate_pem"].(string)
	keyPEM, _ := result["private_key_pem"].(string)
	serialNumber, _ := result["serial_number"].(string)
	fingerprint, _ := result["fingerprint"].(string)
	issuedAtUnix, _ := result["issued_at"].(float64)
	expiresAtUnix, _ := result["expires_at"].(float64)

	if certPEM == "" || keyPEM == "" {
		return fmt.Errorf("agent returned an empty certificate or key")
	}

	// Encrypt the client private key at rest (reads go through decryptKeyMaterial).
	encKeyPEM, err := g.agentKeyManager.EncryptKey(keyPEM)
	if err != nil {
		return fmt.Errorf("failed to encrypt the client private key: %w", err)
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	if err := clientRepo.UpdateCertificate(ctx, clientID, &UpdateCertificateRequest{
		CertificatePEM:      certPEM,
		PrivateKeyEncrypted: encKeyPEM,
		CertificateCN:       clientName,
		CertificateSerial:   serialNumber,
		Fingerprint:         fingerprint,
		IssuedAt:            time.Unix(int64(issuedAtUnix), 0),
		ExpiresAt:           time.Unix(int64(expiresAtUnix), 0),
	}); err != nil {
		return fmt.Errorf("failed to store the certificate: %w", err)
	}

	// TLS-Crypt-v2: without the per-client key the .ovpn cannot complete the
	// control-channel handshake, so a missing key is a failure, not a warning.
	if iface.TLSMode == "tls-crypt-v2" {
		v2ClientKey, _ := result["tls_crypt_v2_client_key"].(string)
		if v2ClientKey == "" {
			return fmt.Errorf("interface is in tls-crypt-v2 mode but the agent returned no per-client key")
		}
		if err := clientRepo.UpdateTLSCryptV2ClientKey(ctx, clientID, v2ClientKey); err != nil {
			return fmt.Errorf("failed to store the tls-crypt-v2 client key: %w", err)
		}
	}

	return nil
}

// provisionConnectIPSec auto-provisions an IPSec/IKEv2 connection for enrollment
func (g *Gateway) provisionConnectIPSec(ctx context.Context, agentID, connName string, token *ConnectEnrollmentToken, serverEndpoint, clientOS string) (*ConnectIPSecConfig, error) {
	db := g.dbManager.GetDB()

	// Find a suitable IPSec interface
	ipsecRepo := repository.NewIPSecSQL(db)
	var ipsecIfaceID int
	var ipsecIfaceName, ikeProposals, espProposals string
	err := ipsecRepo.FirstEnabledInterfaceByAgentRow(ctx, agentID).Scan(
		&ipsecIfaceID, &ipsecIfaceName, &ikeProposals, &espProposals,
	)
	if err != nil {
		return nil, fmt.Errorf("no IPSec interface found: %w", err)
	}

	// ConnectIPSecConfig carries no post-quantum PPK, so a client enrolled on
	// an interface that requires one could never connect. Fail here; the
	// caller drops the protocol instead of shipping a dead profile.
	if policy, perr := ipsecRepo.GetInterfacePPKPolicy(ctx, ipsecIfaceID); perr == nil && policy.PQSafe && policy.Required {
		return nil, fmt.Errorf("IPSec interface %s requires a post-quantum PPK, which privycs-connect does not support", ipsecIfaceName)
	}

	// Load the full interface so we can issue a client cert against its CA.
	// ConnectIPSecConfig is cert-only (no EAP/PSK fields), so a non-pubkey
	// interface can never produce a usable profile -- fail loudly here rather
	// than ship an empty, unauthenticatable bundle.
	iface, err := g.getIPSecInterfaceByID(ctx, ipsecIfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to load IPSec interface %d: %w", ipsecIfaceID, err)
	}
	if iface.CAID == nil || *iface.CAID <= 0 || iface.AuthMethod != "pubkey" {
		return nil, fmt.Errorf("connect IPSec requires a pubkey interface with a CA")
	}

	// Create IPSec connection
	var connectionID int
	err = ipsecRepo.InsertConnectConnectionRow(ctx, ipsecIfaceID, connName).Scan(&connectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to create IPSec connection: %w", err)
	}

	// Derive the client identity and persist it. The re-download path
	// (getConnectIPSecConfig) derives the client LocalID from
	// COALESCE(NULLIF(remote_id,''), connection_name); without persisting
	// remote_id a later re-fetch would produce a LocalID that does not match
	// the issued cert SAN and strongSwan would reject IKE_AUTH.
	localID := ""
	if iface.LocalID != nil {
		localID = *iface.LocalID
	}
	remoteID := deriveIPSecRemoteIDFromConnectionName(connName, localID)
	if err := ipsecRepo.SetConnectionRemoteID(ctx, connectionID, remoteID); err != nil {
		return nil, fmt.Errorf("failed to persist IPSec client identity: %w", err)
	}

	// Issue the client cert by reusing the shared gateway-side PKI issuer.
	// This is pure gateway+DB work (no agent): it generates the key pair,
	// persists the cert, and links ipsec_connections.remote_cert_id. It is
	// fire-and-forget; if it silently fails the empty-material guard below
	// fires and the function errors instead of shipping a dead profile.
	conn := &IPSecConnection{ID: connectionID, ConnectionName: connName, RemoteID: &remoteID}
	g.autoIssueClientCert(ctx, iface, conn)

	// Trigger agent to add connection + issue certificate. The error is no
	// longer swallowed: if the agent did not accept the connection there is
	// nothing on the box to connect to, and an IKEv2 profile built on top of
	// that would fail in the user's hands, not here.
	// interface_name is mandatory: the agent splices the child SA into
	// /etc/swanctl/conf.d/<interface_name>.conf and locates the connection block by
	// that name (ipsecAddConnectionCommand, cmd/agent/ipsec_commands.go). Sending
	// only interface_id makes the handler reject the payload outright -- which,
	// now that the error is no longer swallowed, fails every enrollment.
	// child_name is resolved from connection_name by the handler.
	_, syncErr := g.SendCommandAndWait(agentID, "ipsec_add_connection", map[string]interface{}{
		"interface_name":  ipsecIfaceName,
		"interface_id":    ipsecIfaceID,
		"connection_id":   connectionID,
		"connection_name": connName,
	}, 60*time.Second)
	if syncErr != nil {
		return nil, fmt.Errorf("agent rejected the IPSec connection: %w", syncErr)
	}

	// Load certificate data
	var caCertPEM, clientCertPEM, clientKeyPEM string
	if err := ipsecRepo.GetConnectionCertBlobRow(ctx, connectionID).Scan(&caCertPEM, &clientCertPEM, &clientKeyPEM); err != nil {
		return nil, fmt.Errorf("failed to load IPSec certificate material: %w", err)
	}

	// Decrypt the client key to a usable PEM. (The old "enc:" prefix
	// guard never matched — envelopes are bare base64 — so the decrypt
	// silently never ran; decryptKeyMaterial handles envelope + plaintext.)
	clientKeyPEM = g.decryptKeyMaterial(agentID, clientKeyPEM)

	// The cert columns are COALESCE'd to '' by the query, so a connection whose
	// certificate was never issued reads back as three empty strings. Handing
	// that out as an IKEv2 profile is a config that cannot authenticate; the
	// caller drops the protocol instead of pretending it is provisioned.
	if caCertPEM == "" || clientCertPEM == "" || clientKeyPEM == "" {
		return nil, fmt.Errorf("IPSec connection %d has no certificate material (ca=%t client_cert=%t client_key=%t)",
			connectionID, caCertPEM != "", clientCertPEM != "", clientKeyPEM != "")
	}

	cfg := &ConnectIPSecConfig{
		ConnectionID:  connectionID,
		RemoteAddress: serverEndpoint,
		RemoteID:      serverEndpoint,
		LocalID:       remoteID,
		IKEProposals:  ikeProposals,
		ESPProposals:  espProposals,
		CACertPEM:     caCertPEM,
		ClientCertPEM: clientCertPEM,
		ClientKeyPEM:  clientKeyPEM,
	}

	return cfg, nil
}

// getConnectWireGuardConfig reconstructs WireGuard config for an enrolled peer
func (g *Gateway) getConnectWireGuardConfig(ctx context.Context, peerID int, agentID string, interfaceID int, serverEndpoint string) (*ConnectWireGuardConfig, error) {
	db := g.dbManager.GetDB()

	var privateKeyEnc, presharedKeyEnc, allowedIPs, serverPubKey, serverNetworks string
	var listenPort int
	err := repository.NewWireGuardSQL(db).GetPeerForConnectWGConfigRow(ctx, peerID).Scan(
		&privateKeyEnc, &presharedKeyEnc, &allowedIPs, &serverPubKey, &listenPort, &serverNetworks,
	)
	if err != nil {
		return nil, fmt.Errorf("peer not found: %w", err)
	}

	// Decrypt keys — tolerant of an agent-key envelope or legacy plaintext.
	privateKey := g.decryptKeyMaterial(agentID, privateKeyEnc)
	presharedKey := g.decryptKeyMaterial(agentID, presharedKeyEnc)

	dns := g.resolveDNS(ctx, agentID, "")
	clientAllowedIPs := "0.0.0.0/0, ::/0"
	if serverNetworks != "" {
		clientAllowedIPs = serverNetworks
	}
	// Subtract excluded networks so enrolled clients match the download paths.
	clientAllowedIPs, err = g.computeWGAllowedIPsWithExclusions(ctx, strconv.Itoa(peerID), "", clientAllowedIPs)
	if err != nil {
		return nil, err
	}

	// AmneziaWG: merge interface defaults + per-peer override and pre-render
	// the [Interface] lines so the client appends them verbatim. Empty when
	// the parent interface is vanilla WG.
	awgLines := g.resolveAWGObfuscationLines(ctx, interfaceID, peerID)

	return &ConnectWireGuardConfig{
		Interface: ConnectInterfaceConfig{
			PrivateKey:  privateKey,
			Address:     strings.Split(allowedIPs, "/")[0] + "/32",
			DNS:         dns,
			Obfuscation: awgLines,
		},
		Peer: ConnectPeerConfig{
			PublicKey:           serverPubKey,
			PresharedKey:        presharedKey,
			Endpoint:            fmt.Sprintf("%s:%d", serverEndpoint, listenPort),
			AllowedIPs:          clientAllowedIPs,
			PersistentKeepalive: 25,
		},
	}, nil
}

// getConnectOpenVPNConfig returns OpenVPN config for an enrolled peer
func (g *Gateway) getConnectOpenVPNConfig(ctx context.Context, peerID int, agentID string) (*ConnectOpenVPNConfig, error) {
	db := g.dbManager.GetDB()

	// Find OpenVPN client linked to this connect peer
	var clientID, port int
	var protocol, endpoint string
	err := repository.NewOpenVPNSQL(db).GetConnectClientByPeerRow(ctx, peerID, agentID).Scan(
		&clientID, &port, &protocol, &endpoint,
	)
	if err != nil {
		return nil, fmt.Errorf("no OpenVPN client found for this enrollment: %w", err)
	}

	// The generator error was previously discarded and an empty config handed
	// back with a 200. Same lie as the enrollment path, one endpoint further
	// down: the client saves a .ovpn that cannot connect.
	configFile, err := NewOpenVPNConfigGenerator(db, g.agentKeyManager).GenerateClientConfig(ctx, clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate the .ovpn config for client %d: %w", clientID, err)
	}
	if strings.TrimSpace(configFile) == "" {
		return nil, fmt.Errorf("the .ovpn config for client %d is empty", clientID)
	}

	return &ConnectOpenVPNConfig{
		ClientID:   clientID,
		ConfigFile: configFile,
		Protocol:   protocol,
		Port:       port,
		Endpoint:   endpoint,
	}, nil
}

// getConnectIPSecConfig returns IPSec config for an enrolled peer
func (g *Gateway) getConnectIPSecConfig(ctx context.Context, peerID int, agentID string) (*ConnectIPSecConfig, error) {
	db := g.dbManager.GetDB()

	var connID int
	var remoteAddr, remoteID, localID, ikeP, espP string
	var caCert, clientCert, clientKeyEnc string
	err := repository.NewIPSecSQL(db).GetConnectConnectionByPeerRow(ctx, peerID, agentID).Scan(
		&connID, &remoteAddr, &remoteID, &localID, &ikeP, &espP, &caCert, &clientCert, &clientKeyEnc,
	)
	if err != nil {
		return nil, fmt.Errorf("no IPSec connection found for this enrollment: %w", err)
	}

	clientKey := g.decryptKeyMaterial(agentID, clientKeyEnc)

	// A connection whose certificate was never issued reads back as an empty
	// bundle. An IKEv2 profile built on that cannot authenticate, so it is
	// reported as the failure it is instead of being served with a 200.
	if caCert == "" || clientCert == "" || clientKey == "" {
		return nil, fmt.Errorf("IPSec connection %d has no certificate material (ca=%t client_cert=%t client_key=%t)",
			connID, caCert != "", clientCert != "", clientKey != "")
	}

	return &ConnectIPSecConfig{
		ConnectionID:  connID,
		RemoteAddress: remoteAddr,
		RemoteID:      remoteID,
		LocalID:       localID,
		IKEProposals:  ikeP,
		ESPProposals:  espP,
		CACertPEM:     caCert,
		ClientCertPEM: clientCert,
		ClientKeyPEM:  clientKey,
	}, nil
}

// containsProtocol checks if a protocol is in the list
func containsProtocol(protocols []string, protocol string) bool {
	for _, p := range protocols {
		if p == protocol {
			return true
		}
	}
	return false
}

// withoutProtocol returns the list with protocol removed. Used when a protocol
// was detected on the agent but could NOT be provisioned for this client: the
// enrollment response must not advertise a protocol it did not hand out.
func withoutProtocol(protocols []string, protocol string) []string {
	remaining := make([]string, 0, len(protocols))
	for _, p := range protocols {
		if p != protocol {
			remaining = append(remaining, p)
		}
	}
	return remaining
}

// resolveAWGObfuscationLines fetches the parent interface's AWG defaults
// plus the per-peer Jc/Jmin/Jmax override (if any), merges them, and
// returns the rendered [Interface] lines that should be appended to the
// .conf. Empty string when the interface is vanilla WireGuard or when no
// override + no defaults are configured — callers should always be safe
// to embed the result without conditional logic.
//
// peerID may be 0 to render with interface defaults only (e.g. before the
// peer row exists during enrollment); pass the actual peer ID afterwards
// to pick up overrides. Returns "" on any DB / parse failure so a config
// rendering path never fails just because AWG metadata is missing.
func (g *Gateway) resolveAWGObfuscationLines(ctx context.Context, interfaceID, peerID int) string {
	if g.dbManager == nil {
		return ""
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return ""
	}

	wgRepo := repository.NewWireGuardSQL(db)
	var enabled bool
	var ifaceObfJSON []byte
	err := wgRepo.GetInterfaceObfuscationConfigRow(ctx, interfaceID).Scan(&enabled, &ifaceObfJSON)
	if err != nil || !enabled || len(ifaceObfJSON) == 0 {
		return ""
	}

	var ifaceObf entities.AWGObfuscationConfig
	if uErr := json.Unmarshal(ifaceObfJSON, &ifaceObf); uErr != nil {
		logger.Warning("resolveAWGObfuscationLines: bad interface obfuscation_config for interface %d: %v", interfaceID, uErr)
		return ""
	}

	var overrides *entities.AWGPeerObfuscationOverrides
	if peerID > 0 {
		var peerObfJSON []byte
		oErr := wgRepo.GetPeerObfuscationOverridesRow(ctx, peerID).Scan(&peerObfJSON)
		if oErr == nil && len(peerObfJSON) > 0 && string(peerObfJSON) != "null" {
			var po entities.AWGPeerObfuscationOverrides
			if pErr := json.Unmarshal(peerObfJSON, &po); pErr == nil && !po.IsEmpty() {
				overrides = &po
			}
		}
	}

	merged := entities.MergeAWGObfuscation(ifaceObf, overrides)
	return merged.RenderInterfaceFields()
}
