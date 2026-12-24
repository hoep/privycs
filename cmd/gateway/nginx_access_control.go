package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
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
// If no access control rules exist for a service's network, nobody gets to the
// service, unless it is marked as open without rules.

// ServiceAccessIPs holds the resolved allow/deny IPs for a single service.
type ServiceAccessIPs struct {
	ServiceID  int
	NetworkID  string
	AllowedIPs []string // VPN IPs of users with ALLOW access
	HasRules   bool     // true if any ACM rules exist for this network
	Open       bool     // no rules, and the service is open without them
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
	err := repository.NewNginxAccessControlSQL(db).CountACMRulesForNetworkRow(ctx, networkID).Scan(&ruleCount)
	if err != nil {
		return nil, fmt.Errorf("failed to check ACM rules for network %s: %w", networkID, err)
	}

	if ruleCount == 0 {
		// The service decides whether that means open or closed
		result.HasRules = false
		return result, nil
	}
	result.HasRules = true

	// Step 2: Find all users with ALLOW access to this network
	// This query resolves: direct user grants, group grants, unified matrix grants,
	// network group grants, and applies_to_all_users grants.
	rows, err := repository.NewNginxAccessControlSQL(db).ResolveServiceAccessIPsRows(ctx, networkID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve VPN IPs for network %s: %w", networkID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			return nil, fmt.Errorf("failed to read a VPN IP for network %s: %w", networkID, err)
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
// Returns an empty string for a service that is open to everyone.
func GenerateNginxAccessBlock(access *ServiceAccessIPs) string {
	if access != nil && access.Open {
		return ""
	}

	var lines []string
	lines = append(lines, "    # Access Control: enforced from Access Control Matrix")

	// Always allow localhost (gateway itself)
	lines = append(lines, "    allow 127.0.0.1;")
	lines = append(lines, "    allow ::1;")

	if access == nil {
		access = &ServiceAccessIPs{}
	}
	switch {
	case !access.HasRules:
		lines = append(lines, "    # This network has no access rule")
	case len(access.AllowedIPs) == 0:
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
	rows, err := repository.NewNginxAccessControlSQL(db).ListActiveServicesWithDNSRows(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get services for access resolution: %w", err)
	}
	defer rows.Close()

	type svcNet struct {
		id        int
		networkID string
		open      bool // without rules
	}
	var services []svcNet

	for rows.Next() {
		var s svcNet
		if err := rows.Scan(&s.id, &s.networkID, &s.open); err != nil {
			return nil, fmt.Errorf("failed to read a service for access resolution: %w", err)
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
				// Without its rules the service would be open to everybody.
				return nil, fmt.Errorf("service %d: %w", svc.id, err)
			}
			networkCache[svc.networkID] = access
		}

		// Clone for this service
		svcAccess := &ServiceAccessIPs{
			ServiceID:  svc.id,
			NetworkID:  access.NetworkID,
			AllowedIPs: access.AllowedIPs,
			HasRules:   access.HasRules,
			Open:       svc.open && !access.HasRules,
		}
		result[svc.id] = svcAccess
	}

	return result, nil
}
