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

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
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
	var agentID, ifaceName, address, serverPublicKey string
	var listenPort int
	err = db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(address, ''), COALESCE(listen_port, 51820), COALESCE(public_key, '')
		FROM wireguard_interfaces
		WHERE id = $1
	`, token.InterfaceID).Scan(&agentID, &ifaceName, &address, &listenPort, &serverPublicKey)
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
	peerName := fmt.Sprintf("connect-%s", sanitizeAgentID(req.Hostname))
	allowedIPs := nextIP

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
		_, _ = db.ExecContext(ctx, `
			UPDATE wireguard_peers
			SET connected_ip = COALESCE(NULLIF($1, ''), connected_ip),
			    last_seen_ip = COALESCE(NULLIF($1, ''), last_seen_ip),
			    server_networks = COALESCE(NULLIF($2, ''), server_networks)
			WHERE id = $3
		`, clientIP, token.ServerNetworks, peerID)

		if clientIP != "" {
			go func(ip string, pid int) {
				geo := NewGeoIPLookup()
				info := geo.Lookup(ip)
				if info != nil && info.CountryCode != "" {
					_, _ = db.ExecContext(r.Context(), `UPDATE wireguard_peers SET country_code = $1 WHERE id = $2`, info.CountryCode, pid)
				}
			}(clientIP, peerID)
		}
	}

	// 8. Add peer to running WireGuard interface. obfuscation_enabled
	// tells the agent whether to write to /etc/amnezia/amneziawg/ +
	// awg syncconf (AWG) or /etc/wireguard/ + wg syncconf (vanilla).
	var parentObfEnabled bool
	_ = g.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT COALESCE(obfuscation_enabled, false) FROM wireguard_interfaces WHERE id = $1`,
		token.InterfaceID).Scan(&parentObfEnabled)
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
		logger.Warning("Connect v2: failed to add peer to running interface: %v", err)
	}

	// Auto-create overlay routing
	bgCtx := r.Context()
	go g.autoCreateWireGuardRoutingRule(bgCtx, agentID, peerID, peerName, token.InterfaceID, "")

	// 9. Create JWT credentials
	jwtSecret, err := g.CreateConnectClientCredential(ctx, peerID, req.Hostname, req.OS, req.Arch, &token.ID)
	if err != nil {
		logger.Error("Connect v2: failed to create client credentials: %v", err)
	}

	connectJWT := ""
	if jwtSecret != "" {
		connectJWT, _ = issueConnectJWT(peerID, agentID, jwtSecret)
	}

	// 10. Build WireGuard config
	serverEndpoint := g.resolveServerEndpoint(ctx, agentID, r)
	dns := g.resolveDNS(ctx, agentID, token.DNSOverride)
	clientAllowedIPs := "0.0.0.0/0, ::/0"
	if token.TunnelType == "split" && token.ServerNetworks != "" {
		clientAllowedIPs = token.ServerNetworks
	}

	natInfo := g.buildNATTraversalInfo(ctx, agentID, strconv.Itoa(peerID), serverEndpoint)

	// AmneziaWG: resolve merged Jc/Jmin/Jmax/S/H/I lines (per-peer override
	// on top of interface defaults). Empty string for vanilla WG interfaces,
	// so the client's generated .conf stays byte-identical to pre-AWG.
	awgLines := g.resolveAWGObfuscationLines(ctx, token.InterfaceID, peerID)

	wgConfig := &ConnectWireGuardConfig{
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
	}

	// 12. Auto-provision OpenVPN client if available
	if containsProtocol(availableProtocols, "openvpn") {
		ovpnCfg, err := g.provisionConnectOpenVPN(ctx, agentID, peerName, token, serverEndpoint)
		if err != nil {
			logger.Warning("Connect v2: OpenVPN auto-provision failed: %v", err)
		} else {
			resp.OpenVPN = ovpnCfg
		}
	}

	// 13. Auto-provision IPSec connection if available
	if containsProtocol(availableProtocols, "ipsec") {
		ipsecCfg, err := g.provisionConnectIPSec(ctx, agentID, peerName, token, serverEndpoint, req.OS)
		if err != nil {
			logger.Warning("Connect v2: IPSec auto-provision failed: %v", err)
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
	err = db.QueryRowContext(ctx, `
		SELECT i.agent_id, p.interface_id FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1
	`, peerID).Scan(&agentID, &interfaceID)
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
			if _, ok := r.Context().Value("user_id").(string); !ok {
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
	var ovpnCount int
	_ = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM openvpn_interfaces
		WHERE agent_id = $1 AND is_enabled = true
	`, agentID).Scan(&ovpnCount)
	if ovpnCount > 0 {
		protocols = append(protocols, "openvpn")
	}

	// Check for IPSec interfaces
	var ipsecCount int
	_ = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ipsec_interfaces
		WHERE agent_id = $1 AND is_enabled = true
	`, agentID).Scan(&ipsecCount)
	if ipsecCount > 0 {
		protocols = append(protocols, "ipsec")
	}

	return protocols
}

// provisionConnectOpenVPN auto-provisions an OpenVPN client for enrollment
func (g *Gateway) provisionConnectOpenVPN(ctx context.Context, agentID, clientName string, token *ConnectEnrollmentToken, serverEndpoint string) (*ConnectOpenVPNConfig, error) {
	db := g.dbManager.GetDB()

	// Find a suitable OpenVPN interface on this agent
	var ovpnIfaceID int
	var ovpnPort int
	var ovpnProtocol string
	err := db.QueryRowContext(ctx, `
		SELECT id, COALESCE(listen_port, 1194), COALESCE(protocol, 'udp')
		FROM openvpn_interfaces
		WHERE agent_id = $1 AND is_enabled = true
		ORDER BY id ASC LIMIT 1
	`, agentID).Scan(&ovpnIfaceID, &ovpnPort, &ovpnProtocol)
	if err != nil {
		return nil, fmt.Errorf("no OpenVPN interface found: %w", err)
	}

	// Create OpenVPN client via the repository
	clientRepo := NewOpenVPNClientsRepository(db)
	client, err := clientRepo.Create(ctx, &CreateOpenVPNClientRequest{
		InterfaceID:      ovpnIfaceID,
		ClientName:       clientName,
		ClientType:       "connect",
		PersistentTunnel: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenVPN client: %w", err)
	}

	// Trigger certificate generation via agent
	_, syncErr := g.SendCommandAndWait(agentID, "openvpn_client_sync", map[string]interface{}{
		"interface_id": ovpnIfaceID,
		"client_id":    client.ID,
		"client_name":  clientName,
		"action":       "create",
	}, 60*time.Second)
	if syncErr != nil {
		logger.Warning("Connect v2: OpenVPN cert generation pending: %v", syncErr)
	}

	// Generate .ovpn config if certificates are available
	var configFile string
	configGen := NewOpenVPNConfigGenerator(db, g.agentKeyManager)
	if configGen != nil {
		configFile, _ = configGen.GenerateClientConfig(ctx, client.ID)
	}

	return &ConnectOpenVPNConfig{
		ClientID:   client.ID,
		ConfigFile: configFile,
		Protocol:   ovpnProtocol,
		Port:       ovpnPort,
		Endpoint:   serverEndpoint,
	}, nil
}

// provisionConnectIPSec auto-provisions an IPSec/IKEv2 connection for enrollment
func (g *Gateway) provisionConnectIPSec(ctx context.Context, agentID, connName string, token *ConnectEnrollmentToken, serverEndpoint, clientOS string) (*ConnectIPSecConfig, error) {
	db := g.dbManager.GetDB()

	// Find a suitable IPSec interface
	var ipsecIfaceID int
	var ipsecIfaceName, ikeProposals, espProposals string
	err := db.QueryRowContext(ctx, `
		SELECT id, interface_name,
		       COALESCE(ike_proposals, 'aes256gcm16-sha384-ecp384'),
		       COALESCE(esp_proposals, 'aes256gcm16-sha384')
		FROM ipsec_interfaces
		WHERE agent_id = $1 AND is_enabled = true
		ORDER BY id ASC LIMIT 1
	`, agentID).Scan(&ipsecIfaceID, &ipsecIfaceName, &ikeProposals, &espProposals)
	if err != nil {
		return nil, fmt.Errorf("no IPSec interface found: %w", err)
	}

	// Create IPSec connection
	var connectionID int
	err = db.QueryRowContext(ctx, `
		INSERT INTO ipsec_connections (
			interface_id, connection_name, device_type, created_at, updated_at
		) VALUES ($1, $2, 'connect', NOW(), NOW())
		RETURNING id
	`, ipsecIfaceID, connName).Scan(&connectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to create IPSec connection: %w", err)
	}

	// Trigger agent to add connection + issue certificate
	_, syncErr := g.SendCommandAndWait(agentID, "ipsec_add_connection", map[string]interface{}{
		"interface_id":    ipsecIfaceID,
		"connection_id":   connectionID,
		"connection_name": connName,
	}, 60*time.Second)
	if syncErr != nil {
		logger.Warning("Connect v2: IPSec connection setup pending: %v", syncErr)
	}

	// Load certificate data if available
	var caCertPEM, clientCertPEM, clientKeyPEM string
	_ = db.QueryRowContext(ctx, `
		SELECT COALESCE(c.ca_cert_pem, ''), COALESCE(conn.certificate_pem, ''),
		       COALESCE(conn.private_key_encrypted, '')
		FROM ipsec_connections conn
		LEFT JOIN ipsec_interfaces i ON i.id = conn.interface_id
		LEFT JOIN ipsec_certificate_authorities c ON c.id = i.ca_id
		WHERE conn.id = $1
	`, connectionID).Scan(&caCertPEM, &clientCertPEM, &clientKeyPEM)

	// Decrypt the client key to a usable PEM. (The old "enc:" prefix
	// guard never matched — envelopes are bare base64 — so the decrypt
	// silently never ran; decryptKeyMaterial handles envelope + plaintext.)
	clientKeyPEM = g.decryptKeyMaterial(agentID, clientKeyPEM)

	cfg := &ConnectIPSecConfig{
		ConnectionID:  connectionID,
		RemoteAddress: serverEndpoint,
		RemoteID:      serverEndpoint,
		LocalID:       connName,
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
	err := db.QueryRowContext(ctx, `
		SELECT p.private_key_encrypted, COALESCE(p.preshared_key_encrypted, ''),
		       p.allowed_ips, COALESCE(i.public_key, ''), i.listen_port,
		       COALESCE(p.server_networks, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1
	`, peerID).Scan(&privateKeyEnc, &presharedKeyEnc, &allowedIPs, &serverPubKey, &listenPort, &serverNetworks)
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
	err := db.QueryRowContext(ctx, `
		SELECT c.id, COALESCE(i.listen_port, 1194), COALESCE(i.protocol, 'udp'),
		       COALESCE(ac.public_fqdn, COALESCE(ac.public_ipv4, ''))
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON i.id = c.interface_id
		LEFT JOIN agent_configurations ac ON ac.agent_id = i.agent_id
		WHERE c.client_name = (SELECT peer_name FROM wireguard_peers WHERE id = $1)
		  AND i.agent_id = $2
		LIMIT 1
	`, peerID, agentID).Scan(&clientID, &port, &protocol, &endpoint)
	if err != nil {
		return nil, fmt.Errorf("no OpenVPN client found for this enrollment: %w", err)
	}

	var configFile string
	configGen := NewOpenVPNConfigGenerator(db, g.agentKeyManager)
	if configGen != nil {
		configFile, _ = configGen.GenerateClientConfig(ctx, clientID)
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
	err := db.QueryRowContext(ctx, `
		SELECT conn.id, COALESCE(ac.public_fqdn, COALESCE(ac.public_ipv4, '')),
		       COALESCE(conn.remote_id, ''), COALESCE(conn.local_id, conn.connection_name),
		       COALESCE(i.ike_proposals, 'aes256gcm16-sha384-ecp384'),
		       COALESCE(i.esp_proposals, 'aes256gcm16-sha384'),
		       COALESCE(ca.ca_cert_pem, ''), COALESCE(conn.certificate_pem, ''),
		       COALESCE(conn.private_key_encrypted, '')
		FROM ipsec_connections conn
		JOIN ipsec_interfaces i ON i.id = conn.interface_id
		LEFT JOIN ipsec_certificate_authorities ca ON ca.id = i.ca_id
		LEFT JOIN agent_configurations ac ON ac.agent_id = i.agent_id
		WHERE conn.connection_name = (SELECT peer_name FROM wireguard_peers WHERE id = $1)
		  AND i.agent_id = $2
		LIMIT 1
	`, peerID, agentID).Scan(&connID, &remoteAddr, &remoteID, &localID, &ikeP, &espP, &caCert, &clientCert, &clientKeyEnc)
	if err != nil {
		return nil, fmt.Errorf("no IPSec connection found for this enrollment: %w", err)
	}

	clientKey := g.decryptKeyMaterial(agentID, clientKeyEnc)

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

	var enabled bool
	var ifaceObfJSON []byte
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(obfuscation_enabled, false), obfuscation_config
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&enabled, &ifaceObfJSON)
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
		oErr := db.QueryRowContext(ctx, `
			SELECT obfuscation_overrides FROM wireguard_peers WHERE id = $1
		`, peerID).Scan(&peerObfJSON)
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
