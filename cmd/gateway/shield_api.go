package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Note: Type definitions (ShieldConnection, ExitPoint) moved to shield_api_types.go
// Note: Helper functions (calculateShieldStats) moved to shield_api_helpers.go

// HandleGetActiveShields returns all active overlay client connections
// GET /api/v1/vpn/overlay/active-shields
// Requires: JWT Authentication
func (g *Gateway) HandleGetActiveShields(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Query parameters for filtering
	interfaceName := r.URL.Query().Get("interface")
	routingPolicy := r.URL.Query().Get("policy")
	latencyMax := r.URL.Query().Get("max_latency")

	logger.Debug("GET /api/v1/vpn/overlay/active-shields | interface=%s, policy=%s, max_latency=%s",
		interfaceName, routingPolicy, latencyMax)

	// Build SQL query with filters - get WireGuard and OpenVPN overlay clients
	// UNION combines WireGuard peers from overlay_shield_connections with OpenVPN clients
	// Wrapped in subquery to allow proper filtering and ordering
	query := `
		SELECT * FROM (
			-- WireGuard Overlay Clients
			-- Note: latency_ms comes from exit peer (exit_wp) since osc.latency_ms may be NULL
			-- A device that changed its exit has a row for each one: the newest counts.
			(SELECT DISTINCT ON (osc.peer_id)
				osc.id, osc.peer_id, COALESCE(wp.peer_name, osc.peer_name) as peer_name, osc.peer_public_key,
				'wireguard'::text as client_protocol,
				host(osc.client_ip)::text as client_ip, COALESCE(TRIM(osc.client_country_code), '') as client_country_code, osc.client_country_name,
				osc.client_city, osc.client_latitude, osc.client_longitude,
				CASE WHEN chg.exit_name IS NULL THEN osc.exit_peer_id ELSE chg.exit_id END as exit_peer_id,
				COALESCE(chg.exit_name, osc.exit_peer_name) as exit_peer_name,
				-- The report locates an exit by the address of its server. Without a
				-- result (a host name, a private address) the place entered for the
				-- exit counts. The columns are CHAR(2): an empty one is two blanks.
				COALESCE(chg.country, NULLIF(TRIM(osc.exit_country_code), ''), exit_wp.provider_country_code, '') as exit_country_code,
				COALESCE(chg.country, NULLIF(osc.exit_country_name, ''), exit_wp.provider_country_code, '') as exit_country_name,
				CASE WHEN chg.exit_name IS NOT NULL THEN chg.city
				     WHEN TRIM(osc.exit_country_code) <> '' THEN osc.exit_city
				     ELSE COALESCE(exit_wp.provider_city, '') END as exit_city,
				CASE WHEN chg.exit_name IS NULL THEN osc.exit_latitude END as exit_latitude,
				CASE WHEN chg.exit_name IS NULL THEN osc.exit_longitude END as exit_longitude,
				osc.connection_status, COALESCE(chg.latency_ms, exit_wp.latency_ms, osc.latency_ms) as latency_ms,
				osc.bandwidth_up_mbps, osc.bandwidth_down_mbps, osc.packet_loss_percent,
				COALESCE(chg.routing_policy, osc.routing_policy, '') as routing_policy,
				COALESCE(wi.interface_name || ' -> ' || chg.exit_name, osc.routing_via, '') as routing_via,
				wi.interface_name, wi.interface_role,
				osc.connected_at, osc.last_handshake, osc.updated_at,
				CASE
					WHEN COALESCE(chg.latency_ms, exit_wp.latency_ms, osc.latency_ms) < 50 THEN 'excellent'
					WHEN COALESCE(chg.latency_ms, exit_wp.latency_ms, osc.latency_ms) < 100 THEN 'good'
					WHEN COALESCE(chg.latency_ms, exit_wp.latency_ms, osc.latency_ms) < 200 THEN 'acceptable'
					ELSE 'poor'
				END as latency_quality,
				EXTRACT(EPOCH FROM (NOW() - osc.last_handshake))::INTEGER as seconds_since_handshake,
				COALESCE(wp.peer_type, 'other') as peer_type,
				COALESCE(wi.obfuscation_enabled, false) as obfuscation_enabled,
				wi.id as interface_id, wi.agent_id::text as agent_id,
				COALESCE(wi.overlay_provider_interface_id, 0) as provider_interface_id
			FROM overlay_shield_connections osc
			JOIN wireguard_interfaces wi ON osc.interface_id = wi.id
			LEFT JOIN wireguard_peers wp ON osc.peer_id = wp.id
			LEFT JOIN wireguard_peers exit_wp ON osc.exit_peer_id = exit_wp.id
			-- An assignment made after the last report of the site counts until the
			-- next report. Without it a changed exit looked unchanged for a minute.
			LEFT JOIN LATERAL (
				SELECT prr.routing_policy, n.exit_id, n.exit_name, n.country, n.city, n.latency_ms
				FROM peer_routing_rules prr
				LEFT JOIN LATERAL (
					SELECT p.id as exit_id, p.peer_name::text as exit_name, COALESCE(p.provider_country_code, p.country_code, '')::text as country,
					       COALESCE(p.provider_city, '')::text as city, p.latency_ms::float8 as latency_ms
					FROM wireguard_peers p WHERE p.id = prr.routing_provider_peer_id
					UNION ALL
					SELECT NULL, o.exit_name::text, COALESCE(o.country_code, '')::text, COALESCE(o.city, '')::text, o.latency_ms::float8
					FROM openvpn_overlay_exits o WHERE o.id = prr.openvpn_exit_id
					LIMIT 1
				) n ON n.exit_name IS DISTINCT FROM osc.exit_peer_name
				WHERE prr.peer_id = osc.peer_id AND prr.enabled AND prr.updated_at > osc.updated_at
				ORDER BY prr.updated_at DESC LIMIT 1
			) chg ON true
			WHERE osc.connection_status = 'active'
			  AND osc.updated_at > NOW() - INTERVAL '5 minutes'
			  AND wi.interface_role = 'overlay_clients'
			ORDER BY osc.peer_id, osc.updated_at DESC)

			UNION ALL

			-- OpenVPN Overlay Clients
			-- Use real_address (external IP) for geolocation, not virtual_address (VPN IP)
			SELECT
				c.id as id,
				c.id as peer_id,
				c.client_name as peer_name,
				''::text as peer_public_key,
				'openvpn'::text as client_protocol,
				-- Extract IP from real_address (format: "IP/CIDR" e.g., "192.0.2.46/32")
				COALESCE(split_part(c.real_address, '/', 1), host(c.virtual_address)::text, ''::text) as client_ip,
				''::text as client_country_code,
				''::text as client_country_name,
				''::text as client_city,
				0::float8 as client_latitude,
				0::float8 as client_longitude,
				COALESCE(prr.routing_provider_peer_id, 0)::int as exit_peer_id,
				COALESCE(exit_peer.peer_name, ''::text) as exit_peer_name,
				COALESCE(exit_peer.provider_country_code, exit_peer.country_code, ''::text) as exit_country_code,
				COALESCE(exit_peer.provider_country_code, exit_peer.country_code, ''::text) as exit_country_name,
				COALESCE(exit_peer.provider_city, ''::text) as exit_city,
				COALESCE(exit_peer.geo_latitude, 0)::float8 as exit_latitude,
				COALESCE(exit_peer.geo_longitude, 0)::float8 as exit_longitude,
				'active'::text as connection_status,
				COALESCE(exit_peer.latency_ms, 0::float8) as latency_ms,
				0::float8 as bandwidth_up_mbps,
				0::float8 as bandwidth_down_mbps,
				0::float8 as packet_loss_percent,
				COALESCE(prr.routing_policy, i.overlay_routing_policy, 'lowest_latency'::text) as routing_policy,
				CASE
					WHEN exit_peer.peer_name IS NOT NULL THEN 'wireguard -> ' || exit_peer.peer_name
					ELSE COALESCE(prr.exit_protocol, 'wireguard'::text)
				END as routing_via,
				i.interface_name::text,
				i.interface_role::text,
				COALESCE(c.connected_since, c.last_connection, NOW()) as connected_at,
				COALESCE(c.last_active, c.last_connection, NOW()) as last_handshake,
				COALESCE(c.updated_at, NOW()) as updated_at,
				CASE
					WHEN COALESCE(exit_peer.latency_ms, 0) < 50 THEN 'excellent'::text
					WHEN COALESCE(exit_peer.latency_ms, 0) < 100 THEN 'good'::text
					WHEN COALESCE(exit_peer.latency_ms, 0) < 200 THEN 'acceptable'::text
					ELSE 'poor'::text
				END as latency_quality,
				EXTRACT(EPOCH FROM (NOW() - COALESCE(c.last_active, c.last_connection, NOW())))::INTEGER as seconds_since_handshake,
				'openvpn_client'::text as peer_type,
				false as obfuscation_enabled,
				i.id as interface_id, i.agent_id::text as agent_id,
				COALESCE(i.overlay_provider_interface_id, 0) as provider_interface_id
			FROM openvpn_clients c
			JOIN openvpn_interfaces i ON c.interface_id = i.id
			LEFT JOIN peer_routing_rules prr ON prr.openvpn_client_id = c.id AND prr.enabled = true
			LEFT JOIN wireguard_peers exit_peer ON prr.routing_provider_peer_id = exit_peer.id
			WHERE c.is_connected = true
			  AND i.interface_role = 'overlay_clients'
			  AND i.overlay_provider_interface_id IS NOT NULL

			UNION ALL

			-- IPSec/IKEv2 Overlay Clients
			SELECT
				ic.id as id,
				ic.id as peer_id,
				ic.connection_name as peer_name,
				''::text as peer_public_key,
				'ipsec'::text as client_protocol,
				COALESCE(ic.remote_address, ''::text) as client_ip,
				''::text as client_country_code,
				''::text as client_country_name,
				''::text as client_city,
				0::float8 as client_latitude,
				0::float8 as client_longitude,
				COALESCE(prr.routing_provider_peer_id, 0)::int as exit_peer_id,
				COALESCE(exit_peer.peer_name, ''::text) as exit_peer_name,
				COALESCE(exit_peer.provider_country_code, exit_peer.country_code, ''::text) as exit_country_code,
				COALESCE(exit_peer.provider_country_code, exit_peer.country_code, ''::text) as exit_country_name,
				COALESCE(exit_peer.provider_city, ''::text) as exit_city,
				COALESCE(exit_peer.geo_latitude, 0)::float8 as exit_latitude,
				COALESCE(exit_peer.geo_longitude, 0)::float8 as exit_longitude,
				'active'::text as connection_status,
				COALESCE(exit_peer.latency_ms, 0::float8) as latency_ms,
				0::float8 as bandwidth_up_mbps,
				0::float8 as bandwidth_down_mbps,
				0::float8 as packet_loss_percent,
				COALESCE(prr.routing_policy, ii.overlay_routing_policy, 'lowest_latency'::text) as routing_policy,
				CASE
					WHEN exit_peer.peer_name IS NOT NULL THEN 'wireguard -> ' || exit_peer.peer_name
					ELSE COALESCE(prr.exit_protocol, 'wireguard'::text)
				END as routing_via,
				ii.interface_name::text,
				ii.interface_role::text,
				COALESCE(ic.connected_since, ic.updated_at, NOW()) as connected_at,
				COALESCE(ic.updated_at, NOW()) as last_handshake,
				COALESCE(ic.updated_at, NOW()) as updated_at,
				CASE
					WHEN COALESCE(exit_peer.latency_ms, 0) < 50 THEN 'excellent'::text
					WHEN COALESCE(exit_peer.latency_ms, 0) < 100 THEN 'good'::text
					WHEN COALESCE(exit_peer.latency_ms, 0) < 200 THEN 'acceptable'::text
					ELSE 'poor'::text
				END as latency_quality,
				EXTRACT(EPOCH FROM (NOW() - COALESCE(ic.updated_at, NOW())))::INTEGER as seconds_since_handshake,
				'ipsec_client'::text as peer_type,
				false as obfuscation_enabled,
				ii.id as interface_id, ii.agent_id::text as agent_id,
				COALESCE(ii.overlay_provider_interface_id, 0) as provider_interface_id
			FROM ipsec_connections ic
			JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
			LEFT JOIN peer_routing_rules prr ON prr.ipsec_connection_id = ic.id AND prr.enabled = true
			LEFT JOIN wireguard_peers exit_peer ON prr.routing_provider_peer_id = exit_peer.id
			WHERE ic.is_connected = true
			  AND ii.interface_role = 'overlay_clients'
			  AND ii.overlay_provider_interface_id IS NOT NULL
		) AS shields
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if interfaceName != "" {
		query += fmt.Sprintf(" AND interface_name = $%d", argCount)
		args = append(args, interfaceName)
		argCount++
	}

	if routingPolicy != "" {
		query += fmt.Sprintf(" AND routing_policy = $%d", argCount)
		args = append(args, routingPolicy)
		argCount++
	}

	if latencyMax != "" {
		query += fmt.Sprintf(" AND latency_ms <= $%d", argCount)
		args = append(args, latencyMax)
	}

	query += " ORDER BY peer_id, updated_at DESC"

	// Execute query
	rows, err := g.dbManager.GetDB().QueryContext(ctx, query, args...)
	if err != nil {
		logger.Error("Failed to query active shields: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database query failed", nil)
		return
	}
	defer rows.Close()

	logger.Debug("Query executed successfully, reading rows...")
	shields := []ShieldConnection{}
	rowCount := 0
	for rows.Next() {
		rowCount++
		var dbShield shieldConnectionDB
		err := rows.Scan(
			&dbShield.ID,
			&dbShield.PeerID,
			&dbShield.PeerName,
			&dbShield.PeerPublicKey,
			&dbShield.ClientProtocol,
			&dbShield.ClientIP,
			&dbShield.ClientCountryCode,
			&dbShield.ClientCountry,
			&dbShield.ClientCity,
			&dbShield.ClientLatitude,
			&dbShield.ClientLongitude,
			&dbShield.ExitPeerID,
			&dbShield.ExitPeerName,
			&dbShield.ExitCountryCode,
			&dbShield.ExitCountry,
			&dbShield.ExitCity,
			&dbShield.ExitLatitude,
			&dbShield.ExitLongitude,
			&dbShield.ConnectionStatus,
			&dbShield.LatencyMs,
			&dbShield.BandwidthUpMbps,
			&dbShield.BandwidthDownMbps,
			&dbShield.PacketLoss,
			&dbShield.RoutingPolicy,
			&dbShield.RoutingVia,
			&dbShield.InterfaceName,
			&dbShield.InterfaceRole,
			&dbShield.ConnectedAt,
			&dbShield.LastHandshake,
			&dbShield.UpdatedAt,
			&dbShield.LatencyQuality,
			&dbShield.SecondsSinceHandshake,
			&dbShield.PeerType,
			&dbShield.ObfuscationEnabled,
			&dbShield.InterfaceID,
			&dbShield.AgentID,
			&dbShield.ProviderInterfaceID,
		)
		if err != nil {
			logger.Error("CRITICAL: Failed to scan shield row %d: %v", rowCount, err)
			logger.Error("Row data types may not match struct fields")
			continue
		}
		shield := dbShield.toShieldConnection()
		shields = append(shields, shield)
		logger.Debug("Scanned shield: peer=%s, interface=%s, latency=%.1fms", shield.PeerName, shield.InterfaceName, shield.LatencyMs)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query active shields: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database query failed", nil)
		return
	}

	logger.Info("Processed %d rows, successfully scanned %d shields", rowCount, len(shields))

	// Enrich ALL clients with geolocation data if missing
	// Both WireGuard and OpenVPN clients may not have geo data stored
	// Use getUnifiedRoutingEngine() to ensure it's initialized (lazy init)
	routingEngine := g.getUnifiedRoutingEngine()
	if routingEngine != nil && routingEngine.geoIP != nil {
		for i := range shields {
			// Enrich client geo data if missing
			if shields[i].ClientCountryCode == "" && shields[i].ClientIP != "" {
				geoInfo := routingEngine.geoIP.Lookup(shields[i].ClientIP)
				if geoInfo != nil {
					shields[i].ClientCountryCode = geoInfo.CountryCode
					shields[i].ClientCountry = geoInfo.Country
					shields[i].ClientCity = geoInfo.City
					shields[i].ClientLatitude = geoInfo.Latitude
					shields[i].ClientLongitude = geoInfo.Longitude
					logger.Debug("Enriched %s client %s with geo: %s, %s", shields[i].ClientProtocol, shields[i].PeerName, geoInfo.City, geoInfo.CountryCode)
				} else {
					logger.Debug("GeoIP lookup returned nil for %s client %s IP: %s", shields[i].ClientProtocol, shields[i].PeerName, shields[i].ClientIP)
				}
			}
		}
	} else {
		logger.Warning("GeoIP enrichment skipped: routing engine or geoIP not available")
	}

	// Enrich exit point coordinates from city name if missing
	// This handles cases where geo_latitude/geo_longitude are NULL in database
	g.enrichExitPointCoordinates(shields)

	// Calculate statistics
	stats := g.calculateShieldStats(shields)

	response := map[string]interface{}{
		"status":    "success",
		"shields":   shields,
		"count":     len(shields),
		"stats":     stats,
		"timestamp": time.Now().Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

	logger.Info("API Request: GET /api/v1/vpn/overlay/active-shields | Shields: %d", len(shields))
}

// HandleGetShieldDetails returns detailed information for a specific shield
// GET /api/v1/vpn/overlay/shields/{peer_id}
func (g *Gateway) HandleGetShieldDetails(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	logger.Debug("GET /api/v1/vpn/overlay/shields/%s", peerID)

	query := `
		SELECT
			osc.id, osc.peer_id, osc.peer_name, osc.peer_public_key,
			osc.client_ip, TRIM(osc.client_country_code), osc.client_country_name,
			osc.client_city, osc.client_latitude, osc.client_longitude,
			osc.exit_peer_id, osc.exit_peer_name,
			TRIM(osc.exit_country_code), osc.exit_country_name, osc.exit_city,
			osc.exit_latitude, osc.exit_longitude,
			osc.connection_status, osc.latency_ms,
			osc.bandwidth_up_mbps, osc.bandwidth_down_mbps, osc.packet_loss_percent,
			osc.routing_policy, osc.routing_via,
			wi.interface_name, wi.interface_role,
			osc.connected_at, osc.last_handshake, osc.updated_at
		FROM overlay_shield_connections osc
		JOIN wireguard_interfaces wi ON osc.interface_id = wi.id
		WHERE osc.peer_id = $1
	`

	var shield ShieldConnection
	err := g.dbManager.GetDB().QueryRowContext(ctx, query, peerID).Scan(
		&shield.ID,
		&shield.PeerID,
		&shield.PeerName,
		&shield.PeerPublicKey,
		&shield.ClientIP,
		&shield.ClientCountryCode,
		&shield.ClientCountry,
		&shield.ClientCity,
		&shield.ClientLatitude,
		&shield.ClientLongitude,
		&shield.ExitPeerID,
		&shield.ExitPeerName,
		&shield.ExitCountryCode,
		&shield.ExitCountry,
		&shield.ExitCity,
		&shield.ExitLatitude,
		&shield.ExitLongitude,
		&shield.ConnectionStatus,
		&shield.LatencyMs,
		&shield.BandwidthUpMbps,
		&shield.BandwidthDownMbps,
		&shield.PacketLoss,
		&shield.RoutingPolicy,
		&shield.RoutingVia,
		&shield.InterfaceName,
		&shield.InterfaceRole,
		&shield.ConnectedAt,
		&shield.LastHandshake,
		&shield.UpdatedAt,
	)

	if err != nil {
		logger.Error("Failed to get shield details for peer %s: %v", peerID, err)
		respondWithError(w, http.StatusNotFound, "Shield not found", nil)
		return
	}

	response := map[string]interface{}{
		"status": "success",
		"shield": shield,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleChangeShieldExit gives a client on a shield interface a fixed
// exit of its own site.
// POST /api/v1/vpn/overlay/shields/{peer_id}/change-exit?client_protocol=wireguard
// Requires: JWT Authentication
func (g *Gateway) HandleChangeShieldExit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	peerID, err := strconv.Atoi(mux.Vars(r)["peer_id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	var req struct {
		NewExitPeerID int    `json:"new_exit_peer_id"`
		Reason        string `json:"reason"` // manual, latency_optimization, geo_optimization
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Invalid request body: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.NewExitPeerID <= 0 {
		respondWithError(w, http.StatusBadRequest, "Invalid exit peer ID", nil)
		return
	}

	// The clients of the three protocols number themselves independently: an
	// OpenVPN or IPSec id would move the WireGuard client of the same number.
	routingManager := NewOverlayClientRoutingManager(g)
	clientType, err := routingManager.requestClientType(r, peerID)
	if err != nil {
		respondClientTypeError(w, peerID, err)
		return
	}
	if clientType != ClientTypeWireGuard {
		if err := g.setTunnelDeviceExit(ctx, clientType, peerID, req.NewExitPeerID); err != nil {
			respondTunnelRuleError(w, clientType, peerID, err)
			return
		}
		g.respondJSON(w, map[string]interface{}{
			"status": "success", "message": "Exit point changed successfully", "peer_id": peerID,
		})
		return
	}

	var clientInterfaceID int
	var clientAgentID string
	err = repository.NewShieldConnectionSQL(g.dbManager.GetDB()).GetShieldClientSiteRow(ctx, peerID).Scan(&clientInterfaceID, &clientAgentID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		logger.Error("Shield client %d: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to look up the client", nil)
		return
	}

	// The exit must exist at the client's own site: the tunnel ends there.
	var exitPeerName, exitAgentID string
	var exitInterfaceID int
	err = g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT p.peer_name, i.agent_id, i.id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1 AND i.interface_role = 'overlay_providers'
	`, req.NewExitPeerID).Scan(&exitPeerName, &exitAgentID, &exitInterfaceID)
	if err != nil {
		logger.Error("Invalid exit peer ID %d: %v", req.NewExitPeerID, err)
		respondWithError(w, http.StatusBadRequest, "Invalid exit peer", nil)
		return
	}
	if exitAgentID != clientAgentID {
		respondWithError(w, http.StatusBadRequest, "The exit belongs to another site than the client", nil)
		return
	}

	if err := routingManager.SetManualExit(ctx, peerID, req.NewExitPeerID, clientInterfaceID); err != nil {
		logger.Error("Failed to update routing rule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database update failed", nil)
		return
	}
	g.triggerRoutingUpdate(ctx, peerID, req.NewExitPeerID, clientInterfaceID)

	logger.Info("Shield exit changed: peer=%d, new_exit=%s (ID=%d), reason=%s",
		peerID, exitPeerName, req.NewExitPeerID, req.Reason)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":        "success",
		"message":       "Exit point changed successfully",
		"new_exit_name": exitPeerName,
		"peer_id":       peerID,
	})
}

// HandleGetExitPoints returns available VPN exit points
// GET /api/v1/vpn/overlay/exit-points?peer_id=123
func (g *Gateway) HandleGetExitPoints(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get peer_id from query parameter to filter by routing policy
	peerIDStr := r.URL.Query().Get("peer_id")
	var routingPolicy string
	var clientCountryCode string
	var clientLatency float64
	siteAgentID := "" // exits of the client's own site only, all without a client

	if protocol := r.URL.Query().Get("client_protocol"); peerIDStr != "" && (protocol == "openvpn" || protocol == "ipsec") {
		// Every exit of the site: the location and policy below are known for
		// WireGuard clients only.
		peerID, err := strconv.Atoi(peerIDStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
			return
		}
		if siteAgentID, _, err = repository.DeviceSite(ctx, g.dbManager.GetDB(), protocol, peerID); errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Client not found", nil)
			return
		} else if err != nil {
			logger.Error("Shield client %d (%s): %v", peerID, protocol, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to look up the client", nil)
			return
		}
	} else if peerIDStr != "" {
		var peerID int
		if _, err := fmt.Sscanf(peerIDStr, "%d", &peerID); err == nil {
			var clientInterfaceID int
			err := repository.NewShieldConnectionSQL(g.dbManager.GetDB()).GetShieldClientSiteRow(ctx, peerID).Scan(&clientInterfaceID, &siteAgentID)
			if errors.Is(err, sql.ErrNoRows) {
				respondWithError(w, http.StatusNotFound, "Client not found", nil)
				return
			}
			if err != nil {
				logger.Error("Shield client %d: %v", peerID, err)
				respondWithError(w, http.StatusInternalServerError, "Failed to look up the client", nil)
				return
			}

			// Get routing policy, client country, and client latency for this peer
			// IMPORTANT: Use ORDER BY updated_at DESC to get the LATEST location
			// Fixes bug where old US location was used instead of current AT location
			err = g.dbManager.GetDB().QueryRowContext(ctx, `
				SELECT COALESCE(routing_policy, 'geo_nearest'),
				       COALESCE(client_country_code, ''),
				       COALESCE(latency_ms, 0)
				FROM overlay_shield_connections
				WHERE peer_id = $1 AND connection_status = 'active'
				ORDER BY updated_at DESC
				LIMIT 1
			`, peerID).Scan(&routingPolicy, &clientCountryCode, &clientLatency)

			if err != nil {
				logger.Debug("No routing policy found for peer_id %d, using 'geo_nearest' as default", peerID)
				routingPolicy = "geo_nearest"
			}
		}
	} else {
		// No peer_id provided, default to 'geo_nearest'
		routingPolicy = "geo_nearest"
	}

	logger.Debug("GET /api/v1/vpn/overlay/exit-points (peer_id=%s, routing_policy=%s, client_country=%s, client_latency=%.2f)", peerIDStr, routingPolicy, clientCountryCode, clientLatency)

	var query string
	var args []interface{}

	if routingPolicy == "geo_nearest" && clientCountryCode != "" {
		// GEO routing: Try to get exit points in same country first, fallback to nearest by total latency
		query = `
			WITH same_country AS (
				SELECT
					p.id,
					p.peer_name,
					i.agent_id,
					COALESCE(p.provider_country_code, p.country_code, '') as country_code,
					COALESCE(p.provider_country_code, p.country_code, '') as country_name,
					COALESCE(p.provider_city, '') as city,
					0 as latitude,
					0 as longitude,
					COUNT(osc.id) as active_clients,
					COALESCE(p.latency_ms, 0) as avg_latency_ms,
					'online' as status,
					($2 + COALESCE(p.latency_ms, 0)) as total_latency
				FROM wireguard_peers p
				JOIN wireguard_interfaces i ON p.interface_id = i.id
				LEFT JOIN overlay_shield_connections osc ON osc.exit_peer_id = p.id AND osc.connection_status = 'active'
				WHERE i.interface_role = 'overlay_providers'
				  AND p.is_connected = true
				  AND p.health_status = 'healthy'
				  AND COALESCE(p.provider_country_code, p.country_code) = $1
				  AND ($3 = '' OR i.agent_id = $3)
				GROUP BY p.id, p.peer_name, i.agent_id, p.provider_country_code,
						 p.country_code, p.provider_city, p.latency_ms
				ORDER BY total_latency ASC
			),
			nearby AS (
				SELECT
					p.id,
					p.peer_name,
					i.agent_id,
					COALESCE(p.provider_country_code, p.country_code, '') as country_code,
					COALESCE(p.provider_country_code, p.country_code, '') as country_name,
					COALESCE(p.provider_city, '') as city,
					0 as latitude,
					0 as longitude,
					COUNT(osc.id) as active_clients,
					COALESCE(p.latency_ms, 0) as avg_latency_ms,
					'online' as status,
					($2 + COALESCE(p.latency_ms, 0)) as total_latency
				FROM wireguard_peers p
				JOIN wireguard_interfaces i ON p.interface_id = i.id
				LEFT JOIN overlay_shield_connections osc ON osc.exit_peer_id = p.id AND osc.connection_status = 'active'
				WHERE i.interface_role = 'overlay_providers'
				  AND p.is_connected = true
				  AND p.health_status = 'healthy'
				  AND COALESCE(p.provider_country_code, p.country_code) != $1
				  AND ($3 = '' OR i.agent_id = $3)
				GROUP BY p.id, p.peer_name, i.agent_id, p.provider_country_code,
						 p.country_code, p.provider_city, p.latency_ms
				ORDER BY total_latency ASC
				LIMIT 5
			)
			SELECT id, peer_name, agent_id, country_code, country_name, city, latitude, longitude, active_clients, avg_latency_ms, status
			FROM (
				SELECT *, 1 as priority FROM same_country
				UNION ALL
				SELECT *, 2 as priority FROM nearby WHERE (SELECT COUNT(*) FROM same_country) = 0
			) combined
			ORDER BY priority, total_latency ASC
		`
		args = []interface{}{clientCountryCode, clientLatency, siteAgentID}
	} else {
		// MANUAL routing or no country: return all healthy exit points
		query = `
			SELECT
				p.id,
				p.peer_name,
				i.agent_id,
				COALESCE(p.provider_country_code, p.country_code, ''),
				COALESCE(p.provider_country_code, p.country_code, ''),
				COALESCE(p.provider_city, ''),
				0 as latitude,
				0 as longitude,
				COUNT(osc.id) as active_clients,
				COALESCE(p.latency_ms, 0) as avg_latency_ms,
				'online' as status
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			LEFT JOIN overlay_shield_connections osc ON osc.exit_peer_id = p.id AND osc.connection_status = 'active'
			WHERE i.interface_role = 'overlay_providers'
			  AND p.is_connected = true
			  AND p.health_status = 'healthy'
			  AND ($1 = '' OR i.agent_id = $1)
			GROUP BY p.id, p.peer_name, i.agent_id, p.provider_country_code,
					 p.country_code, p.provider_city, p.latency_ms
			ORDER BY active_clients DESC, avg_latency_ms ASC
		`
		args = []interface{}{siteAgentID}
	}

	rows, err := g.dbManager.GetDB().QueryContext(ctx, query, args...)
	if err != nil {
		logger.Error("Failed to query exit points: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database query failed", nil)
		return
	}
	defer rows.Close()

	exitPoints := []ExitPoint{}
	for rows.Next() {
		var ep ExitPoint
		err := rows.Scan(
			&ep.ID,
			&ep.PeerName,
			&ep.AgentID,
			&ep.CountryCode,
			&ep.CountryName,
			&ep.City,
			&ep.Latitude,
			&ep.Longitude,
			&ep.ActiveClients,
			&ep.AvgLatencyMs,
			&ep.Status,
		)
		if err != nil {
			logger.Error("Failed to scan exit point row: %v", err)
			continue
		}
		exitPoints = append(exitPoints, ep)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query exit points: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database query failed", nil)
		return
	}

	response := map[string]interface{}{
		"status":      "success",
		"exit_points": exitPoints,
		"count":       len(exitPoints),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

	logger.Info("API Request: GET /api/v1/vpn/overlay/exit-points | Count: %d", len(exitPoints))
}

// Note: triggerRoutingUpdate is already implemented in overlay_client_routing_api.go
// This method sends WebSocket commands to agents to update routing for overlay clients
// Note: HandleGetShieldStats and calculateShieldStats moved to shield_api_helpers.go for better code organization
