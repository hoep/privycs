package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// NOTE: sendUnifiedVPNCommand helper is defined in unified_vpn_interface_handlers.go

// ============================================================================
// UNIFIED VPN CONNECTION HANDLERS - HTTP handlers for connection operations
// ============================================================================
// Reference: Unified_Architecture.md, Unified_Architecture_TODO.md
// Compliance: CLAUDE.md - Proper error handling, parameterized queries
// Architecture: Gateway handles HTTP, dispatches to protocol-specific logic
// ============================================================================

// HandleListUnifiedConnections handles GET /api/v1/vpn/connections
func (g *Gateway) HandleListUnifiedConnections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters into filter
	filter := UnifiedConnectionFilter{
		Page:     1,
		PageSize: 20,
	}

	if protocol := r.URL.Query().Get("protocol"); protocol != "" {
		filter.Protocol = &protocol
	}
	if interfaceID := r.URL.Query().Get("interface_id"); interfaceID != "" {
		if id, err := strconv.Atoi(interfaceID); err == nil {
			filter.InterfaceID = &id
		}
	}
	if agentID := r.URL.Query().Get("agent_id"); agentID != "" {
		filter.AgentID = &agentID
	}
	if isConnected := r.URL.Query().Get("is_connected"); isConnected != "" {
		connected := isConnected == "true"
		filter.IsConnected = &connected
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
		if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 {
			filter.PageSize = ps
		}
	}

	// Query repository
	result, err := g.unifiedVPNRepo.ListConnections(ctx, filter)
	if err != nil {
		logger.Error("HandleListUnifiedConnections: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to list connections", nil)
		return
	}

	// Enrich overlay_clients connections with MTU fragmentation warnings
	// Enrich overlay_clients connections with MTU fragmentation warnings (all protocols)
	if g.mtuFragHandler != nil {
		for i := range result.Connections {
			conn := &result.Connections[i]
			if conn.InterfaceRole != "overlay_clients" {
				continue
			}
			recommended := services.RecommendedMTUForProtocol(conn.InterfaceRole, conn.Protocol)
			if stats := g.mtuFragHandler.GetFragStats(conn.AgentID); stats != nil {
				// Find fragmentation evidence for this connection's protocol
				var fragEvidence *InterfaceFragStat
				hasEvidence := false

				// Direct match by kernel interface name (WireGuard)
				if ifStat, ok := stats.PerInterface[conn.InterfaceName]; ok {
					if ifStat.TxErrors > 0 || ifStat.TxDropped > 0 {
						fragEvidence = ifStat
						hasEvidence = true
					}
				}
				// OpenVPN: kernel uses tun* but DB uses ovnShield1 etc.
				if !hasEvidence && conn.Protocol == "openvpn" {
					for _, ifStat := range stats.PerInterface {
						if strings.HasPrefix(ifStat.InterfaceName, "tun") && (ifStat.TxErrors > 0 || ifStat.TxDropped > 0) {
							fragEvidence = ifStat
							hasEvidence = true
							break
						}
					}
				}
				// IPSec: xfrm has no kernel interface, use global IPFragFails
				if !hasEvidence && conn.Protocol == "ipsec" && stats.IPFragFails > 0 {
					hasEvidence = true
				}

				if hasEvidence {
					severity := "warning"
					mtu := 1420
					txDropped := int64(0)
					txErrors := int64(0)
					if fragEvidence != nil {
						mtu = fragEvidence.MTU
						txDropped = fragEvidence.TxDropped
						txErrors = fragEvidence.TxErrors
					}
					if mtu > 0 && mtu-recommended > 60 {
						severity = "critical"
					}
					conn.MtuWarning = map[string]interface{}{
						"severity":        severity,
						"interface_mtu":   mtu,
						"recommended_mtu": recommended,
						"tx_dropped":      txDropped,
						"tx_errors":       txErrors,
						"protocol":        conn.Protocol,
					}
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logger.Error("HandleListUnifiedConnections encode: %v", err)
	}
}

// HandleGetInterfaceConnections handles GET /api/v1/vpn/interfaces/{protocol}/{id}/connections
func (g *Gateway) HandleGetInterfaceConnections(w http.ResponseWriter, r *http.Request) {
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

	// Verify interface exists
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleGetInterfaceConnections get interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get interface", nil)
		return
	}
	if iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	// Get connections for this interface
	connections, err := g.unifiedVPNRepo.GetInterfaceConnections(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleGetInterfaceConnections: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connections", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"connections": connections,
		"total":       len(connections),
	}); err != nil {
		logger.Error("HandleGetInterfaceConnections encode: %v", err)
	}
}

// HandleGetUnifiedConnection handles GET /api/v1/vpn/connections/{protocol}/{id}
func (g *Gateway) HandleGetUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Validate protocol
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleGetUnifiedConnection: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}

	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(conn); err != nil {
		logger.Error("HandleGetUnifiedConnection encode: %v", err)
	}
}

// HandleCreateUnifiedConnection handles POST /api/v1/vpn/interfaces/{protocol}/{id}/connections
func (g *Gateway) HandleCreateUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	// Get interface to find agent_id
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, interfaceID)
	if err != nil {
		logger.Error("HandleCreateUnifiedConnection get interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get interface", nil)
		return
	}
	if iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	var req CreateUnifiedConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Basic validation
	if req.ConnectionName == "" {
		respondWithError(w, http.StatusBadRequest, "connection_name is required", nil)
		return
	}

	// Dispatch to protocol-specific handler
	switch protocol {
	case "wireguard":
		g.createWireGuardConnectionUnified(w, r, iface, req)
	case "openvpn":
		g.createOpenVPNConnectionUnified(w, r, iface, req)
	case "ipsec":
		respondWithError(w, http.StatusNotImplemented, "IPSec connections not yet implemented", nil)
	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
	}
}

// createWireGuardConnectionUnified creates a WireGuard peer
func (g *Gateway) createWireGuardConnectionUnified(w http.ResponseWriter, r *http.Request, iface *UnifiedVPNInterface, req CreateUnifiedConnectionRequest) {
	// WireGuard requires public_key for peers
	if req.PublicKey == nil || *req.PublicKey == "" {
		respondWithError(w, http.StatusBadRequest, "public_key is required for WireGuard peers", nil)
		return
	}

	cmdData := map[string]interface{}{
		"interface_name": iface.InterfaceName,
		"peer_name":      req.ConnectionName,
		"public_key":     *req.PublicKey,
	}

	if req.AllowedIPs != nil {
		cmdData["allowed_ips"] = *req.AllowedIPs
	}
	if req.Endpoint != nil {
		cmdData["endpoint"] = *req.Endpoint
	}
	if req.PersistentKeepalive != nil {
		cmdData["persistent_keepalive"] = *req.PersistentKeepalive
	}
	if req.RoutingProviderPeerID != nil {
		cmdData["routing_provider_peer_id"] = *req.RoutingProviderPeerID
	}
	if req.RoutingPolicy != nil {
		cmdData["routing_policy"] = *req.RoutingPolicy
	}

	// Add protocol-specific config
	if req.ProtocolConfig != nil {
		if psk, ok := req.ProtocolConfig["preshared_key"].(string); ok {
			cmdData["preshared_key"] = psk
		}
	}

	if err := g.sendUnifiedVPNCommand(iface.AgentID, "add_wireguard_peer", cmdData); err != nil {
		logger.Error("createWireGuardConnectionUnified sendCommand: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{
		"status":  "creating",
		"message": "Peer creation command sent to agent",
	}); err != nil {
		logger.Error("createWireGuardConnectionUnified encode: %v", err)
	}
}

// createOpenVPNConnectionUnified creates an OpenVPN client
func (g *Gateway) createOpenVPNConnectionUnified(w http.ResponseWriter, r *http.Request, iface *UnifiedVPNInterface, req CreateUnifiedConnectionRequest) {
	cmdData := map[string]interface{}{
		"interface_id":   iface.ID,
		"interface_name": iface.InterfaceName,
		"client_name":    req.ConnectionName,
	}

	if req.GenerateCertificate != nil && *req.GenerateCertificate {
		cmdData["generate_certificate"] = true
	}
	if req.RoutingProviderPeerID != nil {
		cmdData["routing_provider_peer_id"] = *req.RoutingProviderPeerID
	}
	if req.RoutingPolicy != nil {
		cmdData["routing_policy"] = *req.RoutingPolicy
	}

	// Add protocol-specific config
	if req.ProtocolConfig != nil {
		if staticIP, ok := req.ProtocolConfig["static_ip"].(string); ok {
			cmdData["static_ip"] = staticIP
		}
		if ccdConfig, ok := req.ProtocolConfig["ccd_config"].(string); ok {
			cmdData["ccd_config"] = ccdConfig
		}
	}

	if err := g.sendUnifiedVPNCommand(iface.AgentID, "openvpn_create_client", cmdData); err != nil {
		logger.Error("createOpenVPNConnectionUnified sendCommand: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{
		"status":  "creating",
		"message": "Client creation command sent to agent",
	}); err != nil {
		logger.Error("createOpenVPNConnectionUnified encode: %v", err)
	}
}

// HandleUpdateUnifiedConnection handles PUT /api/v1/vpn/connections/{protocol}/{id}
func (g *Gateway) HandleUpdateUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Get connection to find interface and agent
	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleUpdateUnifiedConnection get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	var req UpdateUnifiedConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Handle user_id assignment (DB-only, no agent command needed)
	if req.UserID != nil {
		tableName := ""
		idColumn := ""
		switch protocol {
		case "wireguard":
			tableName = "wireguard_peers"
			idColumn = "id"
		case "openvpn":
			tableName = "openvpn_clients"
			idColumn = "id"
		case "ipsec":
			tableName = "ipsec_connections"
			idColumn = "id"
		}
		if tableName != "" {
			userID := *req.UserID
			var dbErr error
			if userID == "" {
				dbErr = g.dbManager.GetDB().QueryRowContext(ctx,
					"UPDATE "+tableName+" SET user_id = NULL WHERE "+idColumn+" = $1 RETURNING "+idColumn, id).Err()
			} else {
				dbErr = g.dbManager.GetDB().QueryRowContext(ctx,
					"UPDATE "+tableName+" SET user_id = $1 WHERE "+idColumn+" = $2 RETURNING "+idColumn, userID, id).Err()
			}
			if dbErr != nil {
				logger.Error("HandleUpdateUnifiedConnection user_id update: %v", dbErr)
				respondWithError(w, http.StatusInternalServerError, "failed to update user assignment", nil)
				return
			}
			logger.Info("Updated %s connection %d user_id to %q", protocol, id, userID)
		}
	}

	// Check if there are protocol-specific fields to update (beyond user_id)
	hasProtocolFields := req.ConnectionName != nil || req.AllowedIPs != nil ||
		req.Endpoint != nil || req.PersistentKeepalive != nil ||
		req.RoutingProviderPeerID != nil || req.RoutingPolicy != nil ||
		req.ProtocolConfig != nil

	// Dispatch to protocol-specific update (skip if only user_id was changed)
	if hasProtocolFields {
		switch protocol {
		case "wireguard":
			cmdData := map[string]interface{}{
				"interface_name": conn.InterfaceName,
				"peer_id":        id,
			}
			if req.ConnectionName != nil {
				cmdData["peer_name"] = *req.ConnectionName
			}
			if req.AllowedIPs != nil {
				cmdData["allowed_ips"] = *req.AllowedIPs
			}
			if req.Endpoint != nil {
				cmdData["endpoint"] = *req.Endpoint
			}
			if req.PersistentKeepalive != nil {
				cmdData["persistent_keepalive"] = *req.PersistentKeepalive
			}
			if req.RoutingProviderPeerID != nil {
				cmdData["routing_provider_peer_id"] = *req.RoutingProviderPeerID
			}
			if req.RoutingPolicy != nil {
				cmdData["routing_policy"] = *req.RoutingPolicy
			}
			if req.ProtocolConfig != nil {
				for k, v := range req.ProtocolConfig {
					cmdData[k] = v
				}
			}

			if err := g.sendUnifiedVPNCommand(conn.AgentID, "peer.update", cmdData); err != nil {
				logger.Error("HandleUpdateUnifiedConnection sendCommand: %v", err)
				respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
				return
			}

		case "openvpn":
			cmdData := map[string]interface{}{
				"interface_id":   conn.InterfaceID,
				"interface_name": conn.InterfaceName,
				"client_id":      id,
			}
			if req.ConnectionName != nil {
				cmdData["client_name"] = *req.ConnectionName
			}
			if req.RoutingProviderPeerID != nil {
				cmdData["routing_provider_peer_id"] = *req.RoutingProviderPeerID
			}
			if req.RoutingPolicy != nil {
				cmdData["routing_policy"] = *req.RoutingPolicy
			}
			if req.ProtocolConfig != nil {
				for k, v := range req.ProtocolConfig {
					cmdData[k] = v
				}
			}

			if err := g.sendUnifiedVPNCommand(conn.AgentID, "openvpn_update_client_ccd", cmdData); err != nil {
				logger.Error("HandleUpdateUnifiedConnection sendCommand: %v", err)
				respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
				return
			}

		case "ipsec":
			// IPSec connections are managed via swanctl; user_id is DB-only
			logger.Info("IPSec connection %d updated (DB fields only)", id)

		default:
			respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
			return
		}
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "updating"}); err != nil {
		logger.Error("HandleUpdateUnifiedConnection encode: %v", err)
	}
}

// HandleDeleteUnifiedConnection handles DELETE /api/v1/vpn/connections/{protocol}/{id}
func (g *Gateway) HandleDeleteUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Get connection to find interface and agent
	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleDeleteUnifiedConnection get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	// Twin-clone guard: managed digital-twin clones are read-only.
	// Per-protocol single-delete handlers (HandleDeleteIPSecConnection,
	// HandleDeletePeer, HandleDeleteOpenVPNClient) all enforce this; this
	// unified route bypassed the check and let clone connections be
	// deleted without unlinking the twin.
	if !g.enforceNotManagedTwinClone(ctx, w, protocol, conn.InterfaceID) {
		return
	}

	// Dispatch to protocol-specific delete
	switch protocol {
	case "wireguard":
		// obfuscation_enabled selects the AWG conf dir + tool on the agent
		// (issue #10) so the peer is removed from the obfuscated interface's
		// real config, not the vanilla /etc/wireguard/ path.
		obfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, conn.InterfaceID)
		cmdData := map[string]interface{}{
			"interface_name":      conn.InterfaceName,
			"peer_id":             id,
			"obfuscation_enabled": obfEnabled,
		}
		if conn.Identifier != nil {
			cmdData["public_key"] = *conn.Identifier
		}

		if err := g.sendUnifiedVPNCommand(conn.AgentID, "remove_wireguard_peer", cmdData); err != nil {
			logger.Error("HandleDeleteUnifiedConnection sendCommand: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
			return
		}

	case "openvpn":
		cmdData := map[string]interface{}{
			"interface_id":   conn.InterfaceID,
			"interface_name": conn.InterfaceName,
			"client_id":      id,
			"client_name":    conn.ConnectionName,
		}

		if err := g.sendUnifiedVPNCommand(conn.AgentID, "openvpn_delete_client", cmdData); err != nil {
			logger.Error("HandleDeleteUnifiedConnection sendCommand: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
			return
		}

		// The agent deletes the .ovpn / CCD files but does NOT touch the
		// DB. Without this row delete the client survives and re-appears
		// on the next list fetch — the "delete does nothing" symptom.
		// Same pattern as the ipsec branch below.
		ovRepo := repository.NewOpenVPNSQL(g.dbManager.GetDB())
		_ = ovRepo.DeleteClientRoutingRules(ctx, id)
		if dbErr := ovRepo.DeleteClient(ctx, id); dbErr != nil {
			logger.Error("HandleDeleteUnifiedConnection DB delete (openvpn): %v", dbErr)
		}

	case "ipsec":
		// Agent's ipsecRemoveConnectionCommand at cmd/agent/ipsec_commands.go:901
		// requires interface_name + child_name (NOT connection_id).
		// child_name in swanctl.conf is what we store as connection_name
		// in the DB — it's the per-child-SA identifier inside the IKE
		// SA tunnel. v0.8.1.163's first cut sent connection_id and the
		// agent rejected with "interface_name and child_name are
		// required" (HTTP 500: "failed to send command to agent" in
		// the user's console).
		cmdData := map[string]interface{}{
			"interface_name": conn.InterfaceName,
			"child_name":     conn.ConnectionName,
		}

		if err := g.sendUnifiedVPNCommand(conn.AgentID, "ipsec_remove_connection", cmdData); err != nil {
			logger.Error("HandleDeleteUnifiedConnection sendCommand: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
			return
		}

		// Backend agent only tears down the SA — does NOT delete the
		// row from the ipsec_connections table. Without this DB cleanup
		// the just-deleted connection re-appears on the next list
		// fetch (the unified view query reads from ipsec_connections
		// directly). Mirror what the OpenVPN delete chain does:
		// the agent deletes the .ovpn file and the gateway side handles
		// the DB row in a separate path. For IPSec we have no such
		// secondary path, so do the row delete here, atomically with
		// the agent dispatch.
		if dbErr := repository.NewIPSecSQL(g.dbManager.GetDB()).DeleteConnection(ctx, id); dbErr != nil {
			logger.Error("HandleDeleteUnifiedConnection DB delete (ipsec): %v", dbErr)
			// Don't 500 — the SA is already torn down on the agent.
			// The orphaned DB row is a separate cleanup concern.
		}

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "deleting"}); err != nil {
		logger.Error("HandleDeleteUnifiedConnection encode: %v", err)
	}
}

// HandleBulkDeleteUnifiedConnections handles POST /api/v1/vpn/connections/bulk-delete
// Deletes multiple connections across protocols. Orphaned connections (not in config file)
// are deleted directly from DB without contacting the agent.
//
// Request: {"connection_ids": [{"protocol": "wireguard", "id": 123}, ...]}
// Response: {"total": 5, "success": 4, "failed": 1, "results": [...]}
func (g *Gateway) HandleBulkDeleteUnifiedConnections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		ConnectionIDs []struct {
			Protocol string `json:"protocol"`
			ID       int    `json:"id"`
		} `json:"connection_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if len(req.ConnectionIDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "no connections specified", nil)
		return
	}
	if len(req.ConnectionIDs) > 500 {
		respondWithError(w, http.StatusBadRequest, "maximum 500 connections per batch", nil)
		return
	}

	type result struct {
		Protocol string `json:"protocol"`
		ID       int    `json:"id"`
		Success  bool   `json:"success"`
		Error    string `json:"error,omitempty"`
		Method   string `json:"method,omitempty"` // "agent" or "db_direct" (orphan)
	}

	results := make([]result, 0, len(req.ConnectionIDs))
	successCount := 0

	for _, connRef := range req.ConnectionIDs {
		conn, err := g.unifiedVPNRepo.GetConnection(ctx, connRef.Protocol, connRef.ID)
		if err != nil || conn == nil {
			results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: false, Error: "not found"})
			continue
		}

		// Twin-clone guard: managed digital-twin clones are read-only.
		// Per-protocol single-delete handlers all call enforceNotManagedTwinClone
		// before touching the row; this bulk path bypassed that check and
		// silently let a clone's connections be deleted without unlinking
		// the twin first. Use the lower-level isManagedTwinClone() so we
		// can record a per-row failure instead of writing a single 409
		// response that would abort the whole batch.
		if conn.InterfaceID != 0 && isManagedTwinClone(ctx, g.dbManager.GetDB(), connRef.Protocol, conn.InterfaceID) {
			results = append(results, result{
				Protocol: connRef.Protocol, ID: connRef.ID, Success: false,
				Error: "managed digital-twin clone is read-only — unlink the twin or edit the source interface",
			})
			continue
		}

		// Check if connection is an orphan (not in config file on agent).
		// Orphaned connections can be deleted directly from DB without agent.
		// WireGuard: in_config_file column. OpenVPN: certificate_revoked or missing CCD.
		// IPSec: connections are always agent-managed (no orphan detection yet).
		isOrphan := false
		if connRef.Protocol == "wireguard" {
			var inConfig bool
			_ = g.dbManager.GetDB().QueryRowContext(ctx,
				"SELECT COALESCE(in_config_file, false) FROM wireguard_peers WHERE id = $1",
				connRef.ID).Scan(&inConfig)
			isOrphan = !inConfig
		} else if connRef.Protocol == "openvpn" {
			var revoked bool
			_ = g.dbManager.GetDB().QueryRowContext(ctx,
				"SELECT COALESCE(certificate_revoked, false) FROM openvpn_clients WHERE id = $1",
				connRef.ID).Scan(&revoked)
			// Revoked clients can be safely deleted from DB (cert already invalidated)
			isOrphan = revoked
		}

		if isOrphan {
			// Direct DB delete — no agent needed
			deleteTable := "wireguard_peers"
			if connRef.Protocol == "openvpn" {
				deleteTable = "openvpn_clients"
			}
			_, dbErr := g.dbManager.GetDB().ExecContext(ctx,
				fmt.Sprintf("DELETE FROM %s WHERE id = $1", deleteTable), connRef.ID)
			if dbErr != nil {
				results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: false, Error: dbErr.Error(), Method: "db_direct"})
			} else {
				results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: true, Method: "db_direct"})
				successCount++
			}
			continue
		}

		// Send delete to agent
		var cmdErr error
		switch connRef.Protocol {
		case "wireguard":
			// obfuscation_enabled selects the AWG conf dir + tool on the
			// agent (issue #10) for obfuscated interfaces.
			obfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, conn.InterfaceID)
			cmdData := map[string]interface{}{
				"interface_name":      conn.InterfaceName,
				"peer_id":             connRef.ID,
				"obfuscation_enabled": obfEnabled,
			}
			if conn.Identifier != nil {
				cmdData["public_key"] = *conn.Identifier
			}
			cmdErr = g.sendUnifiedVPNCommand(conn.AgentID, "remove_wireguard_peer", cmdData)

		case "openvpn":
			cmdData := map[string]interface{}{
				"interface_id":   conn.InterfaceID,
				"interface_name": conn.InterfaceName,
				"client_id":      connRef.ID,
				"client_name":    conn.ConnectionName,
			}
			cmdErr = g.sendUnifiedVPNCommand(conn.AgentID, "openvpn_delete_client", cmdData)
			// Agent deletes the .ovpn/CCD files only — remove the DB row
			// here too, same as the ipsec branch.
			if cmdErr == nil {
				ovRepo := repository.NewOpenVPNSQL(g.dbManager.GetDB())
				_ = ovRepo.DeleteClientRoutingRules(ctx, connRef.ID)
				if dbErr := ovRepo.DeleteClient(ctx, connRef.ID); dbErr != nil {
					logger.Error("HandleBulkDeleteUnifiedConnections DB delete (openvpn): %v", dbErr)
				}
			}

		case "ipsec":
			// Agent expects interface_name + child_name; child_name maps
			// to the swanctl child SA identifier which we store as
			// connection_name in the DB. See HandleDeleteUnifiedConnection's
			// ipsec branch for the full rationale.
			cmdData := map[string]interface{}{
				"interface_name": conn.InterfaceName,
				"child_name":     conn.ConnectionName,
			}
			cmdErr = g.sendUnifiedVPNCommand(conn.AgentID, "ipsec_remove_connection", cmdData)
			// Best-effort row delete after agent SA-teardown — same
			// reason as in single-delete: agent doesn't manage the DB row.
			if cmdErr == nil {
				if dbErr := repository.NewIPSecSQL(g.dbManager.GetDB()).DeleteConnection(ctx, connRef.ID); dbErr != nil {
					logger.Error("HandleBulkDeleteUnifiedConnections DB delete (ipsec): %v", dbErr)
				}
			}

		default:
			results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: false, Error: "unsupported protocol"})
			continue
		}

		if cmdErr != nil {
			results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: false, Error: cmdErr.Error(), Method: "agent"})
		} else {
			results = append(results, result{Protocol: connRef.Protocol, ID: connRef.ID, Success: true, Method: "agent"})
			successCount++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"total":   len(req.ConnectionIDs),
		"success": successCount,
		"failed":  len(req.ConnectionIDs) - successCount,
		"results": results,
	})
}

// HandleDisconnectUnifiedConnection handles POST /api/v1/vpn/connections/{protocol}/{id}/disconnect
// Note: Only applicable to OpenVPN clients. WireGuard peers cannot be forcibly disconnected.
func (g *Gateway) HandleDisconnectUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Get connection
	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleDisconnectUnifiedConnection get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	// Only OpenVPN supports active disconnection
	switch protocol {
	case "wireguard":
		// WireGuard peers cannot be disconnected - they are stateless
		respondWithError(w, http.StatusBadRequest, "WireGuard peers cannot be forcibly disconnected", nil)
		return

	case "openvpn":
		if !conn.IsConnected {
			respondWithError(w, http.StatusBadRequest, "client is not connected", nil)
			return
		}

		cmdData := map[string]interface{}{
			"interface_name": conn.InterfaceName,
			"client_id":      id,
		}
		if conn.CertificateCN != nil {
			cmdData["common_name"] = *conn.CertificateCN
		}

		if err := g.sendUnifiedVPNCommand(conn.AgentID, "openvpn_disconnect_client", cmdData); err != nil {
			logger.Error("HandleDisconnectUnifiedConnection sendCommand: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
			return
		}

	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "disconnecting"}); err != nil {
		logger.Error("HandleDisconnectUnifiedConnection encode: %v", err)
	}
}

// HandleDownloadUnifiedConnectionConfig handles GET /api/v1/vpn/connections/{protocol}/{id}/config
func (g *Gateway) HandleDownloadUnifiedConnectionConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Get connection
	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleDownloadUnifiedConnectionConfig get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	// Dispatch to protocol-specific config generation
	switch protocol {
	case "wireguard":
		g.downloadWireGuardPeerConfig(w, r, conn)
	case "openvpn":
		g.downloadOpenVPNClientConfig(w, r, conn)
	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
	}
}

// downloadWireGuardPeerConfig generates and returns WireGuard peer configuration
func (g *Gateway) downloadWireGuardPeerConfig(w http.ResponseWriter, r *http.Request, conn *UnifiedVPNConnection) {
	ctx := r.Context()

	// Get the interface for this connection
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, "wireguard", conn.InterfaceID)
	if err != nil || iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	// Build WireGuard client config
	var config string
	config += "[Interface]\n"

	// Client needs their own private key - we only have public key stored
	// The actual private key must be generated client-side or retrieved from secure storage
	config += "# PrivateKey = <CLIENT_PRIVATE_KEY>\n"

	// Only include Address if peer has a tunnel IP
	// For routers, AssignedNetworks may contain the network behind the peer, not a tunnel IP
	// Check if it's a host address (/32 or /128) before including
	if conn.AssignedNetworks != nil && *conn.AssignedNetworks != "" {
		networks := *conn.AssignedNetworks
		// Only include if it looks like a host address (contains /32 or /128)
		if strings.Contains(networks, "/32") || strings.Contains(networks, "/128") {
			config += fmt.Sprintf("Address = %s\n", networks)
		}
	}

	// Get interface DNS if available
	if iface.DNSServers != nil && *iface.DNSServers != "" {
		config += fmt.Sprintf("DNS = %s\n", *iface.DNSServers)
	}

	config += "\n[Peer]\n"

	// Server public key
	if iface.PublicKey != nil && *iface.PublicKey != "" {
		config += fmt.Sprintf("PublicKey = %s\n", *iface.PublicKey)
	}

	// AllowedIPs: base = the peer's server_networks (split tunnel) or full
	// tunnel, then subtract excluded networks -- the same computation the admin
	// download path uses, so this endpoint no longer ships full-tunnel and
	// leaks the client's excluded/local networks through the VPN.
	baseAllowedIPs := "0.0.0.0/0, ::/0"
	if conn.ServerNetworks != nil && *conn.ServerNetworks != "" {
		baseAllowedIPs = *conn.ServerNetworks
	}
	allowedIPs := g.computeWGAllowedIPsWithExclusions(ctx, fmt.Sprintf("%d", conn.ID), conn.PeerType, baseAllowedIPs)
	config += fmt.Sprintf("AllowedIPs = %s\n", allowedIPs)

	// Server endpoint (needs to be constructed)
	config += fmt.Sprintf("# Endpoint = <SERVER_IP>:%d\n", iface.ListenPort)

	if conn.PersistentKeepalive != nil && *conn.PersistentKeepalive > 0 {
		config += fmt.Sprintf("PersistentKeepalive = %d\n", *conn.PersistentKeepalive)
	}

	// Set response headers for file download
	filename := fmt.Sprintf("%s.conf", conn.ConnectionName)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(config)))

	if _, err := w.Write([]byte(config)); err != nil {
		logger.Error("downloadWireGuardPeerConfig write: %v", err)
	}
}

// downloadOpenVPNClientConfig retrieves OpenVPN client configuration (.ovpn)
func (g *Gateway) downloadOpenVPNClientConfig(w http.ResponseWriter, r *http.Request, conn *UnifiedVPNConnection) {
	// For OpenVPN, we need to request the config from the agent
	// as it contains certificates and keys stored on the agent

	cmdData := map[string]interface{}{
		"interface_id":   conn.InterfaceID,
		"interface_name": conn.InterfaceName,
		"client_id":      conn.ID,
		"client_name":    conn.ConnectionName,
	}
	if conn.CertificateCN != nil {
		cmdData["common_name"] = *conn.CertificateCN
	}

	// Since we need a synchronous response for config download,
	// we use a different approach - check if config exists in database
	// For now, return a placeholder indicating the config must be generated

	config := fmt.Sprintf(`# OpenVPN Client Configuration for %s
# This configuration must be generated via the OpenVPN management interface
# Use the OpenVPN-specific API to generate and download the complete .ovpn file

client
dev tun
proto udp
# remote <SERVER_IP> <PORT>
resolv-retry infinite
nobind
persist-key
persist-tun

# Certificates and keys must be embedded or referenced
# <ca>
# </ca>
# <cert>
# </cert>
# <key>
# </key>
`, conn.ConnectionName)

	// Set response headers for file download
	filename := fmt.Sprintf("%s.ovpn", conn.ConnectionName)
	w.Header().Set("Content-Type", "application/x-openvpn-profile")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(config)))

	if _, err := w.Write([]byte(config)); err != nil {
		logger.Error("downloadOpenVPNClientConfig write: %v", err)
	}
}
