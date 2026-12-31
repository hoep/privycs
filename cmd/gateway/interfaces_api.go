package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/logger"
)

// NOTE: Type definitions have been moved to interfaces_types.go for Clean Architecture compliance

// HandleGetInterfaces returns list of all interfaces with optional filtering

func (g *Gateway) HandleGetInterfaces(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters for filtering
	agentID := r.URL.Query().Get("agent_id")
	interfaceType := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")

	// obfuscation_enabled + obfuscation_config are required by the peer-
	// create modals so they can show the per-peer Jc/Jmin/Jmax override
	// section ONLY for AmneziaWG parent interfaces. Without these the
	// modal sees undefined and either hides the section unconditionally
	// (vanilla-WG fallback) or — worse — shows it on every interface
	// regardless of variant.
	query := `
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode, i.listen_port,
			i.public_key, i.address, i.dns, i.mtu, i.pre_up, i.post_up,
			i.pre_down, i.post_down, i.config_file_path,
			-- Dynamic status for overlay_providers: active if any exit points exist
			CASE
				WHEN i.interface_role = 'overlay_providers' THEN
					CASE
						WHEN EXISTS (
							SELECT 1 FROM wireguard_peers wp
							WHERE wp.interface_id = i.id
							AND wp.network_namespace IS NOT NULL
							AND wp.network_namespace != ''
						) THEN 'active'
						ELSE 'inactive'
					END
				ELSE i.status
			END as status,
			i.created_at, i.updated_at,
			i.overlay_provider_interface_id, i.overlay_routing_policy,
			COALESCE(i.autostart, false) as autostart,
			COALESCE(i.systemd_enabled, false) as systemd_enabled,
			COALESCE(i.obfuscation_enabled, false) as obfuscation_enabled,
			i.obfuscation_config,
			COUNT(p.id) as peer_count,
			COUNT(CASE WHEN p.is_connected = true THEN 1 END) as connected_peers
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
	`

	conditions := []string{}
	args := []interface{}{}
	argPos := 1

	if agentID != "" {
		conditions = append(conditions, fmt.Sprintf("i.agent_id = $%d", argPos))
		args = append(args, agentID)
		argPos++
	}

	if interfaceType != "" {
		conditions = append(conditions, fmt.Sprintf("i.interface_type = $%d", argPos))
		args = append(args, interfaceType)
		argPos++
	}

	if status != "" {
		conditions = append(conditions, fmt.Sprintf("i.status = $%d", argPos))
		args = append(args, status)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " GROUP BY i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode, i.listen_port, i.public_key, i.address, i.dns, i.mtu, i.pre_up, i.post_up, i.pre_down, i.post_down, i.config_file_path, i.status, i.created_at, i.updated_at, i.overlay_provider_interface_id, i.overlay_routing_policy, i.autostart, i.systemd_enabled, i.obfuscation_enabled, i.obfuscation_config"
	query += " ORDER BY i.agent_id, i.interface_name"

	rows, err := g.dbManager.GetDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		logger.Error("Failed to query interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interfaces", nil)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	interfaces := []InterfaceResponse{}
	rowCount := 0
	for rows.Next() {
		rowCount++
		var iface InterfaceResponse
		var addressStr, dnsStr sql.NullString
		var interfaceRole, interfaceMode sql.NullString
		// Use NullString for nullable columns (pre_up, post_up, pre_down, post_down, config_file_path)
		var preUp, postUp, preDown, postDown, configFilePath sql.NullString
		var overlayProviderInterfaceID sql.NullInt64
		var overlayRoutingPolicy sql.NullString
		var obfuscationConfigJSON []byte

		err := rows.Scan(
			&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &interfaceRole, &interfaceMode,
			&iface.ListenPort, &iface.PublicKey, &addressStr, &dnsStr, &iface.MTU,
			&preUp, &postUp, &preDown, &postDown,
			&configFilePath, &iface.Status, &iface.CreatedAt, &iface.UpdatedAt,
			&overlayProviderInterfaceID, &overlayRoutingPolicy,
			&iface.Autostart, &iface.SystemdEnabled,
			&iface.ObfuscationEnabled, &obfuscationConfigJSON,
			&iface.PeerCount, &iface.ConnectedPeers,
		)
		if len(obfuscationConfigJSON) > 0 {
			var obfCfg entities.AWGObfuscationConfig
			if jErr := json.Unmarshal(obfuscationConfigJSON, &obfCfg); jErr == nil {
				iface.ObfuscationConfig = &obfCfg
			}
		}
		if err != nil {
			logger.Error("Failed to scan interface row %d: %v", rowCount, err)
			continue
		}

		// Parse comma-separated addresses and DNS
		if addressStr.Valid && addressStr.String != "" {
			iface.Address = strings.Split(addressStr.String, ",")
		} else {
			iface.Address = []string{}
		}

		if dnsStr.Valid && dnsStr.String != "" {
			iface.DNS = strings.Split(dnsStr.String, ",")
		} else {
			iface.DNS = []string{}
		}

		// Use role and mode from database (populated by Agent via WebSocket)
		iface.InterfaceRole = interfaceRole.String
		iface.InterfaceMode = interfaceMode.String

		// Convert NullString to string (empty if NULL)
		iface.PreUp = preUp.String
		iface.PostUp = postUp.String
		iface.PreDown = preDown.String
		iface.PostDown = postDown.String
		iface.ConfigFilePath = configFilePath.String

		// Overlay provider configuration
		if overlayProviderInterfaceID.Valid {
			id := int(overlayProviderInterfaceID.Int64)
			iface.OverlayProviderInterfaceID = &id
		}
		iface.OverlayRoutingPolicy = overlayRoutingPolicy.String

		// Detect NAT config from PostUp commands (same as single-interface handler)
		if postUp.Valid && postUp.String != "" {
			natService := NewNATPreservationService()
			postUpCmds := strings.Split(postUp.String, "\n")
			det := natService.DetectNATFromPostUp(postUpCmds)
			iface.NATConfig = &NATConfigResponse{
				EnableIPv4NAT:     det.HasIPv4NAT,
				EnableIPv6NAT:     det.HasIPv6NAT,
				ExternalInterface: det.ExternalInterface,
			}
		}

		interfaces = append(interfaces, iface)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interfaces", nil)
		return
	}

	// Return array directly for frontend compatibility (v0.7.2.118 format)
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, interfaces)
}

// HandleGetInterface returns single interface with peers
func (g *Gateway) HandleGetInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get interface details including advanced options (fw_mark, routing_table, description)
	query := `
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode,
			i.listen_port, i.public_key, i.address, i.dns, i.mtu, i.pre_up, i.post_up,
			i.pre_down, i.post_down, i.config_file_path,
			-- Dynamic status for overlay_providers: active if any exit points exist
			CASE
				WHEN i.interface_role = 'overlay_providers' THEN
					CASE
						WHEN EXISTS (
							SELECT 1 FROM wireguard_peers wp
							WHERE wp.interface_id = i.id
							AND wp.network_namespace IS NOT NULL
							AND wp.network_namespace != ''
						) THEN 'active'
						ELSE 'inactive'
					END
				ELSE i.status
			END as status,
			i.created_at, i.updated_at,
			i.overlay_provider_interface_id, i.overlay_routing_policy,
			COALESCE(i.autostart, false) as autostart,
			COALESCE(i.systemd_enabled, false) as systemd_enabled,
			COALESCE(i.fw_mark, 0) as fw_mark,
			COALESCE(i.routing_table, 'auto') as routing_table,
			COALESCE(i.description, '') as description,
			COUNT(p.id) as peer_count,
			COUNT(CASE WHEN p.is_connected = true THEN 1 END) as connected_peers
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
		WHERE i.id = $1
		GROUP BY i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode,
			i.listen_port, i.public_key, i.address, i.dns, i.mtu, i.pre_up, i.post_up,
			i.pre_down, i.post_down, i.config_file_path, i.status,
			i.created_at, i.updated_at, i.overlay_provider_interface_id, i.overlay_routing_policy,
			i.autostart, i.systemd_enabled, i.fw_mark, i.routing_table, i.description
	`

	var iface InterfaceResponse
	var addressStr, dnsStr sql.NullString
	var interfaceRole, interfaceMode sql.NullString
	var overlayProviderInterfaceID sql.NullInt64
	var overlayRoutingPolicy sql.NullString
	var preUp, postUp, preDown, postDown, configFilePath sql.NullString

	err := g.dbManager.GetDB().QueryRowContext(r.Context(), query, interfaceID).Scan(
		&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType,
		&interfaceRole, &interfaceMode,
		&iface.ListenPort, &iface.PublicKey, &addressStr, &dnsStr, &iface.MTU,
		&preUp, &postUp, &preDown, &postDown,
		&configFilePath, &iface.Status, &iface.CreatedAt, &iface.UpdatedAt,
		&overlayProviderInterfaceID, &overlayRoutingPolicy,
		&iface.Autostart, &iface.SystemdEnabled,
		&iface.FwMark, &iface.Table, &iface.Description,
		&iface.PeerCount, &iface.ConnectedPeers,
	)

	// Set interface role and mode from nullable values
	// Set nullable string fields
	iface.PreUp = preUp.String
	iface.PostUp = postUp.String
	iface.PreDown = preDown.String
	iface.PostDown = postDown.String
	iface.ConfigFilePath = configFilePath.String

	if interfaceRole.Valid {
		iface.InterfaceRole = interfaceRole.String
	}
	if interfaceMode.Valid {
		iface.InterfaceMode = interfaceMode.String
	}
	if overlayProviderInterfaceID.Valid {
		id := int(overlayProviderInterfaceID.Int64)
		iface.OverlayProviderInterfaceID = &id
	}
	if overlayRoutingPolicy.Valid {
		iface.OverlayRoutingPolicy = overlayRoutingPolicy.String
	}

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	if err != nil {
		logger.Error("Failed to query interface %s: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to retrieve interface: %v", err), nil)
		return
	}

	// Parse addresses and DNS
	if addressStr.Valid && addressStr.String != "" {
		iface.Address = strings.Split(addressStr.String, ",")
	} else {
		iface.Address = []string{}
	}

	if dnsStr.Valid && dnsStr.String != "" {
		iface.DNS = strings.Split(dnsStr.String, ",")
	} else {
		iface.DNS = []string{}
	}

	// Detect NAT configuration from PostUp commands.
	// NAT state is not stored in DB — it is derived from the actual PostUp rules
	// that the agent writes to the config file. This ensures the UI always shows
	// the real running state, not a stale DB value.
	if postUp.Valid && postUp.String != "" {
		natService := NewNATPreservationService()
		postUpCommands := strings.Split(postUp.String, "\n")
		detection := natService.DetectNATFromPostUp(postUpCommands)
		iface.NATConfig = &NATConfigResponse{
			EnableIPv4NAT:     detection.HasIPv4NAT,
			EnableIPv6NAT:     detection.HasIPv6NAT,
			ExternalInterface: detection.ExternalInterface,
		}
	}

	// Get peers for this interface with latest traffic metrics
	peersQuery := `
		SELECT
			p.id, p.public_key, p.peer_name, p.endpoint,
			COALESCE(tm.connected_ip, p.connected_ip) as connected_ip,
			p.allowed_ips,
			p.persistent_keepalive, p.peer_type,
			COALESCE(tm.last_handshake, p.last_handshake) as last_handshake,
			COALESCE(tm.rx_bytes, p.rx_bytes) as rx_bytes,
			COALESCE(tm.tx_bytes, p.tx_bytes) as tx_bytes,
			COALESCE(tm.is_connected, false) as is_connected,
			p.latency_ms
		FROM wireguard_peers p
		LEFT JOIN LATERAL (
			SELECT connected_ip, last_handshake, rx_bytes, tx_bytes, is_connected
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = $2
			  AND ptm.interface_name = $3
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC
			LIMIT 1
		) tm ON true
		WHERE p.interface_id = $1
		ORDER BY p.peer_name, p.public_key
	`

	peerRows, err := g.dbManager.GetDB().QueryContext(r.Context(), peersQuery, interfaceID, iface.AgentID, iface.InterfaceName)
	if err != nil {
		logger.Error("Failed to query peers: %v", err)
	} else {
		defer func() {
			_ = peerRows.Close()
		}()

		peers := []PeerResponse{}
		for peerRows.Next() {
			var peer PeerResponse
			var allowedIPsStr sql.NullString

			err := peerRows.Scan(
				&peer.ID, &peer.PublicKey, &peer.PeerName, &peer.Endpoint,
				&peer.ConnectedIP, &allowedIPsStr, &peer.PersistentKeepalive,
				&peer.PeerType, &peer.LastHandshake, &peer.RxBytes, &peer.TxBytes,
				&peer.IsConnected, &peer.LatencyMs,
			)
			if err != nil {
				logger.Error("Failed to scan peer: %v", err)
				continue
			}

			if allowedIPsStr.Valid && allowedIPsStr.String != "" {
				peer.AllowedIPs = strings.Split(allowedIPsStr.String, ",")
			} else {
				peer.AllowedIPs = []string{}
			}

			peers = append(peers, peer)
		}
		iface.Peers = peers
	}
	if err == nil {
		err = peerRows.Err()
	}
	if err != nil {
		logger.Error("Failed to load the peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the peers", nil)
		return
	}

	// Get statistics from metrics table
	statsQuery := `
		SELECT
			COALESCE(SUM(rx_bytes), 0) as total_rx,
			COALESCE(SUM(tx_bytes), 0) as total_tx,
			COALESCE(AVG(latency_ms), 0) as avg_latency
		FROM wireguard_metrics_timeseries
		WHERE agent_id = $1 AND interface_name = $2
		AND time > NOW() - INTERVAL '1 hour'
	`

	var stats InterfaceStatistics
	err = g.dbManager.GetDB().QueryRowContext(r.Context(), statsQuery, iface.AgentID, iface.InterfaceName).Scan(
		&stats.TotalRxBytes, &stats.TotalTxBytes, &stats.AvgLatencyMs,
	)
	if err == nil {
		iface.Statistics = &stats
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, iface)
}

// HandleCreateInterface creates new interface via agent command
func (g *Gateway) HandleCreateInterface(w http.ResponseWriter, r *http.Request) {
	var req InterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Log incoming request for debugging
	logger.Info("CreateInterface request: agent=%s, name=%s, role=%s, mode=%s, addresses=%v, dns=%v",
		req.AgentID, req.InterfaceName, req.InterfaceRole, req.InterfaceMode, req.Address, req.DNS)

	// Validate required fields
	if ve := services.ValidateWGInterfaceCreate(req.AgentID, req.InterfaceName, len(req.Address)); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}
	if err := validateWireGuardConfigValues(req.ListenPort, req.MTU, req.DNS); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	// AmneziaWG parameters are checked before the agent builds the
	// interface; the check used to run after it, leaving a running
	// interface on the site without a row when the values were invalid.
	if _, err := serializeObfuscationConfig(req.ObfuscationEnabled, req.ObfuscationConfig); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if rejectTakenInterfaceName(w, r, g.dbManager.GetDB(), req.InterfaceName, "", 0) {
		return
	}
	// Without the kernel module the site wrote the config, failed to start it
	// and left the file behind.
	if req.ObfuscationEnabled && req.InterfaceRole != "overlay_providers" {
		caps, err := repository.NewAgentSQL(g.dbManager.GetDB()).ListAgentCapabilities(r.Context(), []string{req.AgentID})
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to read the capabilities of the site", err)
			return
		}
		if !caps[req.AgentID].AWGCapable {
			respondWithError(w, http.StatusConflict, "AmneziaWG is not available on this site; install its kernel module first", nil)
			return
		}
	}

	// Validate Role+Mode combination (NEW: v0.7.1.2 compliance)
	if statusCode, errMsg := validateRoleModeCombination(req); statusCode != 0 {
		logger.Error("Role+Mode validation failed: %s", errMsg)
		respondWithError(w, statusCode, errMsg, nil)
		return
	}

	// Cross-protocol subnet overlap + local-interface overlap check.
	// WireGuard accepts multiple address CIDRs per interface; check each
	// one against all existing interfaces on this agent (WG, OpenVPN, IPSec)
	// and against the gateway's own interface addresses.
	for _, addr := range req.Address {
		if err := g.validateSubnetAvailable(r.Context(), req.AgentID, "wireguard", 0, addr); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
		if err := g.validateSubnetNotLocalForAgent(r.Context(), req.AgentID, addr); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// Cross-protocol port collision check. WG and OpenVPN can both bind a
	// UDP port on the same agent — second one fails at bind() and the
	// orphan DB row sticks around. validatePortAvailable scans all three
	// protocol tables for this agent and returns a clear 409 message.
	if req.ListenPort > 0 {
		if err := g.validatePortAvailable(r.Context(), req.AgentID, "wireguard", 0, req.ListenPort); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// overlay_clients role MUST link to a provider interface. Without the
	// link the interface comes up as plain WG with no upstream routing;
	// the goroutine that runs AutoCreateShieldProviderLink at the bottom
	// of this handler also short-circuits on nil. Reject up front so the
	// operator knows what's missing rather than ending up with an orphan.
	if req.InterfaceRole == "overlay_clients" && req.OverlayProviderInterfaceID == nil {
		respondWithError(w, http.StatusBadRequest,
			"overlay_clients interfaces require overlay_provider_interface_id — select a provider interface in the wizard's overlay configuration", nil)
		return
	}

	// Set defaults
	req.MTU = services.DefaultWGInterfaceMTU(req.MTU)

	// Generate keypair if not provided
	if req.PrivateKey == "" {
		privateKey, err := generateWireGuardPrivateKey()
		if err != nil {
			logger.Error("Failed to generate private key: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to generate private key", nil)
			return
		}
		publicKey, err := deriveWireGuardPublicKey(privateKey)
		if err != nil {
			logger.Error("Failed to derive public key: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to derive public key", nil)
			return
		}
		req.PrivateKey = privateKey
		req.PublicKey = publicKey
		logger.Info("Generated new keypair for interface %s", req.InterfaceName)
	}

	// Build WireGuard config content with Role+Mode awareness
	configContent, err := g.buildWireGuardConfigWithRoleMode(r.Context(), req)
	if err != nil {
		logger.Error("Failed to build WireGuard config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate interface configuration", err)
		return
	}

	// For overlay_providers interfaces: skip wg-quick up on agent.
	// Overlay provider interfaces are virtual — they exist in the DB as containers
	// for VPN exit point peers. The actual tunnel setup happens via overlay_config_sync
	// which creates network namespaces per peer. Running wg-quick would fail or
	// create an unwanted interface on the host.
	if req.InterfaceRole != "overlay_providers" {
		// Send command to agent to create and start the interface
		agent := g.GetAgentByID(req.AgentID)
		if agent == nil {
			respondSiteOffline(w)
			return
		}

		commandMsg := GatewayMessage{
			Type:      "command",
			AgentID:   req.AgentID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command": "update_wireguard_config",
				"arguments": map[string]interface{}{
					"interface": req.InterfaceName,
					"config":    configContent,
					// AmneziaWG: tells the agent which variant to apply.
					// True → /etc/amnezia/amneziawg/<name>.conf + awg-quick@.
					// False → /etc/wireguard/<name>.conf + wg-quick@.
					"obfuscation_enabled": req.ObfuscationEnabled,
					// Authoritative role/MTU so the agent classifies by data, not name.
					"interface_role": req.InterfaceRole,
					"mtu":            req.MTU,
				},
			},
			RequestID: fmt.Sprintf("create-interface-%s-%d", req.InterfaceName, time.Now().Unix()),
		}

		response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
		if err != nil {
			logger.Error("Failed to send command to agent: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
			return
		}

		success, _ := response.Data["success"].(bool)
		if !success {
			errorMsg, _ := response.Data["error"].(string)
			logger.Error("Agent command failed: %s", errorMsg)
			respondWithError(w, http.StatusInternalServerError, "Agent failed to create interface: "+errorMsg, nil)
			return
		}

		// Creating the interface brings it up but leaves systemd alone, and
		// req.Autostart was never acted on: the wizard showed "Auto-Start:
		// Enabled" and the interface was gone after the next reboot.
		if req.Autostart {
			g.enableAutostartAfterCreate(agent, req)
		}
	} else {
		logger.Info("Overlay provider interface %s on %s — skipping wg-quick (DB-only, namespaces via overlay_config_sync)", req.InterfaceName, req.AgentID)
	}

	// SUCCESS - Now store in database
	logger.Info("Agent %s created interface %s, storing in database", req.AgentID, req.InterfaceName)

	// Log system activity event for interface creation
	userEmail := r.Context().Value(ctxKeyUserEmail)
	userID := r.Context().Value(ctxKeyUserID)
	if userEmail == nil {
		userEmail = "system"
	}
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceCreated(userID.(string), userEmail.(string), "", req.InterfaceName, req.InterfaceType, req.AgentID, nil)

	// Direct database insert with Role+Mode - don't rely solely on agent sync which lacks this info
	interfaceType := req.InterfaceType
	if interfaceType == "" {
		interfaceType = req.InterfaceRole // Use role as type if not specified
	}
	// Join all addresses with comma (supports IPv4 + IPv6)
	addressStr := strings.Join(req.Address, ",")
	// Join all DNS servers with comma
	dnsStr := strings.Join(req.DNS, ",")
	// AmneziaWG persistence — serializeObfuscationConfig validates + JSON-
	// encodes the request payload. A 400-class request fails the create
	// even though the agent has already brought the interface up; this
	// is a deliberate choice: we'd rather refuse to record a malformed
	// AWG config than persist garbage that the next sync would re-push.
	obfConfigJSON, awgErr := serializeObfuscationConfig(req.ObfuscationEnabled, req.ObfuscationConfig)
	if awgErr != nil {
		respondWithError(w, http.StatusBadRequest, awgErr.Error(), nil)
		return
	}

	// Virtual grouping rows (overlay_providers / overlay) have no host
	// interface and are not reconciled by the agent's live snapshot, so they
	// keep the optimistic 'active' stamp. Every real interface starts as
	// 'pending' and is flipped to its true state by the first live snapshot
	// (honest desired-vs-actual instead of an optimistic 'active').
	isVirtualInterface := req.InterfaceRole == "overlay_providers" || req.InterfaceRole == "overlay"
	initialStatus := "pending"
	if isVirtualInterface {
		initialStatus = "active"
	}

	wgInterface := &WireGuardInterface{
		AgentID:               req.AgentID,
		InterfaceName:         req.InterfaceName,
		InterfaceType:         interfaceType,
		InterfaceRole:         req.InterfaceRole,
		InterfaceMode:         req.InterfaceMode,
		ListenPort:            req.ListenPort,
		Address:               addressStr,
		PublicKey:             req.PublicKey,
		DNSServers:            dnsStr,
		Status:                initialStatus,
		ObfuscationEnabled:    req.ObfuscationEnabled,
		ObfuscationConfigJSON: obfConfigJSON,
	}
	if _, err := g.dbManager.UpsertWireGuardInterface(wgInterface); err != nil {
		logger.Warning("Failed to store interface in database: %v (agent creation succeeded, sync will retry)", err)
	} else {
		logger.Info("Interface %s stored in database with role=%s, mode=%s, obfuscation=%v, status=%s", req.InterfaceName, req.InterfaceRole, req.InterfaceMode, req.ObfuscationEnabled, initialStatus)
		// For real interfaces autostart is NOT forced true optimistically: the
		// agent's live snapshot sets it from the actual systemd is-enabled state
		// (honest desired-vs-actual). Virtual grouping rows are not reconciled by
		// the snapshot, so they retain the previous optimistic autostart stamp.
		if isVirtualInterface {
			_ = repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceAutostartByName(r.Context(), req.AgentID, req.InterfaceName)
		}
		// The upsert has no description column; the setup wizard's
		// description was dropped until it is written here.
		if req.Description != "" {
			if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceDescriptionByName(r.Context(), req.AgentID, req.InterfaceName, req.Description); err != nil {
				logger.Warning("Interface %s: description not stored: %v", req.InterfaceName, err)
			}
		}
		// The operator's own hook commands, stored apart from the generated mirror.
		if hooks := (repository.WireGuardCustomHooks{
			PostUp: strings.TrimSpace(derefString(req.CustomPostUp)), PreDown: strings.TrimSpace(derefString(req.CustomPreDown)),
			PostDown: strings.TrimSpace(derefString(req.CustomPostDown)),
		}); hooks != (repository.WireGuardCustomHooks{}) {
			if stored, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceCustomHooksByName(r.Context(), req.AgentID, req.InterfaceName, hooks); err != nil || !stored {
				logger.Warning("Interface %s: custom hooks applied but not stored (err=%v, migration applied=%v)", req.InterfaceName, err, stored)
			}
		}
		// Same for firewall mark and routing table: rendered into the conf
		// but not stored, so the edit form reopened them as 0/auto and the
		// next save removed them again.
		if req.FwMark != 0 || wireguardTableValue(req.Table) != "" {
			if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceFwMarkTableByName(r.Context(), req.AgentID, req.InterfaceName, req.FwMark, wireguardTableValue(req.Table)); err != nil {
				logger.Warning("Interface %s: fw_mark/table not stored: %v", req.InterfaceName, err)
			}
		}
	}

	// For overlay_clients role, we need to update the overlay fields and create Shield-Provider Link
	if req.InterfaceRole == "overlay_clients" && req.OverlayProviderInterfaceID != nil {
		// Update overlay fields and create link in a goroutine with retries since sync might not have completed yet
		// The handler returns before this goroutine finishes, which cancels
		// r.Context(); every attempt then failed with "context canceled" and
		// the provider link was never stored. Detach from the request.
		bgCtx, cancelBg := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
		go func(agentID, interfaceName string, providerID *int, vpnType, routingPolicy string, address []string) {
			defer cancelBg()
			var interfaceID int
			var clientSubnet string

			// Get client subnet from address
			if len(address) > 0 {
				clientSubnet = address[0]
			}

			// Retry loop to wait for interface sync
			for i := 0; i < 10; i++ {
				time.Sleep(500 * time.Millisecond)

				// Update overlay fields and get interface ID
				err := g.dbManager.GetDB().QueryRowContext(bgCtx, `
					UPDATE wireguard_interfaces
					SET overlay_provider_interface_id = $1, overlay_routing_policy = $2
					WHERE agent_id = $3 AND interface_name = $4
					RETURNING id, address
				`, providerID, routingPolicy, agentID, interfaceName).Scan(&interfaceID, &clientSubnet)

				if err != nil {
					logger.Warning("Failed to update overlay fields for %s (attempt %d): %v", interfaceName, i+1, err)
					continue
				}

				if interfaceID > 0 {
					logger.Info("Updated overlay fields for interface %s (id=%d, provider_id=%d, policy=%s)", interfaceName, interfaceID, *providerID, routingPolicy)

					// Create Shield-Provider Link
					linkConfig := ShieldInterfaceConfig{
						ShieldInterfaceID:   interfaceID,
						ShieldInterfaceType: "wireguard",
						ShieldInterfaceName: interfaceName,
						ShieldAgentID:       agentID,
						ShieldClientSubnet:  clientSubnet,
						ProviderInterfaceID: *providerID,
						ProviderVPNType:     vpnType,
						RoutingPolicy:       routingPolicy,
					}

					if err := g.AutoCreateShieldProviderLink(bgCtx, linkConfig); err != nil {
						logger.Warning("Failed to auto-create Shield-Provider Link for WireGuard %s: %v", interfaceName, err)
					} else {
						logger.Info("Auto-created Shield-Provider Link for WireGuard overlay_clients %s -> provider %d", interfaceName, *providerID)
					}
					break
				}
			}
		}(req.AgentID, req.InterfaceName, req.OverlayProviderInterfaceID, req.OverlayProviderVPNType, req.OverlayRoutingPolicy, req.Address)
	}

	if !isVirtualInterface {
		// The site's DNS server listens on the address of the new interface
		// only after its settings are sent again.
		g.RequestDebouncedDNSSync(req.AgentID)
	}

	// We return success to frontend immediately
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Interface %s created successfully", req.InterfaceName),
	})
}

// HandleUpdateInterface updates existing interface via agent command
// NOTE: Update/Delete handlers have been moved to interfaces_handlers_crud.go for Clean Architecture compliance
// NOTE: Helper functions have been moved to interfaces_helpers.go for Clean Architecture compliance
