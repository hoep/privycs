package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleUpdateInterface updates interface configuration via agent command
func (g *Gateway) HandleUpdateInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	if ifID, _ := strconv.Atoi(interfaceID); !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", ifID) {
		return
	}

	var req InterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Get existing interface to retrieve agent_id, name, encrypted private key, and
	// existing config-affecting fields for smart restart detection
	var agentID, interfaceName string
	var privateKeyEncrypted sql.NullString
	var existingListenPort, existingMTU, existingFwMark int
	var existingAddress, existingDNS, existingDescription string
	var existingAutostart bool
	var existingPreUp, existingPostUp, existingPreDown, existingPostDown string
	var existingRole, existingMode, existingRoutingPolicy string
	var existingProviderID sql.NullInt64
	err := g.dbManager.GetDB().QueryRowContext(r.Context(),
		`SELECT agent_id, interface_name, private_key_encrypted,
		 COALESCE(listen_port, 0), COALESCE(mtu, 0), COALESCE(fw_mark, 0),
		 COALESCE(address, ''), COALESCE(dns, ''), COALESCE(description, ''),
		 COALESCE(autostart, false),
		 COALESCE(pre_up, ''), COALESCE(post_up, ''), COALESCE(pre_down, ''), COALESCE(post_down, ''),
		 COALESCE(interface_role, ''), COALESCE(interface_mode, ''),
		 overlay_provider_interface_id, COALESCE(overlay_routing_policy, '')
		 FROM wireguard_interfaces WHERE id = $1`,
		interfaceID,
	).Scan(&agentID, &interfaceName, &privateKeyEncrypted,
		&existingListenPort, &existingMTU, &existingFwMark,
		&existingAddress, &existingDNS, &existingDescription,
		&existingAutostart,
		&existingPreUp, &existingPostUp, &existingPreDown, &existingPostDown,
		&existingRole, &existingMode,
		&existingProviderID, &existingRoutingPolicy)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	if err != nil {
		logger.Error("Failed to query interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Use existing agent_id and interface_name if not provided
	if req.AgentID == "" {
		req.AgentID = agentID
	}
	if req.InterfaceName == "" {
		req.InterfaceName = interfaceName
	}

	// Decrypt and set PrivateKey from DB if not provided in request.
	// The frontend never sends the PrivateKey (security). Without this,
	// the config generator produces configs without PrivateKey → interface fails to start.
	if req.PrivateKey == "" && privateKeyEncrypted.Valid && privateKeyEncrypted.String != "" && g.agentKeyManager != nil {
		if decryptedKey, decErr := g.agentKeyManager.decryptKey(privateKeyEncrypted.String); decErr == nil {
			req.PrivateKey = decryptedKey
		} else {
			logger.Warning("Failed to decrypt private key for %s: %v", interfaceName, decErr)
		}
	}

	// Merge missing scalar/slice fields from DB into req so partial PUTs do not
	// collapse to Go-zero values when the config generator runs. Without this,
	// an obfuscation-only PUT would re-render the conf with:
	//   ListenPort = 0           → kernel falls back to ephemeral
	//   Address    = []          → no Address line
	//   InterfaceRole/Mode = ""  → buildWireGuardConfigWithRoleMode takes the
	//                              legacy path, dropping overlay_clients PostUp
	//                              (no table-100 route, no accept_local, generic
	//                              0.0.0.0/0 MASQUERADE).
	// Frontend already omits these fields on partial updates; we treat zero/
	// nil here as "keep DB value", not "set to zero".
	if req.ListenPort == 0 {
		req.ListenPort = existingListenPort
	}
	if req.MTU == 0 {
		req.MTU = existingMTU
	}
	if len(req.Address) == 0 && existingAddress != "" {
		req.Address = strings.Split(existingAddress, ",")
		for i := range req.Address {
			req.Address[i] = strings.TrimSpace(req.Address[i])
		}
	}
	if len(req.DNS) == 0 && existingDNS != "" {
		req.DNS = strings.Split(existingDNS, ",")
		for i := range req.DNS {
			req.DNS[i] = strings.TrimSpace(req.DNS[i])
		}
	}
	if req.InterfaceRole == "" {
		req.InterfaceRole = existingRole
	}
	if req.InterfaceMode == "" {
		req.InterfaceMode = existingMode
	}
	// Hook fields (PreUp / PostUp / PreDown / PostDown) and overlay-routing
	// fields are likewise omitted from partial PUTs but absolutely must round-
	// trip — the agent-push UPDATE further below writes them directly (no
	// COALESCE) so an empty req would clobber the DB and leave the interface
	// without its overlay_clients PostUp lines, breaking source-routing on
	// next agent restart. Net-effect for AmneziaWG interfaces in particular
	// was: post_up = NULL, overlay_provider_interface_id = NULL, edit modal
	// showed empty even though wgShield1's vanilla-WG twin worked fine.
	if req.PreUp == "" {
		req.PreUp = existingPreUp
	}
	if req.PostUp == "" {
		req.PostUp = existingPostUp
	}
	if req.PreDown == "" {
		req.PreDown = existingPreDown
	}
	if req.PostDown == "" {
		req.PostDown = existingPostDown
	}
	if req.OverlayRoutingPolicy == "" {
		req.OverlayRoutingPolicy = existingRoutingPolicy
	}
	if req.OverlayProviderInterfaceID == nil && existingProviderID.Valid {
		id := int(existingProviderID.Int64)
		req.OverlayProviderInterfaceID = &id
	}

	// Role+Mode validation. We only re-validate when the operator actually
	// changes role / mode / listen_port — otherwise an UPDATE that touches
	// unrelated fields (e.g. obfuscation profile switch, MTU change) would
	// retroactively reject interfaces that pre-date this validator or that
	// the validator is too strict about (server-mode with peer endpoints
	// is legitimate for overlay_clients shielding scenarios). hasEndpoints
	// is loaded from DB.
	idInt, _ := strconv.Atoi(interfaceID)
	if req.InterfaceRole != "" && req.InterfaceMode != "" {
		listenPortForCheck := req.ListenPort
		if listenPortForCheck == 0 {
			listenPortForCheck = existingListenPort
		}
		roleChanged := req.InterfaceRole != existingRole
		modeChanged := req.InterfaceMode != existingMode
		listenPortChanged := listenPortForCheck != existingListenPort
		if roleChanged || modeChanged || listenPortChanged {
			var peerEndpointCount int
			_ = g.dbManager.GetDB().QueryRowContext(r.Context(),
				`SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1 AND endpoint IS NOT NULL AND endpoint != ''`,
				idInt).Scan(&peerEndpointCount)
			role := entities.InterfaceRole(req.InterfaceRole)
			mode := entities.InterfaceMode(req.InterfaceMode)
			if err := entities.ValidateRoleModeCombination(role, mode, listenPortForCheck, peerEndpointCount > 0); err != nil {
				respondWithError(w, http.StatusBadRequest,
					fmt.Sprintf("invalid Role×Mode combination: %s", err.Error()), nil)
				return
			}
		}
	}

	// Cross-protocol subnet overlap + local-interface overlap check when
	// the address changed. Self-exclusion uses interfaceID so keeping the
	// current address on an interface does not conflict with itself.
	newAddrListForValidation := strings.Join(req.Address, ",")
	if newAddrListForValidation != existingAddress {
		for _, addr := range req.Address {
			if err := g.validateSubnetAvailable(r.Context(), agentID, "wireguard", idInt, addr); err != nil {
				respondWithError(w, http.StatusConflict, err.Error(), nil)
				return
			}
			if err := g.validateSubnetNotLocalForAgent(r.Context(), agentID, addr); err != nil {
				respondWithError(w, http.StatusConflict, err.Error(), nil)
				return
			}
		}
	}

	// Cross-protocol port collision check on edit. Only fires when the
	// port actually changed — keeping the current port is allowed via
	// the self-exclude (idInt) inside validatePortAvailable.
	if req.ListenPort > 0 && req.ListenPort != existingListenPort {
		if err := g.validatePortAvailable(r.Context(), agentID, "wireguard", idInt, req.ListenPort); err != nil {
			respondWithError(w, http.StatusConflict, err.Error(), nil)
			return
		}
	}

	// overlay_clients role on update: same as create. If the new role is
	// overlay_clients but no provider link is supplied AND no existing one
	// is in DB, reject — otherwise the COALESCE in the UPDATE keeps the
	// old value, but role-flipping to overlay_clients without ever
	// providing a link should not be allowed silently.
	if req.InterfaceRole == "overlay_clients" && req.OverlayProviderInterfaceID == nil {
		var existingOverlayProviderID sql.NullInt64
		_ = g.dbManager.GetDB().QueryRowContext(r.Context(),
			`SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id = $1`,
			idInt).Scan(&existingOverlayProviderID)
		if !existingOverlayProviderID.Valid {
			respondWithError(w, http.StatusBadRequest,
				"overlay_clients interfaces require overlay_provider_interface_id", nil)
			return
		}
	}

	// Smart restart detection: check if only DB-only fields changed (description, autostart).
	// If the config-generating fields are identical, we skip the agent restart entirely
	// and only update the DB. This avoids unnecessary interface downtime.
	newAddressStr := strings.Join(req.Address, ",")
	newDNSStr := strings.Join(req.DNS, ",")
	dbOnlyChange := req.ListenPort == existingListenPort &&
		req.MTU == existingMTU &&
		req.FwMark == existingFwMark &&
		newAddressStr == existingAddress &&
		newDNSStr == existingDNS &&
		req.PreUp == existingPreUp &&
		req.PostUp == existingPostUp &&
		req.PreDown == existingPreDown &&
		req.PostDown == existingPostDown

	// One-shot heal path for rows whose post_up column is empty even though
	// the role+mode demands hook commands. Historically partial PUTs could
	// clear post_up by sending an empty body field — once the column was
	// NULL, the next "no-op" save would short-circuit to the DB-only branch
	// (because req.PostUp == existingPostUp == "") and we never regenerated
	// the hooks. Force the full agent-push + hooks-extraction path whenever
	// an overlay_clients/server-style role meets an empty stored post_up,
	// so the next save in the UI heals the row automatically. Pure-client
	// roles do not emit PostUp from the role generator and stay on the
	// DB-only branch (no change for those).
	roleNeedsPostUp := req.InterfaceRole == "overlay_clients" ||
		req.InterfaceRole == "server" ||
		req.InterfaceRole == "routing"
	if dbOnlyChange && roleNeedsPostUp && existingPostUp == "" {
		dbOnlyChange = false
	}

	if dbOnlyChange {
		logger.Info("WireGuard interface %s: DB-only change detected, skipping agent restart", interfaceName)
		// Update only DB fields without touching the running interface
		addressStr := strings.Join(req.Address, ",")
		dnsStr := strings.Join(req.DNS, ",")
		var overlayProviderID interface{} = nil
		if req.OverlayProviderInterfaceID != nil {
			overlayProviderID = *req.OverlayProviderInterfaceID
		}
		obfuscationConfigJSON, awgErr := serializeObfuscationConfig(req.ObfuscationEnabled, req.ObfuscationConfig)
		if awgErr != nil {
			respondWithError(w, http.StatusBadRequest, awgErr.Error(), nil)
			return
		}
		// pq turns a nil []byte into an empty string when bound, and ""
		// is not valid JSON — the cast `$11::jsonb` then explodes with
		// `pq: invalid input syntax for type json`. Wrap in interface{}
		// so a true SQL NULL goes on the wire when serialize returned nil.
		var obfuscationConfigParam interface{}
		if obfuscationConfigJSON != nil {
			obfuscationConfigParam = obfuscationConfigJSON
		}

		updateQuery := `
			UPDATE wireguard_interfaces SET
				description = $1, autostart = $2,
				overlay_routing_policy = COALESCE(NULLIF($3, ''), overlay_routing_policy),
				overlay_provider_interface_id = COALESCE($4, overlay_provider_interface_id),
				interface_type = COALESCE(NULLIF($5, ''), interface_type),
				interface_role = COALESCE(NULLIF($6, ''), interface_role),
				interface_mode = COALESCE(NULLIF($7, ''), interface_mode),
				address = $8, dns = $9,
				obfuscation_enabled = $10,
				obfuscation_config = $11::jsonb,
				updated_at = NOW()
			WHERE id = $12
		`
		_, dbErr := g.dbManager.GetDB().ExecContext(r.Context(), updateQuery,
			req.Description, req.Autostart,
			req.OverlayRoutingPolicy, overlayProviderID,
			req.InterfaceType, req.InterfaceRole, req.InterfaceMode,
			addressStr, dnsStr,
			req.ObfuscationEnabled, obfuscationConfigParam,
			interfaceID,
		)
		if dbErr != nil {
			logger.Warning("Failed to update interface in database: %v", dbErr)
		}

		userEmail := r.Context().Value("user_email")
		userID := r.Context().Value("user_id")
		if userEmail == nil {
			userEmail = "system"
		}
		if userID == nil {
			userID = "system"
		}
		g.LogInterfaceUpdated(userID.(string), userEmail.(string), interfaceID, req.InterfaceName, nil)

		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success":   true,
			"message":   fmt.Sprintf("Interface %s updated (DB only, no restart needed)", req.InterfaceName),
			"restarted": false,
		})
		return
	}

	// Build updated config with Role+Mode awareness
	configContent, err := g.buildWireGuardConfigWithRoleMode(r.Context(), req)
	if err != nil {
		logger.Error("Failed to build WireGuard config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate interface configuration", err)
		return
	}

	// Recover Pre/Post hooks from the freshly-generated config so the DB
	// row stays consistent with what the agent actually applied.
	//
	// The generator at generateConfigWithGenerator() deliberately ignores
	// any DB-stored Pre/Post commands and rebuilds them from Role+Mode
	// (so v0.8.3.x duplicate-MASQUERADE bugs cannot recur). That's the
	// right move for the agent push — but the subsequent UPDATE-SQL
	// further down writes req.PostUp directly into the DB column. If
	// req.PostUp was empty (partial-PUT) the merge above pulls in the
	// existing DB value — but for the historical-broken case where the
	// DB column is already empty (awgShield1 was the case), the merge
	// can only echo empty back. Net result: agent gets the correct
	// PostUp, DB gets emptied again, next PUT cycle starts from null.
	//
	// Parse the just-rendered configContent and harvest the Pre/Post
	// lines back into req so the UPDATE writes the truth, not the
	// pre-merge zero-value. Idempotent on healthy rows (overwrites with
	// the same values the merge already set).
	if extracted := extractInterfaceHooksFromConf(configContent); extracted != nil {
		req.PreUp = extracted.PreUp
		req.PostUp = extracted.PostUp
		req.PreDown = extracted.PreDown
		req.PostDown = extracted.PostDown
	}

	// CRITICAL: Append existing peers from DB to the generated config.
	// The config generator only produces the [Interface] block.
	// Without this, updating any interface setting (DNS, MTU, etc.)
	// would destroy all peer configurations.
	peerConfigs, peerErr := g.buildPeerConfigsForInterface(r.Context(), interfaceID)
	if peerErr != nil {
		logger.Warning("Failed to load peers for interface %s: %v (proceeding without peers)", interfaceID, peerErr)
	} else if peerConfigs != "" {
		configContent = configContent + "\n" + peerConfigs
	}

	// Send command to agent
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// AmneziaWG variant signal — explicit so the agent can pick the
	// right systemd unit (awg-quick@ vs wg-quick@) and the right conf
	// directory (/etc/amnezia/amneziawg vs /etc/wireguard) BEFORE it
	// tries to parse the config content. The config string itself
	// already carries the AWG fields rendered by RenderInterfaceFields,
	// but those alone don't tell the agent which userspace tool to use.
	commandMsg := GatewayMessage{
		Type:      "command",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "update_wireguard_config",
			"arguments": map[string]interface{}{
				"interface":           req.InterfaceName,
				"config":              configContent,
				"obfuscation_enabled": req.ObfuscationEnabled,
			},
		},
		RequestID: fmt.Sprintf("update-interface-%s-%d", req.InterfaceName, time.Now().Unix()),
	}

	response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", err)
		return
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errorMsg, _ := response.Data["error"].(string)
		respondWithError(w, http.StatusInternalServerError, "Agent failed to update interface: "+errorMsg, nil)
		return
	}

	logger.Info("Agent %s updated interface %s", req.AgentID, req.InterfaceName)

	// Variant change (vanilla-WG ↔ AmneziaWG) restarts the interface
	// inside the agent and may reset the per-agent overlay-routing
	// state — invalidate the cache so the next dispatch re-applies
	// from scratch instead of reading a now-stale "applied" snapshot.
	// We invalidate unconditionally on any update because we do not
	// have a cheap before/after diff here; over-invalidation is
	// strictly safe (just costs one extra dispatch on next push).
	if cleared := globalOverlayAppliedState.InvalidateForAgent(req.AgentID); cleared > 0 {
		logger.Info("Cleared %d overlay-routing cache entries for agent %s after interface update", cleared, req.AgentID)
	}

	// Update ALL database columns that can be changed via the edit UI.
	// Missing columns here cause the UI to appear to save but the DB reverts
	// on next sync — every editable field MUST be persisted.
	addressStr := strings.Join(req.Address, ",")
	dnsStr := strings.Join(req.DNS, ",")

	// Handle nullable overlay_provider_interface_id
	var overlayProviderID interface{} = nil
	if req.OverlayProviderInterfaceID != nil {
		overlayProviderID = *req.OverlayProviderInterfaceID
	}

	obfuscationConfigJSON, awgErr := serializeObfuscationConfig(req.ObfuscationEnabled, req.ObfuscationConfig)
	if awgErr != nil {
		respondWithError(w, http.StatusBadRequest, awgErr.Error(), nil)
		return
	}
	// Same nil-vs-empty-string trap as the db-only branch (see above).
	var obfuscationConfigParam interface{}
	if obfuscationConfigJSON != nil {
		obfuscationConfigParam = obfuscationConfigJSON
	}

	updateQuery := `
		UPDATE wireguard_interfaces SET
			interface_type = COALESCE(NULLIF($1, ''), interface_type),
			interface_role = COALESCE(NULLIF($2, ''), interface_role),
			interface_mode = COALESCE(NULLIF($3, ''), interface_mode),
			listen_port = CASE WHEN $4 > 0 THEN $4 ELSE listen_port END,
			mtu = CASE WHEN $5 > 0 THEN $5 ELSE mtu END,
			fw_mark = $6,
			routing_table = COALESCE(NULLIF($7, ''), routing_table),
			pre_up = $8,
			post_up = $9,
			pre_down = $10,
			post_down = $11,
			description = $12,
			autostart = $13,
			address = $15,
			dns = $16,
			overlay_routing_policy = COALESCE(NULLIF($17, ''), overlay_routing_policy),
			overlay_provider_interface_id = COALESCE($18, overlay_provider_interface_id),
			country_code = COALESCE(NULLIF($19, ''), country_code),
			obfuscation_enabled = $20,
			obfuscation_config = $21::jsonb,
			updated_at = NOW()
		WHERE id = $14
	`
	_, dbErr := g.dbManager.GetDB().ExecContext(r.Context(), updateQuery,
		req.InterfaceType,        // $1
		req.InterfaceRole,        // $2
		req.InterfaceMode,        // $3
		req.ListenPort,           // $4
		req.MTU,                  // $5
		req.FwMark,               // $6
		req.Table,                // $7
		req.PreUp,                // $8
		req.PostUp,               // $9
		req.PreDown,              // $10
		req.PostDown,             // $11
		req.Description,          // $12
		req.Autostart,            // $13
		interfaceID,              // $14
		addressStr,               // $15
		dnsStr,                   // $16
		req.OverlayRoutingPolicy, // $17
		overlayProviderID,        // $18
		"",                       // $19 country_code (not in UI yet)
		req.ObfuscationEnabled,   // $20
		obfuscationConfigParam,   // $21
	)
	if dbErr != nil {
		logger.Warning("Failed to update interface in database: %v (agent update succeeded)", dbErr)
	}

	// Log system activity event for interface update
	userEmail := r.Context().Value("user_email")
	userID := r.Context().Value("user_id")
	if userEmail == nil {
		userEmail = "system"
	}
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceUpdated(userID.(string), userEmail.(string), interfaceID, req.InterfaceName, nil)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Interface %s updated successfully", req.InterfaceName),
	})
}

// buildPeerConfigsForInterface loads all peers from DB and generates WireGuard
// [Peer] blocks. Private keys (PresharedKey) are decrypted using the agent key manager.
// This is called during interface updates to preserve existing peer configurations.
func (g *Gateway) buildPeerConfigsForInterface(ctx context.Context, interfaceID string) (string, error) {
	rows, err := g.dbManager.GetDB().QueryContext(ctx, `
		SELECT public_key, COALESCE(allowed_ips, ''), COALESCE(endpoint, ''),
		       COALESCE(preshared_key_encrypted, ''), COALESCE(persistent_keepalive, 0)
		FROM wireguard_peers WHERE interface_id = $1 ORDER BY id
	`, interfaceID)
	if err != nil {
		return "", fmt.Errorf("query peers: %w", err)
	}
	defer rows.Close()

	var result strings.Builder
	count := 0
	for rows.Next() {
		var pubkey, allowedIPs, endpoint, pskEncrypted string
		var keepalive int
		if err := rows.Scan(&pubkey, &allowedIPs, &endpoint, &pskEncrypted, &keepalive); err != nil {
			logger.Warning("Failed to scan peer row: %v", err)
			continue
		}
		if pubkey == "" {
			continue
		}

		result.WriteString("\n[Peer]\n")
		result.WriteString(fmt.Sprintf("PublicKey = %s\n", pubkey))

		// Decrypt PresharedKey if present
		if pskEncrypted != "" && g.agentKeyManager != nil {
			if psk, err := g.agentKeyManager.decryptKey(pskEncrypted); err == nil && psk != "" {
				result.WriteString(fmt.Sprintf("PresharedKey = %s\n", psk))
			}
		}

		if allowedIPs != "" {
			result.WriteString(fmt.Sprintf("AllowedIPs = %s\n", allowedIPs))
		}
		if endpoint != "" {
			result.WriteString(fmt.Sprintf("Endpoint = %s\n", endpoint))
		}
		if keepalive > 0 {
			result.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", keepalive))
		}
		count++
	}

	logger.Info("Built %d peer configs for interface %s", count, interfaceID)
	return result.String(), nil
}

// HandleDeleteInterface deletes interface via agent command
// Supports ?force=true to delete orphaned DB entries without agent communication
func (g *Gateway) HandleDeleteInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	if ifID, _ := strconv.Atoi(interfaceID); !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", ifID) {
		return
	}

	forceDelete := r.URL.Query().Get("force") == "true"

	// Get interface details
	var agentID, interfaceName, interfaceRole string
	err := g.dbManager.GetDB().QueryRowContext(r.Context(),
		"SELECT agent_id, interface_name, COALESCE(interface_role, interface_type) FROM wireguard_interfaces WHERE id = $1",
		interfaceID,
	).Scan(&agentID, &interfaceName, &interfaceRole)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// For overlay interfaces, handle cleanup locally (managed by gateway, not agent)
	if interfaceRole == "overlay" {
		logger.Info("Deleting overlay interface %s - stopping and cleaning up", interfaceName)

		// Get all peers for this interface to clean up their namespaces
		rows, err := g.dbManager.GetDB().QueryContext(r.Context(),
			"SELECT id, network_namespace FROM wireguard_peers WHERE interface_id = $1 AND peer_type = 'overlay'",
			interfaceID,
		)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var peerID int
				var namespace sql.NullString
				if err := rows.Scan(&peerID, &namespace); err == nil && namespace.Valid && namespace.String != "" {
					// Stop WireGuard in namespace and clean up
					peerInterfaceName := fmt.Sprintf("ovpeer%d", peerID)
					logger.Info("Cleaning up overlay peer %d in namespace %s", peerID, namespace.String)

					// Stop WireGuard interface in namespace
					// #nosec G204 -- namespace and peerInterfaceName are controlled values from database
					stopCmd := exec.Command("sudo", "ip", "netns", "exec", namespace.String, "wg-quick", "down", peerInterfaceName)
					if err := stopCmd.Run(); err != nil {
						logger.Warning("Failed to stop WireGuard in namespace %s: %v", namespace.String, err)
					}

					// Delete namespace
					// #nosec G204 -- namespace is validated string from database
					nsDelCmd := exec.Command("sudo", "ip", "netns", "del", namespace.String)
					if err := nsDelCmd.Run(); err != nil {
						logger.Warning("Failed to delete namespace %s: %v", namespace.String, err)
					}

					// Delete veth pair
					vethName := fmt.Sprintf("veth0-p%d", peerID)
					// #nosec G204 -- vethName is constructed from validated peerID integer
					vethDelCmd := exec.Command("sudo", "ip", "link", "del", vethName)
					_ = vethDelCmd.Run() // Ignore error - might already be gone

					// Delete config file (use sudo rm for permission).
					// rm -f is idempotent so we just try both vanilla and
					// AmneziaWG paths — whichever one has the conf gets
					// cleaned up, the other is a harmless no-op.
					configPaths := []string{
						fmt.Sprintf("/etc/wireguard/%s.conf", peerInterfaceName),
						fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", peerInterfaceName),
					}
					for _, configPath := range configPaths {
						// #nosec G204 -- configPath is constructed from validated peerID integer
						rmCmd := exec.Command("sudo", "rm", "-f", configPath)
						if err := rmCmd.Run(); err != nil {
							logger.Warning("Failed to remove config file %s: %v", configPath, err)
						}
					}
				}
			}
		}

		// Also try to stop and remove main overlay interface config if it exists.
		// Check vanilla WireGuard, AmneziaWG, and the legacy overlay
		// subdirectory. If the conf lives in /etc/amnezia/amneziawg we
		// have to use awg-quick to tear it down — wg-quick would silently
		// claim "no such interface" because it only looks in /etc/wireguard.
		configPaths := []string{
			fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName),
			fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", interfaceName),
			fmt.Sprintf("/etc/wireguard/overlay/%s.conf", interfaceName),
		}

		for _, configPath := range configPaths {
			if _, err := os.Stat(configPath); err == nil {
				logger.Info("Found config file at %s, stopping and removing", configPath)
				// Pick the quick binary that matches the conf directory.
				// awg-quick reads /etc/amnezia/amneziawg, wg-quick reads
				// /etc/wireguard — using the wrong one is a silent no-op.
				quickBin := "wg-quick"
				if strings.Contains(configPath, "/etc/amnezia/amneziawg/") {
					quickBin = "awg-quick"
				}
				// Config exists, try to stop interface first
				// #nosec G204 -- interfaceName is validated string from database, quickBin is a fixed allowlist
				stopCmd := exec.Command("sudo", quickBin, "down", interfaceName)
				if err := stopCmd.Run(); err != nil {
					logger.Warning("Failed to stop overlay interface %s with %s: %v", interfaceName, quickBin, err)
					// Best-effort fallback: try the other variant. The
					// interface might have been deployed with a binary
					// the conf-path heuristic didn't guess right.
					altBin := "awg-quick"
					if quickBin == "awg-quick" {
						altBin = "wg-quick"
					}
					// #nosec G204 -- altBin is from a fixed allowlist, interfaceName is validated
					altStopCmd := exec.Command("sudo", altBin, "down", interfaceName)
					if altErr := altStopCmd.Run(); altErr != nil {
						logger.Warning("Fallback %s down also failed for %s: %v", altBin, interfaceName, altErr)
					}
				}
				// Remove config file (use sudo rm for permission)
				// #nosec G204 -- configPath is constructed from predefined paths and validated interfaceName
				rmCmd := exec.Command("sudo", "rm", "-f", configPath)
				if err := rmCmd.Run(); err != nil {
					logger.Warning("Failed to remove config file %s: %v", configPath, err)
				} else {
					logger.Info("Removed config file %s", configPath)
				}
			}
		}

		goto deleteFromDB
	}

	// Try to send delete command to agent
	{
		agent := g.GetAgentByID(agentID)
		if agent == nil {
			if forceDelete {
				logger.Warning("Agent %s not connected, force deleting interface %s from DB only", agentID, interfaceName)
				goto deleteFromDB
			}
			respondWithError(w, http.StatusNotFound, "Agent not found or not connected. Use ?force=true to delete orphaned DB entry.", nil)
			return
		}

		commandMsg := GatewayMessage{
			Type:      "command",
			AgentID:   agentID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command": "delete_wireguard_interface",
				"arguments": map[string]interface{}{
					"interface": interfaceName,
				},
			},
			RequestID: fmt.Sprintf("delete-interface-%s-%d", interfaceName, time.Now().Unix()),
		}

		response, err := g.sendCommandWithTimeout(agent, commandMsg, 30*time.Second)
		if err != nil {
			if forceDelete {
				logger.Warning("Failed to communicate with agent, force deleting interface %s from DB: %v", interfaceName, err)
				goto deleteFromDB
			}
			respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to communicate with agent: %v. Use ?force=true to delete orphaned DB entry.", err), nil)
			return
		}

		success, _ := response.Data["success"].(bool)
		if !success {
			errorMsg, _ := response.Data["error"].(string)
			if forceDelete {
				logger.Warning("Agent failed to delete interface, force deleting from DB: %s", errorMsg)
				goto deleteFromDB
			}
			respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Agent failed to delete interface: %s. Use ?force=true to delete orphaned DB entry.", errorMsg), nil)
			return
		}
	}

deleteFromDB:
	// Delete associated peers first
	_, err = g.dbManager.GetDB().ExecContext(r.Context(), "DELETE FROM wireguard_peers WHERE interface_id = $1", interfaceID)
	if err != nil {
		logger.Warning("Failed to delete peers for interface %s: %v", interfaceID, err)
	}

	// Delete from database
	ifIDInt, _ := strconv.Atoi(interfaceID)
	err = repository.NewWireGuardSQL(g.dbManager.GetDB()).DeleteInterface(r.Context(), ifIDInt)
	if err != nil {
		logger.Error("Failed to delete interface from database: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete interface from database", nil)
		return
	}

	logger.Info("Deleted interface %s from agent %s", interfaceName, agentID)

	// Log system activity event for interface deletion
	userEmail := r.Context().Value("user_email")
	userID := r.Context().Value("user_id")
	if userEmail == nil {
		userEmail = "system"
	}
	if userID == nil {
		userID = "system"
	}
	g.LogInterfaceDeleted(userID.(string), userEmail.(string), interfaceID, interfaceName, agentID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Interface %s deleted successfully", interfaceName),
	})
}
