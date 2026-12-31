package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetPeers returns all peers with their interface information

func (g *Gateway) HandleGetPeers(w http.ResponseWriter, r *http.Request) {
	if g.dbManager == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	// Query all peers with interface details and connection status.
	// is_connected comes directly from wireguard_peers (set by
	// database_metrics_writer.go based on handshake < 180s); the
	// LEFT JOIN LATERAL pulls the latest peer_traffic_metrics row
	// for handshake/rx/tx. SQL now lives in ListPeersWithDetailsRows.
	rows, err := repository.NewWireGuardSQL(db).ListPeersWithDetailsRows(r.Context())
	if err != nil {
		logger.Info("Failed to query peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query peers", nil)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	// Peers whose config the agent saw in use on two devices recently. A failed
	// lookup only hides the hint; the list itself must still load.
	conflicts, conflictErr := repository.NewWireGuardSQL(db).ListRecentEndpointConflicts(r.Context(), endpointConflictDisplayHours)
	if conflictErr != nil {
		logger.Warning("Failed to read peer endpoint conflicts: %v", conflictErr)
	}

	var peers []map[string]interface{}
	for rows.Next() {
		// Scan the wide peer+interface+metrics row into a typed PeerRow; the
		// list query's column order ends ...interface_role, interface_mtu,
		// dns_only, interface_address.
		var row services.PeerRow
		if err := rows.Scan(
			&row.ID, &row.PeerName, &row.PublicKey, &row.AllowedIPsRaw, &row.Endpoint,
			&row.PersistentKeepalive, &row.PresharedKeyEncrypted, &row.CreatedAt, &row.UpdatedAt,
			&row.PeerType, &row.UserID, &row.WgInterfaceIP, &row.PeerNetworks, &row.ServerNetworks,
			&row.InConfigFile, &row.InterfaceID, &row.InterfaceName, &row.AgentID, &row.InterfaceStatus,
			&row.IsConnected, &row.LastHandshakeTime, &row.TransferRx, &row.TransferTx, &row.LatencyMs,
			&row.HealthStatus, &row.ExpiresAt, &row.InterfaceRole, &row.InterfaceMTU, &row.DNSOnly,
			&row.InterfaceAddress,
		); err != nil {
			logger.Info("Failed to scan peer row: %v", err)
			continue
		}

		// 28-key base shared with HandleGetPeer (services); this handler adds
		// the system-coupled mtu_warning below.
		peer := services.BuildPeerBaseResponse(row)
		peer["mtu_warning"] = nil
		peer["endpoint_conflict_at"] = nil
		if at, ok := conflicts[row.ID]; ok && at.Valid {
			peer["endpoint_conflict_at"] = at.Time
		}

		// Calculate MTU warning only for overlay_clients with actual fragmentation evidence.
		// Skip overlay_providers (server-to-server tunnels, MTU managed server-side).
		if row.InterfaceRole == "overlay_clients" && row.InterfaceMTU > services.RecommendedMTU(row.InterfaceRole) {
			recommended := services.RecommendedMTU(row.InterfaceRole)
			// Check for actual fragmentation evidence from agent metrics
			hasFragmentation := false
			if g.mtuFragHandler != nil {
				if stats := g.mtuFragHandler.GetFragStats(row.AgentID); stats != nil {
					if ifStat, ok := stats.PerInterface[row.InterfaceName]; ok {
						hasFragmentation = ifStat.TxErrors > 0 || ifStat.TxDropped > 0
					}
					if stats.IPFragFails > 0 {
						hasFragmentation = true
					}
				}
			}
			if hasFragmentation {
				severity := "warning"
				if row.InterfaceMTU-recommended > 60 {
					severity = "critical"
				}
				peer["mtu_warning"] = map[string]interface{}{
					"severity":        severity,
					"interface_mtu":   row.InterfaceMTU,
					"recommended_mtu": recommended,
				}
			}
		}

		peers = append(peers, peer)
	}
	if err := rows.Err(); err != nil {
		logger.Info("Failed to query peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query peers", nil)
		return
	}

	if peers == nil {
		peers = []map[string]interface{}{}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, peers)
}

// HandleGetPeer returns a single peer by id with the same field shape as
// HandleGetPeers. Lets callers (e.g. the unified exit-point edit modal) skip
// the full-list scan when they only need one row.
func (g *Gateway) HandleGetPeer(w http.ResponseWriter, r *http.Request) {
	if g.dbManager == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	peerID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || peerID <= 0 {
		respondWithError(w, http.StatusBadRequest, "Invalid peer id", nil)
		return
	}

	row := repository.NewWireGuardSQL(db).GetPeerWithDetailsRow(r.Context(), peerID)

	// Scan into a typed PeerRow (shared with HandleGetPeers). This query's
	// column order ends ...interface_role, dns_only, interface_address,
	// obfuscation_overrides (no interface_mtu); the AWG per-peer override JSONB
	// is scanned separately.
	var pr services.PeerRow
	var obfuscationOverridesRaw []byte
	if err := row.Scan(
		&pr.ID, &pr.PeerName, &pr.PublicKey, &pr.AllowedIPsRaw, &pr.Endpoint,
		&pr.PersistentKeepalive, &pr.PresharedKeyEncrypted, &pr.CreatedAt, &pr.UpdatedAt,
		&pr.PeerType, &pr.UserID, &pr.WgInterfaceIP, &pr.PeerNetworks, &pr.ServerNetworks,
		&pr.InConfigFile, &pr.InterfaceID, &pr.InterfaceName, &pr.AgentID, &pr.InterfaceStatus,
		&pr.IsConnected, &pr.LastHandshakeTime, &pr.TransferRx, &pr.TransferTx, &pr.LatencyMs,
		&pr.HealthStatus, &pr.ExpiresAt, &pr.InterfaceRole, &pr.DNSOnly, &pr.InterfaceAddress,
		&obfuscationOverridesRaw,
	); err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "Peer not found", nil)
			return
		}
		logger.Info("HandleGetPeer scan failed for %d: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query peer", nil)
		return
	}

	// 28-key base shared with HandleGetPeers (services); this handler adds the
	// per-peer obfuscation overrides below.
	peer := services.BuildPeerBaseResponse(pr)
	peer["obfuscation_overrides"] = nil
	// Decode the raw JSONB into a generic object so the response shape
	// matches the WireGuardPeerEditModal's expectation (object with jc/jmin/jmax
	// or null). Null / empty / malformed values surface as null so the edit
	// modal treats the peer as "inheriting interface defaults" — same as the
	// pre-AWG default behaviour, no UI regression.
	if len(obfuscationOverridesRaw) > 0 && string(obfuscationOverridesRaw) != "null" {
		var overrides interface{}
		if uErr := json.Unmarshal(obfuscationOverridesRaw, &overrides); uErr == nil {
			peer["obfuscation_overrides"] = overrides
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, peer)
}

// HandleUpdatePeer updates a peer. What also exists on the site (addresses,
// keepalive, endpoint) is changed there first; if the site does not take it,
// nothing is saved. A field that is not sent keeps its stored value.
func (g *Gateway) HandleUpdatePeer(w http.ResponseWriter, r *http.Request) {
	if g.dbManager == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	// Get peer ID from URL
	vars := mux.Vars(r)
	peerIDStr := vars["id"]
	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	if !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", resolveWGPeerInterface(r.Context(), db, peerID)) {
		return
	}

	// Parse request body
	var updateData struct {
		PeerName            string     `json:"peer_name"`
		PeerType            string     `json:"peer_type"`
		PublicKey           string     `json:"public_key"`
		AllowedIPs          []string   `json:"allowed_ips"`
		WgInterfaceIP       *string    `json:"wg_interface_ip"`
		WgInterfaceIPv6     *string    `json:"wg_interface_ipv6"`
		PeerNetworks        *string    `json:"peer_networks"`
		ServerNetworks      *string    `json:"server_networks"`
		Endpoint            *string    `json:"endpoint"`
		PersistentKeepalive *int       `json:"persistent_keepalive"`
		PresharedKey        string     `json:"preshared_key"`
		UserID              *string    `json:"user_id"`      // null = no user
		ExpiresAt           *time.Time `json:"expires_at"`   // null = permanent, ISO8601 = TTL
		ClearExpiry         bool       `json:"clear_expiry"` // true = remove expiry (make permanent)
		DNSOnly             *bool      `json:"dns_only"`     // true = exit used only for DNS routing, excluded from overlay routing
		// AmneziaWG per-peer override of Jc/Jmin/Jmax. Pointer-to-RawMessage
		// so we can distinguish:
		//   - field absent in JSON -> ObfuscationOverrides == nil (don't touch DB column)
		//   - field present as null -> *ObfuscationOverrides is JSON null (clear DB column to NULL)
		//   - field present as object -> persist as JSONB
		// The actual shape (only Jc/Jmin/Jmax keys) is validated at config-emit
		// time by entities.AWGPeerObfuscationOverrides.UnmarshalJSON.
		ObfuscationOverrides *json.RawMessage `json:"obfuscation_overrides,omitempty"`
	}

	body, err := io.ReadAll(r.Body)
	// sent tells a field that is null from one that was left out.
	var sent map[string]json.RawMessage
	if err != nil || json.Unmarshal(body, &updateData) != nil || json.Unmarshal(body, &sent) != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if raw, ok := sent["obfuscation_overrides"]; ok && updateData.ObfuscationOverrides == nil {
		updateData.ObfuscationOverrides = &raw
	}
	if k := updateData.PersistentKeepalive; k != nil && (*k < 0 || *k > 65535) {
		respondWithError(w, http.StatusBadRequest, "persistent_keepalive must be between 0 and 65535", nil)
		return
	}

	// Validate peer_type if provided (canonical set + normalization in services).
	updateData.PeerType = services.NormalizeWGPeerType(updateData.PeerType)

	// Get current peer_type, peer_name, and wg_interface_ip from database
	// vpn_exit peers MUST preserve wg_interface_ip (tunnel address for VPN config)
	// vpn_exit peers CANNOT be renamed via this endpoint - use /api/v1/peers/{id}/rename instead
	var currentPeerType string
	var currentPeerName string
	var existingWgInterfaceIP sql.NullString
	err = repository.NewWireGuardSQL(db).GetPeerTypeNameAndIPRow(r.Context(), peerID).
		Scan(&currentPeerType, &currentPeerName, &existingWgInterfaceIP)
	if err != nil {
		logger.Info("Failed to get current peer data for %d: %v", peerID, err)
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}

	// CRITICAL: Block peer_name changes for vpn_exit peers via this endpoint
	// vpn_exit peers require full namespace/config file rename via agent
	// This prevents database-only updates that leave filesystem in inconsistent state
	if services.ShouldBlockVPNExitRename(currentPeerType, updateData.PeerName, currentPeerName) {
		logger.Warning("Blocked attempt to rename vpn_exit peer %d from '%s' to '%s' via general update endpoint",
			peerID, currentPeerName, updateData.PeerName)
		respondWithError(w, http.StatusBadRequest, "vpn_exit peers cannot be renamed via this endpoint. Use PUT /api/v1/peers/{id}/rename instead", nil)
		return
	}

	unlock := lockWGPeer(peerID)
	defer unlock()

	// The peer as the site has it, before the update.
	cur, err := loadWGPeerTunnel(r.Context(), db, peerID)
	if err != nil {
		logger.Error("Failed to load peer %d for update: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load peer", nil)
		return
	}
	// The exit's tunnel values before the update: a change is applied to the
	// running exit below (exit_tunnel_apply.go).
	exitBefore, _ := readExitTunnelValues(r.Context(), db, peerID)

	// Determine effective peer_type (use new if provided, else keep existing)
	effectivePeerType := services.ResolveEffectivePeerType(updateData.PeerType, currentPeerType)

	addresses := services.MergeWGInterfaceIPsIntoAllowedIPs(updateData.AllowedIPs, updateData.WgInterfaceIP, updateData.WgInterfaceIPv6)

	// Determine effective expires_at value
	// ClearExpiry = true -> set to NULL (permanent), ExpiresAt set -> use it, otherwise keep existing
	var expiresAtParam interface{}
	if updateData.ClearExpiry {
		expiresAtParam = nil // Explicitly set to NULL (permanent)
	} else if updateData.ExpiresAt != nil {
		if ve := services.ValidateExpiresAtFuture(updateData.ExpiresAt, time.Now()); ve != nil {
			respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
			return
		}
		expiresAtParam = updateData.ExpiresAt
	}

	// If only dns_only was sent (no other fields changed), skip the main update query
	isDNSOnlyUpdate := services.IsDNSOnlyUpdate(services.PeerUpdateChangeSet{
		DNSOnlySet:    updateData.DNSOnly != nil,
		PeerName:      updateData.PeerName,
		PeerType:      updateData.PeerType,
		AllowedIPsLen: len(addresses),
		ExpiresAtSet:  updateData.ExpiresAt != nil,
		ClearExpiry:   updateData.ClearExpiry,
	}) && len(sent) == 1
	if isDNSOnlyUpdate {
		err := repository.NewWireGuardSQL(db).SetPeerDNSOnly(r.Context(), peerID, *updateData.DNSOnly)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to update dns_only", nil)
			return
		}
		logger.Info("Updated peer %d dns_only=%v (dns_only-only update)", peerID, *updateData.DNSOnly)
		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"peer_id": peerID,
			"message": "Peer metadata updated successfully",
		})
		return
	}

	// An omitted name keeps the stored one. The console's vpn_exit rename flow
	// renames through /rename first and then sends the remaining fields without
	// peer_name; writing "" here blanked the name the exit's namespace is keyed
	// on. Likewise an omitted type keeps the stored type.
	effectivePeerName := updateData.PeerName
	if effectivePeerName == "" {
		effectivePeerName = currentPeerName
	}

	next, err := planWGPeerUpdate(r.Context(), db, cur, addresses, updateData.PeerNetworks, updateData.PersistentKeepalive, updateData.Endpoint)
	if err != nil {
		var input wgPeerInputError
		if errors.As(err, &input) {
			respondWithError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
		logger.Error("Failed to check the addresses of peer %d: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to check the peer's addresses", nil)
		return
	}
	if updateData.ServerNetworks != nil {
		next.serverNetworks = *updateData.ServerNetworks
	}
	userID := cur.userID
	if _, ok := sent["user_id"]; ok {
		userID = sql.NullString{}
		if updateData.UserID != nil && *updateData.UserID != "" {
			userID = sql.NullString{String: *updateData.UserID, Valid: true}
		}
	}
	if updateData.ClearExpiry {
		next.expiresAt = sql.NullTime{}
	} else if updateData.ExpiresAt != nil {
		next.expiresAt = sql.NullTime{Time: *updateData.ExpiresAt, Valid: true}
	}
	allowedIPsStr := strings.Join(next.allowedIPs, ",")
	addressesChanged := !sameWGEntries(next.allowedIPs, cur.allowedIPs)

	// Overrides only make sense when the parent interface is obfuscated.
	// Clearing them is always allowed.
	if raw := updateData.ObfuscationOverrides; raw != nil && !cur.obfuscated && !services.IsObfuscationOverrideClear(string(*raw)) {
		respondWithError(w, http.StatusBadRequest,
			"obfuscation_overrides may only be set when the parent interface has obfuscation_enabled=true", nil)
		return
	}

	// The site first: if it does not take the change, nothing is saved and the
	// console keeps showing what is really in effect.
	onSite, err := g.changeWGPeerOnSite(cur, next)
	if err != nil {
		logger.Error("Peer %d not updated, the site did not apply the change: %v", peerID, err)
		respondAgentCommandError(w, err)
		return
	}

	// Update peer in database (metadata only - NEVER update keys!)
	// public_key and preshared_key_encrypted are NEVER updated for security reasons
	var result sql.Result
	wgRepo := repository.NewWireGuardSQL(db)
	if updateData.ClearExpiry || updateData.ExpiresAt != nil {
		result, err = wgRepo.UpdatePeerMetadataWithExpiry(r.Context(),
			effectivePeerName,
			effectivePeerType,
			allowedIPsStr,
			nullIfEmpty(next.wgInterfaceIP),
			next.peerNetworks,
			next.serverNetworks,
			next.endpoint,
			next.keepalive,
			userID,
			expiresAtParam,
			time.Now(),
			peerID,
		)
	} else {
		// No expiry change — preserve existing value
		result, err = wgRepo.UpdatePeerMetadataNoExpiry(r.Context(),
			effectivePeerName,
			effectivePeerType,
			allowedIPsStr,
			nullIfEmpty(next.wgInterfaceIP),
			next.peerNetworks,
			next.serverNetworks,
			next.endpoint,
			next.keepalive,
			userID,
			time.Now(),
			peerID,
		)
	}

	if err != nil {
		logger.Info("Failed to update peer %d: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update peer", nil)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logger.Info("Failed to get rows affected: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to verify update", nil)
		return
	}

	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}

	unlock()

	// The other clients of an enrolled device share its owner and end of access.
	if userID != cur.userID || updateData.ClearExpiry || updateData.ExpiresAt != nil {
		if err := g.syncConnectDeviceClients(context.WithoutCancel(r.Context()), peerID); err != nil {
			logger.Error("Peer %d: its OpenVPN and IPSec clients were not updated: %v", peerID, err)
			respondWithError(w, http.StatusBadGateway, "Saved, but the device's OpenVPN and IPSec clients were not updated: "+err.Error(), nil)
			return
		}
	}

	if onSite && !cur.inConfig {
		if flagErr := wgRepo.SetPeerInConfigFile(r.Context(), peerID, true); flagErr != nil {
			logger.Warning("in_config_file of peer %d not set: %v - the next WireGuard sync corrects it", peerID, flagErr)
		}
	}

	// A new owner or address brings different network access grants: push the
	// access rules now instead of leaving the old ones in place until the next
	// sync.
	if userID != cur.userID || addressesChanged {
		go g.syncNetworkAccessToAllAgents()
	}
	if addressesChanged {
		go g.refreshWebPKINginx()
	}

	// Update dns_only flag if provided (separate query to avoid breaking existing update logic)
	if updateData.DNSOnly != nil {
		err := repository.NewWireGuardSQL(db).SetPeerDNSOnly(r.Context(), peerID, *updateData.DNSOnly)
		if err != nil {
			logger.Info("Failed to update dns_only for peer %d: %v", peerID, err)
		} else {
			logger.Info("Updated peer %d dns_only=%v", peerID, *updateData.DNSOnly)
		}
	}

	// Update AmneziaWG per-peer obfuscation override (Jc/Jmin/Jmax) if the
	// field was present in the request payload. We use a separate query so
	// existing UPDATE logic and parameter layouts remain untouched.
	//
	//   - field absent  -> ObfuscationOverrides == nil   -> skip (leave DB row alone)
	//   - explicit null -> raw bytes == "null"           -> set column to SQL NULL (clear override)
	//   - object        -> persist raw JSON as JSONB     -> peer overrides interface defaults
	//
	// Final-stage validation (only Jc/Jmin/Jmax keys allowed per AWG spec)
	// happens at config-emit time via
	// entities.AWGPeerObfuscationOverrides.UnmarshalJSON, so storing the raw
	// bytes here is safe — bad shapes will be ignored downstream rather than
	// corrupting the .conf.
	if updateData.ObfuscationOverrides != nil {
		raw := []byte(*updateData.ObfuscationOverrides)
		isClear := services.IsObfuscationOverrideClear(string(raw))
		if isClear {
			err := repository.NewWireGuardSQL(db).ClearPeerObfuscationOverrides(r.Context(), peerID)
			if err != nil {
				logger.Info("Failed to clear obfuscation_overrides for peer %d: %v", peerID, err)
			} else {
				logger.Info("Cleared obfuscation_overrides for peer %d (peer now inherits interface defaults)", peerID)
			}
		} else {
			err := repository.NewWireGuardSQL(db).SetPeerObfuscationOverrides(r.Context(), peerID, raw)
			if err != nil {
				logger.Info("Failed to update obfuscation_overrides for peer %d: %v", peerID, err)
			} else {
				logger.Info("Updated peer %d obfuscation_overrides=%s", peerID, string(raw))
			}
		}
	}

	// An exit's endpoint and keepalive live in the config inside its
	// namespace: until now they changed only in the database.
	exitApply := g.applyExitTunnelChange(r.Context(), db, peerID, exitBefore)
	if exitApply.err != nil {
		respondWithError(w, http.StatusBadGateway, "Saved, but the exit on the site was not updated: "+exitApply.err.Error(), nil)
		return
	}
	if !exitApply.changed {
		logger.Info("Updated peer %d (site changed: %v)", peerID, onSite)
	}

	// The site's rules for active shield-provider links follow the client's
	// split networks (also when they are cleared) and its address. Not tied to
	// the request, whose context ends with the response.
	if next.serverNetworks != cur.serverNetworks || addressesChanged {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			logger.Info("Triggering Shield bypass network update for WireGuard peer %d", peerID)
			g.TriggerShieldBypassNetworkUpdateForClient(ctx, peerID, "wireguard")
		}()
	}

	message := "Peer updated"
	if onSite {
		message = "Peer updated and applied on the site"
	}
	if exitApply.changed {
		message = exitApply.message
	}
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"message":      message,
		"peer_id":      peerID,
		"exit_applied": exitApply.applied,
	})
}

// HandleDeletePeer sends delete command to agent, waits for success, then deletes from DB
func (g *Gateway) HandleDeletePeer(w http.ResponseWriter, r *http.Request) {
	if g.dbManager == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database connection not available", nil)
		return
	}

	// Get peer ID from URL
	vars := mux.Vars(r)
	peerIDStr := vars["id"]
	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	if !g.enforceNotManagedTwinClone(r.Context(), w, "wireguard", resolveWGPeerInterface(r.Context(), db, peerID)) {
		return
	}
	if g.deleteBlockedByDomainRouting(w, r, repository.WireGuardExit, peerID, "This exit") {
		return
	}

	// Get user info from context
	userEmail := r.Context().Value(ctxKeyUserEmail)
	if userEmail == nil {
		userEmail = "unknown"
	}

	// Get peer details including in_config_file flag, interface_role, and
	// pending_deletion state. If the row is already mid-deletion (operator
	// retrying after a stuck phase 2), short-circuit to a hard delete so we
	// don't leave the row half-deleted forever when the agent reply was lost
	// (e.g. agent restarted between the phase-1 mark and the phase-2 ack).
	var agentID, interfaceName, publicKey string
	var interfaceID int
	var inConfigFile, pendingDeletion bool
	var interfaceRole sql.NullString
	var networkNamespace, peerName sql.NullString
	err = repository.NewWireGuardSQL(db).GetPeerForDeleteRow(r.Context(), peerID).Scan(
		&publicKey, &inConfigFile, &pendingDeletion,
		&interfaceID, &interfaceName, &agentID,
		&interfaceRole, &networkNamespace, &peerName,
	)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}
	if err != nil {
		logger.Info("Error fetching peer details: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// A device enrolled with privycs-connect has OpenVPN and IPSec clients of
	// its own. They go first: deleting the peer alone left them working.
	if err := g.endConnectDeviceClients(context.WithoutCancel(r.Context()), peerID, agentID); err != nil {
		logger.Error("Peer %d not deleted: %v", peerID, err)
		respondWithError(w, http.StatusBadGateway, "The peer was not deleted: "+err.Error(), nil)
		return
	}

	if pendingDeletion {
		// Phase 2 never completed — force hard delete now.
		if _, hardErr := repository.NewWireGuardSQL(db).DeletePeer(r.Context(), peerID); hardErr != nil {
			logger.Error("Force-delete of stuck pending_deletion peer %d failed: %v", peerID, hardErr)
			respondWithError(w, http.StatusInternalServerError, "Failed to force-delete stuck peer", nil)
			return
		}
		logger.Info("Force-deleted peer %d that was stuck in pending_deletion (operator retry)", peerID)
		go g.refreshWebPKINginx()
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success":  true,
			"message":  "Peer was stuck pending_deletion — force-deleted",
			"orphaned": true,
		})
		return
	}

	// Special handling for overlay_providers peers
	// These peers don't have entries in the interface config file - they run in namespaces
	// CRITICAL: Use TWO-PHASE deletion just like regular peers
	if interfaceRole.Valid && interfaceRole.String == "overlay_providers" {
		logger.Info("Starting TWO-PHASE deletion for overlay provider peer %d (%s)", peerID, peerName.String)

		// PHASE 1: Mark peer for deletion (soft delete) - DO NOT DELETE YET
		err = repository.NewWireGuardSQL(db).MarkPeerPendingDeletionInactive(r.Context(), peerID)
		if err != nil {
			logger.Error("Failed to mark overlay provider peer %d for deletion: %v", peerID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to mark peer for deletion", nil)
			return
		}

		logger.Info("PHASE 1: Overlay provider peer %d marked pending_deletion=true", peerID)

		// PHASE 2: Send namespace cleanup command to agent via WebSocket
		// The agent will delete namespace and respond with success
		// Database deletion happens in handlePeerCommandResponse ONLY after agent confirms success
		logger.Info("PHASE 2: Sending delete_overlay_namespace command to agent for peer %d", peerID)

		// Determine namespace name from peer_name or network_namespace field
		namespaceName := ""
		if peerName.Valid && peerName.String != "" {
			namespaceName = fmt.Sprintf("ns-%s", peerName.String)
		} else if networkNamespace.Valid && networkNamespace.String != "" {
			namespaceName = networkNamespace.String
		}

		userEmailStr, _ := userEmail.(string)
		if userEmailStr == "" {
			userEmailStr = "unknown"
		}

		// TRACKED DISPATCH. The two-phase shape is preserved exactly: PHASE 1
		// already set pending_deletion, and the row is DELETED on the
		// command-completion hook (finalizeTrackedOverlayNamespace), not here. What
		// tracking adds is the case the legacy path could not see -- the ack that
		// never comes back. That used to strand the peer pending_deletion forever;
		// it is now a timed_out command that the DLQ can replay behind
		// OverlayNamespaceDeleteIntentHolds.
		//
		// The agent-offline check is no longer done inline: DispatchTrackedCommand
		// returns ErrAgentNotFound for it, which is handled below with the same
		// 503 + revert the inline check produced.
		_, err = g.dispatchTrackedOverlayNamespaceDelete(
			r.Context(), agentID, peerID, peerName.String, namespaceName, interfaceName,
			commandInitiatorID(r), userEmailStr,
		)
		if err != nil {
			// Dispatch failed. Revert PHASE 1 exactly as the legacy path did, so the
			// operator sees the true failure and the peer is restored. The persisted
			// commands row is the dead-letter-eligible artifact; the fence cancels a
			// stale retry once it observes the reverted (live) peer.
			logger.Error("Failed to dispatch tracked delete_overlay_namespace to agent %s: %v - reverting pending_deletion", agentID, err)
			_ = repository.NewWireGuardSQL(db).RevertPeerPendingDeletionActive(r.Context(), peerID)

			if errors.Is(err, ErrAgentNotFound) {
				respondSiteOffline(w)
			} else {
				respondWithError(w, http.StatusInternalServerError, "Failed to send cleanup command to agent", err)
			}
			return
		}

		logger.Info("Sent tracked delete_overlay_namespace command to agent %s for peer %d - waiting for confirmation", agentID, peerID)

		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": "Overlay provider peer deletion initiated - waiting for agent confirmation",
			"peer_id": peerID,
		})
		return
	}

	// TWO-PHASE COMMIT DELETION - Prevent Zombie Peers
	// PHASE 1: Mark peer for deletion (soft delete), do NOT delete yet
	err = repository.NewWireGuardSQL(db).MarkPeerPendingDeletionNotInConfig(r.Context(), peerID)
	if err != nil {
		logger.Error("Failed to mark peer %d for deletion: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to mark peer for deletion", nil)
		return
	}

	// Safe substring for logging
	keyPreview := publicKey
	if len(publicKey) > 12 {
		keyPreview = publicKey[:12] + "..."
	} else if publicKey == "" {
		keyPreview = "<empty>"
	}
	logger.Info("PHASE 1: Peer %d (%s) marked pending_deletion=true", peerID, keyPreview)

	// PHASE 2: Send the delete command to the agent and let its confirmation
	// complete the deletion (finalizeTrackedPeerRemove). This also runs for a
	// row flagged in_config_file=false whenever it has a key: several creation
	// paths (Connect enrollment, clone/move) put the peer on the live interface
	// without ever setting the flag, and treating such a row as orphaned dropped
	// it from the database while the device kept its tunnel. Removing a peer the
	// interface does not have succeeds on the agent, so asking costs nothing.
	removeOnAgent := inConfigFile || publicKey != ""
	orphanedOffline := false
	if removeOnAgent {
		logger.Info("PHASE 2: Sending remove_wireguard_peer command to agent for peer %d", peerID)

		// obfuscation_enabled tells the agent which conf dir + userspace
		// tool to use (AWG = /etc/amnezia/amneziawg/ + awg). Without it the
		// agent removes the peer from the wrong file and the running awg
		// interface keeps it (issue #10 delete failure on awgShield-style
		// obfuscated interfaces).
		obfEnabled, _ := repository.NewWireGuardSQL(db).IsInterfaceObfuscationEnabled(r.Context(), interfaceID)

		userEmailStr, _ := userEmail.(string)
		if userEmailStr == "" {
			userEmailStr = "unknown"
		}

		// TRACKED DISPATCH. Unlike the legacy fire-and-forget agent.SendMessage,
		// this persists a `commands` row BEFORE the command leaves the gateway, so
		// a lost or timed-out peer.remove becomes a real, dead-letter-eligible
		// outcome and is safely re-tried behind the PeerRemoveIntentHolds fence.
		// The two-phase shape is preserved: PHASE 1 already marked the row
		// pending_deletion, and the row is DELETED on the command-completion hook
		// (finalizeTrackedPeerRemove), not here.
		_, err = g.dispatchTrackedPeerRemove(
			r.Context(), agentID, interfaceName, publicKey, obfEnabled, peerID,
			commandInitiatorID(r), userEmailStr,
		)
		if err != nil && !inConfigFile && errors.Is(err, ErrAgentNotFound) {
			// A row the last WireGuard sync did not find on the interface, and the
			// agent is offline: keep the historical immediate delete. The tracked
			// command is persisted; when its acknowledgment times out it enters the
			// dead-letter queue, whose fenced retry (no live row remains) removes
			// the key once the agent is back.
			logger.Info("Peer %d (%s) not in config and agent %s offline, deleting from database immediately", peerID, keyPreview, agentID)
			if _, delErr := repository.NewWireGuardSQL(db).DeletePeer(r.Context(), peerID); delErr != nil {
				logger.Error("Failed to delete orphaned peer %d from database: %v", peerID, delErr)
				respondWithError(w, http.StatusInternalServerError, "Failed to delete orphaned peer from database", nil)
				return
			}
			orphanedOffline = true
			err = nil
		}
		if err != nil {
			// Dispatch failed (agent offline, or the command could not be sent):
			// revert PHASE 1 exactly as the legacy path did, so the operator sees
			// the true failure and the peer is restored. The persisted commands
			// row is the dead-letter-eligible artifact; the fence cancels a stale
			// retry once it observes the reverted (live) peer.
			logger.Error("Failed to dispatch tracked remove_wireguard_peer to agent %s: %v - reverting pending_deletion", agentID, err)
			_ = repository.NewWireGuardSQL(db).RevertPeerPendingDeletionInConfig(r.Context(), peerID)

			if errors.Is(err, ErrAgentNotFound) {
				respondSiteOffline(w)
			} else {
				respondWithError(w, http.StatusInternalServerError, "Failed to send delete command to agent", err)
			}
			return
		}

		if !orphanedOffline {
			logger.Info("Sent tracked remove_wireguard_peer command to agent %s for peer %d - waiting for confirmation", agentID, peerID)
		}
	} else {
		// Peer is ORPHANED (not in config file) - delete immediately
		logger.Info("Peer %d (%s) was ORPHANED (in_config_file=false), deleting from database immediately", peerID, keyPreview)

		_, err = repository.NewWireGuardSQL(db).DeletePeer(r.Context(), peerID)
		if err != nil {
			logger.Error("Failed to delete orphaned peer %d from database: %v", peerID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to delete orphaned peer from database", nil)
			return
		}
	}

	// Rebuild NGINX access control (deleted peer may affect allowed IPs)
	go g.refreshWebPKINginx()

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"message":  "Peer deleted successfully",
		"orphaned": !removeOnAgent || orphanedOffline,
	})
}

// finalizeTrackedPeerRemove is the CommandTracker completion hook for tracked
// peer.remove commands. It re-homes the two-phase-commit PHASE 2 finalizer onto
// the command-completion path: a tracked command reports completion keyed by
// command_id, so the legacy requestID-keyed handlePeerCommandResponse never fires
// for it.
//
//   - success: delete the peer row, exactly as handlePeerCommandResponse's
//     "delete" case does. HardDeletePeerIfPending only removes the row while it is
//     still pending_deletion, so a peer legitimately re-created in the meantime is
//     left untouched.
//   - failure: do NOTHING. The row stays pending_deletion from PHASE 1, which is
//     precisely what lets the fenced DLQ retry safely re-attempt the removal (a
//     lost peer.remove otherwise leaves a revoked peer authorized on the
//     interface). A timeout never reaches this hook at all (see CompleteCommand),
//     which yields the same "leave it pending for retry" behaviour.
//
// It is a no-op for every other command type.
func (g *Gateway) finalizeTrackedPeerRemove(cmd *Command) {
	if cmd == nil || cmd.CommandType != CommandTypePeerRemove {
		return
	}
	if cmd.Success == nil || !*cmd.Success {
		return
	}

	peerID, ok := metadataPeerID(cmd.Metadata)
	if !ok {
		logger.Error("finalizeTrackedPeerRemove: tracked peer.remove %s has no peer_id in metadata; cannot finalize deletion", cmd.ID)
		return
	}

	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		logger.Error("finalizeTrackedPeerRemove: database unavailable, cannot finalize deletion of peer %d", peerID)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).HardDeletePeerIfPending(ctx, peerID); err != nil {
		logger.Error("finalizeTrackedPeerRemove: failed to delete peer %d from database after agent confirmation: %v", peerID, err)
		return
	}

	logger.Info("finalizeTrackedPeerRemove: peer %d deleted from database after tracked peer.remove completion", peerID)

	// Preserve the audit trail the legacy fire-and-forget delete finalizer wrote
	// (websocket_special_handlers.go "delete" case). Routing peer.remove onto the
	// tracked path must not silently drop the PEER_DELETED system-activity record.
	pubKey, _ := cmd.Payload["public_key"].(string)
	iface, _ := cmd.Payload["interface"].(string)
	pkShort := pubKey
	if len(pkShort) > 12 {
		pkShort = pkShort[:12]
	}
	logger.Info("gateway: PEER_DELETED | peer_id=%d, public_key=%s, interface=%s, agent=%s, user=%s",
		peerID, pkShort, iface, cmd.AgentID, cmd.InitiatedByUsername)
	g.LogPeerDeleted(cmd.InitiatedByUserID, cmd.InitiatedByUsername, fmt.Sprintf("%d", peerID), pkShort, iface)
}

// metadataPeerID extracts the peer_id that dispatchTrackedPeerRemove stamped into
// a command's metadata, tolerating both the in-memory int and the number types a
// JSON round-trip through the commands table produces.
func metadataPeerID(metadata map[string]interface{}) (int, bool) {
	if metadata == nil {
		return 0, false
	}
	switch v := metadata["peer_id"].(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n), true
		}
	}
	return 0, false
}

// SendPeerControlCommand sends a peer control command to agent with request tracking
func (g *Gateway) SendPeerControlCommand(agentID string, peerID, interfaceID int, interfaceName, publicKey, commandType, userEmail string, command map[string]interface{}) (string, error) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		return "", fmt.Errorf("agent %s not connected", agentID)
	}

	requestID := fmt.Sprintf("peer-cmd-%d", time.Now().UnixNano())

	// Create command context for tracking
	cmdContext := &PeerCommandContext{
		RequestID:     requestID,
		PeerID:        peerID,
		InterfaceID:   interfaceID,
		InterfaceName: interfaceName,
		PublicKey:     publicKey,
		AgentID:       agentID,
		CommandType:   commandType,
		UserEmail:     userEmail,
		SentAt:        time.Now(),
	}

	// Register command for response tracking
	g.peerCommandsMutex.Lock()
	if g.peerCommands == nil {
		g.peerCommands = make(map[string]*PeerCommandContext)
	}
	g.peerCommands[requestID] = cmdContext
	g.peerCommandsMutex.Unlock()

	// Send command to agent
	msg := GatewayMessage{
		Type:      MessageTypeCommand,
		Timestamp: time.Now(),
		Data:      command,
		RequestID: requestID,
	}

	err := agent.SendCommand(msg)
	if err != nil {
		// Remove from tracking if send failed
		g.peerCommandsMutex.Lock()
		delete(g.peerCommands, requestID)
		g.peerCommandsMutex.Unlock()
		return "", err
	}

	return requestID, nil
}
