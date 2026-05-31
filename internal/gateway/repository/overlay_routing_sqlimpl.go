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
