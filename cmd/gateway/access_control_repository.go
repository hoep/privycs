package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// ============================================================================
// ACCESS CONTROL REPOSITORY
// ============================================================================
// Repository for unified access control matrix operations
// Replaces separate user_network_access and group_network_access repositories

// AccessControlRepository handles all access control matrix operations
type AccessControlRepository struct {
	db *sql.DB
}

// NewAccessControlRepository creates a new access control repository
func NewAccessControlRepository(db *sql.DB) *AccessControlRepository {
	return &AccessControlRepository{db: db}
}

// ============================================================================
// DOMAIN MODELS
// ============================================================================

// AccessGrant represents a grant in the access control matrix
type AccessGrant struct {
	ID                   string     `json:"id"`
	UserID               *string    `json:"user_id,omitempty"`
	UserGroupID          *string    `json:"user_group_id,omitempty"`
	AppliesToAllUsers    bool       `json:"applies_to_all_users"`
	NetworkID            *string    `json:"network_id,omitempty"`
	NetworkGroupID       *string    `json:"network_group_id,omitempty"`
	AppliesToAllNetworks bool       `json:"applies_to_all_networks"`
	AccessType           string     `json:"access_type"` // 'full', 'restricted', 'deny'
	AllowedProtocols     []string   `json:"allowed_protocols,omitempty"`
	AllowedPorts         []int      `json:"allowed_ports,omitempty"`
	DeniedPorts          []int      `json:"denied_ports,omitempty"`
	Priority             int        `json:"priority"`
	IsActive             bool       `json:"is_active"`
	StartsAt             *time.Time `json:"starts_at,omitempty"`
	ExpiresAt            *time.Time `json:"expires_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	CreatedBy            *string    `json:"created_by,omitempty"`
	UpdatedBy            *string    `json:"updated_by,omitempty"`

	// Joined data for display
	UserEmail    string `json:"user_email,omitempty"`
	GroupName    string `json:"group_name,omitempty"`
	NetworkName  string `json:"network_name,omitempty"`
	NetworkCIDR  string `json:"network_cidr,omitempty"`
	NetworkGroup string `json:"network_group,omitempty"`
	GrantSource  string `json:"grant_source"` // 'user', 'user_group', 'all_users'
	GrantTarget  string `json:"grant_target"` // 'network', 'network_group', 'all_networks'
}

// ResolvedAccess represents access resolution result for a user+network
type ResolvedAccess struct {
	GrantID          string   `json:"grant_id"`
	AccessType       string   `json:"access_type"`
	AllowedProtocols []string `json:"allowed_protocols"`
	AllowedPorts     []int    `json:"allowed_ports"`
	DeniedPorts      []int    `json:"denied_ports"`
	Priority         int      `json:"priority"`
	Source           string   `json:"source"` // 'direct_user', 'user_group', 'all_users'
}

// NetworkGroup represents a logical group of networks
type NetworkGroup struct {
	ID          string    `json:"id"`
	GroupName   string    `json:"group_name"`
	Description string    `json:"description,omitempty"`
	Color       string    `json:"color,omitempty"`
	Icon        string    `json:"icon,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedBy   *string   `json:"created_by,omitempty"`
	UpdatedBy   *string   `json:"updated_by,omitempty"`
	MemberCount int       `json:"member_count"` // Number of networks in group
}

// ============================================================================
// NETWORK GROUPS OPERATIONS
// ============================================================================

// ErrDuplicateNetworkGroup is returned when a network group with the same name already exists
var ErrDuplicateNetworkGroup = fmt.Errorf("network group with this name already exists")

// ErrNetworkGroupInUse is returned when access rules still refer to the group
var ErrNetworkGroupInUse = errors.New("the network group is still in use")

// CreateNetworkGroup creates a new network group
func (r *AccessControlRepository) CreateNetworkGroup(ctx context.Context, name, description, color, icon string, createdBy *string) (*NetworkGroup, error) {
	query := `
		INSERT INTO network_groups (group_name, description, color, icon, created_by)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, group_name, description, color, icon, is_active, created_at, updated_at, created_by
	`

	var group NetworkGroup
	err := r.db.QueryRowContext(ctx, query, name, description, color, icon, createdBy).Scan(
		&group.ID,
		&group.GroupName,
		&group.Description,
		&group.Color,
		&group.Icon,
		&group.IsActive,
		&group.CreatedAt,
		&group.UpdatedAt,
		&group.CreatedBy,
	)
	if err != nil {
		// Check for unique constraint violation (duplicate group name)
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrDuplicateNetworkGroup
		}
		return nil, fmt.Errorf("failed to create network group: %w", err)
	}

	group.MemberCount = 0
	return &group, nil
}

// ListNetworkGroups returns all network groups with member counts
func (r *AccessControlRepository) ListNetworkGroups(ctx context.Context) ([]NetworkGroup, error) {
	query := `
		SELECT
			ng.id, ng.group_name, ng.description, ng.color, ng.icon,
			ng.is_active, ng.created_at, ng.updated_at, ng.created_by,
			COUNT(n.id) as member_count
		FROM network_groups ng
		LEFT JOIN network_group_members ngm ON ng.id = ngm.network_group_id
		LEFT JOIN networks n ON n.id = ngm.network_id AND n.is_active
		WHERE ng.is_active = true
		GROUP BY ng.id, ng.group_name, ng.description, ng.color, ng.icon,
		         ng.is_active, ng.created_at, ng.updated_at, ng.created_by
		ORDER BY ng.group_name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list network groups: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var groups []NetworkGroup
	for rows.Next() {
		var group NetworkGroup
		err := rows.Scan(
			&group.ID,
			&group.GroupName,
			&group.Description,
			&group.Color,
			&group.Icon,
			&group.IsActive,
			&group.CreatedAt,
			&group.UpdatedAt,
			&group.CreatedBy,
			&group.MemberCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan network group: %w", err)
		}
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list network groups: %w", err)
	}

	return groups, nil
}

// AddNetworkToGroup adds a network to a network group
func (r *AccessControlRepository) AddNetworkToGroup(ctx context.Context, networkGroupID, networkID string, createdBy *string) error {
	query := `
		INSERT INTO network_group_members (network_group_id, network_id, created_by)
		VALUES ($1, $2, $3)
		ON CONFLICT (network_group_id, network_id) DO NOTHING
	`

	_, err := r.db.ExecContext(ctx, query, networkGroupID, networkID, createdBy)
	if err != nil {
		return fmt.Errorf("failed to add network to group: %w", err)
	}

	return nil
}

// RemoveNetworkFromGroup removes a network from a network group
func (r *AccessControlRepository) RemoveNetworkFromGroup(ctx context.Context, networkGroupID, networkID string) error {
	query := `DELETE FROM network_group_members WHERE network_group_id = $1 AND network_id = $2`

	_, err := r.db.ExecContext(ctx, query, networkGroupID, networkID)
	if err != nil {
		return fmt.Errorf("failed to remove network from group: %w", err)
	}

	return nil
}

// UpdateNetworkGroup updates a network group
func (r *AccessControlRepository) UpdateNetworkGroup(ctx context.Context, groupID, name, description, color, icon string, updatedBy *string) (*NetworkGroup, error) {
	query := `
		UPDATE network_groups
		SET group_name = $1, description = $2, color = $3, icon = $4, updated_by = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6 AND is_active = true
		RETURNING id, group_name, description, color, icon, is_active, created_at, updated_at, created_by, updated_by
	`

	var group NetworkGroup
	err := r.db.QueryRowContext(ctx, query, name, description, color, icon, updatedBy, groupID).Scan(
		&group.ID,
		&group.GroupName,
		&group.Description,
		&group.Color,
		&group.Icon,
		&group.IsActive,
		&group.CreatedAt,
		&group.UpdatedAt,
		&group.CreatedBy,
		&group.UpdatedBy,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("network group %w", errRoutingNotFound)
		}
		return nil, fmt.Errorf("failed to update network group: %w", err)
	}

	// Get member count
	countQuery := `SELECT COUNT(*) FROM network_group_members ngm JOIN networks n ON n.id = ngm.network_id AND n.is_active WHERE ngm.network_group_id = $1`
	err = r.db.QueryRowContext(ctx, countQuery, groupID).Scan(&group.MemberCount)
	if err != nil {
		// Non-fatal error, set to 0
		group.MemberCount = 0
	}

	return &group, nil
}

// DeleteNetworkGroup soft deletes a network group
func (r *AccessControlRepository) DeleteNetworkGroup(ctx context.Context, groupID string) error {
	// Check if group is used in access control matrix
	checkQuery := `SELECT COUNT(*) FROM access_control_matrix WHERE network_group_id = $1 AND is_active = true`
	var count int
	err := r.db.QueryRowContext(ctx, checkQuery, groupID).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check group usage: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("%w: %d access rules depend on it", ErrNetworkGroupInUse, count)
	}

	// Soft delete the group
	query := `UPDATE network_groups SET is_active = false, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, groupID)
	if err != nil {
		return fmt.Errorf("failed to delete network group: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("network group %w", errRoutingNotFound)
	}

	return nil
}

// GetNetworkGroupMembers returns all networks in a network group
func (r *AccessControlRepository) GetNetworkGroupMembers(ctx context.Context, networkGroupID string) ([]map[string]interface{}, error) {
	query := `
		SELECT
			n.id, n.network_name, n.network_cidr, n.network_type,
			n.location, n.description, n.is_active
		FROM networks n
		INNER JOIN network_group_members ngm ON n.id = ngm.network_id
		WHERE ngm.network_group_id = $1 AND n.deleted_at IS NULL
		ORDER BY n.network_name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, networkGroupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get network group members: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var networks []map[string]interface{}
	for rows.Next() {
		var id, name, cidr, networkType string
		var location, description sql.NullString
		var isActive bool

		err := rows.Scan(&id, &name, &cidr, &networkType, &location, &description, &isActive)
		if err != nil {
			return nil, fmt.Errorf("failed to scan network: %w", err)
		}

		network := map[string]interface{}{
			"id":           id,
			"network_name": name,
			"network_cidr": cidr,
			"network_type": networkType,
			"is_active":    isActive,
		}

		if location.Valid {
			network["location"] = location.String
		}
		if description.Valid {
			network["description"] = description.String
		}

		networks = append(networks, network)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to get network group members: %w", err)
	}

	return networks, nil
}

// ============================================================================
// ACCESS CONTROL MATRIX OPERATIONS
// ============================================================================

// GrantAccessRequest represents parameters for granting access
type GrantAccessRequest struct {
	// Subject (exactly one must be set)
	UserID            *string
	UserGroupID       *string
	AppliesToAllUsers bool

	// Object (exactly one must be set)
	NetworkID            *string
	NetworkGroupID       *string
	AppliesToAllNetworks bool

	// Access Details
	AccessType       string
	AllowedProtocols []string
	AllowedPorts     []int
	DeniedPorts      []int
	Priority         int
	StartsAt         *time.Time
	ExpiresAt        *time.Time
	CreatedBy        *string
}

// GrantAccess creates a new access grant in the matrix
func (r *AccessControlRepository) GrantAccess(ctx context.Context, req *GrantAccessRequest) (*AccessGrant, error) {
	// Validate exactly one subject is set
	subjectCount := 0
	if req.UserID != nil {
		subjectCount++
	}
	if req.UserGroupID != nil {
		subjectCount++
	}
	if req.AppliesToAllUsers {
		subjectCount++
	}
	if subjectCount != 1 {
		return nil, fmt.Errorf("exactly one subject (user_id, user_group_id, or applies_to_all_users) must be set")
	}

	// Validate exactly one object is set
	objectCount := 0
	if req.NetworkID != nil {
		objectCount++
	}
	if req.NetworkGroupID != nil {
		objectCount++
	}
	if req.AppliesToAllNetworks {
		objectCount++
	}
	if objectCount != 1 {
		return nil, fmt.Errorf("exactly one object (network_id, network_group_id, or applies_to_all_networks) must be set")
	}

	// Set default priority if not specified
	if req.Priority == 0 {
		req.Priority = 100
	}

	query := `
		INSERT INTO access_control_matrix (
			user_id, user_group_id, applies_to_all_users,
			network_id, network_group_id, applies_to_all_networks,
			access_type, allowed_protocols, allowed_ports, denied_ports,
			priority, starts_at, expires_at, created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, user_id, user_group_id, applies_to_all_users,
		          network_id, network_group_id, applies_to_all_networks,
		          access_type, allowed_protocols, allowed_ports, denied_ports,
		          priority, is_active, starts_at, expires_at,
		          created_at, updated_at, created_by
	`

	var grant AccessGrant
	var allowedProtocols, deniedPorts pq.StringArray
	var allowedPorts pq.Int64Array

	err := r.db.QueryRowContext(ctx, query,
		req.UserID, req.UserGroupID, req.AppliesToAllUsers,
		req.NetworkID, req.NetworkGroupID, req.AppliesToAllNetworks,
		req.AccessType, pq.StringArray(req.AllowedProtocols), pq.Array(req.AllowedPorts), pq.Array(req.DeniedPorts),
		req.Priority, req.StartsAt, req.ExpiresAt, req.CreatedBy,
	).Scan(
		&grant.ID,
		&grant.UserID, &grant.UserGroupID, &grant.AppliesToAllUsers,
		&grant.NetworkID, &grant.NetworkGroupID, &grant.AppliesToAllNetworks,
		&grant.AccessType, &allowedProtocols, &allowedPorts, &deniedPorts,
		&grant.Priority, &grant.IsActive, &grant.StartsAt, &grant.ExpiresAt,
		&grant.CreatedAt, &grant.UpdatedAt, &grant.CreatedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to grant access: %w", err)
	}

	// Convert arrays
	grant.AllowedProtocols = []string(allowedProtocols)
	grant.AllowedPorts = repository.Int64ArrayToIntArray(allowedPorts)
	grant.DeniedPorts = repository.StringArrayToIntArray(deniedPorts)

	return &grant, nil
}

// RevokeAccess removes an access grant
func (r *AccessControlRepository) RevokeAccess(ctx context.Context, grantID string) error {
	query := `DELETE FROM access_control_matrix WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, grantID)
	if err != nil {
		return fmt.Errorf("failed to revoke access: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("access grant not found")
	}

	return nil
}

// ListAllAccessGrants returns all access grants with joined user/group/network data
func (r *AccessControlRepository) ListAllAccessGrants(ctx context.Context) ([]AccessGrant, error) {
	query := `
		SELECT
			acm.id, acm.user_id, acm.user_group_id, acm.applies_to_all_users,
			acm.network_id, acm.network_group_id, acm.applies_to_all_networks,
			acm.access_type, acm.allowed_protocols, acm.allowed_ports, acm.denied_ports,
			acm.priority, acm.is_active, acm.starts_at, acm.expires_at,
			acm.created_at, acm.updated_at, acm.created_by,
			u.email as user_email,
			ug.group_name,
			n.network_name,
			n.network_cidr,
			ng.group_name as network_group_name
		FROM access_control_matrix acm
		LEFT JOIN users u ON acm.user_id = u.id
		LEFT JOIN user_groups ug ON acm.user_group_id = ug.id
		LEFT JOIN networks n ON acm.network_id = n.id
		LEFT JOIN network_groups ng ON acm.network_group_id = ng.id
		WHERE acm.is_active = TRUE
		ORDER BY acm.priority DESC, acm.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list access grants: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var grants []AccessGrant
	for rows.Next() {
		var grant AccessGrant
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array
		var userEmail, groupName, networkName, networkCIDR, networkGroupName sql.NullString

		err := rows.Scan(
			&grant.ID,
			&grant.UserID, &grant.UserGroupID, &grant.AppliesToAllUsers,
			&grant.NetworkID, &grant.NetworkGroupID, &grant.AppliesToAllNetworks,
			&grant.AccessType, &allowedProtocols, &allowedPorts, &deniedPorts,
			&grant.Priority, &grant.IsActive, &grant.StartsAt, &grant.ExpiresAt,
			&grant.CreatedAt, &grant.UpdatedAt, &grant.CreatedBy,
			&userEmail, &groupName, &networkName, &networkCIDR, &networkGroupName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan access grant: %w", err)
		}

		// Convert arrays
		grant.AllowedProtocols = []string(allowedProtocols)
		grant.AllowedPorts = repository.Int64ArrayToIntArray(allowedPorts)
		grant.DeniedPorts = repository.StringArrayToIntArray(deniedPorts)

		// Set joined data
		if userEmail.Valid {
			grant.UserEmail = userEmail.String
		}
		if groupName.Valid {
			grant.GroupName = groupName.String
		}
		if networkName.Valid {
			grant.NetworkName = networkName.String
		}
		if networkCIDR.Valid {
			grant.NetworkCIDR = networkCIDR.String
		}
		if networkGroupName.Valid {
			grant.NetworkGroup = networkGroupName.String
		}

		// Determine grant source and target
		switch {
		case grant.UserID != nil:
			grant.GrantSource = "user"
		case grant.UserGroupID != nil:
			grant.GrantSource = "user_group"
		case grant.AppliesToAllUsers:
			grant.GrantSource = "all_users"
		}

		switch {
		case grant.NetworkID != nil:
			grant.GrantTarget = "network"
		case grant.NetworkGroupID != nil:
			grant.GrantTarget = "network_group"
		case grant.AppliesToAllNetworks:
			grant.GrantTarget = "all_networks"
		}

		grants = append(grants, grant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list access grants: %w", err)
	}

	return grants, nil
}

// ResolveUserAccess returns all access grants that apply to a specific user+network combination
// Uses the database function for efficient resolution
func (r *AccessControlRepository) ResolveUserAccess(ctx context.Context, userID string, networkID string) ([]ResolvedAccess, error) {
	query := `SELECT * FROM resolve_user_access($1, $2)`

	rows, err := r.db.QueryContext(ctx, query, userID, networkID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve user access: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var accesses []ResolvedAccess
	for rows.Next() {
		var access ResolvedAccess
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array

		err := rows.Scan(
			&access.GrantID,
			&access.AccessType,
			&allowedProtocols,
			&allowedPorts,
			&deniedPorts,
			&access.Priority,
			&access.Source,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan resolved access: %w", err)
		}

		// Convert arrays
		access.AllowedProtocols = []string(allowedProtocols)
		access.AllowedPorts = repository.Int64ArrayToIntArray(allowedPorts)
		access.DeniedPorts = repository.StringArrayToIntArray(deniedPorts)

		accesses = append(accesses, access)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to resolve user access: %w", err)
	}

	return accesses, nil
}

// CanUserAccessNetwork checks if a user can access a network (DENY beats ALLOW)
// Uses the database function for efficient check
func (r *AccessControlRepository) CanUserAccessNetwork(ctx context.Context, userID string, networkID string) (bool, error) {
	query := `SELECT can_user_access_network($1, $2)`

	var canAccess bool
	err := r.db.QueryRowContext(ctx, query, userID, networkID).Scan(&canAccess)
	if err != nil {
		return false, fmt.Errorf("failed to check user access: %w", err)
	}

	return canAccess, nil
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================
// Note: int64ArrayToIntArray and stringArrayToIntArray are defined in
// network_access_repository.go to avoid duplication

// ListNetworks returns all active networks
func (r *AccessControlRepository) ListNetworks(ctx context.Context) ([]map[string]interface{}, error) {
	query := `
		SELECT id, network_name, network_cidr, network_type, is_active
		FROM networks
		WHERE is_active = true
		ORDER BY network_name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list networks: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var networks []map[string]interface{}
	for rows.Next() {
		var id, name, cidr, networkType string
		var isActive bool

		err := rows.Scan(&id, &name, &cidr, &networkType, &isActive)
		if err != nil {
			return nil, fmt.Errorf("failed to scan network: %w", err)
		}

		network := map[string]interface{}{
			"id":           id,
			"network_name": name,
			"network_cidr": cidr,
			"network_type": networkType,
			"is_active":    isActive,
		}

		networks = append(networks, network)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list networks: %w", err)
	}

	return networks, nil
}

// ============================================================================
// FIREWALL INTEGRATION QUERIES (Task 5.5.3)
// ============================================================================

// NetworkDenied represents a network that a user is denied access to
type NetworkDenied struct {
	ID          string
	NetworkCIDR string
	NetworkName string
}

// AccessRestrictionDB represents protocol/port restrictions from database
type AccessRestrictionDB struct {
	NetworkID        string
	NetworkCIDR      string
	AccessType       string
	AllowedProtocols pq.StringArray
	AllowedPorts     pq.Int64Array
	DeniedPorts      pq.Int64Array
}

// GetUserDeniedNetworksForFirewall retrieves detailed network information for denied networks
// This supports Defense-in-Depth security by enabling iptables REJECT rules
// Unlike GetUserDeniedNetworks, this returns full network details (ID, CIDR, Name)
//
// Returns denied networks from:
// 1. Direct user DENY grants
// 2. User group DENY grants (where user is active member)
// 3. Network group DENY grants
//
// Parameters:
//   - ctx: Context for cancellation and timeout
//   - userID: User ID to check
//
// Returns:
//   - []NetworkDenied: List of networks the user is denied access to with full details
//   - error: Database error if query fails
func (r *AccessControlRepository) GetUserDeniedNetworksForFirewall(ctx context.Context, userID string) ([]NetworkDenied, error) {
	query := `
		-- Direct user DENY grants
		SELECT DISTINCT
			n.id,
			n.network_cidr,
			n.network_name
		FROM networks n
		INNER JOIN access_control_matrix acm ON acm.network_id = n.id
		WHERE acm.user_id = $1
		  AND acm.access_type = 'deny'
		  AND acm.is_active = true
		  AND (acm.starts_at IS NULL OR acm.starts_at <= NOW())
		  AND (acm.expires_at IS NULL OR acm.expires_at > NOW())

		UNION

		-- User group DENY grants
		SELECT DISTINCT
			n.id,
			n.network_cidr,
			n.network_name
		FROM networks n
		INNER JOIN access_control_matrix acm ON acm.network_id = n.id
		INNER JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id
		WHERE ugm.user_id = $1
		  AND acm.access_type = 'deny'
		  AND acm.is_active = true
		  AND ugm.is_active = true
		  AND ugm.user_group_id IN (SELECT id FROM user_groups WHERE is_active)
		  AND (acm.starts_at IS NULL OR acm.starts_at <= NOW())
		  AND (acm.expires_at IS NULL OR acm.expires_at > NOW())

		UNION

		-- Network Group DENY grants (networks within denied network groups)
		SELECT DISTINCT
			n.id,
			n.network_cidr,
			n.network_name
		FROM networks n
		INNER JOIN network_group_members ngm ON ngm.network_id = n.id
		INNER JOIN access_control_matrix acm ON acm.network_group_id = ngm.network_group_id
		WHERE acm.user_id = $1
		  AND acm.access_type = 'deny'
		  AND acm.is_active = true
		  AND (acm.starts_at IS NULL OR acm.starts_at <= NOW())
		  AND (acm.expires_at IS NULL OR acm.expires_at > NOW())

		ORDER BY network_name
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query denied networks: %w", err)
	}
	defer rows.Close()

	var deniedNetworks []NetworkDenied
	for rows.Next() {
		var network NetworkDenied
		err := rows.Scan(&network.ID, &network.NetworkCIDR, &network.NetworkName)
		if err != nil {
			logger.Warning("Failed to scan denied network: %v", err)
			continue
		}
		deniedNetworks = append(deniedNetworks, network)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating denied networks: %w", err)
	}

	return deniedNetworks, nil
}

// GetUserAccessRestrictions retrieves protocol/port restrictions for a user
// This supports granular access control like "SSH only", "Web only", or custom combinations
//
// Returns restrictions from active grants where:
// - access_type is 'ssh_only', 'web_only', 'rdp_only', or 'custom'
// - Grant is currently active (time-based checks)
// - User has access either directly or through group membership
//
// Parameters:
//   - ctx: Context for cancellation and timeout
//   - userID: User ID to check
//
// Returns:
//   - []AccessRestrictionDB: List of protocol/port restrictions
//   - error: Database error if query fails
func (r *AccessControlRepository) GetUserAccessRestrictions(ctx context.Context, userID string) ([]AccessRestrictionDB, error) {
	query := `
		-- Direct user grants with protocol/port restrictions
		SELECT DISTINCT
			n.id AS network_id,
			n.network_cidr,
			acm.access_type,
			COALESCE(acm.allowed_protocols, ARRAY[]::text[]) AS allowed_protocols,
			COALESCE(acm.allowed_ports, ARRAY[]::integer[]) AS allowed_ports,
			COALESCE(acm.denied_ports, ARRAY[]::integer[]) AS denied_ports
		FROM access_control_matrix acm
		INNER JOIN networks n ON n.id = acm.network_id
		WHERE acm.user_id = $1
		  AND acm.access_type IN ('ssh_only', 'web_only', 'rdp_only', 'custom')
		  AND acm.is_active = true
		  AND (acm.starts_at IS NULL OR acm.starts_at <= NOW())
		  AND (acm.expires_at IS NULL OR acm.expires_at > NOW())

		UNION

		-- User group grants with protocol/port restrictions
		SELECT DISTINCT
			n.id AS network_id,
			n.network_cidr,
			acm.access_type,
			COALESCE(acm.allowed_protocols, ARRAY[]::text[]) AS allowed_protocols,
			COALESCE(acm.allowed_ports, ARRAY[]::integer[]) AS allowed_ports,
			COALESCE(acm.denied_ports, ARRAY[]::integer[]) AS denied_ports
		FROM access_control_matrix acm
		INNER JOIN networks n ON n.id = acm.network_id
		INNER JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id
		WHERE ugm.user_id = $1
		  AND acm.access_type IN ('ssh_only', 'web_only', 'rdp_only', 'custom')
		  AND acm.is_active = true
		  AND ugm.is_active = true
		  AND ugm.user_group_id IN (SELECT id FROM user_groups WHERE is_active)
		  AND (acm.starts_at IS NULL OR acm.starts_at <= NOW())
		  AND (acm.expires_at IS NULL OR acm.expires_at > NOW())

		ORDER BY network_id, access_type
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query access restrictions: %w", err)
	}
	defer rows.Close()

	var restrictions []AccessRestrictionDB
	for rows.Next() {
		var restriction AccessRestrictionDB
		err := rows.Scan(
			&restriction.NetworkID,
			&restriction.NetworkCIDR,
			&restriction.AccessType,
			&restriction.AllowedProtocols,
			&restriction.AllowedPorts,
			&restriction.DeniedPorts,
		)
		if err != nil {
			logger.Warning("Failed to scan access restriction: %v", err)
			continue
		}
		restrictions = append(restrictions, restriction)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating access restrictions: %w", err)
	}

	return restrictions, nil
}
