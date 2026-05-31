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

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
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

	// Query all peers with interface details and connection status
	// is_connected is calculated based on:
	// 1. peer_traffic_metrics.last_handshake for regular peers (within 3 minutes)
	// 2. wireguard_peers.is_connected for overlay peers (namespace-based) and wgShield peers
	// 3. FALLBACK: Recent peer_traffic_metrics with data transfer
	// 4. FALLBACK: wireguard_peers.is_connected set by WriteVPNMetrics (for wgShield peers)
	//
	// NOTE: We avoid LATERAL join on wireguard_metrics_timeseries for performance.
	// Instead, WriteVPNMetrics now correctly updates wireguard_peers.is_connected
	// when traffic rate > 0 is detected. This is much faster for large timeseries tables.
	query := `
		SELECT
			p.id,
			p.peer_name,
			p.public_key,
			p.allowed_ips,
			p.endpoint,
			p.persistent_keepalive,
			p.preshared_key_encrypted,
			p.created_at,
			p.updated_at,
			COALESCE(p.peer_type, 'other') as peer_type,
			p.user_id,
			p.wg_interface_ip,
			p.peer_networks,
			p.server_networks,
			COALESCE(p.in_config_file, false) as in_config_file,
			i.id as interface_id,
			i.interface_name,
			i.agent_id,
			i.status as interface_status,
			-- SIMPLE: Use database value directly. database_metrics_writer.go sets this correctly
			-- based on handshake < 180 seconds
			COALESCE(p.is_connected, false) as is_connected,
			COALESCE(tm.last_handshake, p.last_handshake) as last_handshake,
			COALESCE(tm.rx_bytes, p.rx_bytes, 0) as transfer_rx,
			COALESCE(tm.tx_bytes, p.tx_bytes, 0) as transfer_tx,
			COALESCE(p.latency_ms, 0) as latency_ms,
			COALESCE(p.health_status, 'offline') as health_status,
			p.expires_at,
			COALESCE(i.interface_role, 'server') as interface_role,
			COALESCE(i.mtu, 1420) as interface_mtu,
			COALESCE(p.dns_only, false) as dns_only,
			COALESCE(i.address, '') as interface_address
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN LATERAL (
			SELECT
				last_handshake,
				rx_bytes,
				tx_bytes,
				timestamp as metric_timestamp
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = i.agent_id
			  AND ptm.interface_name = i.interface_name
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC
			LIMIT 1
		) tm ON true
		ORDER BY i.interface_name, p.id
	`

	rows, err := db.QueryContext(r.Context(), query)
	if err != nil {
		logger.Info("Failed to query peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query peers", nil)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var peers []map[string]interface{}
	for rows.Next() {
		var (
			id, interfaceID, interfaceMTU                                int
			peerName, publicKey, agentID, interfaceName, interfaceStatus string
			peerType, interfaceRole                                      string
			userID                                                       *string
			allowedIPsRaw                                                string
			endpoint, wgInterfaceIP, peerNetworks, serverNetworks        sql.NullString
			persistentKeepalive                                          int
			presharedKeyEncrypted                                        sql.NullString
			createdAt, updatedAt, lastHandshakeTime                      interface{}
			isConnected, inConfigFile                                    bool
			transferRx, transferTx                                       int64
			latencyMs                                                    float64
			healthStatus                                                 string
			expiresAt                                                    sql.NullTime
			dnsOnly                                                      bool
			interfaceAddress                                             string
		)

		err := rows.Scan(
			&id,
			&peerName,
			&publicKey,
			&allowedIPsRaw,
			&endpoint,
			&persistentKeepalive,
			&presharedKeyEncrypted,
			&createdAt,
			&updatedAt,
			&peerType,
			&userID,
			&wgInterfaceIP,
			&peerNetworks,
			&serverNetworks,
			&inConfigFile,
			&interfaceID,
			&interfaceName,
			&agentID,
			&interfaceStatus,
			&isConnected,
			&lastHandshakeTime,
			&transferRx,
			&transferTx,
			&latencyMs,
			&healthStatus,
			&expiresAt,
			&interfaceRole,
			&interfaceMTU,
			&dnsOnly,
			&interfaceAddress,
		)
		if err != nil {
			logger.Info("Failed to scan peer row: %v", err)
			continue
		}

		// Parse allowed IPs - handle both JSON array and comma-separated string
		var allowedIPsList []string

		// Try JSON first
		if err := json.Unmarshal([]byte(allowedIPsRaw), &allowedIPsList); err != nil {
			// Fallback to comma-separated string
			if allowedIPsRaw != "" {
				allowedIPsList = strings.Split(allowedIPsRaw, ",")
				// Trim whitespace from each IP
				for i, ip := range allowedIPsList {
					allowedIPsList[i] = strings.TrimSpace(ip)
				}
			} else {
				allowedIPsList = []string{}
			}
		}

		// Compute the client-side AllowedIPs (what the .conf file actually
		// contains under [Peer] AllowedIPs) so the UI can show the value users
		// recognise from their downloaded config. The DB column allowed_ips
		// stores the server-side cryptokey-routing IPs (peer's own host IPs)
		// which mirror the address column and are NOT what the client sees.
		// Excluded networks (peer_bypass_networks) are NOT subtracted here for
		// per-row efficiency; download the .conf for the precise final value.
		clientAllowedIPs := ComputeWGClientAllowedIPsBase(
			peerType,
			interfaceRole == "overlay_clients",
			serverNetworks.String,
			interfaceAddress,
		)

		peer := map[string]interface{}{
			"id":                   id,
			"peer_name":            peerName,
			"peer_type":            peerType,
			"public_key":           publicKey,
			"allowed_ips":          allowedIPsList,
			"client_allowed_ips":   clientAllowedIPs,
			"wg_interface_ip":      wgInterfaceIP.String,
			"peer_networks":        peerNetworks.String,
			"server_networks":      serverNetworks.String,
			"endpoint":             endpoint.String,
			"persistent_keepalive": persistentKeepalive,
			"user_id":              userID,
			"created_at":           createdAt,
			"updated_at":           updatedAt,
			"interface_id":         interfaceID,
			"interface_name":       interfaceName,
			"agent_id":             agentID,
			"interface_status":     interfaceStatus,
			"is_connected":         isConnected,
			"in_config_file":       inConfigFile,
			"last_handshake_time":  lastHandshakeTime,
			"transfer_rx":          transferRx,
			"transfer_tx":          transferTx,
			"latency_ms":           latencyMs,
			"health_status":        healthStatus,
			"interface_role":       interfaceRole,
			"expires_at":           nil,
			"mtu_warning":          nil,
			"dns_only":             dnsOnly,
		}
		if expiresAt.Valid {
			peer["expires_at"] = expiresAt.Time
		}

		// Calculate MTU warning only for overlay_clients with actual fragmentation evidence.
		// Skip overlay_providers (server-to-server tunnels, MTU managed server-side).
		if interfaceRole == "overlay_clients" && interfaceMTU > calculateRecommendedMTU(interfaceRole) {
			recommended := calculateRecommendedMTU(interfaceRole)
			// Check for actual fragmentation evidence from agent metrics
			hasFragmentation := false
			if g.mtuFragHandler != nil {
				if stats := g.mtuFragHandler.GetFragStats(agentID); stats != nil {
					if ifStat, ok := stats.PerInterface[interfaceName]; ok {
						hasFragmentation = ifStat.TxErrors > 0 || ifStat.TxDropped > 0
					}
					if stats.IPFragFails > 0 {
						hasFragmentation = true
					}
				}
			}
			if hasFragmentation {
				severity := "warning"
				if interfaceMTU-recommended > 60 {
					severity = "critical"
				}
				peer["mtu_warning"] = map[string]interface{}{
					"severity":        severity,
					"interface_mtu":   interfaceMTU,
					"recommended_mtu": recommended,
				}
			}
		}

		peers = append(peers, peer)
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

	row := db.QueryRowContext(r.Context(), `
		SELECT
			p.id, p.peer_name, p.public_key, p.allowed_ips, p.endpoint,
			p.persistent_keepalive, p.preshared_key_encrypted,
			p.created_at, p.updated_at,
			COALESCE(p.peer_type, 'other') as peer_type, p.user_id,
			p.wg_interface_ip, p.peer_networks, p.server_networks,
			COALESCE(p.in_config_file, false) as in_config_file,
			i.id as interface_id, i.interface_name, i.agent_id, i.status as interface_status,
			COALESCE(p.is_connected, false) as is_connected,
			COALESCE(tm.last_handshake, p.last_handshake) as last_handshake,
			COALESCE(tm.rx_bytes, p.rx_bytes, 0) as transfer_rx,
			COALESCE(tm.tx_bytes, p.tx_bytes, 0) as transfer_tx,
			COALESCE(p.latency_ms, 0) as latency_ms,
			COALESCE(p.health_status, 'offline') as health_status,
			p.expires_at,
			COALESCE(i.interface_role, 'server') as interface_role,
			COALESCE(p.dns_only, false) as dns_only,
			COALESCE(i.address, '') as interface_address,
			p.obfuscation_overrides
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN LATERAL (
			SELECT last_handshake, rx_bytes, tx_bytes
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = i.agent_id
			  AND ptm.interface_name = i.interface_name
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC LIMIT 1
		) tm ON true
		WHERE p.id = $1
	`, peerID)

	var (
		id, interfaceID                                              int
		peerName, publicKey, agentID, interfaceName, interfaceStatus string
		peerType, interfaceRole                                      string
		userID                                                       *string
		allowedIPsRaw                                                string
		endpoint, wgInterfaceIP, peerNetworks, serverNetworks        sql.NullString
		persistentKeepalive                                          int
		presharedKeyEncrypted                                        sql.NullString
		createdAt, updatedAt, lastHandshakeTime                      interface{}
		isConnected, inConfigFile                                    bool
		transferRx, transferTx                                       int64
		latencyMs                                                    float64
		healthStatus                                                 string
		expiresAt                                                    sql.NullTime
		dnsOnly                                                      bool
		interfaceAddress                                             string
		// AWG: per-peer Jc/Jmin/Jmax override JSONB column. Stored raw so
		// the response payload matches what the edit modal expects (an
		// object with optional jc/jmin/jmax keys or null).
		obfuscationOverridesRaw []byte
	)
	if err := row.Scan(
		&id, &peerName, &publicKey, &allowedIPsRaw, &endpoint,
		&persistentKeepalive, &presharedKeyEncrypted,
		&createdAt, &updatedAt, &peerType, &userID,
		&wgInterfaceIP, &peerNetworks, &serverNetworks, &inConfigFile,
		&interfaceID, &interfaceName, &agentID, &interfaceStatus,
		&isConnected, &lastHandshakeTime, &transferRx, &transferTx,
		&latencyMs, &healthStatus, &expiresAt, &interfaceRole, &dnsOnly,
		&interfaceAddress, &obfuscationOverridesRaw,
	); err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "Peer not found", nil)
			return
		}
		logger.Info("HandleGetPeer scan failed for %d: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query peer", nil)
		return
	}

	var allowedIPsList []string
	if jsonErr := json.Unmarshal([]byte(allowedIPsRaw), &allowedIPsList); jsonErr != nil {
		if allowedIPsRaw != "" {
			allowedIPsList = strings.Split(allowedIPsRaw, ",")
			for i, ip := range allowedIPsList {
				allowedIPsList[i] = strings.TrimSpace(ip)
			}
		} else {
			allowedIPsList = []string{}
		}
	}

	clientAllowedIPs := ComputeWGClientAllowedIPsBase(
		peerType,
		interfaceRole == "overlay_clients",
		serverNetworks.String,
		interfaceAddress,
	)

	peer := map[string]interface{}{
		"id": id, "peer_name": peerName, "peer_type": peerType,
		"public_key": publicKey, "allowed_ips": allowedIPsList,
		"client_allowed_ips":   clientAllowedIPs,
		"wg_interface_ip":      wgInterfaceIP.String,
		"peer_networks":        peerNetworks.String,
		"server_networks":      serverNetworks.String,
		"endpoint":             endpoint.String,
		"persistent_keepalive": persistentKeepalive,
		"user_id":              userID,
		"created_at":           createdAt, "updated_at": updatedAt,
		"interface_id": interfaceID, "interface_name": interfaceName,
		"agent_id": agentID, "interface_status": interfaceStatus,
		"is_connected": isConnected, "in_config_file": inConfigFile,
		"last_handshake_time": lastHandshakeTime,
		"transfer_rx":         transferRx, "transfer_tx": transferTx,
		"latency_ms": latencyMs, "health_status": healthStatus,
		"interface_role": interfaceRole, "expires_at": nil,
		"dns_only":              dnsOnly,
		"obfuscation_overrides": nil,
	}
	if expiresAt.Valid {
		peer["expires_at"] = expiresAt.Time
	}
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

// HandleUpdatePeer updates peer metadata (database only, not agent config)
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
		Endpoint            string     `json:"endpoint"`
		PersistentKeepalive int        `json:"persistent_keepalive"`
		PresharedKey        string     `json:"preshared_key"`
		UserID              *string    `json:"user_id"`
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

	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate peer_type if provided
	validTypes := map[string]bool{
		"mobile":         true,
		"laptop":         true,
		"desktop":        true,
		"server":         true,
		"router":         true,
		"iot":            true,
		"vpn_exit":       true,
		"connect_client": true,
		"other":          true,
	}
	if updateData.PeerType != "" && !validTypes[updateData.PeerType] {
		updateData.PeerType = "other"
	}

	// Get current peer_type, peer_name, and wg_interface_ip from database
	// vpn_exit peers MUST preserve wg_interface_ip (tunnel address for VPN config)
	// vpn_exit peers CANNOT be renamed via this endpoint - use /api/v1/peers/{id}/rename instead
	var currentPeerType string
	var currentPeerName string
	var existingWgInterfaceIP sql.NullString
	err = db.QueryRowContext(r.Context(), `SELECT peer_type, peer_name, wg_interface_ip FROM wireguard_peers WHERE id = $1`, peerID).
		Scan(&currentPeerType, &currentPeerName, &existingWgInterfaceIP)
	if err != nil {
		logger.Info("Failed to get current peer data for %d: %v", peerID, err)
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}

	// CRITICAL: Block peer_name changes for vpn_exit peers via this endpoint
	// vpn_exit peers require full namespace/config file rename via agent
	// This prevents database-only updates that leave filesystem in inconsistent state
	if currentPeerType == "vpn_exit" && updateData.PeerName != "" && updateData.PeerName != currentPeerName {
		logger.Warning("Blocked attempt to rename vpn_exit peer %d from '%s' to '%s' via general update endpoint",
			peerID, currentPeerName, updateData.PeerName)
		respondWithError(w, http.StatusBadRequest, "vpn_exit peers cannot be renamed via this endpoint. Use PUT /api/v1/peers/{id}/rename instead", nil)
		return
	}

	// Determine effective peer_type (use new if provided, else keep existing)
	effectivePeerType := currentPeerType
	if updateData.PeerType != "" {
		effectivePeerType = updateData.PeerType
	}

	// Handle wg_interface_ip based on peer type:
	// - vpn_exit peers: PRESERVE existing wg_interface_ip (critical for VPN tunnel)
	// - Regular peers: set to NULL (IPs stored in allowed_ips only)
	var combinedWgInterfaceIP *string
	if effectivePeerType == "vpn_exit" {
		// Preserve existing wg_interface_ip for vpn_exit peers
		if existingWgInterfaceIP.Valid && existingWgInterfaceIP.String != "" {
			combinedWgInterfaceIP = &existingWgInterfaceIP.String
		}
	} else {
		combinedWgInterfaceIP = nil
	}

	// Update allowed_ips to include both IPv4 and IPv6
	// Build allowed_ips from WgInterfaceIP and WgInterfaceIPv6 fields
	updatedAllowedIPs := updateData.AllowedIPs
	if updateData.WgInterfaceIP != nil && *updateData.WgInterfaceIP != "" {
		// Add IPv4 to allowed IPs if not already there
		hasIPv4 := false
		for _, ip := range updatedAllowedIPs {
			if ip == *updateData.WgInterfaceIP {
				hasIPv4 = true
				break
			}
		}
		if !hasIPv4 {
			updatedAllowedIPs = append([]string{*updateData.WgInterfaceIP}, updatedAllowedIPs...)
		}
	}
	if updateData.WgInterfaceIPv6 != nil && *updateData.WgInterfaceIPv6 != "" {
		// Add IPv6 to allowed IPs if not already there
		hasIPv6 := false
		for _, ip := range updatedAllowedIPs {
			if ip == *updateData.WgInterfaceIPv6 {
				hasIPv6 = true
				break
			}
		}
		if !hasIPv6 {
			if len(updatedAllowedIPs) > 0 && updateData.WgInterfaceIP != nil && updatedAllowedIPs[0] == *updateData.WgInterfaceIP {
				// Insert IPv6 after IPv4
				updatedAllowedIPs = append(updatedAllowedIPs[:1], append([]string{*updateData.WgInterfaceIPv6}, updatedAllowedIPs[1:]...)...)
			} else {
				updatedAllowedIPs = append(updatedAllowedIPs, *updateData.WgInterfaceIPv6)
			}
		}
	}
	allowedIPsStr := strings.Join(updatedAllowedIPs, ",")

	// Determine effective expires_at value
	// ClearExpiry = true -> set to NULL (permanent), ExpiresAt set -> use it, otherwise keep existing
	var expiresAtParam interface{}
	if updateData.ClearExpiry {
		expiresAtParam = nil // Explicitly set to NULL (permanent)
	} else if updateData.ExpiresAt != nil {
		if updateData.ExpiresAt.Before(time.Now().Add(15 * time.Minute)) {
			respondWithError(w, http.StatusBadRequest, "expires_at must be at least 15 minutes in the future", nil)
			return
		}
		expiresAtParam = updateData.ExpiresAt
	}

	// If only dns_only was sent (no other fields changed), skip the main update query
	isDNSOnlyUpdate := updateData.DNSOnly != nil &&
		updateData.PeerName == "" && updateData.PeerType == "" &&
		updateData.Endpoint == "" && len(updateData.AllowedIPs) == 0 &&
		updateData.ExpiresAt == nil && !updateData.ClearExpiry
	if isDNSOnlyUpdate {
		_, err := db.ExecContext(r.Context(), `UPDATE wireguard_peers SET dns_only = $1, updated_at = NOW() WHERE id = $2`,
			*updateData.DNSOnly, peerID)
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

	// Update peer in database (metadata only - NEVER update keys!)
	// public_key and preshared_key_encrypted are NEVER updated for security reasons
	var query string
	var result sql.Result
	if updateData.ClearExpiry || updateData.ExpiresAt != nil {
		query = `
			UPDATE wireguard_peers
			SET peer_name = $1,
			    peer_type = $2,
			    allowed_ips = $3,
			    wg_interface_ip = $4,
			    peer_networks = $5,
			    server_networks = $6,
			    endpoint = $7,
			    persistent_keepalive = $8,
			    user_id = $9,
			    expires_at = $10,
			    updated_at = $11
			WHERE id = $12
		`
		result, err = db.ExecContext(r.Context(), query,
			updateData.PeerName,
			updateData.PeerType,
			allowedIPsStr,
			combinedWgInterfaceIP,
			updateData.PeerNetworks,
			updateData.ServerNetworks,
			updateData.Endpoint,
			updateData.PersistentKeepalive,
			updateData.UserID,
			expiresAtParam,
			time.Now(),
			peerID,
		)
	} else {
		// No expiry change — preserve existing value
		query = `
			UPDATE wireguard_peers
			SET peer_name = $1,
			    peer_type = $2,
			    allowed_ips = $3,
			    wg_interface_ip = $4,
			    peer_networks = $5,
			    server_networks = $6,
			    endpoint = $7,
			    persistent_keepalive = $8,
			    user_id = $9,
			    updated_at = $10
			WHERE id = $11
		`
		result, err = db.ExecContext(r.Context(), query,
			updateData.PeerName,
			updateData.PeerType,
			allowedIPsStr,
			combinedWgInterfaceIP,
			updateData.PeerNetworks,
			updateData.ServerNetworks,
			updateData.Endpoint,
			updateData.PersistentKeepalive,
			updateData.UserID,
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

	// Update dns_only flag if provided (separate query to avoid breaking existing update logic)
	if updateData.DNSOnly != nil {
		_, err := db.ExecContext(r.Context(), `UPDATE wireguard_peers SET dns_only = $1, updated_at = NOW() WHERE id = $2`,
			*updateData.DNSOnly, peerID)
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
		trimmed := strings.TrimSpace(string(raw))
		isClear := trimmed == "null" || trimmed == "" || trimmed == "{}"
		if isClear {
			_, err := db.ExecContext(r.Context(), `UPDATE wireguard_peers SET obfuscation_overrides = NULL, updated_at = NOW() WHERE id = $1`, peerID)
			if err != nil {
				logger.Info("Failed to clear obfuscation_overrides for peer %d: %v", peerID, err)
			} else {
				logger.Info("Cleared obfuscation_overrides for peer %d (peer now inherits interface defaults)", peerID)
			}
		} else {
			// Reject setting overrides on a peer whose parent interface
			// is vanilla WG. Frontend already gates the override section
			// behind the parent's obfuscation_enabled flag; this is the
			// API-level belt to that braces. Clearing (null/empty/"{}")
			// is always allowed because it's a no-op for vanilla-WG
			// peers and a useful cleanup for legacy rows.
			var parentObfEnabled bool
			_ = db.QueryRowContext(r.Context(),
				`SELECT COALESCE(i.obfuscation_enabled, false)
				 FROM wireguard_interfaces i
				 JOIN wireguard_peers p ON p.interface_id = i.id
				 WHERE p.id = $1`, peerID).Scan(&parentObfEnabled)
			if !parentObfEnabled {
				respondWithError(w, http.StatusBadRequest,
					"obfuscation_overrides may only be set when the parent interface has obfuscation_enabled=true", nil)
				return
			}
			_, err := db.ExecContext(r.Context(), `UPDATE wireguard_peers SET obfuscation_overrides = $1::jsonb, updated_at = NOW() WHERE id = $2`,
				string(raw), peerID)
			if err != nil {
				logger.Info("Failed to update obfuscation_overrides for peer %d: %v", peerID, err)
			} else {
				logger.Info("Updated peer %d obfuscation_overrides=%s", peerID, string(raw))
			}
		}
	}

	logger.Info("Updated peer %d metadata (database only, agent config not affected)", peerID)

	// Trigger Shield bypass network update if server_networks changed
	// This updates ip rules on the agent for active shield-provider links
	if updateData.ServerNetworks != nil && *updateData.ServerNetworks != "" {
		peerIDCopy := peerID // capture for goroutine
		go func() {
			ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
			defer cancel()
			logger.Info("Triggering Shield bypass network update for WireGuard peer %d", peerIDCopy)
			g.TriggerShieldBypassNetworkUpdateForClient(ctx, peerIDCopy, "wireguard")
		}()
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Peer metadata updated successfully",
		"peer_id": peerID,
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

	// Get user info from context
	userEmail := r.Context().Value("user_email")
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
	err = db.QueryRowContext(r.Context(), `
		SELECT p.public_key, p.in_config_file, COALESCE(p.pending_deletion, false),
		       i.id, i.interface_name, i.agent_id,
		       i.interface_role, p.network_namespace, p.peer_name
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID).Scan(&publicKey, &inConfigFile, &pendingDeletion,
		&interfaceID, &interfaceName, &agentID,
		&interfaceRole, &networkNamespace, &peerName)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Peer not found", nil)
		return
	}
	if err != nil {
		logger.Info("Error fetching peer details: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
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
		go g.rebuildWebPKINginx()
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
		_, err = db.ExecContext(r.Context(), `
			UPDATE wireguard_peers
			SET pending_deletion = true, is_active = false
			WHERE id = $1
		`, peerID)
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

		g.agentsMutex.RLock()
		agent, exists := g.agents[agentID]
		g.agentsMutex.RUnlock()

		if !exists {
			// Agent offline - revert pending_deletion flag
			logger.Error("Agent %s not connected - reverting pending_deletion for overlay peer %d", agentID, peerID)
			_, _ = db.ExecContext(r.Context(), `UPDATE wireguard_peers SET pending_deletion = false, is_active = true WHERE id = $1`, peerID)
			respondWithError(w, http.StatusServiceUnavailable, "Agent not connected - cannot cleanup namespace", nil)
			return
		}

		// Create command context for tracking
		requestID := generateRequestID()
		cmdContext := &PeerCommandContext{
			RequestID:     requestID,
			PeerID:        peerID,
			InterfaceID:   interfaceID,
			InterfaceName: interfaceName,
			PublicKey:     publicKey,
			AgentID:       agentID,
			CommandType:   "delete_overlay",
			UserEmail:     userEmail.(string),
			SentAt:        time.Now(),
		}

		// Register command for response tracking
		g.peerCommandsMutex.Lock()
		if g.peerCommands == nil {
			g.peerCommands = make(map[string]*PeerCommandContext)
		}
		g.peerCommands[requestID] = cmdContext
		g.peerCommandsMutex.Unlock()

		// Determine namespace name from peer_name or network_namespace field
		namespaceName := ""
		if peerName.Valid && peerName.String != "" {
			namespaceName = fmt.Sprintf("ns-%s", peerName.String)
		} else if networkNamespace.Valid && networkNamespace.String != "" {
			namespaceName = networkNamespace.String
		}

		// Send command to agent with peer_name (agent derives all other names from it)
		message := GatewayMessage{
			Type: "command",
			Data: map[string]interface{}{
				"command": "delete_overlay_namespace",
				"args": map[string]interface{}{
					"peer_id":   peerID,
					"peer_name": peerName.String, // Agent derives namespace, config path from peer_name
					"namespace": namespaceName,   // Legacy fallback for backwards compatibility
				},
			},
			RequestID: requestID,
		}

		if err := agent.SendMessage(message); err != nil {
			// Revert pending_deletion flag
			logger.Error("Failed to send delete_overlay_namespace to agent %s: %v - reverting pending_deletion", agentID, err)
			_, _ = db.ExecContext(r.Context(), `UPDATE wireguard_peers SET pending_deletion = false, is_active = true WHERE id = $1`, peerID)

			// Remove from tracking
			g.peerCommandsMutex.Lock()
			delete(g.peerCommands, requestID)
			g.peerCommandsMutex.Unlock()

			respondWithError(w, http.StatusInternalServerError, "Failed to send cleanup command to agent", err)
			return
		}

		logger.Info("Sent delete_overlay_namespace command (request_id: %s) to agent %s for peer %d - waiting for confirmation", requestID, agentID, peerID)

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
	_, err = db.ExecContext(r.Context(), `
		UPDATE wireguard_peers
		SET pending_deletion = true, in_config_file = false
		WHERE id = $1
	`, peerID)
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

	// PHASE 2: If peer was in config file, send delete command to agent
	// Agent response handler will complete deletion (handlePeerCommandResponse)
	if inConfigFile {
		logger.Info("PHASE 2: Sending remove_wireguard_peer command to agent for peer %d", peerID)

		// Send peer.remove command to agent via WebSocket
		g.agentsMutex.RLock()
		agent, exists := g.agents[agentID]
		g.agentsMutex.RUnlock()

		if !exists {
			// Agent offline - revert pending_deletion flag
			logger.Error("Agent %s not connected - reverting pending_deletion for peer %d", agentID, peerID)
			_, _ = db.ExecContext(r.Context(), `UPDATE wireguard_peers SET pending_deletion = false, in_config_file = true WHERE id = $1`, peerID)
			respondWithError(w, http.StatusServiceUnavailable, "Agent not connected - cannot delete peer from config", nil)
			return
		}

		// Create command context for tracking
		requestID := generateRequestID()
		cmdContext := &PeerCommandContext{
			RequestID:     requestID,
			PeerID:        peerID,
			InterfaceID:   interfaceID,
			InterfaceName: interfaceName,
			PublicKey:     publicKey,
			AgentID:       agentID,
			CommandType:   "delete",
			UserEmail:     userEmail.(string),
			SentAt:        time.Now(),
		}

		// Register command for response tracking
		g.peerCommandsMutex.Lock()
		if g.peerCommands == nil {
			g.peerCommands = make(map[string]*PeerCommandContext)
		}
		g.peerCommands[requestID] = cmdContext
		g.peerCommandsMutex.Unlock()

		// Send command
		message := GatewayMessage{
			Type: "command",
			Data: map[string]interface{}{
				"command": "remove_wireguard_peer",
				"args": map[string]interface{}{
					"interface":  interfaceName,
					"public_key": publicKey,
				},
			},
			RequestID: requestID,
		}

		if err := agent.SendMessage(message); err != nil {
			// Revert pending_deletion flag
			logger.Error("Failed to send remove_wireguard_peer to agent %s: %v - reverting pending_deletion", agentID, err)
			_, _ = db.ExecContext(r.Context(), `UPDATE wireguard_peers SET pending_deletion = false, in_config_file = true WHERE id = $1`, peerID)

			// Remove from tracking
			g.peerCommandsMutex.Lock()
			delete(g.peerCommands, requestID)
			g.peerCommandsMutex.Unlock()

			respondWithError(w, http.StatusInternalServerError, "Failed to send delete command to agent", err)
			return
		}

		logger.Info("Sent remove_wireguard_peer command (request_id: %s) to agent %s for peer %d - waiting for confirmation", requestID, agentID, peerID)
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
	go g.rebuildWebPKINginx()

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"message":  "Peer deleted successfully",
		"orphaned": !inConfigFile,
	})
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
