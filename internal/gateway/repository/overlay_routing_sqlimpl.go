package repository

import (
	"context"
	"database/sql"
	"strconv"
)

// OverlayRoutingSQL is the production *sql.DB-backed
// OverlayRoutingRepository.
type OverlayRoutingSQL struct {
	db *sql.DB
}

// NewOverlayRoutingSQL returns an OverlayRoutingSQL bound to the given
// *sql.DB.
func NewOverlayRoutingSQL(db *sql.DB) *OverlayRoutingSQL {
	return &OverlayRoutingSQL{db: db}
}

// DeleteBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's DeleteBypassNetwork. SQL
// preserved verbatim.
func (r *OverlayRoutingSQL) DeleteBypassNetwork(ctx context.Context, networkID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM overlay_bypass_networks WHERE id = $1`,
		networkID,
	)
	return err
}

// ExitsInRegionRows migrated from
// cmd/gateway/overlay_client_routing.go's getExitsInRegion. SQL
// preserved verbatim including the array-membership JOIN
// (country_codes = ANY(region.country_codes)) and the health +
// dns_only filters.
func (r *OverlayRoutingSQL) ExitsInRegionRows(ctx context.Context, providerInterfaceID int, regionCode string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND ($2 = '' OR EXISTS (SELECT 1 FROM overlay_exit_regions r WHERE r.region_code = $2
		       AND COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)))
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC NULLS LAST
	`, providerInterfaceID, regionCode)
}

// GetRegionForCountry migrated from
// cmd/gateway/overlay_client_routing.go's getRegionForCountry. SQL
// preserved verbatim including the LIMIT 1 deterministic-pick on
// accidental multi-region country assignment.
func (r *OverlayRoutingSQL) GetRegionForCountry(ctx context.Context, countryCode string) (string, error) {
	var region string
	err := r.db.QueryRowContext(ctx, `
		SELECT region_code FROM overlay_exit_regions
		WHERE $1 = ANY(country_codes) LIMIT 1
	`, countryCode).Scan(&region)
	return region, err
}

// ExitsFromInterfacePoolRows migrated from
// cmd/gateway/overlay_client_routing.go's getExitsFromInterfacePool.
// SQL preserved verbatim including the 14 CASE-projected output
// columns, the two LEFT JOINs against wireguard_peers and
// openvpn_overlay_exits (each gated on a.exit_vpn_type), and the
// per-protocol "is_active / is_connected + health" union filter that
// rules out unhealthy or disconnected exits.
//
// The id-cast pattern (id::VARCHAR(36)) preserves a subtle aspect of
// the original schema where overlay_provider_interface_exits.exit_id
// is text-typed for cross-protocol uniformity while the protocol-
// owned exit tables use integer ids.
// A WireGuard member's country is the effective one (geolocated before the
// provider's label), as in WireGuardSQL.ExitByCountryForInterfaceRow.
func (r *OverlayRoutingSQL) ExitsFromInterfacePoolRows(ctx context.Context, clientInterfaceID int, clientVPNType string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			a.exit_id,
			a.exit_vpn_type,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.peer_name
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
			END AS exit_name,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN UPPER(COALESCE(NULLIF(TRIM(wp.geo_country_code), ''), wp.provider_country_code, wp.country_code))
				WHEN a.exit_vpn_type = 'openvpn' THEN UPPER(COALESCE(NULLIF(TRIM(oe.geo_country_code), ''), oe.country_code))
			END AS country_code,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.provider_city
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.city
			END AS city,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.latency_ms
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms::FLOAT
			END AS latency_ms,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.health_status
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
			END AS health_status,
			COALESCE(a.priority, 100) as priority,
			COALESCE(a.weight, 100) as weight,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.network_namespace
				ELSE NULL
			END AS namespace,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_host
				ELSE NULL
			END AS veth_host,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_namespace
				ELSE NULL
			END AS veth_namespace,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_subnet
				ELSE NULL
			END AS veth_subnet,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.tunnel_ip
				ELSE NULL
			END AS tunnel_ip
		FROM overlay_provider_interface_exits a
		LEFT JOIN wireguard_peers wp ON a.exit_vpn_type = 'wireguard' AND a.exit_id = wp.id::VARCHAR(36)
		LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36)
		WHERE a.interface_id = $1
		  AND a.interface_vpn_type = $2
		  AND a.enabled = true
		  AND (
		    (a.exit_vpn_type = 'wireguard' AND wp.is_connected = true AND wp.health_status IN ('healthy', 'unknown'))
		    OR
		    (a.exit_vpn_type = 'openvpn' AND oe.is_active = true AND oe.health_status IN ('healthy', 'degraded'))
		  )
		ORDER BY a.priority ASC, latency_ms ASC NULLS LAST
	`, clientInterfaceID, clientVPNType)
}

// BypassNetworksByInterfaceRows migrated from
// cmd/gateway/overlay_client_routing.go's GetBypassNetworks. SQL
// preserved verbatim including the network::text cast that produces
// the CIDR string form ("10.0.0.0/24") and the ORDER BY
// priority, network ASC.
func (r *OverlayRoutingSQL) BypassNetworksByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, network::text, description, enabled, priority
		FROM overlay_bypass_networks
		WHERE interface_id = $1
		ORDER BY priority ASC, network ASC
	`, interfaceID)
}

// InsertBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's AddBypassNetwork. SQL
// preserved verbatim including the RETURNING id tail. The handler
// branches on err containing "duplicate" to detect uniqueness
// violations -- that string lookup stays at the call site since it
// matches against the surfaced postgres error message.
func (r *OverlayRoutingSQL) InsertBypassNetwork(ctx context.Context, interfaceID int, network, description string, priority int) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO overlay_bypass_networks (interface_id, network, description, priority)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, interfaceID, network, description, priority).Scan(&id)
	return id, err
}

// AvailableExitsForInterfaceWithRegionRows migrated from
// cmd/gateway/overlay_client_routing.go's GetAvailableExits. SQL
// preserved verbatim including the LEFT JOIN to overlay_exit_regions
// (region_code may surface as NULL for exits whose country isn't
// mapped), the ORDER BY region_code, latency_ms NULLS LAST sequence,
// and the connected/healthy filters.
func (r *OverlayRoutingSQL) AvailableExitsForInterfaceWithRegionRows(ctx context.Context, providerInterfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			r.region_code
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		WHERE i.id = $1
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		ORDER BY r.region_code, p.latency_ms ASC NULLS LAST
	`, providerInterfaceID)
}

// UnifiedInterfacePoolExitsRows migrated from
// cmd/gateway/unified_routing_engine.go's getExitsFromInterfacePool.
// SQL preserved verbatim. This is the 3-part UNION ALL that drives
// the unified exit pool, projecting a single 15-column shape across:
//
//  1. Explicit pool exits from overlay_provider_interface_exits with
//     per-protocol CASE projection.
//  2. Implicit WireGuard exits via wireguard_interfaces.
//     overlay_provider_interface_id (for WG client interfaces).
//  3. Implicit WireGuard exits via openvpn_interfaces.
//     overlay_provider_interface_id (for OV client interfaces).
//
// The id::VARCHAR(36) casts preserve a subtle schema-level constraint:
// overlay_provider_interface_exits.exit_id is text-typed for cross-
// protocol uniformity, while the protocol-owned exit tables use
// integer ids.
//
// The "ELSE 1400" branch in the overlay_mtu CASE preserves a 1400-
// default MTU for non-WireGuard pool exits (OpenVPN exits don't
// expose an interface MTU column).
//
// veth_subnet CASE -- the ::TEXT cast on the OpenVPN branch is load
// bearing, not cosmetic. openvpn_overlay_exits.veth_subnet is cidr and
// wireguard_peers.overlay_veth_subnet is cidr; the WireGuard branch
// already cast to TEXT, so the CASE mixed cidr with text and Postgres
// rejected the whole statement at PARSE time:
//
//	ERROR:  CASE types cidr and text cannot be matched
//
// Every call therefore failed, getExitsFromInterfacePool
// (cmd/gateway/unified_routing_pool.go:47) returned "failed to query
// interface exit pool" for every interface, and the exit pool -- the only
// exit source for a shield interface that has explicit pool assignments --
// was empty in production. Both branches now yield text, which is what the
// caller scans (sql.NullString -> UnifiedPoolExit.VethSubnet) and what the
// two UNION ALL legs below already emit.
func (r *OverlayRoutingSQL) UnifiedInterfacePoolExitsRows(ctx context.Context, clientInterfaceID, clientVPNType interface{}) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		-- Part 1: Explicit exits from overlay_provider_interface_exits table
		SELECT
			a.exit_id,
			a.exit_vpn_type,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.peer_name
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
			END AS exit_name,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN UPPER(COALESCE(NULLIF(TRIM(wp.geo_country_code), ''), wp.provider_country_code, wp.country_code))
				WHEN a.exit_vpn_type = 'openvpn' THEN UPPER(COALESCE(NULLIF(TRIM(oe.geo_country_code), ''), oe.country_code))
			END AS country_code,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.provider_city
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.city
			END AS city,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.latency_ms
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms::FLOAT
			END AS latency_ms,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.health_status
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
			END AS health_status,
			COALESCE(a.priority, 100) as priority,
			COALESCE(a.weight, 100) as weight,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.network_namespace
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.network_namespace
			END AS namespace,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_host
				WHEN a.exit_vpn_type = 'wireguard' THEN NULL
			END AS veth_host,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_namespace
				WHEN a.exit_vpn_type = 'wireguard' THEN NULL
			END AS veth_namespace,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_subnet::TEXT
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.overlay_veth_subnet::TEXT
			END AS veth_subnet,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.tunnel_ip
				WHEN a.exit_vpn_type = 'wireguard' THEN NULL
			END AS tunnel_ip,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN COALESCE(wi.mtu, 1420)
				ELSE 1400
			END AS overlay_mtu
		FROM overlay_provider_interface_exits a
		LEFT JOIN wireguard_peers wp ON a.exit_vpn_type = 'wireguard' AND a.exit_id = wp.id::VARCHAR(36)
		LEFT JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36)
		WHERE a.interface_id = $1
		  AND a.interface_vpn_type = $2
		  AND a.enabled = true
		  AND (
		    (a.exit_vpn_type = 'wireguard' AND wp.is_connected = true AND wp.health_status IN ('healthy', 'unknown') AND COALESCE(wp.dns_only, false) = false)
		    OR
		    (a.exit_vpn_type = 'openvpn' AND oe.is_active = true AND oe.health_status IN ('healthy', 'degraded') AND COALESCE(oe.dns_only, false) = false)
		  )

		UNION ALL

		-- Part 2: Implicit WireGuard exits from overlay_provider_interface_id (for WireGuard client interfaces)
		SELECT
			wp.id::VARCHAR(36) AS exit_id,
			'wireguard'::VARCHAR(20) AS exit_vpn_type,
			wp.peer_name AS exit_name,
			COALESCE(wp.provider_country_code, wp.country_code) AS country_code,
			wp.provider_city AS city,
			wp.latency_ms,
			wp.health_status,
			50 AS priority,  -- Higher priority (lower number) for native WireGuard exits
			100 AS weight,
			wp.network_namespace AS namespace,
			NULL AS veth_host,
			NULL AS veth_namespace,
			wp.overlay_veth_subnet::TEXT AS veth_subnet,
			NULL AS tunnel_ip,
			COALESCE(provider_if.mtu, 1420) AS overlay_mtu
		FROM wireguard_interfaces client_if
		JOIN wireguard_peers wp ON wp.interface_id = client_if.overlay_provider_interface_id
		JOIN wireguard_interfaces provider_if ON wp.interface_id = provider_if.id
		WHERE client_if.id = $1
		  AND $2 = 'wireguard'
		  AND client_if.overlay_provider_interface_id IS NOT NULL
		  AND wp.is_connected = true
		  AND wp.health_status IN ('healthy', 'unknown')
		  AND wp.latency_ms IS NOT NULL
		  AND wp.latency_ms > 0
		  AND COALESCE(wp.dns_only, false) = false

		UNION ALL

		-- Part 3: Implicit WireGuard exits from overlay_provider_interface_id (for OpenVPN client interfaces)
		SELECT
			wp.id::VARCHAR(36) AS exit_id,
			'wireguard'::VARCHAR(20) AS exit_vpn_type,
			wp.peer_name AS exit_name,
			COALESCE(wp.provider_country_code, wp.country_code) AS country_code,
			wp.provider_city AS city,
			wp.latency_ms,
			wp.health_status,
			50 AS priority,  -- Higher priority for native WireGuard exits
			100 AS weight,
			wp.network_namespace AS namespace,
			NULL AS veth_host,
			NULL AS veth_namespace,
			wp.overlay_veth_subnet::TEXT AS veth_subnet,
			NULL AS tunnel_ip,
			COALESCE(provider_if.mtu, 1420) AS overlay_mtu
		FROM openvpn_interfaces client_if
		JOIN wireguard_peers wp ON wp.interface_id = client_if.overlay_provider_interface_id
		JOIN wireguard_interfaces provider_if ON wp.interface_id = provider_if.id
		WHERE client_if.id = $1
		  AND $2 = 'openvpn'
		  AND client_if.overlay_provider_interface_id IS NOT NULL
		  AND wp.is_connected = true
		  AND wp.health_status IN ('healthy', 'unknown')
		  AND wp.latency_ms IS NOT NULL
		  AND wp.latency_ms > 0
		  AND COALESCE(wp.dns_only, false) = false

		ORDER BY priority ASC, latency_ms ASC NULLS LAST
	`, clientInterfaceID, clientVPNType)
}

// AvailableRegionsWithExitCountRows migrated from
// cmd/gateway/overlay_client_routing.go's GetAvailableRegions. SQL
// preserved verbatim including the three "OR ... IS NULL" clauses
// that keep zero-exit regions in the result set so the operator UI
// can show "no exits in region X" instead of hiding the region.
func (r *OverlayRoutingSQL) AvailableRegionsWithExitCountRows(ctx context.Context, providerInterfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			r.region_code,
			r.region_name,
			COUNT(p.id) as exit_count
		FROM overlay_exit_regions r
		LEFT JOIN wireguard_peers p ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		LEFT JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE (i.id = $1 OR i.id IS NULL)
		  AND (p.is_connected = true OR p.id IS NULL)
		  AND (p.health_status = 'healthy' OR p.id IS NULL)
		GROUP BY r.region_code, r.region_name
		ORDER BY r.region_name
	`, providerInterfaceID)
}

// FindClientsOnUnhealthyExitsRows migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// findClientsOnUnhealthyExitsInline. SQL preserved verbatim including
// the 4-part UNION ALL projecting a uniform 10-column shape, the
// COALESCE on protocol_preference (defaults to 'any'), and the
// per-branch unhealthy-OR-disconnected filter
// (ep.is_connected = false vs oe.is_active = false). Pattern-D
// row-handoff.
func (r *OverlayRoutingSQL) FindClientsOnUnhealthyExitsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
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
	`)
}

// FindClientsOnUnhealthyExitsFnRows migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// FindClientsOnUnhealthyExits primary path. SQL preserved verbatim:
// SELECT * FROM find_clients_on_unhealthy_exits(). The Postgres
// function returns 9 columns (no client_network), distinct from the
// 10-col inline UNION ALL fallback.
func (r *OverlayRoutingSQL) FindClientsOnUnhealthyExitsFnRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT * FROM find_clients_on_unhealthy_exits()`)
}

// CountClientsByProtocolRow migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// GetCrossProtocolStats (clients-by-protocol query). SQL preserved
// verbatim including the OR client_protocol IS NULL legacy match
// (pre-cross-protocol rows have NULL client_protocol; the WG branch
// counts them since WG was the original implementation).
func (r *OverlayRoutingSQL) CountClientsByProtocolRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE client_protocol = 'wireguard' OR client_protocol IS NULL) as wg_clients,
			COUNT(*) FILTER (WHERE client_protocol = 'openvpn') as ovpn_clients
		FROM peer_routing_rules
		WHERE enabled = true
	`)
}

// CountExitsByProtocolRow migrated from the exits-by-protocol query.
// SQL preserved verbatim including the two correlated subqueries that
// count overlay_providers WG peers with is_connected = true and OV
// overlay exits with is_active = true.
func (r *OverlayRoutingSQL) CountExitsByProtocolRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM wireguard_peers p
			 JOIN wireguard_interfaces i ON p.interface_id = i.id
			 WHERE i.agent_id = $1 AND i.interface_role = 'overlay_providers' AND p.is_connected = true),
			(SELECT COUNT(*) FROM openvpn_overlay_exits e
			 JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
			 WHERE pr.agent_id = $1 AND e.is_active = true)
	`, agentID)
}

// CountActiveRoutingCombinationsRow migrated from the routing-
// combinations query. SQL preserved verbatim including the 4-FILTERed
// COUNT projection (wg_to_wg, wg_to_ovpn, ovpn_to_wg, ovpn_to_ovpn).
func (r *OverlayRoutingSQL) CountActiveRoutingCombinationsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE (client_protocol = 'wireguard' OR client_protocol IS NULL) AND routing_provider_peer_id IS NOT NULL) as wg_to_wg,
			COUNT(*) FILTER (WHERE (client_protocol = 'wireguard' OR client_protocol IS NULL) AND openvpn_exit_id IS NOT NULL) as wg_to_ovpn,
			COUNT(*) FILTER (WHERE client_protocol = 'openvpn' AND routing_provider_peer_id IS NOT NULL) as ovpn_to_wg,
			COUNT(*) FILTER (WHERE client_protocol = 'openvpn' AND openvpn_exit_id IS NOT NULL) as ovpn_to_ovpn
		FROM peer_routing_rules
		WHERE enabled = true
	`)
}

// CountExitHealthCountsRow migrated from the exit-health-counts query.
// SQL preserved verbatim including the four nested subqueries that
// sum healthy + unhealthy exits across the two protocol-specific
// overlay-exit tables.
func (r *OverlayRoutingSQL) CountExitHealthCountsRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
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
	`, agentID)
}

// ---- overlay_providers_simplified_api.go (Phase 2.28) ----

// ListProviderPeersRows migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleListProviderPeers dynamic-filter builder. SQL preserved
// verbatim including the 1=1 anchor, optional AND clauses, the
// healthy_only literal, and the ORDER BY.
func (r *OverlayRoutingSQL) ListProviderPeersRows(ctx context.Context, filter ProviderPeerListFilter) (*sql.Rows, error) {
	query := `
		SELECT
			id, peer_name, public_key, endpoint, allowed_ips,
			network_namespace, provider_country_code, provider_city,
			latency_ms, health_status, last_health_check,
			is_connected, last_handshake,
			interface_name, interface_id
		FROM overlay_provider_peers
		WHERE 1=1
	`
	args := []interface{}{}
	argPos := 1
	if filter.InterfaceID != "" {
		query += " AND interface_id = $" + strconv.Itoa(argPos)
		args = append(args, filter.InterfaceID)
		argPos++
	}
	if filter.CountryCode != "" {
		// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
		query += " AND provider_country_code = $" + strconv.Itoa(argPos)
		args = append(args, filter.CountryCode)
	}
	if filter.HealthyOnly {
		query += " AND health_status = 'healthy'"
	}
	query += " ORDER BY provider_country_code, peer_name"
	return r.db.QueryContext(ctx, query, args...)
}

// GetProviderPeerByIDRow migrated from two sites in
// cmd/gateway/overlay_providers_simplified_api.go (HandleGetProviderPeer
// + HandleSelectBestProvider's detail load). SQL preserved verbatim.
func (r *OverlayRoutingSQL) GetProviderPeerByIDRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			id, peer_name, public_key, endpoint, allowed_ips,
			network_namespace, provider_country_code, provider_city,
			latency_ms, health_status, last_health_check,
			is_connected, last_handshake,
			interface_name, interface_id
		FROM overlay_provider_peers
		WHERE id = $1
	`, peerID)
}

// GetProviderPeerInterfaceID migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleActivateProviderPeer. SQL preserved verbatim.
func (r *OverlayRoutingSQL) GetProviderPeerInterfaceID(ctx context.Context, peerID int) (int, error) {
	var interfaceID int
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_id FROM overlay_provider_peers WHERE id = $1`, peerID).Scan(&interfaceID)
	return interfaceID, err
}

// SetPeerOfflineHealth migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleDeactivateProviderPeer. SQL preserved verbatim.
func (r *OverlayRoutingSQL) SetPeerOfflineHealth(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET health_status = 'offline', last_health_check = NOW() WHERE id = $1
	`, peerID)
	return err
}

// UpdateProviderPeerMetadata migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleUpdateProviderPeer. SQL preserved verbatim including the
// COALESCE(NULLIF()) partial guards and the latency CASE.
func (r *OverlayRoutingSQL) UpdateProviderPeerMetadata(ctx context.Context, countryCode, city string, latencyMs float64, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET
			provider_country_code = COALESCE(NULLIF($1, ''), provider_country_code),
			provider_city = COALESCE(NULLIF($2, ''), provider_city),
			latency_ms = CASE WHEN $3 > 0 THEN $3 ELSE latency_ms END,
			updated_at = NOW()
		WHERE id = $4
	`, countryCode, city, latencyMs, peerID)
	return err
}

// SelectBestProviderPeerRow migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleSelectBestProvider. SQL preserved verbatim.
func (r *OverlayRoutingSQL) SelectBestProviderPeerRow(ctx context.Context, providerInterfaceID int, policy, countryCode string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT get_best_provider_peer($1, $2, $3)`,
		providerInterfaceID, policy, countryCode)
}

// GetExitPeerHistoryDetailsRow migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleSetRoutingRule history-detail load. SQL preserved verbatim.
func (r *OverlayRoutingSQL) GetExitPeerHistoryDetailsRow(ctx context.Context, exitPeerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT peer_name, COALESCE(endpoint, ''), COALESCE(provider_country_code, country_code, ''), latency_ms
		FROM wireguard_peers WHERE id = $1
	`, exitPeerID)
}

// UpsertRoutingRuleByPeerRow migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleSetRoutingRule peer_id branch. SQL preserved verbatim.
func (r *OverlayRoutingSQL) UpsertRoutingRuleByPeerRow(ctx context.Context, serverInterfaceID, peerID, routingProviderPeerID int, routingPolicy string, priority int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, priority, enabled)
		VALUES ($1, $2, $3, $4, $5, true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_provider_peer_id = $3, routing_policy = $4, priority = $5, updated_at = NOW()
		RETURNING id
	`, serverInterfaceID, peerID, routingProviderPeerID, routingPolicy, priority)
}

// InsertClientAssignmentHistory migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleSetRoutingRule history insert. SQL preserved verbatim.
func (r *OverlayRoutingSQL) InsertClientAssignmentHistory(ctx context.Context, peerID int, peerName string, exitPeerID int, exitPeerName, exitEndpoint, exitCountry, routingPolicy string, latencyMs interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO overlay_endpoint_history
		(event_type, peer_id, peer_name, exit_peer_id, exit_peer_name, exit_endpoint, exit_country, routing_policy, latency_ms, trigger_reason)
		VALUES ('client_assignment', $1, $2, $3, $4, $5, $6, $7, $8, 'manual')
	`, peerID, peerName, exitPeerID, exitPeerName, exitEndpoint, exitCountry, routingPolicy, latencyMs)
	return err
}

// UpsertRoutingRuleByCountryRow migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleSetRoutingRule peer_country_code branch. SQL preserved
// verbatim.
func (r *OverlayRoutingSQL) UpsertRoutingRuleByCountryRow(ctx context.Context, serverInterfaceID int, countryCode string, routingProviderPeerID int, routingPolicy string, priority int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_country_code, routing_provider_peer_id, routing_policy, priority, enabled)
		VALUES ($1, $2, $3, $4, $5, true)
		ON CONFLICT (server_interface_id, peer_country_code) WHERE peer_country_code IS NOT NULL AND enabled = true
		DO UPDATE SET routing_provider_peer_id = $3, routing_policy = $4, priority = $5, updated_at = NOW()
		RETURNING id
	`, serverInterfaceID, countryCode, routingProviderPeerID, routingPolicy, priority)
}

// ListRoutingRulesByInterfaceRows migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleGetRoutingRules. SQL preserved verbatim including the LEFT
// JOIN to overlay_provider_peers.
func (r *OverlayRoutingSQL) ListRoutingRulesByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			prr.id, prr.server_interface_id, prr.peer_id, prr.peer_country_code,
			prr.routing_provider_peer_id, prr.routing_policy, prr.priority, prr.enabled,
			prr.created_at, prr.updated_at,
			pp.peer_name as provider_name, pp.provider_country_code as provider_country
		FROM peer_routing_rules prr
		LEFT JOIN overlay_provider_peers pp ON prr.routing_provider_peer_id = pp.id
		WHERE prr.server_interface_id = $1
		ORDER BY prr.priority
	`, interfaceID)
}

// DeleteRoutingRuleByID migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleDeleteRoutingRule. SQL preserved verbatim.
func (r *OverlayRoutingSQL) DeleteRoutingRuleByID(ctx context.Context, ruleID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM peer_routing_rules WHERE id = $1`, ruleID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// GetPeerNamespaceAndHealthRow migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleHealthCheckProviderPeer. SQL preserved verbatim.
func (r *OverlayRoutingSQL) GetPeerNamespaceAndHealthRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT network_namespace, health_status FROM wireguard_peers WHERE id = $1
	`, peerID)
}

// TouchPeerHealthCheck migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleHealthCheckProviderPeer. SQL preserved verbatim.
func (r *OverlayRoutingSQL) TouchPeerHealthCheck(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET last_health_check = NOW() WHERE id = $1
	`, peerID)
	return err
}

// ListProviderInterfacesMultiProtocolRows migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleListProviderInterfaces. SQL preserved verbatim including the
// three-way UNION ALL across WireGuard / OpenVPN / IPSec and the
// per-protocol peer / healthy-peer counts.
func (r *OverlayRoutingSQL) ListProviderInterfacesMultiProtocolRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		-- WireGuard overlay provider interfaces
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role,
			i.listen_port, i.public_key, i.address, i.dns, i.mtu, i.status,
			i.created_at, i.updated_at,
			'wireguard' as vpn_type,
			COUNT(p.id) as peer_count,
			COUNT(CASE WHEN p.health_status = 'healthy' THEN 1 END) as healthy_peers
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
		WHERE i.interface_role = 'overlay_providers'
		GROUP BY i.id

		UNION ALL

		-- OpenVPN overlay provider interfaces
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role,
			i.listen_port, '' as public_key, COALESCE(i.server_network, '') as address,
			COALESCE(array_to_string(i.push_dns, ','), '') as dns, 0 as mtu, i.status,
			i.created_at, i.updated_at,
			'openvpn' as vpn_type,
			COUNT(c.id) as peer_count,
			COUNT(CASE WHEN c.connected_since IS NOT NULL THEN 1 END) as healthy_peers
		FROM openvpn_interfaces i
		LEFT JOIN openvpn_clients c ON i.id = c.interface_id
		WHERE i.interface_role = 'overlay_providers' OR i.interface_type = 'overlay_providers'
		GROUP BY i.id

		UNION ALL

		-- IPSec overlay provider interfaces
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, COALESCE(i.interface_role, i.interface_type) as interface_role,
			i.listen_port, '' as public_key, COALESCE(i.virtual_ip_pool::text, '') as address,
			COALESCE(array_to_string(i.push_dns, ','), '') as dns, 0 as mtu, i.status,
			i.created_at, i.updated_at,
			'ipsec' as vpn_type,
			COUNT(conn.id) as peer_count,
			COUNT(CASE WHEN conn.health_status = 'healthy' THEN 1 END) as healthy_peers
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_connections conn ON i.id = conn.interface_id
		WHERE i.interface_role = 'overlay_providers' OR i.interface_type = 'overlay_providers'
		GROUP BY i.id

		ORDER BY interface_name
	`)
}

// ListOverlayProviderAgentIDsRows migrated from
// cmd/gateway/overlay_providers_simplified_api.go's
// HandleSyncOverlayStatus. SQL preserved verbatim.
func (r *OverlayRoutingSQL) ListOverlayProviderAgentIDsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT i.agent_id
		FROM wireguard_interfaces i
		WHERE i.interface_role = 'overlay_providers'
		  AND i.agent_id IS NOT NULL
		  AND i.agent_id != ''
	`)
}

// ---- overlay_exit_assignment_api.go (Phase 2.33) ----

// ListExitAssignmentsRows migrated from
// cmd/gateway/overlay_exit_assignment_api.go's HandleGetExitAssignments.
// SQL preserved verbatim including the CASE-projected enrichment,
// the id::VARCHAR(36) exit joins, and the ($N = false OR ...) optional
// filters.
func (r *OverlayRoutingSQL) ListExitAssignmentsRows(ctx context.Context, interfaceID int, interfaceVPNType string, onlyEnabled, onlyHealthy bool) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			a.id, a.interface_id, a.interface_vpn_type, a.exit_id, a.exit_vpn_type,
			a.priority, a.weight, a.enabled, a.notes, a.created_at, a.updated_at,
			CASE
				WHEN a.interface_vpn_type = 'wireguard' THEN wi.interface_name
				WHEN a.interface_vpn_type = 'openvpn' THEN oi.interface_name
				WHEN a.interface_vpn_type = 'ipsec' THEN ii.interface_name
			END AS interface_name,
			CASE
				WHEN a.interface_vpn_type = 'wireguard' THEN wi.agent_id
				WHEN a.interface_vpn_type = 'openvpn' THEN oi.agent_id
				WHEN a.interface_vpn_type = 'ipsec' THEN ii.agent_id
			END AS agent_id,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.peer_name
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
			END AS exit_name,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN UPPER(COALESCE(NULLIF(TRIM(wp.geo_country_code), ''), wp.provider_country_code, wp.country_code))
				WHEN a.exit_vpn_type = 'openvpn' THEN UPPER(COALESCE(NULLIF(TRIM(oe.geo_country_code), ''), oe.country_code))
			END AS country_code,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.endpoint
				WHEN a.exit_vpn_type = 'openvpn' THEN CONCAT(oe.server_hostname, ':', oe.port)
			END AS endpoint,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.health_status
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
			END AS health_status,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.latency_ms
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms
			END AS latency_ms
		FROM overlay_provider_interface_exits a
		LEFT JOIN wireguard_interfaces wi ON a.interface_vpn_type = 'wireguard' AND a.interface_id = wi.id
		LEFT JOIN openvpn_interfaces oi ON a.interface_vpn_type = 'openvpn' AND a.interface_id = oi.id
		LEFT JOIN ipsec_interfaces ii ON a.interface_vpn_type = 'ipsec' AND a.interface_id = ii.id
		LEFT JOIN wireguard_peers wp ON a.exit_vpn_type = 'wireguard' AND a.exit_id = wp.id::VARCHAR(36)
		LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36)
		WHERE a.interface_id = $1 AND a.interface_vpn_type = $2
		  AND ($3 = false OR a.enabled = true)
		  AND ($4 = false OR (
		      (a.exit_vpn_type = 'wireguard' AND wp.health_status = 'healthy') OR
		      (a.exit_vpn_type = 'openvpn' AND oe.health_status = 'healthy')
		  ))
		ORDER BY a.priority ASC, a.weight DESC
	`, interfaceID, interfaceVPNType, onlyEnabled, onlyHealthy)
}

// WGOverlayInterfaceExists migrated from
// cmd/gateway/overlay_exit_assignment_api.go. SQL preserved verbatim.
func (r *OverlayRoutingSQL) WGOverlayInterfaceExists(ctx context.Context, interfaceID int) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM wireguard_interfaces WHERE id = $1 AND interface_role IN ('overlay_providers', 'overlay_clients'))`,
		interfaceID).Scan(&exists)
	return exists, err
}

// OpenVPNOverlayInterfaceExists migrated from
// cmd/gateway/overlay_exit_assignment_api.go. SQL preserved verbatim.
func (r *OverlayRoutingSQL) OpenVPNOverlayInterfaceExists(ctx context.Context, interfaceID int) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM openvpn_interfaces WHERE id = $1 AND interface_role IN ('overlay_providers', 'overlay_clients'))`,
		interfaceID).Scan(&exists)
	return exists, err
}

// WGOverlayExitExists migrated from
// cmd/gateway/overlay_exit_assignment_api.go. SQL preserved verbatim
// including the id::VARCHAR(36) cast and the overlay_providers JOIN.
func (r *OverlayRoutingSQL) WGOverlayExitExists(ctx context.Context, exitID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE p.id::VARCHAR(36) = $1
			  AND i.interface_role = 'overlay_providers'
		)
	`, exitID).Scan(&exists)
	return exists, err
}

// OpenVPNOverlayExitExists migrated from
// cmd/gateway/overlay_exit_assignment_api.go. SQL preserved verbatim.
func (r *OverlayRoutingSQL) OpenVPNOverlayExitExists(ctx context.Context, exitID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM openvpn_overlay_exits WHERE id::VARCHAR(36) = $1)`,
		exitID).Scan(&exists)
	return exists, err
}

// InsertExitAssignmentRow migrated from
// cmd/gateway/overlay_exit_assignment_api.go's HandleCreateExitAssignment.
// SQL preserved verbatim.
func (r *OverlayRoutingSQL) InsertExitAssignmentRow(ctx context.Context, interfaceID int, interfaceVPNType, exitID, exitVPNType string, priority, weight int, enabled bool, notes string, createdBy interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO overlay_provider_interface_exits
		(interface_id, interface_vpn_type, exit_id, exit_vpn_type, priority, weight, enabled, notes, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`, interfaceID, interfaceVPNType, exitID, exitVPNType, priority, weight, enabled, notes, createdBy)
}

// ExitAssignmentExists migrated from
// cmd/gateway/overlay_exit_assignment_api.go. SQL preserved verbatim.
func (r *OverlayRoutingSQL) ExitAssignmentExists(ctx context.Context, id int) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM overlay_provider_interface_exits WHERE id = $1)`,
		id).Scan(&exists)
	return exists, err
}

// UpdateExitAssignment migrated from
// cmd/gateway/overlay_exit_assignment_api.go's HandleUpdateExitAssignment.
// SQL preserved verbatim including the COALESCE partial-update guards.
func (r *OverlayRoutingSQL) UpdateExitAssignment(ctx context.Context, priority, weight, enabled, notes interface{}, id int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE overlay_provider_interface_exits
		SET priority = COALESCE($1, priority),
		    weight = COALESCE($2, weight),
		    enabled = COALESCE($3, enabled),
		    notes = COALESCE($4, notes)
		WHERE id = $5
	`, priority, weight, enabled, notes, id)
	return err
}

// DeleteExitAssignment migrated from
// cmd/gateway/overlay_exit_assignment_api.go's HandleDeleteExitAssignment.
// SQL preserved verbatim.
func (r *OverlayRoutingSQL) DeleteExitAssignment(ctx context.Context, id int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM overlay_provider_interface_exits WHERE id = $1`, id)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// ListInterfacesForExitRows migrated from
// cmd/gateway/overlay_exit_assignment_api.go's HandleGetInterfacesForExit.
// SQL preserved verbatim.
func (r *OverlayRoutingSQL) ListInterfacesForExitRows(ctx context.Context, exitID, exitVPNType string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			a.id, a.interface_id, a.interface_vpn_type, a.priority, a.weight, a.enabled,
			CASE
				WHEN a.interface_vpn_type = 'wireguard' THEN wi.interface_name
				WHEN a.interface_vpn_type = 'openvpn' THEN oi.interface_name
			END AS interface_name,
			CASE
				WHEN a.interface_vpn_type = 'wireguard' THEN wi.agent_id
				WHEN a.interface_vpn_type = 'openvpn' THEN oi.agent_id
			END AS agent_id
		FROM overlay_provider_interface_exits a
		LEFT JOIN wireguard_interfaces wi ON a.interface_vpn_type = 'wireguard' AND a.interface_id = wi.id
		LEFT JOIN openvpn_interfaces oi ON a.interface_vpn_type = 'openvpn' AND a.interface_id = oi.id
		WHERE a.exit_id = $1 AND a.exit_vpn_type = $2
		ORDER BY a.interface_vpn_type, interface_name
	`, exitID, exitVPNType)
}

// ListAvailableWGExitsRows migrated from
// cmd/gateway/overlay_exit_assignment_api.go's HandleGetAvailableExits
// WireGuard branch. SQL preserved verbatim including the optional
// agent_id filter.
func (r *OverlayRoutingSQL) ListAvailableWGExitsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	query := `
		SELECT p.id::VARCHAR(36), p.peer_name,
		       COALESCE(p.provider_country_code, p.country_code) AS country_code,
		       p.provider_city AS city, p.endpoint,
		       p.health_status, p.latency_ms::INTEGER, p.interface_id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_role = 'overlay_providers'
	`
	var args []interface{}
	if agentID != "" {
		query += " AND i.agent_id = $1"
		args = append(args, agentID)
	}
	query += " ORDER BY p.peer_name"
	return r.db.QueryContext(ctx, query, args...)
}

// ListAvailableOpenVPNExitsRows migrated from
// cmd/gateway/overlay_exit_assignment_api.go's HandleGetAvailableExits
// OpenVPN branch. SQL preserved verbatim including the conditional
// JOIN to openvpn_overlay_providers when agent_id is set.
func (r *OverlayRoutingSQL) ListAvailableOpenVPNExitsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	query := `
		SELECT e.id::VARCHAR(36), e.exit_name, e.country_code, e.city,
		       CONCAT(e.server_hostname, ':', e.port) AS endpoint,
		       e.health_status, e.latency_ms, e.interface_id
		FROM openvpn_overlay_exits e
	`
	var args []interface{}
	if agentID != "" {
		query += " JOIN openvpn_overlay_providers p ON e.provider_id = p.id WHERE p.agent_id = $1"
		args = append(args, agentID)
	}
	query += " ORDER BY e.exit_name"
	return r.db.QueryContext(ctx, query, args...)
}

// GetProviderOverlayInterfaceIDRow -- AddOpenVPNExit provider->interface
// resolution. SQL preserved verbatim.
func (r *OverlayRoutingSQL) GetProviderOverlayInterfaceIDRow(ctx context.Context, providerID interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT oi.id FROM openvpn_interfaces oi
		JOIN openvpn_overlay_providers p ON p.agent_id = oi.agent_id
		WHERE p.id = $1 AND oi.interface_role = 'overlay_providers'
		LIMIT 1
	`, providerID)
}

// DeleteOpenVPNExitInterfaceAssignments -- exit-delete / rename cleanup. SQL
// preserved verbatim.
func (r *OverlayRoutingSQL) DeleteOpenVPNExitInterfaceAssignments(ctx context.Context, exitID string) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM overlay_provider_interface_exits
		WHERE exit_id = $1 AND exit_vpn_type = 'openvpn'
	`, exitID)
	return err
}

// ClearPeerRoutingRulesForOpenVPNExit -- exit-delete routing-rule cleanup. SQL
// preserved verbatim.
func (r *OverlayRoutingSQL) ClearPeerRoutingRulesForOpenVPNExit(ctx context.Context, exitID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET openvpn_exit_id = NULL, exit_protocol = NULL, updated_at = NOW()
		WHERE openvpn_exit_id = $1
	`, exitID)
	return err
}

// TouchOpenVPNExitInterfaceAssignments -- rename interface-exit timestamp bump.
// SQL preserved verbatim.
func (r *OverlayRoutingSQL) TouchOpenVPNExitInterfaceAssignments(ctx context.Context, exitID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE overlay_provider_interface_exits
		SET updated_at = NOW()
		WHERE exit_id = $1 AND exit_vpn_type = 'openvpn'
	`, exitID)
	return err
}

// GetOpenVPNInterfaceNameByNameRow -- exit-rename name-collision probe. SQL
// preserved verbatim.
func (r *OverlayRoutingSQL) GetOpenVPNInterfaceNameByNameRow(ctx context.Context, name string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT interface_name FROM openvpn_interfaces WHERE interface_name = $1 LIMIT 1",
		name)
}
