package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// readRedirectGatewayFromConfig reads the server config file and extracts the
// redirect-gateway push directive. This is needed because push-reset in CCD
// clears all server-level push directives including redirect-gateway.
func readRedirectGatewayFromConfig(interfaceName string) string {
	confPath := fmt.Sprintf("/etc/openvpn/server/%s.conf", interfaceName)
	// #nosec G304 -- gateway-internal file path, not unsanitized external input
	data, err := os.ReadFile(confPath)
	if err != nil {
		// File is root-owned, try with sudo
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd := exec.Command("sudo", "cat", confPath)
		output, execErr := cmd.Output()
		if execErr != nil {
			return ""
		}
		data = output
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "push \"redirect-gateway") {
			// Extract just the directive content: redirect-gateway def1 bypass-dhcp
			content := strings.TrimPrefix(line, "push \"")
			content = strings.TrimSuffix(content, "\"")
			return content
		}
	}
	return ""
}

// ============================================================================
// OpenVPN Clients API Handlers
// ============================================================================

// HandleGetOpenVPNClients returns all OpenVPN clients with optional filtering.
// GET /api/v1/openvpn/clients
func (g *Gateway) HandleGetOpenVPNClients(w http.ResponseWriter, r *http.Request) {
	interfaceIDStr := r.URL.Query().Get("interface_id")
	userID := r.URL.Query().Get("user_id")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100
	offset := 0
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	filters := &OpenVPNClientListFilters{
		Limit:  limit,
		Offset: offset,
	}
	if interfaceIDStr != "" {
		if interfaceID, err := strconv.Atoi(interfaceIDStr); err == nil {
			filters.InterfaceID = &interfaceID
		}
	}
	if userID != "" {
		filters.UserID = &userID
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	clients, total, err := repo.GetAll(r.Context(), filters)
	if err != nil {
		logger.Error("Failed to get OpenVPN clients: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve clients", nil)
		return
	}

	response := make([]OpenVPNClientResponse, 0, len(clients))
	for _, client := range clients {
		response = append(response, convertOpenVPNClientToResponse(client))
	}

	// Enrich with MTU fragmentation warnings for overlay_clients
	g.enrichOpenVPNMtuWarnings(r.Context(), response)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"clients": response,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// HandleGetOpenVPNClient returns a single OpenVPN client by ID.
// GET /api/v1/openvpn/clients/{id}
func (g *Gateway) HandleGetOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get OpenVPN client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	response := convertOpenVPNClientToResponse(*client)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleGetOpenVPNInterfaceClients returns all clients for a given interface.
// GET /api/v1/openvpn/interfaces/{id}/clients
//
// Pre-fix this route had only a POST handler (HandleCreateOpenVPNClient) registered;
// frontend AddExtendedClientModal called GET on the same path to fetch existing
// clients for next-free-IP suggestion, got 404, silently caught, defaulted
// usedIPs to empty, and suggested .2 every time — which then collided with
// already-allocated IPs. Wrapping HandleGetOpenVPNClients with a forced
// interface filter is the minimal fix that fits the existing repo API.
func (g *Gateway) HandleGetOpenVPNInterfaceClients(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	filters := &OpenVPNClientListFilters{
		InterfaceID: &interfaceID,
		Limit:       1000, // single-interface client lists are bounded; high cap to avoid pagination round-trip
	}
	clients, total, err := repo.GetAll(r.Context(), filters)
	if err != nil {
		logger.Error("Failed to get OpenVPN clients for interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve clients", nil)
		return
	}

	response := make([]OpenVPNClientResponse, 0, len(clients))
	for _, client := range clients {
		response = append(response, convertOpenVPNClientToResponse(client))
	}

	g.enrichOpenVPNMtuWarnings(r.Context(), response)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"clients": response,
		"total":   total,
	})
}

// HandleCreateOpenVPNClient creates a new OpenVPN client.
// POST /api/v1/openvpn/interfaces/{id}/clients
// This handler:
// 1. Creates client entry in DB
// 2. Fetches CA data from DB
// 3. Sends certificate generation request to Agent (SYNC)
// 4. Stores generated certificate in DB
// 5. Generates .ovpn config file
func (g *Gateway) HandleCreateOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "openvpn", interfaceID) {
		return
	}

	var req OpenVPNClientCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Client-name validation (required + namespace-safe charset + placeholder +
	// alphanumeric) extracted to services; messages unchanged.
	if ve := services.ValidateOpenVPNClientName(req.ClientName); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), interfaceID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	existing, _ := clientRepo.GetByName(r.Context(), interfaceID, req.ClientName)
	if existing != nil {
		respondWithError(w, http.StatusConflict, "Client with this name already exists", nil)
		return
	}

	// Get CA data for certificate generation
	if iface.CAID == nil {
		respondWithError(w, http.StatusBadRequest, "Interface has no CA configured", nil)
		return
	}

	caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := caRepo.GetByID(r.Context(), *iface.CAID)
	if err != nil {
		logger.Error("Failed to get CA %d: %v", *iface.CAID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	// CA key: decrypted tolerantly -- handles plaintext PEM as well as
	// master-key and agent-key envelopes (key_material.go).
	caKey := g.decryptKeyMaterial(ca.AgentID, ca.CAKeyEncrypted)

	clientType := req.ClientType
	if clientType == "" {
		clientType = "user"
	}

	// Determine assigned IP (prefer static_ip over assigned_ip for frontend compatibility)
	assignedIP := req.StaticIP
	if assignedIP == "" {
		assignedIP = req.AssignedIP
	}
	assignedIPv6 := req.StaticIPIPv6
	if assignedIPv6 == "" {
		assignedIPv6 = req.AssignedIPIPv6
	}

	// Reject collisions with other clients on the same interface. Without this
	// guard two clients can end up with the same ifconfig-push IP in their
	// CCDs; the second one to connect then kicks the first off the static IP
	// (or fails outright) and the OpenVPN routing table flaps. The DB has no
	// UNIQUE(interface_id, assigned_ip) constraint historically, so this is
	// the only thing standing between user input and a broken CCD pair.
	if assignedIP != "" {
		var existingID int
		var existingName string
		err := repository.NewOpenVPNSQL(g.dbManager.GetDB()).
			FindOpenVPNClientByIPRow(r.Context(), interfaceID, assignedIP).Scan(&existingID, &existingName)
		if err == nil {
			respondWithError(w, http.StatusConflict,
				fmt.Sprintf("Assigned IP %s already used by client %q on this interface", assignedIP, existingName), nil)
			return
		}
	}
	if assignedIPv6 != "" {
		var existingID int
		var existingName string
		err := repository.NewOpenVPNSQL(g.dbManager.GetDB()).
			FindOpenVPNClientByIPv6Row(r.Context(), interfaceID, assignedIPv6).Scan(&existingID, &existingName)
		if err == nil {
			respondWithError(w, http.StatusConflict,
				fmt.Sprintf("Assigned IPv6 %s already used by client %q on this interface", assignedIPv6, existingName), nil)
			return
		}
	}

	// Determine persistent tunnel setting (default: true for mobile-friendly behavior)
	persistentTunnel := true
	if req.PersistentTunnel != nil {
		persistentTunnel = *req.PersistentTunnel
	}

	// Create initial client entry in DB (without cert)
	dbReq := &CreateOpenVPNClientRequest{
		InterfaceID:      interfaceID,
		ClientName:       req.ClientName,
		ClientType:       clientType,
		PersistentTunnel: persistentTunnel,
		OVPNClientCCD: OVPNClientCCD{
			PushRoutes: req.PushRoutes,
			IRoute:     req.IRoutes,
		},
	}

	if assignedIP != "" {
		dbReq.AssignedIP = &assignedIP
	}
	// Auto-derive IPv6 if the parent interface has server_network_ipv6
	// configured AND the request didn't include an explicit IPv6. This
	// ensures every client on an IPv6-enabled interface gets a deterministic
	// per-client IPv6 in the DB, matching what buildOpenVPNCCDIPv6Fields
	// already pushes to the agent CCD. Three frontend modals (Simple,
	// Simple-Template, From-Template) don't expose an IPv6 field at all
	// and historically created clients with NULL assigned_ip_ipv6 — this
	// closes that gap.
	if assignedIPv6 == "" && assignedIP != "" && iface.ServerNetworkIPv6 != nil && *iface.ServerNetworkIPv6 != "" {
		if derived, ok := derivePerClientIPv6(assignedIP, *iface.ServerNetworkIPv6); ok {
			assignedIPv6 = derived
			logger.Info("Auto-derived IPv6 %s for client %s on interface %s", derived, req.ClientName, iface.InterfaceName)
		}
	}
	if assignedIPv6 != "" {
		dbReq.AssignedIPIPv6 = &assignedIPv6
	}
	if req.UserID != "" {
		dbReq.UserID = &req.UserID
	}

	created, err := clientRepo.Create(r.Context(), dbReq)
	if err != nil {
		logger.Error("Failed to create client: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create client", nil)
		return
	}

	// TLS-Crypt-v2: when the interface uses per-client control-channel keys,
	// pass the mode + decrypted interface server (wrapping) key so the agent
	// can derive a per-client key during cert generation.
	tlsCryptV2ServerKey := ""
	if iface.TLSMode == "tls-crypt-v2" && iface.TLSCryptV2ServerKey != nil && *iface.TLSCryptV2ServerKey != "" {
		tlsCryptV2ServerKey = g.decryptKeyMaterial(iface.AgentID, *iface.TLSCryptV2ServerKey)
	}

	// Send certificate generation request to Agent (SYNCHRONOUS)
	msg := GatewayMessage{
		Type:      "openvpn_create_client",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name":          iface.InterfaceName,
			"client_name":             req.ClientName,
			"client_type":             clientType,
			"ca_id":                   *iface.CAID,
			"ca_cert":                 ca.CACert,
			"ca_key":                  caKey,
			"days_valid":              365,
			"tls_mode":                iface.TLSMode,
			"tls_crypt_v2_server_key": tlsCryptV2ServerKey,
		},
	}

	logger.Info("Sending certificate generation request to agent for client %s", req.ClientName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Agent certificate generation failed: %v", err)
		// Delete the client entry since cert generation failed
		_ = clientRepo.Delete(r.Context(), created.ID)
		respondWithError(w, http.StatusInternalServerError, "Certificate generation failed", err)
		return
	}

	// Process agent response
	if resp == nil || resp.Data == nil {
		logger.Error("Empty response from agent for certificate generation")
		_ = clientRepo.Delete(r.Context(), created.ID)
		respondWithError(w, http.StatusInternalServerError, "Empty response from agent", nil)
		return
	}

	success, _ := resp.Data["success"].(bool)
	if !success {
		errMsg, _ := resp.Data["error"].(string)
		logger.Error("Agent reported failure: %s", errMsg)
		_ = clientRepo.Delete(r.Context(), created.ID)
		respondWithError(w, http.StatusInternalServerError, "Certificate generation failed: "+errMsg, nil)
		return
	}

	// Extract certificate data from agent response
	result, ok := resp.Data["result"].(map[string]interface{})
	if !ok {
		logger.Error("Invalid result format from agent")
		_ = clientRepo.Delete(r.Context(), created.ID)
		respondWithError(w, http.StatusInternalServerError, "Invalid response format from agent", nil)
		return
	}

	certPEM, _ := result["certificate_pem"].(string)
	keyPEM, _ := result["private_key_pem"].(string)
	serialNumber, _ := result["serial_number"].(string)
	fingerprint, _ := result["fingerprint"].(string)
	issuedAtUnix, _ := result["issued_at"].(float64)
	expiresAtUnix, _ := result["expires_at"].(float64)

	if certPEM == "" || keyPEM == "" {
		logger.Error("Agent returned empty certificate or key")
		_ = clientRepo.Delete(r.Context(), created.ID)
		respondWithError(w, http.StatusInternalServerError, "Agent returned empty certificate data", nil)
		return
	}

	// Update client with certificate data
	issuedAt := time.Unix(int64(issuedAtUnix), 0)
	expiresAt := time.Unix(int64(expiresAtUnix), 0)

	// Encrypt the client private key at rest (reads via decryptKeyMaterial).
	encKeyPEM := keyPEM
	if enc, encErr := g.agentKeyManager.EncryptKey(keyPEM); encErr == nil {
		encKeyPEM = enc
	} else {
		logger.Error("Failed to encrypt OpenVPN client key: %v", encErr)
	}
	err = clientRepo.UpdateCertificate(r.Context(), created.ID, &UpdateCertificateRequest{
		CertificatePEM:      certPEM,
		PrivateKeyEncrypted: encKeyPEM,
		CertificateCN:       req.ClientName,
		CertificateSerial:   serialNumber,
		Fingerprint:         fingerprint,
		IssuedAt:            issuedAt,
		ExpiresAt:           expiresAt,
	})
	if err != nil {
		logger.Error("Failed to update client certificate in DB: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to store certificate", nil)
		return
	}

	// TLS-Crypt-v2: persist the per-client key returned by the agent so the
	// config generator can embed it in the client .ovpn.
	if iface.TLSMode == "tls-crypt-v2" {
		if v2ClientKey, _ := result["tls_crypt_v2_client_key"].(string); v2ClientKey != "" {
			if err := clientRepo.UpdateTLSCryptV2ClientKey(r.Context(), created.ID, v2ClientKey); err != nil {
				logger.Error("Failed to store TLS-Crypt-v2 client key for client %d: %v", created.ID, err)
			}
		} else {
			logger.Warning("tls-crypt-v2 interface but agent returned no client key for client %s", req.ClientName)
		}
	}

	// Generate .ovpn config file
	configGenerator := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	if err := configGenerator.UpdateClientConfigFile(r.Context(), created.ID); err != nil {
		logger.Warning("Failed to generate config file: %v", err)
		// Don't fail the request, config can be regenerated later
	}

	// Create CCD file on agent (for server-side push options like persistent_tunnel)
	// Send asynchronously to not block the response
	createdClientID := created.ID
	go func() {
		ccdData := map[string]interface{}{
			"command":           "openvpn_update_client_ccd",
			"interface_name":    iface.InterfaceName,
			"client_name":       req.ClientName,
			"persistent_tunnel": persistentTunnel,
		}
		// Add assigned IP if present
		if dbReq.AssignedIP != nil && *dbReq.AssignedIP != "" {
			ccdData["assigned_ip"] = *dbReq.AssignedIP
			// Derive matching IPv6 so every dual-stack client gets a unique
			// ifconfig-ipv6-push. Without this, ifconfig-ipv6-pool hands out
			// the same pool-start IPv6 to every client.
			for k, v := range g.buildOpenVPNCCDIPv6Fields(context.Background(), iface.ID, *dbReq.AssignedIP) {
				ccdData[k] = v
			}
		}
		// Add push routes if present
		if len(dbReq.PushRoutes) > 0 {
			ccdData["push_routes"] = strings.Join(dbReq.PushRoutes, ",")
		}
		// For overlay_clients: use interface push_routes if client has none.
		// Include IPv6 catch-all (::/1 + 8000::/1) when the interface has IPv6
		// configured; without this, dual-stack clients leak IPv6 traffic via
		// their native LAN instead of the tunnel (security-critical).
		if iface.InterfaceRole == "overlay_clients" {
			if _, hasPR := ccdData["push_routes"]; !hasPR {
				if len(iface.PushRoutes) > 0 {
					ccdData["push_routes"] = strings.Join(iface.PushRoutes, ",")
				} else {
					pushRoutesDefault := "0.0.0.0/1,128.0.0.0/1"
					if srvV6, ok := ccdData["server_ipv6"].(string); ok && srvV6 != "" {
						pushRoutesDefault += ",::/1,8000::/1"
					}
					ccdData["push_routes"] = pushRoutesDefault
				}
			}
		}
		// Add iroutes if present
		if len(dbReq.IRoute) > 0 {
			ccdData["iroutes"] = strings.Join(dbReq.IRoute, ",")
		}
		// Send interface DNS servers
		resolvedCCDDNS := g.resolveOpenVPNPushDNS(r.Context(), iface.PushDNS, iface.AgentID)
		if len(resolvedCCDDNS) > 0 {
			ccdData["push_dns"] = strings.Join(resolvedCCDDNS, ",")
		}
		// Read redirect-gateway from server config
		if rgw := readRedirectGatewayFromConfig(iface.InterfaceName); rgw != "" {
			ccdData["redirect_gateway"] = rgw
		}
		// For overlay_clients: always push redirect-gateway. When the
		// interface has IPv6, add the "ipv6" modifier so the client also
		// installs a tunnel-default for IPv6 (prevents native-WiFi leak).
		if iface.InterfaceRole == "overlay_clients" {
			if _, hasRGW := ccdData["redirect_gateway"]; !hasRGW {
				rgw := "redirect-gateway def1 bypass-dhcp"
				if srvV6, ok := ccdData["server_ipv6"].(string); ok && srvV6 != "" {
					rgw = "redirect-gateway def1 ipv6 bypass-dhcp"
				}
				ccdData["redirect_gateway"] = rgw
			}
		}

		// IPv6 leak-prevention policy. Two states, both enforced via the
		// CCD push so it applies regardless of whether the client uses our
		// own client app or a stock OpenVPN client:
		//
		//   interface has server_network_ipv6 set (server_ipv6 in CCD):
		//     route all v6 through tunnel via redirect-gateway-ipv6 plus
		//     route-ipv6 ::/0. Even with ULA-only addressing the packet
		//     hits the tunnel; if the agent has no global v6 to NAT to,
		//     the packet dies at the agent — which is the desired
		//     defence-in-depth outcome (no leak).
		//
		//   interface has no IPv6 configured:
		//     push block-ipv6 so the client installs reject routes for
		//     ::/0 OUTSIDE the tunnel. AAAA lookups go nowhere, apps fall
		//     back to v4. Without this directive the client falls through
		//     to its native interface for any IPv6 traffic — that's the
		//     home-network leak Alice-MacBook-Shielded reproduced on
		//     ovnShield1 before this change.
		if srvV6, ok := ccdData["server_ipv6"].(string); ok && srvV6 != "" {
			ccdData["push_route_ipv6_default"] = "::/0"
			ccdData["push_redirect_gateway_ipv6"] = true
		} else {
			ccdData["block_ipv6"] = true
		}
		// Pass interface_role for MTU optimization (overlay_clients need reduced MTU)
		ccdData["interface_role"] = iface.InterfaceRole
		// Fetch excluded networks for client-side local routing (net_gateway)
		routingMgr := NewOverlayClientRoutingManager(g)
		excludedNets, exclErr := routingMgr.GetPeerBypassNetworks(r.Context(), createdClientID, "excluded")
		if exclErr == nil && len(excludedNets) > 0 {
			var cidrs []string
			for _, n := range excludedNets {
				if n.Enabled {
					cidrs = append(cidrs, n.Network)
				}
			}
			if len(cidrs) > 0 {
				ccdData["excluded_networks"] = strings.Join(cidrs, ",")
			}
		}

		if err := g.SendCommandToAgent(iface.AgentID, ccdData); err != nil {
			logger.Warning("Failed to send CCD create to agent: %v", err)
		} else {
			logger.Info("CCD file created on agent for client %s (persistent_tunnel=%v)",
				req.ClientName, persistentTunnel)
		}
	}()

	// Fetch updated client
	updatedClient, err := clientRepo.GetByID(r.Context(), created.ID)
	if err != nil {
		logger.Error("Failed to fetch updated client: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Client created but failed to fetch updated data", nil)
		return
	}

	logger.Info("Successfully created client %s with certificate (serial: %s)", req.ClientName, serialNumber)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertOpenVPNClientToResponse(*updatedClient))
}

// HandleUpdateOpenVPNClient updates an OpenVPN client.
// PUT /api/v1/openvpn/clients/{id}
func (g *Gateway) HandleUpdateOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "openvpn", resolveOVPNClientInterface(r.Context(), g.dbManager.GetDB(), id)) {
		return
	}

	var req OpenVPNClientCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	existing, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	clientType := req.ClientType
	if clientType == "" {
		clientType = existing.ClientType
	}

	// Determine assigned IP (prefer static_ip over assigned_ip for frontend compatibility)
	assignedIP := req.StaticIP
	if assignedIP == "" {
		assignedIP = req.AssignedIP
	}
	assignedIPv6 := req.StaticIPIPv6
	if assignedIPv6 == "" {
		assignedIPv6 = req.AssignedIPIPv6
	}

	// Reject collisions with OTHER clients on the same interface. Self-IP
	// updates (same ID keeping its existing IP) are allowed via the `id !=`
	// guard. See matching block in HandleCreateOpenVPNClient for rationale.
	if assignedIP != "" {
		var existingID int
		var existingName string
		err := repository.NewOpenVPNSQL(g.dbManager.GetDB()).
			FindOpenVPNClientByIPExcludingRow(r.Context(), existing.InterfaceID, assignedIP, existing.ID).Scan(&existingID, &existingName)
		if err == nil {
			respondWithError(w, http.StatusConflict,
				fmt.Sprintf("Assigned IP %s already used by client %q on this interface", assignedIP, existingName), nil)
			return
		}
	}
	if assignedIPv6 != "" {
		var existingID int
		var existingName string
		err := repository.NewOpenVPNSQL(g.dbManager.GetDB()).
			FindOpenVPNClientByIPv6ExcludingRow(r.Context(), existing.InterfaceID, assignedIPv6, existing.ID).Scan(&existingID, &existingName)
		if err == nil {
			respondWithError(w, http.StatusConflict,
				fmt.Sprintf("Assigned IPv6 %s already used by client %q on this interface", assignedIPv6, existingName), nil)
			return
		}
	}

	// Determine persistent tunnel setting (keep existing if not specified)
	persistentTunnel := existing.PersistentTunnel
	if req.PersistentTunnel != nil {
		persistentTunnel = *req.PersistentTunnel
	}

	// Determine push routes (keep existing if not provided in request)
	pushRoutes := req.PushRoutes
	if len(pushRoutes) == 0 {
		pushRoutes = existing.PushRoutes
	}
	iroutes := req.IRoutes
	if len(iroutes) == 0 {
		iroutes = existing.IRoute
	}

	// Allow client name update if provided
	clientName := existing.ClientName
	nameChanged := req.ClientName != "" && req.ClientName != existing.ClientName
	if nameChanged {
		clientName = req.ClientName
	}

	// If the client is being renamed, reissue its cert with the new CN BEFORE
	// the DB row's client_name is overwritten. The OpenVPN server's CCD
	// lookup keys off cert CN, so without this the renamed client downloads
	// a fresh .ovpn but the embedded cert silently fails to receive any
	// push-options (split-tunnel, redirect-gateway, DNS) — connection goes
	// up but routing is broken.
	//
	// On any reissue failure we abort the whole update so the DB stays
	// consistent with what the agent's swanctl/openvpn server has loaded.
	if nameChanged {
		if err := g.regenerateOpenVPNClientCertForRename(r.Context(), id, clientName); err != nil {
			logger.Error("OpenVPN cert reissue failed for client %d rename to %q: %v", id, clientName, err)
			respondWithError(w, http.StatusInternalServerError,
				"Client rename aborted: certificate reissue failed: "+err.Error(), nil)
			return
		}
	}

	dbReq := &CreateOpenVPNClientRequest{
		InterfaceID:      existing.InterfaceID,
		ClientName:       clientName,
		ClientType:       clientType,
		PersistentTunnel: persistentTunnel,
		OVPNClientCCD: OVPNClientCCD{
			PushRoutes: pushRoutes,
			IRoute:     iroutes,
		},
	}

	// Set assigned IPs (use new value or keep existing)
	if assignedIP != "" {
		dbReq.AssignedIP = &assignedIP
	} else if existing.AssignedIP != nil {
		dbReq.AssignedIP = existing.AssignedIP
	}
	if assignedIPv6 != "" {
		dbReq.AssignedIPIPv6 = &assignedIPv6
	} else if existing.AssignedIPIPv6 != nil {
		dbReq.AssignedIPIPv6 = existing.AssignedIPIPv6
	}

	if req.UserID != "" {
		dbReq.UserID = &req.UserID
	} else if existing.UserID != nil {
		dbReq.UserID = existing.UserID
	}

	updated, err := repo.Update(r.Context(), id, dbReq)
	if err != nil {
		logger.Error("Failed to update client: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update client", nil)
		return
	}

	// Regenerate .ovpn config file to include updated settings (e.g., persistent_tunnel)
	configGenerator := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	if err := configGenerator.UpdateClientConfigFile(r.Context(), id); err != nil {
		logger.Warning("Failed to regenerate config file after update: %v", err)
		// Don't fail the request, config can be regenerated later
	}

	// Update CCD file on agent (for server-side push options like persistent_tunnel)
	// Get interface to determine agent_id
	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	existingClientID := id
	if iface, err := interfaceRepo.GetByID(r.Context(), existing.InterfaceID); err == nil {
		// Send CCD update asynchronously (non-blocking)
		go func() {
			ccdData := map[string]interface{}{
				"command":           "openvpn_update_client_ccd",
				"interface_name":    iface.InterfaceName,
				"client_name":       clientName,
				"persistent_tunnel": persistentTunnel,
			}
			// Add assigned IP if present
			if dbReq.AssignedIP != nil && *dbReq.AssignedIP != "" {
				ccdData["assigned_ip"] = *dbReq.AssignedIP
				for k, v := range g.buildOpenVPNCCDIPv6Fields(context.Background(), iface.ID, *dbReq.AssignedIP) {
					ccdData[k] = v
				}
			}
			// Send push_routes
			pushRoutes := strings.Join(dbReq.PushRoutes, ",")
			if pushRoutes != "" {
				ccdData["push_routes"] = pushRoutes
			}
			// For overlay_clients: use interface push_routes if client has none.
			// Include IPv6 catch-all (::/1 + 8000::/1) when the interface has
			// IPv6 configured — without it, dual-stack clients leak IPv6
			// traffic via native LAN (security-critical).
			if iface.InterfaceRole == "overlay_clients" && pushRoutes == "" {
				if len(iface.PushRoutes) > 0 {
					ccdData["push_routes"] = strings.Join(iface.PushRoutes, ",")
				} else {
					pushRoutesDefault := "0.0.0.0/1,128.0.0.0/1"
					if srvV6, ok := ccdData["server_ipv6"].(string); ok && srvV6 != "" {
						pushRoutesDefault += ",::/1,8000::/1"
					}
					ccdData["push_routes"] = pushRoutesDefault
				}
			}
			// Always send iroutes (even if empty) so agent can clear them
			ccdData["iroutes"] = strings.Join(dbReq.IRoute, ",")
			// Send interface DNS servers
			resolvedCCDUpdateDNS := g.resolveOpenVPNPushDNS(r.Context(), iface.PushDNS, iface.AgentID)
			if len(resolvedCCDUpdateDNS) > 0 {
				ccdData["push_dns"] = strings.Join(resolvedCCDUpdateDNS, ",")
			}
			// Read redirect-gateway from server config
			if rgw := readRedirectGatewayFromConfig(iface.InterfaceName); rgw != "" {
				ccdData["redirect_gateway"] = rgw
			}
			// For overlay_clients: always push redirect-gateway. When the
			// interface has IPv6, add the "ipv6" modifier so the client
			// also installs a tunnel-default for IPv6 (no LAN leak).
			if iface.InterfaceRole == "overlay_clients" {
				if _, hasRGW := ccdData["redirect_gateway"]; !hasRGW {
					rgw := "redirect-gateway def1 bypass-dhcp"
					if srvV6, ok := ccdData["server_ipv6"].(string); ok && srvV6 != "" {
						rgw = "redirect-gateway def1 ipv6 bypass-dhcp"
					}
					ccdData["redirect_gateway"] = rgw
				}
			}
			// Pass interface_role for MTU optimization
			ccdData["interface_role"] = iface.InterfaceRole
			// Fetch excluded networks for client-side local routing (net_gateway)
			routingMgr := NewOverlayClientRoutingManager(g)
			excludedNets, exclErr := routingMgr.GetPeerBypassNetworks(r.Context(), existingClientID, "excluded")
			if exclErr == nil && len(excludedNets) > 0 {
				var cidrs []string
				for _, n := range excludedNets {
					if n.Enabled {
						cidrs = append(cidrs, n.Network)
					}
				}
				if len(cidrs) > 0 {
					ccdData["excluded_networks"] = strings.Join(cidrs, ",")
				}
			}

			if err := g.SendCommandToAgent(iface.AgentID, ccdData); err != nil {
				logger.Warning("Failed to send CCD update to agent: %v", err)
			} else {
				logger.Info("CCD update sent to agent for client %s (persistent_tunnel=%v)",
					existing.ClientName, persistentTunnel)
			}
		}()
	} else {
		logger.Warning("Failed to get interface for CCD update: %v", err)
	}

	// Trigger Shield bypass network update if push_routes changed
	// This updates ip rules on the agent for active shield-provider links
	if len(dbReq.PushRoutes) > 0 {
		clientID := id // capture for goroutine
		go func() {
			ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
			defer cancel()
			logger.Info("Triggering Shield bypass network update for OpenVPN client %d", clientID)
			g.TriggerShieldBypassNetworkUpdateForClient(ctx, clientID, "openvpn")
		}()
	}

	// Fetch updated client with regenerated config
	updated, err = repo.GetByID(r.Context(), id)
	if err != nil {
		logger.Error("Failed to fetch updated client: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Client updated but failed to fetch updated data", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertOpenVPNClientToResponse(*updated))
}

// HandleDeleteOpenVPNClient deletes an OpenVPN client.
// DELETE /api/v1/openvpn/clients/{id}
// Uses mark-then-delete pattern: marks as pending_deletion, sends agent command,
// then deletes from DB only on agent success.
func (g *Gateway) HandleDeleteOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "openvpn", resolveOVPNClientInterface(r.Context(), g.dbManager.GetDB(), id)) {
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	// Check if already pending deletion
	if client.PendingDeletion {
		respondWithError(w, http.StatusConflict, "Client deletion already in progress", nil)
		return
	}

	// Get interface info for agent communication
	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
	if err != nil {
		logger.Error("Failed to get interface %d: %v", client.InterfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		// No agent connected - delete directly from DB
		logger.Warning("Agent %s not connected, deleting client %d directly from DB", iface.AgentID, id)
		if err := repo.Delete(r.Context(), id); err != nil {
			logger.Error("Failed to delete client: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to delete client", nil)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": "Client deleted successfully (agent offline)",
		})
		return
	}

	// Mark as pending deletion
	if err := repo.SetPendingDeletion(r.Context(), id, true); err != nil {
		logger.Error("Failed to mark client as pending deletion: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to initiate deletion", nil)
		return
	}

	// Send delete command to agent and wait for response
	msg := GatewayMessage{
		Type:      "openvpn_delete_client",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"client_name":    client.ClientName,
			"client_id":      id,
		},
	}

	resp, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		// Agent command failed - rollback pending_deletion
		logger.Error("Agent command failed for client %d deletion: %v", id, err)
		_ = repo.SetPendingDeletion(r.Context(), id, false)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete client on agent", err)
		return
	}

	// Check agent response
	if resp != nil && resp.Data != nil {
		if success, ok := resp.Data["success"].(bool); ok && !success {
			// Agent reported failure - rollback
			errMsg := "unknown error"
			if errStr, ok := resp.Data["error"].(string); ok {
				errMsg = errStr
			}
			logger.Error("Agent reported failure for client %d deletion: %s", id, errMsg)
			_ = repo.SetPendingDeletion(r.Context(), id, false)
			respondWithError(w, http.StatusInternalServerError, "Agent failed to delete client: "+errMsg, nil)
			return
		}
	}

	// Agent success - delete from database
	if err := repo.Delete(r.Context(), id); err != nil {
		logger.Error("Failed to delete client from DB after agent success: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to complete deletion", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Client deleted successfully",
	})
}

// HandleDisconnectOpenVPNClient forcefully disconnects an OpenVPN client.
// POST /api/v1/openvpn/clients/{id}/disconnect
func (g *Gateway) HandleDisconnectOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	if !client.IsConnected {
		respondWithError(w, http.StatusBadRequest, "Client is not connected", nil)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", client.InterfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_disconnect_client",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"client_name":    client.ClientName,
		},
	}

	_, _ = g.sendCommandWithTimeout(agent, msg, 10*time.Second)

	disconnectStatus := &ConnectionStatusUpdate{
		IsConnected:    false,
		RealAddress:    "",
		VirtualAddress: "",
		BytesReceived:  0,
		BytesSent:      0,
	}

	_ = repo.UpdateConnectionStatusByCommonName(r.Context(), client.InterfaceID, client.ClientName, disconnectStatus)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Client disconnected successfully",
	})
}

// HandleRegenerateOpenVPNClientCert regenerates a client certificate.
// POST /api/v1/openvpn/clients/{id}/regenerate-cert
// This is also used to generate a certificate for clients that don't have one yet.
func (g *Gateway) HandleRegenerateOpenVPNClientCert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	if client.CertificateRevoked {
		respondWithError(w, http.StatusBadRequest, "Cannot regenerate certificate for revoked client", nil)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", client.InterfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// Get CA data for certificate generation
	if iface.CAID == nil {
		respondWithError(w, http.StatusBadRequest, "Interface has no CA configured", nil)
		return
	}

	caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := caRepo.GetByID(r.Context(), *iface.CAID)
	if err != nil {
		logger.Error("Failed to get CA %d: %v", *iface.CAID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	// CA key: decrypted tolerantly -- handles plaintext PEM as well as
	// master-key and agent-key envelopes (key_material.go).
	caKey := g.decryptKeyMaterial(ca.AgentID, ca.CAKeyEncrypted)

	// Send certificate generation request to Agent (SYNCHRONOUS)
	msg := GatewayMessage{
		Type:      "openvpn_create_client",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"client_name":    client.ClientName,
			"client_type":    client.ClientType,
			"ca_id":          *iface.CAID,
			"ca_cert":        ca.CACert,
			"ca_key":         caKey,
			"days_valid":     365,
		},
	}

	logger.Info("Sending certificate generation request to agent for client %s (regenerate)", client.ClientName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Agent certificate generation failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Certificate generation failed", err)
		return
	}

	// Process agent response
	if resp == nil || resp.Data == nil {
		logger.Error("Empty response from agent for certificate generation")
		respondWithError(w, http.StatusInternalServerError, "Empty response from agent", nil)
		return
	}

	success, _ := resp.Data["success"].(bool)
	if !success {
		errMsg, _ := resp.Data["error"].(string)
		logger.Error("Agent reported failure: %s", errMsg)
		respondWithError(w, http.StatusInternalServerError, "Certificate generation failed: "+errMsg, nil)
		return
	}

	// Extract certificate data from agent response
	result, ok := resp.Data["result"].(map[string]interface{})
	if !ok {
		logger.Error("Invalid result format from agent")
		respondWithError(w, http.StatusInternalServerError, "Invalid response format from agent", nil)
		return
	}

	certPEM, _ := result["certificate_pem"].(string)
	keyPEM, _ := result["private_key_pem"].(string)
	serialNumber, _ := result["serial_number"].(string)
	fingerprint, _ := result["fingerprint"].(string)
	issuedAtUnix, _ := result["issued_at"].(float64)
	expiresAtUnix, _ := result["expires_at"].(float64)

	if certPEM == "" || keyPEM == "" {
		logger.Error("Agent returned empty certificate or key")
		respondWithError(w, http.StatusInternalServerError, "Agent returned empty certificate data", nil)
		return
	}

	// Update client with certificate data
	issuedAt := time.Unix(int64(issuedAtUnix), 0)
	expiresAt := time.Unix(int64(expiresAtUnix), 0)

	encKeyPEM := keyPEM
	if enc, encErr := g.agentKeyManager.EncryptKey(keyPEM); encErr == nil {
		encKeyPEM = enc
	} else {
		logger.Error("Failed to encrypt OpenVPN client key: %v", encErr)
	}
	certUpdate := &UpdateCertificateRequest{
		CertificateCN:       client.ClientName,
		CertificateSerial:   serialNumber,
		Fingerprint:         fingerprint,
		IssuedAt:            issuedAt,
		ExpiresAt:           expiresAt,
		CertificatePEM:      certPEM,
		PrivateKeyEncrypted: encKeyPEM,
	}

	if err := repo.UpdateCertificate(r.Context(), id, certUpdate); err != nil {
		logger.Error("Failed to update client certificate: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save certificate", nil)
		return
	}

	// Propagate the freshly-issued cert blob to every matched clone-side
	// openvpn_clients row across all twin pairs of this interface. Best-
	// effort async — a failed propagation never fails the source-side
	// regenerate. Without this the clone keeps the stale cert blob;
	// connect-time validation would still pass (CA is shared from initial
	// twin) but the clone's download endpoint would serve the old cert.
	go g.propagateOpenVPNClientCertToTwins(context.Background(), id)

	// Regenerate .ovpn config file
	configGenerator := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	if err := configGenerator.UpdateClientConfigFile(r.Context(), id); err != nil {
		logger.Warning("Failed to regenerate config file: %v", err)
	}

	// Fetch updated client
	updated, err := repo.GetByID(r.Context(), id)
	if err != nil {
		logger.Error("Failed to fetch updated client: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Certificate saved but failed to fetch updated data", nil)
		return
	}

	logger.Info("Certificate generated successfully for client %s", client.ClientName)
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertOpenVPNClientToResponse(*updated))
}

// HandleTriggerMissingOpenVPNRouting triggers auto-routing for connected OpenVPN clients
// that don't have routing rules yet. This is useful after switching from Shield-Provider
// Link to Overlay Client Routing for already connected clients.
// POST /api/v1/openvpn/routing/trigger-missing
func (g *Gateway) HandleTriggerMissingOpenVPNRouting(w http.ResponseWriter, r *http.Request) {
	triggered, err := g.TriggerMissingOpenVPNRouting()
	if err != nil {
		logger.Error("Failed to trigger missing OpenVPN routing: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to trigger routing", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"triggered": triggered,
		"message":   "Routing triggered for connected clients without rules",
	})
}

// HandleRepairEmptyOpenVPNRouting repairs OpenVPN clients that have routing rules
// in the database but empty routing tables in the kernel.
// POST /api/v1/openvpn/routing/repair-empty
func (g *Gateway) HandleRepairEmptyOpenVPNRouting(w http.ResponseWriter, r *http.Request) {
	repaired, err := g.RepairEmptyOpenVPNRoutingTables()
	if err != nil {
		logger.Error("Failed to repair empty OpenVPN routing tables: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to repair routing", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"repaired": repaired,
		"message":  "Routing repaired for clients with empty kernel tables",
	})
}
