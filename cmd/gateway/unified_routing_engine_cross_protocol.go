package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// UNIFIED ROUTING ENGINE - CROSS-PROTOCOL EXTENSIONS
// ============================================================================
//
// These methods extend the UnifiedRoutingEngine to support cross-protocol
// routing between WireGuard and OpenVPN clients and exits.
//
// Key Features:
// - Protocol-agnostic client handling (WireGuard peers and OpenVPN clients)
// - Cross-protocol exit selection (WG clients -> OVPN exits and vice versa)
// - Unified health-based rerouting
// - Centralized routing application via WebSocket commands
//
// Compliance: CLAUDE.md - Gateway-only DB access, WebSocket for agent commands
// ============================================================================

// SelectExitForClient selects the best exit for a client of any protocol
// This is the main entry point for cross-protocol routing decisions
// It first checks if an exit pool is configured for the client's interface,
// and if so, selects only from exits in that pool.
func (e *UnifiedRoutingEngine) SelectExitForClient(
	ctx context.Context,
	clientID int,
	clientProtocol ClientProtocol,
	agentID string,
	policy UnifiedRoutingPolicy,
	protocolPref ProtocolPreference,
) (*UnifiedExitSelection, error) {
	// First, check if client's interface has an exit pool configured
	interfaceID, vpnType := e.getClientInterfaceInfo(ctx, clientID, clientProtocol)
	if interfaceID > 0 {
		poolExits, err := e.getExitsFromInterfacePool(ctx, interfaceID, vpnType)
		if err == nil && len(poolExits) > 0 {
			logger.Info("[CrossProtocol] Using exit pool for %s client %d (interface %d), %d exits available",
				clientProtocol, clientID, interfaceID, len(poolExits))

			// Select from pool based on policy
			return e.selectExitFromPoolForClient(ctx, clientID, clientProtocol, policy, protocolPref, poolExits)
		}
		logger.Debug("[CrossProtocol] No exit pool configured for interface %d, using agent-based selection", interfaceID)
	}

	// Fall back to agent-based selection (original behavior)
	switch policy {
	case UnifiedPolicyManual:
		return e.selectManualExitForClient(ctx, clientID, clientProtocol)

	case UnifiedPolicyGeo:
		return e.selectGeoExitForClient(ctx, clientID, clientProtocol, agentID, protocolPref)

	case UnifiedPolicyLowestLatency:
		return e.selectLowestLatencyExit(ctx, agentID, protocolPref)

	case UnifiedPolicyRoundRobin:
		return e.selectRoundRobinExitForClient(ctx, clientID, clientProtocol, agentID, protocolPref)

	default:
		// Defensive fallback — string-drift mustn't break routing.
		logger.Warning("[CrossProtocol] Unknown routing policy %q for client %d — falling back to lowest_latency", policy, clientID)
		return e.selectLowestLatencyExit(ctx, agentID, protocolPref)
	}
}

// getClientInterfaceInfo returns the interface ID and VPN type for a client
func (e *UnifiedRoutingEngine) getClientInterfaceInfo(ctx context.Context, clientID int, clientProtocol ClientProtocol) (int, string) {
	db := e.getDB()

	var interfaceID int
	var err error

	if clientProtocol == ClientProtocolWireGuard {
		err = db.QueryRowContext(ctx, `
			SELECT interface_id FROM wireguard_peers WHERE id = $1
		`, clientID).Scan(&interfaceID)
		if err == nil {
			return interfaceID, "wireguard"
		}
	} else {
		err = db.QueryRowContext(ctx, `
			SELECT interface_id FROM openvpn_clients WHERE id = $1
		`, clientID).Scan(&interfaceID)
		if err == nil {
			return interfaceID, "openvpn"
		}
	}

	return 0, ""
}

// selectExitFromPoolForClient selects the best exit from the interface pool based on policy
func (e *UnifiedRoutingEngine) selectExitFromPoolForClient(
	ctx context.Context,
	clientID int,
	clientProtocol ClientProtocol,
	policy UnifiedRoutingPolicy,
	protocolPref ProtocolPreference,
	poolExits []*UnifiedPoolExit,
) (*UnifiedExitSelection, error) {
	if len(poolExits) == 0 {
		return nil, fmt.Errorf("no exits available in pool for %s client %d", clientProtocol, clientID)
	}

	// Filter by protocol preference if specified
	var filtered []*UnifiedPoolExit
	if protocolPref == PreferWireGuard {
		for _, exit := range poolExits {
			if exit.ExitVPNType == ExitProtocolWireGuard {
				filtered = append(filtered, exit)
			}
		}
	} else if protocolPref == PreferOpenVPN {
		for _, exit := range poolExits {
			if exit.ExitVPNType == ExitProtocolOpenVPN {
				filtered = append(filtered, exit)
			}
		}
	}

	// Fall back to all exits if no match for protocol preference
	if len(filtered) == 0 {
		filtered = poolExits
	}

	var selected *UnifiedPoolExit
	var reason string

	switch policy {
	case UnifiedPolicyLowestLatency:
		// Pool is already sorted by priority then latency
		selected = filtered[0]
		reason = fmt.Sprintf("pool: lowest latency (%.1fms)", selected.LatencyMs)

	case UnifiedPolicyGeo:
		// Get client's country for geo matching
		clientCountry := e.getClientCountryForCrossProtocol(ctx, clientID, clientProtocol)
		if clientCountry != "" {
			for _, exit := range filtered {
				if exit.CountryCode == clientCountry {
					selected = exit
					reason = fmt.Sprintf("pool: geo match (%s in %s)", clientProtocol, clientCountry)
					break
				}
			}
		}
		if selected == nil {
			// Fallback to lowest latency in pool
			selected = filtered[0]
			if clientCountry != "" {
				reason = fmt.Sprintf("pool: geo fallback (no exit in %s, using lowest latency)", clientCountry)
			} else {
				reason = "pool: geo fallback (unknown client location, using lowest latency)"
			}
		}

	case UnifiedPolicyRoundRobin:
		// Use time-based rotation within the pool
		e.roundRobinMutex.Lock()
		key := fmt.Sprintf("pool:%s:%d", clientProtocol, clientID)
		index := e.roundRobinIndex[key]
		index = (index + 1) % len(filtered)
		e.roundRobinIndex[key] = index
		e.roundRobinMutex.Unlock()

		selected = filtered[index]
		reason = fmt.Sprintf("pool: round robin (index %d/%d)", index+1, len(filtered))

	case UnifiedPolicyManual:
		// For manual policy with pool, use highest priority exit
		selected = filtered[0]
		reason = "pool: manual (highest priority)"

	default:
		selected = filtered[0]
		reason = "pool: default selection"
	}

	// Convert UnifiedPoolExit to UnifiedExitSelection
	exitID := 0
	_, _ = fmt.Sscanf(selected.ExitID, "%d", &exitID)

	return &UnifiedExitSelection{
		ExitID:          exitID,
		ExitName:        selected.ExitName,
		Protocol:        selected.ExitVPNType,
		CountryCode:     selected.CountryCode,
		City:            selected.City,
		LatencyMs:       selected.LatencyMs,
		HealthStatus:    selected.HealthStatus,
		IsActive:        true,
		Namespace:       selected.Namespace,
		VethHost:        selected.VethHost,
		VethNs:          selected.VethNamespace,
		VethSubnet:      selected.VethSubnet,
		TunnelIP:        selected.TunnelIP,
		OverlayMTU:      selected.OverlayMTU,
		SelectionReason: fmt.Sprintf("%s (%s, priority %d)", reason, selected.ExitVPNType, selected.Priority),
	}, nil
}

// getClientCountryForCrossProtocol retrieves the client's country code for cross-protocol routing
func (e *UnifiedRoutingEngine) getClientCountryForCrossProtocol(ctx context.Context, clientID int, clientProtocol ClientProtocol) string {
	db := e.getDB()

	var lastSeenIP sql.NullString
	var storedCountry sql.NullString

	if clientProtocol == ClientProtocolWireGuard {
		_ = db.QueryRowContext(ctx, `
			SELECT last_seen_ip::text, client_country_code
			FROM wireguard_peers
			WHERE id = $1
		`, clientID).Scan(&lastSeenIP, &storedCountry)
	} else {
		// For OpenVPN, get from overlay_client_peers or extract from real_address
		_ = db.QueryRowContext(ctx, `
			SELECT split_part(c.real_address::text, '/', 1), COALESCE(ocp.client_country_code, '')
			FROM openvpn_clients c
			LEFT JOIN openvpn_overlay_client_peers ocp ON c.id = ocp.openvpn_client_id
			WHERE c.id = $1
		`, clientID).Scan(&lastSeenIP, &storedCountry)
	}

	// Try fresh GeoIP lookup
	if lastSeenIP.Valid && lastSeenIP.String != "" {
		if geoInfo := e.geoIP.Lookup(lastSeenIP.String); geoInfo != nil {
			return geoInfo.CountryCode
		}
	}

	return storedCountry.String
}

// selectManualExitForClient returns the manually assigned exit for any client type
func (e *UnifiedRoutingEngine) selectManualExitForClient(
	ctx context.Context,
	clientID int,
	clientProtocol ClientProtocol,
) (*UnifiedExitSelection, error) {
	db := e.getDB()

	var exitID int
	var exitType string

	// Query based on client protocol
	var query string
	if clientProtocol == ClientProtocolWireGuard {
		query = `
			SELECT
				COALESCE(routing_provider_peer_id, openvpn_exit_id) as exit_id,
				CASE
					WHEN routing_provider_peer_id IS NOT NULL THEN 'wireguard'
					WHEN openvpn_exit_id IS NOT NULL THEN 'openvpn'
					ELSE 'unknown'
				END as exit_type
			FROM peer_routing_rules
			WHERE peer_id = $1 AND enabled = true
			LIMIT 1
		`
	} else {
		query = `
			SELECT
				COALESCE(routing_provider_peer_id, openvpn_exit_id) as exit_id,
				CASE
					WHEN routing_provider_peer_id IS NOT NULL THEN 'wireguard'
					WHEN openvpn_exit_id IS NOT NULL THEN 'openvpn'
					ELSE 'unknown'
				END as exit_type
			FROM peer_routing_rules
			WHERE openvpn_client_id = $1 AND client_protocol = 'openvpn' AND enabled = true
			LIMIT 1
		`
	}

	err := db.QueryRowContext(ctx, query, clientID).Scan(&exitID, &exitType)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no manual exit assigned for %s client %d", clientProtocol, clientID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get manual exit: %w", err)
	}

	// Fetch exit details based on type
	if exitType == "wireguard" {
		return e.getWireGuardExitDetails(ctx, exitID, "manual assignment (cross-protocol)")
	}
	return e.getOpenVPNExitDetails(ctx, exitID, "manual assignment (cross-protocol)")
}

// selectGeoExitForClient selects exit based on client's geographic location
func (e *UnifiedRoutingEngine) selectGeoExitForClient(
	ctx context.Context,
	clientID int,
	clientProtocol ClientProtocol,
	agentID string,
	protocolPref ProtocolPreference,
) (*UnifiedExitSelection, error) {
	db := e.getDB()

	var lastSeenIP sql.NullString
	var storedCountry sql.NullString

	// Get client's location based on protocol
	// Note: Both last_seen_ip (WireGuard) and real_address (OpenVPN) are INET type
	// Explicit TEXT cast ensures consistent string conversion for GeoIP lookup
	var query string
	if clientProtocol == ClientProtocolWireGuard {
		query = `SELECT last_seen_ip::text, client_country_code FROM wireguard_peers WHERE id = $1`
	} else {
		// For OpenVPN: real_address may include CIDR suffix, use split_part to extract IP
		// Country code stored directly on openvpn_clients table
		query = `
			SELECT split_part(c.real_address::text, '/', 1),
			       c.client_country_code
			FROM openvpn_clients c
			WHERE c.id = $1
		`
	}

	err := db.QueryRowContext(ctx, query, clientID).Scan(&lastSeenIP, &storedCountry)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get client info: %w", err)
	}

	// Debug logging for geo routing
	logger.Info("[GeoRouting] Client %d (%s): lastSeenIP.Valid=%v, lastSeenIP.String='%s', storedCountry='%s'",
		clientID, clientProtocol, lastSeenIP.Valid, lastSeenIP.String, storedCountry.String)

	// Perform fresh GeoIP lookup
	var country string
	if lastSeenIP.Valid && lastSeenIP.String != "" {
		geoInfo := e.geoIP.Lookup(lastSeenIP.String)
		if geoInfo != nil {
			country = geoInfo.CountryCode
			logger.Debug("[GeoRouting] GeoIP lookup for '%s' returned country='%s'", lastSeenIP.String, country)

			// Persist country code for future fallback
			if country != "" {
				if clientProtocol == ClientProtocolWireGuard {
					_, _ = db.ExecContext(ctx, `
						UPDATE wireguard_peers SET client_country_code = $2 WHERE id = $1
					`, clientID, country)
				} else {
					_, _ = db.ExecContext(ctx, `
						UPDATE openvpn_clients SET client_country_code = $2 WHERE id = $1
					`, clientID, country)
				}
			}
		} else {
			logger.Warning("[GeoRouting] GeoIP lookup for '%s' returned nil", lastSeenIP.String)
		}
	} else {
		logger.Debug("[GeoRouting] Skipping GeoIP lookup: lastSeenIP not valid or empty")
	}
	if country == "" {
		country = storedCountry.String
		logger.Debug("[GeoRouting] Using stored country: '%s'", country)
	}

	// Try to find exit in same country with protocol preference
	if country != "" {
		exit, err := e.findExitByCountry(ctx, agentID, country, protocolPref)
		if err == nil && exit != nil {
			exit.SelectionReason = fmt.Sprintf("geo match: %s client in %s (%s)",
				clientProtocol, country, exit.Protocol)
			return exit, nil
		}
	}

	// Before falling back to lowest latency, check if client already has a working
	// geo-matched route - don't overwrite a good route with a fallback
	if country == "" {
		var existingExitID sql.NullInt64
		_ = db.QueryRowContext(ctx, `
			SELECT routing_provider_peer_id FROM peer_routing_rules
			WHERE openvpn_client_id = $1 AND routing_policy = 'geo_nearest'
		`, clientID).Scan(&existingExitID)
		if existingExitID.Valid && existingExitID.Int64 > 0 {
			// Client already has a geo route, return that exit instead of overwriting with fallback
			exitDetails, exErr := e.getWireGuardExitDetails(ctx, int(existingExitID.Int64), "preserved existing geo route")
			if exErr == nil && exitDetails != nil {
				exitDetails.SelectionReason = "geo preserved: country unknown, keeping existing geo route"
				logger.Info("[GeoRouting] Preserving existing geo route for %s client %d (exit %d)",
					clientProtocol, clientID, existingExitID.Int64)
				return exitDetails, nil
			}
		}
	}

	// Fallback to lowest latency
	exit, err := e.selectLowestLatencyExit(ctx, agentID, protocolPref)
	if err != nil {
		return nil, err
	}
	exit.SelectionReason = fmt.Sprintf("geo fallback: no exit in %s for %s client (%s)",
		country, clientProtocol, exit.Protocol)
	return exit, nil
}

// selectRoundRobinExitForClient rotates through exits for a client
func (e *UnifiedRoutingEngine) selectRoundRobinExitForClient(
	ctx context.Context,
	clientID int,
	clientProtocol ClientProtocol,
	agentID string,
	protocolPref ProtocolPreference,
) (*UnifiedExitSelection, error) {
	db := e.getDB()

	var region sql.NullString
	var intervalSeconds sql.NullInt64

	// Get round robin config
	var query string
	if clientProtocol == ClientProtocolWireGuard {
		query = `
			SELECT round_robin_region, round_robin_interval_seconds
			FROM peer_routing_rules
			WHERE peer_id = $1 AND enabled = true
			LIMIT 1
		`
	} else {
		query = `
			SELECT round_robin_region, round_robin_interval_seconds
			FROM peer_routing_rules
			WHERE openvpn_client_id = $1 AND client_protocol = 'openvpn' AND enabled = true
			LIMIT 1
		`
	}

	err := db.QueryRowContext(ctx, query, clientID).Scan(&region, &intervalSeconds)
	if err == sql.ErrNoRows {
		region.String = "europe"
		region.Valid = true
	} else if err != nil {
		return nil, fmt.Errorf("failed to get round robin config: %w", err)
	}

	regionCode := region.String
	if regionCode == "" {
		regionCode = "europe"
	}

	// Get exits in region from both protocols
	exits, err := e.getExitsInRegion(ctx, agentID, regionCode, protocolPref)
	if err != nil || len(exits) == 0 {
		return nil, fmt.Errorf("no exits in region %s: %w", regionCode, err)
	}

	// Calculate rotation index
	e.roundRobinMutex.Lock()
	defer e.roundRobinMutex.Unlock()

	key := fmt.Sprintf("%s:%s:%s:%d", agentID, regionCode, protocolPref, clientID)
	index := e.roundRobinIndex[key]
	index = (index + 1) % len(exits)
	e.roundRobinIndex[key] = index

	selected := exits[index]
	selected.SelectionReason = fmt.Sprintf("round robin: %s region, index %d/%d for %s client (%s)",
		regionCode, index+1, len(exits), clientProtocol, selected.Protocol)
	selected.Region = regionCode

	return selected, nil
}

// FindClientsOnUnhealthyExits returns all clients currently routed through unhealthy exits
// This is used by the health rerouter to find clients that need failover
func (e *UnifiedRoutingEngine) FindClientsOnUnhealthyExits(ctx context.Context) ([]UnhealthyExitClient, error) {
	db := e.getDB()

	// Use the database function we created in the migration
	rows, err := db.QueryContext(ctx, `SELECT * FROM find_clients_on_unhealthy_exits()`)
	if err != nil {
		// Fallback to inline query if function doesn't exist
		logger.Debug("find_clients_on_unhealthy_exits function not found, using inline query")
		return e.findClientsOnUnhealthyExitsInline(ctx)
	}
	defer rows.Close()

	var clients []UnhealthyExitClient
	for rows.Next() {
		var c UnhealthyExitClient
		var clientProtocol, exitProtocol, routingPolicy, protocolPref string

		// Note: DB function returns 9 columns, inline query returns 10 (with client_network)
		// For DB function, we'll set ClientNetwork to empty and it will be resolved later
		if err := rows.Scan(
			&clientProtocol, &c.ClientID, &c.ClientName, &c.AgentID,
			&exitProtocol, &c.CurrentExitID, &c.CurrentExitName,
			&routingPolicy, &protocolPref,
		); err != nil {
			logger.Warning("Failed to scan unhealthy exit client: %v", err)
			continue
		}

		c.ClientProtocol = ClientProtocol(clientProtocol)
		c.CurrentExitProtocol = exitProtocol
		c.RoutingPolicy = routingPolicy
		c.ProtocolPreference = protocolPref
		c.ClientNetwork = "" // Will be resolved by caller if needed

		clients = append(clients, c)
	}

	return clients, nil
}

// findClientsOnUnhealthyExitsInline is a fallback when the DB function doesn't exist
func (e *UnifiedRoutingEngine) findClientsOnUnhealthyExitsInline(ctx context.Context) ([]UnhealthyExitClient, error) {
	db := e.getDB()

	query := `
		-- WireGuard clients on unhealthy WireGuard exits
		SELECT
			'wireguard'::VARCHAR(20) AS client_protocol,
			r.peer_id AS client_id,
			p.peer_name AS client_name,
			COALESCE(p.allowed_ips, '') AS client_network,
			i.agent_id,
			'wireguard'::VARCHAR(20) AS current_exit_protocol,
			r.routing_provider_peer_id AS current_exit_id,
			ep.peer_name AS current_exit_name,
			r.routing_policy,
			COALESCE(r.protocol_preference, 'any') AS protocol_preference
		FROM peer_routing_rules r
		JOIN wireguard_peers p ON r.peer_id = p.id
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
		WHERE r.enabled = true
		  AND r.routing_provider_peer_id IS NOT NULL
		  AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

		UNION ALL

		-- WireGuard clients on unhealthy OpenVPN exits
		SELECT
			'wireguard'::VARCHAR(20) AS client_protocol,
			r.peer_id AS client_id,
			p.peer_name AS client_name,
			COALESCE(p.allowed_ips, '') AS client_network,
			i.agent_id,
			'openvpn'::VARCHAR(20) AS current_exit_protocol,
			r.openvpn_exit_id AS current_exit_id,
			oe.exit_name AS current_exit_name,
			r.routing_policy,
			COALESCE(r.protocol_preference, 'any') AS protocol_preference
		FROM peer_routing_rules r
		JOIN wireguard_peers p ON r.peer_id = p.id
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
		WHERE r.enabled = true
		  AND r.openvpn_exit_id IS NOT NULL
		  AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

		UNION ALL

		-- OpenVPN clients on unhealthy WireGuard exits
		SELECT
			'openvpn'::VARCHAR(20) AS client_protocol,
			r.openvpn_client_id AS client_id,
			c.client_name,
			COALESCE(host(c.virtual_address), '') AS client_network,
			oi.agent_id,
			'wireguard'::VARCHAR(20) AS current_exit_protocol,
			r.routing_provider_peer_id AS current_exit_id,
			ep.peer_name AS current_exit_name,
			r.routing_policy,
			COALESCE(r.protocol_preference, 'any') AS protocol_preference
		FROM peer_routing_rules r
		JOIN openvpn_clients c ON r.openvpn_client_id = c.id
		JOIN openvpn_interfaces oi ON c.interface_id = oi.id
		JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
		WHERE r.enabled = true
		  AND r.client_protocol = 'openvpn'
		  AND r.routing_provider_peer_id IS NOT NULL
		  AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

		UNION ALL

		-- OpenVPN clients on unhealthy OpenVPN exits
		SELECT
			'openvpn'::VARCHAR(20) AS client_protocol,
			r.openvpn_client_id AS client_id,
			c.client_name,
			COALESCE(host(c.virtual_address), '') AS client_network,
			oi.agent_id,
			'openvpn'::VARCHAR(20) AS current_exit_protocol,
			r.openvpn_exit_id AS current_exit_id,
			oe.exit_name AS current_exit_name,
			r.routing_policy,
			COALESCE(r.protocol_preference, 'any') AS protocol_preference
		FROM peer_routing_rules r
		JOIN openvpn_clients c ON r.openvpn_client_id = c.id
		JOIN openvpn_interfaces oi ON c.interface_id = oi.id
		JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
		WHERE r.enabled = true
		  AND r.client_protocol = 'openvpn'
		  AND r.openvpn_exit_id IS NOT NULL
		  AND (oe.health_status = 'unhealthy' OR oe.is_active = false)
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to find clients on unhealthy exits: %w", err)
	}
	defer rows.Close()

	var clients []UnhealthyExitClient
	for rows.Next() {
		var c UnhealthyExitClient
		var clientProtocol, exitProtocol, routingPolicy, protocolPref string

		if err := rows.Scan(
			&clientProtocol, &c.ClientID, &c.ClientName, &c.ClientNetwork, &c.AgentID,
			&exitProtocol, &c.CurrentExitID, &c.CurrentExitName,
			&routingPolicy, &protocolPref,
		); err != nil {
			continue
		}

		c.ClientProtocol = ClientProtocol(clientProtocol)
		c.CurrentExitProtocol = exitProtocol
		c.RoutingPolicy = routingPolicy
		c.ProtocolPreference = protocolPref

		clients = append(clients, c)
	}

	return clients, nil
}

// UpdateRoutingRule updates or creates a routing rule for a client
func (e *UnifiedRoutingEngine) UpdateRoutingRule(
	ctx context.Context,
	clientID int,
	clientProtocol ClientProtocol,
	exitID int,
	exitProtocol ExitProtocol,
	policy UnifiedRoutingPolicy,
	protocolPref ProtocolPreference,
) error {
	db := e.getDB()

	// Prepare exit columns based on protocol
	var wgExitID, ovpnExitID *int
	if exitProtocol == ExitProtocolWireGuard {
		wgExitID = &exitID
	} else {
		ovpnExitID = &exitID
	}

	// Upsert based on client protocol
	var query string
	var args []interface{}

	if clientProtocol == ClientProtocolWireGuard {
		query = `
			INSERT INTO peer_routing_rules (
				peer_id, routing_provider_peer_id, openvpn_exit_id,
				routing_policy, protocol_preference, client_protocol, enabled, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, 'wireguard', true, NOW(), NOW())
			ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = TRUE
			DO UPDATE SET
				routing_provider_peer_id = EXCLUDED.routing_provider_peer_id,
				openvpn_exit_id = EXCLUDED.openvpn_exit_id,
				routing_policy = EXCLUDED.routing_policy,
				protocol_preference = EXCLUDED.protocol_preference,
				updated_at = NOW()
		`
		args = []interface{}{clientID, wgExitID, ovpnExitID, string(policy), string(protocolPref)}
	} else {
		// For OpenVPN clients, we need to get the server_interface_id from the overlay provider
		var serverInterfaceID int
		err := db.QueryRowContext(ctx, `
			SELECT oi.overlay_provider_interface_id
			FROM openvpn_clients oc
			JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
			WHERE oc.id = $1 AND oi.overlay_provider_interface_id IS NOT NULL
		`, clientID).Scan(&serverInterfaceID)
		if err != nil {
			return fmt.Errorf("failed to get server_interface_id for OpenVPN client: %w", err)
		}

		query = `
			INSERT INTO peer_routing_rules (
				server_interface_id, openvpn_client_id, routing_provider_peer_id, openvpn_exit_id,
				routing_policy, protocol_preference, client_protocol, exit_protocol, enabled, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, 'openvpn', $7, true, NOW(), NOW())
			ON CONFLICT (openvpn_client_id) WHERE openvpn_client_id IS NOT NULL AND enabled = true
			DO UPDATE SET
				routing_provider_peer_id = EXCLUDED.routing_provider_peer_id,
				openvpn_exit_id = EXCLUDED.openvpn_exit_id,
				routing_policy = EXCLUDED.routing_policy,
				protocol_preference = EXCLUDED.protocol_preference,
				exit_protocol = EXCLUDED.exit_protocol,
				updated_at = NOW()
		`
		args = []interface{}{serverInterfaceID, clientID, wgExitID, ovpnExitID, string(policy), string(protocolPref), string(exitProtocol)}
	}

	_, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update routing rule: %w", err)
	}

	return nil
}

// GetRoutingAssignment returns the current routing assignment for a client
func (e *UnifiedRoutingEngine) GetRoutingAssignment(
	ctx context.Context,
	clientID int,
	clientProtocol ClientProtocol,
) (*RoutingAssignment, error) {
	db := e.getDB()

	assignment := &RoutingAssignment{
		ClientID:       clientID,
		ClientProtocol: clientProtocol,
	}

	// Build query based on client protocol
	var query string
	if clientProtocol == ClientProtocolWireGuard {
		query = `
			SELECT
				p.peer_name,
				i.agent_id,
				r.routing_policy,
				CASE
					WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
					WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'
					ELSE NULL
				END as exit_protocol,
				COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) as exit_id,
				CASE
					WHEN r.routing_provider_peer_id IS NOT NULL THEN wp.peer_name
					WHEN r.openvpn_exit_id IS NOT NULL THEN oe.exit_name
					ELSE NULL
				END as exit_name,
				CASE
					WHEN r.routing_provider_peer_id IS NOT NULL THEN wp.network_namespace
					WHEN r.openvpn_exit_id IS NOT NULL THEN oe.network_namespace
					ELSE NULL
				END as namespace
			FROM peer_routing_rules r
			JOIN wireguard_peers p ON r.peer_id = p.id
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			LEFT JOIN wireguard_peers wp ON r.routing_provider_peer_id = wp.id
			LEFT JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
			WHERE r.peer_id = $1 AND r.enabled = true
			LIMIT 1
		`
	} else {
		query = `
			SELECT
				c.client_name,
				oi.agent_id,
				r.routing_policy,
				CASE
					WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
					WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'
					ELSE NULL
				END as exit_protocol,
				COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) as exit_id,
				CASE
					WHEN r.routing_provider_peer_id IS NOT NULL THEN wp.peer_name
					WHEN r.openvpn_exit_id IS NOT NULL THEN oe.exit_name
					ELSE NULL
				END as exit_name,
				CASE
					WHEN r.routing_provider_peer_id IS NOT NULL THEN wp.network_namespace
					WHEN r.openvpn_exit_id IS NOT NULL THEN oe.network_namespace
					ELSE NULL
				END as namespace
			FROM peer_routing_rules r
			JOIN openvpn_clients c ON r.openvpn_client_id = c.id
			JOIN openvpn_interfaces oi ON c.interface_id = oi.id
			LEFT JOIN wireguard_peers wp ON r.routing_provider_peer_id = wp.id
			LEFT JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
			WHERE r.openvpn_client_id = $1 AND r.client_protocol = 'openvpn' AND r.enabled = true
			LIMIT 1
		`
	}

	var exitProtocol, exitName, namespace sql.NullString
	var exitID sql.NullInt64

	err := db.QueryRowContext(ctx, query, clientID).Scan(
		&assignment.ClientName,
		&assignment.AgentID,
		&assignment.RoutingPolicy,
		&exitProtocol,
		&exitID,
		&exitName,
		&namespace,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no routing assignment found for %s client %d", clientProtocol, clientID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get routing assignment: %w", err)
	}

	if exitProtocol.Valid {
		assignment.ExitProtocol = ExitProtocol(exitProtocol.String)
	}
	if exitID.Valid {
		assignment.ExitID = int(exitID.Int64)
	}
	if exitName.Valid {
		assignment.ExitName = exitName.String
	}
	if namespace.Valid {
		assignment.Namespace = namespace.String
	}

	assignment.IsActive = assignment.ExitID > 0

	return assignment, nil
}

// BuildRoutingCommand constructs a WebSocket command for applying routing
func (e *UnifiedRoutingEngine) BuildRoutingCommand(
	clientID int,
	clientProtocol ClientProtocol,
	clientNetwork string,
	exit *UnifiedExitSelection,
) *CrossProtocolRoutingCommand {
	return &CrossProtocolRoutingCommand{
		Command:        "apply_cross_protocol_routing",
		ClientID:       clientID,
		ClientProtocol: string(clientProtocol),
		ClientNetwork:  clientNetwork,
		ExitID:         exit.ExitID,
		ExitProtocol:   string(exit.Protocol),
		Namespace:      exit.Namespace,
		VethHost:       exit.VethHost,
		VethNs:         exit.VethNs,
		VethSubnet:     exit.VethSubnet,
		TunnelIP:       exit.TunnelIP,
		OverlayMTU:     exit.OverlayMTU,
		RequestID:      fmt.Sprintf("route-%s-%d-%d", clientProtocol, clientID, time.Now().UnixNano()),
	}
}

// getExitByID retrieves exit details by ID and protocol type
// This is a unified method that routes to the appropriate protocol-specific method
func (e *UnifiedRoutingEngine) getExitByID(ctx context.Context, exitID int, exitProtocol ExitProtocol) (*UnifiedExitSelection, error) {
	switch exitProtocol {
	case ExitProtocolWireGuard:
		return e.getWireGuardExitDetails(ctx, exitID, "direct lookup")
	case ExitProtocolOpenVPN:
		return e.getOpenVPNExitDetails(ctx, exitID, "direct lookup")
	default:
		return nil, fmt.Errorf("unknown exit protocol: %s", exitProtocol)
	}
}

// GetCrossProtocolStats returns statistics about cross-protocol routing
func (e *UnifiedRoutingEngine) GetCrossProtocolStats(ctx context.Context, agentID string) (*CrossProtocolRoutingStats, error) {
	db := e.getDB()

	stats := &CrossProtocolRoutingStats{}

	// Count clients by protocol
	err := db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE client_protocol = 'wireguard' OR client_protocol IS NULL) as wg_clients,
			COUNT(*) FILTER (WHERE client_protocol = 'openvpn') as ovpn_clients
		FROM peer_routing_rules
		WHERE enabled = true
	`).Scan(&stats.WireGuardClients, &stats.OpenVPNClients)
	if err != nil {
		return nil, fmt.Errorf("failed to count clients: %w", err)
	}
	stats.TotalClients = stats.WireGuardClients + stats.OpenVPNClients

	// Count exits by protocol
	var wgExits, ovpnExits int
	err = db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM wireguard_peers p
			 JOIN wireguard_interfaces i ON p.interface_id = i.id
			 WHERE i.agent_id = $1 AND i.interface_role = 'overlay_providers' AND p.is_connected = true),
			(SELECT COUNT(*) FROM openvpn_overlay_exits e
			 JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
			 WHERE pr.agent_id = $1 AND e.is_active = true)
	`, agentID).Scan(&wgExits, &ovpnExits)
	if err != nil {
		return nil, fmt.Errorf("failed to count exits: %w", err)
	}
	stats.WireGuardExits = wgExits
	stats.OpenVPNExits = ovpnExits
	stats.TotalExits = wgExits + ovpnExits

	// Count active routing combinations
	err = db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE (client_protocol = 'wireguard' OR client_protocol IS NULL) AND routing_provider_peer_id IS NOT NULL) as wg_to_wg,
			COUNT(*) FILTER (WHERE (client_protocol = 'wireguard' OR client_protocol IS NULL) AND openvpn_exit_id IS NOT NULL) as wg_to_ovpn,
			COUNT(*) FILTER (WHERE client_protocol = 'openvpn' AND routing_provider_peer_id IS NOT NULL) as ovpn_to_wg,
			COUNT(*) FILTER (WHERE client_protocol = 'openvpn' AND openvpn_exit_id IS NOT NULL) as ovpn_to_ovpn
		FROM peer_routing_rules
		WHERE enabled = true
	`).Scan(
		&stats.ActiveWireGuardToWireGuard,
		&stats.ActiveWireGuardToOpenVPN,
		&stats.ActiveOpenVPNToWireGuard,
		&stats.ActiveOpenVPNToOpenVPN,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to count routing combinations: %w", err)
	}

	// Count healthy vs unhealthy exits
	err = db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM wireguard_peers p
			 JOIN wireguard_interfaces i ON p.interface_id = i.id
			 WHERE i.agent_id = $1 AND i.interface_role = 'overlay_providers' AND p.health_status = 'healthy') +
			(SELECT COUNT(*) FROM openvpn_overlay_exits e
			 JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
			 WHERE pr.agent_id = $1 AND e.health_status = 'healthy') as healthy,
			(SELECT COUNT(*) FROM wireguard_peers p
			 JOIN wireguard_interfaces i ON p.interface_id = i.id
			 WHERE i.agent_id = $1 AND i.interface_role = 'overlay_providers' AND p.health_status = 'unhealthy') +
			(SELECT COUNT(*) FROM openvpn_overlay_exits e
			 JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
			 WHERE pr.agent_id = $1 AND e.health_status = 'unhealthy') as unhealthy
	`, agentID).Scan(&stats.HealthyExits, &stats.UnhealthyExits)
	if err != nil {
		logger.Warning("Failed to count exit health: %v", err)
	}

	// Count pending reroutes
	clients, err := e.FindClientsOnUnhealthyExits(ctx)
	if err == nil {
		stats.PendingReroutes = len(clients)
	}

	return stats, nil
}
