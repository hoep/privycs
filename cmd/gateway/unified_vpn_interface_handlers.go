package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// UNIFIED VPN INTERFACE HANDLERS - HTTP handlers for interface operations
// ============================================================================
// Reference: Unified_Architecture.md, Unified_Architecture_TODO.md
// Compliance: CLAUDE.md - Proper error handling, parameterized queries
// Architecture: Gateway handles HTTP, dispatches to protocol-specific logic
// ============================================================================

// sendUnifiedVPNCommand sends a command to an agent by ID and returns an error if failed
// This is a helper wrapper around GetAgentByID + sendCommandToAgent for unified VPN operations
func (g *Gateway) sendUnifiedVPNCommand(agentID string, command string, data map[string]interface{}) error {
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected: %w", agentID, ErrAgentNotFound)
	}

	// Create command message with proper RequestID for response tracking
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"command":   command,
			"arguments": data,
		},
	}

	response, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		return fmt.Errorf("command failed: %w", err)
	}

	if response != nil && response.Data != nil {
		if success, _ := response.Data["success"].(bool); !success {
			errStr, _ := response.Data["error"].(string)
			return fmt.Errorf("agent error: %s", errStr)
		}
	}

	return nil
}

// HandleListUnifiedInterfaces handles GET /api/v1/vpn/interfaces
func (g *Gateway) HandleListUnifiedInterfaces(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters into filter
	filter := UnifiedInterfaceFilter{
		Page:     1,
		PageSize: 20,
	}

	if protocol := r.URL.Query().Get("protocol"); protocol != "" {
		filter.Protocol = &protocol
	}
	if agentID := r.URL.Query().Get("agent_id"); agentID != "" {
		filter.AgentID = &agentID
	}
	if role := r.URL.Query().Get("role"); role != "" {
		filter.Role = &role
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = &status
	}
	if search := r.URL.Query().Get("search"); search != "" {
		filter.Search = &search
	}
	if page := r.URL.Query().Get("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			filter.Page = p
		}
	}
	if pageSize := r.URL.Query().Get("page_size"); pageSize != "" {
		// Allow large page sizes so the client-side-paginated interface views
		// can fetch the full set in one request (deployments may hold thousands
		// of interfaces). The repository clamps the upper bound defensively.
		if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 5000 {
			filter.PageSize = ps
		}
	}

	// Query repository
	result, err := g.unifiedVPNRepo.ListInterfaces(ctx, filter)
	if err != nil {
		logger.Error("HandleListUnifiedInterfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to list interfaces", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logger.Error("HandleListUnifiedInterfaces encode: %v", err)
	}
}

// HandleGetUnifiedInterfaceStats handles GET /api/v1/vpn/interfaces/stats
func (g *Gateway) HandleGetUnifiedInterfaceStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	stats, err := g.unifiedVPNRepo.GetInterfaceStats(ctx)
	if err != nil {
		logger.Error("HandleGetUnifiedInterfaceStats: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get stats", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		logger.Error("HandleGetUnifiedInterfaceStats encode: %v", err)
	}
}

// HandleGetUnifiedInterface handles GET /api/v1/vpn/interfaces/{protocol}/{id}
func (g *Gateway) HandleGetUnifiedInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	// Validate protocol
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleGetUnifiedInterface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get interface", nil)
		return
	}

	if iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(iface); err != nil {
		logger.Error("HandleGetUnifiedInterface encode: %v", err)
	}
}

// HandleCreateUnifiedInterface handles POST /api/v1/vpn/interfaces
func (g *Gateway) HandleCreateUnifiedInterface(w http.ResponseWriter, r *http.Request) {
	var req CreateUnifiedInterfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Basic validation
	if req.Protocol == "" {
		respondWithError(w, http.StatusBadRequest, "protocol is required", nil)
		return
	}
	if req.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}
	if req.InterfaceName == "" {
		respondWithError(w, http.StatusBadRequest, "interface_name is required", nil)
		return
	}
	// Validate port is not already in use by another interface on the same agent
	if req.ListenPort > 0 {
		if err := g.validatePortAvailable(r.Context(), req.AgentID, req.Protocol, 0, req.ListenPort); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// Dispatch to protocol-specific handler
	switch req.Protocol {
	case "wireguard":
		if rejectTakenInterfaceName(w, r, g.dbManager.GetDB(), req.InterfaceName, "", 0) {
			return
		}
		g.createWireGuardInterfaceUnified(w, r, req)
	case "openvpn":
		if rejectTakenInterfaceName(w, r, g.dbManager.GetDB(), req.InterfaceName, "", 0) {
			return
		}
		g.createOpenVPNInterfaceUnified(w, r, req)
	case "ipsec":
		respondWithError(w, http.StatusNotImplemented, "IPSec not yet implemented", nil)
	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
	}
}

// createWireGuardInterfaceUnified creates a WireGuard interface through the
// same flow as POST /api/v1/interfaces, which the console uses.
//
// It used to send update_wireguard_config to the agent without config
// content: the agent refused with "config content required", no database row
// was written, and the caller got "failed to send command to agent". The
// legacy handler generates the key pair, validates role, mode, subnets and
// port, writes the row and deploys the config; doing all of that a second
// time here would be a copy that drifts.
//
// protocol_config takes the legacy request's fields (dns, mtu, peers, ...);
// address may be one CIDR as a string or a list. The top-level fields of the
// unified request take precedence.
func (g *Gateway) createWireGuardInterfaceUnified(w http.ResponseWriter, r *http.Request, req CreateUnifiedInterfaceRequest) {
	legacy, err := wireGuardCreateFromUnified(req)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	g.forwardCreate(w, r, legacy, g.HandleCreateInterface)
}

// forwardCreate runs handler with body as the request's JSON body.
func (g *Gateway) forwardCreate(w http.ResponseWriter, r *http.Request, body interface{}, handler http.HandlerFunc) {
	raw, err := json.Marshal(body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to build interface request", nil)
		return
	}
	forwarded := r.Clone(r.Context())
	forwarded.Body = io.NopCloser(bytes.NewReader(raw))
	forwarded.ContentLength = int64(len(raw))
	handler(w, forwarded)
}

// decodeProtocolConfig fills target from a unified request's protocol_config.
func decodeProtocolConfig(cfg map[string]interface{}, target interface{}) error {
	if len(cfg) == 0 {
		return nil
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("invalid protocol_config")
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("invalid protocol_config: %v", err)
	}
	return nil
}

// wireGuardCreateFromUnified maps a unified create request onto the legacy
// WireGuard create request.
func wireGuardCreateFromUnified(req CreateUnifiedInterfaceRequest) (InterfaceCreateRequest, error) {
	var legacy InterfaceCreateRequest
	cfg := make(map[string]interface{}, len(req.ProtocolConfig))
	for k, v := range req.ProtocolConfig {
		cfg[k] = v
	}
	if addr, ok := cfg["address"].(string); ok {
		cfg["address"] = []string{addr}
	}
	if err := decodeProtocolConfig(cfg, &legacy); err != nil {
		return legacy, err
	}
	legacy.AgentID = req.AgentID
	legacy.InterfaceName = req.InterfaceName
	legacy.InterfaceRole = req.InterfaceRole
	legacy.InterfaceMode = req.InterfaceMode
	legacy.ListenPort = req.ListenPort
	legacy.Autostart = req.Autostart
	return legacy, nil
}

// createOpenVPNInterfaceUnified creates an OpenVPN interface through the same
// flow as POST /api/v1/openvpn/interfaces, which the console uses.
//
// It used to send a bare openvpn_create_interface (name, port, protocol,
// network) and answer 202. The row then appeared only through the site's
// sync, without role, mode, TLS mode, CA record or autostart, so a server
// created with autostart stayed stopped. The console handler does all of
// that, and starts and enables the server when autostart is set.
//
// protocol_config takes the console request's fields (protocol,
// server_network, ca_id, push_routes, ...); the top-level fields of the
// unified request take precedence.
func (g *Gateway) createOpenVPNInterfaceUnified(w http.ResponseWriter, r *http.Request, req CreateUnifiedInterfaceRequest) {
	var legacy OpenVPNInterfaceCreateRequest
	if err := decodeProtocolConfig(req.ProtocolConfig, &legacy); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	legacy.AgentID = req.AgentID
	legacy.InterfaceName = req.InterfaceName
	legacy.InterfaceRole = req.InterfaceRole
	legacy.InterfaceMode = req.InterfaceMode
	legacy.ListenPort = req.ListenPort
	legacy.Autostart = req.Autostart
	if legacy.InterfaceType == "" {
		legacy.InterfaceType = "server"
	}
	g.forwardCreate(w, r, legacy, g.HandleCreateOpenVPNInterface)
}

// HandleUpdateUnifiedInterface handles PUT /api/v1/vpn/interfaces/{protocol}/{id}
func (g *Gateway) HandleUpdateUnifiedInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	// Get interface to find agent_id
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleUpdateUnifiedInterface get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get interface", nil)
		return
	}
	if iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	var req UpdateUnifiedInterfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Dispatch to protocol-specific update
	switch protocol {
	case "wireguard":
		cmdData := map[string]interface{}{
			"interface_name": iface.InterfaceName,
			// Authoritative role/MTU so the agent classifies by data, not name.
			"interface_role": iface.InterfaceRole,
			"mtu":            iface.MTU,
		}
		if req.ListenPort != nil {
			cmdData["listen_port"] = *req.ListenPort
		}
		if req.Autostart != nil {
			cmdData["autostart"] = *req.Autostart
		}
		if req.ProtocolConfig != nil {
			for k, v := range req.ProtocolConfig {
				cmdData[k] = v
			}
		}
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "update_wireguard_config", cmdData); err != nil {
			logger.Error("HandleUpdateUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	case "openvpn":
		cmdData := map[string]interface{}{
			"interface_id":   id,
			"interface_name": iface.InterfaceName,
		}
		if req.ListenPort != nil {
			cmdData["listen_port"] = *req.ListenPort
		}
		if req.Autostart != nil {
			cmdData["autostart"] = *req.Autostart
		}
		if req.ProtocolConfig != nil {
			for k, v := range req.ProtocolConfig {
				cmdData[k] = v
			}
		}
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "openvpn_update_interface", cmdData); err != nil {
			logger.Error("HandleUpdateUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "updating"}); err != nil {
		logger.Error("HandleUpdateUnifiedInterface encode: %v", err)
	}
}

// HandleDeleteUnifiedInterface handles DELETE /api/v1/vpn/interfaces/{protocol}/{id}
func (g *Gateway) HandleDeleteUnifiedInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	// Get interface to find agent_id and interface_name
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleDeleteUnifiedInterface get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get interface", nil)
		return
	}
	if iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}
	if g.interfaceDeleteBlockedOffline(w, r, iface.AgentID, iface.InterfaceName) {
		return
	}

	// Send delete command to agent (non-blocking, agent will handle stop and file deletion)
	switch protocol {
	case "wireguard":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "delete_wireguard_interface", map[string]interface{}{
			"interface": iface.InterfaceName,
		}); err != nil {
			logger.Warning("HandleDeleteUnifiedInterface sendCommand (continuing with DB delete): %v", err)
			// Continue to delete from DB even if agent command fails
		}

	case "openvpn":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "openvpn_delete_interface", map[string]interface{}{
			"interface_id":   id,
			"interface_name": iface.InterfaceName,
		}); err != nil {
			logger.Warning("HandleDeleteUnifiedInterface sendCommand (continuing with DB delete): %v", err)
			// Continue to delete from DB even if agent command fails
		}

	case "ipsec":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "ipsec_delete_interface", map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"interface_id":   id,
		}); err != nil {
			logger.Warning("HandleDeleteUnifiedInterface sendCommand (continuing with DB delete): %v", err)
			// Continue to delete from DB even if agent command fails
		}

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	// Delete from database based on protocol
	db := g.dbManager.GetDB()
	var dbErr error

	switch protocol {
	case "wireguard":
		// Delete peers first (foreign key constraint)
		dbErr = repository.NewWireGuardSQL(db).DeletePeersByInterfaceID(ctx, id)
		if dbErr != nil {
			logger.Warning("HandleDeleteUnifiedInterface delete peers: %v", dbErr)
		}
		// Delete interface
		dbErr = repository.NewWireGuardSQL(db).DeleteInterface(ctx, id)

	case "openvpn":
		// Delete clients first (foreign key constraint)
		ovRepo := repository.NewOpenVPNSQL(db)
		dbErr = ovRepo.DeleteClientsByInterfaceID(ctx, id)
		if dbErr != nil {
			logger.Warning("HandleDeleteUnifiedInterface delete clients: %v", dbErr)
		}
		// Delete interface
		dbErr = ovRepo.DeleteInterface(ctx, id)

	case "ipsec":
		// Delete connections first (foreign key constraint)
		ipsecRepo := repository.NewIPSecSQL(db)
		dbErr = ipsecRepo.DeleteConnectionsByInterfaceID(ctx, id)
		if dbErr != nil {
			logger.Warning("HandleDeleteUnifiedInterface delete connections: %v", dbErr)
		}
		// Delete interface
		dbErr = ipsecRepo.DeleteInterface(ctx, id)
	}

	if dbErr != nil {
		logger.Error("HandleDeleteUnifiedInterface DB delete: %v", dbErr)
		respondWithError(w, http.StatusInternalServerError, "failed to delete interface from database", nil)
		return
	}

	logger.Info("HandleDeleteUnifiedInterface: Successfully deleted %s interface %s (id=%d)", protocol, iface.InterfaceName, id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "deleted",
		"message": fmt.Sprintf("Interface %s deleted successfully", iface.InterfaceName),
	}); err != nil {
		logger.Error("HandleDeleteUnifiedInterface encode: %v", err)
	}
}

// HandleStartUnifiedInterface handles POST /api/v1/vpn/interfaces/{protocol}/{id}/start
func (g *Gateway) HandleStartUnifiedInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil || iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	// Dispatch to protocol-specific start command
	switch protocol {
	case "wireguard":
		// overlay_providers interfaces are virtual containers for namespaced exit
		// peers — they must NOT be host-started via wg-quick. The per-exit confs in
		// /etc/wireguard carry `PostUp = ip route replace default dev <exit>`, which
		// on the host hijacks the main-table default route and severs connectivity.
		// Their exits are activated per-peer inside namespaces, not on the host.
		if iface.InterfaceRole == "overlay_providers" {
			logger.Info("HandleStartUnifiedInterface: skipping host start for overlay_providers interface %s (exits are namespaced)", iface.InterfaceName)
		} else if err := g.sendUnifiedVPNCommand(iface.AgentID, "start_wireguard_interface", map[string]interface{}{
			"interface_name":      iface.InterfaceName,
			"obfuscation_enabled": iface.ObfuscationEnabled,
		}); err != nil {
			logger.Error("HandleStartUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	case "openvpn":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "openvpn_start", map[string]interface{}{
			"interface_name": iface.InterfaceName,
		}); err != nil {
			logger.Error("HandleStartUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	case "ipsec":
		// Fetch full IPSec configuration for the agent to create swanctl config
		ipsecIface, err := g.getIPSecInterfaceByID(ctx, id)
		if err != nil {
			logger.Error("HandleStartUnifiedInterface getIPSecInterfaceByID: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to get IPSec configuration", nil)
			return
		}

		// Build configuration data for the agent
		configData := map[string]interface{}{
			"interface_name": ipsecIface.InterfaceName,
			"interface_id":   id,
			"interface_type": ipsecIface.InterfaceType,
			"version":        ipsecIface.IKEVersion,
			"local_addrs":    ipsecIface.LocalAddrs,
			"remote_addrs":   ipsecIface.RemoteAddrs,
			"local_port":     ipsecIface.ListenPort,
			"ike_proposals":  ipsecIface.IKEProposals,
			"esp_proposals":  ipsecIface.ESPProposals,
			"ike_lifetime":   ipsecIface.IKELifetime,
			"esp_lifetime":   ipsecIface.ESPLifetime,
			"dpd_delay":      ipsecIface.DPDDelay,
			"dpd_timeout":    ipsecIface.DPDTimeout,
			"auth_method":    ipsecIface.AuthMethod,
			"local_id":       ipsecIface.LocalID,
			"remote_id":      ipsecIface.RemoteID,
			"local_ts":       ipsecIface.LocalTS,
			"remote_ts":      ipsecIface.RemoteTS,
			"mode":           "tunnel",
			"start_action":   "trap",
			"create_config":  true, // Signal agent to create config if missing
		}

		// Add virtual IP pool if set (dual-stack: prefer DB-configured v6 pool,
		// fall back to v4-derived only when the column is empty — see
		// ipsec_interfaces_api.go for the full rationale).
		if ipsecIface.VirtualIPPool != nil && *ipsecIface.VirtualIPPool != "" {
			configData["pool_name"] = ipsecIface.InterfaceName + "-pool"
			configData["pool_addrs"] = *ipsecIface.VirtualIPPool
			if ipsecIface.VirtualIPPoolIPv6 != nil && *ipsecIface.VirtualIPPoolIPv6 != "" {
				configData["pool_addrs_ipv6"] = *ipsecIface.VirtualIPPoolIPv6
			} else if ipv6Pool := services.GenerateIPv6PoolFromIPv4(*ipsecIface.VirtualIPPool); ipv6Pool != "" {
				configData["pool_addrs_ipv6"] = ipv6Pool
			}
		}
		if poolDNS := g.resolveIPSecPoolDNS(r.Context(), ipsecIface.PushDNS, iface.AgentID); len(poolDNS) > 0 {
			configData["pool_dns"] = poolDNS
		}
		// Push IKEv2 INTERNAL_DNS_DOMAIN (attribute 25) so iOS/macOS system resolver
		// routes internal domains through VPN DNS (required for ping/Safari to work)
		if dnsDomains := g.resolveIPSecPoolDNSDomains(r.Context()); len(dnsDomains) > 0 {
			configData["pool_dns_domains"] = dnsDomains
		}

		// IPSec start is async because swanctl config generation + load can take >60s
		agent := g.GetAgentByID(iface.AgentID)
		if agent == nil {
			respondSiteOffline(w)
			return
		}
		startMsg := GatewayMessage{
			Type:      "command",
			AgentID:   iface.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"command":   "ipsec_start_interface",
				"arguments": configData,
			},
		}
		ifaceID := id // capture for goroutine
		go func() {
			resp, err := g.sendCommandWithTimeout(agent, startMsg, 120*time.Second)
			if err != nil {
				logger.Error("IPSec async start failed for %s: %v", iface.InterfaceName, err)
				return
			}
			if resp != nil && resp.Data != nil {
				if success, _ := resp.Data["success"].(bool); success {
					logger.Info("IPSec interface %s started successfully", iface.InterfaceName)
					if err := g.updateIPSecInterfaceStatus(context.Background(), ifaceID, "active"); err != nil {
						logger.Warning("Failed to update IPSec status: %v", err)
					}
				} else {
					errStr, _ := resp.Data["error"].(string)
					logger.Error("IPSec start agent error for %s: %s", iface.InterfaceName, errStr)
				}
			}
		}()

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "starting"}); err != nil {
		logger.Error("HandleStartUnifiedInterface encode: %v", err)
	}
}

// HandleStopUnifiedInterface handles POST /api/v1/vpn/interfaces/{protocol}/{id}/stop
func (g *Gateway) HandleStopUnifiedInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil || iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	switch protocol {
	case "wireguard":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "stop_wireguard_interface", map[string]interface{}{
			"interface_name":      iface.InterfaceName,
			"obfuscation_enabled": iface.ObfuscationEnabled,
		}); err != nil {
			logger.Error("HandleStopUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	case "openvpn":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "openvpn_stop", map[string]interface{}{
			"interface_name": iface.InterfaceName,
		}); err != nil {
			logger.Error("HandleStopUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	case "ipsec":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "ipsec_stop_interface", map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"interface_id":   id,
		}); err != nil {
			logger.Error("HandleStopUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

		// Update IPSec interface status to inactive
		if err := g.updateIPSecInterfaceStatus(ctx, id, "inactive"); err != nil {
			logger.Warning("HandleStopUnifiedInterface: Failed to update IPSec status: %v", err)
		}

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "stopping"}); err != nil {
		logger.Error("HandleStopUnifiedInterface encode: %v", err)
	}
}

// HandleRestartUnifiedInterface handles POST /api/v1/vpn/interfaces/{protocol}/{id}/restart
func (g *Gateway) HandleRestartUnifiedInterface(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil || iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	switch protocol {
	case "wireguard":
		// overlay_providers interfaces are virtual; restarting them on the host via
		// wg-quick would hijack the host default route (per-exit confs carry a
		// default-route PostUp). Exits live in namespaces — skip the host restart.
		if iface.InterfaceRole == "overlay_providers" {
			logger.Info("HandleRestartUnifiedInterface: skipping host restart for overlay_providers interface %s (exits are namespaced)", iface.InterfaceName)
		} else if err := g.sendUnifiedVPNCommand(iface.AgentID, "restart_wireguard_interface", map[string]interface{}{
			"interface_name":      iface.InterfaceName,
			"obfuscation_enabled": iface.ObfuscationEnabled,
		}); err != nil {
			logger.Error("HandleRestartUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	case "openvpn":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "openvpn_restart", map[string]interface{}{
			"interface_name": iface.InterfaceName,
		}); err != nil {
			logger.Error("HandleRestartUnifiedInterface sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

	case "ipsec":
		// IPSec restart is async because swanctl reload can take >60s
		// (stopping connections, reloading certs, re-establishing SAs)
		agent := g.GetAgentByID(iface.AgentID)
		if agent == nil {
			respondSiteOffline(w)
			return
		}
		restartMsg := GatewayMessage{
			Type:      "command",
			AgentID:   iface.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"command": "ipsec_restart_interface",
				"arguments": map[string]interface{}{
					"interface_name": iface.InterfaceName,
					"interface_id":   id,
				},
			},
		}
		go func() {
			resp, err := g.sendCommandWithTimeout(agent, restartMsg, 120*time.Second)
			if err != nil {
				logger.Error("IPSec async restart failed for %s: %v", iface.InterfaceName, err)
				return
			}
			if resp != nil && resp.Data != nil {
				if success, _ := resp.Data["success"].(bool); success {
					logger.Info("IPSec interface %s restarted successfully", iface.InterfaceName)
				} else {
					errStr, _ := resp.Data["error"].(string)
					logger.Error("IPSec restart agent error for %s: %s", iface.InterfaceName, errStr)
				}
			}
		}()

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "restarting"}); err != nil {
		logger.Error("HandleRestartUnifiedInterface encode: %v", err)
	}
}

// HandleGetUnifiedInterfaceStatus handles GET /api/v1/vpn/interfaces/{protocol}/{id}/status
func (g *Gateway) HandleGetUnifiedInterfaceStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil || iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	// Return current status from database
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":           iface.Status,
		"connection_count": iface.ConnectionCount,
		"connected_count":  iface.ConnectedCount,
		"autostart":        iface.Autostart,
	}); err != nil {
		logger.Error("HandleGetUnifiedInterfaceStatus encode: %v", err)
	}
}

// HandleSetUnifiedInterfaceAutostart handles PUT /api/v1/vpn/interfaces/{protocol}/{id}/autostart
func (g *Gateway) HandleSetUnifiedInterfaceAutostart(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil || iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	var req struct {
		Autostart bool `json:"autostart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Send autostart command to agent
	switch protocol {
	case "wireguard":
		// obfuscation_enabled drives the systemd unit choice on the agent
		// (wg-quick@ vs awg-quick@). Without it the agent defaults to
		// wg-quick@ and AWG interfaces would never autostart.
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "set_interface_autostart", map[string]interface{}{
			"interface_name":      iface.InterfaceName,
			"autostart":           req.Autostart,
			"obfuscation_enabled": iface.ObfuscationEnabled,
		}); err != nil {
			logger.Error("HandleSetUnifiedInterfaceAutostart sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

		// Persist autostart to the DB. The agent toggles systemd correctly, but
		// the UI reads the DB row -- without this write the toggle never sticks
		// (this was missing for WireGuard/AmneziaWG; only the IPSec branch below
		// persisted). systemd_enabled mirrors autostart except for
		// overlay_providers, whose peers autostart via namespaces, not systemd.
		systemdEnabled := req.Autostart
		if iface.InterfaceRole == "overlay_providers" {
			systemdEnabled = false
		}
		if dbErr := repository.NewInterfaceAutostartSQL(g.dbManager.GetDB()).SetInterfaceAutostart(ctx, req.Autostart, systemdEnabled, id); dbErr != nil {
			logger.Warning("HandleSetUnifiedInterfaceAutostart: failed to persist wireguard autostart: %v", dbErr)
		}

	case "openvpn":
		if err := g.sendUnifiedVPNCommand(iface.AgentID, "openvpn_set_autostart", map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"autostart":      req.Autostart,
		}); err != nil {
			logger.Error("HandleSetUnifiedInterfaceAutostart sendCommand: %v", err)
			respondAgentCommandError(w, err)
			return
		}

		// Persist autostart to the DB (same gap as the WireGuard branch above).
		if dbErr := NewOpenVPNInterfacesRepository(g.dbManager.GetDB()).SetAutostart(ctx, id, req.Autostart); dbErr != nil {
			logger.Warning("HandleSetUnifiedInterfaceAutostart: failed to persist openvpn autostart: %v", dbErr)
		}

	case "ipsec":
		// Use existing IPSec autostart update function
		if err := g.updateIPSecInterfaceAutostart(ctx, id, req.Autostart); err != nil {
			logger.Error("HandleSetUnifiedInterfaceAutostart ipsec update: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to update autostart", nil)
			return
		}

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"autostart": req.Autostart,
		"status":    "updated",
	}); err != nil {
		logger.Error("HandleSetUnifiedInterfaceAutostart encode: %v", err)
	}
}
