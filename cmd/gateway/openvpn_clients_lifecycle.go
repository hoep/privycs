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
// openvpnServerConfigDir returns the directory holding per-interface OpenVPN
// server .conf files. Default is the production path; an env override lets
// hermetic tests point it at a temp dir (the default keeps runtime behavior
// byte-identical). Mirrors the ipsecCertDir()/stateDir() seam pattern.
func openvpnServerConfigDir() string {
	if d := os.Getenv("PRIVYCS_OPENVPN_SERVER_DIR"); d != "" {
		return d
	}
	return "/etc/openvpn/server"
}

// applyOpenVPNClientCCDSync pushes a per-client CCD payload to the owning agent
// and WAITS for the agent's answer instead of treating a successful socket write
// as a successful CCD update.
//
// The CCD carries the client's entire routing contract: ifconfig-push, push
// routes, iroutes, push_dns, the redirect-gateway directive, the net_gateway
// exceptions for excluded networks and the IPv6 leak-prevention policy. The
// agent rewrites the file wholesale and emits push-reset as soon as push_routes
// is present, so a CCD that never lands does not leave the previous state in
// place -- the client silently connects with server-default routing. Dispatching
// this fire-and-forget meant the API reported the routing as configured while
// nothing existed on the agent: the same defect class as the twin bypass bugs.
//
// Both call sites are admin-initiated HTTP handlers (create/update client) with
// an operator waiting on the response, so blocking on the round-trip is safe --
// this is not a hot path and not a worker loop. The agent answers Success:false
// on a failed mkdir/tee and Success:true only after the file is on disk, so its
// reply is worth reading. A failure is additionally raised as an operator-facing
// notification, because an honest error that only reaches the log is still a
// silent failure.
func (g *Gateway) applyOpenVPNClientCCDSync(agentID string, ccdData map[string]interface{}) error {
	if err := g.sendOverlayRoutingCommandSync(agentID, ccdData); err != nil {
		g.reportOverlayRoutingFailure(agentID, ccdData, err)
		return err
	}
	logger.Info("CCD applied by agent %s for client %v", agentID, ccdData["client_name"])
	return nil
}

func readRedirectGatewayFromConfig(interfaceName string) string {
	confPath := fmt.Sprintf("%s/%s.conf", openvpnServerConfigDir(), interfaceName)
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

// HandleCreateOpenVPNClient creates a new OpenVPN client.
// POST /api/v1/openvpn/interfaces/{id}/clients
// This handler:
// 1. Creates client entry in DB
// 2. Fetches CA data from DB
// 3. Sends certificate generation request to Agent (SYNC)
// 4. Stores generated certificate in DB
// 5. Generates .ovpn config file
func (g *Gateway) HandleCreateOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	// Work stored after the site has generated the client certificate uses
	// persistCtx, which does not end when the client disconnects. With the
	// request context, leaving the page while the site worked left a client
	// row without its certificate (an unusable config), and even the cleanup
	// on failure could not run.
	persistCtx := context.WithoutCancel(r.Context())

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
		respondSiteOffline(w)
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

	serverV4, serverV6 := openvpnServerCIDRs(iface)
	for _, c := range []struct{ addr, server string }{{assignedIP, serverV4}, {assignedIPv6, serverV6}} {
		if c.addr == "" {
			continue
		}
		if verr := validateOpenVPNClientAddress(c.addr, c.server); verr != nil {
			respondWithError(w, http.StatusBadRequest, "static_ip: "+verr.Error(), nil)
			return
		}
	}
	if req.PushRoutes, err = normalizeOpenVPNClientRoutes("push_routes", req.PushRoutes); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if req.IRoutes, err = normalizeOpenVPNClientRoutes("iroutes", req.IRoutes); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if ve := services.ValidateExpiresAtFuture(req.ExpiresAt, time.Now()); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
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

	if req.ExpiresAt != nil {
		if err := clientRepo.SetExpiry(persistCtx, created.ID, req.ExpiresAt); err != nil {
			logger.Error("OpenVPN client %d: %v", created.ID, err)
			_ = clientRepo.Delete(persistCtx, created.ID)
			respondWithError(w, http.StatusInternalServerError, "Failed to store the access duration", nil)
			return
		}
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
			"days_valid":              g.deviceCertDays(r.Context(), ca.CACert),
			"tls_mode":                iface.TLSMode,
			"tls_crypt_v2_server_key": tlsCryptV2ServerKey,
		},
	}

	logger.Info("Sending certificate generation request to agent for client %s", req.ClientName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Agent certificate generation failed: %v", err)
		// Delete the client entry since cert generation failed
		_ = clientRepo.Delete(persistCtx, created.ID)
		respondWithError(w, http.StatusInternalServerError, "Certificate generation failed", err)
		return
	}

	// Process agent response
	if resp == nil || resp.Data == nil {
		logger.Error("Empty response from agent for certificate generation")
		_ = clientRepo.Delete(persistCtx, created.ID)
		respondWithError(w, http.StatusInternalServerError, "Empty response from agent", nil)
		return
	}

	success, _ := resp.Data["success"].(bool)
	if !success {
		errMsg, _ := resp.Data["error"].(string)
		logger.Error("Agent reported failure: %s", errMsg)
		_ = clientRepo.Delete(persistCtx, created.ID)
		respondWithError(w, http.StatusInternalServerError, "Certificate generation failed: "+errMsg, nil)
		return
	}

	// Extract certificate data from agent response
	result, ok := resp.Data["result"].(map[string]interface{})
	if !ok {
		logger.Error("Invalid result format from agent")
		_ = clientRepo.Delete(persistCtx, created.ID)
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
		_ = clientRepo.Delete(persistCtx, created.ID)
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
	err = clientRepo.UpdateCertificate(persistCtx, created.ID, &UpdateCertificateRequest{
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
			if err := clientRepo.UpdateTLSCryptV2ClientKey(persistCtx, created.ID, v2ClientKey); err != nil {
				logger.Error("Failed to store TLS-Crypt-v2 client key for client %d: %v", created.ID, err)
			}
		} else {
			logger.Warning("tls-crypt-v2 interface but agent returned no client key for client %s", req.ClientName)
		}
	}

	// Generate .ovpn config file
	configGenerator := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	if err := configGenerator.UpdateClientConfigFile(persistCtx, created.ID); err != nil {
		logger.Warning("Failed to generate config file: %v", err)
		// Don't fail the request, config can be regenerated later
	}

	// Create CCD file on agent (for server-side push options like persistent_tunnel).
	//
	// This runs SYNCHRONOUSLY and its answer is read. It used to be dispatched from
	// a goroutine that (a) never looked at the agent's reply and (b) captured
	// r.Context(), which the server cancels the moment this handler returns -- so
	// the push_dns and excluded_networks lookups below raced against their own
	// context being cancelled and could silently drop both from the payload. With
	// push_routes present the agent emits push-reset, so a payload that lost
	// push_dns / excluded_networks does not merge with the server config, it erases
	// it: full tunnel, no resolver, no net_gateway exceptions. Running inline keeps
	// the request context alive and makes a failed CCD an error the operator sees.
	ccdErr := g.triggerExcludedNetworkCCDUpdate(persistCtx, created.ID)
	if ccdErr != nil {
		// The client and its certificate genuinely exist -- the agent issued the
		// cert in the synchronous round-trip above -- so the row is NOT deleted:
		// that would revoke a valid identity over a routing failure and lose the
		// key. What does not exist is the client's routing. Report exactly that,
		// and say the client was created so the operator does not retry the
		// create (which would collide on the name) instead of retrying the push.
		logger.Error("CCD not applied for new client %s: %v", req.ClientName, ccdErr)
		respondWithError(w, http.StatusInternalServerError,
			fmt.Sprintf("Client %q was created, but its routing configuration (CCD) was not applied by the agent: %v. "+
				"The client would connect with server-default routing. Save the client again to retry the push.",
				req.ClientName, ccdErr), nil)
		return
	}

	// Fetch updated client
	updatedClient, err := clientRepo.GetByID(persistCtx, created.ID)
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

	var req OpenVPNClientUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// What follows spans several round trips to the site; leaving the page
	// must not stop it half-way.
	ctx := context.WithoutCancel(r.Context())
	defer lockChange("openvpn-client", id)()
	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	existing, err := repo.GetByID(ctx, id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}
	iface, err := NewOpenVPNInterfacesRepository(g.dbManager.GetDB()).GetByID(ctx, existing.InterfaceID)
	if err != nil {
		logger.Error("Failed to get interface of client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	dbReq, status, err := g.openvpnClientUpdate(ctx, existing, iface, &req)
	if err != nil {
		respondWithError(w, status, err.Error(), nil)
		return
	}

	// A new name needs a new certificate BEFORE the row is renamed: the server
	// finds the client's settings by the certificate's CN. On any failure the
	// whole update is dropped, so database and site stay consistent.
	renamed := dbReq.ClientName != existing.ClientName
	if renamed {
		if err := g.regenerateOpenVPNClientCertForRename(ctx, id, dbReq.ClientName); err != nil {
			logger.Error("OpenVPN cert reissue failed for client %d rename to %q: %v", id, dbReq.ClientName, err)
			respondWithError(w, http.StatusInternalServerError,
				"Client rename aborted: certificate reissue failed: "+err.Error(), nil)
			return
		}
	}

	if _, err = repo.Update(ctx, id, dbReq); err != nil {
		logger.Error("Failed to update client: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update client", nil)
		return
	}
	if req.ClearExpiry || req.ExpiresAt != nil {
		expiresAt := req.ExpiresAt
		if req.ClearExpiry {
			expiresAt = nil
		}
		if err := repo.SetExpiry(ctx, id, expiresAt); err != nil {
			logger.Error("OpenVPN client %d: %v", id, err)
			respondWithError(w, http.StatusInternalServerError, "The client was updated, but not its access duration", nil)
			return
		}
	}

	// Regenerate .ovpn config file to include updated settings (e.g., persistent_tunnel)
	configGenerator := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	if err := configGenerator.UpdateClientConfigFile(ctx, id); err != nil {
		logger.Warning("Failed to regenerate config file after update: %v", err)
		// Don't fail the request, config can be regenerated later
	}

	// Apply the settings on the site (CCD file) and read its answer. The row
	// has already been rewritten; if the CCD never lands, the database
	// describes routing the client does not have, so success is not reported.
	if ccdErr := g.triggerExcludedNetworkCCDUpdate(ctx, id); ccdErr != nil {
		logger.Error("CCD not applied for client %s (id=%d): %v", dbReq.ClientName, id, ccdErr)
		respondWithError(w, http.StatusInternalServerError,
			fmt.Sprintf("Client %q was updated in the database, but the new routing configuration (CCD) was not applied by the agent: %v. "+
				"The client is still running the previous routing. Save again to retry.", dbReq.ClientName, ccdErr), nil)
		return
	}

	warning := ""
	if renamed {
		warning = g.revokeReplacedOpenVPNCert(ctx, iface, existing)
		g.removeRenamedOpenVPNClientFiles(iface, existing.ClientName)
	}

	// Trigger Shield bypass network update if push_routes changed.
	// This updates ip rules on the agent for active shield-provider links.
	// The context is deliberately NOT derived from r.Context(): the server cancels
	// the request context as soon as this handler returns, which would kill the
	// trigger before it reached the agent.
	if len(dbReq.PushRoutes) > 0 || len(existing.PushRoutes) > 0 {
		clientID := id // capture for goroutine
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			logger.Info("Triggering Shield bypass network update for OpenVPN client %d", clientID)
			g.TriggerShieldBypassNetworkUpdateForClient(ctx, clientID, "openvpn")
		}()
	}

	// Fetch updated client with regenerated config
	updated, err := repo.GetByID(ctx, id)
	if err != nil {
		logger.Error("Failed to fetch updated client: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Client updated but failed to fetch updated data", nil)
		return
	}

	resp := convertOpenVPNClientToResponse(*updated)
	resp.Warning = warning
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, resp)
}

// openvpnClientUpdate checks an update request against the stored client and
// returns the complete new row. Absent fields keep their value, empty ones
// clear it. On error the status says whose fault it is.
func (g *Gateway) openvpnClientUpdate(ctx context.Context, existing *OpenVPNClient, iface *OpenVPNInterface, req *OpenVPNClientUpdateRequest) (*CreateOpenVPNClientRequest, int, error) {
	out := &CreateOpenVPNClientRequest{
		InterfaceID:       existing.InterfaceID,
		ClientName:        existing.ClientName,
		ClientType:        existing.ClientType,
		UserID:            existing.UserID,
		PersistentTunnel:  existing.PersistentTunnel,
		OVPNClientNetwork: existing.OVPNClientNetwork,
		OVPNClientCCD:     existing.OVPNClientCCD,
	}
	bad := func(err error) (*CreateOpenVPNClientRequest, int, error) { return nil, http.StatusBadRequest, err }

	if req.ClientName != nil && *req.ClientName != "" && *req.ClientName != existing.ClientName {
		if ve := services.ValidateOpenVPNClientName(*req.ClientName); ve != nil {
			return bad(errors.New(ve.Msg))
		}
		other, err := NewOpenVPNClientsRepository(g.dbManager.GetDB()).GetByName(ctx, existing.InterfaceID, *req.ClientName)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			logger.Error("OpenVPN client name lookup: %v", err)
			return nil, http.StatusInternalServerError, errors.New("failed to check the new name")
		}
		if other != nil {
			return nil, http.StatusConflict, errors.New("a client with this name already exists on this interface")
		}
		out.ClientName = *req.ClientName
	}
	if req.ClientType != nil && *req.ClientType != "" {
		out.ClientType = *req.ClientType
	}
	if req.UserID != nil {
		out.UserID = nil
		if *req.UserID != "" {
			out.UserID = req.UserID
		}
	}
	if req.PersistentTunnel != nil {
		out.PersistentTunnel = *req.PersistentTunnel
	}

	var err error
	if req.PushRoutes != nil {
		if out.PushRoutes, err = normalizeOpenVPNClientRoutes("push_routes", *req.PushRoutes); err != nil {
			return bad(err)
		}
	}
	if req.IRoutes != nil {
		if out.IRoute, err = normalizeOpenVPNClientRoutes("iroutes", *req.IRoutes); err != nil {
			return bad(err)
		}
	}
	if !req.ClearExpiry {
		if ve := services.ValidateExpiresAtFuture(req.ExpiresAt, time.Now()); ve != nil {
			return bad(errors.New(ve.Msg))
		}
	}

	if status, err := g.openvpnClientUpdateAddresses(ctx, existing, iface, req, out); err != nil {
		return nil, status, err
	}
	return out, http.StatusOK, nil
}

// openvpnClientUpdateAddresses applies the address part of an update to out.
func (g *Gateway) openvpnClientUpdateAddresses(ctx context.Context, existing *OpenVPNClient, iface *OpenVPNInterface, req *OpenVPNClientUpdateRequest, out *CreateOpenVPNClientRequest) (int, error) {
	stored := func(p *string) string {
		if p == nil {
			return ""
		}
		return stripHostPrefix(*p)
	}
	pick := func(p, alias *string) (string, bool) {
		if p == nil {
			p = alias
		}
		if p == nil {
			return "", false
		}
		return stripHostPrefix(strings.TrimSpace(*p)), true
	}
	oldV4, oldV6 := stored(existing.AssignedIP), stored(existing.AssignedIPIPv6)
	v4, v4Set := pick(req.StaticIP, req.AssignedIP)
	v6, v6Set := pick(req.StaticIPIPv6, req.AssignedIPIPv6)
	v4Changed := v4Set && v4 != oldV4
	v6Changed := v6Set && v6 != oldV6
	if !v4Changed && !v6Changed {
		return http.StatusOK, nil
	}
	if v4Changed && v4 == "" && iface.InterfaceRole == "overlay_clients" {
		return http.StatusBadRequest, errors.New("a client with VPN exit routing needs a static IP address")
	}
	serverV4, serverV6 := openvpnServerCIDRs(iface)
	ovRepo := repository.NewOpenVPNSQL(g.dbManager.GetDB())

	if v4Changed {
		out.AssignedIP = nil
		if v4 != "" {
			if err := validateOpenVPNClientAddress(v4, serverV4); err != nil {
				return http.StatusBadRequest, fmt.Errorf("static_ip: %w", err)
			}
			if other, taken := openvpnAddressTaken(ovRepo.FindOpenVPNClientByIPExcludingRow(ctx, existing.InterfaceID, v4, existing.ID)); taken {
				return http.StatusConflict, fmt.Errorf("assigned IP %s already used by client %q on this interface", v4, other)
			}
			out.AssignedIP = &v4
		}
		// The IPv6 address follows the IPv4 one unless it is set as well.
		if !v6Changed {
			v6, v6Changed = "", true
			if derived, ok := derivePerClientIPv6(v4, serverV6); ok {
				v6 = derived
			}
		}
	}
	if v6Changed {
		out.AssignedIPIPv6 = nil
		if v6 != "" {
			if err := validateOpenVPNClientAddress(v6, serverV6); err != nil {
				return http.StatusBadRequest, fmt.Errorf("static_ip_ipv6: %w", err)
			}
			if other, taken := openvpnAddressTaken(ovRepo.FindOpenVPNClientByIPv6ExcludingRow(ctx, existing.InterfaceID, v6, existing.ID)); taken {
				return http.StatusConflict, fmt.Errorf("assigned IPv6 %s already used by client %q on this interface", v6, other)
			}
			out.AssignedIPIPv6 = &v6
		}
	}
	return http.StatusOK, nil
}

// openvpnAddressTaken reads an "id, name" lookup of an address's owner.
func openvpnAddressTaken(row *sql.Row) (name string, taken bool) {
	var id int
	err := row.Scan(&id, &name)
	return name, err == nil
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

	// Leaving the page must not stop the deletion half-way: a client left
	// marked as "deletion in progress" could never be deleted again.
	ctx := context.WithoutCancel(r.Context())
	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(ctx, id)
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
	iface, err := interfaceRepo.GetByID(ctx, client.InterfaceID)
	if err != nil {
		logger.Error("Failed to get interface %d: %v", client.InterfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)

	// Revoke the certificate first: the CA otherwise keeps trusting it and
	// the deleted client's configuration keeps working.
	offlineNote, revokeErr := g.revokeOpenVPNClientForRemoval(ctx, id)
	if revokeErr != nil {
		logger.Error("OpenVPN client %d not deleted: %v", id, revokeErr)
		respondWithError(w, http.StatusBadGateway, "The client was not deleted: "+revokeErr.Error(), nil)
		return
	}
	if offlineNote != "" {
		offlineNote = "; " + offlineNote
	}

	if agent == nil {
		// No agent connected - delete directly from DB
		logger.Warning("Agent %s not connected, deleting client %d directly from DB", iface.AgentID, id)
		if err := repo.Delete(ctx, id); err != nil {
			logger.Error("Failed to delete client: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to delete client", nil)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": "Client deleted successfully (agent offline)" + offlineNote,
		})
		return
	}

	// Mark as pending deletion
	if err := repo.SetPendingDeletion(ctx, id, true); err != nil {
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
		_ = repo.SetPendingDeletion(ctx, id, false)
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
			_ = repo.SetPendingDeletion(ctx, id, false)
			respondWithError(w, http.StatusInternalServerError, "Agent failed to delete client: "+errMsg, nil)
			return
		}
	}

	// Agent success - delete from database
	if err := repo.Delete(ctx, id); err != nil {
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

	if err := g.disconnectOpenVPNClient(iface.AgentID, iface.InterfaceName, openvpnClientCommonName(client)); err != nil {
		if errors.Is(err, errOpenVPNSiteOffline) {
			respondSiteOffline(w)
			return
		}
		respondWithError(w, http.StatusBadGateway, "The client was not disconnected: "+err.Error(), nil)
		return
	}

	disconnectStatus := &ConnectionStatusUpdate{
		IsConnected:    false,
		RealAddress:    "",
		VirtualAddress: "",
		BytesReceived:  0,
		BytesSent:      0,
	}

	_ = repo.UpdateConnectionStatus(r.Context(), id, disconnectStatus)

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
		respondSiteOffline(w)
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
			"days_valid":     g.deviceCertDays(r.Context(), ca.CACert),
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

	// The site has issued the certificate; storing it must not depend on the page
	// staying open.
	ctx := context.WithoutCancel(r.Context())
	if err := repo.UpdateCertificate(ctx, id, certUpdate); err != nil {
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
	go g.propagateOpenVPNClientCertToTwins(context.Background(), id, true)

	// Regenerate .ovpn config file
	configGenerator := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	if err := configGenerator.UpdateClientConfigFile(ctx, id); err != nil {
		logger.Warning("Failed to regenerate config file: %v", err)
	}

	// The certificate this one replaces must stop working.
	warning := g.revokeReplacedOpenVPNCert(ctx, iface, client)

	// Fetch updated client
	updated, err := repo.GetByID(ctx, id)
	if err != nil {
		logger.Error("Failed to fetch updated client: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Certificate saved but failed to fetch updated data", nil)
		return
	}

	logger.Info("Certificate generated successfully for client %s", client.ClientName)
	w.Header().Set("Content-Type", "application/json")
	response := convertOpenVPNClientToResponse(*updated)
	response.Warning = warning
	g.respondJSON(w, response)
}
