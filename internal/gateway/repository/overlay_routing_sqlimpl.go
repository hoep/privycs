package repository

import (
	"context"
	"database/sql"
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
		JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		WHERE i.id = $1
		  AND r.region_code = $2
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
				WHEN a.exit_vpn_type = 'wireguard' THEN COALESCE(wp.provider_country_code, wp.country_code)
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.country_code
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
