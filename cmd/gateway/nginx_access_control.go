package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// NGINX ACCESS CONTROL - IP-Based Service Access Enforcement
// ============================================================================
//
// Resolves which VPN client IPs are allowed to access each internal service
// based on the Access Control Matrix. Generates NGINX allow/deny directives
// that are injected into per-service server blocks.
//
// Resolution chain:
//   Service -> network_id -> Access Control Matrix -> permitted users -> VPN IPs
//
// VPN IP sources (all protocols):
//   - WireGuard:  wireguard_peers.allowed_ips (/32 IPv4, /128 IPv6 only)
//   - IPSec:      ipsec_connections.virtual_ip + virtual_ip_ipv6
//   - OpenVPN:    openvpn_clients.assigned_ip + assigned_ipv6 (non-revoked only)
//   - Unified:    vpn_peers.vpn_ip (fallback for any protocol)
//
// If no access control rules exist for a service's network, the service is
// left open (no allow/deny block) to avoid accidentally locking out services
// that haven't been configured in the matrix yet.

// ServiceAccessIPs holds the resolved allow/deny IPs for a single service.
type ServiceAccessIPs struct {
	ServiceID  int
	NetworkID  string
	AllowedIPs []string // VPN IPs of users with ALLOW access
	HasRules   bool     // true if any ACM rules exist for this network
}

// ResolveServiceAccessIPs resolves all VPN client IPs that should be allowed
// to access a given service, based on the service's network_id and the
// Access Control Matrix.
func ResolveServiceAccessIPs(ctx context.Context, db *sql.DB, networkID string) (*ServiceAccessIPs, error) {
	result := &ServiceAccessIPs{
		NetworkID: networkID,
	}

	// Step 1: Check if any ACM rules exist for this network (directly or via network groups)
	var ruleCount int
	err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM (
			SELECT 1 FROM access_control_matrix
			WHERE network_id = $1 AND is_active = true
			UNION ALL
			SELECT 1 FROM access_control_matrix acm
			INNER JOIN network_group_members ngm ON ngm.network_group_id = acm.network_group_id
			WHERE ngm.network_id = $1 AND acm.is_active = true
		) rules
	`, networkID).Scan(&ruleCount)
	if err != nil {
		return nil, fmt.Errorf("failed to check ACM rules for network %s: %w", networkID, err)
	}

	if ruleCount == 0 {
		// No rules configured for this network - leave service open
		result.HasRules = false
		return result, nil
	}
	result.HasRules = true

	// Step 2: Find all users with ALLOW access to this network
	// This query resolves: direct user grants, group grants, unified matrix grants,
	// network group grants, and applies_to_all_users grants.
	query := `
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
			INNER JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id AND ugm.is_active = true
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
			INNER JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id AND ugm.is_active = true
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
			LEFT JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id AND ugm.is_active = true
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
	`

	rows, err := db.QueryContext(ctx, query, networkID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve VPN IPs for network %s: %w", networkID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			continue
		}
		ip = strings.TrimSpace(ip)
		if ip != "" {
			result.AllowedIPs = append(result.AllowedIPs, ip)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating VPN IPs for network %s: %w", networkID, err)
	}

	return result, nil
}

// GenerateNginxAccessBlock generates NGINX allow/deny directives for a service.
// Returns empty string if no ACM rules exist (service stays open).
func GenerateNginxAccessBlock(access *ServiceAccessIPs) string {
	if access == nil || !access.HasRules {
		return ""
	}

	var lines []string
	lines = append(lines, "    # Access Control: enforced from Access Control Matrix")

	// Always allow localhost (gateway itself)
	lines = append(lines, "    allow 127.0.0.1;")
	lines = append(lines, "    allow ::1;")

	if len(access.AllowedIPs) == 0 {
		lines = append(lines, "    # No users have VPN IPs assigned for this network")
	}

	for _, ip := range access.AllowedIPs {
		lines = append(lines, fmt.Sprintf("    allow %s;", ip))
	}

	lines = append(lines, "    deny all;")

	return strings.Join(lines, "\n")
}

// ResolveAllServiceAccessIPs resolves access IPs for all active services with DNS names.
// Returns a map of service ID -> ServiceAccessIPs.
func ResolveAllServiceAccessIPs(ctx context.Context, db *sql.DB) (map[int]*ServiceAccessIPs, error) {
	// Get all active services with their network_id
	rows, err := db.QueryContext(ctx, `
		SELECT id, network_id::text
		FROM services
		WHERE is_active = true AND dns_name IS NOT NULL AND dns_name != ''
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get services for access resolution: %w", err)
	}
	defer rows.Close()

	type svcNet struct {
		id        int
		networkID string
	}
	var services []svcNet

	for rows.Next() {
		var s svcNet
		if err := rows.Scan(&s.id, &s.networkID); err != nil {
			continue
		}
		services = append(services, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Resolve access for each unique network (services on the same network share the result)
	networkCache := make(map[string]*ServiceAccessIPs)
	result := make(map[int]*ServiceAccessIPs)

	for _, svc := range services {
		access, cached := networkCache[svc.networkID]
		if !cached {
			var err error
			access, err = ResolveServiceAccessIPs(ctx, db, svc.networkID)
			if err != nil {
				logger.Error("NGINX ACL: failed to resolve access for service %d (network %s): %v",
					svc.id, svc.networkID, err)
				continue
			}
			networkCache[svc.networkID] = access
		}

		// Clone for this service
		svcAccess := &ServiceAccessIPs{
			ServiceID:  svc.id,
			NetworkID:  access.NetworkID,
			AllowedIPs: access.AllowedIPs,
			HasRules:   access.HasRules,
		}
		result[svc.id] = svcAccess
	}

	return result, nil
}
