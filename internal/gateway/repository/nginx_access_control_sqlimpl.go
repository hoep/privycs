package repository

import (
	"context"
	"database/sql"
)

// NginxAccessControlSQL is the production *sql.DB-backed
// NginxAccessControlRepository.
type NginxAccessControlSQL struct {
	db *sql.DB
}

// NewNginxAccessControlSQL returns an NginxAccessControlSQL bound to the given
// *sql.DB.
func NewNginxAccessControlSQL(db *sql.DB) *NginxAccessControlSQL {
	return &NginxAccessControlSQL{db: db}
}

// CountACMRulesForNetworkRow -- ResolveServiceAccessIPs step 1. SQL preserved
// verbatim.
func (r *NginxAccessControlSQL) CountACMRulesForNetworkRow(ctx context.Context, networkID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM (
			SELECT 1 FROM access_control_matrix
			WHERE network_id = $1 AND is_active = true
			UNION ALL
			SELECT 1 FROM access_control_matrix acm
			INNER JOIN network_group_members ngm ON ngm.network_group_id = acm.network_group_id
			WHERE ngm.network_id = $1 AND acm.is_active = true
		) rules
	`, networkID)
}

// ResolveServiceAccessIPsRows -- ResolveServiceAccessIPs step 2 (the full ACM
// allow/deny + multi-protocol VPN-IP resolution CTE). SQL preserved verbatim.
func (r *NginxAccessControlSQL) ResolveServiceAccessIPsRows(ctx context.Context, networkID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH permitted_users AS (
			-- Direct user grants to this network
			SELECT DISTINCT acm.user_id
			FROM access_control_matrix acm
			WHERE acm.network_id = $1
			  AND acm.is_active = true
			  AND acm.access_type != 'deny'
			  AND acm.user_id IS NOT NULL
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)

			UNION

			-- User group grants to this network (expand group -> members)
			SELECT DISTINCT ugm.user_id
			FROM access_control_matrix acm
			INNER JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id AND ugm.is_active = true AND ugm.user_group_id IN (SELECT id FROM user_groups WHERE is_active)
			WHERE acm.network_id = $1
			  AND acm.is_active = true
			  AND acm.access_type != 'deny'
			  AND acm.user_group_id IS NOT NULL
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)

			UNION

			-- Network group grants (network is member of a group that has ACM rules)
			SELECT DISTINCT acm.user_id
			FROM access_control_matrix acm
			INNER JOIN network_group_members ngm ON ngm.network_group_id = acm.network_group_id
			WHERE ngm.network_id = $1
			  AND acm.is_active = true
			  AND acm.access_type != 'deny'
			  AND acm.user_id IS NOT NULL
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)

			UNION

			-- Network group + user group grants (expand both)
			SELECT DISTINCT ugm.user_id
			FROM access_control_matrix acm
			INNER JOIN network_group_members ngm ON ngm.network_group_id = acm.network_group_id
			INNER JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id AND ugm.is_active = true AND ugm.user_group_id IN (SELECT id FROM user_groups WHERE is_active)
			WHERE ngm.network_id = $1
			  AND acm.is_active = true
			  AND acm.access_type != 'deny'
			  AND acm.user_group_id IS NOT NULL
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)

			UNION

			-- applies_to_all_users grants for this network (all active users)
			SELECT DISTINCT u.id AS user_id
			FROM users u
			INNER JOIN access_control_matrix acm ON acm.applies_to_all_users = true
			WHERE (acm.network_id = $1 OR acm.network_group_id IN (
				SELECT network_group_id FROM network_group_members WHERE network_id = $1
			))
			  AND acm.is_active = true
			  AND acm.access_type != 'deny'
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)
			  AND u.is_active = true
		),
		denied_users AS (
			-- Users explicitly denied (DENY beats ALLOW)
			SELECT DISTINCT COALESCE(acm.user_id, ugm.user_id) AS user_id
			FROM access_control_matrix acm
			LEFT JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id AND ugm.is_active = true AND ugm.user_group_id IN (SELECT id FROM user_groups WHERE is_active)
			WHERE (acm.network_id = $1 OR acm.network_group_id IN (
				SELECT network_group_id FROM network_group_members WHERE network_id = $1
			))
			  AND acm.is_active = true
			  AND acm.access_type = 'deny'
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)
		),
		effective_users AS (
			SELECT user_id FROM permitted_users
			WHERE user_id NOT IN (SELECT user_id FROM denied_users WHERE user_id IS NOT NULL)
		)
		-- Collect all VPN IPs for these users across all protocols
		-- Extracts both IPv4 and IPv6 addresses from all VPN peer sources
		SELECT DISTINCT ip FROM (
			-- WireGuard peers: extract host IPs from allowed_ips (comma-separated CIDRs)
			-- allowed_ips is the canonical source, e.g. "10.100.113.4/32,fd43:43:45::4/128"
			-- Only /32 (IPv4) and /128 (IPv6) are actual client VPN addresses;
			-- broader subnets like /24 are site-to-site router networks, not client IPs
			SELECT DISTINCT split_part(trim(addr), '/', 1) AS ip
			FROM wireguard_peers wp,
			     unnest(string_to_array(wp.allowed_ips, ',')) AS addr
			WHERE wp.user_id IN (SELECT user_id FROM effective_users)
			  AND wp.allowed_ips IS NOT NULL AND wp.allowed_ips != ''
			  AND (trim(addr) LIKE '%/32' OR trim(addr) LIKE '%/128')

			UNION

			-- IPSec connections (IPv4)
			SELECT DISTINCT ic.virtual_ip AS ip
			FROM ipsec_connections ic
			WHERE ic.user_id IN (SELECT user_id FROM effective_users)
			  AND ic.virtual_ip IS NOT NULL AND ic.virtual_ip != ''

			UNION

			-- IPSec connections (IPv6)
			SELECT DISTINCT ic.virtual_ip_ipv6 AS ip
			FROM ipsec_connections ic
			WHERE ic.user_id IN (SELECT user_id FROM effective_users)
			  AND ic.virtual_ip_ipv6 IS NOT NULL AND ic.virtual_ip_ipv6 != ''

			UNION

			-- OpenVPN clients (IPv4)
			SELECT DISTINCT host(oc.assigned_ip) AS ip
			FROM openvpn_clients oc
			WHERE oc.user_id::text IN (SELECT user_id::text FROM effective_users)
			  AND oc.assigned_ip IS NOT NULL
			  AND oc.certificate_revoked = false

			UNION

			-- OpenVPN clients (IPv6)
			SELECT DISTINCT host(oc.assigned_ipv6) AS ip
			FROM openvpn_clients oc
			WHERE oc.user_id::text IN (SELECT user_id::text FROM effective_users)
			  AND oc.assigned_ipv6 IS NOT NULL
			  AND oc.certificate_revoked = false

			UNION

			-- VPN peers (OpenVPN + WireGuard unified table)
			SELECT DISTINCT host(vp.vpn_ip) AS ip
			FROM vpn_peers vp
			WHERE vp.user_id IN (SELECT user_id FROM effective_users)
			  AND vp.vpn_ip IS NOT NULL
		) all_ips
		WHERE ip IS NOT NULL AND ip != ''
		ORDER BY ip
	`, networkID)
}

// ListActiveServicesWithDNSRows -- ResolveAllServiceAccessIPs driver. SQL
// preserved verbatim.
func (r *NginxAccessControlSQL) ListActiveServicesWithDNSRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, network_id::text, open_without_rules
		FROM services
		WHERE is_active = true AND dns_name IS NOT NULL AND dns_name != ''
	`)
}
