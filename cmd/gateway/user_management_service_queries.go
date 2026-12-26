package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// GetUsers retrieves users with pagination and filtering
func (s *UserManagementService) GetUsers(ctx context.Context, params UserQueryParams) (*UserListResponse, error) {
	// Map frontend column names to database column names
	columnMapping := map[string]string{
		"name":          "first_name",
		"email":         "email",
		"role":          "role",
		"last_login_at": "last_login_at",
		"created_at":    "created_at",
	}

	// Check if we need to map the column name
	if mappedColumn, exists := columnMapping[params.SortBy]; exists {
		params.SortBy = mappedColumn
	}

	// Validate sort column to prevent SQL injection
	validSortColumns := map[string]bool{
		"email": true, "first_name": true, "last_name": true,
		"role": true, "created_at": true, "last_login_at": true,
		"login_count": true,
	}
	if !validSortColumns[params.SortBy] {
		params.SortBy = "created_at"
	}

	// Normalize sort order
	switch params.SortOrder {
	case "asc":
		params.SortOrder = "ASC"
	default:
		params.SortOrder = "DESC"
	}

	// Build query
	query := `
		SELECT
			u.id, u.email, u.first_name, u.last_name, u.role,
			u.is_active, u.is_verified, u.mfa_enabled,
			u.created_at, u.updated_at, u.last_login_at, u.login_count,
			u.avatar, u.mime_type,
			COALESCE(u.ldap_source, false) as ldap_source,
			COALESCE(u.ldap_dn, '') as ldap_dn,
			COALESCE(u.role_override, false) as role_override,
			(SELECT COUNT(*) FROM user_passkeys WHERE user_id = u.id) > 0 as passkeys_enabled,
			(SELECT COUNT(*) FROM user_oauth_accounts WHERE user_id = u.id AND account_status = 'active') > 0 as oauth_enabled,
			(SELECT COUNT(*) FROM user_sessions WHERE user_id = u.id AND expires_at > NOW() AND revoked = false) as session_count,
			(
				CASE WHEN EXISTS (
					SELECT 1 FROM user_sessions WHERE user_id = u.id AND expires_at > NOW() AND revoked = false
					UNION
					SELECT 1 FROM auth_audit_log
					WHERE user_id = u.id AND action = 'login'
					AND success = true
					AND created_at > NOW() - INTERVAL '72 hours'
				) THEN true ELSE false END
			) as is_online
		FROM users u
		WHERE 1=1
	`

	var args []interface{}
	argCount := 0

	// Add search filter
	if params.SearchTerm != "" {
		argCount++
		query += fmt.Sprintf(` AND (
			LOWER(u.email) LIKE LOWER($%d) OR
			LOWER(u.first_name) LIKE LOWER($%d) OR
			LOWER(u.last_name) LIKE LOWER($%d) OR
			LOWER(CONCAT_WS(' ', u.first_name, u.last_name)) LIKE LOWER($%d)
		)`, argCount, argCount, argCount, argCount)
		args = append(args, "%"+params.SearchTerm+"%")
	}

	// Add role filter
	if params.RoleFilter != "" {
		argCount++
		query += fmt.Sprintf(` AND u.role = $%d`, argCount)
		args = append(args, params.RoleFilter)
	}

	// Add active filter
	if params.ActiveFilter == "true" {
		query += ` AND u.is_active = true`
	} else if params.ActiveFilter == "false" {
		query += ` AND u.is_active = false`
	}

	// Add sorting
	if params.SortOrder != "ASC" && params.SortOrder != "DESC" {
		params.SortOrder = "DESC"
	}
	query += fmt.Sprintf(` ORDER BY u.%s %s`, params.SortBy, params.SortOrder)

	// Add pagination
	offset := (params.Page - 1) * params.PageSize
	// #nosec G202 -- only integer values are interpolated via %d; an int cannot carry SQL injection
	query += fmt.Sprintf(` LIMIT %d OFFSET %d`, params.PageSize, offset)

	// Execute query
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var users []UserDetails
	for rows.Next() {
		var user UserDetails
		var firstName, lastName, avatar, mimeType, email sql.NullString

		err := rows.Scan(
			&user.ID, &email, &firstName, &lastName, &user.Role,
			&user.IsActive, &user.IsVerified, &user.MFAEnabled,
			&user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt, &user.LoginCount,
			&avatar, &mimeType,
			&user.LDAPSource, &user.LDAPDN, &user.RoleOverride,
			&user.PasskeysEnabled, &user.OAuthEnabled, &user.SessionCount, &user.IsOnline,
		)
		if err != nil {
			logger.Error("Failed to scan user row: %v", err)
			continue
		}

		user.Email = email.String
		user.FirstName = firstName.String
		user.LastName = lastName.String
		user.FullName = strings.TrimSpace(user.FirstName + " " + user.LastName)
		user.Avatar = avatar.String
		user.MimeType = mimeType.String
		user.IsOnline = user.SessionCount > 0

		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}

	// Load OAuth provider information for each user
	for i := range users {
		oauthProviders, err := s.loadOAuthProvidersForUser(ctx, users[i].ID)
		if err != nil {
			logger.Error("Failed to load OAuth providers for user %s: %v", users[i].ID, err)
			users[i].OAuthProviders = []OAuthProviderInfo{}
		} else {
			users[i].OAuthProviders = oauthProviders
		}
	}

	// Get total count
	totalCount, err := s.getUsersCount(ctx, params.SearchTerm, params.RoleFilter)
	if err != nil {
		logger.Error("Failed to get user count: %v", err)
		totalCount = len(users)
	}

	return &UserListResponse{
		Users:      users,
		TotalCount: totalCount,
		Page:       params.Page,
		PageSize:   params.PageSize,
	}, nil
}

// GetUser retrieves a single user by ID
func (s *UserManagementService) GetUser(ctx context.Context, userID string) (*UserDetails, error) {
	query := `
		SELECT
			u.id, u.email, u.first_name, u.last_name, u.role,
			u.is_active, u.is_verified, u.mfa_enabled,
			u.created_at, u.updated_at, u.last_login_at, u.login_count,
			u.avatar, u.mime_type,
			(SELECT COUNT(*) FROM user_passkeys WHERE user_id = u.id) > 0 as passkeys_enabled,
			(SELECT COUNT(*) FROM user_sessions WHERE user_id = u.id AND expires_at > NOW()) as session_count
		FROM users u
		WHERE u.id = $1
	`

	var user UserDetails
	var firstName, lastName, avatar, mimeType sql.NullString

	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID, &user.Email, &firstName, &lastName, &user.Role,
		&user.IsActive, &user.IsVerified, &user.MFAEnabled,
		&user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt, &user.LoginCount,
		&avatar, &mimeType,
		&user.PasskeysEnabled, &user.SessionCount,
	)

	if err != nil {
		return nil, err
	}

	user.FirstName = firstName.String
	user.LastName = lastName.String
	user.FullName = strings.TrimSpace(user.FirstName + " " + user.LastName)
	user.Avatar = avatar.String
	user.MimeType = mimeType.String
	user.IsOnline = user.SessionCount > 0

	return &user, nil
}

// GetUserStats returns user statistics
func (s *UserManagementService) GetUserStats(ctx context.Context) (*UserStatsResponse, error) {
	stats := &UserStatsResponse{
		UsersByRole: make(map[string]int),
	}

	// Total users
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&stats.TotalUsers)
	if err != nil {
		logger.Error("Failed to get total users: %v", err)
	}

	// Active users
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE is_active = true`).Scan(&stats.ActiveUsers)
	if err != nil {
		logger.Error("Failed to get active users: %v", err)
	}

	// Online users (have active sessions OR recent login activity within 72 hours)
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT user_id) FROM (
			SELECT user_id FROM user_sessions WHERE expires_at > NOW()
			UNION
			SELECT user_id FROM auth_audit_log
			WHERE action = 'login'
			AND success = true
			AND created_at > NOW() - INTERVAL '72 hours'
		) as online_user_ids
	`).Scan(&stats.OnlineUsers)
	if err != nil {
		logger.Error("Failed to get online users: %v", err)
	}

	// Users by role
	rows, err := s.db.QueryContext(ctx, `SELECT role, COUNT(*) FROM users GROUP BY role`)
	if err == nil {
		defer func() {
			_ = rows.Close()
		}()
		for rows.Next() {
			var role string
			var count int
			if err := rows.Scan(&role, &count); err == nil {
				stats.UsersByRole[role] = count
			}
		}
	}
	logIncompleteRead("the users by role", rows, err)

	// MFA enabled users
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE mfa_enabled = true`).Scan(&stats.MFAEnabledUsers)
	if err != nil {
		logger.Error("Failed to get MFA users: %v", err)
	}

	// Users with passkeys
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT user_id) FROM user_passkeys`).Scan(&stats.PasskeyUsers)
	if err != nil {
		logger.Error("Failed to get passkey users: %v", err)
	}

	// Recent signups (last 7 days)
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE created_at > NOW() - INTERVAL '7 days'`).Scan(&stats.RecentSignups)
	if err != nil {
		logger.Error("Failed to get recent signups: %v", err)
	}

	// Unverified users
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE is_verified = false`).Scan(&stats.UnverifiedUsers)
	if err != nil {
		logger.Error("Failed to get unverified users: %v", err)
	}

	return stats, nil
}

// Private helper methods

func (s *UserManagementService) getUsersCount(ctx context.Context, searchTerm, roleFilter string) (int, error) {
	countQuery := `SELECT COUNT(*) FROM users u WHERE 1=1`
	var countArgs []interface{}

	if searchTerm != "" {
		countQuery += ` AND (
			LOWER(u.email) LIKE LOWER($1) OR
			LOWER(u.first_name) LIKE LOWER($1) OR
			LOWER(u.last_name) LIKE LOWER($1) OR
			LOWER(CONCAT_WS(' ', u.first_name, u.last_name)) LIKE LOWER($1)
		)`
		countArgs = append(countArgs, "%"+searchTerm+"%")
	}

	if roleFilter != "" {
		if searchTerm != "" {
			countQuery += ` AND u.role = $2`
		} else {
			countQuery += ` AND u.role = $1`
		}
		countArgs = append(countArgs, roleFilter)
	}

	var totalCount int
	err := s.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&totalCount)
	return totalCount, err
}

func (s *UserManagementService) loadOAuthProvidersForUser(ctx context.Context, userID string) ([]OAuthProviderInfo, error) {
	query := `
		SELECT p.name, p.provider_type, p.icon_url, uoa.linked_at
		FROM user_oauth_accounts uoa
		JOIN oauth_providers p ON uoa.provider_id = p.id
		WHERE uoa.user_id = $1 AND uoa.account_status = 'active'
		ORDER BY uoa.linked_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query OAuth providers: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var providers []OAuthProviderInfo
	for rows.Next() {
		var provider OAuthProviderInfo
		var iconURL sql.NullString
		var linkedAt time.Time

		err := rows.Scan(&provider.Name, &provider.ProviderType, &iconURL, &linkedAt)
		if err != nil {
			logger.Error("Failed to scan OAuth provider row: %v", err)
			continue
		}

		provider.IconURL = iconURL.String
		provider.LinkedAt = linkedAt.Format("2006-01-02")

		providers = append(providers, provider)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query OAuth providers: %w", err)
	}

	return providers, nil
}
