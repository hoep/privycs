package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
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
	var req ConnectEnrollmentV2Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondConnectError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Token == "" {
		respondConnectError(w, http.StatusBadRequest, "token is required")
		return
	}

	resp := ConnectEnrollmentV2Response{Success: true, DefaultProtocol: "wireguard", EnrolledAt: time.Now()}
	d, err := g.enrollConnectDevice(r, req.Token, req.Hostname, req.OS, req.Arch,
		func(ctx context.Context, d *connectDevice) error { return g.addConnectProtocols(ctx, d, &resp) })
	if err != nil {
		respondConnectEnrollFailure(w, err)
		return
	}
	resp.PeerID, resp.AgentID, resp.JWTToken = d.peerID, d.agentID, d.jwt
	resp.WireGuard, resp.NATInfo, resp.Router = d.wireguard, d.natInfo, d.router

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// #nosec G117 -- enrollment intentionally returns the connect token to the enrolling client
	_ = json.NewEncoder(w).Encode(resp)

	logger.Info("Connect v2 enrollment complete: peer=%d protocols=%v hostname=%s", d.peerID, resp.AvailableProtocols, req.Hostname)
}

// addConnectProtocols gives a device its OpenVPN and IPSec clients, where the
// site has such interfaces.
func (g *Gateway) addConnectProtocols(ctx context.Context, d *connectDevice, resp *ConnectEnrollmentV2Response) error {
	resp.AvailableProtocols = g.detectAvailableProtocols(ctx, d.agentID)
	// OpenVPN and IPSec configurations name the site's public address. Without
	// one the device gets WireGuard alone, with the address it enrolled at.
	if !g.siteHasPublicAddress(ctx, d.agentID) {
		if len(resp.AvailableProtocols) > 1 {
			logger.Warning("Connect v2: site %s has no public address, so peer %d gets WireGuard only; set it under Sites > the site > Configuration > Endpoints", d.agentID, d.peerID)
		}
		resp.AvailableProtocols = []string{"wireguard"}
	}

	// A failure here fails the ENROLLMENT. It used to be a Warning that fell
	// through to a 201 carrying a certificate-less .ovpn: the user got a config
	// that could never connect and no indication that anything had gone wrong,
	// so the fault landed on their network rather than on the enrollment.
	if containsProtocol(resp.AvailableProtocols, "openvpn") {
		cfg, err := g.provisionConnectOpenVPN(ctx, d)
		if err != nil {
			logger.Error("Connect v2: OpenVPN provisioning failed for peer %d: %v", d.peerID, err)
			return fmt.Errorf("the OpenVPN client could not be created: %w", err)
		}
		resp.OpenVPN = cfg
	}

	// provisionConnectIPSec never returns a connection whose certificate
	// material is missing. When it fails, the protocol is dropped from the
	// advertised list as well: telling the client "ipsec is available" while
	// handing it nothing is the same lie in a quieter form.
	if containsProtocol(resp.AvailableProtocols, "ipsec") {
		cfg, err := g.provisionConnectIPSec(ctx, d)
		if err != nil {
			logger.Error("Connect v2: IPSec provisioning failed for peer %d: %v (ipsec not offered to this client)", d.peerID, err)
			resp.AvailableProtocols = withoutProtocol(resp.AvailableProtocols, "ipsec")
		}
		resp.IPSec = cfg
	}

	// Same owner as the WireGuard peer, so its network access applies.
	if err := g.syncConnectDeviceClients(ctx, d.peerID); err != nil {
		logger.Error("Connect v2: owner of the clients of peer %d: %v", d.peerID, err)
		return errors.New("failed to assign the device to its user")
	}
	go g.syncNetworkAccessToAllAgents()
	return nil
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
		respondConnectError(w, http.StatusUnauthorized, err.Error())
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
		cfg, _, err := g.getConnectWireGuardConfig(ctx, peerID, agentID, interfaceID, serverEndpoint)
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

	req.ServerNetworks = normalizeCIDRList(req.ServerNetworks)
	req.DNSOverride = normalizeCIDRList(req.DNSOverride)
	if msg := validateConnectTokenTunnel(req.TunnelType, req.ServerNetworks, req.DNSOverride, false); msg != "" {
		respondWithError(w, http.StatusBadRequest, msg, nil)
		return
	}
	if !g.requireConnectTokenInterface(ctx, w, req.InterfaceID) {
		return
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

	// Never log enrollURL: it carries the token.
	logger.Info("Connect QR enrollment token created: label=%s interface=%d", req.Label, req.InterfaceID)
}

// HandleConnectGetGateways returns available gateways for multi-gateway enrollment
// GET /api/v1/connect/gateways (Auth: connect JWT)
func (g *Gateway) HandleConnectGetGateways(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// The list names every site with its address: only for enrolled devices.
	tokenStr, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "missing authorization", nil)
		return
	}
	if _, err := g.ValidateConnectClientJWT(ctx, tokenStr); err != nil {
		if _, ok := ctx.Value(ctxKeyUserID).(string); !ok {
			respondWithError(w, http.StatusUnauthorized, "invalid authorization", nil)
			return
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
func (g *Gateway) provisionConnectOpenVPN(ctx context.Context, d *connectDevice) (*ConnectOpenVPNConfig, error) {
	db := g.dbManager.GetDB()
	clientName := d.name

	// Find a suitable OpenVPN interface on this agent
	var ovpnIfaceID int
	var ovpnPort int
	var ovpnProtocol string
	err := repository.NewOpenVPNSQL(db).FirstEnabledInterfaceByAgentRow(ctx, d.agentID).Scan(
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
		OVPNClientCCD:    OVPNClientCCD{PushRoutes: d.splitNetworks()},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenVPN client: %w", err)
	}
	if err := repository.NewConnectEnrollmentSQL(db).LinkOpenVPNClient(ctx, client.ID, d.peerID); err != nil {
		if delErr := clientRepo.Delete(ctx, client.ID); delErr != nil {
			logger.Error("Connect v2: could not remove OpenVPN client %d: %v", client.ID, delErr)
		}
		return nil, fmt.Errorf("failed to assign the client to its device: %w", err)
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

	// Without the client file on the site the device gets the interface's
	// routes instead of its own.
	if err := g.triggerExcludedNetworkCCDUpdate(ctx, client.ID); err != nil {
		return nil, fmt.Errorf("the site did not accept the client's routes: %w", err)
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
		Endpoint:   d.endpoint,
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
func (g *Gateway) provisionConnectIPSec(ctx context.Context, d *connectDevice) (_ *ConnectIPSecConfig, err error) {
	db := g.dbManager.GetDB()
	agentID, connName := d.agentID, d.name

	// Find a suitable IPSec interface
	ipsecRepo := repository.NewIPSecSQL(db)
	var ipsecIfaceID int
	var ipsecIfaceName, ikeProposals, espProposals string
	err = ipsecRepo.FirstEnabledInterfaceByAgentRow(ctx, agentID).Scan(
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
	err = ipsecRepo.InsertConnectConnectionRow(ctx, ipsecIfaceID, connName, d.peerID, d.splitNetworks()).Scan(&connectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to create IPSec connection: %w", err)
	}
	// The device is enrolled without IPSec when a step below fails: nothing of
	// it may stay behind, least of all a certificate that would be accepted.
	defer func() {
		if err != nil {
			if delErr := g.removeIPSecClient(context.WithoutCancel(ctx), connectionID); delErr != nil {
				logger.Error("Connect v2: could not remove IPSec connection %d: %v", connectionID, delErr)
			}
		}
	}()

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
		"remote_id":       remoteID,
	}, 60*time.Second)
	if syncErr != nil {
		return nil, fmt.Errorf("agent rejected the IPSec connection: %w", syncErr)
	}

	// The same answer a later request for the configuration gets. It refuses a
	// connection without certificate material.
	return g.getConnectIPSecConfig(ctx, d.peerID, agentID)
}

// getConnectWireGuardConfig builds the WireGuard configuration of an enrolled
// device, at the enrollment and whenever the device asks for it again.
func (g *Gateway) getConnectWireGuardConfig(ctx context.Context, peerID int, agentID string, interfaceID int, serverEndpoint string) (*ConnectWireGuardConfig, *ConnectRouterConfig, error) {
	db := g.dbManager.GetDB()

	var privateKeyEnc, presharedKeyEnc, allowedIPs, serverPubKey, serverNetworks, interfaceAddress string
	var listenPort int
	if err := repository.NewWireGuardSQL(db).GetPeerForConnectWGConfigRow(ctx, peerID).Scan(
		&privateKeyEnc, &presharedKeyEnc, &allowedIPs, &serverPubKey, &listenPort, &serverNetworks, &interfaceAddress,
	); err != nil {
		return nil, nil, fmt.Errorf("peer not found: %w", err)
	}
	var token ConnectEnrollmentToken
	if err := repository.NewConnectEnrollmentSQL(db).GetDeviceTokenRow(ctx, peerID).Scan(
		&token.TunnelType, &token.DNSOverride, &token.RouterMode, &token.AdvertisedRoutes, &token.RouterNAT,
	); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, fmt.Errorf("the device's token could not be read: %w", err)
	}

	// Decrypt keys — tolerant of an agent-key envelope or legacy plaintext.
	privateKey := g.decryptKeyMaterial(agentID, privateKeyEnc)
	presharedKey := g.decryptKeyMaterial(agentID, presharedKeyEnc)

	clientAllowedIPs := "0.0.0.0/0, ::/0"
	if serverNetworks != "" {
		clientAllowedIPs = serverNetworks
	}
	// Router mode overrides this: the router routes only the VPN subnet(s) into
	// the tunnel (return path), never a default route.
	clientAllowedIPs, router := routerModeClientConfig(&token, interfaceAddress, clientAllowedIPs)
	// Subtract excluded networks so enrolled clients match the download paths.
	clientAllowedIPs, err := g.computeWGAllowedIPsWithExclusions(ctx, strconv.Itoa(peerID), "", clientAllowedIPs)
	if err != nil {
		logger.Error("Connect: excluded networks of peer %d: %v", peerID, err)
		return nil, nil, errors.New("Cannot read the excluded networks")
	}

	mtu := 0
	role, err := repository.NewWireGuardSQL(db).GetInterfaceRole(ctx, interfaceID)
	if err != nil {
		logger.Warning("Connect: role of interface %d not read, no MTU for peer %d: %v", interfaceID, peerID, err)
	} else if role == "overlay_clients" {
		mtu = services.RecommendedMTU(role)
	}

	return &ConnectWireGuardConfig{
		Interface: ConnectInterfaceConfig{
			MTU:        mtu,
			PrivateKey: privateKey,
			Address:    connectTunnelAddresses(allowedIPs, token.AdvertisedRoutes),
			DNS:        g.resolveDNS(ctx, agentID, token.DNSOverride),
			// AmneziaWG: interface defaults + per-peer override, pre-rendered.
			// Empty when the parent interface is vanilla WireGuard.
			Obfuscation: g.resolveAWGObfuscationLines(ctx, interfaceID, peerID),
		},
		Peer: ConnectPeerConfig{
			PublicKey:           serverPubKey,
			PresharedKey:        presharedKey,
			Endpoint:            fmt.Sprintf("%s:%d", serverEndpoint, listenPort),
			AllowedIPs:          clientAllowedIPs,
			PersistentKeepalive: 25,
		},
	}, router, nil
}

// connectTunnelAddresses picks the device's own addresses (IPv4 and IPv6) out
// of the networks the server sends to it.
func connectTunnelAddresses(allowedIPs, advertisedRoutes string) string {
	advertised := map[string]bool{}
	for _, n := range splitCommaList(advertisedRoutes) {
		advertised[n] = true
	}
	var own []string
	for _, n := range splitCommaList(allowedIPs) {
		if !advertised[n] && (strings.HasSuffix(n, "/32") || strings.HasSuffix(n, "/128")) {
			own = append(own, n)
		}
	}
	return strings.Join(own, ", ")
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
	var caCert, clientCert, clientKeyEnc, networks string
	err := repository.NewIPSecSQL(db).GetConnectConnectionByPeerRow(ctx, peerID, agentID).Scan(
		&connID, &remoteAddr, &remoteID, &localID, &ikeP, &espP, &caCert, &clientCert, &clientKeyEnc, &networks,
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
		IKEProposals:  proposalsFromColumn(ikeP),
		ESPProposals:  proposalsFromColumn(espP),
		RemoteTS:      networks,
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
