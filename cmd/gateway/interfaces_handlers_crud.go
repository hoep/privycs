package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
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

	body, readErr := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if readErr != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	var req InterfaceCreateRequest
	if err := json.Unmarshal(body, &req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	// obfuscation_enabled is a plain bool, so an omitted field decodes as
	// false. Record whether the caller sent it: a partial update (e.g. MTU
	// only) must keep the stored AmneziaWG state, not turn the interface
	// into vanilla WireGuard.
	obfuscationSent := jsonHasKey(body, "obfuscation_enabled")

	defer lockChange("wireguard-interface", interfaceID)()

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
	var existingTable string
	err := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceForUpdateRow(r.Context(), interfaceID).Scan(
		&agentID, &interfaceName, &privateKeyEncrypted,
		&existingListenPort, &existingMTU, &existingFwMark,
		&existingAddress, &existingDNS, &existingDescription,
		&existingAutostart,
		&existingPreUp, &existingPostUp, &existingPreDown, &existingPostDown,
		&existingRole, &existingMode,
		&existingProviderID, &existingRoutingPolicy,
		&existingTable)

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
	// The update always works on the stored name. A changed name here used
	// to be stored nowhere (DB-only save) or brought up a SECOND interface
	// under the new name while the old one kept running. Renaming is
	// POST /api/v1/interfaces/{id}/rename (site + references).
	if req.InterfaceName != "" && req.InterfaceName != interfaceName {
		respondWithError(w, http.StatusBadRequest, "The interface name cannot be changed here; use the rename action", nil)
		return
	}
	req.InterfaceName = interfaceName

	// Decrypt and set PrivateKey from DB if not provided in request.
	// The frontend never sends the PrivateKey (security). Without this,
	// the config generator produces configs without PrivateKey → interface fails to start.
	// The stored key is a master-key OR an agent-key envelope. If neither
	// opens it, stop: deploying the config without a PrivateKey takes the
	// interface down for every client.
	if req.PrivateKey == "" && privateKeyEncrypted.Valid && privateKeyEncrypted.String != "" && g.agentKeyManager != nil {
		decryptedKey, decErr := g.agentKeyManager.decryptSecretStrict(agentID, privateKeyEncrypted.String)
		if decErr != nil {
			logger.Error("Failed to decrypt private key for %s: %v (update not deployed)", interfaceName, decErr)
			respondWithError(w, http.StatusInternalServerError, "Cannot decrypt the interface private key; the update was not deployed", nil)
			return
		}
		req.PrivateKey = decryptedKey
	}

	// Merge missing scalar/slice fields from DB into req so partial PUTs do not
	// collapse to Go-zero values when the config generator runs. Without this an
	// obfuscation-only PUT would re-render the conf with ListenPort=0 (ephemeral),
	// no Address line, and InterfaceRole/Mode="" (legacy path drops overlay_clients
	// PostUp / table-100 route). Hook + overlay fields MUST round-trip too — the
	// agent-push UPDATE below writes them with no COALESCE, so an empty req would
	// clobber the DB (the AmneziaWG post_up=NULL / overlay_provider=NULL regression).
	// Frontend omits these on partial updates; zero/nil means "keep DB value".
	// Rules + the Address/DNS split-trim-keep-empty live in
	// services.MergeWGInterfaceUpdate. AgentID/InterfaceName were merged above
	// (before the private-key decrypt) and stay inline.
	merged := services.MergeWGInterfaceUpdate(
		services.WGInterfaceUpdateFields{
			ListenPort:                 req.ListenPort,
			MTU:                        req.MTU,
			Address:                    req.Address,
			DNS:                        req.DNS,
			InterfaceRole:              req.InterfaceRole,
			InterfaceMode:              req.InterfaceMode,
			PreUp:                      req.PreUp,
			PostUp:                     req.PostUp,
			PreDown:                    req.PreDown,
			PostDown:                   req.PostDown,
			OverlayRoutingPolicy:       req.OverlayRoutingPolicy,
			OverlayProviderInterfaceID: req.OverlayProviderInterfaceID,
		},
		services.WGInterfaceExistingValues{
			ListenPort:             existingListenPort,
			MTU:                    existingMTU,
			Address:                existingAddress,
			DNS:                    existingDNS,
			InterfaceRole:          existingRole,
			InterfaceMode:          existingMode,
			PreUp:                  existingPreUp,
			PostUp:                 existingPostUp,
			PreDown:                existingPreDown,
			PostDown:               existingPostDown,
			OverlayRoutingPolicy:   existingRoutingPolicy,
			OverlayProviderIDValid: existingProviderID.Valid,
			OverlayProviderID:      int(existingProviderID.Int64),
		},
	)
	req.ListenPort = merged.ListenPort
	req.MTU = merged.MTU
	req.Address = merged.Address
	req.DNS = merged.DNS
	req.InterfaceRole = merged.InterfaceRole
	req.InterfaceMode = merged.InterfaceMode
	req.PreUp = merged.PreUp
	req.PostUp = merged.PostUp
	req.PreDown = merged.PreDown
	req.PostDown = merged.PostDown
	req.OverlayRoutingPolicy = merged.OverlayRoutingPolicy
	req.OverlayProviderInterfaceID = merged.OverlayProviderInterfaceID

	// Role+Mode validation. We only re-validate when the operator actually
	// changes role / mode / listen_port — otherwise an UPDATE that touches
	// unrelated fields (e.g. obfuscation profile switch, MTU change) would
	// retroactively reject interfaces that pre-date this validator or that
	// the validator is too strict about (server-mode with peer endpoints
	// is legitimate for overlay_clients shielding scenarios). hasEndpoints
	// is loaded from DB.
	idInt, _ := strconv.Atoi(interfaceID)

	// Keep the stored AmneziaWG state when the request does not carry it.
	// Both the DB write and the rendered config below read req, so without
	// this an MTU-only update stored obfuscation_enabled=false and deployed
	// vanilla WireGuard (the agent then deleted the AmneziaWG config).
	storedObfuscation, storedObfuscationConfig, obfErr := g.loadInterfaceObfuscation(r.Context(), idInt)
	if obfErr != nil {
		logger.Error("Failed to load AmneziaWG state for interface %s: %v (update not deployed)", interfaceName, obfErr)
		respondWithError(w, http.StatusInternalServerError, "Cannot load the stored AmneziaWG settings; the update was not deployed", nil)
		return
	}
	if !obfuscationSent {
		req.ObfuscationEnabled = storedObfuscation
		req.ObfuscationConfig = storedObfuscationConfig
	}
	// The agent refuses to turn an AmneziaWG interface into vanilla
	// WireGuard unless told so; only an explicit obfuscation_enabled=false
	// on an interface stored as AmneziaWG confirms that.
	allowObfuscationRemoval := obfuscationSent && !req.ObfuscationEnabled && storedObfuscation

	if err := validateWireGuardConfigValues(req.ListenPort, req.MTU, req.DNS); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	// AmneziaWG values are checked before the deploy (they used to be checked
	// after the agent had already applied the new conf).
	if _, err := serializeObfuscationConfig(req.ObfuscationEnabled, req.ObfuscationConfig); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// The operator's own hook commands: sent keys win, otherwise the stored
	// ones are kept and re-rendered with the generated hooks.
	storedHooks, hookErr := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceCustomHooks(r.Context(), interfaceID)
	if hookErr != nil {
		logger.Error("Failed to load custom hooks for interface %s: %v", interfaceName, hookErr)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the interface's custom hooks", nil)
		return
	}
	effHooks := storedHooks
	if req.CustomPostUp != nil {
		effHooks.PostUp = strings.TrimSpace(*req.CustomPostUp)
	}
	if req.CustomPreDown != nil {
		effHooks.PreDown = strings.TrimSpace(*req.CustomPreDown)
	}
	if req.CustomPostDown != nil {
		effHooks.PostDown = strings.TrimSpace(*req.CustomPostDown)
	}
	req.CustomPostUp, req.CustomPreDown, req.CustomPostDown = &effHooks.PostUp, &effHooks.PreDown, &effHooks.PostDown
	customHooksChanged := effHooks != storedHooks

	// autostart is a plain bool as well: an omitted field must keep the stored
	// value. A changed value has to reach the site's systemd unit; before, only
	// the row changed and the heartbeat reconcile set it back within a minute.
	if !jsonHasKey(body, "autostart") {
		req.Autostart = existingAutostart
	}
	if req.Autostart != existingAutostart {
		if err := g.setWireGuardAutostartOnSite(agentID, interfaceName, req.Autostart, req.ObfuscationEnabled); err != nil {
			logger.Error("WireGuard %s: autostart change not applied on site: %v", interfaceName, err)
			if isAgentOffline(err) {
				respondSiteOffline(w)
				return
			}
			respondWithError(w, http.StatusBadGateway, "Autostart could not be changed on the site: "+err.Error(), nil)
			return
		}
	}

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
			_ = repository.NewWireGuardSQL(g.dbManager.GetDB()).CountPeersWithEndpointRow(r.Context(), idInt).Scan(&peerEndpointCount)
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
		_ = repository.NewWireGuardSQL(g.dbManager.GetDB()).GetOverlayProviderInterfaceIDRow(r.Context(), idInt).Scan(&existingOverlayProviderID)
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
	// The AmneziaWG state is rendered into the conf and selects wg-quick vs
	// awg-quick, so a change to it needs a deploy, not a DB-only write.
	dbOnlyChange := sameObfuscation(req.ObfuscationEnabled, req.ObfuscationConfig, storedObfuscation, storedObfuscationConfig) &&
		req.ListenPort == existingListenPort &&
		req.MTU == existingMTU &&
		req.FwMark == existingFwMark &&
		wireguardTableValue(req.Table) == wireguardTableValue(existingTable) &&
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
	if customHooksChanged {
		dbOnlyChange = false
	}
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

		dbErr := repository.NewWireGuardSQL(g.dbManager.GetDB()).UpdateInterfaceCrudPartial(r.Context(),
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

		userEmail := r.Context().Value(ctxKeyUserEmail)
		userID := r.Context().Value(ctxKeyUserID)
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
	peerConfigs, peerErr := g.buildPeerConfigsForInterface(r.Context(), interfaceID, agentID)
	if peerErr != nil {
		// A config without the peers (or without their PSKs) disconnects
		// every client, so do not deploy it.
		logger.Error("Failed to build peers for interface %s: %v (update not deployed)", interfaceID, peerErr)
		respondWithError(w, http.StatusInternalServerError, "Cannot build the peer configuration; the update was not deployed", nil)
		return
	} else if peerConfigs != "" {
		configContent = configContent + "\n" + peerConfigs
	}

	// Send command to agent
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondSiteOffline(w)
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
				"interface":                 req.InterfaceName,
				"config":                    configContent,
				"obfuscation_enabled":       req.ObfuscationEnabled,
				"allow_obfuscation_removal": allowObfuscationRemoval,
				// Authoritative role/MTU so the agent classifies the interface by
				// data, not by parsing the name (interface_registry / name-agnostic).
				"interface_role": req.InterfaceRole,
				"mtu":            req.MTU,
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

	dbErr := repository.NewWireGuardSQL(g.dbManager.GetDB()).UpdateInterfaceCrudFull(r.Context(),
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
	if customHooksChanged {
		if stored, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceCustomHooks(r.Context(), interfaceID, effHooks); err != nil {
			logger.Warning("Interface %s: custom hooks applied but not stored: %v", interfaceName, err)
		} else if !stored {
			logger.Warning("Interface %s: custom hooks applied but not stored (migration 20261221180000 not applied)", interfaceName)
		}
	}

	// A TCP tunnel forwards to the interface's listen port; after a port
	// change the agent must get the tunnels again (the tunnel query reads the
	// current port).
	if req.ListenPort > 0 && req.ListenPort != existingListenPort && !testing.Testing() {
		go g.pushTCPTunnelsToAgent(agentID)
	}

	if newAddressStr != existingAddress {
		// The site's DNS server listens on the new address only after its
		// settings are sent again.
		g.RequestDebouncedDNSSync(agentID)
	}

	// Log system activity event for interface update
	userEmail := r.Context().Value(ctxKeyUserEmail)
	userID := r.Context().Value(ctxKeyUserID)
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

// sameObfuscation reports whether two AmneziaWG states render the same conf.
func sameObfuscation(aEnabled bool, a *entities.AWGObfuscationConfig, bEnabled bool, b *entities.AWGObfuscationConfig) bool {
	if aEnabled != bEnabled {
		return false
	}
	if !aEnabled {
		return true
	}
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// jsonHasKey reports whether the top-level JSON object in body has key.
func jsonHasKey(body []byte, key string) bool {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return false
	}
	_, ok := fields[key]
	return ok
}

// loadInterfaceObfuscation returns the stored AmneziaWG state of a WireGuard
// interface. An enabled interface without a parseable config is an error:
// rendering it would silently drop the obfuscation.
func (g *Gateway) loadInterfaceObfuscation(ctx context.Context, interfaceID int) (bool, *entities.AWGObfuscationConfig, error) {
	var enabled bool
	var raw []byte
	if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceObfuscationConfigRow(ctx, interfaceID).Scan(&enabled, &raw); err != nil {
		return false, nil, fmt.Errorf("read obfuscation state: %w", err)
	}
	if !enabled {
		return false, nil, nil
	}
	if len(raw) == 0 {
		return false, nil, fmt.Errorf("obfuscation_enabled=true but obfuscation_config is empty")
	}
	var cfg entities.AWGObfuscationConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return false, nil, fmt.Errorf("parse obfuscation_config: %w", err)
	}
	return true, &cfg, nil
}

// buildPeerConfigsForInterface loads all peers from DB and generates WireGuard
// [Peer] blocks. PresharedKeys are decrypted with the master key or the
// interface agent's key; a PSK that neither opens is an error, because a peer
// without its PSK cannot complete a handshake.
// This is called during interface updates to preserve existing peer configurations.
func (g *Gateway) buildPeerConfigsForInterface(ctx context.Context, interfaceID, agentID string) (string, error) {
	var result strings.Builder
	count := 0
	rows, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).ListPeerConfigsForInterfaceRows(ctx, interfaceID)
	if err = readRows(rows, err, func() error {
		var pubkey, allowedIPs, endpoint, pskEncrypted string
		var keepalive int
		if err := rows.Scan(&pubkey, &allowedIPs, &endpoint, &pskEncrypted, &keepalive); err != nil {
			return err
		}
		if pubkey == "" {
			return nil
		}

		result.WriteString("\n[Peer]\n")
		result.WriteString(fmt.Sprintf("PublicKey = %s\n", pubkey))

		// Decrypt PresharedKey if present
		if pskEncrypted != "" && g.agentKeyManager != nil {
			psk, err := g.agentKeyManager.decryptSecretStrict(agentID, pskEncrypted)
			if err != nil {
				return fmt.Errorf("decrypt preshared key of peer %s: %w", pubkey, err)
			}
			result.WriteString(fmt.Sprintf("PresharedKey = %s\n", psk))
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
		return nil
	}); err != nil {
		return "", fmt.Errorf("read peers: %w", err)
	}

	logger.Info("Built %d peer configs for interface %s", count, interfaceID)
	return result.String(), nil
}

// HandleDeleteInterface deletes interface via agent command
// Supports ?force=true to delete orphaned DB entries without agent communication
func (g *Gateway) HandleDeleteInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	ifID, _ := strconv.Atoi(interfaceID)
	if !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", ifID) {
		return
	}

	forceDelete := r.URL.Query().Get("force") == "true"

	// Get interface details
	var agentID, interfaceName, interfaceRole string
	err := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceAgentNameRoleRow(r.Context(), interfaceID).Scan(&agentID, &interfaceName, &interfaceRole)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	if g.deleteBlockedByDomainRouting(w, r, repository.WireGuardInterface, ifID, "An exit of this interface") {
		return
	}

	// For overlay interfaces, handle cleanup locally (managed by gateway, not agent)
	if interfaceRole == "overlay" {
		logger.Info("Deleting overlay interface %s - stopping and cleaning up", interfaceName)

		// Get all peers for this interface to clean up their namespaces
		rows, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).ListOverlayPeerNamespacesRows(r.Context(), interfaceID)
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
					stopCmd := execCommand("sudo", "ip", "netns", "exec", namespace.String, "wg-quick", "down", peerInterfaceName)
					if err := stopCmd.Run(); err != nil {
						logger.Warning("Failed to stop WireGuard in namespace %s: %v", namespace.String, err)
					}

					// Delete namespace
					// #nosec G204 -- namespace is validated string from database
					nsDelCmd := execCommand("sudo", "ip", "netns", "del", namespace.String)
					if err := nsDelCmd.Run(); err != nil {
						logger.Warning("Failed to delete namespace %s: %v", namespace.String, err)
					}

					// Delete veth pair
					vethName := fmt.Sprintf("veth0-p%d", peerID)
					// #nosec G204 -- vethName is constructed from validated peerID integer
					vethDelCmd := execCommand("sudo", "ip", "link", "del", vethName)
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
						rmCmd := execCommand("sudo", "rm", "-f", configPath)
						if err := rmCmd.Run(); err != nil {
							logger.Warning("Failed to remove config file %s: %v", configPath, err)
						}
					}
				}
			}
		}
		logIncompleteRead("the peer namespaces to clean up", rows, err)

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
				stopCmd := execCommand("sudo", quickBin, "down", interfaceName)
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
					altStopCmd := execCommand("sudo", altBin, "down", interfaceName)
					if altErr := altStopCmd.Run(); altErr != nil {
						logger.Warning("Fallback %s down also failed for %s: %v", altBin, interfaceName, altErr)
					}
				}
				// Remove config file (use sudo rm for permission)
				// #nosec G204 -- configPath is constructed from predefined paths and validated interfaceName
				rmCmd := execCommand("sudo", "rm", "-f", configPath)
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
			respondSiteOfflineWith(w, "The site is offline. Use ?force=true to remove the interface from the console only.")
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
	ifIDInt, _ := strconv.Atoi(interfaceID)
	wgRepo := repository.NewWireGuardSQL(g.dbManager.GetDB())
	if err = wgRepo.DeletePeersByInterfaceID(r.Context(), ifIDInt); err != nil {
		logger.Warning("Failed to delete peers for interface %s: %v", interfaceID, err)
	}

	// Delete from database
	err = wgRepo.DeleteInterface(r.Context(), ifIDInt)
	if err != nil {
		logger.Error("Failed to delete interface from database: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete interface from database", nil)
		return
	}

	logger.Info("Deleted interface %s from agent %s", interfaceName, agentID)

	// Log system activity event for interface deletion
	userEmail := r.Context().Value(ctxKeyUserEmail)
	userID := r.Context().Value(ctxKeyUserID)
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
