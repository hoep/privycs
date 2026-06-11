package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
	"github.com/lib/pq"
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
			COALESCE(ra.agent_group_id, '') as agent_group_id,
			ra.enabled,
			COALESCE(ra.override_gateway, '') as override_gateway,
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
			COALESCE(destination_cidr, '') as destination_cidr,
			COALESCE(gateway, '') as gateway,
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
	query := `
		SELECT
			id,
			interface_name,
			agent_id,
			COALESCE(interface_type, 'server') as interface_type
		FROM wireguard_interfaces
		WHERE interface_name = $1
		  AND agent_id = $2
		  AND is_active = true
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
	query := `
		SELECT
			id,
			interface_id,
			public_key,
			COALESCE(endpoint, '') as endpoint,
			allowed_ips,
			COALESCE(vpn_ipv4, '') as vpn_ipv4,
			COALESCE(vpn_ipv6, '') as vpn_ipv6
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
		var allowedIPsArray pq.StringArray

		err := rows.Scan(
			&p.ID,
			&p.InterfaceID,
			&p.PublicKey,
			&p.Endpoint,
			&allowedIPsArray,
			&p.VPNIPv4,
			&p.VPNIPv6,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan peer: %w", err)
		}

		// Convert pq.StringArray to []string
		p.AllowedIPs = []string(allowedIPsArray)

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

	// Convert []string to pq.StringArray
	allowedIPsArray := pq.StringArray(allowedIPs)

	result, err := r.db.ExecContext(ctx, query, allowedIPsArray, peerID)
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
// This sets a flag that triggers config update on next sync
func (r *RoutingIntegrationRepository) MarkInterfaceForConfigUpdate(ctx context.Context, interfaceID string) error {
	query := `
		UPDATE wireguard_interfaces
		SET needs_config_update = true,
		    updated_at = CURRENT_TIMESTAMP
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

// Helper function to extract VPN IP from peer's AllowedIPs
// This is used when VPN IP is not explicitly stored in vpn_ipv4/vpn_ipv6 columns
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
