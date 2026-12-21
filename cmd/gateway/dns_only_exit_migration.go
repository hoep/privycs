package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureDNSOnlyExitSchema adds the dns_only column to wireguard_peers and openvpn_overlay_exits.
//
// It drops and recreates unified_provider_exits on EVERY gateway start, so the
// view definition here is authoritative and must carry every column the
// migrations add (geo_country_code: migration 20261218200000). A column only
// added by a migration is gone after the next restart (v0.9.6.13: the exit
// list returned 500 after the restart).
// dns_only exits are excluded from standard overlay routing (geo, latency, round-robin, failover)
// and may only be used for DNS routing policies.
func ensureDNSOnlyExitSchema(db *sql.DB) {
	migrations := []struct {
		name string
		sql  string
	}{
		{
			name: "add dns_only to wireguard_peers",
			sql:  `ALTER TABLE wireguard_peers ADD COLUMN IF NOT EXISTS dns_only BOOLEAN DEFAULT false`,
		},
		{
			name: "add dns_only to openvpn_overlay_exits",
			sql:  `ALTER TABLE openvpn_overlay_exits ADD COLUMN IF NOT EXISTS dns_only BOOLEAN DEFAULT false`,
		},
		{
			name: "drop old unified_provider_exits view",
			sql:  `DROP VIEW IF EXISTS unified_provider_exits`,
		},
		{
			name: "recreate unified_provider_exits view with dns_only",
			sql: `CREATE OR REPLACE VIEW unified_provider_exits AS
-- WireGuard exits (peers on overlay_providers interfaces)
SELECT
    'wireguard'::VARCHAR(20) AS exit_vpn_type,
    p.id::VARCHAR(36) AS exit_id,
    p.peer_name AS exit_name,
    COALESCE(p.provider_country_code, p.country_code) AS country_code,
    p.provider_city AS city,
    p.endpoint AS endpoint,
    p.health_status,
    p.latency_ms::INTEGER AS latency_ms,
    p.interface_id AS direct_interface_id,
    'wireguard'::VARCHAR(20) AS direct_interface_type,
    wi.interface_name AS direct_interface_name,
    wi.agent_id AS direct_agent_id,
    p.network_namespace,
    COALESCE(p.dns_only, false) AS dns_only,
    p.created_at,
    p.updated_at,
    NULLIF(TRIM(p.geo_country_code), '') AS geo_country_code
FROM wireguard_peers p
JOIN wireguard_interfaces wi ON p.interface_id = wi.id
WHERE wi.interface_role = 'overlay_providers'

UNION ALL

-- OpenVPN exits (with fallback through provider for interface resolution)
SELECT
    'openvpn'::VARCHAR(20) AS exit_vpn_type,
    oe.id::VARCHAR(36) AS exit_id,
    oe.exit_name,
    oe.country_code,
    oe.city,
    CONCAT(oe.server_hostname, ':', oe.port) AS endpoint,
    oe.health_status,
    oe.latency_ms::INTEGER AS latency_ms,
    COALESCE(oe.interface_id, oi_fallback.id) AS direct_interface_id,
    'openvpn'::VARCHAR(20) AS direct_interface_type,
    COALESCE(oi.interface_name, oi_fallback.interface_name) AS direct_interface_name,
    COALESCE(oi.agent_id, oi_fallback.agent_id) AS direct_agent_id,
    oe.network_namespace,
    COALESCE(oe.dns_only, false) AS dns_only,
    oe.created_at,
    oe.updated_at,
    NULLIF(TRIM(oe.geo_country_code), '') AS geo_country_code
FROM openvpn_overlay_exits oe
LEFT JOIN openvpn_interfaces oi ON oe.interface_id = oi.id
LEFT JOIN openvpn_overlay_providers op ON oe.provider_id = op.id
LEFT JOIN openvpn_interfaces oi_fallback ON op.agent_id = oi_fallback.agent_id AND oi_fallback.interface_role = 'overlay_providers'
    AND oe.interface_id IS NULL

UNION ALL

-- IPSec exits (with fallback through provider for interface resolution)
SELECT
    'ipsec'::VARCHAR(20) AS exit_vpn_type,
    ie.id::VARCHAR(36) AS exit_id,
    ie.exit_name,
    ie.country_code,
    ie.city,
    CONCAT(ie.server_hostname, ':', ie.server_port) AS endpoint,
    ie.health_status,
    ie.latency_ms::INTEGER AS latency_ms,
    COALESCE(ie.interface_id, ii_fallback.id) AS direct_interface_id,
    'ipsec'::VARCHAR(20) AS direct_interface_type,
    COALESCE(ii.interface_name, ii_fallback.interface_name) AS direct_interface_name,
    COALESCE(ii.agent_id, ii_fallback.agent_id) AS direct_agent_id,
    ie.network_namespace,
    false AS dns_only,
    ie.created_at,
    ie.updated_at,
    NULLIF(TRIM(ie.geo_country_code), '') AS geo_country_code
FROM ipsec_overlay_exits ie
LEFT JOIN ipsec_interfaces ii ON ie.interface_id = ii.id
LEFT JOIN ipsec_overlay_providers ip ON ie.provider_id = ip.id
LEFT JOIN ipsec_interfaces ii_fallback ON ip.agent_id = ii_fallback.agent_id AND ii_fallback.interface_role = 'overlay_providers'`,
		},
	}

	for _, m := range migrations {
		if _, err := db.ExecContext(context.Background(), m.sql); err != nil {
			logger.Info("[dns_only_exit_migration] WARNING: %s failed: %v", m.name, err)
		}
	}

	logger.Info("[dns_only_exit_migration] DNS-only exit schema migration completed")
}
