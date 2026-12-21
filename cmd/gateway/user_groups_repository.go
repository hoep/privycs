package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// UserGroupsRepository handles user group management and group-based network access
type UserGroupsRepository struct {
	db *sql.DB
}

// NewUserGroupsRepository creates a new user groups repository
func NewUserGroupsRepository(db *sql.DB) *UserGroupsRepository {
	return &UserGroupsRepository{
		db: db,
	}
}

// UserGroup represents a group of users for bulk access management
type UserGroup struct {
	ID          string    `json:"id"`
	GroupName   string    `json:"group_name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedBy   *string   `json:"created_by,omitempty"`
	UpdatedBy   *string   `json:"updated_by,omitempty"`
	Metadata    []byte    `json:"metadata,omitempty"`

	// Aggregated fields
	MemberCount  int `json:"member_count,omitempty"`
	NetworkCount int `json:"network_count,omitempty"`
}

// UserGroupMember represents a user's membership in a group
type UserGroupMember struct {
	ID          string    `json:"id"`
	UserGroupID string    `json:"user_group_id"`
	UserID      string    `json:"user_id"`
	IsActive    bool      `json:"is_active"`
	AddedAt     time.Time `json:"added_at"`
	AddedBy     *string   `json:"added_by,omitempty"`
	Metadata    []byte    `json:"metadata,omitempty"`

	// Joined fields
	UserEmail string `json:"email,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	FullName  string `json:"full_name,omitempty"`
	GroupName string `json:"group_name,omitempty"`
}

// GroupNetworkAccess represents network access granted to a group
type GroupNetworkAccess struct {
	ID               string     `json:"id"`
	UserGroupID      string     `json:"user_group_id"`
	NetworkID        string     `json:"network_id"`
	AccessType       string     `json:"access_type"`
	AllowedProtocols []string   `json:"allowed_protocols,omitempty"`
	AllowedPorts     []int      `json:"allowed_ports,omitempty"`
	DeniedPorts      []int      `json:"denied_ports,omitempty"`
	IsActive         bool       `json:"is_active"`
	Priority         int        `json:"priority"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	CreatedBy        *string    `json:"created_by,omitempty"`
	UpdatedBy        *string    `json:"updated_by,omitempty"`
	Metadata         []byte     `json:"metadata,omitempty"`

	// Joined fields
	GroupName   string `json:"group_name,omitempty"`
	NetworkName string `json:"network_name,omitempty"`
	NetworkCIDR string `json:"network_cidr,omitempty"`
}

// CreateUserGroup creates a new user group
func (r *UserGroupsRepository) CreateUserGroup(ctx context.Context, groupName, description string, createdBy *string) (*UserGroup, error) {
	query := `
		INSERT INTO user_groups (group_name, description, is_active, created_at, updated_at, created_by, updated_by)
		VALUES ($1, $2, TRUE, NOW(), NOW(), $3, $3)
		RETURNING id, group_name, description, is_active, created_at, updated_at, created_by, updated_by
	`

	var group UserGroup
	err := r.db.QueryRowContext(ctx, query, groupName, description, createdBy).Scan(
		&group.ID, &group.GroupName, &group.Description, &group.IsActive,
		&group.CreatedAt, &group.UpdatedAt, &group.CreatedBy, &group.UpdatedBy,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return nil, fmt.Errorf("group name already exists: %s", groupName)
			}
		}
		return nil, fmt.Errorf("failed to create user group: %w", err)
	}

	return &group, nil
}

// GetUserGroup retrieves a user group by ID
func (r *UserGroupsRepository) GetUserGroup(ctx context.Context, groupID string) (*UserGroup, error) {
	query := `
		SELECT
			ug.id, ug.group_name, ug.description, ug.is_active,
			ug.created_at, ug.updated_at, ug.created_by, ug.updated_by,
			COUNT(DISTINCT ugm.id) AS member_count,
			COUNT(DISTINCT gna.id) AS network_count
		FROM user_groups ug
		LEFT JOIN user_group_members ugm ON ug.id = ugm.user_group_id AND ugm.is_active = TRUE
		LEFT JOIN group_network_access gna ON ug.id = gna.user_group_id AND gna.is_active = TRUE
		WHERE ug.id = $1
		GROUP BY ug.id
	`

	var group UserGroup
	err := r.db.QueryRowContext(ctx, query, groupID).Scan(
		&group.ID, &group.GroupName, &group.Description, &group.IsActive,
		&group.CreatedAt, &group.UpdatedAt, &group.CreatedBy, &group.UpdatedBy,
		&group.MemberCount, &group.NetworkCount,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user group not found: %s", groupID)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user group: %w", err)
	}

	return &group, nil
}

// ListUserGroups lists all user groups
func (r *UserGroupsRepository) ListUserGroups(ctx context.Context, activeOnly bool) ([]UserGroup, error) {
	query := `
		SELECT
			ug.id, ug.group_name, ug.description, ug.is_active,
			ug.created_at, ug.updated_at,
			COUNT(DISTINCT ugm.id) AS member_count,
			COUNT(DISTINCT gna.id) AS network_count
		FROM user_groups ug
		LEFT JOIN user_group_members ugm ON ug.id = ugm.user_group_id AND ugm.is_active = TRUE
		LEFT JOIN group_network_access gna ON ug.id = gna.user_group_id AND gna.is_active = TRUE
	`

	if activeOnly {
		query += " WHERE ug.is_active = TRUE"
	}

	query += " GROUP BY ug.id ORDER BY ug.group_name"

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list user groups: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var groups []UserGroup
	for rows.Next() {
		var group UserGroup
		err := rows.Scan(
			&group.ID, &group.GroupName, &group.Description, &group.IsActive,
			&group.CreatedAt, &group.UpdatedAt,
			&group.MemberCount, &group.NetworkCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user group: %w", err)
		}
		groups = append(groups, group)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating user groups: %w", err)
	}

	return groups, nil
}

// UpdateUserGroup updates a user group
func (r *UserGroupsRepository) UpdateUserGroup(ctx context.Context, groupID, groupName, description string, updatedBy *string) (*UserGroup, error) {
	query := `
		UPDATE user_groups
		SET group_name = $1, description = $2, updated_at = NOW(), updated_by = $3
		WHERE id = $4
		RETURNING id, group_name, description, is_active, created_at, updated_at, created_by, updated_by
	`

	var group UserGroup
	err := r.db.QueryRowContext(ctx, query, groupName, description, updatedBy, groupID).Scan(
		&group.ID, &group.GroupName, &group.Description, &group.IsActive,
		&group.CreatedAt, &group.UpdatedAt, &group.CreatedBy, &group.UpdatedBy,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user group not found: %s", groupID)
	}

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return nil, fmt.Errorf("group name already exists: %s", groupName)
			}
		}
		return nil, fmt.Errorf("failed to update user group: %w", err)
	}

	return &group, nil
}

// SetUserGroupActive switches a user group on or off.
func (r *UserGroupsRepository) SetUserGroupActive(ctx context.Context, groupID string, active bool, updatedBy *string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE user_groups SET is_active = $1, updated_at = NOW(), updated_by = $2 WHERE id = $3`,
		active, updatedBy, groupID)
	if err != nil {
		return fmt.Errorf("failed to set user group active: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("user group not found: %s", groupID)
	}
	return nil
}

// DeleteUserGroup deletes a user group
func (r *UserGroupsRepository) DeleteUserGroup(ctx context.Context, groupID string) error {
	query := `DELETE FROM user_groups WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, groupID)
	if err != nil {
		return fmt.Errorf("failed to delete user group: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user group not found: %s", groupID)
	}

	return nil
}

// AddGroupMember adds a user to a group
func (r *UserGroupsRepository) AddGroupMember(ctx context.Context, groupID, userID string, addedBy *string) (*UserGroupMember, error) {
	query := `
		INSERT INTO user_group_members (user_group_id, user_id, is_active, added_at, added_by)
		VALUES ($1, $2, TRUE, NOW(), $3)
		ON CONFLICT (user_group_id, user_id) DO UPDATE SET
			is_active = TRUE,
			added_at = NOW(),
			added_by = EXCLUDED.added_by
		RETURNING id, user_group_id, user_id, is_active, added_at, added_by
	`

	var member UserGroupMember
	err := r.db.QueryRowContext(ctx, query, groupID, userID, addedBy).Scan(
		&member.ID, &member.UserGroupID, &member.UserID, &member.IsActive,
		&member.AddedAt, &member.AddedBy,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to add group member: %w", err)
	}

	return &member, nil
}

// RemoveGroupMember removes a user from a group
func (r *UserGroupsRepository) RemoveGroupMember(ctx context.Context, groupID, userID string) error {
	query := `
		UPDATE user_group_members
		SET is_active = FALSE
		WHERE user_group_id = $1 AND user_id = $2
	`

	result, err := r.db.ExecContext(ctx, query, groupID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove group member: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("group member not found: group=%s user=%s", groupID, userID)
	}

	return nil
}

// ListGroupMembers lists all members of a group
func (r *UserGroupsRepository) ListGroupMembers(ctx context.Context, groupID string) ([]UserGroupMember, error) {
	query := `
		SELECT
			ugm.id, ugm.user_group_id, ugm.user_id, ugm.is_active, ugm.added_at, ugm.added_by,
			u.email,
			u.first_name,
			u.last_name,
			CONCAT(u.first_name, ' ', u.last_name) AS full_name,
			ug.group_name
		FROM user_group_members ugm
		JOIN users u ON ugm.user_id = u.id
		JOIN user_groups ug ON ugm.user_group_id = ug.id
		WHERE ugm.user_group_id = $1 AND ugm.is_active = TRUE
		ORDER BY u.email
	`

	rows, err := r.db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to list group members: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var members []UserGroupMember
	for rows.Next() {
		var member UserGroupMember
		err := rows.Scan(
			&member.ID, &member.UserGroupID, &member.UserID, &member.IsActive,
			&member.AddedAt, &member.AddedBy, &member.UserEmail, &member.FirstName,
			&member.LastName, &member.FullName, &member.GroupName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group member: %w", err)
		}
		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating group members: %w", err)
	}

	return members, nil
}

// ListUserGroups gets all groups a user belongs to
func (r *UserGroupsRepository) ListUserGroupsForUser(ctx context.Context, userID string) ([]UserGroup, error) {
	query := `
		SELECT
			ug.id, ug.group_name, ug.description, ug.is_active, ug.created_at, ug.updated_at
		FROM user_groups ug
		JOIN user_group_members ugm ON ug.id = ugm.user_group_id
		WHERE ugm.user_id = $1 AND ugm.is_active = TRUE AND ug.is_active = TRUE
		ORDER BY ug.group_name
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list user groups for user: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var groups []UserGroup
	for rows.Next() {
		var group UserGroup
		err := rows.Scan(
			&group.ID, &group.GroupName, &group.Description, &group.IsActive,
			&group.CreatedAt, &group.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user group: %w", err)
		}
		groups = append(groups, group)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating user groups: %w", err)
	}

	return groups, nil
}

// GrantGroupNetworkAccess grants network access to a group
func (r *UserGroupsRepository) GrantGroupNetworkAccess(ctx context.Context, groupID, networkID, accessType string, createdBy *string) (*GroupNetworkAccess, error) {
	// Validate access type
	validAccessTypes := []string{"full", "ssh_only", "web_only", "rdp_only", "custom"}
	if !repository.Contains(validAccessTypes, accessType) {
		return nil, fmt.Errorf("invalid access_type: %s", accessType)
	}

	query := `
		INSERT INTO group_network_access (
			user_group_id, network_id, access_type, is_active, priority,
			created_at, updated_at, created_by, updated_by
		) VALUES (
			$1, $2, $3, TRUE, 100, NOW(), NOW(), $4, $4
		)
		ON CONFLICT (user_group_id, network_id) DO UPDATE SET
			access_type = EXCLUDED.access_type,
			updated_at = NOW(),
			updated_by = EXCLUDED.updated_by,
			is_active = TRUE
		RETURNING id, user_group_id, network_id, access_type, allowed_protocols, allowed_ports, denied_ports,
			is_active, priority, starts_at, expires_at, created_at, updated_at, created_by, updated_by
	`

	var access GroupNetworkAccess
	var allowedProtocols, deniedPorts pq.StringArray
	var allowedPorts pq.Int64Array

	err := r.db.QueryRowContext(ctx, query, groupID, networkID, accessType, createdBy).Scan(
		&access.ID, &access.UserGroupID, &access.NetworkID, &access.AccessType,
		&allowedProtocols, &allowedPorts, &deniedPorts,
		&access.IsActive, &access.Priority, &access.StartsAt, &access.ExpiresAt,
		&access.CreatedAt, &access.UpdatedAt, &access.CreatedBy, &access.UpdatedBy,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to grant group network access: %w", err)
	}

	// Convert pq arrays to Go slices
	access.AllowedProtocols = []string(allowedProtocols)
	access.AllowedPorts = repository.Int64ArrayToIntArray(allowedPorts)
	access.DeniedPorts = repository.StringArrayToIntArray(deniedPorts)

	return &access, nil
}

// RevokeGroupNetworkAccess revokes group access to a network
func (r *UserGroupsRepository) RevokeGroupNetworkAccess(ctx context.Context, groupID, networkID string) error {
	query := `
		UPDATE group_network_access
		SET is_active = FALSE, updated_at = NOW()
		WHERE user_group_id = $1 AND network_id = $2
	`

	result, err := r.db.ExecContext(ctx, query, groupID, networkID)
	if err != nil {
		return fmt.Errorf("failed to revoke group network access: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("group network access not found: group=%s network=%s", groupID, networkID)
	}

	return nil
}

// ListGroupNetworkAccess lists all network access grants for a group
func (r *UserGroupsRepository) ListGroupNetworkAccess(ctx context.Context, groupID string) ([]GroupNetworkAccess, error) {
	query := `
		SELECT
			gna.id, gna.user_group_id, gna.network_id, gna.access_type,
			gna.allowed_protocols, gna.allowed_ports, gna.denied_ports,
			gna.is_active, gna.priority, gna.starts_at, gna.expires_at,
			gna.created_at, gna.updated_at,
			ug.group_name, n.network_name, n.network_cidr
		FROM group_network_access gna
		JOIN user_groups ug ON gna.user_group_id = ug.id
		JOIN networks n ON gna.network_id = n.id
		WHERE gna.user_group_id = $1
		  AND gna.is_active = TRUE
		  AND (gna.starts_at IS NULL OR gna.starts_at <= NOW())
		  AND (gna.expires_at IS NULL OR gna.expires_at > NOW())
		ORDER BY n.network_name
	`

	rows, err := r.db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to list group network access: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var accessList []GroupNetworkAccess
	for rows.Next() {
		var access GroupNetworkAccess
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array

		err := rows.Scan(
			&access.ID, &access.UserGroupID, &access.NetworkID, &access.AccessType,
			&allowedProtocols, &allowedPorts, &deniedPorts,
			&access.IsActive, &access.Priority, &access.StartsAt, &access.ExpiresAt,
			&access.CreatedAt, &access.UpdatedAt,
			&access.GroupName, &access.NetworkName, &access.NetworkCIDR,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group network access: %w", err)
		}

		// Convert pq arrays to Go slices
		access.AllowedProtocols = []string(allowedProtocols)
		access.AllowedPorts = repository.Int64ArrayToIntArray(allowedPorts)
		access.DeniedPorts = repository.StringArrayToIntArray(deniedPorts)

		accessList = append(accessList, access)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating group network access: %w", err)
	}

	return accessList, nil
}

// GetUserCombinedNetworkAccess uses the PostgreSQL function to get combined access (direct + group)
func (r *UserGroupsRepository) GetUserCombinedNetworkAccess(ctx context.Context, userID string) ([]UserNetworkAccess, error) {
	query := `SELECT * FROM get_user_network_access_combined($1)`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get combined network access: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var accessList []UserNetworkAccess
	for rows.Next() {
		var access UserNetworkAccess
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array
		var sourceType string
		var sourceID *string

		err := rows.Scan(
			&access.NetworkID, &access.NetworkName, &access.NetworkCIDR,
			&access.AccessType, &allowedProtocols, &allowedPorts, &deniedPorts,
			&access.ExpiresAt, &access.Priority, &sourceType, &sourceID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan combined network access: %w", err)
		}

		// Convert pq arrays to Go slices
		access.AllowedProtocols = []string(allowedProtocols)
		access.AllowedPorts = repository.Int64ArrayToIntArray(allowedPorts)
		access.DeniedPorts = repository.StringArrayToIntArray(deniedPorts)

		accessList = append(accessList, access)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating combined network access: %w", err)
	}

	return accessList, nil
}

// ListAllGroupNetworkAccess lists ALL group network access grants across all groups
func (r *UserGroupsRepository) ListAllGroupNetworkAccess(ctx context.Context) ([]GroupNetworkAccess, error) {
	query := `
		SELECT
			gna.id, gna.user_group_id, gna.network_id, gna.access_type,
			gna.allowed_protocols, gna.allowed_ports, gna.denied_ports,
			gna.is_active, gna.priority, gna.starts_at, gna.expires_at,
			gna.created_at, gna.updated_at, gna.created_by, gna.updated_by,
			ug.group_name,
			n.network_name,
			n.network_cidr
		FROM group_network_access gna
		LEFT JOIN user_groups ug ON gna.user_group_id = ug.id
		LEFT JOIN networks n ON gna.network_id = n.id
		WHERE gna.is_active = TRUE
		ORDER BY gna.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query all group network access: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var accessList []GroupNetworkAccess
	for rows.Next() {
		var access GroupNetworkAccess
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array

		err := rows.Scan(
			&access.ID, &access.UserGroupID, &access.NetworkID, &access.AccessType,
			&allowedProtocols, &allowedPorts, &deniedPorts,
			&access.IsActive, &access.Priority, &access.StartsAt, &access.ExpiresAt,
			&access.CreatedAt, &access.UpdatedAt, &access.CreatedBy, &access.UpdatedBy,
			&access.GroupName,
			&access.NetworkName,
			&access.NetworkCIDR,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group network access: %w", err)
		}

		// Convert pq arrays to Go slices
		access.AllowedProtocols = []string(allowedProtocols)
		access.AllowedPorts = repository.Int64ArrayToIntArray(allowedPorts)
		access.DeniedPorts = repository.StringArrayToIntArray(deniedPorts)

		accessList = append(accessList, access)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating all group network access: %w", err)
	}

	return accessList, nil
}

// IsUserInGroup checks if a user is a member of a specific group
func (r *UserGroupsRepository) IsUserInGroup(ctx context.Context, userID string, groupID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM user_group_members WHERE user_id = $1 AND user_group_id = $2)`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, userID, groupID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check group membership: %w", err)
	}

	return exists, nil
}
