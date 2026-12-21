package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
	"github.com/lib/pq"
)

// ============================================================================
// ALLOWEDIPS CALCULATION METHODS
// ============================================================================
// This file contains methods for calculating permitted and denied networks
// for WireGuard AllowedIPs enforcement via AllowedIPsCalculator

// GetUserPermittedNetworks returns all networks a user has access to
// This is used by AllowedIPsCalculator to enforce Access Control at WireGuard level
//
// Logic:
//  1. Get user's group memberships (user_group_members)
//  2. Get direct user grants (user_network_access) - ALLOW only
//  3. Get group grants (group_network_access) - ALLOW only
//  4. Get unified matrix grants (access_control_matrix) - ALLOW only
//  5. Get unified matrix network group grants - ALLOW only
//  6. Return unique list of networks with access metadata
func (r *AccessControlRepository) GetUserPermittedNetworks(ctx context.Context, userID string) ([]usecases.NetworkPermission, error) {
	// The membership CTE is named member_groups, NOT user_groups: a CTE named
	// user_groups shadows the real user_groups TABLE for the whole statement, so
	// the group_grants JOIN below would bind ug to the CTE (which projects only
	// user_group_id) and the statement would fail with "column ug.id does not
	// exist" on every call.
	query := `
		WITH member_groups AS (
			-- Get all groups user is member of
			SELECT user_group_id
			FROM user_group_members
			WHERE user_id = $1 AND is_active = true
			  AND user_group_id IN (SELECT g.id FROM user_groups g WHERE g.is_active)
		),
		direct_grants AS (
			-- Direct user network access
			SELECT DISTINCT
				n.id as network_id,
				n.network_name,
				n.network_cidr,
				una.access_type,
				una.allowed_protocols,
				una.allowed_ports,
				una.denied_ports,
				una.priority,
				una.starts_at,
				una.expires_at
			FROM user_network_access una
			INNER JOIN networks n ON n.id = una.network_id
			WHERE una.user_id = $1
			  AND una.access_type != 'deny'
			  AND (una.starts_at IS NULL OR una.starts_at <= CURRENT_TIMESTAMP)
			  AND (una.expires_at IS NULL OR una.expires_at > CURRENT_TIMESTAMP)
			  AND n.is_active = true
		),
		group_grants AS (
			-- Group network access via membership
			SELECT DISTINCT
				n.id as network_id,
				n.network_name,
				n.network_cidr,
				gna.access_type,
				gna.allowed_protocols,
				gna.allowed_ports,
				gna.denied_ports,
				gna.priority,
				gna.starts_at,
				gna.expires_at
			FROM group_network_access gna
			INNER JOIN networks n ON n.id = gna.network_id
			INNER JOIN user_groups ug ON ug.id = gna.user_group_id
			WHERE ug.id IN (SELECT user_group_id FROM member_groups)
			  AND gna.access_type != 'deny'
			  AND (gna.starts_at IS NULL OR gna.starts_at <= CURRENT_TIMESTAMP)
			  AND (gna.expires_at IS NULL OR gna.expires_at > CURRENT_TIMESTAMP)
			  AND n.is_active = true
		),
		unified_grants AS (
			-- Unified access control matrix
			SELECT DISTINCT
				n.id as network_id,
				n.network_name,
				n.network_cidr,
				acm.access_type,
				acm.allowed_protocols,
				acm.allowed_ports,
				acm.denied_ports,
				acm.priority,
				acm.starts_at,
				acm.expires_at
			FROM access_control_matrix acm
			INNER JOIN networks n ON (n.id = acm.network_id OR acm.applies_to_all_networks = true)
			WHERE acm.is_active = true
			  AND acm.access_type != 'deny'
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)
			  AND n.is_active = true
			  AND (
			      acm.user_id = $1
			      OR acm.user_group_id IN (SELECT user_group_id FROM member_groups)
			      OR acm.applies_to_all_users = true
			  )
		),
		unified_group_grants AS (
			-- Unified access control matrix with network groups
			SELECT DISTINCT
				n.id as network_id,
				n.network_name,
				n.network_cidr,
				acm.access_type,
				acm.allowed_protocols,
				acm.allowed_ports,
				acm.denied_ports,
				acm.priority,
				acm.starts_at,
				acm.expires_at
			FROM access_control_matrix acm
			INNER JOIN network_group_members ngm ON ngm.network_group_id = acm.network_group_id
			INNER JOIN networks n ON n.id = ngm.network_id
			WHERE acm.is_active = true
			  AND acm.access_type != 'deny'
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)
			  AND n.is_active = true
			  AND (
			      acm.user_id = $1
			      OR acm.user_group_id IN (SELECT user_group_id FROM member_groups)
			      OR acm.applies_to_all_users = true
			  )
		),
		all_grants AS (
			SELECT * FROM direct_grants
			UNION
			SELECT * FROM group_grants
			UNION
			SELECT * FROM unified_grants
			UNION
			SELECT * FROM unified_group_grants
		)
		SELECT DISTINCT
			network_id,
			network_name,
			network_cidr,
			access_type,
			allowed_protocols,
			allowed_ports,
			denied_ports,
			priority,
			starts_at,
			expires_at
		FROM all_grants
		ORDER BY priority DESC, network_cidr ASC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permitted networks: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var permissions []usecases.NetworkPermission
	for rows.Next() {
		var perm usecases.NetworkPermission
		var allowedProtocols, allowedPorts, deniedPorts interface{}
		var startsAt, expiresAt sql.NullTime

		err := rows.Scan(
			&perm.NetworkID,
			&perm.NetworkName,
			&perm.NetworkCIDR,
			&perm.AccessType,
			&allowedProtocols,
			&allowedPorts,
			&deniedPorts,
			&perm.Priority,
			&startsAt,
			&expiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan network permission: %w", err)
		}

		// Convert PostgreSQL arrays to Go slices
		if allowedProtocols != nil {
			if arr, ok := allowedProtocols.(pq.StringArray); ok {
				perm.AllowedProtocols = []string(arr)
			}
		}

		if allowedPorts != nil {
			if arr, ok := allowedPorts.(pq.Int64Array); ok {
				perm.AllowedPorts = repository.Int64ArrayToIntArray([]int64(arr))
			}
		}

		if deniedPorts != nil {
			if arr, ok := deniedPorts.(pq.Int64Array); ok {
				perm.DeniedPorts = repository.Int64ArrayToIntArray([]int64(arr))
			}
		}

		if startsAt.Valid {
			perm.StartsAt = &startsAt.Time
		}

		if expiresAt.Valid {
			perm.ExpiresAt = &expiresAt.Time
		}

		permissions = append(permissions, perm)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating network permissions: %w", err)
	}

	return permissions, nil
}

// GetUserDeniedNetworks returns all networks explicitly denied for a user
// DENY beats ALLOW logic - these networks must be excluded from AllowedIPs
//
// Logic:
//  1. Get direct user DENY grants
//  2. Get group DENY grants via membership
//  3. Get unified access control matrix DENY grants
//  4. Return unique list of denied network CIDRs
func (r *AccessControlRepository) GetUserDeniedNetworks(ctx context.Context, userID string) ([]string, error) {
	query := `
		WITH user_groups AS (
			-- Get all groups user is member of
			SELECT user_group_id
			FROM user_group_members
			WHERE user_id = $1 AND is_active = true
			  AND user_group_id IN (SELECT g.id FROM user_groups g WHERE g.is_active) -- inside its own body the name is the table, not this CTE
		),
		denied_networks AS (
			-- Direct user DENY grants
			SELECT DISTINCT n.network_cidr
			FROM user_network_access una
			INNER JOIN networks n ON n.id = una.network_id
			WHERE una.user_id = $1
			  AND una.access_type = 'deny'
			  AND (una.starts_at IS NULL OR una.starts_at <= CURRENT_TIMESTAMP)
			  AND (una.expires_at IS NULL OR una.expires_at > CURRENT_TIMESTAMP)
			  AND n.is_active = true

			UNION

			-- Group DENY grants
			SELECT DISTINCT n.network_cidr
			FROM group_network_access gna
			INNER JOIN networks n ON n.id = gna.network_id
			WHERE gna.user_group_id IN (SELECT user_group_id FROM user_groups)
			  AND gna.access_type = 'deny'
			  AND (gna.starts_at IS NULL OR gna.starts_at <= CURRENT_TIMESTAMP)
			  AND (gna.expires_at IS NULL OR gna.expires_at > CURRENT_TIMESTAMP)
			  AND n.is_active = true

			UNION

			-- Unified access control matrix DENY grants
			SELECT DISTINCT n.network_cidr
			FROM access_control_matrix acm
			INNER JOIN networks n ON (n.id = acm.network_id OR acm.applies_to_all_networks = true)
			WHERE acm.is_active = true
			  AND acm.access_type = 'deny'
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)
			  AND n.is_active = true
			  AND (
			      acm.user_id = $1
			      OR acm.user_group_id IN (SELECT user_group_id FROM user_groups)
			      OR acm.applies_to_all_users = true
			  )

			UNION

			-- Unified access control matrix DENY grants via network groups
			SELECT DISTINCT n.network_cidr
			FROM access_control_matrix acm
			INNER JOIN network_group_members ngm ON ngm.network_group_id = acm.network_group_id
			INNER JOIN networks n ON n.id = ngm.network_id
			WHERE acm.is_active = true
			  AND acm.access_type = 'deny'
			  AND (acm.starts_at IS NULL OR acm.starts_at <= CURRENT_TIMESTAMP)
			  AND (acm.expires_at IS NULL OR acm.expires_at > CURRENT_TIMESTAMP)
			  AND n.is_active = true
			  AND (
			      acm.user_id = $1
			      OR acm.user_group_id IN (SELECT user_group_id FROM user_groups)
			      OR acm.applies_to_all_users = true
			  )
		)
		SELECT network_cidr
		FROM denied_networks
		ORDER BY network_cidr ASC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user denied networks: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var deniedCIDRs []string
	for rows.Next() {
		var cidr string
		if err := rows.Scan(&cidr); err != nil {
			return nil, fmt.Errorf("failed to scan denied network CIDR: %w", err)
		}
		deniedCIDRs = append(deniedCIDRs, cidr)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating denied networks: %w", err)
	}

	return deniedCIDRs, nil
}
