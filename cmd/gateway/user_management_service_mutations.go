package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// UpdateUser updates user details
func (s *UserManagementService) UpdateUser(ctx context.Context, userID string, req UserUpdateRequest) error {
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

	roleChanged := false
	if req.Role != "" {
		// Validate role
		if !s.isValidRole(req.Role) {
			return fmt.Errorf("invalid role: %s", req.Role)
		}
		// The edit form always sends the role; only a real change counts.
		var currentRole string
		if err := s.db.QueryRowContext(ctx, `SELECT role FROM users WHERE id = $1`, userID).Scan(&currentRole); err != nil {
			if err == sql.ErrNoRows {
				return sql.ErrNoRows
			}
			return fmt.Errorf("failed to read user role: %w", err)
		}
		roleChanged = currentRole != req.Role
		if roleChanged {
			// As on PUT /users/{id}/role: an admin-set role survives LDAP sync.
			updates = append(updates, fmt.Sprintf("role = $%d", argCount), "role_override = true")
			args = append(args, req.Role)
			argCount++
		}
	}

	if req.IsActive != nil {
		updates = append(updates, fmt.Sprintf("is_active = $%d", argCount))
		args = append(args, *req.IsActive)
		argCount++
	}

	args = append(args, userID)
	// SQL Injection Prevention: Field names are programmatically generated (not from user input),
	// all actual values are passed as parameterized queries ($1, $2, etc)
	query := fmt.Sprintf(`UPDATE users SET %s WHERE id = $%d`, strings.Join(updates, ", "), argCount) // #nosec G201 -- field names are programmatically generated, values are parameterized

	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return fmt.Errorf("email already exists")
		}
		return fmt.Errorf("failed to update user: %w", err)
	}

	if roleChanged || (req.IsActive != nil && !*req.IsActive) {
		s.revokeUserSessions(ctx, userID, "account role or status changed")
	}
	return nil
}

// revokeUserSessions ends every session of a user whose role or status
// changed. Admin rights are read from the session's JWT, so without this a
// demoted or deactivated user keeps their old rights until the token expires.
// API keys need nothing here: they read the live role and is_active.
func (s *UserManagementService) revokeUserSessions(ctx context.Context, userID, reason string) {
	if s.authManager == nil || s.authManager.GetAuthService() == nil {
		return
	}
	if err := s.authManager.GetAuthService().RevokeAllUserSessions(ctx, userID); err != nil {
		logger.Warning("Sessions of user %s could not be revoked (%s): %v", userID, reason, err)
	}
}

// UpdateUserRole updates a user's role with validation
func (s *UserManagementService) UpdateUserRole(ctx context.Context, userID, role, currentUserID string) error {
	if !s.isValidRole(role) {
		return fmt.Errorf("invalid role: %s", role)
	}

	if currentUserID == userID && role != "admin" {
		return fmt.Errorf("cannot remove admin role from yourself")
	}

	query := `UPDATE users SET role = $1, role_override = true, updated_at = NOW() WHERE id = $2`
	result, err := s.db.ExecContext(ctx, query, role, userID)
	if err != nil {
		return fmt.Errorf("failed to update user role: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	s.revokeUserSessions(ctx, userID, "role changed")

	// Update session timeout to role default if user has not customized it
	// This ensures that role changes automatically adjust security posture
	err = s.updateSessionTimeoutForRoleChange(ctx, userID, role)
	if err != nil {
		// Log warning but don't fail the role update
		logger.Warning("Failed to update session timeout after role change for user %s: %v", userID, err)
	}

	return nil
}

// updateSessionTimeoutForRoleChange updates the session timeout for a user when their role changes
// Only updates if the user has not customized their session timeout (session_timeout_is_custom = false)
func (s *UserManagementService) updateSessionTimeoutForRoleChange(ctx context.Context, userID, newRole string) error {
	// Get role-based default timeout
	var defaultTimeout int32
	switch newRole {
	case "super_admin":
		defaultTimeout = 240 // 4 hours
	case "admin":
		defaultTimeout = 720 // 12 hours
	case "user":
		defaultTimeout = 5 // 5 minutes
	default:
		defaultTimeout = 5 // Conservative default
	}

	// Update session timeout only if not customized by user
	query := `
		UPDATE user_settings
		SET session_timeout = $1, updated_at = NOW()
		WHERE user_id = $2
		AND (session_timeout_is_custom = false OR session_timeout_is_custom IS NULL)
	`
	_, err := s.db.ExecContext(ctx, query, defaultTimeout, userID)
	if err != nil {
		return fmt.Errorf("failed to update session timeout: %w", err)
	}

	logger.Info("Updated session timeout to %d minutes for user %s (role: %s, non-custom settings)", defaultTimeout, userID, newRole)
	return nil
}

// ToggleUserActive toggles a user's active status
func (s *UserManagementService) ToggleUserActive(ctx context.Context, userID, currentUserID string) (bool, error) {
	if currentUserID == userID {
		return false, fmt.Errorf("cannot deactivate your own account")
	}

	query := `UPDATE users SET is_active = NOT is_active, updated_at = NOW() WHERE id = $1 RETURNING is_active`

	var newStatus bool
	err := s.db.QueryRowContext(ctx, query, userID).Scan(&newStatus)
	if err != nil {
		return false, err
	}

	// If deactivating, invalidate all user sessions
	if !newStatus {
		s.jwtManager.InvalidateUserSessions(userID, "Account deactivated")
		s.revokeUserSessions(ctx, userID, "account deactivated")
	}

	return newStatus, nil
}

// DeleteUser deletes a user account
func (s *UserManagementService) DeleteUser(ctx context.Context, userID, currentUserID string) error {
	// The built-in 'system' account owns infrastructure objects (site-to-site
	// peers hold user_id='system' so the network-access ACL grants them the
	// site's networks). Deleting it would strip that ownership and break s2s
	// access, so it is protected regardless of caller privilege.
	if userID == "system" {
		return fmt.Errorf("the built-in system account cannot be deleted")
	}
	if currentUserID == userID {
		return fmt.Errorf("cannot delete your own account")
	}

	// Start transaction
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	// Invalidate all user sessions first
	s.jwtManager.InvalidateUserSessions(userID, "Account deleted")

	// user_settings has NO foreign key to users (only a UNIQUE(user_id)
	// constraint), so it is NOT cascade-deleted with the user -- remove it
	// explicitly in this transaction to avoid an orphaned settings row. Other
	// user-owned tables (user_totp_secrets, user_sessions) carry ON DELETE
	// CASCADE and are cleaned automatically by the DELETE below.
	if _, err = tx.ExecContext(ctx, `DELETE FROM user_settings WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("failed to delete user settings: %w", err)
	}

	// Delete the user (ON DELETE CASCADE tables follow automatically).
	query := `DELETE FROM users WHERE id = $1`
	result, err := tx.ExecContext(ctx, query, userID)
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
func (s *UserManagementService) CreateUser(ctx context.Context, req UserCreateRequest) (*UserDetails, error) {
	// Validate required fields
	if req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		return nil, fmt.Errorf("missing required fields: email, password, first_name, last_name")
	}

	// Password strength. Until 0.9.5.87 this path checked only that the field
	// was NOT EMPTY -- POST /api/v1/users would happily create an account whose
	// password was a single character. The browser form asked for eight
	// characters, but a form is not a check: curl skips it.
	//
	// The asymmetry was the odd part. The same administrator could not CHANGE a
	// password to anything under twelve characters with a symbol, yet could
	// CREATE an account with one letter -- and a new account is exactly where a
	// weak password is most likely and stays longest.
	if res := NewPasswordValidator().ValidatePassword(req.Password); !res.Valid {
		return nil, &passwordPolicyError{errs: res.Errors}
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
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email = $1", req.Email).Scan(&existingCount)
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
	userID := s.generateUserID(ctx, req.FirstName, req.LastName)

	// Insert new user (admin-created users are automatically active)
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

	_, err = s.db.ExecContext(ctx, query, userID, req.Email, hashedPassword, req.Role, req.FirstName, req.LastName)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Create default user settings with 5 minute session timeout for new users
	settingsQuery := `
		INSERT INTO user_settings (user_id, session_timeout)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO NOTHING
	`
	_, err = s.db.ExecContext(ctx, settingsQuery, userID, 5)
	if err != nil {
		logger.Warning("Failed to create default settings for new user %s: %v", userID, err)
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

// notifyPasswordSetByAdmin tells the owner of the account about the new password.
func (s *UserManagementService) notifyPasswordSetByAdmin(ctx context.Context, userID string) {
	if s.authManager == nil {
		return
	}
	as := s.authManager.GetAuthService()
	if as == nil || as.onAuthEvent == nil {
		return
	}
	var email string
	if err := s.db.QueryRowContext(ctx, `SELECT email FROM users WHERE id = $1`, userID).Scan(&email); err != nil {
		logger.Warning("User %s was not told about the password an administrator set: %v", userID, err)
		return
	}
	as.onAuthEvent(ctx, authEvent{userID: userID, email: email, action: "password_set_by_admin", success: true})
}

// LogAuditEvent logs an audit event
//
// Column mapping against the live auth_audit_log schema:
//   - there is no `details` column; the free-text detail goes into the jsonb
//     `metadata` column, which the audit-log API already selects and renders.
//   - `action` is NOT NULL and is the column the audit-log UI filters/sorts on;
//     `event_type` was added later as its mirror (see auth_migration.go
//     "fix_auth_audit_log_event_type"), so both carry the same value.
//   - `success` is NOT NULL; these events are only logged after the mutation
//     succeeded.
//   - who and from where come from the context of the request; `ip_address` is
//     inet, so it is NULL without an address: ” is not valid inet input.
func (s *UserManagementService) LogAuditEvent(ctx context.Context, userID, eventType, details string) {
	markAudited(ctx)
	email, _ := ctx.Value(ctxKeyUserEmail).(string)
	origin, _ := clientIPFromContext(ctx)
	query := `
		INSERT INTO auth_audit_log (user_id, action, event_type, metadata, ip_address, email, success, created_at)
		VALUES ($1, $2, $2, jsonb_build_object('details', $3::text), NULLIF($4, '')::inet, NULLIF($5, ''), true, NOW())
	`
	_, err := s.db.ExecContext(ctx, query, userID, eventType, details, origin.Trusted, email)
	if err != nil {
		logger.Warning("Failed to log audit event (user=%s, event=%s): %v", userID, eventType, err)
	}
}

// Private helper methods

func (s *UserManagementService) generateUserID(ctx context.Context, firstName, lastName string) string {
	userID := strings.ToLower(strings.ReplaceAll(firstName+"_"+lastName, " ", "_"))
	originalID := userID
	counter := 1

	userRepo := repository.NewUserSQL(s.db)
	for {
		count, err := userRepo.CountByID(ctx, userID)
		if err != nil {
			logger.Error("Failed to check existing user ID: %v", err)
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
