package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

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
	if err == sql.ErrNoRows {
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
	var req OpenVPNInterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.AgentID == "" || req.InterfaceName == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and interface_name are required", nil)
		return
	}

	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	existing, _ := repo.GetByName(r.Context(), req.AgentID, req.InterfaceName)
	if existing != nil {
		respondWithError(w, http.StatusConflict, "Interface with this name already exists", nil)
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
				"interface_name":  req.InterfaceName,
				"interface_type":  req.InterfaceType,
				"interface_role":  req.InterfaceRole,
				"interface_mode":  req.InterfaceMode,
				"listen_port":     req.ListenPort,
				"protocol":        req.Protocol,
				"server_network":  req.ServerNetwork,
				"push_dns":        resolvedDNS,
				"cipher":          req.Cipher,
				"use_existing_ca": true, // Tell agent to skip CA generation
				"ca_id":           req.CAID,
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
				"interface_name": req.InterfaceName,
				"interface_type": req.InterfaceType,
				"interface_role": req.InterfaceRole,
				"interface_mode": req.InterfaceMode,
				"listen_port":    req.ListenPort,
				"protocol":       req.Protocol,
				"server_network": req.ServerNetwork,
				"push_dns":       resolvedDNSNew,
				"cipher":         req.Cipher,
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
			caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
			caName := fmt.Sprintf("Privycs OpenVPN CA - %s", req.InterfaceName)

			// Check if CA already exists (from a previous attempt)
			existingCA, err := caRepo.GetByName(r.Context(), req.AgentID, caName)
			if err == nil && existingCA != nil {
				// CA already exists, reuse it
				caID = &existingCA.ID
				logger.Info("Reusing existing CA %d for interface %s", existingCA.ID, req.InterfaceName)
			} else {
				// Create new CA -- encrypt the CA private key at rest.
				// Reads go through decryptKeyMaterial, which tolerates both
				// this master-key envelope and legacy plaintext PEM.
				encryptedCAKey := caKey
				if enc, encErr := g.agentKeyManager.EncryptKey(caKey); encErr == nil {
					encryptedCAKey = enc
				} else {
					logger.Error("Failed to encrypt CA key for interface %s: %v", req.InterfaceName, encErr)
				}

				caReq := &CreateOpenVPNCARequest{
					Name:           caName,
					AgentID:        req.AgentID,
					CACert:         caCert,
					CAKeyEncrypted: encryptedCAKey,
					OVPNCAConfig: OVPNCAConfig{
						KeySize:   4096,
						Digest:    "sha256",
						DaysValid: 3650, // 10 years
					},
					OVPNCASubject: OVPNCASubject{
						Country:      stringPtr("DE"),
						Organization: stringPtr("Privycs OpenVPN"),
						CommonName:   caName,
					},
				}

				createdCA, err := caRepo.Create(r.Context(), caReq)
				if err != nil {
					logger.Error("Failed to create CA for interface %s: %v", req.InterfaceName, err)
					// Continue without CA - interface can still be created, CA can be linked later
				} else {
					caID = &createdCA.ID
					logger.Info("Created CA %d for interface %s", createdCA.ID, req.InterfaceName)
				}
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
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenPort:    req.ListenPort,
			Protocol:      req.Protocol,
			ServerNetwork: serverNetwork,
			PushDNS:       req.PushDNS,
		},
		OVPNInterfaceConnection: OVPNInterfaceConnection{
			TunMTU: defaultTunMTU,
		},
		OVPNInterfacePKI: OVPNInterfacePKI{
			CAID:               caID,
			TLSAuthKey:         tlsAuthKeyPtr,
			DHParams:           dhParamsPtr,
			ServerCert:         serverCertPtr,
			ServerKeyEncrypted: serverKeyPtr,
		},
		OVPNInterfaceOverlay: OVPNInterfaceOverlay{
			OverlayProviderInterfaceID: req.OverlayProviderInterfaceID,
			OverlayProviderVPNType:     overlayProviderVPNType,
			OverlayRoutingPolicy:       overlayRoutingPolicy,
		},
	}

	created, err := repo.Create(r.Context(), dbReq)
	if err != nil {
		logger.Error("Failed to create interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create interface", nil)
		return
	}

	// Ensure VPN network entry exists in networks table for this interface's server_network
	if req.ServerNetwork != "" {
		go g.ensureVPNNetwork(r.Context(), "OpenVPN", req.InterfaceName, req.ServerNetwork, req.AgentID)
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

			if err := g.AutoCreateShieldProviderLink(r.Context(), linkConfig); err != nil {
				logger.Warning("Failed to auto-create Shield-Provider Link for OpenVPN %s: %v", interfaceName, err)
			} else {
				logger.Info("Auto-created Shield-Provider Link for OpenVPN overlay_clients %s -> provider %d", interfaceName, providerID)
			}
		}(created.ID, req.AgentID, req.InterfaceName, serverNetwork, *req.OverlayProviderInterfaceID, req.OverlayProviderVPNType, overlayRoutingPolicy)
	}

	g.logOpenVPNControlEvent(req.AgentID, req.InterfaceName, "create", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertOpenVPNInterfaceToResponse(*created))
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

	var req OpenVPNInterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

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
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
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

	// Determine effective tun_mtu: use request value if > 0, else existing, else default 1420
	effectiveTunMTU := existing.TunMTU
	if req.TunMTU > 0 {
		effectiveTunMTU = req.TunMTU
	}
	if effectiveTunMTU <= 0 {
		effectiveTunMTU = 1420
	}

	// Send update command to agent with all configuration options
	agent := g.GetAgentByID(existing.AgentID)
	if agent != nil {
		// Resolve DNS: prepend agent's own CoreDNS IP for internal domain resolution
		resolvedUpdateDNS := g.resolveOpenVPNPushDNS(r.Context(), coalesceStringSlice(req.PushDNS, existing.PushDNS), existing.AgentID)

		msg := GatewayMessage{
			Type:      "openvpn_update_interface",
			AgentID:   existing.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name":      existing.InterfaceName,
				"interface_type":      coalesceString(req.InterfaceType, existing.InterfaceType),
				"interface_role":      coalesceString(req.InterfaceRole, existing.InterfaceRole),
				"interface_mode":      coalesceString(req.InterfaceMode, existing.InterfaceMode),
				"listen_port":         coalesceInt(req.ListenPort, existing.ListenPort),
				"protocol":            coalesceString(req.Protocol, existing.Protocol),
				"server_network":      coalesceString(req.ServerNetwork, ptrToString(existing.ServerNetwork)),
				"server_network_ipv6": coalesceString(req.ServerNetworkIPv6, ptrToString(existing.ServerNetworkIPv6)),
				"push_dns":            resolvedUpdateDNS,
				"push_routes":         coalesceStringSlice(req.PushRoutes, existing.PushRoutes),
				"cipher":              coalesceString(req.Cipher, existing.Cipher),
				"auth_digest":         coalesceString(req.AuthDigest, existing.AuthDigest),
				"compress":            coalesceString(req.Compress, ptrToString(existing.Compress)),
				"keepalive_interval":  coalesceInt(req.KeepaliveInterval, existing.KeepaliveInterval),
				"keepalive_timeout":   coalesceInt(req.KeepaliveTimeout, existing.KeepaliveTimeout),
				"max_clients":         coalesceInt(req.MaxClients, existing.MaxClients),
				"client_to_client":    coalesceBool(req.ClientToClient, existing.ClientToClient),
				"log_verbosity":       coalesceInt(req.LogVerbosity, existing.LogVerbosity),
				"autostart":           coalesceBool(req.Autostart, existing.Autostart),
				"tun_mtu":             effectiveTunMTU,
			},
		}

		// Detect config-affecting changes that require a restart
		configChanged := req.ListenPort != existing.ListenPort ||
			(req.Protocol != "" && req.Protocol != existing.Protocol) ||
			(req.ServerNetwork != "" && req.ServerNetwork != ptrToString(existing.ServerNetwork)) ||
			(req.ServerNetworkIPv6 != "" && req.ServerNetworkIPv6 != ptrToString(existing.ServerNetworkIPv6)) ||
			(req.Cipher != "" && req.Cipher != existing.Cipher) ||
			(req.AuthDigest != "" && req.AuthDigest != existing.AuthDigest) ||
			(req.TunMTU > 0 && req.TunMTU != existing.TunMTU)

		if configChanged {
			// Synchronous send for config changes - wait for agent response
			logger.Info("Sending openvpn_update_interface to agent %s for %s (config changed, push_dns: %v)", existing.AgentID, existing.InterfaceName, resolvedUpdateDNS)
			resp, sendErr := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
			if sendErr != nil {
				logger.Error("Failed to update OpenVPN interface on agent: %v", sendErr)
				// Continue with DB update even if agent fails - agent will pick up config on next sync
			} else if resp != nil && resp.Data != nil {
				if success, _ := resp.Data["success"].(bool); !success {
					errMsg, _ := resp.Data["error"].(string)
					logger.Warning("Agent reported OpenVPN update issue: %s (continuing with DB update)", errMsg)
				}
			}
		} else {
			// DB-only change (description, autostart, keepalive, etc.) - send async
			logger.Info("Sending openvpn_update_interface to agent %s for %s (minor change, async)", existing.AgentID, existing.InterfaceName)
			go func() {
				if err := agent.SendMessage(msg); err != nil {
					logger.Error("Failed to send update interface command to agent: %v", err)
				}
			}()
		}
	} else {
		logger.Warning("Agent %s not connected, skipping openvpn_update_interface for %s", existing.AgentID, existing.InterfaceName)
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
		Description:   coalesceString(req.Description, existing.Description),

		// Network configuration
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenAddress:     coalesceString(existing.ListenAddress, "0.0.0.0"),
			ListenPort:        coalesceInt(req.ListenPort, existing.ListenPort),
			Protocol:          coalesceString(req.Protocol, existing.Protocol),
			DeviceType:        coalesceString(existing.DeviceType, "tun"),
			Topology:          coalesceString(existing.Topology, "subnet"),
			ServerNetwork:     coalesceStringPtr(req.ServerNetwork, existing.ServerNetwork),
			ServerNetworkIPv6: coalesceStringPtr(req.ServerNetworkIPv6, existing.ServerNetworkIPv6),
			PushRoutes:        coalesceStringSlice(req.PushRoutes, existing.PushRoutes),
			PushDNS:           coalesceStringSlice(req.PushDNS, existing.PushDNS),
			PushOptions:       existing.PushOptions,
		},

		// PKI - preserve existing (not editable via this endpoint)
		OVPNInterfacePKI: OVPNInterfacePKI{
			CAID:               existing.CAID,
			ServerCert:         existing.ServerCert,
			ServerKeyEncrypted: existing.ServerKeyEncrypted,
			DHParams:           existing.DHParams,
			TLSAuthKey:         existing.TLSAuthKey,
			TLSCryptKey:        existing.TLSCryptKey,
			CRLVerify:          existing.CRLVerify,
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
			DuplicateCN:       coalesceBool(req.DuplicateCN, existing.DuplicateCN),
			ClientToClient:    coalesceBool(req.ClientToClient, existing.ClientToClient),
			Compress:          coalesceStringPtrFromString(req.Compress, existing.Compress),
			TunMTU:            effectiveTunMTU,
		},

		// Logging
		OVPNInterfaceLogging: OVPNInterfaceLogging{
			LogFile:        existing.LogFile,
			LogVerbosity:   coalesceInt(req.LogVerbosity, existing.LogVerbosity),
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
		Autostart: coalesceBool(req.Autostart, existing.Autostart),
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
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Send delete command to agent (async)
	agent := g.GetAgentByID(iface.AgentID)
	if agent != nil {
		msg := GatewayMessage{
			Type:      "openvpn_delete_interface",
			AgentID:   iface.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name": iface.InterfaceName,
			},
		}

		go func() {
			if err := agent.SendMessage(msg); err != nil {
				logger.Error("Failed to send delete interface command to agent: %v", err)
			}
		}()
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

// ============================================================================
// Helper Functions
// ============================================================================

// resolveAgentPublicEndpoint resolves the public endpoint for an agent from agent_configurations
// Returns the endpoint in order of preference: FQDN > IPv4 > IPv6, or empty string if not found
func resolveAgentPublicEndpoint(ctx context.Context, db *sql.DB, agentID string) string {
	var publicIPv4, publicIPv6, publicFQDN, endpointPreference sql.NullString

	query := `
		SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference
		FROM agent_configurations
		WHERE agent_id = $1`

	err := db.QueryRowContext(ctx, query, agentID).Scan(&publicIPv4, &publicIPv6, &publicFQDN, &endpointPreference)
	if err != nil {
		return ""
	}

	// Determine which endpoint to use based on preference
	preference := "auto"
	if endpointPreference.Valid && endpointPreference.String != "" {
		preference = endpointPreference.String
	}

	switch preference {
	case "fqdn":
		if publicFQDN.Valid && publicFQDN.String != "" {
			return publicFQDN.String
		}
	case "ipv4":
		if publicIPv4.Valid && publicIPv4.String != "" {
			return publicIPv4.String
		}
	case "ipv6":
		if publicIPv6.Valid && publicIPv6.String != "" {
			return publicIPv6.String
		}
	default: // "auto" - FQDN > IPv4 > IPv6
		if publicFQDN.Valid && publicFQDN.String != "" {
			return publicFQDN.String
		}
		if publicIPv4.Valid && publicIPv4.String != "" {
			return publicIPv4.String
		}
		if publicIPv6.Valid && publicIPv6.String != "" {
			return publicIPv6.String
		}
	}

	return ""
}

// resolveAgentPublicEndpoints batch resolves public endpoints for multiple agents
// Returns a map of agentID -> public endpoint
func resolveAgentPublicEndpoints(ctx context.Context, db *sql.DB, agentIDs []string) map[string]string {
	result := make(map[string]string)
	if len(agentIDs) == 0 {
		return result
	}

	// Build placeholders for IN clause
	placeholders := make([]string, len(agentIDs))
	args := make([]interface{}, len(agentIDs))
	for i, id := range agentIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	// #nosec G201 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query := fmt.Sprintf(`
		SELECT agent_id, public_ipv4, public_ipv6, public_fqdn, endpoint_preference
		FROM agent_configurations
		WHERE agent_id IN (%s)`, strings.Join(placeholders, ","))

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		logger.Warning("Failed to batch resolve agent endpoints: %v", err)
		return result
	}
	defer rows.Close()

	for rows.Next() {
		var agentID string
		var publicIPv4, publicIPv6, publicFQDN, endpointPreference sql.NullString

		if err := rows.Scan(&agentID, &publicIPv4, &publicIPv6, &publicFQDN, &endpointPreference); err != nil {
			continue
		}

		// Determine which endpoint to use based on preference
		preference := "auto"
		if endpointPreference.Valid && endpointPreference.String != "" {
			preference = endpointPreference.String
		}

		var endpoint string
		switch preference {
		case "fqdn":
			if publicFQDN.Valid && publicFQDN.String != "" {
				endpoint = publicFQDN.String
			}
		case "ipv4":
			if publicIPv4.Valid && publicIPv4.String != "" {
				endpoint = publicIPv4.String
			}
		case "ipv6":
			if publicIPv6.Valid && publicIPv6.String != "" {
				endpoint = publicIPv6.String
			}
		default: // "auto" - FQDN > IPv4 > IPv6
			if publicFQDN.Valid && publicFQDN.String != "" {
				endpoint = publicFQDN.String
			} else if publicIPv4.Valid && publicIPv4.String != "" {
				endpoint = publicIPv4.String
			} else if publicIPv6.Valid && publicIPv6.String != "" {
				endpoint = publicIPv6.String
			}
		}

		if endpoint != "" {
			result[agentID] = endpoint
		}
	}

	return result
}

func convertOpenVPNInterfaceToResponse(iface OpenVPNInterface) OpenVPNInterfaceResponse {
	resp := OpenVPNInterfaceResponse{
		ID:                   iface.ID,
		AgentID:              iface.AgentID,
		InterfaceName:        iface.InterfaceName,
		InterfaceType:        iface.InterfaceType,
		InterfaceRole:        iface.InterfaceRole,
		InterfaceMode:        iface.InterfaceMode,
		ListenAddress:        iface.ListenAddress,
		ListenPort:           iface.ListenPort,
		Protocol:             iface.Protocol,
		DeviceType:           iface.DeviceType,
		Topology:             iface.Topology,
		CAID:                 iface.CAID,
		CRLVerify:            iface.CRLVerify,
		AuthType:             iface.AuthType,
		AuthUserPassOptional: iface.AuthUserPassOptional,
		UsernameAsCommonName: iface.UsernameAsCommonName,
		Cipher:               iface.Cipher,
		AuthDigest:           iface.AuthDigest,
		TLSVersionMin:        iface.TLSVersionMin,
		KeepaliveInterval:    iface.KeepaliveInterval,
		KeepaliveTimeout:     iface.KeepaliveTimeout,
		MaxClients:           iface.MaxClients,
		DuplicateCN:          iface.DuplicateCN,
		ClientToClient:       iface.ClientToClient,
		LogVerbosity:         iface.LogVerbosity,
		StatusInterval:       iface.StatusInterval,
		Status:               iface.Status,
		Autostart:            iface.Autostart,
		SystemdEnabled:       iface.SystemdEnabled,
		ClientCount:          iface.ClientCount,
		CreatedAt:            iface.CreatedAt,
		UpdatedAt:            iface.UpdatedAt,
	}

	if iface.ServerNetwork != nil {
		resp.ServerNetwork = *iface.ServerNetwork
	}
	if iface.ServerNetworkIPv6 != nil {
		resp.ServerNetworkIPv6 = *iface.ServerNetworkIPv6
	}
	if iface.ProcessID != nil {
		resp.ProcessID = iface.ProcessID
	}

	// MTU and Description
	resp.TunMTU = iface.TunMTU
	resp.Description = iface.Description

	// Network configuration arrays
	resp.PushRoutes = iface.PushRoutes
	resp.PushDNS = iface.PushDNS
	resp.PushOptions = iface.PushOptions

	// Compression
	if iface.Compress != nil {
		resp.Compress = *iface.Compress
	}

	// TLS configuration
	if iface.TLSCipher != nil {
		resp.TLSCipher = *iface.TLSCipher
	}

	// Overlay configuration (for overlay_clients role)
	if iface.OverlayProviderInterfaceID != nil {
		resp.OverlayProviderInterfaceID = iface.OverlayProviderInterfaceID
	}
	if iface.OverlayProviderVPNType != nil {
		resp.OverlayProviderVPNType = *iface.OverlayProviderVPNType
	}
	resp.OverlayRoutingPolicy = iface.OverlayRoutingPolicy

	return resp
}

func convertOpenVPNClientToResponse(client OpenVPNClient) OpenVPNClientResponse {
	// Check if certificate exists and is not empty
	hasCertificate := client.CertificatePEM != nil && *client.CertificatePEM != ""
	canDownload := hasCertificate && !client.CertificateRevoked

	resp := OpenVPNClientResponse{
		ID:                 client.ID,
		InterfaceID:        client.InterfaceID,
		ClientName:         client.ClientName,
		ClientType:         client.ClientType,
		CertificateRevoked: client.CertificateRevoked,
		BytesReceived:      client.BytesReceived,
		BytesSent:          client.BytesSent,
		IsConnected:        client.IsConnected,
		PersistentTunnel:   client.PersistentTunnel,
		CanDownloadConfig:  canDownload,
		CreatedAt:          client.CreatedAt,
		UpdatedAt:          client.UpdatedAt,
	}

	if client.UserID != nil {
		resp.UserID = *client.UserID
	}
	if client.AssignedIP != nil {
		resp.AssignedIP = *client.AssignedIP
	}

	// Copy CCD options (networks behind server / client networks)
	resp.PushRoutes = client.PushRoutes
	resp.IRoutes = client.IRoute

	// Connection state fields
	resp.ConnectedSince = client.ConnectedSince
	if client.RealAddress != nil {
		resp.RealAddress = *client.RealAddress
	}
	if client.VirtualAddress != nil {
		resp.VirtualAddress = *client.VirtualAddress
	}
	if client.VirtualAddressIPv6 != nil {
		resp.VirtualAddressV6 = *client.VirtualAddressIPv6
	}

	return resp
}

func (g *Gateway) logOpenVPNControlEvent(agentID, interfaceName, eventType string, r *http.Request, success bool, errorMsg string) {
	userEmail := ""
	if email := r.Context().Value("user_email"); email != nil {
		userEmail = email.(string)
	}

	eventID := uuid.New().String()

	_, err := g.dbManager.GetDB().ExecContext(r.Context(), `
		INSERT INTO openvpn_control_events
		(event_id, interface_name, agent_id, event_type, user_email, success, error_message, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, eventID, interfaceName, agentID, eventType, userEmail, success, errorMsg, time.Now())

	if err != nil {
		logger.Warning("Failed to log OpenVPN control event: %v", err)
	}
}

// validateOpenVPNRoleModeCombination validates OpenVPN interface role and mode combination
// Returns HTTP status code and error message if validation fails, (0, "") if valid
func validateOpenVPNRoleModeCombination(req OpenVPNInterfaceCreateRequest) (int, string) {
	// Validate Role and Mode are provided together
	if (req.InterfaceRole == "" && req.InterfaceMode != "") || (req.InterfaceRole != "" && req.InterfaceMode == "") {
		return http.StatusBadRequest, "both interface_role and interface_mode must be provided together, or neither"
	}

	// If neither Role nor Mode provided, use legacy InterfaceType (backward compatibility)
	if req.InterfaceRole == "" && req.InterfaceMode == "" {
		// Legacy validation: ensure InterfaceType is valid
		validTypes := []string{"server", "client", "p2p"}
		isValid := false
		for _, t := range validTypes {
			if req.InterfaceType == t {
				isValid = true
				break
			}
		}
		if !isValid {
			return http.StatusBadRequest, "invalid interface_type: must be server, client, or p2p"
		}
		return 0, ""
	}

	// Validate Role
	validRoles := []string{"server", "client", "routing", "overlay", "overlay_providers", "overlay_clients"}
	isValidRole := false
	for _, role := range validRoles {
		if req.InterfaceRole == role {
			isValidRole = true
			break
		}
	}
	if !isValidRole {
		return http.StatusBadRequest, "invalid interface_role: must be server, client, routing, overlay, overlay_providers, or overlay_clients"
	}

	// Validate Mode
	validModes := []string{"server", "client", "hybrid"}
	isValidMode := false
	for _, mode := range validModes {
		if req.InterfaceMode == mode {
			isValidMode = true
			break
		}
	}
	if !isValidMode {
		return http.StatusBadRequest, "invalid interface_mode: must be server, client, or hybrid"
	}

	// Validate Mode consistency with configuration
	// server mode: must have listen_port, no endpoints
	// client mode: must have endpoints, typically no listen_port
	// hybrid mode: must have both listen_port and endpoints
	if req.InterfaceMode == "server" {
		if req.ListenPort <= 0 {
			return http.StatusBadRequest, "server mode requires a valid listen_port"
		}
	} else if req.InterfaceMode == "client" {
		// Client mode typically doesn't require listen_port for OpenVPN
		// This is different from WireGuard where clients might still listen
	} else if req.InterfaceMode == "hybrid" {
		if req.ListenPort <= 0 {
			return http.StatusBadRequest, "hybrid mode requires a valid listen_port"
		}
	}

	return 0, ""
}

// ============================================================================
// Import Interface Handler
// ============================================================================

// HandleImportOpenVPNInterface imports an existing OpenVPN interface from the agent filesystem.
// POST /api/v1/openvpn/interfaces/import
// This is useful for importing interfaces that were created before database sync was working.
func (g *Gateway) HandleImportOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AgentID       string `json:"agent_id"`
		InterfaceName string `json:"interface_name"`
		InterfaceRole string `json:"interface_role,omitempty"`
		InterfaceMode string `json:"interface_mode,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.AgentID == "" || req.InterfaceName == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and interface_name are required", nil)
		return
	}

	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// Check if interface already exists in database
	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	existing, _ := repo.GetByName(r.Context(), req.AgentID, req.InterfaceName)
	if existing != nil {
		respondWithError(w, http.StatusConflict, "Interface already exists in database", nil)
		return
	}

	// Request PKI data from agent
	msg := GatewayMessage{
		Type:      "openvpn_get_pki_data",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": req.InterfaceName,
		},
	}

	logger.Info("Requesting PKI data from agent for interface %s", req.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to get PKI data from agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get PKI data from agent", err)
		return
	}

	if resp == nil || resp.Data == nil {
		logger.Error("Empty response from agent")
		respondWithError(w, http.StatusInternalServerError, "Empty response from agent", nil)
		return
	}

	success, _ := resp.Data["success"].(bool)
	if !success {
		errMsg, _ := resp.Data["error"].(string)
		logger.Error("Agent reported failure: %s", errMsg)
		respondWithError(w, http.StatusInternalServerError, "Failed to read PKI data: "+errMsg, nil)
		return
	}

	result, ok := resp.Data["result"].(map[string]interface{})
	if !ok {
		logger.Error("Invalid result format from agent")
		respondWithError(w, http.StatusInternalServerError, "Invalid response format from agent", nil)
		return
	}

	// Extract PKI data from agent response
	caCert, _ := result["ca_cert"].(string)
	caKey, _ := result["ca_key"].(string)
	serverCert, _ := result["server_cert"].(string)
	serverKey, _ := result["server_key"].(string)
	dhParams, _ := result["dh_params"].(string)
	tlsAuthKey, _ := result["tls_auth_key"].(string)
	serverNetwork, _ := result["server_network"].(string)
	listenPort, _ := result["listen_port"].(float64)
	protocol, _ := result["protocol"].(string)
	cipher, _ := result["cipher"].(string)
	systemdEnabled, _ := result["systemd_enabled"].(bool)
	isRunning, _ := result["is_running"].(bool)

	if caCert == "" || caKey == "" {
		respondWithError(w, http.StatusNotFound, "CA certificate or key not found on agent", nil)
		return
	}

	// Create CA entry in database
	caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
	caName := fmt.Sprintf("%s-CA", req.InterfaceName)

	// Encrypt the CA private key at rest (reads use decryptKeyMaterial,
	// which tolerates this envelope and legacy plaintext PEM alike).
	encryptedCAKey := caKey
	if enc, encErr := g.agentKeyManager.EncryptKey(caKey); encErr == nil {
		encryptedCAKey = enc
	} else {
		logger.Error("Failed to encrypt CA key for interface %s: %v", req.InterfaceName, encErr)
	}

	caReq := &CreateOpenVPNCARequest{
		Name:           caName,
		AgentID:        req.AgentID,
		CACert:         caCert,
		CAKeyEncrypted: encryptedCAKey,
		OVPNCAConfig: OVPNCAConfig{
			KeySize:   4096,
			Digest:    "sha256",
			DaysValid: 3650, // 10 years
		},
		OVPNCASubject: OVPNCASubject{
			Country:      stringPtr("DE"),
			Organization: stringPtr("Privycs OpenVPN"),
			CommonName:   caName,
		},
	}

	createdCA, err := caRepo.Create(r.Context(), caReq)
	if err != nil {
		logger.Error("Failed to create CA: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create CA", err)
		return
	}
	logger.Info("Created CA %d (%s) for interface %s", createdCA.ID, caName, req.InterfaceName)

	// Set defaults for role/mode
	interfaceRole := req.InterfaceRole
	interfaceMode := req.InterfaceMode
	if interfaceRole == "" {
		interfaceRole = "server"
	}
	if interfaceMode == "" {
		interfaceMode = "server"
	}

	// Default protocol
	if protocol == "" {
		protocol = "udp"
	}

	// Convert PKI data to pointers
	var serverNetworkPtr, serverCertPtr, serverKeyPtr, dhParamsPtr, tlsAuthKeyPtr *string
	if serverNetwork != "" {
		serverNetworkPtr = &serverNetwork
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
	if dhParams != "" {
		dhParamsPtr = &dhParams
	}
	if tlsAuthKey != "" {
		tlsAuthKeyPtr = &tlsAuthKey
	}

	// Determine status
	status := "inactive"
	if isRunning {
		status = "active"
	}

	// Create interface entry in database
	dbReq := &CreateOpenVPNInterfaceRequest{
		AgentID:       req.AgentID,
		InterfaceName: req.InterfaceName,
		InterfaceType: "server",
		InterfaceRole: interfaceRole,
		InterfaceMode: interfaceMode,
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenPort:    int(listenPort),
			Protocol:      protocol,
			ServerNetwork: serverNetworkPtr,
		},
		OVPNInterfacePKI: OVPNInterfacePKI{
			CAID:               &createdCA.ID,
			ServerCert:         serverCertPtr,
			ServerKeyEncrypted: serverKeyPtr,
			DHParams:           dhParamsPtr,
			TLSAuthKey:         tlsAuthKeyPtr,
		},
		OVPNInterfaceSecurity: OVPNInterfaceSecurity{
			Cipher: cipher,
		},
		Autostart: systemdEnabled,
	}

	created, err := repo.Create(r.Context(), dbReq)
	if err != nil {
		logger.Error("Failed to create interface: %v", err)
		// Rollback CA creation
		_ = caRepo.Delete(r.Context(), createdCA.ID)
		respondWithError(w, http.StatusInternalServerError, "Failed to create interface", err)
		return
	}

	// Update status
	_, _ = g.dbManager.GetDB().ExecContext(r.Context(),
		"UPDATE openvpn_interfaces SET status = $1, systemd_enabled = $2 WHERE id = $3",
		status, systemdEnabled, created.ID)

	logger.Info("Successfully imported interface %s (ID: %d) with CA %s (ID: %d)",
		req.InterfaceName, created.ID, caName, createdCA.ID)

	g.logOpenVPNControlEvent(req.AgentID, req.InterfaceName, "import", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"message":   "Interface imported successfully",
		"interface": convertOpenVPNInterfaceToResponse(*created),
		"ca": map[string]interface{}{
			"id":   createdCA.ID,
			"name": createdCA.Name,
		},
	})
}

// ============================================================================
// Helper functions for merging update requests with existing data
// ============================================================================

// coalesceString returns newVal if non-empty, otherwise existing
func coalesceString(newVal, existing string) string {
	if newVal != "" {
		return newVal
	}
	return existing
}

// coalesceStringPtr returns a pointer to newVal if non-empty, otherwise existing
func coalesceStringPtr(newVal string, existing *string) *string {
	if newVal != "" {
		return &newVal
	}
	return existing
}

// coalesceStringPtrFromString returns a pointer to newVal if non-empty, otherwise existing
func coalesceStringPtrFromString(newVal string, existing *string) *string {
	if newVal != "" {
		return &newVal
	}
	return existing
}

// coalesceInt returns newVal if non-zero, otherwise existing
func coalesceInt(newVal, existing int) int {
	if newVal != 0 {
		return newVal
	}
	return existing
}

// coalesceIntPtr returns the pointer value if non-nil, otherwise the fallback.
func coalesceIntPtr(ptr *int, fallback int) int {
	if ptr != nil {
		return *ptr
	}
	return fallback
}

// coalesceBool returns newVal (since we can't distinguish false from unset)
// For boolean fields, the request value is always used
func coalesceBool(newVal, existing bool) bool {
	// For bool, we can't distinguish "explicitly set to false" from "not set"
	// So we prefer the existing value unless the update explicitly changes behavior
	// In practice, the frontend should send all boolean values
	return newVal || existing
}

// coalesceStringSlice returns newVal if non-empty, otherwise existing
func coalesceStringSlice(newVal, existing []string) []string {
	if len(newVal) > 0 {
		return newVal
	}
	return existing
}

// ptrToString safely dereferences a string pointer, returning empty string if nil
func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// resolveOpenVPNPushDNS returns the DNS servers for an OpenVPN interface push.
// It ensures the agent's own DNS IP (dns_ipv4_primary from agent_configurations)
// is always included as the first entry, so VPN clients can resolve internal
// domains (e.g. *.privycs.internal) served by CoreDNS on the agent.
// If the interface has explicit push_dns configured, those are appended after.
// This mirrors the IPSec pattern in resolveIPSecPoolDNS().
func (g *Gateway) resolveOpenVPNPushDNS(ctx context.Context, pushDNS []string, agentID string) []string {
	// Load the agent's own DNS IP (where CoreDNS runs)
	var agentDNSIP string
	if g.dbManager != nil {
		var dnsPrimary sql.NullString
		err := g.dbManager.GetDB().QueryRowContext(ctx,
			`SELECT dns_ipv4_primary FROM agent_configurations WHERE agent_id = $1`,
			agentID,
		).Scan(&dnsPrimary)
		if err == nil && dnsPrimary.Valid && dnsPrimary.String != "" {
			agentDNSIP = dnsPrimary.String
		}
	}

	var result []string

	// Agent DNS IP first -- ensures internal domain resolution works
	if agentDNSIP != "" {
		result = append(result, agentDNSIP)
	}

	if len(pushDNS) > 0 {
		// Append explicit push_dns, skip duplicates of agentDNSIP
		for _, dns := range pushDNS {
			if dns != agentDNSIP {
				result = append(result, dns)
			}
		}
	}

	return result
}
