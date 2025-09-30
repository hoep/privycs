package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/lib/pq"
)

// UserManagementService handles all user management business logic and data operations
type UserManagementService struct {
	db         *sql.DB
	authManager *AuthManager
	jwtManager  *JWTManager
}

// NewUserManagementService creates a new user management service
func NewUserManagementService(db *sql.DB, authManager *AuthManager, jwtManager *JWTManager) *UserManagementService {
	return &UserManagementService{
		db:          db,
		authManager: authManager,
		jwtManager:  jwtManager,
	}
}

// GetUsers retrieves users with pagination and filtering
func (s *UserManagementService) GetUsers(params UserQueryParams) (*UserListResponse, error) {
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
	if params.SortOrder == "asc" {
		params.SortOrder = "ASC"
	} else if params.SortOrder == "desc" {
		params.SortOrder = "DESC"
	} else {
		params.SortOrder = "DESC"
	}

	// Build query
	query := `
		SELECT
			u.id, u.email, u.first_name, u.last_name, u.role,
			u.is_active, u.is_verified, u.mfa_enabled,
			u.created_at, u.updated_at, u.last_login_at, u.login_count,
			u.avatar, u.mime_type,
			(SELECT COUNT(*) FROM user_passkeys WHERE user_id = u.id) > 0 as passkeys_enabled,
			(SELECT COUNT(*) FROM user_oauth_accounts WHERE user_id = u.id AND account_status = 'active') > 0 as oauth_enabled,
			(SELECT COUNT(*) FROM user_sessions WHERE user_id = u.id AND expires_at > NOW()) as session_count,
			(
				CASE WHEN EXISTS (
					SELECT 1 FROM user_sessions WHERE user_id = u.id AND expires_at > NOW()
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
			LOWER(u.last_name) LIKE LOWER($%d)
		)`, argCount, argCount, argCount)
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
	query += fmt.Sprintf(` LIMIT %d OFFSET %d`, params.PageSize, offset)

	// Execute query
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	var users []UserDetails
	for rows.Next() {
		var user UserDetails
		var firstName, lastName, avatar, mimeType, email sql.NullString

		err := rows.Scan(
			&user.ID, &email, &firstName, &lastName, &user.Role,
			&user.IsActive, &user.IsVerified, &user.MFAEnabled,
			&user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt, &user.LoginCount,
			&avatar, &mimeType,
			&user.PasskeysEnabled, &user.OAuthEnabled, &user.SessionCount, &user.IsOnline,
		)
		if err != nil {
			log.Printf("ERROR: Failed to scan user row: %v", err)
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

	// Load OAuth provider information for each user
	for i := range users {
		oauthProviders, err := s.loadOAuthProvidersForUser(users[i].ID)
		if err != nil {
			log.Printf("ERROR: Failed to load OAuth providers for user %s: %v", users[i].ID, err)
			users[i].OAuthProviders = []OAuthProviderInfo{}
		} else {
			users[i].OAuthProviders = oauthProviders
		}
	}

	// Get total count
	totalCount, err := s.getUsersCount(params.SearchTerm, params.RoleFilter)
	if err != nil {
		log.Printf("ERROR: Failed to get user count: %v", err)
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
func (s *UserManagementService) GetUser(userID string) (*UserDetails, error) {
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

	err := s.db.QueryRow(query, userID).Scan(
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

// UpdateUser updates user details
func (s *UserManagementService) UpdateUser(userID string, req UserUpdateRequest) error {
	// Build update query dynamically
	updates := []string{"updated_at = NOW()"}
	args := []interface{}{}
	argCount := 1

	if req.FirstName != "" {
		updates = append(updates, fmt.Sprintf("first_name = $%d", argCount))
		args = append(args, req.FirstName)
		argCount++
	}

	if req.LastName != "" {
		updates = append(updates, fmt.Sprintf("last_name = $%d", argCount))
		args = append(args, req.LastName)
		argCount++
	}

	if req.Email != "" {
		updates = append(updates, fmt.Sprintf("email = $%d", argCount))
		args = append(args, req.Email)
		argCount++
	}

	if req.Role != "" {
		// Validate role
		if !s.isValidRole(req.Role) {
			return fmt.Errorf("invalid role: %s", req.Role)
		}
		updates = append(updates, fmt.Sprintf("role = $%d", argCount))
		args = append(args, req.Role)
		argCount++
	}

	if req.IsActive != nil {
		updates = append(updates, fmt.Sprintf("is_active = $%d", argCount))
		args = append(args, *req.IsActive)
		argCount++
	}

	args = append(args, userID)
	query := fmt.Sprintf(`UPDATE users SET %s WHERE id = $%d`, strings.Join(updates, ", "), argCount)

	_, err := s.db.Exec(query, args...)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return fmt.Errorf("email already exists")
		}
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// UpdateUserRole updates a user's role with validation
func (s *UserManagementService) UpdateUserRole(userID, role, currentUserID string) error {
	if !s.isValidRole(role) {
		return fmt.Errorf("invalid role: %s", role)
	}

	if currentUserID == userID && role != "admin" {
		return fmt.Errorf("cannot remove admin role from yourself")
	}

	query := `UPDATE users SET role = $1, updated_at = NOW() WHERE id = $2`
	result, err := s.db.Exec(query, role, userID)
	if err != nil {
		return fmt.Errorf("failed to update user role: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// ToggleUserActive toggles a user's active status
func (s *UserManagementService) ToggleUserActive(userID, currentUserID string) (bool, error) {
	if currentUserID == userID {
		return false, fmt.Errorf("cannot deactivate your own account")
	}

	query := `UPDATE users SET is_active = NOT is_active, updated_at = NOW() WHERE id = $1 RETURNING is_active`

	var newStatus bool
	err := s.db.QueryRow(query, userID).Scan(&newStatus)
	if err != nil {
		return false, err
	}

	// If deactivating, invalidate all user sessions
	if !newStatus {
		s.jwtManager.InvalidateUserSessions(userID, "Account deactivated")
	}

	return newStatus, nil
}

// DeleteUser deletes a user account
func (s *UserManagementService) DeleteUser(userID, currentUserID string) error {
	if currentUserID == userID {
		return fmt.Errorf("cannot delete your own account")
	}

	// Start transaction
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Invalidate all user sessions first
	s.jwtManager.InvalidateUserSessions(userID, "Account deleted")

	// Delete user (cascades to related tables)
	query := `DELETE FROM users WHERE id = $1`
	result, err := tx.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// CreateUser creates a new user account
func (s *UserManagementService) CreateUser(req UserCreateRequest) (*UserDetails, error) {
	// Validate required fields
	if req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		return nil, fmt.Errorf("missing required fields: email, password, first_name, last_name")
	}

	// Set default role if not provided
	if req.Role == "" {
		req.Role = "user"
	}

	// Validate role
	if !s.isValidRole(req.Role) {
		return nil, fmt.Errorf("invalid role: %s", req.Role)
	}

	// Check if email already exists
	var existingCount int
	err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE email = $1", req.Email).Scan(&existingCount)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if existingCount > 0 {
		return nil, fmt.Errorf("user with this email already exists")
	}

	// Hash password using auth service
	hashedPassword, err := s.authManager.GetAuthService().HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to process password: %w", err)
	}

	// Generate user ID
	userID := s.generateUserID(req.FirstName, req.LastName)

	// Insert new user
	query := `
		INSERT INTO users (
			id, email, password_hash, role, first_name, last_name,
			is_active, mfa_enabled, totp_enabled, passkey_enabled,
			failed_attempts, password_changed_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, true, false, false, false, 0,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`

	_, err = s.db.Exec(query, userID, req.Email, hashedPassword, req.Role, req.FirstName, req.LastName)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Create default user settings with 5 minute session timeout for new users
	settingsQuery := `
		INSERT INTO user_settings (user_id, session_timeout)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO NOTHING
	`
	_, err = s.db.Exec(settingsQuery, userID, 5)
	if err != nil {
		log.Printf("Warning: Failed to create default settings for new user %s: %v", userID, err)
	}

	// Return created user details
	return &UserDetails{
		ID:        userID,
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      req.Role,
		IsActive:  true,
		CreatedAt: time.Now(),
	}, nil
}

// GetUserStats returns user statistics
func (s *UserManagementService) GetUserStats() (*UserStatsResponse, error) {
	stats := &UserStatsResponse{
		UsersByRole: make(map[string]int),
	}

	// Total users
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&stats.TotalUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get total users: %v", err)
	}

	// Active users
	err = s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE is_active = true`).Scan(&stats.ActiveUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get active users: %v", err)
	}

	// Online users (have active sessions OR recent login activity within 72 hours)
	err = s.db.QueryRow(`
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
		log.Printf("ERROR: Failed to get online users: %v", err)
	}

	// Users by role
	rows, err := s.db.Query(`SELECT role, COUNT(*) FROM users GROUP BY role`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var role string
			var count int
			if err := rows.Scan(&role, &count); err == nil {
				stats.UsersByRole[role] = count
			}
		}
	}

	// MFA enabled users
	err = s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE mfa_enabled = true`).Scan(&stats.MFAEnabledUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get MFA users: %v", err)
	}

	// Users with passkeys
	err = s.db.QueryRow(`SELECT COUNT(DISTINCT user_id) FROM user_passkeys`).Scan(&stats.PasskeyUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get passkey users: %v", err)
	}

	// Recent signups (last 7 days)
	err = s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE created_at > NOW() - INTERVAL '7 days'`).Scan(&stats.RecentSignups)
	if err != nil {
		log.Printf("ERROR: Failed to get recent signups: %v", err)
	}

	// Unverified users
	err = s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE is_verified = false`).Scan(&stats.UnverifiedUsers)
	if err != nil {
		log.Printf("ERROR: Failed to get unverified users: %v", err)
	}

	return stats, nil
}

// LogAuditEvent logs an audit event
func (s *UserManagementService) LogAuditEvent(userID, eventType, details string) {
	query := `
		INSERT INTO auth_audit_log (user_id, event_type, details, ip_address, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`
	_, err := s.db.Exec(query, userID, eventType, details, "", "System")
	if err != nil {
		log.Printf("WARNING: Failed to log audit event: %v", err)
	}
}

// Private helper methods

func (s *UserManagementService) getUsersCount(searchTerm, roleFilter string) (int, error) {
	countQuery := `SELECT COUNT(*) FROM users u WHERE 1=1`
	var countArgs []interface{}

	if searchTerm != "" {
		countQuery += ` AND (
			LOWER(u.email) LIKE LOWER($1) OR
			LOWER(u.first_name) LIKE LOWER($1) OR
			LOWER(u.last_name) LIKE LOWER($1)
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
	err := s.db.QueryRow(countQuery, countArgs...).Scan(&totalCount)
	return totalCount, err
}

func (s *UserManagementService) loadOAuthProvidersForUser(userID string) ([]OAuthProviderInfo, error) {
	query := `
		SELECT p.name, p.provider_type, p.icon_url, uoa.linked_at
		FROM user_oauth_accounts uoa
		JOIN oauth_providers p ON uoa.provider_id = p.id
		WHERE uoa.user_id = $1 AND uoa.account_status = 'active'
		ORDER BY uoa.linked_at DESC
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query OAuth providers: %w", err)
	}
	defer rows.Close()

	var providers []OAuthProviderInfo
	for rows.Next() {
		var provider OAuthProviderInfo
		var iconURL sql.NullString
		var linkedAt time.Time

		err := rows.Scan(&provider.Name, &provider.ProviderType, &iconURL, &linkedAt)
		if err != nil {
			log.Printf("ERROR: Failed to scan OAuth provider row: %v", err)
			continue
		}

		provider.IconURL = iconURL.String
		provider.LinkedAt = linkedAt.Format("2006-01-02")

		providers = append(providers, provider)
	}

	return providers, nil
}

func (s *UserManagementService) isValidRole(role string) bool {
	validRoles := map[string]bool{"admin": true, "manager": true, "user": true, "viewer": true}
	return validRoles[role]
}

func (s *UserManagementService) generateUserID(firstName, lastName string) string {
	userID := strings.ToLower(strings.ReplaceAll(firstName+"_"+lastName, " ", "_"))
	originalID := userID
	counter := 1

	for {
		var count int
		err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE id = $1", userID).Scan(&count)
		if err != nil {
			log.Printf("ERROR: Failed to check existing user ID: %v", err)
			break
		}
		if count == 0 {
			break
		}
		counter++
		userID = fmt.Sprintf("%s_%d", originalID, counter)
	}

	return userID
}