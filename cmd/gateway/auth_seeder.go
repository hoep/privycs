package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
)

// AuthSeeder handles database seeding for authentication system
type AuthSeeder struct {
	getDB       func() *sql.DB // Function to get database connection from pool
	authService *AuthService
}

// NewAuthSeeder creates a new auth seeder instance
func NewAuthSeeder(getDB func() *sql.DB, authService *AuthService) *AuthSeeder {
	return &AuthSeeder{
		getDB:       getDB,
		authService: authService,
	}
}

// SeedDefaultUsers creates default system users
func (s *AuthSeeder) SeedDefaultUsers() error {
	logger.Info("Starting default users seeding")

	users := []struct {
		id        string
		email     string
		password  string
		role      string
		firstName string
		lastName  string
		isActive  bool
	}{
		{
			id:        "admin",
			email:     "admin@privycs.com",
			password:  "admin123",
			role:      "admin",
			firstName: "Admin",
			lastName:  "User",
			isActive:  true,
		},
		{
			id:        "system",
			email:     "system@privycs.com",
			password:  "system_secure_password_2024",
			role:      "system",
			firstName: "System",
			lastName:  "Account",
			isActive:  true,
		},
	}

	for _, userData := range users {
		err := s.createOrUpdateUser(userData.id, userData.email, userData.password,
			userData.role, userData.firstName, userData.lastName, userData.isActive)
		if err != nil {
			logger.Info("Failed to seed user %s: %v", userData.email, err)
			return err
		}
		logger.Info("Successfully seeded user: %s (%s)", userData.email, userData.role)
	}

	logger.Info("Default users seeding completed successfully")
	return nil
}

// createOrUpdateUser creates or updates a user with the given details
func (s *AuthSeeder) createOrUpdateUser(id, email, password, role, firstName, lastName string, isActive bool) error {
	// Check if user already exists
	existingUser, err := s.authService.GetUserByEmail(context.Background(), email)
	if err == nil && existingUser != nil {
		// User exists, update it
		return s.updateExistingUser(existingUser.ID, password, role, firstName, lastName, isActive)
	}

	// User doesn't exist, create it
	return s.createNewUser(id, email, password, role, firstName, lastName, isActive)
}

// createNewUser creates a new user in the database
func (s *AuthSeeder) createNewUser(id, email, password, role, firstName, lastName string, isActive bool) error {
	// Hash password using auth service
	hashedPassword, err := s.authService.HashPassword(password)
	if err != nil {
		return fmt.Errorf("failed to hash password for %s: %w", email, err)
	}

	query := `
		INSERT INTO users (
			id, email, password_hash, role, first_name, last_name,
			is_active, mfa_enabled, totp_enabled, passkey_enabled,
			failed_attempts, password_changed_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, false, false, false, 0,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`

	_, err = s.getDB().ExecContext(context.Background(), query, id, email, hashedPassword, role, firstName, lastName, isActive)
	if err != nil {
		return fmt.Errorf("failed to insert user %s: %w", email, err)
	}

	// Log the user creation
	s.authService.LogAuthEvent(context.Background(), id, email, "user_created", "127.0.0.1", "auth-seeder", true, "User created by system seeder")

	return nil
}

// updateExistingUser updates an existing user (WITHOUT changing password)
func (s *AuthSeeder) updateExistingUser(userID, password, role, firstName, lastName string, isActive bool) error {
	// NOTE: We intentionally do NOT update the password for existing users
	// to preserve user-changed passwords across gateway restarts

	query := `
		UPDATE users
		SET role = $1, first_name = $2, last_name = $3,
		    is_active = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
	`

	_, err := s.getDB().ExecContext(context.Background(), query, role, firstName, lastName, isActive, userID)
	if err != nil {
		return fmt.Errorf("failed to update user %s: %w", userID, err)
	}

	// Seeder updates are routine startup operations -- no audit log entry needed
	// to avoid noise from every gateway restart

	return nil
}

// SeedDevelopmentUsers creates additional users for development
func (s *AuthSeeder) SeedDevelopmentUsers() error {
	logger.Info("Starting development users seeding")

	devUsers := []struct {
		id        string
		email     string
		password  string
		role      string
		firstName string
		lastName  string
		isActive  bool
	}{
		{
			id:        "testuser",
			email:     "test@privycs.com",
			password:  "test123",
			role:      "user",
			firstName: "Test",
			lastName:  "User",
			isActive:  true,
		},
		{
			id:        "moderator",
			email:     "mod@privycs.com",
			password:  "mod123",
			role:      "moderator",
			firstName: "Moderator",
			lastName:  "User",
			isActive:  true,
		},
	}

	for _, userData := range devUsers {
		err := s.createOrUpdateUser(userData.id, userData.email, userData.password,
			userData.role, userData.firstName, userData.lastName, userData.isActive)
		if err != nil {
			logger.Info("Failed to seed development user %s: %v", userData.email, err)
			continue // Continue with other users even if one fails
		}
		logger.Info("Successfully seeded development user: %s (%s)", userData.email, userData.role)
	}

	logger.Info("Development users seeding completed")
	return nil
}

// VerifyDefaultUsers checks that all default users exist and are properly configured
func (s *AuthSeeder) VerifyDefaultUsers() error {
	logger.Info("Verifying default users configuration")

	requiredUsers := []struct {
		email string
		role  string
	}{
		{"admin@privycs.com", "admin"},
		{"system@privycs.com", "system"},
	}

	for _, userCheck := range requiredUsers {
		user, err := s.authService.GetUserByEmail(context.Background(), userCheck.email)
		if err != nil {
			return fmt.Errorf("required user %s not found: %w", userCheck.email, err)
		}

		if user.Role != userCheck.role {
			return fmt.Errorf("user %s has incorrect role: expected %s, got %s",
				userCheck.email, userCheck.role, user.Role)
		}

		if !user.IsActive {
			return fmt.Errorf("user %s is not active", userCheck.email)
		}

		// Verify password can be used (try a test authentication)
		testLogin := LoginRequest{
			Email:    userCheck.email,
			Password: s.getDefaultPassword(userCheck.email),
		}

		loginResponse, err := s.authService.Login(context.Background(), testLogin, "127.0.0.1", "auth-seeder-verification")
		if err != nil {
			return fmt.Errorf("failed to verify login for %s: %w", userCheck.email, err)
		}

		if !loginResponse.Success {
			return fmt.Errorf("login verification failed for %s: %s", userCheck.email, loginResponse.Message)
		}

		logger.Info("Successfully verified user: %s (%s)", userCheck.email, userCheck.role)
	}

	logger.Info("All default users verified successfully")
	return nil
}

// getDefaultPassword returns the default password for a given email
func (s *AuthSeeder) getDefaultPassword(email string) string {
	switch email {
	case "admin@privycs.com":
		return "admin123"
	case "system@privycs.com":
		return "system_secure_password_2024"
	case "test@privycs.com":
		return "test123"
	case "mod@privycs.com":
		return "mod123"
	default:
		return ""
	}
}

// CreateTestSession creates a test session for development purposes
func (s *AuthSeeder) CreateTestSession() (*LoginResponse, error) {
	logger.Info("Creating test session for admin user")

	testLogin := LoginRequest{
		Email:    "admin@privycs.com",
		Password: "admin123",
	}

	loginResponse, err := s.authService.Login(context.Background(), testLogin, "127.0.0.1", "auth-seeder-test")
	if err != nil {
		return nil, fmt.Errorf("failed to create test session: %w", err)
	}

	if !loginResponse.Success {
		return nil, fmt.Errorf("test session creation failed: %s", loginResponse.Message)
	}

	logger.Info("Test session created successfully. Token: %s...", loginResponse.Token[:20])
	return loginResponse, nil
}

// CleanupOldAuditLogs removes old audit log entries to prevent database bloat
func (s *AuthSeeder) CleanupOldAuditLogs() error {
	query := `
		DELETE FROM auth_audit_log
		WHERE created_at < CURRENT_TIMESTAMP - INTERVAL '90 days'
	`

	result, err := s.getDB().ExecContext(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to cleanup old audit logs: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		logger.Info("Cleaned up %d old audit log entries", rowsAffected)
	}

	return nil
}

// GetUserStats returns statistics about users in the system
func (s *AuthSeeder) GetUserStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total users
	var totalUsers int
	err := s.getDB().QueryRowContext(context.Background(), "SELECT COUNT(*) FROM users").Scan(&totalUsers)
	if err != nil {
		return nil, fmt.Errorf("failed to get total users: %w", err)
	}
	stats["total_users"] = totalUsers

	// Active users
	var activeUsers int
	err = s.getDB().QueryRowContext(context.Background(), "SELECT COUNT(*) FROM users WHERE is_active = true").Scan(&activeUsers)
	if err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}
	stats["active_users"] = activeUsers

	// Users by role
	roleQuery := `
		SELECT role, COUNT(*) as count
		FROM users
		WHERE is_active = true
		GROUP BY role
		ORDER BY count DESC
	`

	rows, err := s.getDB().QueryContext(context.Background(), roleQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get users by role: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	roleStats := make(map[string]int)
	for rows.Next() {
		var role string
		var count int
		if err := rows.Scan(&role, &count); err != nil {
			continue
		}
		roleStats[role] = count
	}
	stats["users_by_role"] = roleStats

	// MFA enabled users
	var mfaUsers int
	err = s.getDB().QueryRowContext(context.Background(), "SELECT COUNT(*) FROM users WHERE mfa_enabled = true AND is_active = true").Scan(&mfaUsers)
	if err != nil {
		return nil, fmt.Errorf("failed to get MFA users: %w", err)
	}
	stats["mfa_enabled_users"] = mfaUsers

	// Recent logins (last 24 hours)
	var recentLogins int
	err = s.getDB().QueryRowContext(context.Background(), `
		SELECT COUNT(DISTINCT user_id)
		FROM auth_audit_log
		WHERE action = 'login'
		  AND success = true
		  AND created_at > CURRENT_TIMESTAMP - INTERVAL '24 hours'
	`).Scan(&recentLogins)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent logins: %w", err)
	}
	stats["recent_logins"] = recentLogins

	return stats, nil
}

// RunDailyMaintenance performs daily maintenance tasks
func (s *AuthSeeder) RunDailyMaintenance() error {
	logger.Info("Running daily authentication system maintenance")

	// Cleanup expired sessions
	if err := s.authService.CleanupExpiredSessions(context.Background()); err != nil {
		logger.Warning("Failed to cleanup expired sessions: %v", err)
	}

	// Cleanup old audit logs
	if err := s.CleanupOldAuditLogs(); err != nil {
		logger.Warning("Failed to cleanup old audit logs: %v", err)
	}

	// Reset daily failed attempts for locked accounts older than lockout duration
	unlockQuery := `
		UPDATE users
		SET failed_attempts = 0, locked_until = NULL
		WHERE locked_until IS NOT NULL
		  AND locked_until < CURRENT_TIMESTAMP
	`

	result, err := s.getDB().ExecContext(context.Background(), unlockQuery)
	if err != nil {
		logger.Warning("Failed to unlock expired accounts: %v", err)
	} else {
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			logger.Info("Unlocked %d expired locked accounts", rowsAffected)
		}
	}

	logger.Info("Daily maintenance completed")
	return nil
}
