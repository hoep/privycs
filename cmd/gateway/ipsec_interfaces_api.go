package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/lib/pq"
)

// ============================================================================
// IPSec Interface API Handlers
// ============================================================================

// HandleGetIPSecInterfaces returns all IPSec interfaces with optional filtering.
// GET /api/v1/ipsec/interfaces
func (g *Gateway) HandleGetIPSecInterfaces(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	status := r.URL.Query().Get("status")
	interfaceType := r.URL.Query().Get("type")
	interfaceRole := r.URL.Query().Get("role")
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

	filter := &IPSecInterfaceFilter{
		Limit:  limit,
		Offset: offset,
	}
	if agentID != "" {
		filter.AgentID = &agentID
	}
	if status != "" {
		filter.Status = &status
	}
	if interfaceType != "" {
		filter.InterfaceType = &interfaceType
	}
	if interfaceRole != "" {
		filter.InterfaceRole = &interfaceRole
	}

	interfaces, total, err := g.getIPSecInterfaces(r.Context(), filter)
	if err != nil {
		logger.Error("Failed to get IPSec interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interfaces", nil)
		return
	}

	response := make([]IPSecInterfaceResponse, 0, len(interfaces))
	for _, iface := range interfaces {
		response = append(response, convertIPSecInterfaceToResponse(iface))
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interfaces": response,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleGetIPSecInterface returns a single IPSec interface by ID.
// GET /api/v1/ipsec/interfaces/{id}
func (g *Gateway) HandleGetIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	iface, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Get connections for this interface
	connections, _ := g.getIPSecConnectionsByInterfaceID(r.Context(), id)

	response := convertIPSecInterfaceToResponse(*iface)
	if connections != nil {
		response.Connections = make([]IPSecConnectionResponse, 0, len(connections))
		for _, conn := range connections {
			response.Connections = append(response.Connections, convertIPSecConnectionToResponse(conn))
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleCreateIPSecInterface creates a new IPSec interface.
// POST /api/v1/ipsec/interfaces
func (g *Gateway) HandleCreateIPSecInterface(w http.ResponseWriter, r *http.Request) {
	var req CreateIPSecInterfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate required fields
	if req.AgentID == "" || req.InterfaceName == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and interface_name are required", nil)
		return
	}

	if req.AuthMethod == "" {
		respondWithError(w, http.StatusBadRequest, "auth_method is required", nil)
		return
	}

	// Verify agent exists and is connected
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// Check for existing interface with same name
	existing, _ := g.getIPSecInterfaceByName(r.Context(), req.AgentID, req.InterfaceName)
	if existing != nil {
		respondWithError(w, http.StatusConflict, "Interface with this name already exists", nil)
		return
	}

	// Set defaults for required fields
	// Note: InterfaceRole and InterfaceMode are derived in createIPSecInterface
	// based on InterfaceType and IKEVersion respectively
	if req.InterfaceType == "" {
		req.InterfaceType = "roadwarrior"
	}
	if req.IKEVersion == 0 {
		req.IKEVersion = 2 // Default to IKEv2
	}
	if req.ListenPort == 0 {
		req.ListenPort = 500 // IKE default port
	}

	// Validate IPSec-specific sanity (self-loop, identity collision, catch-all trap).
	// Rejects configurations that have been observed to kill the agent host's
	// IPv4 stack or produce unroutable tunnels.
	localID := ""
	if req.LocalID != nil {
		localID = *req.LocalID
	}
	remoteID := ""
	if req.RemoteID != nil {
		remoteID = *req.RemoteID
	}
	sanity := ipsecSanityInput{
		InterfaceType: req.InterfaceType,
		RemoteAddrs:   req.RemoteAddrs,
		LocalID:       localID,
		RemoteID:      remoteID,
		LocalTS:       req.LocalTS,
		RemoteTS:      req.RemoteTS,
	}
	if err := g.validateIPSecSanity(r.Context(), req.AgentID, sanity); err != nil {
		logIPSecValidationFailure("create", req.AgentID, req.InterfaceName, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Validate VIP pool subnet overlap across WireGuard / OpenVPN / IPSec on
	// this agent, plus overlap with the gateway's local interface addresses.
	if req.VirtualIPPool != nil && *req.VirtualIPPool != "" {
		if err := g.validateSubnetAvailable(r.Context(), req.AgentID, "ipsec", 0, *req.VirtualIPPool); err != nil {
			logIPSecValidationFailure("create", req.AgentID, req.InterfaceName, err)
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
		if err := g.validateSubnetNotLocalForAgent(r.Context(), req.AgentID, *req.VirtualIPPool); err != nil {
			logIPSecValidationFailure("create", req.AgentID, req.InterfaceName, err)
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}
	// Same checks for the IPv6 VIP pool. Previously the create handler only
	// validated the v4 pool — the update handler validated both, so the
	// gap only affected new IPSec interfaces.
	if req.VirtualIPPoolIPv6 != nil && *req.VirtualIPPoolIPv6 != "" {
		if err := g.validateSubnetAvailable(r.Context(), req.AgentID, "ipsec", 0, *req.VirtualIPPoolIPv6); err != nil {
			logIPSecValidationFailure("create", req.AgentID, req.InterfaceName, err)
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
		if err := g.validateSubnetNotLocalForAgent(r.Context(), req.AgentID, *req.VirtualIPPoolIPv6); err != nil {
			logIPSecValidationFailure("create", req.AgentID, req.InterfaceName, err)
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// Validate IPSec-specific dual-port availability (IKE + NAT-T 4500).
	if err := g.validateIPSecPortAvailable(r.Context(), req.AgentID, 0, req.ListenPort); err != nil {
		logIPSecValidationFailure("create", req.AgentID, req.InterfaceName, err)
		respondWithError(w, http.StatusConflict, err.Error(), nil)
		return
	}

	// overlay_clients role MUST link to a provider interface (parity with
	// WG and OpenVPN). Without the link the routing layer has nothing to
	// hand traffic off to; we'd end up with an interface that exists but
	// silently drops shielded-client traffic.
	if req.InterfaceRole == "overlay_clients" && req.OverlayProviderInterfaceID == nil {
		respondWithError(w, http.StatusBadRequest,
			"overlay_clients interfaces require overlay_provider_interface_id", nil)
		return
	}

	// TODO: Send command to agent to create IPSec interface when strongSwan is available
	// For now, skip agent command and just create DB entry since strongSwan may not be installed
	// The actual swanctl configuration will be deployed when the interface is started
	logger.Info("Creating IPSec interface %s in database (agent deployment pending strongSwan installation)", req.InterfaceName)

	// Create interface in database
	created, err := g.createIPSecInterface(r.Context(), &req)
	if err != nil {
		logger.Error("Failed to create IPSec interface in DB: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create interface", nil)
		return
	}

	// Log control event
	g.logIPSecControlEvent(req.AgentID, req.InterfaceName, "create", r, true, "")

	// Auto-provision PKI when auth_method is pubkey and no CA/cert was explicitly provided
	if req.AuthMethod == "pubkey" && req.CAID == nil && req.LocalCertID == nil {
		g.autoProvisonIPSecPKI(r.Context(), req.AgentID, req.InterfaceName, &req, created.ID)
		// Re-fetch the interface so the response includes ca_id and local_cert_id
		refreshed, err := g.getIPSecInterfaceByID(r.Context(), created.ID)
		if err == nil {
			created = refreshed
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertIPSecInterfaceToResponse(*created))
}

// HandleUpdateIPSecInterface updates an IPSec interface.
// PUT /api/v1/ipsec/interfaces/{id}
func (g *Gateway) HandleUpdateIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", id) {
		return
	}

	var req UpdateIPSecInterfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Validate subnet overlap + local-interface overlap if VIP pool changed.
	if req.VirtualIPPool != nil && *req.VirtualIPPool != "" {
		existingPool := ""
		if existing.VirtualIPPool != nil {
			existingPool = *existing.VirtualIPPool
		}
		if *req.VirtualIPPool != existingPool {
			if err := g.validateSubnetAvailable(r.Context(), existing.AgentID, "ipsec", id, *req.VirtualIPPool); err != nil {
				respondWithError(w, http.StatusConflict, err.Error(), nil)
				return
			}
			if err := g.validateSubnetNotLocalForAgent(r.Context(), existing.AgentID, *req.VirtualIPPool); err != nil {
				respondWithError(w, http.StatusConflict, err.Error(), nil)
				return
			}
		}
	}
	if req.VirtualIPPoolIPv6 != nil && *req.VirtualIPPoolIPv6 != "" {
		existingPoolV6 := ""
		if existing.VirtualIPPoolIPv6 != nil {
			existingPoolV6 = *existing.VirtualIPPoolIPv6
		}
		if *req.VirtualIPPoolIPv6 != existingPoolV6 {
			if err := g.validateSubnetAvailable(r.Context(), existing.AgentID, "ipsec", id, *req.VirtualIPPoolIPv6); err != nil {
				respondWithError(w, http.StatusConflict, err.Error(), nil)
				return
			}
			if err := g.validateSubnetNotLocalForAgent(r.Context(), existing.AgentID, *req.VirtualIPPoolIPv6); err != nil {
				respondWithError(w, http.StatusConflict, err.Error(), nil)
				return
			}
		}
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Determine if identity changed (requires restart)
	identityChanged := false
	if req.IdentityChanged != nil && *req.IdentityChanged {
		identityChanged = true
	}
	restartRequired := identityChanged
	if req.RestartRequired != nil && *req.RestartRequired {
		restartRequired = true
	}

	// Merge request values with existing - the agent gets the FULL effective config,
	// not just the delta. Without this, nil optional fields wipe out existing values.
	effectivePoolAddrs := ptrToString(existing.VirtualIPPool)
	if req.VirtualIPPool != nil {
		effectivePoolAddrs = *req.VirtualIPPool
	}
	effectivePoolAddrsIPv6 := ptrToString(existing.VirtualIPPoolIPv6)
	if req.VirtualIPPoolIPv6 != nil {
		effectivePoolAddrsIPv6 = *req.VirtualIPPoolIPv6
	} else if effectivePoolAddrsIPv6 == "" && effectivePoolAddrs != "" {
		effectivePoolAddrsIPv6 = generateIPv6PoolFromIPv4(effectivePoolAddrs)
	}
	effectiveLocalID := ptrToString(existing.LocalID)
	if req.LocalID != nil {
		effectiveLocalID = *req.LocalID
	}
	effectiveRemoteID := ptrToString(existing.RemoteID)
	if req.RemoteID != nil {
		effectiveRemoteID = *req.RemoteID
	}
	effectiveDNS := existing.PushDNS
	if len(req.PushDNS) > 0 {
		effectiveDNS = req.PushDNS
	}
	effectiveIKEProposals := existing.IKEProposals
	if len(req.IKEProposals) > 0 {
		effectiveIKEProposals = req.IKEProposals
	}
	effectiveESPProposals := existing.ESPProposals
	if len(req.ESPProposals) > 0 {
		effectiveESPProposals = req.ESPProposals
	}
	effectiveIKELifetime := ptrToString(existing.IKELifetime)
	if req.IKELifetime != nil {
		effectiveIKELifetime = *req.IKELifetime
	}
	effectiveESPLifetime := ptrToString(existing.ESPLifetime)
	if req.ESPLifetime != nil {
		effectiveESPLifetime = *req.ESPLifetime
	}
	effectiveDPDDelay := ptrToString(existing.DPDDelay)
	if req.DPDDelay != nil {
		effectiveDPDDelay = *req.DPDDelay
	}
	effectiveDPDTimeout := ptrToString(existing.DPDTimeout)
	if req.DPDTimeout != nil {
		effectiveDPDTimeout = *req.DPDTimeout
	}
	effectiveLocalAddrs := existing.LocalAddrs
	if len(req.LocalAddrs) > 0 {
		effectiveLocalAddrs = req.LocalAddrs
	}
	effectiveRemoteAddrs := existing.RemoteAddrs
	if len(req.RemoteAddrs) > 0 {
		effectiveRemoteAddrs = req.RemoteAddrs
	}
	effectiveLocalTS := existing.LocalTS
	if len(req.LocalTS) > 0 {
		effectiveLocalTS = req.LocalTS
	}
	effectiveRemoteTS := existing.RemoteTS
	if len(req.RemoteTS) > 0 {
		effectiveRemoteTS = req.RemoteTS
	}

	// Validate the EFFECTIVE (post-merge) config for IPSec sanity. Catches
	// cases where UPDATE restores a previously-saved broken config (e.g. the
	// catch-all trap policy that killed the IPv4 stack on 2026-04-17).
	sanity := ipsecSanityInput{
		InterfaceType: existing.InterfaceType,
		RemoteAddrs:   effectiveRemoteAddrs,
		LocalID:       effectiveLocalID,
		RemoteID:      effectiveRemoteID,
		LocalTS:       effectiveLocalTS,
		RemoteTS:      effectiveRemoteTS,
	}
	if err := g.validateIPSecSanity(r.Context(), existing.AgentID, sanity); err != nil {
		logIPSecValidationFailure("update", existing.AgentID, existing.InterfaceName, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Validate dual-port availability on UPDATE (only when listen_port changed).
	if req.ListenPort != nil && *req.ListenPort != existing.ListenPort {
		if err := g.validateIPSecPortAvailable(r.Context(), existing.AgentID, id, *req.ListenPort); err != nil {
			logIPSecValidationFailure("update", existing.AgentID, existing.InterfaceName, err)
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// Send update command to agent with FULL effective config (merged req + existing)
	msg := GatewayMessage{
		Type:      "ipsec_update_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name":   existing.InterfaceName,
			"interface_id":     id,
			"listen_port":      coalesceIntPtr(req.ListenPort, existing.ListenPort),
			"local_id":         effectiveLocalID,
			"remote_id":        effectiveRemoteID,
			"local_addrs":      effectiveLocalAddrs,
			"remote_addrs":     effectiveRemoteAddrs,
			"pool_name":        existing.InterfaceName + "-pool",
			"pool_addrs":       effectivePoolAddrs,
			"pool_addrs_ipv6":  effectivePoolAddrsIPv6,
			"pool_dns":         g.resolveIPSecPoolDNS(r.Context(), effectiveDNS, existing.AgentID),
			"pool_dns_domains": g.resolveIPSecPoolDNSDomains(r.Context()),
			"ike_proposals":    effectiveIKEProposals,
			"ike_lifetime":     effectiveIKELifetime,
			"esp_proposals":    effectiveESPProposals,
			"esp_lifetime":     effectiveESPLifetime,
			"local_ts":         effectiveLocalTS,
			"remote_ts":        effectiveRemoteTS,
			"dpd_delay":        effectiveDPDDelay,
			"dpd_timeout":      effectiveDPDTimeout,
			"restart_required": restartRequired,
			"identity_changed": identityChanged,
		},
	}

	logger.Info("Sending ipsec_update_interface command for interface %s", existing.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to update IPSec interface on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update interface on agent", err)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Interface update failed: "+errMsg, nil)
			return
		}
	}

	// Update interface in database
	updated, err := g.updateIPSecInterface(r.Context(), id, &req)
	if err != nil {
		logger.Error("Failed to update IPSec interface in DB: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update interface", nil)
		return
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "update", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertIPSecInterfaceToResponse(*updated))
}

// HandleDeleteIPSecInterface deletes an IPSec interface.
// DELETE /api/v1/ipsec/interfaces/{id}
func (g *Gateway) HandleDeleteIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", id) {
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent != nil {
		// Send delete command to agent
		msg := GatewayMessage{
			Type:      "ipsec_delete_interface",
			AgentID:   existing.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name": existing.InterfaceName,
				"interface_id":   id,
			},
		}

		logger.Info("Sending ipsec_delete_interface command for interface %s", existing.InterfaceName)
		resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
		if err != nil {
			logger.Warning("Failed to delete IPSec interface on agent (will delete from DB anyway): %v", err)
		} else if resp != nil && resp.Data != nil {
			if success, _ := resp.Data["success"].(bool); !success {
				errMsg, _ := resp.Data["error"].(string)
				logger.Warning("Agent reported failure (will delete from DB anyway): %s", errMsg)
			}
		}
	} else {
		logger.Warning("Agent not connected, deleting interface from DB only")
	}

	// Delete from database
	if err := g.deleteIPSecInterface(r.Context(), id); err != nil {
		logger.Error("Failed to delete IPSec interface from DB: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete interface", nil)
		return
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "delete", r, true, "")

	w.WriteHeader(http.StatusNoContent)
}

// HandleStartIPSecInterface starts an IPSec interface.
// POST /api/v1/ipsec/interfaces/{id}/start
func (g *Gateway) HandleStartIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Build the full ipsec_start_interface payload. Shared with the
	// digital-twin deploy path (deployIPSecInterfaceToAgent) so a cloned
	// interface renders a byte-identical, working swanctl config.
	startData := g.buildIPSecStartPayload(r.Context(), existing, id)

	msg := GatewayMessage{
		Type:      "ipsec_start_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      startData,
	}

	logger.Info("Sending ipsec_start_interface command for interface %s (eap: %v)", existing.InterfaceName, existing.EAPEnabled)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to start IPSec interface on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to start interface on agent", err)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Interface start failed: "+errMsg, nil)
			return
		}
	}

	// Update status in database to 'active' AND is_running=true.
	// Without is_running the dashboard shows "not running" even though
	// swanctl has the connection loaded — observed for overlay_clients
	// shields where the API returned success but the DB flag stayed
	// false (mirror of the deployIPSecToAgent pattern in the
	// migration-service).
	if err := g.updateIPSecInterfaceStatus(r.Context(), id, "active"); err != nil {
		logger.Warning("Failed to update interface status: %v", err)
	}
	if _, err := g.dbManager.GetDB().ExecContext(r.Context(),
		`UPDATE ipsec_interfaces SET is_running = true, updated_at = NOW() WHERE id = $1`,
		id); err != nil {
		logger.Warning("Failed to set is_running=true for IPSec interface %d: %v", id, err)
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "start", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface started successfully",
	})
}

// buildIPSecStartPayload assembles the full ipsec_start_interface agent
// payload (certs, pools, proposals, PSK/PPK, EAP users, TS overrides)
// from a loaded interface row. Extracted from HandleStartIPSecInterface
// so the digital-twin deploy path renders a byte-identical, working
// swanctl config instead of the near-empty payload it sent before.
func (g *Gateway) buildIPSecStartPayload(ctx context.Context, existing *IPSecInterface, id int) map[string]interface{} {
	// Resolve certificate file paths from DB for pubkey auth
	localCerts, caCerts := g.resolveIPSecCertPaths(ctx, existing)

	startData := map[string]interface{}{
		"interface_name": existing.InterfaceName,
		"interface_id":   id,
		"interface_type": existing.InterfaceType,
		"create_config":  true,
		"auth_method":    existing.AuthMethod,
	}
	if existing.LocalID != nil {
		startData["local_id"] = *existing.LocalID
	}
	if existing.RemoteID != nil {
		startData["remote_id"] = *existing.RemoteID
	}
	if len(localCerts) > 0 {
		startData["local_certs"] = localCerts
	}
	if len(caCerts) > 0 {
		startData["ca_certs"] = caCerts
		// Constrain peer-config matching to clients signed by this CA.
		// Without this, multiple roadwarrior interfaces with remote_addrs=%any
		// compete and strongSwan picks one alphabetically, which can surface
		// the wrong server cert to Windows IKEv2 (error 13801).
		startData["remote_ca_certs"] = caCerts
	}
	if existing.VirtualIPPool != nil {
		startData["pool_name"] = existing.InterfaceName + "-pool"
		startData["pool_addrs"] = *existing.VirtualIPPool
		// Use the DB-configured IPv6 pool when present; only fall back to
		// auto-derivation when the column is empty.
		if existing.VirtualIPPoolIPv6 != nil && *existing.VirtualIPPoolIPv6 != "" {
			startData["pool_addrs_ipv6"] = *existing.VirtualIPPoolIPv6
		} else if ipv6Pool := generateIPv6PoolFromIPv4(*existing.VirtualIPPool); ipv6Pool != "" {
			startData["pool_addrs_ipv6"] = ipv6Pool
		}
	}
	if poolDNS := g.resolveIPSecPoolDNS(ctx, existing.PushDNS, existing.AgentID); len(poolDNS) > 0 {
		startData["pool_dns"] = poolDNS
	}
	if dnsDomains := g.resolveIPSecPoolDNSDomains(ctx); len(dnsDomains) > 0 {
		startData["pool_dns_domains"] = dnsDomains
	}
	if len(existing.IKEProposals) > 0 {
		startData["ike_proposals"] = existing.IKEProposals
	}
	if len(existing.ESPProposals) > 0 {
		startData["esp_proposals"] = existing.ESPProposals
	}
	if len(existing.LocalAddrs) > 0 {
		startData["local_addrs"] = existing.LocalAddrs
	}
	if len(existing.RemoteAddrs) > 0 {
		startData["remote_addrs"] = existing.RemoteAddrs
	}
	if len(existing.LocalTS) > 0 {
		startData["local_ts"] = existing.LocalTS
	}
	// Default local_ts = full-tunnel (0.0.0.0/0, ::/0). push_routes is
	// reserved for client-side route injection (analog OpenVPN
	// push "route ...") and must NOT narrow the server's local_ts —
	// that would silently force split-tunnel at the IKE layer and
	// prevent Internet traffic going through the VPN. Per-connection
	// bypass-conns (generated when ipsec_bypass_networks rows exist
	// for an identity) handle the SA-level exclusion semantics
	// separately. Bypass/excluded "internal subnets" are agent-side
	// ip-rule + iptables-MARK concerns, NOT local_ts narrowing.
	// See project_bypass_excluded_architecture.md.
	if _, hasLocalTS := startData["local_ts"]; !hasLocalTS {
		localTS := []string{"0.0.0.0/0"}
		// Append ::/0 only when the interface has a v6 virtual-IP pool;
		// without it the server has no v6 egress and blanket ::/0 would
		// black-hole every client v6 packet into a v6-less tunnel.
		if existing.VirtualIPPoolIPv6 != nil && strings.TrimSpace(*existing.VirtualIPPoolIPv6) != "" {
			localTS = append(localTS, "::/0")
		}
		startData["local_ts"] = localTS
	}
	if len(existing.RemoteTS) > 0 {
		startData["remote_ts"] = existing.RemoteTS
	}
	if existing.IKELifetime != nil {
		startData["ike_lifetime"] = *existing.IKELifetime
	}
	if existing.ESPLifetime != nil {
		startData["esp_lifetime"] = *existing.ESPLifetime
	}
	if existing.DPDDelay != nil {
		startData["dpd_delay"] = *existing.DPDDelay
	}
	if existing.DPDTimeout != nil {
		startData["dpd_timeout"] = *existing.DPDTimeout
	}
	if existing.PSKEncrypted != nil {
		startData["psk"] = g.decryptKeyMaterial(existing.AgentID, *existing.PSKEncrypted)
	}
	// Post-quantum safe (RFC 8784) PPK: decrypt the persisted secret with
	// the gateway's master key and push the cleartext to the agent.
	if existing.PQSafe && existing.PPKID != nil && existing.PPKSecretEncrypted != nil {
		decrypted, decErr := g.agentKeyManager.DecryptWithAnyAgentKey(existing.AgentID, *existing.PPKSecretEncrypted)
		if decErr != nil {
			logger.Warning("IPSec interface %s: PPK decrypt failed (%v) — falling back to classical-only start", existing.InterfaceName, decErr)
		} else {
			startData["ppk_id"] = *existing.PPKID
			startData["ppk_secret"] = decrypted
			logger.Info("IPSec interface %s: pushing PQ-Safe PPK material (id=%s)", existing.InterfaceName, *existing.PPKID)
		}
	}
	if existing.StartAction != nil {
		startData["start_action"] = *existing.StartAction
	}
	if existing.Mode != nil {
		startData["mode"] = *existing.Mode
	}
	// MOBIKE (RFC 4555) - allows SA to survive IP address changes (WiFi/cellular handoff)
	if existing.MobIKE != nil && *existing.MobIKE {
		startData["mobike"] = true
	}
	// Force UDP encapsulation (NAT-T keepalive ~20s) even without NAT detection
	if existing.Encap != nil && *existing.Encap {
		startData["encap"] = true
	}

	// EAP-MSCHAPv2 support for Windows IKEv2 clients
	if existing.EAPEnabled {
		startData["eap_enabled"] = true
		eapUsers := g.getIPSecEAPUsers(ctx, id)
		if len(eapUsers) > 0 {
			var users []map[string]string
			for _, u := range eapUsers {
				users = append(users, map[string]string{
					"username": u.Username,
					"password": u.PasswordEncrypted,
				})
			}
			startData["eap_users"] = users
		}
	}

	// Query connections with bypass networks for per-identity TS narrowing.
	connectionOverrides := g.buildIPSecConnectionTSOverrides(ctx, id)
	if len(connectionOverrides) > 0 {
		startData["connection_overrides"] = connectionOverrides
		logger.Info("IPSec interface %s: including %d connection TS overrides for bypass networks", existing.InterfaceName, len(connectionOverrides))
	}
	return startData
}

// deployIPSecInterfaceToAgent (re)deploys a full IPSec interface config
// to its agent: load the row, build the payload, send ipsec_start_interface
// (create_config=true regenerates swanctl.conf and runs swanctl --load-all).
// This is the reusable full-deploy the digital-twin clone + autosync use —
// the agent has no working incremental ipsec_add_connection path, so a
// connection change only reaches strongSwan via a full interface re-deploy.
func (g *Gateway) deployIPSecInterfaceToAgent(ctx context.Context, interfaceID int) error {
	existing, err := g.getIPSecInterfaceByID(ctx, interfaceID)
	if err != nil {
		return fmt.Errorf("load ipsec interface %d: %w", interfaceID, err)
	}
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", existing.AgentID)
	}
	msg := GatewayMessage{
		Type:      "ipsec_start_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      g.buildIPSecStartPayload(ctx, existing, interfaceID),
	}
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		return fmt.Errorf("ipsec_start_interface command failed: %w", err)
	}
	if resp != nil && resp.Data != nil {
		if ok, _ := resp.Data["success"].(bool); !ok {
			errMsg, _ := resp.Data["error"].(string)
			return fmt.Errorf("agent reported failure: %s", errMsg)
		}
	}
	return nil
}

// HandleStopIPSecInterface stops an IPSec interface.
// POST /api/v1/ipsec/interfaces/{id}/stop
func (g *Gateway) HandleStopIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Send stop command to agent
	msg := GatewayMessage{
		Type:      "ipsec_stop_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": existing.InterfaceName,
			"interface_id":   id,
		},
	}

	logger.Info("Sending ipsec_stop_interface command for interface %s", existing.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to stop IPSec interface on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to stop interface on agent", err)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Interface stop failed: "+errMsg, nil)
			return
		}
	}

	// Update status in database to 'inactive'
	if err := g.updateIPSecInterfaceStatus(r.Context(), id, "inactive"); err != nil {
		logger.Warning("Failed to update interface status: %v", err)
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "stop", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface stopped successfully",
	})
}

// HandleRestartIPSecInterface restarts an IPSec interface.
// POST /api/v1/ipsec/interfaces/{id}/restart
func (g *Gateway) HandleRestartIPSecInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Resolve certificate file paths from DB for pubkey auth
	localCerts, caCerts := g.resolveIPSecCertPaths(r.Context(), existing)

	// Send restart command to agent with full config for rebuilding
	restartData := map[string]interface{}{
		"interface_name": existing.InterfaceName,
		"interface_id":   id,
		"interface_type": existing.InterfaceType,
		"create_config":  true,
		"auth_method":    existing.AuthMethod,
	}
	if existing.LocalID != nil {
		restartData["local_id"] = *existing.LocalID
	}
	if existing.RemoteID != nil {
		restartData["remote_id"] = *existing.RemoteID
	}
	if len(localCerts) > 0 {
		restartData["local_certs"] = localCerts
	}
	if len(caCerts) > 0 {
		restartData["ca_certs"] = caCerts
		restartData["remote_ca_certs"] = caCerts
	}
	if existing.VirtualIPPool != nil {
		restartData["pool_name"] = existing.InterfaceName + "-pool"
		restartData["pool_addrs"] = *existing.VirtualIPPool
		// Prefer DB-configured IPv6 pool (see start path in this file for the
		// detailed why; symmetrically applied here so restarts don't undo it).
		if existing.VirtualIPPoolIPv6 != nil && *existing.VirtualIPPoolIPv6 != "" {
			restartData["pool_addrs_ipv6"] = *existing.VirtualIPPoolIPv6
		} else if ipv6Pool := generateIPv6PoolFromIPv4(*existing.VirtualIPPool); ipv6Pool != "" {
			restartData["pool_addrs_ipv6"] = ipv6Pool
		}
	}
	if poolDNS := g.resolveIPSecPoolDNS(r.Context(), existing.PushDNS, existing.AgentID); len(poolDNS) > 0 {
		restartData["pool_dns"] = poolDNS
	}
	if dnsDomains := g.resolveIPSecPoolDNSDomains(r.Context()); len(dnsDomains) > 0 {
		restartData["pool_dns_domains"] = dnsDomains
	}
	if len(existing.IKEProposals) > 0 {
		restartData["ike_proposals"] = existing.IKEProposals
	}
	if len(existing.ESPProposals) > 0 {
		restartData["esp_proposals"] = existing.ESPProposals
	}
	if len(existing.LocalAddrs) > 0 {
		restartData["local_addrs"] = existing.LocalAddrs
	}
	if len(existing.RemoteAddrs) > 0 {
		restartData["remote_addrs"] = existing.RemoteAddrs
	}
	if len(existing.LocalTS) > 0 {
		restartData["local_ts"] = existing.LocalTS
	}
	// Default local_ts = full-tunnel (0.0.0.0/0, ::/0). push_routes is
	// reserved for client-side route injection, NOT local_ts narrowing.
	// See HandleStartIPSecInterface for the full reasoning.
	if _, hasLocalTS := restartData["local_ts"]; !hasLocalTS {
		localTS := []string{"0.0.0.0/0"}
		if existing.VirtualIPPoolIPv6 != nil && strings.TrimSpace(*existing.VirtualIPPoolIPv6) != "" {
			localTS = append(localTS, "::/0")
		}
		restartData["local_ts"] = localTS
	}
	if len(existing.RemoteTS) > 0 {
		restartData["remote_ts"] = existing.RemoteTS
	}
	if existing.IKELifetime != nil {
		restartData["ike_lifetime"] = *existing.IKELifetime
	}
	if existing.ESPLifetime != nil {
		restartData["esp_lifetime"] = *existing.ESPLifetime
	}
	if existing.DPDDelay != nil {
		restartData["dpd_delay"] = *existing.DPDDelay
	}
	if existing.DPDTimeout != nil {
		restartData["dpd_timeout"] = *existing.DPDTimeout
	}
	if existing.PSKEncrypted != nil {
		restartData["psk"] = g.decryptKeyMaterial(existing.AgentID, *existing.PSKEncrypted)
	}
	if existing.StartAction != nil {
		restartData["start_action"] = *existing.StartAction
	}
	if existing.Mode != nil {
		restartData["mode"] = *existing.Mode
	}
	// MOBIKE (RFC 4555) - allows SA to survive IP address changes (WiFi/cellular handoff)
	if existing.MobIKE != nil && *existing.MobIKE {
		restartData["mobike"] = true
	}
	// Force UDP encapsulation (NAT-T keepalive ~20s) even without NAT detection
	if existing.Encap != nil && *existing.Encap {
		restartData["encap"] = true
	}

	// EAP-MSCHAPv2 support for Windows IKEv2 clients
	if existing.EAPEnabled {
		restartData["eap_enabled"] = true
		eapUsers := g.getIPSecEAPUsers(r.Context(), id)
		if len(eapUsers) > 0 {
			var users []map[string]string
			for _, u := range eapUsers {
				users = append(users, map[string]string{
					"username": u.Username,
					"password": u.PasswordEncrypted,
				})
			}
			restartData["eap_users"] = users
		}
	}

	// Per-identity TS overrides for bypass network support
	connectionOverrides := g.buildIPSecConnectionTSOverrides(r.Context(), id)
	if len(connectionOverrides) > 0 {
		restartData["connection_overrides"] = connectionOverrides
		logger.Info("IPSec restart for %s: including %d connection TS overrides for bypass networks", existing.InterfaceName, len(connectionOverrides))
	}

	msg := GatewayMessage{
		Type:      "ipsec_restart_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      restartData,
	}

	logger.Info("Sending ipsec_restart_interface command for interface %s (certs: %v, ca: %v)", existing.InterfaceName, localCerts, caCerts)
	resp, err := g.sendCommandWithTimeout(agent, msg, 90*time.Second)
	if err != nil {
		logger.Error("Failed to restart IPSec interface on agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to restart interface on agent", err)
		return
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			respondWithError(w, http.StatusInternalServerError, "Interface restart failed: "+errMsg, nil)
			return
		}
	}

	// Update status in database
	if err := g.updateIPSecInterfaceStatus(r.Context(), id, "running"); err != nil {
		logger.Warning("Failed to update interface status: %v", err)
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "restart", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface restarted successfully",
	})
}

// HandleGetIPSecInterfaceStatus returns the real-time status of an IPSec interface.
// GET /api/v1/ipsec/interfaces/{id}/status
func (g *Gateway) HandleGetIPSecInterfaceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Verify agent is connected
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		// Return cached status from DB
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"interface_id":   id,
			"interface_name": existing.InterfaceName,
			"status":         existing.Status,
			"agent_online":   false,
			"cached":         true,
		})
		return
	}

	// Send status command to agent
	msg := GatewayMessage{
		Type:      "ipsec_get_status",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": existing.InterfaceName,
			"interface_id":   id,
		},
	}

	resp, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		logger.Error("Failed to get IPSec interface status from agent: %v", err)
		// Return cached status from DB
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"interface_id":   id,
			"interface_name": existing.InterfaceName,
			"status":         existing.Status,
			"agent_online":   true,
			"cached":         true,
			"error":          err.Error(),
		})
		return
	}

	// Extract status from agent response
	var statusData map[string]interface{}
	if resp != nil && resp.Data != nil {
		if result, ok := resp.Data["result"].(map[string]interface{}); ok {
			statusData = result
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interface_id":   id,
		"interface_name": existing.InterfaceName,
		"status":         existing.Status,
		"agent_online":   true,
		"cached":         false,
		"live_status":    statusData,
	})
}

// HandleSetIPSecAutostart sets the autostart flag for an IPSec interface.
// PUT /api/v1/ipsec/interfaces/{id}/autostart
func (g *Gateway) HandleSetIPSecAutostart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get existing interface
	existing, err := g.getIPSecInterfaceByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Update autostart in database
	if err := g.updateIPSecInterfaceAutostart(r.Context(), id, req.Enabled); err != nil {
		logger.Error("Failed to update IPSec interface autostart: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update autostart", nil)
		return
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "autostart", r, true,
		fmt.Sprintf("enabled=%v", req.Enabled))

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"autostart": req.Enabled,
	})
}

// ============================================================================
// Database Operations
// ============================================================================

func (g *Gateway) getIPSecInterfaces(ctx context.Context, filter *IPSecInterfaceFilter) ([]IPSecInterface, int, error) {
	db := g.dbManager.GetDB()

	// Build query
	query := `
		SELECT i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode,
		       i.listen_port, i.local_id, i.remote_id, i.local_addrs, i.remote_addrs,
		       i.virtual_ip_pool, i.virtual_ip_pool_ipv6, i.push_dns, i.push_routes,
		       i.ike_version, i.ike_proposals, i.ike_lifetime, i.rekey_time, i.dpd_delay, i.dpd_timeout,
		       i.fragmentation, i.mobike, i.encap, i.send_cert_request, i.send_cert,
		       i.esp_proposals, i.esp_lifetime, i.local_ts, i.remote_ts, i.start_action, i.close_action,
		       i.dpd_action, i.mode, i.replay_window, i.compress,
		       i.auth_method, i.local_auth_method, i.remote_auth_method, i.local_cert_id, i.remote_cert_id,
		       i.ca_id, i.psk_encrypted, i.local_key_encrypted, i.eap_identity, i.eap_method,
		       COALESCE(i.eap_enabled, false) as eap_enabled,
		       i.status, i.autostart, COALESCE(i.pq_safe, false) AS pq_safe,
		       i.ppk_id, i.ppk_secret_encrypted, i.created_at, i.updated_at,
		       i.overlay_provider_interface_id, i.overlay_provider_vpn_type, i.overlay_routing_policy,
		       COALESCE(ca.name, '') as ca_name,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id), 0) as connection_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id AND c.is_connected = true), 0) as connected_count
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_certificate_authorities ca ON i.ca_id = ca.id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if filter.AgentID != nil {
		query += fmt.Sprintf(" AND i.agent_id = $%d", argIdx)
		args = append(args, *filter.AgentID)
		argIdx++
	}
	if filter.Status != nil {
		query += fmt.Sprintf(" AND i.status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.InterfaceType != nil {
		query += fmt.Sprintf(" AND i.interface_type = $%d", argIdx)
		args = append(args, *filter.InterfaceType)
		argIdx++
	}
	if filter.InterfaceRole != nil {
		query += fmt.Sprintf(" AND i.interface_role = $%d", argIdx)
		args = append(args, *filter.InterfaceRole)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM ipsec_interfaces i WHERE 1=1"
	countArgs := []interface{}{}
	countIdx := 1
	if filter.AgentID != nil {
		countQuery += fmt.Sprintf(" AND i.agent_id = $%d", countIdx)
		countArgs = append(countArgs, *filter.AgentID)
		countIdx++
	}
	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND i.status = $%d", countIdx)
		countArgs = append(countArgs, *filter.Status)
		countIdx++
	}
	if filter.InterfaceType != nil {
		countQuery += fmt.Sprintf(" AND i.interface_type = $%d", countIdx)
		countArgs = append(countArgs, *filter.InterfaceType)
		countIdx++
	}
	if filter.InterfaceRole != nil {
		countQuery += fmt.Sprintf(" AND i.interface_role = $%d", countIdx)
		countArgs = append(countArgs, *filter.InterfaceRole)
		countIdx++
	}

	var total int
	if err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY i.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	interfaces := []IPSecInterface{}
	for rows.Next() {
		var iface IPSecInterface
		err := rows.Scan(
			&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
			&iface.ListenPort, &iface.LocalID, &iface.RemoteID, pq.Array(&iface.LocalAddrs), pq.Array(&iface.RemoteAddrs),
			&iface.VirtualIPPool, &iface.VirtualIPPoolIPv6, pq.Array(&iface.PushDNS), pq.Array(&iface.PushRoutes),
			&iface.IKEVersion, pq.Array(&iface.IKEProposals), &iface.IKELifetime, &iface.RekeyTime, &iface.DPDDelay, &iface.DPDTimeout,
			&iface.Fragmentation, &iface.MobIKE, &iface.Encap, &iface.SendCertRequest, &iface.SendCert,
			pq.Array(&iface.ESPProposals), &iface.ESPLifetime, pq.Array(&iface.LocalTS), pq.Array(&iface.RemoteTS), &iface.StartAction, &iface.CloseAction,
			&iface.DPDAction, &iface.Mode, &iface.ReplayWindow, &iface.Compress,
			&iface.AuthMethod, &iface.LocalAuthMethod, &iface.RemoteAuthMethod, &iface.LocalCertID, &iface.RemoteCertID,
			&iface.CAID, &iface.PSKEncrypted, &iface.LocalKeyEncrypted, &iface.EAPIdentity, &iface.EAPMethod,
			&iface.EAPEnabled,
			&iface.Status, &iface.Autostart, &iface.PQSafe,
			&iface.PPKID, &iface.PPKSecretEncrypted, &iface.CreatedAt, &iface.UpdatedAt,
			&iface.OverlayProviderInterfaceID, &iface.OverlayProviderVPNType, &iface.OverlayRoutingPolicy,
			&iface.CAName, &iface.ConnectionCount, &iface.ConnectedCount,
		)
		if err != nil {
			logger.Error("Failed to scan IPSec interface: %v", err)
			continue
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces, total, nil
}

func (g *Gateway) getIPSecInterfaceByID(ctx context.Context, id int) (*IPSecInterface, error) {
	filter := &IPSecInterfaceFilter{Limit: 1}
	db := g.dbManager.GetDB()

	query := `
		SELECT i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode,
		       i.listen_port, i.local_id, i.remote_id, i.local_addrs, i.remote_addrs,
		       i.virtual_ip_pool, i.virtual_ip_pool_ipv6, i.push_dns, i.push_routes,
		       i.ike_version, i.ike_proposals, i.ike_lifetime, i.rekey_time, i.dpd_delay, i.dpd_timeout,
		       i.fragmentation, i.mobike, i.encap, i.send_cert_request, i.send_cert,
		       i.esp_proposals, i.esp_lifetime, i.local_ts, i.remote_ts, i.start_action, i.close_action,
		       i.dpd_action, i.mode, i.replay_window, i.compress,
		       i.auth_method, i.local_auth_method, i.remote_auth_method, i.local_cert_id, i.remote_cert_id,
		       i.ca_id, i.psk_encrypted, i.local_key_encrypted, i.eap_identity, i.eap_method,
		       COALESCE(i.eap_enabled, false) as eap_enabled,
		       i.status, i.autostart, COALESCE(i.pq_safe, false) AS pq_safe,
		       i.ppk_id, i.ppk_secret_encrypted, i.created_at, i.updated_at,
		       i.overlay_provider_interface_id, i.overlay_provider_vpn_type, i.overlay_routing_policy,
		       COALESCE(ca.name, '') as ca_name,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id), 0) as connection_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id AND c.is_connected = true), 0) as connected_count
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_certificate_authorities ca ON i.ca_id = ca.id
		WHERE i.id = $1
	`

	var iface IPSecInterface
	err := db.QueryRowContext(ctx, query, id).Scan(
		&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
		&iface.ListenPort, &iface.LocalID, &iface.RemoteID, pq.Array(&iface.LocalAddrs), pq.Array(&iface.RemoteAddrs),
		&iface.VirtualIPPool, &iface.VirtualIPPoolIPv6, pq.Array(&iface.PushDNS), pq.Array(&iface.PushRoutes),
		&iface.IKEVersion, pq.Array(&iface.IKEProposals), &iface.IKELifetime, &iface.RekeyTime, &iface.DPDDelay, &iface.DPDTimeout,
		&iface.Fragmentation, &iface.MobIKE, &iface.Encap, &iface.SendCertRequest, &iface.SendCert,
		pq.Array(&iface.ESPProposals), &iface.ESPLifetime, pq.Array(&iface.LocalTS), pq.Array(&iface.RemoteTS), &iface.StartAction, &iface.CloseAction,
		&iface.DPDAction, &iface.Mode, &iface.ReplayWindow, &iface.Compress,
		&iface.AuthMethod, &iface.LocalAuthMethod, &iface.RemoteAuthMethod, &iface.LocalCertID, &iface.RemoteCertID,
		&iface.CAID, &iface.PSKEncrypted, &iface.LocalKeyEncrypted, &iface.EAPIdentity, &iface.EAPMethod,
		&iface.EAPEnabled,
		&iface.Status, &iface.Autostart, &iface.PQSafe,
		&iface.PPKID, &iface.PPKSecretEncrypted, &iface.CreatedAt, &iface.UpdatedAt,
		&iface.OverlayProviderInterfaceID, &iface.OverlayProviderVPNType, &iface.OverlayRoutingPolicy,
		&iface.CAName, &iface.ConnectionCount, &iface.ConnectedCount,
	)
	if err != nil {
		return nil, err
	}

	_ = filter // Used for consistent pattern with list query
	return &iface, nil
}

func (g *Gateway) getIPSecInterfaceByName(ctx context.Context, agentID, name string) (*IPSecInterface, error) {
	db := g.dbManager.GetDB()
	query := `SELECT id FROM ipsec_interfaces WHERE agent_id = $1 AND interface_name = $2`
	var id int
	err := db.QueryRowContext(ctx, query, agentID, name).Scan(&id)
	if err != nil {
		return nil, err
	}
	return g.getIPSecInterfaceByID(ctx, id)
}

func (g *Gateway) createIPSecInterface(ctx context.Context, req *CreateIPSecInterfaceRequest) (*IPSecInterface, error) {
	db := g.dbManager.GetDB()

	// Post-quantum safe (RFC 8784) PPK material is generated up front when
	// the interface is flagged pq_safe. The identifier is public; the
	// secret is encrypted with the gateway master key and persisted on
	// the interface row so every connection that lands on this interface
	// shares the same PPK material at IKE_AUTH time.
	var ppkID, ppkSecretEncrypted *string
	if req.PQSafe {
		id, secretHex, err := generateIPSecPPK()
		if err != nil {
			return nil, fmt.Errorf("generate PPK: %w", err)
		}
		encrypted, err := g.encryptForAgent(req.AgentID, secretHex)
		if err != nil {
			return nil, fmt.Errorf("encrypt PPK: %w", err)
		}
		ppkID = &id
		ppkSecretEncrypted = &encrypted
	}

	query := `
		INSERT INTO ipsec_interfaces (
			agent_id, interface_name, interface_type, interface_role, interface_mode,
			listen_port, local_id, remote_id, local_addrs, remote_addrs,
			virtual_ip_pool, push_dns, push_routes,
			ike_version, ike_proposals, ike_lifetime, dpd_delay, dpd_timeout,
			esp_proposals, esp_lifetime, local_ts, remote_ts,
			auth_method, ca_id, local_cert_id, psk_encrypted, eap_identity, eap_method,
			status, autostart, address, mobike, encap, pq_safe, ppk_id, ppk_secret_encrypted
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, $20, $21, $22,
			$23, $24, $25, $26, $27, $28,
			$29, $30, $31, $32, $33, $34, $35, $36
		) RETURNING id, created_at, updated_at
	`

	// Encrypt PSK if provided (reads go through decryptKeyMaterial, tolerant).
	var pskEncrypted *string
	if req.PSK != nil && *req.PSK != "" {
		enc := *req.PSK
		if e, encErr := g.agentKeyManager.EncryptKey(*req.PSK); encErr == nil {
			enc = e
		} else {
			logger.Error("Failed to encrypt IPSec PSK: %v", encErr)
		}
		pskEncrypted = &enc
	}

	// Set interface_mode based on IKE version if not provided
	interfaceMode := req.InterfaceMode
	if interfaceMode == "" {
		if req.IKEVersion == 1 {
			interfaceMode = "ikev1"
		} else {
			interfaceMode = "ikev2" // Default to IKEv2
		}
	}

	// Set interface_role if not provided (derive from type)
	interfaceRole := req.InterfaceRole
	if interfaceRole == "" {
		switch req.InterfaceType {
		case "roadwarrior":
			interfaceRole = "server"
		case "overlay_providers":
			interfaceRole = "overlay_providers"
		case "overlay_clients":
			interfaceRole = "overlay_clients"
		default:
			interfaceRole = "client"
		}
	}

	var id int
	var createdAt, updatedAt time.Time
	err := db.QueryRowContext(ctx, query,
		req.AgentID, req.InterfaceName, req.InterfaceType, interfaceRole, interfaceMode,
		req.ListenPort, req.LocalID, req.RemoteID, pq.Array(req.LocalAddrs), pq.Array(req.RemoteAddrs),
		req.VirtualIPPool, pq.Array(req.PushDNS), pq.Array(req.PushRoutes),
		req.IKEVersion, pq.Array(req.IKEProposals), req.IKELifetime, req.DPDDelay, req.DPDTimeout,
		pq.Array(req.ESPProposals), req.ESPLifetime, pq.Array(req.LocalTS), pq.Array(req.RemoteTS),
		req.AuthMethod, req.CAID, req.LocalCertID, pskEncrypted, req.EAPIdentity, req.EAPMethod,
		"inactive", req.Autostart, req.Address, req.MobIKE, req.Encap, req.PQSafe,
		ppkID, ppkSecretEncrypted,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	// Ensure VPN network entry exists for this IPSec interface
	vpnSubnet := ""
	if req.VirtualIPPool != nil && *req.VirtualIPPool != "" {
		vpnSubnet = *req.VirtualIPPool
	} else if req.Address != nil && *req.Address != "" {
		vpnSubnet = cidrToSubnet(*req.Address)
	}
	if vpnSubnet != "" {
		go g.ensureVPNNetwork(ctx, "IPSec", req.InterfaceName, vpnSubnet, req.AgentID)
	}

	return g.getIPSecInterfaceByID(ctx, id)
}

func (g *Gateway) updateIPSecInterface(ctx context.Context, id int, req *UpdateIPSecInterfaceRequest) (*IPSecInterface, error) {
	db := g.dbManager.GetDB()

	query := `
		UPDATE ipsec_interfaces SET
			listen_port = COALESCE($2, listen_port),
			local_id = COALESCE($3, local_id),
			remote_id = COALESCE($4, remote_id),
			local_addrs = COALESCE($5, local_addrs),
			remote_addrs = COALESCE($6, remote_addrs),
			virtual_ip_pool = COALESCE($7, virtual_ip_pool),
			virtual_ip_pool_ipv6 = COALESCE($25, virtual_ip_pool_ipv6),
			push_dns = COALESCE($8, push_dns),
			push_routes = COALESCE($9, push_routes),
			ike_proposals = COALESCE($10, ike_proposals),
			ike_lifetime = COALESCE($11, ike_lifetime),
			dpd_delay = COALESCE($12, dpd_delay),
			dpd_timeout = COALESCE($13, dpd_timeout),
			esp_proposals = COALESCE($14, esp_proposals),
			esp_lifetime = COALESCE($15, esp_lifetime),
			local_ts = COALESCE($16, local_ts),
			remote_ts = COALESCE($17, remote_ts),
			autostart = COALESCE($18, autostart),
			ca_id = COALESCE($19, ca_id),
			local_cert_id = COALESCE($20, local_cert_id),
			auth_method = COALESCE($21, auth_method),
			eap_enabled = COALESCE($22, eap_enabled),
			mobike = COALESCE($23, mobike),
			encap = COALESCE($24, encap),
			updated_at = NOW()
		WHERE id = $1
	`

	_, err := db.ExecContext(ctx, query, id,
		req.ListenPort, req.LocalID, req.RemoteID,
		pq.Array(req.LocalAddrs), pq.Array(req.RemoteAddrs),
		req.VirtualIPPool, pq.Array(req.PushDNS), pq.Array(req.PushRoutes),
		pq.Array(req.IKEProposals), req.IKELifetime, req.DPDDelay, req.DPDTimeout,
		pq.Array(req.ESPProposals), req.ESPLifetime, pq.Array(req.LocalTS), pq.Array(req.RemoteTS),
		req.Autostart,
		req.CAID, req.LocalCertID, req.AuthMethod,
		req.EAPEnabled,
		req.MobIKE, req.Encap,
		req.VirtualIPPoolIPv6,
	)
	if err != nil {
		return nil, err
	}

	// Ensure VPN network entry exists when VIP pool or address is set/updated
	vpnSubnet := ""
	if req.VirtualIPPool != nil && *req.VirtualIPPool != "" {
		vpnSubnet = *req.VirtualIPPool
	} else if req.Address != nil && *req.Address != "" {
		vpnSubnet = cidrToSubnet(*req.Address)
	}
	if vpnSubnet != "" {
		iface, _ := g.getIPSecInterfaceByID(ctx, id)
		if iface != nil {
			go g.ensureVPNNetwork(ctx, "IPSec", iface.InterfaceName, vpnSubnet, iface.AgentID)
		}
	}

	return g.getIPSecInterfaceByID(ctx, id)
}

// cidrToSubnet converts a host CIDR like "10.100.130.254/24" to the network CIDR "10.100.130.0/24"
func cidrToSubnet(addr string) string {
	ip, ipNet, err := net.ParseCIDR(addr)
	if err != nil {
		return ""
	}
	_ = ip
	return ipNet.String()
}

// ensureVPNNetwork creates or updates a networks table entry for a VPN interface's subnet.
// This ensures VPN subnets appear in /connectivity/networks and in the network group management modal.
// vpnType should be "IPSec", "OpenVPN", or "WireGuard" for log messages and descriptions.
func (g *Gateway) ensureVPNNetwork(ctx context.Context, vpnType, interfaceName, subnetCIDR, agentID string) {
	if subnetCIDR == "" {
		return
	}

	db := g.dbManager.GetDB()
	networkName := interfaceName + " VPN Net"
	description := fmt.Sprintf("Auto-discovered from %s interface %s", vpnType, interfaceName)

	// Check if network already exists for this CIDR
	var existingID string
	err := db.QueryRowContext(ctx,
		"SELECT id FROM networks WHERE network_cidr = $1 LIMIT 1", subnetCIDR,
	).Scan(&existingID)

	if err == nil {
		// Network exists - update it
		_, err = db.ExecContext(ctx, `
			UPDATE networks SET network_name = $1, description = $2, is_active = true, updated_at = NOW()
			WHERE id = $3
		`, networkName, description, existingID)
		if err != nil {
			logger.Info("[%s] Failed to update VPN network for %s: %v", vpnType, interfaceName, err)
		} else {
			logger.Info("[%s] Updated VPN network entry for %s: %s", vpnType, interfaceName, subnetCIDR)
		}
	} else {
		// Network doesn't exist - create it
		_, err = db.ExecContext(ctx, `
			INSERT INTO networks (network_name, network_cidr, network_type, description, is_active, discovered_by_agent)
			VALUES ($1, $2, 'vpn_subnet', $3, true, $4)
		`, networkName, subnetCIDR, description, agentID)
		if err != nil {
			logger.Info("[%s] Failed to create VPN network for %s: %v", vpnType, interfaceName, err)
		} else {
			logger.Info("[%s] Created VPN network entry for %s: %s", vpnType, interfaceName, subnetCIDR)
		}
	}
}

func (g *Gateway) deleteIPSecInterface(ctx context.Context, id int) error {
	db := g.dbManager.GetDB()

	// Delete connections first
	_, err := db.ExecContext(ctx, "DELETE FROM ipsec_connections WHERE interface_id = $1", id)
	if err != nil {
		logger.Warning("Failed to delete connections for interface %d: %v", id, err)
	}

	// Delete interface
	_, err = db.ExecContext(ctx, "DELETE FROM ipsec_interfaces WHERE id = $1", id)
	return err
}

func (g *Gateway) updateIPSecInterfaceStatus(ctx context.Context, id int, status string) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, "UPDATE ipsec_interfaces SET status = $2, updated_at = NOW() WHERE id = $1", id, status)
	return err
}

func (g *Gateway) updateIPSecInterfaceAutostart(ctx context.Context, id int, enabled bool) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, "UPDATE ipsec_interfaces SET autostart = $2, updated_at = NOW() WHERE id = $1", id, enabled)
	return err
}

// ============================================================================
// Helper Functions
// ============================================================================

func convertIPSecInterfaceToResponse(iface IPSecInterface) IPSecInterfaceResponse {
	return IPSecInterfaceResponse{
		ID:                         iface.ID,
		AgentID:                    iface.AgentID,
		InterfaceName:              iface.InterfaceName,
		InterfaceType:              iface.InterfaceType,
		InterfaceRole:              iface.InterfaceRole,
		InterfaceMode:              iface.InterfaceMode,
		ListenPort:                 iface.ListenPort,
		LocalID:                    iface.LocalID,
		RemoteID:                   iface.RemoteID,
		LocalAddrs:                 iface.LocalAddrs,
		RemoteAddrs:                iface.RemoteAddrs,
		Address:                    iface.Address,
		VirtualIPPool:              iface.VirtualIPPool,
		VirtualIPPoolIPv6:          iface.VirtualIPPoolIPv6,
		LocalTS:                    iface.LocalTS,
		RemoteTS:                   iface.RemoteTS,
		PushDNS:                    iface.PushDNS,
		PushRoutes:                 iface.PushRoutes,
		IKEVersion:                 iface.IKEVersion,
		IKEProposals:               iface.IKEProposals,
		IKELifetime:                iface.IKELifetime,
		DPDDelay:                   iface.DPDDelay,
		DPDTimeout:                 iface.DPDTimeout,
		ESPProposals:               iface.ESPProposals,
		ESPLifetime:                iface.ESPLifetime,
		MobIKE:                     iface.MobIKE,
		Encap:                      iface.Encap,
		AuthMethod:                 iface.AuthMethod,
		CAID:                       iface.CAID,
		LocalCertID:                iface.LocalCertID,
		CAName:                     iface.CAName,
		EAPEnabled:                 iface.EAPEnabled,
		Status:                     iface.Status,
		Autostart:                  iface.Autostart,
		ConnectionCount:            iface.ConnectionCount,
		ConnectedCount:             iface.ConnectedCount,
		OverlayProviderInterfaceID: iface.OverlayProviderInterfaceID,
		OverlayProviderVPNType:     iface.OverlayProviderVPNType,
		OverlayRoutingPolicy:       iface.OverlayRoutingPolicy,
		CreatedAt:                  iface.CreatedAt,
		UpdatedAt:                  iface.UpdatedAt,
	}
}

// resolveIPSecCertPaths looks up certificate and CA names from the DB
// and returns the file paths (e.g., ["my-cert.pem"]) for swanctl config.
func (g *Gateway) resolveIPSecCertPaths(ctx context.Context, iface *IPSecInterface) (localCerts, caCerts []string) {
	db := g.dbManager.GetDB()

	// Resolve local certificate path from local_cert_id
	if iface.LocalCertID != nil {
		var certName string
		err := db.QueryRowContext(ctx,
			"SELECT common_name FROM ipsec_certificates WHERE id = $1",
			*iface.LocalCertID,
		).Scan(&certName)
		if err == nil && certName != "" {
			localCerts = append(localCerts, sanitizeCertNameForPath(certName)+".pem")
		} else if err != nil {
			logger.Warning("Could not resolve cert name for local_cert_id=%d: %v", *iface.LocalCertID, err)
		}
	}

	// Resolve CA certificate path from ca_id
	if iface.CAID != nil {
		var caName string
		err := db.QueryRowContext(ctx,
			"SELECT name FROM ipsec_certificate_authorities WHERE id = $1",
			*iface.CAID,
		).Scan(&caName)
		if err == nil && caName != "" {
			caCerts = append(caCerts, sanitizeCertNameForPath(caName)+".pem")
		} else if err != nil {
			logger.Warning("Could not resolve CA name for ca_id=%d: %v", *iface.CAID, err)
		}
	}

	return localCerts, caCerts
}

// sanitizeCertNameForPath produces a safe filename component.
func sanitizeCertNameForPath(name string) string {
	safe := make([]byte, 0, len(name))
	for _, c := range []byte(name) {
		switch {
		case c >= 'a' && c <= 'z',
			c >= 'A' && c <= 'Z',
			c >= '0' && c <= '9',
			c == '-', c == '_', c == '.':
			safe = append(safe, c)
		case c == ' ':
			safe = append(safe, '_')
		default:
			safe = append(safe, '_')
		}
	}
	if len(safe) == 0 {
		return "cert"
	}
	return string(safe)
}

// autoProvisonIPSecPKI creates a CA, issues a server certificate, deploys both
// to the agent, and links them to the interface. Errors are logged but non-fatal:
// the interface is always created regardless of PKI provisioning outcome.
func (g *Gateway) autoProvisonIPSecPKI(ctx context.Context, agentID, interfaceName string, req *CreateIPSecInterfaceRequest, interfaceID int) {
	org := "Privycs"

	// 1. Generate CA certificate and key
	caReq := &CreateIPSecCARequest{
		AgentID:      agentID,
		Name:         interfaceName + "-CA",
		CommonName:   interfaceName + " IPSec CA",
		Organization: &org,
		KeyType:      "rsa",
		KeySize:      4096,
		ValidityDays: 3650,
	}
	certPEM, keyPEM, err := generateIPSecCACertKeyPair(caReq)
	if err != nil {
		logger.Warning("Auto-PKI: failed to generate CA for interface %s: %v", interfaceName, err)
		return
	}
	caReq.CACertificate = certPEM
	caReq.CAKey = keyPEM

	// 2. Store CA in database
	ca, err := g.createIPSecCA(ctx, caReq)
	if err != nil {
		logger.Warning("Auto-PKI: failed to create CA in DB for interface %s: %v", interfaceName, err)
		return
	}
	logger.Info("Auto-PKI: created CA %q (id=%d) for interface %s", ca.Name, ca.ID, interfaceName)

	// 3. Deploy CA certificate to agent (fire-and-forget)
	if deployErr := g.deployIPSecCAToAgent(agentID, ca.ID, ca.Name, certPEM); deployErr != nil {
		logger.Warning("Auto-PKI: failed to deploy CA to agent (can retry later): %v", deployErr)
	}

	// 4. Get serial number and generate server certificate
	serial, err := g.getAndIncrementCASerial(ctx, ca.ID)
	if err != nil {
		logger.Warning("Auto-PKI: failed to get serial for CA %d: %v", ca.ID, err)
		// Still link the CA even without a server cert
		g.linkCertToInterface(ctx, interfaceID, ca.ID, 0)
		return
	}

	certReq := &CreateIPSecCertificateRequest{
		CAID:                  ca.ID,
		CommonName:            interfaceName + "-server",
		CertificateType:       "server",
		ValidityDays:          365,
		SubjectAltNames:       buildSANsFromInterface(req),
		CRLDistributionPoints: ca.CRLDistributionPoints,
	}

	serverCertPEM, serverKeyPEM, err := generateIPSecCertKeyPair(certPEM, keyPEM, certReq, serial)
	if err != nil {
		logger.Warning("Auto-PKI: failed to generate server cert for interface %s: %v", interfaceName, err)
		g.linkCertToInterface(ctx, interfaceID, ca.ID, 0)
		return
	}

	// 5. Store server certificate in database
	cert, err := g.createIPSecCertificate(ctx, certReq, serverCertPEM, serverKeyPEM)
	if err != nil {
		logger.Warning("Auto-PKI: failed to create server cert in DB for interface %s: %v", interfaceName, err)
		g.linkCertToInterface(ctx, interfaceID, ca.ID, 0)
		return
	}
	logger.Info("Auto-PKI: issued server cert %q (id=%d) for interface %s", cert.CommonName, cert.ID, interfaceName)

	// 6. Deploy server cert and key to agent (fire-and-forget)
	if deployErr := g.deployIPSecCertToAgent(agentID, cert.ID, certReq.CommonName, serverCertPEM, serverKeyPEM); deployErr != nil {
		logger.Warning("Auto-PKI: failed to deploy server cert to agent (can retry later): %v", deployErr)
	}

	// 7. Link CA and cert to the interface
	g.linkCertToInterface(ctx, interfaceID, ca.ID, cert.ID)
}

// buildSANsFromInterface extracts Subject Alternative Names from the interface request.
// If LocalID is set, it is added as a SAN (IP or DNS name).
func buildSANsFromInterface(req *CreateIPSecInterfaceRequest) []string {
	var sans []string
	if req.LocalID != nil && *req.LocalID != "" {
		sans = append(sans, *req.LocalID)
	}
	return sans
}

// linkCertToInterface updates the interface's ca_id and optionally local_cert_id.
func (g *Gateway) linkCertToInterface(ctx context.Context, interfaceID, caID, certID int) {
	db := g.dbManager.GetDB()
	if certID > 0 {
		_, err := db.ExecContext(ctx,
			"UPDATE ipsec_interfaces SET ca_id = $1, local_cert_id = $2, updated_at = NOW() WHERE id = $3",
			caID, certID, interfaceID,
		)
		if err != nil {
			logger.Warning("Auto-PKI: failed to link ca_id=%d cert_id=%d to interface %d: %v", caID, certID, interfaceID, err)
		}
	} else {
		_, err := db.ExecContext(ctx,
			"UPDATE ipsec_interfaces SET ca_id = $1, updated_at = NOW() WHERE id = $2",
			caID, interfaceID,
		)
		if err != nil {
			logger.Warning("Auto-PKI: failed to link ca_id=%d to interface %d: %v", caID, interfaceID, err)
		}
	}
}

func (g *Gateway) logIPSecControlEvent(agentID, interfaceName, action string, r *http.Request, success bool, details string) {
	db := g.dbManager.GetDB()
	query := `
		INSERT INTO ipsec_control_events (agent_id, interface_name, action, success, details, user_agent, client_ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := db.ExecContext(r.Context(), query,
		agentID, interfaceName, action, success, details,
		r.UserAgent(), r.RemoteAddr,
	)
	if err != nil {
		logger.Warning("Failed to log IPSec control event: %v", err)
	}
}

// resolveIPSecPoolDNS returns the DNS servers for an IPSec interface pool.
// It ensures the agent's own DNS IP (dns_ipv4_primary from agent_configurations)
// is always included as the first entry, so VPN clients can resolve internal
// domains (e.g. *.privycs.internal) served by CoreDNS/dnsmasq on the agent.
// If the interface has explicit push_dns configured, those are appended after.
// Otherwise falls back to upstream_servers from dns_configurations.
func (g *Gateway) resolveIPSecPoolDNS(ctx context.Context, pushDNS []string, agentID string) []string {
	// Load the agent's own DNS IP (where CoreDNS/dnsmasq runs)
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

	// Agent DNS IP first — ensures internal domain resolution works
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
		if len(result) > 0 {
			return result
		}
		return pushDNS
	}

	// Fallback: load upstream DNS servers from agent's DNS configuration
	dnsRepo := NewDNSRepository(g.dbManager.GetDB())
	dnsConfig, err := dnsRepo.GetDNSConfigByAgentID(ctx, agentID)
	if err != nil {
		logger.Debug("Failed to load DNS config for agent %s (IPSec DNS fallback): %v", agentID, err)
		if len(result) > 0 {
			return result
		}
		return nil
	}
	if dnsConfig != nil && len(dnsConfig.UpstreamServers) > 0 {
		for _, dns := range dnsConfig.UpstreamServers {
			if dns != agentDNSIP {
				result = append(result, dns)
			}
		}
		logger.Info("IPSec DNS for agent %s: %v", agentID, result)
	}

	if len(result) > 0 {
		return result
	}
	return nil
}

// resolveIPSecPoolDNSDomains returns the internal domain suffixes from global DNS settings.
// These are pushed to VPN clients as IKEv2 INTERNAL_DNS_DOMAIN (attribute 25),
// which tells iOS/macOS system resolver (getaddrinfo, used by ping/Safari)
// which domains to resolve via VPN DNS. Without attribute 25, iOS ignores
// VPN-pushed DNS for the system resolver even with IncludeAllNetworks=true.
func (g *Gateway) resolveIPSecPoolDNSDomains(ctx context.Context) []string {
	if g.dbManager == nil {
		return nil
	}
	settings, err := GetGlobalDNSSettings(ctx, g.dbManager.GetDB())
	if err != nil {
		logger.Warning("Failed to load global DNS settings for IPSec pool domains: %v", err)
		return nil
	}
	if len(settings.DomainSuffixes) > 0 {
		return settings.DomainSuffixes
	}
	if settings.DomainSuffix != "" {
		return []string{settings.DomainSuffix}
	}
	return nil
}

// generateIPv6PoolFromIPv4Ptr is a convenience wrapper for *string pointers.
// resolveIPv6Pool returns the explicit IPv6 pool if provided, otherwise auto-generates from IPv4.
func resolveIPv6Pool(explicitIPv6 *string, ipv4Pool *string) string {
	if explicitIPv6 != nil && *explicitIPv6 != "" {
		return *explicitIPv6
	}
	return generateIPv6PoolFromIPv4Ptr(ipv4Pool)
}

func generateIPv6PoolFromIPv4Ptr(ipv4Pool *string) string {
	if ipv4Pool == nil || *ipv4Pool == "" {
		return ""
	}
	return generateIPv6PoolFromIPv4(*ipv4Pool)
}

// generateIPv6PoolFromIPv4 auto-generates a ULA IPv6 pool from an IPv4 pool.
// Maps IPv4 octets into a fd-prefixed ULA address for dual-stack VIP assignment.
// Example: "10.100.126.0/24" -> "fd10:100:126::/112"
// The /112 prefix gives 65534 addresses, matching typical IPv4 /24 pool capacity.
func generateIPv6PoolFromIPv4(ipv4Pool string) string {
	parts := strings.SplitN(ipv4Pool, "/", 2)
	if len(parts) < 1 {
		return ""
	}
	octets := strings.Split(parts[0], ".")
	if len(octets) != 4 {
		return ""
	}
	// Build ULA address: fd<octet1>:<octet2><octet3>:<octet4>::/<prefix>
	// Use hex encoding for each octet to stay in valid IPv6 format
	o1, _ := strconv.Atoi(octets[0])
	o2, _ := strconv.Atoi(octets[1])
	o3, _ := strconv.Atoi(octets[2])
	return fmt.Sprintf("fd%02x:%02x%02x:%02x00::/112", o1, o2, o3, 0)
}

// ============================================================================
// EAP User Management (for Windows IKEv2 EAP-MSCHAPv2 clients)
// ============================================================================

// getIPSecEAPUsers returns all enabled EAP users for a given interface.
// Used internally by Start/Restart handlers to include credentials in agent commands.
func (g *Gateway) getIPSecEAPUsers(ctx context.Context, interfaceID int) []IPSecEAPUser {
	db := g.dbManager.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT id, interface_id, username, password_encrypted, enabled, created_at, updated_at
		FROM ipsec_eap_users
		WHERE interface_id = $1 AND enabled = true
		ORDER BY username
	`, interfaceID)
	if err != nil {
		logger.Warning("Failed to query EAP users for interface %d: %v", interfaceID, err)
		return nil
	}
	defer rows.Close()

	var users []IPSecEAPUser
	for rows.Next() {
		var u IPSecEAPUser
		var pw EncryptedString
		if err := rows.Scan(&u.ID, &u.InterfaceID, &u.Username, &pw, &u.Enabled, &u.CreatedAt, &u.UpdatedAt); err != nil {
			logger.Warning("Failed to scan EAP user row: %v", err)
			continue
		}
		// password_encrypted decrypted transparently (tolerant of legacy plaintext)
		u.PasswordEncrypted = pw.String()
		users = append(users, u)
	}
	return users
}

// HandleListIPSecEAPUsers returns all EAP users for a given interface.
// GET /api/v1/ipsec/interfaces/{id}/eap-users
func (g *Gateway) HandleListIPSecEAPUsers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	// Verify interface exists
	_, err = g.getIPSecInterfaceByID(r.Context(), interfaceID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	db := g.dbManager.GetDB()
	rows, err := db.QueryContext(r.Context(), `
		SELECT id, interface_id, username, enabled, created_at, updated_at
		FROM ipsec_eap_users
		WHERE interface_id = $1
		ORDER BY username
	`, interfaceID)
	if err != nil {
		logger.Error("Failed to list EAP users: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list EAP users", nil)
		return
	}
	defer rows.Close()

	type eapUserResponse struct {
		ID          int       `json:"id"`
		InterfaceID int       `json:"interface_id"`
		Username    string    `json:"username"`
		Enabled     bool      `json:"enabled"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
	}

	var users []eapUserResponse
	for rows.Next() {
		var u eapUserResponse
		if err := rows.Scan(&u.ID, &u.InterfaceID, &u.Username, &u.Enabled, &u.CreatedAt, &u.UpdatedAt); err != nil {
			logger.Warning("Failed to scan EAP user: %v", err)
			continue
		}
		users = append(users, u)
	}

	if users == nil {
		users = []eapUserResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"users": users,
		"total": len(users),
	})
}

// HandleCreateIPSecEAPUser creates a new EAP user for a given interface.
// POST /api/v1/ipsec/interfaces/{id}/eap-users
func (g *Gateway) HandleCreateIPSecEAPUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	var req CreateIPSecEAPUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate
	if req.Username == "" {
		respondWithError(w, http.StatusBadRequest, "Username is required", nil)
		return
	}
	if len(req.Password) < 6 {
		respondWithError(w, http.StatusBadRequest, "Password must be at least 6 characters", nil)
		return
	}

	// Verify interface exists
	existing, err := g.getIPSecInterfaceByID(r.Context(), interfaceID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Store password (EAP-MSCHAPv2 requires plaintext password for NTLM hash computation)
	db := g.dbManager.GetDB()
	var userID int
	err = db.QueryRowContext(r.Context(), `
		INSERT INTO ipsec_eap_users (interface_id, username, password_encrypted, enabled)
		VALUES ($1, $2, $3, true)
		RETURNING id
	`, interfaceID, req.Username, EncryptedString(req.Password)).Scan(&userID)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			respondWithError(w, http.StatusConflict, fmt.Sprintf("User '%s' already exists for this interface", req.Username), nil)
			return
		}
		logger.Error("Failed to create EAP user: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create EAP user", nil)
		return
	}

	logger.Info("Created EAP user '%s' (id=%d) for IPSec interface %s (id=%d)", req.Username, userID, existing.InterfaceName, interfaceID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"id":           userID,
		"interface_id": interfaceID,
		"username":     req.Username,
		"enabled":      true,
		"message":      "EAP user created. Restart the interface to apply changes.",
	})
}

// HandleDeleteIPSecEAPUser deletes an EAP user.
// DELETE /api/v1/ipsec/eap-users/{id}
func (g *Gateway) HandleDeleteIPSecEAPUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Check user exists and get interface info for logging
	var username string
	var interfaceID int
	err = db.QueryRowContext(r.Context(),
		"SELECT username, interface_id FROM ipsec_eap_users WHERE id = $1", userID,
	).Scan(&username, &interfaceID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "EAP user not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve EAP user", nil)
		return
	}

	_, err = db.ExecContext(r.Context(), "DELETE FROM ipsec_eap_users WHERE id = $1", userID)
	if err != nil {
		logger.Error("Failed to delete EAP user %d: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete EAP user", nil)
		return
	}

	logger.Info("Deleted EAP user '%s' (id=%d) from interface %d", username, userID, interfaceID)
	w.WriteHeader(http.StatusNoContent)
}

// ============================================================================
// SERVER-SIDE TRAFFIC SELECTOR NARROWING
// ============================================================================

// buildIPSecConnectionTSOverrides queries all connections on an interface that have
// bypass networks and computes per-identity local_ts overrides (CIDR complement).
// This enables server-side TS narrowing: when a client with bypass networks connects,
// strongSwan responds with narrowed TS instead of 0.0.0.0/0, so the client only
// installs routes for non-bypass traffic. This works across ALL platforms.
//
// For certificate-based clients, TWO bypass blocks are generated per connection:
//   - One with the email-format identity (e.g., "user@privycs.com") for Linux/iOS
//   - One with the Subject DN identity (e.g., "O=Privycs, CN=user") for Windows
//
// Windows IKEv2 with MachineCertificate auth sends the certificate's Subject DN as
// the IKE identity, while Linux strongSwan sends the explicitly configured local.id
// (email format). Both must match a bypass connection block for TS narrowing to work.
func (g *Gateway) buildIPSecConnectionTSOverrides(ctx context.Context, interfaceID int) []map[string]interface{} {
	db := g.dbManager.GetDB()

	// Query all connections for this interface that have bypass networks enabled.
	// For each, compute per-identity local_ts overrides (CIDR complement).
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT c.id, c.remote_id, c.remote_cert_id
		FROM ipsec_connections c
		WHERE c.interface_id = $1 AND c.remote_id IS NOT NULL AND c.remote_id != ''
		  AND EXISTS (SELECT 1 FROM ipsec_bypass_networks bn WHERE bn.connection_id = c.id AND bn.enabled = true)
	`, interfaceID)
	if err != nil {
		logger.Warning("Failed to query connections with bypass networks for interface %d: %v", interfaceID, err)
		return nil
	}
	defer rows.Close()

	type connOverride struct {
		ConnectionID int
		RemoteID     string
		CertID       sql.NullInt64
	}
	var connections []connOverride
	for rows.Next() {
		var co connOverride
		if err := rows.Scan(&co.ConnectionID, &co.RemoteID, &co.CertID); err != nil {
			continue
		}
		connections = append(connections, co)
	}

	if len(connections) == 0 {
		return nil
	}

	// Resolve the pool DNS servers for this interface so we can ensure they're always
	// reachable through the tunnel, even if their subnets are configured as bypass networks.
	var poolDNSServers []string
	var ifacePushDNS []string
	var ifaceAgentID string
	var ifaceV6Pool sql.NullString
	err = db.QueryRowContext(ctx, `SELECT COALESCE(push_dns, '{}'), COALESCE(agent_id, ''), virtual_ip_pool_ipv6 FROM ipsec_interfaces WHERE id = $1`, interfaceID).Scan(pq.Array(&ifacePushDNS), &ifaceAgentID, &ifaceV6Pool)
	if err == nil {
		poolDNSServers = g.resolveIPSecPoolDNS(ctx, ifacePushDNS, ifaceAgentID)
	}
	// Interface has v6 reachability iff a v6 virtual-IP pool is configured.
	// Used below to decide whether to advertise blanket ::/0 as a v6 SA
	// when the connection has no v6 excludes: pointless (and harmful) on
	// interfaces without v6 egress because the client tunnels every v6
	// packet into a v6-less server, black-holing all IPv6 traffic.
	interfaceHasV6 := ifaceV6Pool.Valid && strings.TrimSpace(ifaceV6Pool.String) != ""

	var overrides []map[string]interface{}
	for _, conn := range connections {
		// Load EXCLUDED networks (network_type='excluded') for per-connection
		// swanctl override. These shrink the child SA's local_ts to the
		// CIDR complement so the IKE client doesn't tunnel them — equivalent
		// to the "exclude from VPN" semantic on the client side. Bypass-type
		// networks are server-side only and must not narrow the SA's
		// local_ts; including them here would make the client refuse to
		// tunnel LAN-targeted packets, breaking LAN-via-VPN access
		// (observed 2026-05-06).
		excludedNetworks, _ := g.getIPSecExcludedNetworkStrings(ctx, conn.ConnectionID)
		if len(excludedNetworks) == 0 {
			continue
		}

		// Separate v4 and v6 excludes so each family is complemented from
		// its own full range. Previously the v6 family was always blanket
		// ::/0, sending every IPv6 packet on the client into the tunnel
		// regardless of the user's exclude list — the four v6 entries
		// (Hetzner /64, Branchsite /64, cabinsite /56, Homesite
		// /56) were carried as iOS ExcludedRoutes only, but the server-side
		// SA still advertised ::/0 so non-iOS clients tunneled them.
		var v4Excludes, v6Excludes []string
		for _, n := range excludedNetworks {
			t := strings.TrimSpace(n)
			if t == "" {
				continue
			}
			if strings.Contains(t, ":") {
				v6Excludes = append(v6Excludes, t)
			} else {
				v4Excludes = append(v4Excludes, t)
			}
		}

		// IPv4 complement (existing behaviour)
		var localTS []string
		if len(v4Excludes) > 0 {
			complementIPv4 := computeIPv4ComplementCIDRs(v4Excludes)
			localTS = append(localTS, complementIPv4...)
		} else {
			localTS = append(localTS, "0.0.0.0/0")
		}

		// IPv6 complement (mirror of the v4 path — was missing). When the
		// connection has v6 excludes, narrow ::/0 to the complement;
		// otherwise advertise blanket ::/0 only if the interface itself has
		// v6 egress (a v6 virtual-IP pool). On v4-only interfaces, omit the
		// v6 TS entry entirely — clients fall back to native v6 because no
		// SA matches, instead of black-holing every v6 packet into a tunnel
		// the server cannot route out.
		if len(v6Excludes) > 0 {
			complementIPv6 := subtractMultipleCIDRs("::/0", v6Excludes)
			localTS = append(localTS, complementIPv6...)
		} else if interfaceHasV6 {
			localTS = append(localTS, "::/0")
		}

		// Include pool DNS server IPs as host routes so DNS stays reachable
		// even when its subnet was excluded from the tunnel. /32 for IPv4,
		// /128 for IPv6 — the latter was missing, so v6 DNS resolved
		// through the wrong path whenever its /64 was in the exclude list.
		for _, dnsIP := range poolDNSServers {
			ip := strings.TrimSpace(dnsIP)
			if ip == "" {
				continue
			}
			if strings.Contains(ip, ":") {
				localTS = append(localTS, ip+"/128")
			} else {
				localTS = append(localTS, ip+"/32")
			}
		}

		logger.Debug("IPSec TS override for '%s': %d excluded (v4=%d, v6=%d) -> %d CIDRs",
			conn.RemoteID, len(excludedNetworks), len(v4Excludes), len(v6Excludes), len(localTS))

		// Override 1: Email-format identity (for Linux/iOS strongSwan clients)
		override := map[string]interface{}{
			"remote_id": conn.RemoteID,
			"local_ts":  localTS,
		}
		overrides = append(overrides, override)

		// Override 2: Subject DN identity (for Windows MachineCertificate clients).
		// Windows IKEv2 sends the certificate Subject DN as the IKE identity,
		// e.g., "O=Privycs, CN=workstation-shielded" instead of the email SAN.
		// Windows only honors FIRST TS entry, so use 0.0.0.0/0
		// (full tunnel at IPsec level, split routing via OS routes).
		if conn.CertID.Valid && conn.CertID.Int64 > 0 {
			subjectDN := g.extractCertSubjectDN(ctx, int(conn.CertID.Int64))
			if subjectDN != "" && subjectDN != conn.RemoteID {
				dnOverride := map[string]interface{}{
					"remote_id": subjectDN,
					"local_ts":  []string{"0.0.0.0/0", "::/0"},
				}
				overrides = append(overrides, dnOverride)
				logger.Debug("IPSec TS override (DN/Windows) for '%s': 2 TS entries",
					subjectDN)
			}
		}
	}

	return overrides
}

// extractCertSubjectDN loads a certificate by ID and returns its Subject DN in the
// format strongSwan uses for identity matching (e.g., "O=Privycs, CN=name").
func (g *Gateway) extractCertSubjectDN(ctx context.Context, certID int) string {
	var certPEM string
	err := g.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT certificate_pem FROM ipsec_certificates WHERE id = $1`, certID,
	).Scan(&certPEM)
	if err != nil || certPEM == "" {
		return ""
	}

	cert, err := parsePEMCertificate(certPEM)
	if err != nil {
		return ""
	}

	// Build the DN in the same format strongSwan reports: "O=Org, CN=Name"
	// strongSwan uses forward-order (root-to-leaf) with comma-space separator.
	var parts []string
	if len(cert.Subject.Country) > 0 {
		parts = append(parts, "C="+cert.Subject.Country[0])
	}
	if len(cert.Subject.Organization) > 0 {
		parts = append(parts, "O="+cert.Subject.Organization[0])
	}
	if len(cert.Subject.OrganizationalUnit) > 0 {
		parts = append(parts, "OU="+cert.Subject.OrganizationalUnit[0])
	}
	if cert.Subject.CommonName != "" {
		parts = append(parts, "CN="+cert.Subject.CommonName)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}

// regenerateIPSecInterfaceConfig triggers a swanctl config regeneration on the agent
// with updated TS overrides. Called when bypass networks change while the interface is running.
func (g *Gateway) regenerateIPSecInterfaceConfig(ctx context.Context, interfaceID int) {
	existing, err := g.getIPSecInterfaceByID(ctx, interfaceID)
	if err != nil {
		logger.Warning("regenerateIPSecInterfaceConfig: failed to load interface %d: %v", interfaceID, err)
		return
	}

	if existing.Status != "active" {
		// Interface not running, no need to regenerate
		return
	}

	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		logger.Warning("regenerateIPSecInterfaceConfig: agent not connected for interface %d", interfaceID)
		return
	}

	// Resolve certs (needed for config regeneration)
	localCerts, caCerts := g.resolveIPSecCertPaths(ctx, existing)

	// Build the same start data as HandleStartIPSecInterface
	startData := map[string]interface{}{
		"interface_name": existing.InterfaceName,
		"interface_id":   interfaceID,
		"interface_type": existing.InterfaceType,
		"create_config":  true,
		"auth_method":    existing.AuthMethod,
	}
	if existing.LocalID != nil {
		startData["local_id"] = *existing.LocalID
	}
	if existing.RemoteID != nil {
		startData["remote_id"] = *existing.RemoteID
	}
	if len(localCerts) > 0 {
		startData["local_certs"] = localCerts
	}
	if len(caCerts) > 0 {
		startData["ca_certs"] = caCerts
		// Constrain peer-config matching to clients signed by this CA.
		// Without this, multiple roadwarrior interfaces with remote_addrs=%any
		// compete and strongSwan picks one alphabetically, which can surface
		// the wrong server cert to Windows IKEv2 (error 13801).
		startData["remote_ca_certs"] = caCerts
	}
	if existing.VirtualIPPool != nil {
		startData["pool_name"] = existing.InterfaceName + "-pool"
		startData["pool_addrs"] = *existing.VirtualIPPool
		// Prefer DB-configured IPv6 pool (see other start path for full
		// rationale; this third copy exists for the autostart code path).
		if existing.VirtualIPPoolIPv6 != nil && *existing.VirtualIPPoolIPv6 != "" {
			startData["pool_addrs_ipv6"] = *existing.VirtualIPPoolIPv6
		} else if ipv6Pool := generateIPv6PoolFromIPv4(*existing.VirtualIPPool); ipv6Pool != "" {
			startData["pool_addrs_ipv6"] = ipv6Pool
		}
	}
	if poolDNS := g.resolveIPSecPoolDNS(ctx, existing.PushDNS, existing.AgentID); len(poolDNS) > 0 {
		startData["pool_dns"] = poolDNS
	}
	if dnsDomains := g.resolveIPSecPoolDNSDomains(ctx); len(dnsDomains) > 0 {
		startData["pool_dns_domains"] = dnsDomains
	}
	if len(existing.IKEProposals) > 0 {
		startData["ike_proposals"] = existing.IKEProposals
	}
	if len(existing.ESPProposals) > 0 {
		startData["esp_proposals"] = existing.ESPProposals
	}
	if len(existing.LocalAddrs) > 0 {
		startData["local_addrs"] = existing.LocalAddrs
	}
	if len(existing.RemoteAddrs) > 0 {
		startData["remote_addrs"] = existing.RemoteAddrs
	}
	if len(existing.LocalTS) > 0 {
		startData["local_ts"] = existing.LocalTS
	}
	// Default local_ts = full-tunnel (0.0.0.0/0, ::/0). push_routes is
	// reserved for client-side route injection, NOT local_ts narrowing.
	// See HandleStartIPSecInterface for the full reasoning.
	if _, hasLocalTS := startData["local_ts"]; !hasLocalTS {
		localTS := []string{"0.0.0.0/0"}
		if existing.VirtualIPPoolIPv6 != nil && strings.TrimSpace(*existing.VirtualIPPoolIPv6) != "" {
			localTS = append(localTS, "::/0")
		}
		startData["local_ts"] = localTS
	}
	if len(existing.RemoteTS) > 0 {
		startData["remote_ts"] = existing.RemoteTS
	}
	if existing.MobIKE != nil && *existing.MobIKE {
		startData["mobike"] = true
	}
	if existing.Encap != nil && *existing.Encap {
		startData["encap"] = true
	}
	if existing.EAPEnabled {
		startData["eap_enabled"] = true
		eapUsers := g.getIPSecEAPUsers(ctx, interfaceID)
		if len(eapUsers) > 0 {
			var users []map[string]string
			for _, u := range eapUsers {
				users = append(users, map[string]string{
					"username": u.Username,
					"password": u.PasswordEncrypted,
				})
			}
			startData["eap_users"] = users
		}
	}

	// Add TS overrides
	connectionOverrides := g.buildIPSecConnectionTSOverrides(ctx, interfaceID)
	if len(connectionOverrides) > 0 {
		startData["connection_overrides"] = connectionOverrides
	}

	msg := GatewayMessage{
		Type:      "ipsec_start_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      startData,
	}

	logger.Info("Regenerating IPSec config for interface %s (bypass network change, %d TS overrides)", existing.InterfaceName, len(connectionOverrides))
	_, err = g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Warning("Failed to regenerate IPSec config for interface %s: %v", existing.InterfaceName, err)
	}
}
