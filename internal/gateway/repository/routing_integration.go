package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
)

// ============================================================================
// ROUTING INTEGRATION REPOSITORY
// ============================================================================
// Repository implementation for RoutingIntegrationManager
// Implements usecases.RoutingRepository interface

// RoutingIntegrationRepository implements routing data access for integration manager
type RoutingIntegrationRepository struct {
	db *sql.DB
}

// NewRoutingIntegrationRepository creates a new routing integration repository
func NewRoutingIntegrationRepository(db *sql.DB) *RoutingIntegrationRepository {
	return &RoutingIntegrationRepository{db: db}
}

// GetActiveRouteAssignmentsForAgent retrieves all active route assignments for an agent
// This includes both direct agent assignments and agent group assignments
func (r *RoutingIntegrationRepository) GetActiveRouteAssignmentsForAgent(ctx context.Context, agentID string) ([]usecases.RouteAssignment, error) {
	query := `
		SELECT
			ra.id,
			ra.route_template_id,
			ra.target_type,
			COALESCE(ra.agent_id, '') as agent_id,
			-- agent_group_id is UUID, and COALESCE(uuid, '') coerces '' to uuid at parse
			-- time: ERROR: invalid input syntax for type uuid: "". Same class as the
			-- inet/cidr casts below -- cast to text FIRST, then default. The scan target
			-- (usecases.RouteAssignment.AgentGroupID) is a string, so text is what it wants.
			COALESCE(ra.agent_group_id::text, '') as agent_group_id,
			ra.enabled,
			-- override_gateway is INET: COALESCE(inet, '') makes Postgres coerce the
			-- empty string to inet during parse analysis and the statement fails with
			-- ERROR: invalid input syntax for type inet: "" on EVERY call, before a
			-- single row is read. Cast to text FIRST, then default.
			COALESCE(ra.override_gateway::text, '') as override_gateway,
			COALESCE(ra.override_interface, '') as override_interface
		FROM route_assignments ra
		WHERE ra.enabled = true
		  AND (
		      (ra.target_type = 'agent' AND ra.agent_id = $1)
		      OR
		      (ra.target_type = 'agent_group' AND ra.agent_group_id IN (
		          SELECT agent_group_id
		          FROM agent_group_members
		          WHERE agent_id = $1
		      ))
		  )
		ORDER BY ra.created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var assignments []usecases.RouteAssignment
	for rows.Next() {
		var a usecases.RouteAssignment
		err := rows.Scan(
			&a.ID,
			&a.RouteTemplateID,
			&a.TargetType,
			&a.AgentID,
			&a.AgentGroupID,
			&a.Enabled,
			&a.OverrideGateway,
			&a.OverrideInterface,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}
		assignments = append(assignments, a)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// GetRouteTemplateByID retrieves a route template by ID
func (r *RoutingIntegrationRepository) GetRouteTemplateByID(ctx context.Context, templateID string) (*usecases.RouteTemplate, error) {
	query := `
		SELECT
			id,
			template_name,
			COALESCE(destination_network_id::text, '') as destination_network_id,
			-- destination_cidr is CIDR and gateway is INET. COALESCE(cidr/inet, '')
			-- coerces the empty string to that type at parse time and raises
			-- ERROR: invalid input syntax for type cidr/inet: "" on EVERY call.
			-- Cast to text FIRST, then default.
			COALESCE(destination_cidr::text, '') as destination_cidr,
			COALESCE(gateway::text, '') as gateway,
			COALESCE(interface_name, '') as interface_name,
			metric
		FROM route_templates
		WHERE id = $1
	`

	var t usecases.RouteTemplate
	err := r.db.QueryRowContext(ctx, query, templateID).Scan(
		&t.ID,
		&t.TemplateName,
		&t.DestinationNetworkID,
		&t.DestinationCIDR,
		&t.Gateway,
		&t.InterfaceName,
		&t.Metric,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("route template %s not found", templateID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query route template: %w", err)
	}

	return &t, nil
}

// GetNetworkByCIDR retrieves a network by its ID (note: parameter name is misleading, it's actually ID)
// This method signature comes from the interface - the parameter should be networkID not cidr
func (r *RoutingIntegrationRepository) GetNetworkByCIDR(ctx context.Context, networkID string) (*usecases.Network, error) {
	query := `
		SELECT
			id,
			network_name,
			network_cidr
		FROM networks
		WHERE id = $1 AND is_active = true
	`

	var n usecases.Network
	err := r.db.QueryRowContext(ctx, query, networkID).Scan(
		&n.ID,
		&n.NetworkName,
		&n.NetworkCIDR,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("network %s not found", networkID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query network: %w", err)
	}

	return &n, nil
}

// GetInterfaceByNameAndAgent retrieves a WireGuard interface by name and agent ID
func (r *RoutingIntegrationRepository) GetInterfaceByNameAndAgent(ctx context.Context, name, agentID string) (*usecases.WireGuardInterface, error) {
	// wireguard_interfaces has no is_active column -- liveness is modelled by
	// the status varchar ('active' / 'degraded'). The is_active predicate made
	// this lookup fail with ERROR: column "is_active" does not exist on EVERY
	// call, so the route-assignment -> AllowedIPs sync never resolved an
	// interface.
	query := `
		SELECT
			id,
			interface_name,
			agent_id,
			COALESCE(interface_type, 'server') as interface_type
		FROM wireguard_interfaces
		WHERE interface_name = $1
		  AND agent_id = $2
		  AND status = 'active'
	`

	var iface usecases.WireGuardInterface
	err := r.db.QueryRowContext(ctx, query, name, agentID).Scan(
		&iface.ID,
		&iface.Name,
		&iface.AgentID,
		&iface.InterfaceType,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("interface %s not found on agent %s", name, agentID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query interface: %w", err)
	}

	return &iface, nil
}

// GetPeersForInterface retrieves all peers for a WireGuard interface
func (r *RoutingIntegrationRepository) GetPeersForInterface(ctx context.Context, interfaceID string) ([]usecases.WireGuardPeer, error) {
	// wireguard_peers has neither vpn_ipv4 nor vpn_ipv6 -- the peer's VPN
	// address lives in wg_interface_ip (text, e.g. "10.100.113.6/32"). The two
	// invented columns made this SELECT fail with ERROR: column "vpn_ipv4" does
	// not exist on every call. allowed_ips is a comma-separated TEXT column
	// (see interfaces_peers_api.go, which writes strings.Join(ips, ",")), NOT a
	// PostgreSQL array -- so it is scanned as text and split here.
	query := `
		SELECT
			id,
			interface_id,
			public_key,
			COALESCE(endpoint, '') as endpoint,
			COALESCE(allowed_ips, '') as allowed_ips,
			COALESCE(wg_interface_ip, '') as wg_interface_ip
		FROM wireguard_peers
		WHERE interface_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to query peers: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var peers []usecases.WireGuardPeer
	for rows.Next() {
		var p usecases.WireGuardPeer
		var allowedIPsCSV string
		var wgInterfaceIP string

		err := rows.Scan(
			&p.ID,
			&p.InterfaceID,
			&p.PublicKey,
			&p.Endpoint,
			&allowedIPsCSV,
			&wgInterfaceIP,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan peer: %w", err)
		}

		p.AllowedIPs = splitAllowedIPs(allowedIPsCSV)

		// FindPeerForRoute matches peer.VPNIPv4 / VPNIPv6 against a bare gateway
		// IP, so the prefix length has to come off. wg_interface_ip carries the
		// peer's own tunnel address; peers that have none (site-to-site peers
		// whose only addresses are routed networks) fall back to the /32 + /128
		// host entries in allowed_ips.
		p.VPNIPv4, p.VPNIPv6 = vpnIPFromInterfaceIP(wgInterfaceIP)
		if p.VPNIPv4 == "" || p.VPNIPv6 == "" {
			ipv4, ipv6 := extractVPNIPFromAllowedIPs(p.AllowedIPs)
			if p.VPNIPv4 == "" {
				p.VPNIPv4 = ipv4
			}
			if p.VPNIPv6 == "" {
				p.VPNIPv6 = ipv6
			}
		}

		peers = append(peers, p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating peers: %w", err)
	}

	return peers, nil
}

// UpdatePeerAllowedIPs updates the AllowedIPs for a peer
func (r *RoutingIntegrationRepository) UpdatePeerAllowedIPs(ctx context.Context, peerID string, allowedIPs []string) error {
	query := `
		UPDATE wireguard_peers
		SET allowed_ips = $1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	// allowed_ips is a comma-separated TEXT column, not a PostgreSQL array.
	// Binding a pq.StringArray here wrote the literal "{10.0.0.2/32,...}" into
	// it, which the .conf generators (strings.Split on ",") would emit verbatim
	// into AllowedIPs. Join the same way interfaces_peers_api.go does.
	result, err := r.db.ExecContext(ctx, query, strings.Join(allowedIPs, ","), peerID)
	if err != nil {
		return fmt.Errorf("failed to update peer AllowedIPs: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("peer %s not found", peerID)
	}

	return nil
}

// MarkInterfaceForConfigUpdate marks an interface as needing config regeneration
// by bumping its updated_at timestamp, which is what the agent config-sync
// keys off.
//
// The original statement set needs_config_update = true. No such column exists
// on wireguard_interfaces and none was ever in the baseline schema, so the
// UPDATE failed with ERROR: column "needs_config_update" of relation
// "wireguard_interfaces" does not exist on every call. Introducing a dedicated
// dirty-flag column is a migration and therefore an owner decision; touching
// updated_at delivers the stated intent ("mark the interface so the next sync
// picks it up") against the schema that exists today.
func (r *RoutingIntegrationRepository) MarkInterfaceForConfigUpdate(ctx context.Context, interfaceID string) error {
	query := `
		UPDATE wireguard_interfaces
		SET updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to mark interface for config update: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("interface %s not found", interfaceID)
	}

	return nil
}

// splitAllowedIPs splits the comma-separated allowed_ips TEXT column into the
// individual CIDRs, trimming the spaces the .conf writers insert after commas.
func splitAllowedIPs(csv string) []string {
	var out []string
	for _, part := range strings.Split(csv, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// vpnIPFromInterfaceIP extracts the peer's own tunnel addresses from
// wireguard_peers.wg_interface_ip, strips the prefix lengths and returns them in
// the IPv4 and IPv6 slots according to address family.
//
// wg_interface_ip is a comma-separated LIST, not a single address: a dual-stack
// peer stores "10.71.135.7/32,fc00:bbbb:bbbb:bb01::8:8706/128". On the live
// schema 261 of the 384 peers that have a wg_interface_ip carry both families
// and 257 of those carry an IPv6. Splitting on the first "/" only -- as this
// helper originally did -- returned the IPv4 and dropped the IPv6 on the floor,
// so VPNIPv6 was empty for every dual-stack peer, FindPeerForRoute
// (routing_integration_manager.go:320, "peer.VPNIPv4 == gateway ||
// peer.VPNIPv6 == gateway") could never match a peer against an IPv6 gateway,
// and every IPv6 route assignment silently failed to sync.
//
// The first address of each family wins; a single-address value behaves exactly
// as before.
func vpnIPFromInterfaceIP(wgInterfaceIP string) (ipv4 string, ipv6 string) {
	for _, part := range strings.Split(wgInterfaceIP, ",") {
		addr := strings.TrimSpace(part)
		if addr == "" {
			continue
		}
		if idx := strings.Index(addr, "/"); idx >= 0 {
			addr = addr[:idx]
		}
		if strings.Contains(addr, ":") {
			if ipv6 == "" {
				ipv6 = addr
			}
			continue
		}
		if ipv4 == "" {
			ipv4 = addr
		}
	}
	return ipv4, ipv6
}

// Helper function to extract VPN IP from peer's AllowedIPs
// This is used when the peer has no wg_interface_ip of its own
func extractVPNIPFromAllowedIPs(allowedIPs []string) (ipv4 string, ipv6 string) {
	for _, cidr := range allowedIPs {
		// Check if it's a single IP (/32 or /128)
		if len(cidr) > 3 {
			if cidr[len(cidr)-3:] == "/32" {
				ipv4 = cidr[:len(cidr)-3]
			} else if cidr[len(cidr)-4:] == "/128" {
				ipv6 = cidr[:len(cidr)-4]
			}
		}
	}
	return
}
