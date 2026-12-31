package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Interface API Handlers
// ============================================================================

// HandleGetOpenVPNInterfaces returns all OpenVPN interfaces with optional filtering.
// GET /api/v1/openvpn/interfaces
func (g *Gateway) HandleGetOpenVPNInterfaces(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	status := r.URL.Query().Get("status")
	interfaceType := r.URL.Query().Get("type")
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

	filters := &OpenVPNInterfaceListFilters{
		Limit:  limit,
		Offset: offset,
	}
	if agentID != "" {
		filters.AgentID = &agentID
	}
	if status != "" {
		filters.Status = &status
	}
	if interfaceType != "" {
		filters.InterfaceType = &interfaceType
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	interfaces, total, err := repo.GetAll(r.Context(), filters)
	if err != nil {
		logger.Error("Failed to get OpenVPN interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interfaces", nil)
		return
	}

	// Collect unique agent IDs for batch endpoint resolution
	agentIDSet := make(map[string]bool)
	for _, iface := range interfaces {
		agentIDSet[iface.AgentID] = true
	}
	agentIDs := make([]string, 0, len(agentIDSet))
	for id := range agentIDSet {
		agentIDs = append(agentIDs, id)
	}

	// Batch resolve public endpoints for all agents
	agentEndpoints := resolveAgentPublicEndpoints(r.Context(), g.dbManager.GetDB(), agentIDs)

	response := make([]OpenVPNInterfaceResponse, 0, len(interfaces))
	for _, iface := range interfaces {
		resp := convertOpenVPNInterfaceToResponse(iface)
		// Enrich with public endpoint from agent configuration
		if endpoint, ok := agentEndpoints[iface.AgentID]; ok {
			resp.PublicEndpoint = endpoint
		}
		response = append(response, resp)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interfaces": response,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleGetOpenVPNInterface returns a single OpenVPN interface by ID.
// GET /api/v1/openvpn/interfaces/{id}
func (g *Gateway) HandleGetOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get OpenVPN interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	clients, _ := clientRepo.GetByInterfaceID(r.Context(), id)

	response := convertOpenVPNInterfaceToResponse(*iface)

	// Resolve and add public endpoint from agent configuration
	response.PublicEndpoint = resolveAgentPublicEndpoint(r.Context(), g.dbManager.GetDB(), iface.AgentID)

	if clients != nil {
		response.Clients = make([]OpenVPNClientResponse, 0, len(clients))
		for _, client := range clients {
			response.Clients = append(response.Clients, convertOpenVPNClientToResponse(client))
		}
	}

	if iface.CAID != nil {
		caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
		ca, _ := caRepo.GetByIDPublic(r.Context(), *iface.CAID)
		if ca != nil {
			response.CA = &OpenVPNCAResponse{
				ID:         ca.ID,
				Name:       ca.Name,
				CommonName: ca.CommonName,
				CreatedAt:  ca.CreatedAt,
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleCreateOpenVPNInterface creates a new OpenVPN interface.
// POST /api/v1/openvpn/interfaces
func (g *Gateway) HandleCreateOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	// The site needs a minute or two to build the PKI. Everything stored after
	// that uses persistCtx, which does not end when the client disconnects:
	// closing or reloading the console during "Creating..." canceled the
	// request context, so the CA record (its key generated on the site and
	// stored nowhere else) and the interface row were never written, and the
	// row the site's sync created later had default TLS mode and no autostart.
	// The background tasks started below used the request context as well and
	// failed as soon as the handler returned.
	persistCtx := context.WithoutCancel(r.Context())

	var req OpenVPNInterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.AgentID == "" || req.InterfaceName == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and interface_name are required", nil)
		return
	}
	req.ServerNetwork = openVPNServerNetwork(req.ServerNetwork, "")

	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	existing, _ := repo.GetByName(r.Context(), req.AgentID, req.InterfaceName)
	if existing != nil {
		respondWithError(w, http.StatusConflict, "Interface with this name already exists", nil)
		return
	}
	if rejectTakenInterfaceName(w, r, g.dbManager.GetDB(), req.InterfaceName, "", 0) {
		return
	}

	// Values written into the server config (defaults applied the same way
	// the create path does for an empty protocol / port).
	createProtocol, createPort := req.Protocol, req.ListenPort
	if createProtocol == "" {
		createProtocol = "udp"
	}
	if createPort == 0 {
		createPort = 1194
	}
	if err := validateOpenVPNConfigValues(openvpnConfigValues{
		ListenPort: createPort, Protocol: createProtocol, Cipher: req.Cipher, AuthDigest: req.AuthDigest,
		Compress: req.Compress, TLSMode: req.TLSMode,
		KeepaliveInterval: req.KeepaliveInterval, KeepaliveTimeout: req.KeepaliveTimeout,
		PushDNS: req.PushDNS, PushRoutes: req.PushRoutes, Description: req.Description,
	}); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Validate Role+Mode combination before processing
	if req.InterfaceRole != "" && req.InterfaceMode != "" {
		if statusCode, errMsg := validateOpenVPNRoleModeCombination(req); statusCode != 0 {
			logger.Error("OpenVPN Role+Mode validation failed: %s", errMsg)
			respondWithError(w, statusCode, errMsg, nil)
			return
		}
	}

	// Cross-protocol subnet overlap + local-interface overlap checks.
	// Previously only the UPDATE handler ran these — CREATE accepted any
	// server_network value and only failed at agent-side bring-up, leaving
	// an orphan DB row. Mirror the UPDATE validation block here.
	if req.ServerNetwork != "" {
		if err := g.validateSubnetAvailable(r.Context(), req.AgentID, "openvpn", 0, req.ServerNetwork); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
		if err := g.validateSubnetNotLocalForAgent(r.Context(), req.AgentID, req.ServerNetwork); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}
	if req.ServerNetworkIPv6 != "" {
		if err := g.validateSubnetAvailable(r.Context(), req.AgentID, "openvpn", 0, req.ServerNetworkIPv6); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
		if err := g.validateSubnetNotLocalForAgent(r.Context(), req.AgentID, req.ServerNetworkIPv6); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// Cross-protocol port collision check on listen_port AND management_port.
	if req.ListenPort > 0 {
		if err := g.validatePortAvailable(r.Context(), req.AgentID, "openvpn", 0, req.ListenPort); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}
	if req.ManagementPort != nil && *req.ManagementPort > 0 {
		if err := g.validatePortAvailable(r.Context(), req.AgentID, "openvpn", 0, *req.ManagementPort); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// overlay_clients requires a provider link. Without it the interface
	// comes up with no upstream routing and the operator has no signal that
	// anything is wrong — fail fast here.
	if req.InterfaceRole == "overlay_clients" && req.OverlayProviderInterfaceID == nil {
		respondWithError(w, http.StatusBadRequest,
			"overlay_clients interfaces require overlay_provider_interface_id", nil)
		return
	}

	// Set defaults
	if req.Protocol == "" {
		req.Protocol = "udp"
	}
	if req.Cipher == "" {
		req.Cipher = "AES-256-GCM"
	}
	if req.InterfaceRole == "" {
		req.InterfaceRole = "server"
	}
	if req.InterfaceMode == "" {
		req.InterfaceMode = "server"
	}
	// TLS protection mode default for new interfaces: tls-crypt-v2 (per-client
	// control-channel keys, best obfuscation). Other values: none, tls-auth,
	// tls-crypt.
	if req.TLSMode == "" {
		req.TLSMode = "tls-crypt-v2"
	}

	// TLS-Crypt-v2: generate the server (wrapping) key on the agent before the
	// interface is created, so it can be written to the server config AND used
	// to derive per-client keys later. Stored in the DB on the interface row.
	var tlsCryptV2ServerKey string
	if req.TLSMode == "tls-crypt-v2" {
		genMsg := GatewayMessage{
			Type:      "openvpn_generate_tls_crypt_v2_server",
			AgentID:   req.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data:      map[string]interface{}{},
		}
		genResp, genErr := g.sendCommandWithTimeout(agent, genMsg, 30*time.Second)
		if genErr != nil {
			logger.Error("Failed to generate TLS-Crypt-v2 server key on agent: %v", genErr)
			respondWithError(w, http.StatusInternalServerError, "Failed to generate TLS-Crypt-v2 server key", genErr)
			return
		}
		if genResp != nil && genResp.Data != nil {
			if success, _ := genResp.Data["success"].(bool); !success {
				errMsg, _ := genResp.Data["error"].(string)
				respondWithError(w, http.StatusInternalServerError, "TLS-Crypt-v2 server key generation failed: "+errMsg, nil)
				return
			}
			if result, ok := genResp.Data["result"].(map[string]interface{}); ok {
				if v, ok := result["tls_crypt_v2_server_key"].(string); ok {
					tlsCryptV2ServerKey = v
				}
			}
		}
		if tlsCryptV2ServerKey == "" {
			respondWithError(w, http.StatusInternalServerError, "Agent returned empty TLS-Crypt-v2 server key", nil)
			return
		}
		logger.Info("Received TLS-Crypt-v2 server key from agent for interface %s", req.InterfaceName)
	}

	// If no DNS servers specified, use agent's DNS config upstream servers
	// This ensures OpenVPN uses the same DNS servers as CoreDNS/WireGuard
	if len(req.PushDNS) == 0 {
		dnsRepo := NewDNSRepository(g.dbManager.GetDB())
		dnsConfig, err := dnsRepo.GetDNSConfigByAgentID(r.Context(), req.AgentID)
		if err == nil && dnsConfig != nil && len(dnsConfig.UpstreamServers) > 0 {
			req.PushDNS = dnsConfig.UpstreamServers
			logger.Info("Using agent DNS config upstream servers for OpenVPN interface %s: %v", req.InterfaceName, req.PushDNS)
		}
	}

	// Determine CA handling: use existing CA or generate new PKI
	var caID *int
	var tlsAuthKey, dhParams, serverCert, serverKey string

	if req.CAID > 0 {
		// Use existing CA - skip PKI generation on agent
		caID = &req.CAID
		logger.Info("Using existing CA %d for interface %s (skipping PKI generation)", req.CAID, req.InterfaceName)

		// Still need to create interface config on agent, but without generating new CA
		// Resolve DNS: prepend agent's own CoreDNS IP for internal domain resolution
		resolvedDNS := g.resolveOpenVPNPushDNS(r.Context(), req.PushDNS, req.AgentID)

		msg := GatewayMessage{
			Type:      "openvpn_create_interface",
			AgentID:   req.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name":          req.InterfaceName,
				"interface_type":          req.InterfaceType,
				"interface_role":          req.InterfaceRole,
				"interface_mode":          req.InterfaceMode,
				"listen_port":             req.ListenPort,
				"protocol":                req.Protocol,
				"server_network":          req.ServerNetwork,
				"server_network_ipv6":     req.ServerNetworkIPv6,
				"push_routes":             req.PushRoutes,
				"push_dns":                resolvedDNS,
				"cipher":                  req.Cipher,
				"use_existing_ca":         true, // Tell agent to skip CA generation
				"ca_id":                   req.CAID,
				"tls_mode":                req.TLSMode,
				"tls_crypt_v2_server_key": tlsCryptV2ServerKey,
				"client_to_client":        req.ClientToClient,
				"compress":                req.Compress,
			},
		}

		logger.Info("Sending openvpn_create_interface command for interface %s (using existing CA)", req.InterfaceName)
		resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second) // Faster without PKI generation
		if err != nil {
			logger.Error("Failed to create interface on agent: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to create interface on agent", err)
			return
		}

		if resp != nil && resp.Data != nil {
			if success, _ := resp.Data["success"].(bool); !success {
				errMsg, _ := resp.Data["error"].(string)
				logger.Error("Agent reported failure: %s", errMsg)
				respondWithError(w, http.StatusInternalServerError, "Interface creation failed: "+errMsg, nil)
				return
			}
			// Extract any additional data from agent response
			if result, ok := resp.Data["result"].(map[string]interface{}); ok {
				if v, ok := result["tls_auth_key"].(string); ok {
					tlsAuthKey = v
				}
			}
		}
	} else {
		// Generate new PKI on agent
		logger.Debug("Gateway sending server_network='%s' for interface %s", req.ServerNetwork, req.InterfaceName)

		// Resolve DNS: prepend agent's own CoreDNS IP for internal domain resolution
		resolvedDNSNew := g.resolveOpenVPNPushDNS(r.Context(), req.PushDNS, req.AgentID)

		msg := GatewayMessage{
			Type:      "openvpn_create_interface",
			AgentID:   req.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name":          req.InterfaceName,
				"interface_type":          req.InterfaceType,
				"interface_role":          req.InterfaceRole,
				"interface_mode":          req.InterfaceMode,
				"listen_port":             req.ListenPort,
				"protocol":                req.Protocol,
				"server_network":          req.ServerNetwork,
				"server_network_ipv6":     req.ServerNetworkIPv6,
				"push_routes":             req.PushRoutes,
				"push_dns":                resolvedDNSNew,
				"cipher":                  req.Cipher,
				"tls_mode":                req.TLSMode,
				"tls_crypt_v2_server_key": tlsCryptV2ServerKey,
				"client_to_client":        req.ClientToClient,
				"compress":                req.Compress,
			},
		}

		logger.Info("Sending openvpn_create_interface command for interface %s with server_network=%s (waiting for PKI data)", req.InterfaceName, req.ServerNetwork)
		resp, err := g.sendCommandWithTimeout(agent, msg, 120*time.Second) // PKI generation takes time
		if err != nil {
			logger.Error("Failed to create interface on agent: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to create interface on agent", err)
			return
		}

		// Process agent response
		if resp == nil || resp.Data == nil {
			logger.Error("Empty response from agent for interface creation")
			respondWithError(w, http.StatusInternalServerError, "Empty response from agent", nil)
			return
		}

		success, _ := resp.Data["success"].(bool)
		if !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Interface creation failed: "+errMsg, nil)
			return
		}

		// Extract PKI data from agent response
		var caCert, caKey string
		if result, ok := resp.Data["result"].(map[string]interface{}); ok {
			if v, ok := result["tls_auth_key"].(string); ok && v != "" {
				tlsAuthKey = v
				logger.Info("Received TLS Auth key from agent for interface %s", req.InterfaceName)
			}
			if v, ok := result["ca_cert"].(string); ok && v != "" {
				caCert = v
				logger.Info("Received CA cert from agent for interface %s", req.InterfaceName)
			}
			if v, ok := result["ca_key"].(string); ok && v != "" {
				caKey = v
				logger.Info("Received CA key from agent for interface %s", req.InterfaceName)
			}
			if v, ok := result["dh_params"].(string); ok && v != "" {
				dhParams = v
			}
			if v, ok := result["server_cert"].(string); ok && v != "" {
				serverCert = v
			}
			if v, ok := result["server_key"].(string); ok && v != "" {
				serverKey = v
			}
		}

		// Create CA entry in database if we received CA data from agent
		if caCert != "" && caKey != "" {
			// Encrypt the CA private key at rest. Reads go through
			// decryptKeyMaterial, which tolerates both this master-key
			// envelope and legacy plaintext PEM.
			encryptedCAKey := caKey
			if enc, encErr := g.agentKeyManager.EncryptKey(caKey); encErr == nil {
				encryptedCAKey = enc
			} else {
				logger.Error("Failed to encrypt CA key for interface %s: %v", req.InterfaceName, encErr)
			}

			id, err := storeOpenVPNServerCA(persistCtx, NewOpenVPNCARepository(g.dbManager.GetDB()),
				req.AgentID, req.InterfaceName, caCert, encryptedCAKey)
			if err != nil {
				logger.Error("Failed to create CA for interface %s: %v", req.InterfaceName, err)
				// Continue without CA - interface can still be created, CA can be linked later
			} else {
				caID = &id
				logger.Info("Stored CA %d for interface %s", id, req.InterfaceName)
			}
		}
	}

	// At this point caID is set (either from existing CA or newly created)
	// Continue with interface creation in database

	// Convert string to *string for ServerNetwork
	var serverNetwork *string
	if req.ServerNetwork != "" {
		serverNetwork = &req.ServerNetwork
	}

	// The IPv6 pool the site was configured with: only one the operator
	// entered. The pool derived below is not sent to the site, so storing it
	// would make the console show an IPv6 pool the server does not have.
	var requestedIPv6 *string
	if req.ServerNetworkIPv6 != "" {
		v6 := req.ServerNetworkIPv6
		requestedIPv6 = &v6
	}

	// Auto-generate IPv6 pool from the IPv4 pool if the user did not
	// supply one. Keeps the IPv4/IPv6 pair deterministic: e.g.
	// 10.100.130.254/24 -> fd0a:64:82::/112. Identical logic to the
	// IPSec create handler so both protocols get comparable dual-stack
	// defaults when the operator only fills in IPv4.
	if req.ServerNetworkIPv6 == "" && req.ServerNetwork != "" {
		if derivedV6 := services.GenerateIPv6PoolFromIPv4(req.ServerNetwork); derivedV6 != "" {
			req.ServerNetworkIPv6 = derivedV6
			logger.Info("Auto-generated OpenVPN IPv6 pool for interface %s: %s -> %s",
				req.InterfaceName, req.ServerNetwork, derivedV6)
		}
	}

	// Convert PKI data to pointers for DB storage
	var tlsAuthKeyPtr, dhParamsPtr, serverCertPtr, serverKeyPtr *string
	if tlsAuthKey != "" {
		tlsAuthKeyPtr = &tlsAuthKey
	}
	if dhParams != "" {
		dhParamsPtr = &dhParams
	}
	if serverCert != "" {
		serverCertPtr = &serverCert
	}
	if serverKey != "" {
		// Encrypt the server private key at rest; migration/clone reads go
		// through decryptKeyMaterial, which tolerates this envelope.
		enc := serverKey
		if e, encErr := g.agentKeyManager.EncryptKey(serverKey); encErr == nil {
			enc = e
		} else {
			logger.Error("Failed to encrypt OpenVPN server key: %v", encErr)
		}
		serverKeyPtr = &enc
	}

	// Encrypt the TLS-Crypt-v2 server (wrapping) key at rest. Reads go through
	// decryptKeyMaterial, which tolerates this envelope and legacy plaintext.
	var tlsCryptV2ServerKeyPtr *string
	if tlsCryptV2ServerKey != "" {
		enc := tlsCryptV2ServerKey
		if e, encErr := g.agentKeyManager.EncryptKey(tlsCryptV2ServerKey); encErr == nil {
			enc = e
		} else {
			logger.Error("Failed to encrypt OpenVPN TLS-Crypt-v2 server key: %v", encErr)
		}
		tlsCryptV2ServerKeyPtr = &enc
	}

	// Prepare overlay fields for overlay_clients role
	var overlayProviderVPNType *string
	if req.OverlayProviderVPNType != "" {
		overlayProviderVPNType = &req.OverlayProviderVPNType
	}
	overlayRoutingPolicy := req.OverlayRoutingPolicy
	if overlayRoutingPolicy == "" {
		overlayRoutingPolicy = "manual"
	}

	// Role-aware default tun_mtu. overlay_clients = OpenVPN-in-WireGuard
	// (double encapsulation) → 1320 accounts for both wrappers plus safety.
	// Other roles default to DB column default (1420) when TunMTU is 0.
	defaultTunMTU := req.TunMTU
	if defaultTunMTU <= 0 && req.InterfaceRole == "overlay_clients" {
		defaultTunMTU = 1320
	}

	dbReq := &CreateOpenVPNInterfaceRequest{
		AgentID:       req.AgentID,
		InterfaceName: req.InterfaceName,
		InterfaceType: req.InterfaceType,
		InterfaceRole: req.InterfaceRole,
		InterfaceMode: req.InterfaceMode,
		Description:   req.Description,
		Autostart:     req.Autostart,
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenPort:        req.ListenPort,
			Protocol:          req.Protocol,
			ServerNetwork:     serverNetwork,
			ServerNetworkIPv6: requestedIPv6,
			PushRoutes:        req.PushRoutes,
			PushDNS:           req.PushDNS,
		},
		OVPNInterfaceConnection: OVPNInterfaceConnection{
			TunMTU:         defaultTunMTU,
			ClientToClient: req.ClientToClient,
			Compress:       openvpnStoredCompress(req.Compress),
		},
		OVPNInterfacePKI: OVPNInterfacePKI{
			CAID:                caID,
			TLSAuthKey:          tlsAuthKeyPtr,
			DHParams:            dhParamsPtr,
			ServerCert:          serverCertPtr,
			ServerKeyEncrypted:  serverKeyPtr,
			TLSMode:             req.TLSMode,
			TLSCryptV2ServerKey: tlsCryptV2ServerKeyPtr,
		},
		OVPNInterfaceOverlay: OVPNInterfaceOverlay{
			OverlayProviderInterfaceID: req.OverlayProviderInterfaceID,
			OverlayProviderVPNType:     overlayProviderVPNType,
			OverlayRoutingPolicy:       overlayRoutingPolicy,
		},
	}

	created, err := repo.Create(persistCtx, dbReq)
	if err != nil {
		logger.Error("Failed to create interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create interface", nil)
		return
	}

	// Ensure VPN network entry exists in networks table for this interface's server_network
	if req.ServerNetwork != "" {
		go g.ensureVPNNetwork(persistCtx, "OpenVPN", req.InterfaceName, req.ServerNetwork, req.AgentID)
	}

	// Auto-create Shield-Provider Link for overlay_clients with provider selection
	if req.InterfaceRole == "overlay_clients" && req.OverlayProviderInterfaceID != nil && *req.OverlayProviderInterfaceID > 0 {
		go func(interfaceID int, agentID, interfaceName string, serverNetwork *string, providerID int, vpnType, routingPolicy string) {
			clientSubnet := ""
			if serverNetwork != nil {
				clientSubnet = *serverNetwork
			}

			linkConfig := ShieldInterfaceConfig{
				ShieldInterfaceID:   interfaceID,
				ShieldInterfaceType: "openvpn",
				ShieldInterfaceName: interfaceName,
				ShieldAgentID:       agentID,
				ShieldClientSubnet:  clientSubnet,
				ProviderInterfaceID: providerID,
				ProviderVPNType:     vpnType,
				RoutingPolicy:       routingPolicy,
			}

			if err := g.AutoCreateShieldProviderLink(persistCtx, linkConfig); err != nil {
				logger.Warning("Failed to auto-create Shield-Provider Link for OpenVPN %s: %v", interfaceName, err)
			} else {
				logger.Info("Auto-created Shield-Provider Link for OpenVPN overlay_clients %s -> provider %d", interfaceName, providerID)
			}
		}(created.ID, req.AgentID, req.InterfaceName, serverNetwork, *req.OverlayProviderInterfaceID, req.OverlayProviderVPNType, overlayRoutingPolicy)
	}

	g.logOpenVPNControlEvent(req.AgentID, req.InterfaceName, "create", r, true, "")

	var warning string
	if req.Autostart {
		if err := bringUpNewOpenVPNInterface(persistCtx, g.SendCommandAndWait, repo, created); err != nil {
			logger.Error("OpenVPN %s: %v", req.InterfaceName, err)
			warning = err.Error()
		}
		// The site's DNS server listens on the new address only after its
		// settings are sent again.
		g.RequestDebouncedDNSSync(req.AgentID)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, openvpnCreateResponse(convertOpenVPNInterfaceToResponse(*created), warning))
}

// HandleUpdateOpenVPNInterface updates an OpenVPN interface.
// PUT /api/v1/openvpn/interfaces/{id}
func (g *Gateway) HandleUpdateOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "openvpn", id) {
		return
	}
	// Saving regenerates this server's configuration; its twin clones
	// (read-only, they cannot be saved themselves) are redeployed with it on
	// the reconcile the guard above scheduled.
	g.requestOpenVPNTwinRedeploy(r.Context(), id)

	body, readErr := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if readErr != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	var req OpenVPNInterfaceCreateRequest
	if err := json.Unmarshal(body, &req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	sent := func(key string) bool { return jsonHasKey(body, key) }

	// Validate Role+Mode combination if both provided
	if req.InterfaceRole != "" && req.InterfaceMode != "" {
		if statusCode, errMsg := validateOpenVPNRoleModeCombination(req); statusCode != 0 {
			logger.Error("OpenVPN Role+Mode validation failed: %s", errMsg)
			respondWithError(w, statusCode, errMsg, nil)
			return
		}
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	existing, err := repo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}
	if stored := ptrToString(existing.ServerNetwork); req.ServerNetwork != stored {
		req.ServerNetwork = openVPNServerNetwork(req.ServerNetwork, stored)
	}

	// Validate IPv6 subnet overlap + local-interface overlap if changed.
	if req.ServerNetworkIPv6 != "" && req.ServerNetworkIPv6 != ptrToString(existing.ServerNetworkIPv6) {
		if err := g.validateSubnetAvailable(r.Context(), existing.AgentID, "openvpn", id, req.ServerNetworkIPv6); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
		if err := g.validateSubnetNotLocalForAgent(r.Context(), existing.AgentID, req.ServerNetworkIPv6); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}
	// Validate IPv4 subnet overlap + local-interface overlap if changed.
	if req.ServerNetwork != "" && req.ServerNetwork != ptrToString(existing.ServerNetwork) {
		if err := g.validateSubnetAvailable(r.Context(), existing.AgentID, "openvpn", id, req.ServerNetwork); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
		if err := g.validateSubnetNotLocalForAgent(r.Context(), existing.AgentID, req.ServerNetwork); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// Validate listen_port uniqueness when it actually changes. Passing the
	// interface's own ID as excludeID prevents the interface from conflicting
	// with itself — editing an interface and keeping its current port must
	// never be rejected as a conflict. A conflict is only raised when a
	// DIFFERENT interface on the same agent already uses the port.
	if req.ListenPort != 0 && req.ListenPort != existing.ListenPort {
		if err := g.validatePortAvailable(r.Context(), existing.AgentID, "openvpn", id, req.ListenPort); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}
	// Validate management_port uniqueness on change (same self-exclusion rule).
	if req.ManagementPort != nil && *req.ManagementPort != 0 {
		existingMgmtPort := 0
		if existing.ManagementPort != nil {
			existingMgmtPort = *existing.ManagementPort
		}
		if *req.ManagementPort != existingMgmtPort {
			if err := g.validatePortAvailable(r.Context(), existing.AgentID, "openvpn", id, *req.ManagementPort); err != nil {
				respondWithError(w, http.StatusConflict, err.Error(), nil)
				return
			}
		}
	}

	// Effective tun_mtu: request value if > 0, else the stored one. 0 means
	// "OpenVPN default" (the template uses 1320 for overlay_clients). A 1420
	// fallback here made the first save of an interface created without an
	// MTU a config change and restarted the server.
	effectiveTunMTU := existing.TunMTU
	if req.TunMTU > 0 {
		effectiveTunMTU = req.TunMTU
	}

	// Effective TLS protection mode: request value if provided, else existing.
	effectiveTLSMode := coalesceString(req.TLSMode, existing.TLSMode)

	// TLS-Crypt-v2 server key handling on update. Three cases:
	//  - mode stays tls-crypt-v2: reuse existing key (decrypted for the agent).
	//  - mode switches INTO tls-crypt-v2 with no key yet: generate a fresh one.
	//  - other modes: no v2 key needed.
	// updateTLSCryptV2ServerKeyPlain is the plaintext key handed to the agent;
	// updateTLSCryptV2ServerKeyEnc is the at-rest-encrypted value persisted to
	// the DB (nil = leave unchanged / not applicable).
	var updateTLSCryptV2ServerKeyPlain string
	var updateTLSCryptV2ServerKeyEnc *string
	agent := g.GetAgentByID(existing.AgentID)
	if effectiveTLSMode == "tls-crypt-v2" {
		if existing.TLSCryptV2ServerKey != nil && *existing.TLSCryptV2ServerKey != "" {
			updateTLSCryptV2ServerKeyPlain = g.decryptKeyMaterial(existing.AgentID, *existing.TLSCryptV2ServerKey)
		} else if agent != nil {
			// Switching into tls-crypt-v2: generate a server key now.
			genMsg := GatewayMessage{
				Type:      "openvpn_generate_tls_crypt_v2_server",
				AgentID:   existing.AgentID,
				Timestamp: time.Now(),
				RequestID: uuid.New().String(),
				Data:      map[string]interface{}{},
			}
			if genResp, genErr := g.sendCommandWithTimeout(agent, genMsg, 30*time.Second); genErr == nil && genResp != nil && genResp.Data != nil {
				if result, ok := genResp.Data["result"].(map[string]interface{}); ok {
					if v, ok := result["tls_crypt_v2_server_key"].(string); ok && v != "" {
						updateTLSCryptV2ServerKeyPlain = v
						enc := v
						if e, encErr := g.agentKeyManager.EncryptKey(v); encErr == nil {
							enc = e
						} else {
							logger.Error("Failed to encrypt OpenVPN TLS-Crypt-v2 server key: %v", encErr)
						}
						updateTLSCryptV2ServerKeyEnc = &enc
					}
				}
			} else if genErr != nil {
				logger.Error("Failed to generate TLS-Crypt-v2 server key on update: %v", genErr)
			}
		}
	}

	// tls-crypt-v2 without a server key would run the server without any
	// control-channel protection; the key generation failure used to be
	// logged only and the mode saved anyway.
	if effectiveTLSMode == "tls-crypt-v2" && updateTLSCryptV2ServerKeyPlain == "" {
		if agent == nil {
			respondSiteOffline(w)
			return
		}
		respondWithError(w, http.StatusBadGateway, "TLS-Crypt-v2 server key could not be generated on the site; nothing was changed", nil)
		return
	}

	// Encrypted v2 server key to persist: a freshly generated one if present,
	// otherwise the existing stored value (unchanged).
	effectiveTLSCryptV2ServerKeyEnc := existing.TLSCryptV2ServerKey
	if updateTLSCryptV2ServerKeyEnc != nil {
		effectiveTLSCryptV2ServerKeyEnc = updateTLSCryptV2ServerKeyEnc
	}

	// One resolved value per field, used for the agent payload AND the row.
	eff := mergeOpenVPNUpdate(req, existing, sent)
	effListenPort := coalesceInt(req.ListenPort, existing.ListenPort)
	effProtocol := coalesceString(req.Protocol, existing.Protocol)
	effServerNetwork := coalesceString(req.ServerNetwork, ptrToString(existing.ServerNetwork))
	effCipher := coalesceString(req.Cipher, existing.Cipher)
	effAuthDigest := coalesceString(req.AuthDigest, existing.AuthDigest)
	effKeepaliveInterval := coalesceInt(req.KeepaliveInterval, existing.KeepaliveInterval)
	effKeepaliveTimeout := coalesceInt(req.KeepaliveTimeout, existing.KeepaliveTimeout)
	effMaxClients := coalesceInt(req.MaxClients, existing.MaxClients)
	effRole := coalesceString(req.InterfaceRole, existing.InterfaceRole)
	effMode := coalesceString(req.InterfaceMode, existing.InterfaceMode)
	effType := coalesceString(req.InterfaceType, existing.InterfaceType)

	configChanged := openvpnServerConfigChanged(existing, eff, effListenPort, effProtocol, effServerNetwork,
		effCipher, effAuthDigest, effKeepaliveInterval, effKeepaliveTimeout, effMaxClients,
		effectiveTunMTU, effectiveTLSMode, effRole, effMode, effType)
	autostartChanged := eff.Autostart != existing.Autostart

	if err := validateOpenVPNConfigValues(openvpnConfigValues{
		ListenPort: effListenPort, Protocol: effProtocol, Cipher: effCipher, AuthDigest: effAuthDigest,
		Compress: ptrToString(eff.Compress), TLSMode: effectiveTLSMode,
		KeepaliveInterval: effKeepaliveInterval, KeepaliveTimeout: effKeepaliveTimeout,
		PushDNS: eff.PushDNS, PushRoutes: eff.PushRoutes, Description: eff.Description,
	}); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	oldV4, oldV6 := openvpnServerCIDRs(existing)
	networkChanged := effServerNetwork != oldV4 || ptrToString(eff.ServerNetworkIPv6) != oldV6
	var clientMoves []repository.OpenVPNClientAddress
	if networkChanged {
		var statusCode int
		clientMoves, statusCode, err = g.openvpnClientMovesFor(r.Context(), existing, effServerNetwork, ptrToString(eff.ServerNetworkIPv6))
		if err != nil {
			respondWithError(w, statusCode, err.Error(), nil)
			return
		}
	}

	// The site has to take a config or autostart change. Before, an offline
	// site only logged a warning and the row was updated anyway; the agent's
	// config sync then wrote the old on-disk values back on reconnect.
	if (configChanged || autostartChanged) && agent == nil {
		respondSiteOffline(w)
		return
	}

	if autostartChanged {
		if _, err := g.SendCommandAndWait(existing.AgentID, "openvpn_set_autostart", map[string]interface{}{
			"interface_name": existing.InterfaceName,
			"autostart":      eff.Autostart,
		}, 30*time.Second); err != nil {
			logger.Error("OpenVPN %s: autostart change not applied on site: %v", existing.InterfaceName, err)
			respondWithError(w, http.StatusBadGateway, "Autostart could not be changed on the site: "+err.Error(), nil)
			return
		}
	}

	serverRunning := false
	if configChanged {
		// Resolve DNS: prepend agent's own CoreDNS IP for internal domain resolution
		resolvedUpdateDNS := g.resolveOpenVPNPushDNS(r.Context(), eff.PushDNS, existing.AgentID)

		msg := GatewayMessage{
			Type:      "openvpn_update_interface",
			AgentID:   existing.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name":          existing.InterfaceName,
				"interface_type":          effType,
				"interface_role":          effRole,
				"interface_mode":          effMode,
				"listen_port":             effListenPort,
				"protocol":                effProtocol,
				"server_network":          effServerNetwork,
				"server_network_ipv6":     ptrToString(eff.ServerNetworkIPv6),
				"push_dns":                resolvedUpdateDNS,
				"push_routes":             eff.PushRoutes,
				"cipher":                  effCipher,
				"auth_digest":             effAuthDigest,
				"compress":                ptrToString(eff.Compress),
				"keepalive_interval":      effKeepaliveInterval,
				"keepalive_timeout":       effKeepaliveTimeout,
				"max_clients":             effMaxClients,
				"client_to_client":        eff.ClientToClient,
				"log_verbosity":           eff.LogVerbosity,
				"autostart":               eff.Autostart,
				"tun_mtu":                 effectiveTunMTU,
				"tls_mode":                effectiveTLSMode,
				"tls_crypt_v2_server_key": updateTLSCryptV2ServerKeyPlain,
			},
		}

		// Awaited: the agent's outcome decides the answer. A failed restart
		// used to be logged and answered 200 with the row updated.
		logger.Info("Sending openvpn_update_interface to agent %s for %s (push_dns: %v)", existing.AgentID, existing.InterfaceName, resolvedUpdateDNS)
		resp, sendErr := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
		failure := ""
		if sendErr != nil {
			failure = sendErr.Error()
		} else if resp != nil && resp.Data != nil {
			if success, _ := resp.Data["success"].(bool); !success {
				failure, _ = resp.Data["error"].(string)
				if failure == "" {
					failure = "agent reported failure"
				}
			}
			result, _ := resp.Data["result"].(map[string]interface{})
			serverRunning, _ = result["restarted"].(bool)
		}
		if failure != "" {
			logger.Error("OpenVPN %s: update not applied on site: %s", existing.InterfaceName, failure)
			if autostartChanged {
				// The site already took the autostart change; record it.
				if err := repo.SetAutostart(r.Context(), id, eff.Autostart); err != nil {
					logger.Warning("OpenVPN %s: failed to record autostart: %v", existing.InterfaceName, err)
				}
			}
			respondWithError(w, http.StatusBadGateway, "The site did not apply the change: "+failure, nil)
			return
		}
	}

	// Build update request - preserve existing values and merge with new values
	// Start with existing interface data as base, then override with request values
	updateReq := &CreateOpenVPNInterfaceRequest{
		// Identity (immutable)
		AgentID:       existing.AgentID,
		InterfaceName: existing.InterfaceName,

		// Type/Role/Mode - use new values if provided, else keep existing
		InterfaceType: coalesceString(req.InterfaceType, existing.InterfaceType),
		InterfaceRole: coalesceString(req.InterfaceRole, existing.InterfaceRole),
		InterfaceMode: coalesceString(req.InterfaceMode, existing.InterfaceMode),
		Description:   eff.Description,

		// Network configuration
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenAddress:     coalesceString(existing.ListenAddress, "0.0.0.0"),
			ListenPort:        coalesceInt(req.ListenPort, existing.ListenPort),
			Protocol:          coalesceString(req.Protocol, existing.Protocol),
			DeviceType:        coalesceString(existing.DeviceType, "tun"),
			Topology:          coalesceString(existing.Topology, "subnet"),
			ServerNetwork:     coalesceStringPtr(req.ServerNetwork, existing.ServerNetwork),
			ServerNetworkIPv6: eff.ServerNetworkIPv6,
			PushRoutes:        eff.PushRoutes,
			PushDNS:           eff.PushDNS,
			PushOptions:       existing.PushOptions,
		},

		// PKI - preserve existing (not editable via this endpoint), except the
		// TLS protection mode + tls-crypt-v2 server key, which are settable.
		OVPNInterfacePKI: OVPNInterfacePKI{
			CAID:                existing.CAID,
			ServerCert:          existing.ServerCert,
			ServerKeyEncrypted:  existing.ServerKeyEncrypted,
			DHParams:            existing.DHParams,
			TLSAuthKey:          existing.TLSAuthKey,
			TLSCryptKey:         existing.TLSCryptKey,
			TLSMode:             effectiveTLSMode,
			TLSCryptV2ServerKey: effectiveTLSCryptV2ServerKeyEnc,
			CRLVerify:           existing.CRLVerify,
		},

		// Authentication - preserve existing
		OVPNInterfaceAuth: OVPNInterfaceAuth{
			AuthType:             coalesceString(req.AuthType, existing.AuthType),
			AuthUserPassVerify:   existing.AuthUserPassVerify,
			AuthUserPassOptional: existing.AuthUserPassOptional,
			UsernameAsCommonName: existing.UsernameAsCommonName,
		},

		// Security options
		OVPNInterfaceSecurity: OVPNInterfaceSecurity{
			Cipher:        coalesceString(req.Cipher, existing.Cipher),
			AuthDigest:    coalesceString(req.AuthDigest, existing.AuthDigest),
			TLSVersionMin: coalesceString(req.TLSVersionMin, existing.TLSVersionMin),
			TLSCipher:     existing.TLSCipher,
		},

		// Connection options
		OVPNInterfaceConnection: OVPNInterfaceConnection{
			KeepaliveInterval: coalesceInt(req.KeepaliveInterval, existing.KeepaliveInterval),
			KeepaliveTimeout:  coalesceInt(req.KeepaliveTimeout, existing.KeepaliveTimeout),
			MaxClients:        coalesceInt(req.MaxClients, existing.MaxClients),
			DuplicateCN:       eff.DuplicateCN,
			ClientToClient:    eff.ClientToClient,
			Compress:          eff.Compress,
			TunMTU:            effectiveTunMTU,
		},

		// Logging
		OVPNInterfaceLogging: OVPNInterfaceLogging{
			LogFile:        existing.LogFile,
			LogVerbosity:   eff.LogVerbosity,
			StatusFile:     existing.StatusFile,
			StatusInterval: coalesceInt(req.StatusInterval, existing.StatusInterval),
		},

		// Management interface - preserve existing
		OVPNInterfaceManagement: OVPNInterfaceManagement{
			ManagementAddress:           existing.ManagementAddress,
			ManagementPort:              existing.ManagementPort,
			ManagementPasswordEncrypted: existing.ManagementPasswordEncrypted,
		},

		// Scripts - preserve existing
		OVPNInterfaceScripts: OVPNInterfaceScripts{
			ClientConnectScript:    existing.ClientConnectScript,
			ClientDisconnectScript: existing.ClientDisconnectScript,
			UpScript:               existing.UpScript,
			DownScript:             existing.DownScript,
			LearnAddressScript:     existing.LearnAddressScript,
		},

		// Overlay configuration
		OVPNInterfaceOverlay: OVPNInterfaceOverlay{
			OverlayProviderInterfaceID: existing.OverlayProviderInterfaceID,
			OverlayProviderVPNType:     existing.OverlayProviderVPNType,
			OverlayRoutingPolicy:       coalesceString(existing.OverlayRoutingPolicy, "manual"),
		},

		// Service management
		Autostart: eff.Autostart,
	}

	updated, err := repo.Update(r.Context(), id, updateReq)
	if err != nil {
		logger.Error("Failed to update interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update interface", nil)
		return
	}

	// Ensure VPN network entry exists for the (possibly updated) server_network
	effectiveNetwork := coalesceString(req.ServerNetwork, ptrToString(existing.ServerNetwork))
	if effectiveNetwork != "" {
		go g.ensureVPNNetwork(r.Context(), "OpenVPN", existing.InterfaceName, effectiveNetwork, existing.AgentID)
	}

	// Re-key EXISTING clients when the interface switches INTO tls-crypt-v2.
	// Per-client v2 keys are otherwise only minted at client-create time, so
	// without this an existing client's .ovpn would lack the <tls-crypt-v2>
	// block after the switch. Gated on a genuine switch (was-not-v2 -> is-v2)
	// so re-saving an already-v2 interface never needlessly rotates keys; and
	// per client we only re-key those whose key is still empty.
	switchedIntoV2 := effectiveTLSMode == "tls-crypt-v2" && existing.TLSMode != "tls-crypt-v2"
	if switchedIntoV2 && agent != nil && updateTLSCryptV2ServerKeyPlain != "" {
		g.rekeyExistingTLSCryptV2Clients(r.Context(), agent, id, existing.InterfaceName, updateTLSCryptV2ServerKeyPlain)
	}

	if networkChanged {
		// Several round trips to the site; leaving the page must not stop them.
		if err := g.followOpenVPNNetworkChange(context.WithoutCancel(r.Context()), existing, clientMoves, serverRunning); err != nil {
			logger.Error("OpenVPN %s: network changed, but not for every client: %v", existing.InterfaceName, err)
			respondWithError(w, http.StatusBadGateway, "The server uses the new network, but "+err.Error()+". Save the client again to retry.", nil)
			return
		}
	}

	g.logOpenVPNControlEvent(existing.AgentID, existing.InterfaceName, "update", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertOpenVPNInterfaceToResponse(*updated))
}

// HandleDeleteOpenVPNInterface deletes an OpenVPN interface.
// DELETE /api/v1/openvpn/interfaces/{id}
func (g *Gateway) HandleDeleteOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "openvpn", id) {
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	if g.interfaceDeleteBlockedOffline(w, r, iface.AgentID, iface.InterfaceName) {
		return
	}

	// Send the delete command to the agent on the TRACKED path.
	//
	// THIS IS THE ONE THAT LEAKED. The DB row is deleted unconditionally below, so
	// a dispatch lost in the old detached goroutine left the agent holding an
	// orphan interface and systemd unit with NO database record -- and reconcilers
	// key off DB rows and (per the routing-state rule) never auto-delete state that
	// is merely absent from the desired set, so nothing would ever clean it up.
	// Tracked, the loss becomes a `commands` row that the DLQ can replay behind
	// OpenVPNInterfaceDeleteIntentHolds; the agent handler tolerates an
	// already-absent interface, so the replay converges.
	//
	// Dispatched BEFORE repo.Delete so the fence's "row is gone => the delete is
	// still wanted" reading is the one that holds by the time a retry evaluates it.
	if agent := g.GetAgentByID(iface.AgentID); agent != nil {
		cmd, dispatchErr := g.DispatchTrackedCommand(r.Context(), TrackedDispatchRequest{
			CommandType: CommandTypeOpenVPNInterfaceDelete,
			Payload: CommandPayload{
				"interface_name": iface.InterfaceName,
			},
			AgentID:  iface.AgentID,
			UserID:   commandInitiatorID(r),
			Username: openvpnActor(r),
		})
		if cmd != nil {
			cmd.Metadata["interface_id"] = id
			cmd.Metadata["interface_name"] = iface.InterfaceName
		}
		if dispatchErr != nil {
			// Same posture as the old goroutine: log and continue with the row
			// delete. The persisted command row is what makes a lost teardown
			// recoverable instead of an invisible orphan.
			logger.Error("Failed to dispatch tracked openvpn_delete_interface to agent %s: %v", iface.AgentID, dispatchErr)
		}
	}

	if err := repo.Delete(r.Context(), id); err != nil {
		logger.Error("Failed to delete interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete interface", nil)
		return
	}

	g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "delete", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface deleted successfully",
	})
}

// rekeyExistingTLSCryptV2Clients derives a per-client tls-crypt-v2 key for every
// existing client of an interface that just switched INTO tls-crypt-v2 mode, and
// persists it. Resilient: a single client failing logs a warning and the loop
// continues with the rest. Clients that already have a v2 key are skipped (the
// caller only triggers this on a genuine switch-INTO v2, and re-keying a client
// that already has a valid key would needlessly rotate it). serverKeyPlain is the
// already-decrypted interface server (wrapping) key.
func (g *Gateway) rekeyExistingTLSCryptV2Clients(ctx context.Context, agent *AgentConnection, interfaceID int, interfaceName, serverKeyPlain string) {
	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	clients, err := clientRepo.GetByInterfaceID(ctx, interfaceID)
	if err != nil {
		logger.Warning("TLS-Crypt-v2 re-key: failed to list clients for interface %s: %v", interfaceName, err)
		return
	}

	rekeyed := 0
	total := 0
	for _, client := range clients {
		// Skip clients that already carry a v2 key — a genuine switch leaves
		// them empty, but a re-run (idempotency) must not rotate live keys.
		if existingKey, _ := clientRepo.GetTLSCryptV2ClientKey(ctx, client.ID); existingKey != "" {
			continue
		}
		total++

		genMsg := GatewayMessage{
			Type:      "openvpn_generate_tls_crypt_v2_client",
			AgentID:   agent.ID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"tls_crypt_v2_server_key": serverKeyPlain,
			},
		}
		genResp, genErr := g.sendCommandWithTimeout(agent, genMsg, 30*time.Second)
		if genErr != nil {
			logger.Warning("TLS-Crypt-v2 re-key: agent command failed for client %s (id=%d): %v", client.ClientName, client.ID, genErr)
			continue
		}
		if genResp == nil || genResp.Data == nil {
			logger.Warning("TLS-Crypt-v2 re-key: empty agent response for client %s (id=%d)", client.ClientName, client.ID)
			continue
		}
		if success, _ := genResp.Data["success"].(bool); !success {
			errMsg, _ := genResp.Data["error"].(string)
			logger.Warning("TLS-Crypt-v2 re-key: agent reported failure for client %s (id=%d): %s", client.ClientName, client.ID, errMsg)
			continue
		}
		v2ClientKey := ""
		if result, ok := genResp.Data["result"].(map[string]interface{}); ok {
			v2ClientKey, _ = result["tls_crypt_v2_client_key"].(string)
		}
		if v2ClientKey == "" {
			logger.Warning("TLS-Crypt-v2 re-key: agent returned empty key for client %s (id=%d)", client.ClientName, client.ID)
			continue
		}
		if err := clientRepo.UpdateTLSCryptV2ClientKey(ctx, client.ID, v2ClientKey); err != nil {
			logger.Warning("TLS-Crypt-v2 re-key: failed to store key for client %s (id=%d): %v", client.ClientName, client.ID, err)
			continue
		}
		rekeyed++
	}

	logger.Info("TLS-Crypt-v2 re-key: re-keyed %d/%d clients for interface %s", rekeyed, total, interfaceName)
}
