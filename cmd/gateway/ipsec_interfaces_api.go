package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/netutil"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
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
	// Timers with a unit ("45s") become plain seconds before anything is
	// sent to the site or stored; an invalid one is refused here.
	if err := req.checkExpertOptions(); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if err := normalizeIPSecTimers(&req.IKELifetime, &req.ESPLifetime, &req.DPDDelay, &req.DPDTimeout); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Validate required fields
	if ve := services.ValidateIPSecInterfaceCreate(req.AgentID, req.InterfaceName, req.AuthMethod); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}
	if err := validateIPSecConfigValues(ipsecConfigValues{
		InterfaceName: req.InterfaceName,
		LocalID:       ptrToString(req.LocalID), RemoteID: ptrToString(req.RemoteID),
		IKEProposals: req.IKEProposals, ESPProposals: req.ESPProposals,
		LocalTS: req.LocalTS, RemoteTS: req.RemoteTS, PushDNS: req.PushDNS,
		LocalAddrs: req.LocalAddrs, RemoteAddrs: req.RemoteAddrs,
	}); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Verify agent exists and is connected
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return
	}

	// Check for existing interface with same name
	existing, _ := g.getIPSecInterfaceByName(r.Context(), req.AgentID, req.InterfaceName)
	if existing != nil {
		respondWithError(w, http.StatusConflict, "Interface with this name already exists", nil)
		return
	}
	if rejectTakenInterfaceName(w, r, g.dbManager.GetDB(), req.InterfaceName, "", 0) {
		return
	}

	// Set defaults for required fields.
	// Note: InterfaceRole and InterfaceMode are derived in createIPSecInterface
	// based on InterfaceType and IKEVersion respectively.
	req.InterfaceType, req.IKEVersion, req.ListenPort =
		services.DefaultIPSecInterfaceFields(req.InterfaceType, req.IKEVersion, req.ListenPort)
	if err := req.prepareEAP(); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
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

	// Pools go into cidr columns, which reject host bits (same as on edit).
	for _, pool := range []*string{req.VirtualIPPool, req.VirtualIPPoolIPv6} {
		if pool == nil || *pool == "" {
			continue
		}
		network := netutil.CIDRToSubnet(*pool)
		if network == "" {
			respondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid address pool %q: expected CIDR notation", *pool), nil)
			return
		}
		*pool = network
	}
	// Values the ipsec_interfaces check constraints accept; anything else
	// failed the INSERT with a 500.
	if req.OverlayRoutingPolicy != nil && *req.OverlayRoutingPolicy != "" &&
		!ipsecOverlayRoutingPolicies[*req.OverlayRoutingPolicy] {
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf("overlay_routing_policy %q is not supported", *req.OverlayRoutingPolicy), nil)
		return
	}
	if req.OverlayProviderVPNType != "" && !ipsecOverlayProviderVPNTypes[req.OverlayProviderVPNType] {
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf("overlay_provider_vpn_type %q is not supported", req.OverlayProviderVPNType), nil)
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
	// The forms send interface_type, not interface_role; the check used to
	// look at the role only and never fired.
	if (req.InterfaceRole == "overlay_clients" || req.InterfaceType == "overlay_clients") && req.OverlayProviderInterfaceID == nil {
		respondWithError(w, http.StatusBadRequest,
			"overlay_clients interfaces require overlay_provider_interface_id", nil)
		return
	}

	// A chosen CA or certificate must belong to this site; checked before
	// anything is written. Only a certificate chosen: link its CA.
	linkedCA, pkiErr := g.validateIPSecPKIChoice(r.Context(), req.AgentID, req.CAID, req.LocalCertID)
	if pkiErr != nil {
		respondIPSecPKIChoiceError(w, pkiErr)
		return
	}
	req.CAID = linkedCA

	// The interface is stored first; with autostart it is then started on
	// the site below, which writes and loads its swanctl configuration.
	logger.Info("Creating IPSec interface %s", req.InterfaceName)

	// A site starts every IPsec interface with the system unless it is on
	// its autostart off list, so an interface created without autostart is
	// put there first; if the site cannot record it, nothing is created.
	if !req.Autostart {
		if _, err := g.SendCommandAndWait(req.AgentID, "ipsec_set_autostart", map[string]interface{}{
			"interface_name": req.InterfaceName,
			"autostart":      false,
		}, 30*time.Second); err != nil {
			logger.Error("IPSec %s: autostart off not recorded on the site: %v", req.InterfaceName, err)
			respondIPSecAutostartError(w, err)
			return
		}
	}

	// From here on the work must finish even if the client disconnects
	// (starting the interface on the site can take up to a minute).
	persistCtx := context.WithoutCancel(r.Context())

	// Create interface in database
	created, err := g.createIPSecInterface(persistCtx, &req)
	if err != nil {
		logger.Error("Failed to create IPSec interface in DB: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create interface", nil)
		return
	}

	// Log control event
	g.logIPSecControlEvent(req.AgentID, req.InterfaceName, "create", r, true, "")

	// Certificate authentication without a chosen certificate: issue the
	// server certificate from the chosen CA, or from a new CA of its own.
	if ipsecServerNeedsCert(req.AuthMethod) && req.LocalCertID == nil {
		if req.CAID != nil {
			g.provisionIPSecServerCertFromCA(persistCtx, &req, created.ID)
		} else {
			g.autoProvisonIPSecPKI(persistCtx, req.AgentID, req.InterfaceName, &req, created.ID)
		}
		// Re-fetch the interface so the response includes ca_id and local_cert_id
		refreshed, err := g.getIPSecInterfaceByID(persistCtx, created.ID)
		if err == nil {
			created = refreshed
		}
	}

	warning := ""
	eapWarning := g.enableIPSecEAP(persistCtx, &req, created)
	if ipsecServerNeedsCert(req.AuthMethod) && created.LocalCertID == nil {
		// Certificate authentication without a server certificate cannot
		// accept any client; say so instead of answering a plain 201.
		warning = "no server certificate could be issued for this interface; clients cannot connect until a certificate is assigned (see the gateway log)"
	}
	warning = joinWarnings(joinWarnings(eapWarning, warning), g.ipsecCreateStartWarning(persistCtx, created, req.Autostart))
	if warning == "" && req.Autostart {
		// Report the status the start just recorded.
		if refreshed, err := g.getIPSecInterfaceByID(persistCtx, created.ID); err == nil {
			created = refreshed
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, createResponseWithWarning(convertIPSecInterfaceToResponse(*created), warning))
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
	// Timers with a unit ("45s") become plain seconds before anything is
	// sent to the site or stored; an invalid one is refused here.
	if err := normalizeIPSecTimers(&req.IKELifetime, &req.ESPLifetime, &req.DPDDelay, &req.DPDTimeout); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	defer lockChange("ipsec-interface", id)()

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

	// A CA or certificate changed on edit must belong to the interface's site.
	if req.CAID != nil || req.LocalCertID != nil {
		linkedCA, pkiErr := g.validateIPSecPKIChoice(r.Context(), existing.AgentID, req.CAID, req.LocalCertID)
		if pkiErr != nil {
			respondIPSecPKIChoiceError(w, pkiErr)
			return
		}
		req.CAID = linkedCA
	}

	// Pools are stored in cidr columns, which reject host bits; normalise
	// "10.10.0.1/24" to "10.10.0.0/24" before the overlap check and the write.
	for _, pool := range []*string{req.VirtualIPPool, req.VirtualIPPoolIPv6} {
		if pool == nil || *pool == "" {
			continue
		}
		network := netutil.CIDRToSubnet(*pool)
		if network == "" {
			respondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid address pool %q: expected CIDR notation", *pool), nil)
			return
		}
		*pool = network
	}

	if req.Address != nil && *req.Address != "" {
		if _, _, err := net.ParseCIDR(strings.TrimSpace(*req.Address)); err != nil {
			respondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid address %q: expected CIDR notation", *req.Address), nil)
			return
		}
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
		respondSiteOffline(w)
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
	// Pointer/slice keep-existing rules + the IPv6-pool auto-derive live in
	// services.ComputeEffectiveIPSecConfig. The effectiveX locals below are kept so
	// the downstream sanity check + agent command remain untouched.
	eff := services.ComputeEffectiveIPSecConfig(
		services.IPSecUpdateInput{
			VirtualIPPool:     req.VirtualIPPool,
			VirtualIPPoolIPv6: req.VirtualIPPoolIPv6,
			LocalID:           req.LocalID,
			RemoteID:          req.RemoteID,
			IKELifetime:       req.IKELifetime,
			ESPLifetime:       req.ESPLifetime,
			DPDDelay:          req.DPDDelay,
			DPDTimeout:        req.DPDTimeout,
			PushDNS:           req.PushDNS,
			IKEProposals:      req.IKEProposals,
			ESPProposals:      req.ESPProposals,
			LocalAddrs:        req.LocalAddrs,
			RemoteAddrs:       req.RemoteAddrs,
			LocalTS:           req.LocalTS,
			RemoteTS:          req.RemoteTS,
		},
		services.IPSecExistingConfig{
			VirtualIPPool:     existing.VirtualIPPool,
			VirtualIPPoolIPv6: existing.VirtualIPPoolIPv6,
			LocalID:           existing.LocalID,
			RemoteID:          existing.RemoteID,
			IKELifetime:       existing.IKELifetime,
			ESPLifetime:       existing.ESPLifetime,
			DPDDelay:          existing.DPDDelay,
			DPDTimeout:        existing.DPDTimeout,
			PushDNS:           existing.PushDNS,
			IKEProposals:      existing.IKEProposals,
			ESPProposals:      existing.ESPProposals,
			LocalAddrs:        existing.LocalAddrs,
			RemoteAddrs:       existing.RemoteAddrs,
			LocalTS:           existing.LocalTS,
			RemoteTS:          existing.RemoteTS,
		},
	)
	effectiveLocalID := eff.LocalID
	effectiveRemoteID := eff.RemoteID
	effectiveRemoteAddrs := eff.RemoteAddrs
	effectiveLocalTS := eff.LocalTS
	effectiveRemoteTS := eff.RemoteTS

	if err := validateIPSecConfigValues(ipsecConfigValues{
		LocalID: effectiveLocalID, RemoteID: effectiveRemoteID,
		IKEProposals: eff.IKEProposals, ESPProposals: eff.ESPProposals,
		LocalTS: effectiveLocalTS, RemoteTS: effectiveRemoteTS, PushDNS: eff.DNS,
		LocalAddrs: eff.LocalAddrs, RemoteAddrs: effectiveRemoteAddrs,
	}); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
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

	// Store first, then deploy what was stored. Before, the site was changed
	// first and the row afterwards, so a failed write (e.g. a pool with host
	// bits, rejected by the cidr column) left site and console disagreeing.
	updated, err := g.updateIPSecInterface(r.Context(), id, &req)
	if err != nil {
		logger.Error("Failed to update IPSec interface in DB: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update interface", nil)
		return
	}

	// Autostart lives on the site (the off-list read at boot), not only in the
	// row; the edit form and the list toggle used to change just the row.
	if req.Autostart != nil && *req.Autostart != existing.Autostart {
		if err := g.updateIPSecInterfaceAutostart(r.Context(), id, existing.AgentID, existing.InterfaceName, *req.Autostart); err != nil {
			logger.Error("IPSec %s: autostart change not applied on site: %v", existing.InterfaceName, err)
			respondIPSecAutostartError(w, err)
			return
		}
	}

	// Deploy the FULL stored configuration. The update used to send only ids,
	// pools, DNS, proposals and timers; the agent rebuilds swanctl.conf from
	// scratch, so every edit (even the autostart toggle) dropped certificates,
	// send_cert, PSK, EAP companion, client PPKs, encap and the per-client
	// bypass overrides from the live config. buildIPSecStartPayload is the one
	// payload start, create and the twin deploy already use.
	if err := g.deployIPSecUpdateToAgent(r.Context(), agent, id, restartRequired, identityChanged); err != nil {
		logger.Error("IPSec %s: saved but not applied on site: %v", existing.InterfaceName, err)
		if errors.Is(err, ErrCommandTimeout) {
			respondAgentCommandError(w, err)
			return
		}
		respondWithError(w, http.StatusBadGateway, "Saved, but the site did not apply the change: "+err.Error(), nil)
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

	if g.interfaceDeleteBlockedOffline(w, r, existing.AgentID, existing.InterfaceName) {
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
				// The site answered that it could not remove the interface (e.g.
				// strongSwan did not reload and may still serve it). Deleting the
				// row anyway left a live interface nobody could manage any more.
				// Offline sites and timeouts still delete from the DB only.
				errMsg, _ := resp.Data["error"].(string)
				logger.Error("IPSec %s: site refused the delete, row kept: %s", existing.InterfaceName, errMsg)
				respondWithError(w, http.StatusBadGateway, "The site could not remove the interface: "+errMsg, nil)
				return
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

	if err := g.startIPSecInterfaceOnSite(r.Context(), existing, id); err != nil {
		var sendErr *ipsecStartSendError
		var refused *ipsecStartRefusedError
		switch {
		case errors.Is(err, errIPSecSiteOffline):
			respondSiteOffline(w)
		case errors.As(err, &sendErr):
			respondWithError(w, http.StatusInternalServerError, "Failed to start interface on agent", sendErr.err)
		case errors.As(err, &refused):
			respondWithError(w, http.StatusInternalServerError, "Interface start failed: "+refused.reason, nil)
		default:
			respondWithError(w, http.StatusInternalServerError, "Failed to start interface on agent", err)
		}
		return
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
func (g *Gateway) buildIPSecStartPayload(ctx context.Context, existing *IPSecInterface, id int) (map[string]interface{}, error) {
	// Resolve certificate file paths from DB for pubkey auth
	localCerts, caCerts := g.resolveIPSecCertPaths(ctx, existing)

	startData := map[string]interface{}{
		"interface_name": existing.InterfaceName,
		"interface_id":   id,
		"interface_type": existing.InterfaceType,
		"create_config":  true,
		"auth_method":    existing.AuthMethod,
	}
	g.applyIPSecServerCertData(ctx, startData, existing, existing.ID, localCerts, caCerts)
	if existing.VirtualIPPool != nil {
		startData["pool_name"] = existing.InterfaceName + "-pool"
		startData["pool_addrs"] = *existing.VirtualIPPool
		startData["server_address"], _, _ = strings.Cut(ptrToString(existing.Address), "/")
		// Use the DB-configured IPv6 pool when present; only fall back to
		// auto-derivation when the column is empty.
		if existing.VirtualIPPoolIPv6 != nil && *existing.VirtualIPPoolIPv6 != "" {
			startData["pool_addrs_ipv6"] = *existing.VirtualIPPoolIPv6
		} else if ipv6Pool := services.GenerateIPv6PoolFromIPv4(*existing.VirtualIPPool); ipv6Pool != "" {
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
	// Post-quantum safe (RFC 8784): one PPK per client plus the interface's
	// required/optional setting (ipsec_ppk_mode.go).
	if existing.PQSafe {
		g.applyClientPPKs(ctx, startData, existing)
	}
	addIPSecActions(startData, existing)
	if existing.Mode != nil {
		startData["mode"] = *existing.Mode
	}
	// MOBIKE (RFC 4555) - allows SA to survive IP address changes (WiFi/cellular handoff)
	if existing.MobIKE != nil && *existing.MobIKE {
		startData["mobike"] = true
	} else if existing.MobIKE != nil {
		// Explicitly off: strongSwan's default is on, so leaving the line
		// out (as before) meant MOBIKE could never be switched off.
		startData["mobike_off"] = true
	}
	// Force UDP encapsulation (NAT-T keepalive ~20s) even without NAT detection
	if existing.Encap != nil && *existing.Encap {
		startData["encap"] = true
	}

	// EAP-MSCHAPv2 support for Windows IKEv2 clients
	if existing.EAPEnabled {
		startData["eap_enabled"] = true
		eapUsers, err := g.getIPSecEAPUsers(ctx, id)
		if err != nil {
			return nil, err
		}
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
	connectionOverrides, err := g.buildIPSecConnectionTSOverrides(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(connectionOverrides) > 0 {
		startData["connection_overrides"] = connectionOverrides
		logger.Info("IPSec interface %s: including %d connection TS overrides for bypass networks", existing.InterfaceName, len(connectionOverrides))
	}
	return startData, nil
}

// deployIPSecInterfaceToAgent (re)deploys a full IPSec interface config
// to its agent: load the row, build the payload, send ipsec_start_interface
// (create_config=true regenerates swanctl.conf and runs swanctl --load-all).
// This is the reusable full-deploy the digital-twin clone + autosync use —
// the agent has no working incremental ipsec_add_connection path, so a
// connection change only reaches strongSwan via a full interface re-deploy.
func (g *Gateway) deployIPSecInterfaceToAgent(ctx context.Context, interfaceID int) error {
	unlock := lockIPSecDeploy(interfaceID)
	defer unlock()
	existing, err := g.getIPSecInterfaceByID(ctx, interfaceID)
	if err != nil {
		return fmt.Errorf("load ipsec interface %d: %w", interfaceID, err)
	}
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", existing.AgentID)
	}
	startData, err := g.buildIPSecStartPayload(ctx, existing, interfaceID)
	if err != nil {
		return fmt.Errorf("build configuration of %s: %w", existing.InterfaceName, err)
	}
	msg := GatewayMessage{
		Type:      "ipsec_start_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      startData,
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

// deployIPSecUpdateToAgent sends the full stored configuration of interface
// id as an ipsec_update_interface command. The agent's update path keeps its
// own semantics (unload, rewrite, reload; terminate and re-initiate when the
// identity changed) but now builds swanctl.conf from the complete payload.
func (g *Gateway) deployIPSecUpdateToAgent(ctx context.Context, agent *AgentConnection, id int, restartRequired, identityChanged bool) error {
	unlock := lockIPSecDeploy(id)
	defer unlock()
	fresh, err := g.getIPSecInterfaceByID(ctx, id)
	if err != nil {
		return fmt.Errorf("reload interface %d: %w", id, err)
	}
	data, err := g.buildIPSecStartPayload(ctx, fresh, id)
	if err != nil {
		return fmt.Errorf("build configuration of interface %d: %w", id, err)
	}
	data["restart_required"] = restartRequired || identityChanged
	data["identity_changed"] = identityChanged
	msg := GatewayMessage{
		Type:      "ipsec_update_interface",
		AgentID:   fresh.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      data,
	}
	logger.Info("Sending ipsec_update_interface (full config) for interface %s", fresh.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		return err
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
		respondSiteOffline(w)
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
		respondSiteOffline(w)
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
	g.applyIPSecServerCertData(r.Context(), restartData, existing, existing.ID, localCerts, caCerts)
	if existing.VirtualIPPool != nil {
		restartData["pool_name"] = existing.InterfaceName + "-pool"
		restartData["pool_addrs"] = *existing.VirtualIPPool
		restartData["server_address"], _, _ = strings.Cut(ptrToString(existing.Address), "/")
		// Prefer DB-configured IPv6 pool (see start path in this file for the
		// detailed why; symmetrically applied here so restarts don't undo it).
		if existing.VirtualIPPoolIPv6 != nil && *existing.VirtualIPPoolIPv6 != "" {
			restartData["pool_addrs_ipv6"] = *existing.VirtualIPPoolIPv6
		} else if ipv6Pool := services.GenerateIPv6PoolFromIPv4(*existing.VirtualIPPool); ipv6Pool != "" {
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
	addIPSecActions(restartData, existing)
	if existing.Mode != nil {
		restartData["mode"] = *existing.Mode
	}
	// MOBIKE (RFC 4555) - allows SA to survive IP address changes (WiFi/cellular handoff)
	if existing.MobIKE != nil && *existing.MobIKE {
		restartData["mobike"] = true
	} else if existing.MobIKE != nil {
		// Explicitly off: strongSwan's default is on, so leaving the line
		// out (as before) meant MOBIKE could never be switched off.
		restartData["mobike_off"] = true
	}
	// Force UDP encapsulation (NAT-T keepalive ~20s) even without NAT detection
	if existing.Encap != nil && *existing.Encap {
		restartData["encap"] = true
	}

	// EAP-MSCHAPv2 support for Windows IKEv2 clients
	if existing.EAPEnabled {
		restartData["eap_enabled"] = true
		eapUsers, err := g.getIPSecEAPUsers(r.Context(), id)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Cannot read the EAP users; the interface was not restarted", err)
			return
		}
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
	connectionOverrides, err := g.buildIPSecConnectionTSOverrides(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read the clients' networks; the interface was not restarted", err)
		return
	}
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

	// Update status in database. "running" is not a value the column allows
	// (active, inactive, error, starting, stopping): the update failed and a
	// restarted interface kept its old status.
	if err := g.updateIPSecInterfaceStatus(r.Context(), id, "active"); err != nil {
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

	// "enabled" is this endpoint's key; "autostart" is what the console's
	// ipsecApi.setIPSecInterfaceAutostart sent, which decoded as false and
	// switched autostart OFF on every toggle (0.9.6.45). Accept both, and
	// refuse a body with neither instead of defaulting to off.
	var req struct {
		Enabled   *bool `json:"enabled"`
		Autostart *bool `json:"autostart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	enabledPtr := req.Enabled
	if enabledPtr == nil {
		enabledPtr = req.Autostart
	}
	if enabledPtr == nil {
		respondWithError(w, http.StatusBadRequest, "enabled (boolean) is required", nil)
		return
	}
	enabled := *enabledPtr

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
	if err := g.updateIPSecInterfaceAutostart(r.Context(), id, existing.AgentID, existing.InterfaceName, enabled); err != nil {
		logger.Error("Failed to update IPSec interface autostart: %v", err)
		respondIPSecAutostartError(w, err)
		return
	}

	g.logIPSecControlEvent(existing.AgentID, existing.InterfaceName, "autostart", r, true,
		fmt.Sprintf("enabled=%v", enabled))

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"autostart": enabled,
	})
}

// Values allowed by the ipsec_interfaces check constraints.
var (
	ipsecOverlayRoutingPolicies  = map[string]bool{"manual": true, "geo_nearest": true, "latency": true, "round_robin": true, "weighted": true}
	ipsecOverlayProviderVPNTypes = map[string]bool{"wireguard": true, "openvpn": true, "ipsec": true}
)
