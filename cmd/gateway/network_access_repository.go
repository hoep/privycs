package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/lib/pq"
)

// NetworkAccessRepository handles data plane network access control operations
type NetworkAccessRepository struct {
	db *sql.DB
}

// NewNetworkAccessRepository creates a new network access repository
func NewNetworkAccessRepository(db *sql.DB) *NetworkAccessRepository {
	return &NetworkAccessRepository{
		db: db,
	}
}

// UserNetworkAccess represents a user's access grant to a network
type UserNetworkAccess struct {
	ID               string     `json:"id"`
	UserID           string     `json:"user_id"`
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
	UserEmail   string `json:"user_email,omitempty"`
	NetworkName string `json:"network_name,omitempty"`
	NetworkCIDR string `json:"network_cidr,omitempty"`
}

// GrantNetworkAccessRequest represents a request to grant network access
type GrantNetworkAccessRequest struct {
	UserID           string
	NetworkID        string
	AccessType       string
	AllowedProtocols []string
	AllowedPorts     []int
	DeniedPorts      []int
	Priority         int
	StartsAt         *time.Time
	ExpiresAt        *time.Time
	CreatedBy        *string
}

// GrantNetworkAccess grants a user access to a network or updates existing grant
func (r *NetworkAccessRepository) GrantNetworkAccess(ctx context.Context, req *GrantNetworkAccessRequest) (*UserNetworkAccess, error) {
	// Validate access type
	validAccessTypes := []string{"full", "ssh_only", "web_only", "rdp_only", "custom"}
	if !contains(validAccessTypes, req.AccessType) {
		return nil, fmt.Errorf("invalid access_type: %s (must be one of: full, ssh_only, web_only, rdp_only, custom)", req.AccessType)
	}

	// Default priority if not provided
	if req.Priority == 0 {
		req.Priority = 100
	}

	query := `
		INSERT INTO user_network_access (
			user_id, network_id, access_type, allowed_protocols, allowed_ports, denied_ports,
			is_active, priority, starts_at, expires_at, created_at, updated_at, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, TRUE, $7, $8, $9, NOW(), NOW(), $10, $10
		)
		ON CONFLICT (user_id, network_id) DO UPDATE SET
			access_type = EXCLUDED.access_type,
			allowed_protocols = EXCLUDED.allowed_protocols,
			allowed_ports = EXCLUDED.allowed_ports,
			denied_ports = EXCLUDED.denied_ports,
			priority = EXCLUDED.priority,
			starts_at = EXCLUDED.starts_at,
			expires_at = EXCLUDED.expires_at,
			updated_at = NOW(),
			updated_by = EXCLUDED.updated_by,
			is_active = TRUE
		RETURNING id, user_id, network_id, access_type, allowed_protocols, allowed_ports, denied_ports,
			is_active, priority, starts_at, expires_at, created_at, updated_at, created_by, updated_by
	`

	var access UserNetworkAccess
	var allowedProtocols, deniedPorts pq.StringArray
	var allowedPorts pq.Int64Array

	err := r.db.QueryRowContext(
		ctx, query,
		req.UserID, req.NetworkID, req.AccessType,
		pq.Array(req.AllowedProtocols), pq.Array(req.AllowedPorts), pq.Array(req.DeniedPorts),
		req.Priority, req.StartsAt, req.ExpiresAt, req.CreatedBy,
	).Scan(
		&access.ID, &access.UserID, &access.NetworkID, &access.AccessType,
		&allowedProtocols, &allowedPorts, &deniedPorts,
		&access.IsActive, &access.Priority, &access.StartsAt, &access.ExpiresAt,
		&access.CreatedAt, &access.UpdatedAt, &access.CreatedBy, &access.UpdatedBy,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to grant network access: %w", err)
	}

	// Convert pq arrays to Go slices
	access.AllowedProtocols = []string(allowedProtocols)
	access.AllowedPorts = int64ArrayToIntArray(allowedPorts)
	access.DeniedPorts = stringArrayToIntArray(deniedPorts)

	return &access, nil
}

// RevokeNetworkAccess revokes a user's access to a network
func (r *NetworkAccessRepository) RevokeNetworkAccess(ctx context.Context, userID, networkID string) error {
	query := `
		UPDATE user_network_access
		SET is_active = FALSE, updated_at = NOW()
		WHERE user_id = $1 AND network_id = $2
	`

	result, err := r.db.ExecContext(ctx, query, userID, networkID)
	if err != nil {
		return fmt.Errorf("failed to revoke network access: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no active network access found for user %s on network %s", userID, networkID)
	}

	return nil
}

// ListUserNetworkAccess lists all active network access grants for a user
func (r *NetworkAccessRepository) ListUserNetworkAccess(ctx context.Context, userID string) ([]UserNetworkAccess, error) {
	query := `
		SELECT
			una.id, una.user_id, una.network_id, una.access_type,
			una.allowed_protocols, una.allowed_ports, una.denied_ports,
			una.is_active, una.priority, una.starts_at, una.expires_at,
			una.created_at, una.updated_at, una.created_by, una.updated_by,
			u.email, n.network_name, n.network_cidr
		FROM user_network_access una
		JOIN users u ON una.user_id = u.id
		JOIN networks n ON una.network_id = n.id
		WHERE una.user_id = $1
		  AND una.is_active = TRUE
		  AND (una.starts_at IS NULL OR una.starts_at <= NOW())
		  AND (una.expires_at IS NULL OR una.expires_at > NOW())
		ORDER BY n.network_name
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list user network access: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	var accessList []UserNetworkAccess
	for rows.Next() {
		var access UserNetworkAccess
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array

		err := rows.Scan(
			&access.ID, &access.UserID, &access.NetworkID, &access.AccessType,
			&allowedProtocols, &allowedPorts, &deniedPorts,
			&access.IsActive, &access.Priority, &access.StartsAt, &access.ExpiresAt,
			&access.CreatedAt, &access.UpdatedAt, &access.CreatedBy, &access.UpdatedBy,
			&access.UserEmail, &access.NetworkName, &access.NetworkCIDR,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user network access: %w", err)
		}

		// Convert pq arrays to Go slices
		access.AllowedProtocols = []string(allowedProtocols)
		access.AllowedPorts = int64ArrayToIntArray(allowedPorts)
		access.DeniedPorts = stringArrayToIntArray(deniedPorts)

		accessList = append(accessList, access)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating user network access: %w", err)
	}

	return accessList, nil
}

// CheckUserCanAccessNetwork checks if a user has active access to a network
func (r *NetworkAccessRepository) CheckUserCanAccessNetwork(ctx context.Context, userID, networkID string) (bool, *UserNetworkAccess, error) {
	query := `
		SELECT
			una.id, una.user_id, una.network_id, una.access_type,
			una.allowed_protocols, una.allowed_ports, una.denied_ports,
			una.is_active, una.priority, una.starts_at, una.expires_at,
			una.created_at, una.updated_at,
			n.network_name, n.network_cidr
		FROM user_network_access una
		JOIN networks n ON una.network_id = n.id
		WHERE una.user_id = $1
		  AND una.network_id = $2
		  AND una.is_active = TRUE
		  AND (una.starts_at IS NULL OR una.starts_at <= NOW())
		  AND (una.expires_at IS NULL OR una.expires_at > NOW())
	`

	var access UserNetworkAccess
	var allowedProtocols, deniedPorts pq.StringArray
	var allowedPorts pq.Int64Array

	err := r.db.QueryRowContext(ctx, query, userID, networkID).Scan(
		&access.ID, &access.UserID, &access.NetworkID, &access.AccessType,
		&allowedProtocols, &allowedPorts, &deniedPorts,
		&access.IsActive, &access.Priority, &access.StartsAt, &access.ExpiresAt,
		&access.CreatedAt, &access.UpdatedAt,
		&access.NetworkName, &access.NetworkCIDR,
	)

	if err == sql.ErrNoRows {
		return false, nil, nil
	}

	if err != nil {
		return false, nil, fmt.Errorf("failed to check user network access: %w", err)
	}

	// Convert pq arrays to Go slices
	access.AllowedProtocols = []string(allowedProtocols)
	access.AllowedPorts = int64ArrayToIntArray(allowedPorts)
	access.DeniedPorts = stringArrayToIntArray(deniedPorts)

	return true, &access, nil
}

// ListNetworkUsers lists all users with access to a specific network
func (r *NetworkAccessRepository) ListNetworkUsers(ctx context.Context, networkID string) ([]UserNetworkAccess, error) {
	query := `
		SELECT
			una.id, una.user_id, una.network_id, una.access_type,
			una.allowed_protocols, una.allowed_ports, una.denied_ports,
			una.is_active, una.priority, una.starts_at, una.expires_at,
			una.created_at, una.updated_at,
			u.email, n.network_name, n.network_cidr
		FROM user_network_access una
		JOIN users u ON una.user_id = u.id
		JOIN networks n ON una.network_id = n.id
		WHERE una.network_id = $1
		  AND una.is_active = TRUE
		  AND (una.starts_at IS NULL OR una.starts_at <= NOW())
		  AND (una.expires_at IS NULL OR una.expires_at > NOW())
		ORDER BY u.email
	`

	rows, err := r.db.QueryContext(ctx, query, networkID)
	if err != nil {
		return nil, fmt.Errorf("failed to list network users: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	var userList []UserNetworkAccess
	for rows.Next() {
		var access UserNetworkAccess
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array

		err := rows.Scan(
			&access.ID, &access.UserID, &access.NetworkID, &access.AccessType,
			&allowedProtocols, &allowedPorts, &deniedPorts,
			&access.IsActive, &access.Priority, &access.StartsAt, &access.ExpiresAt,
			&access.CreatedAt, &access.UpdatedAt,
			&access.UserEmail, &access.NetworkName, &access.NetworkCIDR,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan network user access: %w", err)
		}

		// Convert pq arrays to Go slices
		access.AllowedProtocols = []string(allowedProtocols)
		access.AllowedPorts = int64ArrayToIntArray(allowedPorts)
		access.DeniedPorts = stringArrayToIntArray(deniedPorts)

		userList = append(userList, access)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating network users: %w", err)
	}

	return userList, nil
}

// FindExpiredAccessGrants finds all expired access grants that are still marked active
func (r *NetworkAccessRepository) FindExpiredAccessGrants(ctx context.Context) ([]UserNetworkAccess, error) {
	query := `
		SELECT
			una.id, una.user_id, una.network_id, una.access_type,
			una.allowed_protocols, una.allowed_ports, una.denied_ports,
			una.is_active, una.priority, una.starts_at, una.expires_at,
			una.created_at, una.updated_at,
			u.email, n.network_name, n.network_cidr
		FROM user_network_access una
		JOIN users u ON una.user_id = u.id
		JOIN networks n ON una.network_id = n.id
		WHERE una.expires_at IS NOT NULL
		  AND una.expires_at <= NOW()
		  AND una.is_active = TRUE
		ORDER BY una.expires_at
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to find expired access grants: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	var expiredList []UserNetworkAccess
	for rows.Next() {
		var access UserNetworkAccess
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array

		err := rows.Scan(
			&access.ID, &access.UserID, &access.NetworkID, &access.AccessType,
			&allowedProtocols, &allowedPorts, &deniedPorts,
			&access.IsActive, &access.Priority, &access.StartsAt, &access.ExpiresAt,
			&access.CreatedAt, &access.UpdatedAt,
			&access.UserEmail, &access.NetworkName, &access.NetworkCIDR,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan expired access grant: %w", err)
		}

		// Convert pq arrays to Go slices
		access.AllowedProtocols = []string(allowedProtocols)
		access.AllowedPorts = int64ArrayToIntArray(allowedPorts)
		access.DeniedPorts = stringArrayToIntArray(deniedPorts)

		expiredList = append(expiredList, access)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating expired grants: %w", err)
	}

	return expiredList, nil
}

// BulkGrantAccess grants network access to multiple users simultaneously
func (r *NetworkAccessRepository) BulkGrantAccess(ctx context.Context, userIDs []string, networkID, accessType string, createdBy *string) error {
	// Validate access type
	validAccessTypes := []string{"full", "ssh_only", "web_only", "rdp_only", "custom"}
	if !contains(validAccessTypes, accessType) {
		return fmt.Errorf("invalid access_type: %s", accessType)
	}

	// Begin transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Printf("Warning: Failed to rollback transaction: %v", err)
		}
	}()

	query := `
		INSERT INTO user_network_access (
			user_id, network_id, access_type, is_active, priority,
			created_at, updated_at, created_by, updated_by
		) VALUES (
			$1, $2, $3, TRUE, 100, NOW(), NOW(), $4, $4
		)
		ON CONFLICT (user_id, network_id) DO UPDATE SET
			access_type = EXCLUDED.access_type,
			updated_at = NOW(),
			updated_by = EXCLUDED.updated_by,
			is_active = TRUE
	`

	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to prepare bulk grant statement: %w", err)
	}
	defer func() {
		if err := stmt.Close(); err != nil {
			log.Printf("Warning: Failed to close statement: %v", err)
		}
	}()

	for _, userID := range userIDs {
		_, err := stmt.ExecContext(ctx, userID, networkID, accessType, createdBy)
		if err != nil {
			return fmt.Errorf("failed to grant access for user %s: %w", userID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit bulk grant transaction: %w", err)
	}

	return nil
}

// DeactivateNetworkAccess marks a network access grant as inactive (used by cleanup jobs)
func (r *NetworkAccessRepository) DeactivateNetworkAccess(ctx context.Context, accessID string) error {
	query := `
		UPDATE user_network_access
		SET is_active = FALSE, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, accessID)
	if err != nil {
		return fmt.Errorf("failed to deactivate network access: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("network access grant %s not found", accessID)
	}

	return nil
}

// Helper functions

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func int64ArrayToIntArray(int64Arr pq.Int64Array) []int {
	intArr := make([]int, len(int64Arr))
	for i, v := range int64Arr {
		intArr[i] = int(v)
	}
	return intArr
}

func stringArrayToIntArray(strArr pq.StringArray) []int {
	intArr := make([]int, len(strArr))
	for i, v := range strArr {
		// Note: This assumes the string array contains valid integers
		// In production, add proper error handling
		if _, err := fmt.Sscanf(v, "%d", &intArr[i]); err != nil {
			log.Printf("Warning: Failed to parse parameter: %v", err)
		}
	}
	return intArr
}

// ListAllNetworkAccess lists all network access grants across all users
func (r *NetworkAccessRepository) ListAllNetworkAccess(ctx context.Context) ([]UserNetworkAccess, error) {
	query := `
		SELECT
			una.id, una.user_id, una.network_id, una.access_type,
			una.allowed_protocols, una.allowed_ports, una.denied_ports,
			una.is_active, una.priority, una.starts_at, una.expires_at,
			una.created_at, una.updated_at, una.created_by, una.updated_by,
			u.email as user_email,
			n.network_name as network_name,
			n.network_cidr as network_cidr
		FROM user_network_access una
		LEFT JOIN users u ON una.user_id = u.id
		LEFT JOIN networks n ON una.network_id = n.id
		WHERE una.is_active = TRUE
		ORDER BY una.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query network access: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	var grants []UserNetworkAccess
	for rows.Next() {
		var grant UserNetworkAccess
		var allowedProtocols, deniedPorts pq.StringArray
		var allowedPorts pq.Int64Array

		err := rows.Scan(
			&grant.ID, &grant.UserID, &grant.NetworkID, &grant.AccessType,
			&allowedProtocols, &allowedPorts, &deniedPorts,
			&grant.IsActive, &grant.Priority, &grant.StartsAt, &grant.ExpiresAt,
			&grant.CreatedAt, &grant.UpdatedAt, &grant.CreatedBy, &grant.UpdatedBy,
			&grant.UserEmail, &grant.NetworkName, &grant.NetworkCIDR,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan network access grant: %w", err)
		}

		// Convert arrays
		grant.AllowedProtocols = []string(allowedProtocols)
		grant.AllowedPorts = int64ArrayToIntArray(allowedPorts)
		grant.DeniedPorts = stringArrayToIntArray(deniedPorts)

		grants = append(grants, grant)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating network access grants: %w", err)
	}

	return grants, nil
}

// ListNetworks returns all active networks from the database
// Note: Uses the Network struct from routing_repository.go
func (r *NetworkAccessRepository) ListNetworks(ctx context.Context) ([]map[string]interface{}, error) {
	query := `
		SELECT
			id, network_name, network_cidr, network_type,
			location, description, tags, is_active,
			created_at, updated_at, vlan_id
		FROM networks
		WHERE is_active = true
		ORDER BY network_name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query networks: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	var networks []map[string]interface{}
	for rows.Next() {
		var id string
		var networkName, networkCIDR, networkType string
		var tags pq.StringArray
		var location, description sql.NullString
		var vlanID sql.NullInt64
		var isActive bool
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&id,
			&networkName,
			&networkCIDR,
			&networkType,
			&location,
			&description,
			&tags,
			&isActive,
			&createdAt,
			&updatedAt,
			&vlanID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan network: %w", err)
		}

		// Build network map
		network := map[string]interface{}{
			"id":           id,
			"name":         networkName, // Frontend expects 'name'
			"network_name": networkName,
			"cidr":         networkCIDR, // Frontend expects 'cidr'
			"network_cidr": networkCIDR,
			"type":         networkType, // Frontend expects 'type'
			"network_type": networkType,
			"is_active":    isActive,
			"created_at":   createdAt,
			"updated_at":   updatedAt,
		}

		// Add optional fields
		if location.Valid {
			network["location"] = location.String
		}
		if description.Valid {
			network["description"] = description.String
		}
		if vlanID.Valid {
			network["vlan_id"] = int(vlanID.Int64)
		}
		if len(tags) > 0 {
			network["tags"] = []string(tags)
		}

		networks = append(networks, network)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating networks: %w", err)
	}

	return networks, nil
}
