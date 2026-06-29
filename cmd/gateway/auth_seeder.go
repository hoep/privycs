package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// devSeedPassword is the password for development-only seeded accounts. It comes
// from PRIVYCS_DEV_PASSWORD (empty -> those accounts are effectively disabled);
// no weak literal (test123/admin123) ships in the production binary.
func devSeedPassword() string { return os.Getenv("PRIVYCS_DEV_PASSWORD") }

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
		role      string
		firstName string
		lastName  string
		isActive  bool
	}{
		{
			id:        "admin",
			email:     "admin@privycs.com",
			role:      "admin",
			firstName: "Admin",
			lastName:  "User",
			isActive:  true,
		},
		{
			id:        "system",
			email:     "system@privycs.com",
			role:      "system",
			firstName: "System",
			lastName:  "Account",
			isActive:  true,
		},
	}

	for _, userData := range users {
		// Privileged accounts are seeded with a cryptographically random initial
		// password (logged once in createNewUser) instead of a hardcoded default,
		// so a fresh deployment is never reachable with a known credential (CWE-1392).
		initialPassword, perr := s.generateInitialPassword()
		if perr != nil {
			return fmt.Errorf("failed to generate initial password for %s: %w", userData.email, perr)
		}
		err := s.createOrUpdateUser(userData.id, userData.email, initialPassword,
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

	err = repository.NewUserSQL(s.getDB()).InsertSeededUser(context.Background(),
		id, email, hashedPassword, role, firstName, lastName, isActive)
	if err != nil {
		return fmt.Errorf("failed to insert user %s: %w", email, err)
	}

	// Log the user creation
	s.authService.LogAuthEvent(context.Background(), id, email, "user_created", "127.0.0.1", "auth-seeder", true, "User created by system seeder")

	// Surface the initial password ONCE so the operator can retrieve and rotate it.
	// This fires only on first creation (existing users take the no-password update
	// path), so a known credential is never persisted as a permanent default.
	logger.Warning("[Seeder] Created '%s' with an initial password (shown once -- CHANGE IT IMMEDIATELY): %s", email, password)

	return nil
}

// updateExistingUser updates an existing user (WITHOUT changing password)
func (s *AuthSeeder) updateExistingUser(userID, password, role, firstName, lastName string, isActive bool) error {
	// NOTE: We intentionally do NOT update the password for existing users
	// to preserve user-changed passwords across gateway restarts

	err := repository.NewUserSQL(s.getDB()).UpdateSeededUser(context.Background(),
		role, firstName, lastName, isActive, userID)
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
			password:  devSeedPassword(),
			role:      "user",
			firstName: "Test",
			lastName:  "User",
			isActive:  true,
		},
		{
			id:        "moderator",
			email:     "mod@privycs.com",
			password:  devSeedPassword(),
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
	// admin/system are seeded with a generated random password (logged once at
	// creation), so there is no retrievable known default for these accounts.
	case "admin@privycs.com", "system@privycs.com":
		return ""
	// Development-only accounts (seeded by SeedDevelopmentUsers, never on the
	// production startup path) keep fixed dev credentials for local convenience.
	case "test@privycs.com":
		return devSeedPassword()
	case "mod@privycs.com":
		return devSeedPassword()
	default:
		return ""
	}
}

// generateInitialPassword returns a cryptographically random strong password used
// to seed privileged default accounts instead of a hardcoded constant.
func (s *AuthSeeder) generateInitialPassword() (string, error) {
	return NewPasswordValidator().GenerateSecurePassword(20)
}

// CreateTestSession creates a test session for development purposes
func (s *AuthSeeder) CreateTestSession() (*LoginResponse, error) {
	logger.Info("Creating test session for admin user")

	testLogin := LoginRequest{
		Email:    "admin@privycs.com",
		Password: devSeedPassword(),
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
	result, err := repository.NewUserSQL(s.getDB()).DeleteOldAuthAuditLogs(context.Background())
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

	userRepo := repository.NewUserSQL(s.getDB())

	// Total users
	totalUsers, err := userRepo.CountUsers(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get total users: %w", err)
	}
	stats["total_users"] = totalUsers

	// Active users
	activeUsers, err := userRepo.CountActiveUsers(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}
	stats["active_users"] = activeUsers

	// Users by role
	rows, err := userRepo.ListUserCountsByRoleRows(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get users by role: %w", err)
	}
	defer func() {
		_ = rows.Close()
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
	mfaUsers, err := userRepo.CountMFAEnabledUsers(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get MFA users: %w", err)
	}
	stats["mfa_enabled_users"] = mfaUsers

	// Recent logins (last 24 hours)
	recentLogins, err := userRepo.CountRecentSuccessfulLogins(context.Background())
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
	result, err := repository.NewUserSQL(s.getDB()).UnlockExpiredAccounts(context.Background())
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
