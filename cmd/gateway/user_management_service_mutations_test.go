package main

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test helpers for user management

func setupUserManagementTest(t *testing.T) (*UserManagementService, sqlmock.Sqlmock, *sql.DB) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	authConfig := &AuthConfig{
		JWTSecret:  "test-secret-key",
		BcryptCost: 4,
	}
	authService := &AuthService{
		getDB:     func() *sql.DB { return db },
		jwtSecret: []byte(authConfig.JWTSecret),
		config:    authConfig,
	}
	authManager := &AuthManager{authService: authService}

	// Properly initialize JWTManager with required fields
	jwtManager := &JWTManager{
		invalidatedSessions: make(map[string]time.Time),
		stopChan:            make(chan bool),
	}

	service := &UserManagementService{
		db:          db,
		authManager: authManager,
		jwtManager:  jwtManager,
	}

	return service, mock, db
}

// Test UpdateUser

func TestUpdateUser(t *testing.T) {
	tests := []struct {
		name        string
		userID      string
		req         UserUpdateRequest
		setupMock   func(sqlmock.Sqlmock, string, UserUpdateRequest)
		expectError bool
		errorMsg    string
	}{
		{
			name:   "update all fields successfully",
			userID: "test_user",
			req: UserUpdateRequest{
				FirstName: "Updated",
				LastName:  "Name",
				Email:     "updated@example.com",
				Role:      "admin",
			},
			setupMock: func(mock sqlmock.Sqlmock, userID string, req UserUpdateRequest) {
				// The current role is read first; only a real change is written.
				mock.ExpectQuery("SELECT role FROM users").WithArgs(userID).
					WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow("user"))
				mock.ExpectExec("UPDATE users SET .*role = .*role_override = true").
					WithArgs(req.FirstName, req.LastName, req.Email, req.Role, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			// The edit form always sends the role; an unchanged role must not
			// be rewritten (it would set role_override and end the sessions).
			name:   "unchanged role is not written",
			userID: "test_user",
			req: UserUpdateRequest{
				FirstName: "Updated",
				Role:      "admin",
			},
			setupMock: func(mock sqlmock.Sqlmock, userID string, req UserUpdateRequest) {
				mock.ExpectQuery("SELECT role FROM users").WithArgs(userID).
					WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow("admin"))
				mock.ExpectExec("UPDATE users SET").
					WithArgs(req.FirstName, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name:   "update partial fields",
			userID: "test_user",
			req: UserUpdateRequest{
				FirstName: "NewFirst",
			},
			setupMock: func(mock sqlmock.Sqlmock, userID string, req UserUpdateRequest) {
				mock.ExpectExec("UPDATE users SET").
					WithArgs(req.FirstName, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name:   "duplicate email error",
			userID: "test_user",
			req: UserUpdateRequest{
				Email: "duplicate@example.com",
			},
			setupMock: func(mock sqlmock.Sqlmock, userID string, req UserUpdateRequest) {
				pqErr := &pq.Error{Code: "23505"} // unique violation
				mock.ExpectExec("UPDATE users SET").
					WithArgs(req.Email, userID).
					WillReturnError(pqErr)
			},
			expectError: true,
			errorMsg:    "email already exists",
		},
		{
			name:   "invalid role error",
			userID: "test_user",
			req: UserUpdateRequest{
				Role: "invalid_role",
			},
			setupMock:   func(mock sqlmock.Sqlmock, userID string, req UserUpdateRequest) {},
			expectError: true,
			errorMsg:    "invalid role",
		},
		{
			name:   "SQL injection prevention in firstname",
			userID: "test_user",
			req: UserUpdateRequest{
				FirstName: "'; DROP TABLE users; --",
			},
			setupMock: func(mock sqlmock.Sqlmock, userID string, req UserUpdateRequest) {
				// Parameterized query prevents injection
				mock.ExpectExec("UPDATE users SET").
					WithArgs(req.FirstName, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false, // Should succeed because query is parameterized
		},
		{
			name:   "SQL injection prevention in email",
			userID: "test_user",
			req: UserUpdateRequest{
				Email: "test@example.com' OR '1'='1",
			},
			setupMock: func(mock sqlmock.Sqlmock, userID string, req UserUpdateRequest) {
				// Parameterized query prevents injection
				mock.ExpectExec("UPDATE users SET").
					WithArgs(req.Email, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false, // Should succeed because query is parameterized
		},
		{
			name:   "update is_active status",
			userID: "test_user",
			req: UserUpdateRequest{
				IsActive: testBoolPtr(false),
			},
			setupMock: func(mock sqlmock.Sqlmock, userID string, req UserUpdateRequest) {
				mock.ExpectExec("UPDATE users SET").
					WithArgs(*req.IsActive, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, mock, db := setupUserManagementTest(t)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupMock(mock, tt.userID, tt.req)

			err := service.UpdateUser(context.Background(), tt.userID, tt.req)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Test UpdateUserRole

func TestUpdateUserRole(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		role          string
		currentUserID string
		setupMock     func(sqlmock.Sqlmock, string, string)
		expectError   bool
		errorMsg      string
	}{
		{
			name:          "successful role update",
			userID:        "target_user",
			role:          "admin",
			currentUserID: "current_user",
			setupMock: func(mock sqlmock.Sqlmock, userID, role string) {
				mock.ExpectExec("UPDATE users SET role").
					WithArgs(role, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				// Mock session timeout update
				mock.ExpectExec("UPDATE user_settings SET session_timeout").
					WithArgs(int32(720), userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name:          "invalid role",
			userID:        "target_user",
			role:          "superuser",
			currentUserID: "current_user",
			setupMock:     func(mock sqlmock.Sqlmock, userID, role string) {},
			expectError:   true,
			errorMsg:      "invalid role",
		},
		{
			name:          "cannot remove own admin role",
			userID:        "same_user",
			role:          "user",
			currentUserID: "same_user",
			setupMock:     func(mock sqlmock.Sqlmock, userID, role string) {},
			expectError:   true,
			errorMsg:      "cannot remove admin role from yourself",
		},
		{
			name:          "user not found",
			userID:        "nonexistent",
			role:          "admin",
			currentUserID: "current_user",
			setupMock: func(mock sqlmock.Sqlmock, userID, role string) {
				mock.ExpectExec("UPDATE users SET role").
					WithArgs(role, userID).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectError: true,
		},
		{
			name:          "database error",
			userID:        "target_user",
			role:          "admin",
			currentUserID: "current_user",
			setupMock: func(mock sqlmock.Sqlmock, userID, role string) {
				mock.ExpectExec("UPDATE users SET role").
					WithArgs(role, userID).
					WillReturnError(fmt.Errorf("database error"))
			},
			expectError: true,
			errorMsg:    "failed to update user role",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, mock, db := setupUserManagementTest(t)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupMock(mock, tt.userID, tt.role)

			err := service.UpdateUserRole(context.Background(), tt.userID, tt.role, tt.currentUserID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Test updateSessionTimeoutForRoleChange

func TestUpdateSessionTimeoutForRoleChange(t *testing.T) {
	tests := []struct {
		name            string
		userID          string
		role            string
		expectedTimeout int32
		setupMock       func(sqlmock.Sqlmock, string, int32)
		expectError     bool
	}{
		{
			name:            "update for super_admin role",
			userID:          "user1",
			role:            "super_admin",
			expectedTimeout: 240,
			setupMock: func(mock sqlmock.Sqlmock, userID string, timeout int32) {
				mock.ExpectExec("UPDATE user_settings SET session_timeout").
					WithArgs(timeout, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name:            "update for admin role",
			userID:          "user2",
			role:            "admin",
			expectedTimeout: 720,
			setupMock: func(mock sqlmock.Sqlmock, userID string, timeout int32) {
				mock.ExpectExec("UPDATE user_settings SET session_timeout").
					WithArgs(timeout, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name:            "update for user role",
			userID:          "user3",
			role:            "user",
			expectedTimeout: 5,
			setupMock: func(mock sqlmock.Sqlmock, userID string, timeout int32) {
				mock.ExpectExec("UPDATE user_settings SET session_timeout").
					WithArgs(timeout, userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name:            "database error",
			userID:          "user4",
			role:            "admin",
			expectedTimeout: 720,
			setupMock: func(mock sqlmock.Sqlmock, userID string, timeout int32) {
				mock.ExpectExec("UPDATE user_settings SET session_timeout").
					WithArgs(timeout, userID).
					WillReturnError(fmt.Errorf("database error"))
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, mock, db := setupUserManagementTest(t)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupMock(mock, tt.userID, tt.expectedTimeout)

			err := service.updateSessionTimeoutForRoleChange(context.Background(), tt.userID, tt.role)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Test ToggleUserActive

func TestToggleUserActive(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		currentUserID string
		newStatus     bool
		setupMock     func(sqlmock.Sqlmock, string, bool)
		expectError   bool
		errorMsg      string
	}{
		{
			name:          "deactivate user successfully",
			userID:        "target_user",
			currentUserID: "current_user",
			newStatus:     false,
			setupMock: func(mock sqlmock.Sqlmock, userID string, status bool) {
				rows := sqlmock.NewRows([]string{"is_active"}).AddRow(status)
				mock.ExpectQuery("UPDATE users SET is_active").
					WithArgs(userID).
					WillReturnRows(rows)
			},
			expectError: false,
		},
		{
			name:          "activate user successfully",
			userID:        "target_user",
			currentUserID: "current_user",
			newStatus:     true,
			setupMock: func(mock sqlmock.Sqlmock, userID string, status bool) {
				rows := sqlmock.NewRows([]string{"is_active"}).AddRow(status)
				mock.ExpectQuery("UPDATE users SET is_active").
					WithArgs(userID).
					WillReturnRows(rows)
			},
			expectError: false,
		},
		{
			name:          "cannot deactivate own account",
			userID:        "same_user",
			currentUserID: "same_user",
			setupMock:     func(mock sqlmock.Sqlmock, userID string, status bool) {},
			expectError:   true,
			errorMsg:      "cannot deactivate your own account",
		},
		{
			name:          "user not found",
			userID:        "nonexistent",
			currentUserID: "current_user",
			setupMock: func(mock sqlmock.Sqlmock, userID string, status bool) {
				mock.ExpectQuery("UPDATE users SET is_active").
					WithArgs(userID).
					WillReturnError(sql.ErrNoRows)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, mock, db := setupUserManagementTest(t)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			if !tt.expectError || tt.errorMsg == "" {
				tt.setupMock(mock, tt.userID, tt.newStatus)
			}

			status, err := service.ToggleUserActive(context.Background(), tt.userID, tt.currentUserID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.newStatus, status)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Test DeleteUser

func TestDeleteUser(t *testing.T) {
	tests := []struct {
		name          string
		userID        string
		currentUserID string
		setupMock     func(sqlmock.Sqlmock, string)
		expectError   bool
		errorMsg      string
	}{
		{
			name:          "delete user successfully",
			userID:        "target_user",
			currentUserID: "current_user",
			setupMock: func(mock sqlmock.Sqlmock, userID string) {
				mock.ExpectBegin()
				mock.ExpectExec("DELETE FROM user_settings WHERE user_id").
					WithArgs(userID).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("DELETE FROM users WHERE id").
					WithArgs(userID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name:          "cannot delete own account",
			userID:        "same_user",
			currentUserID: "same_user",
			setupMock:     func(mock sqlmock.Sqlmock, userID string) {},
			expectError:   true,
			errorMsg:      "cannot delete your own account",
		},
		{
			name:          "user not found",
			userID:        "nonexistent",
			currentUserID: "current_user",
			setupMock: func(mock sqlmock.Sqlmock, userID string) {
				mock.ExpectBegin()
				mock.ExpectExec("DELETE FROM user_settings WHERE user_id").
					WithArgs(userID).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("DELETE FROM users WHERE id").
					WithArgs(userID).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectError: true,
		},
		{
			name:          "transaction begin fails",
			userID:        "target_user",
			currentUserID: "current_user",
			setupMock: func(mock sqlmock.Sqlmock, userID string) {
				mock.ExpectBegin().WillReturnError(fmt.Errorf("begin error"))
			},
			expectError: true,
			errorMsg:    "failed to start transaction",
		},
		{
			name:          "delete fails rollback",
			userID:        "target_user",
			currentUserID: "current_user",
			setupMock: func(mock sqlmock.Sqlmock, userID string) {
				mock.ExpectBegin()
				mock.ExpectExec("DELETE FROM user_settings WHERE user_id").
					WithArgs(userID).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("DELETE FROM users WHERE id").
					WithArgs(userID).
					WillReturnError(fmt.Errorf("delete error"))
				mock.ExpectRollback()
			},
			expectError: true,
			errorMsg:    "failed to delete user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, mock, db := setupUserManagementTest(t)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupMock(mock, tt.userID)

			err := service.DeleteUser(context.Background(), tt.userID, tt.currentUserID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Test CreateUser

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name        string
		req         UserCreateRequest
		setupMock   func(sqlmock.Sqlmock, UserCreateRequest)
		expectError bool
		errorMsg    string
	}{
		{
			name: "create user successfully",
			req: UserCreateRequest{
				Email:     "newuser@example.com",
				Password:  "SecurePass123!",
				FirstName: "New",
				LastName:  "User",
				Role:      "user",
			},
			setupMock: func(mock sqlmock.Sqlmock, req UserCreateRequest) {
				// Check email doesn't exist
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE email").
					WithArgs(req.Email).
					WillReturnRows(countRows)

				// Check userID doesn't exist
				idCountRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE id").
					WithArgs(sqlmock.AnyArg()).
					WillReturnRows(idCountRows)

				// Insert user
				mock.ExpectExec("INSERT INTO users").
					WithArgs(sqlmock.AnyArg(), req.Email, sqlmock.AnyArg(), req.Role,
						req.FirstName, req.LastName).
					WillReturnResult(sqlmock.NewResult(1, 1))

				// Insert user_settings
				mock.ExpectExec("INSERT INTO user_settings").
					WithArgs(sqlmock.AnyArg(), 5).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
		{
			name: "missing required fields",
			req: UserCreateRequest{
				Email: "test@example.com",
				// Missing password, first_name, last_name
			},
			setupMock:   func(mock sqlmock.Sqlmock, req UserCreateRequest) {},
			expectError: true,
			errorMsg:    "missing required fields",
		},
		{
			name: "invalid role",
			req: UserCreateRequest{
				Email:     "test@example.com",
				Password:  "SecurePass123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "superuser",
			},
			setupMock:   func(mock sqlmock.Sqlmock, req UserCreateRequest) {},
			expectError: true,
			errorMsg:    "invalid role",
		},
		{
			name: "email already exists",
			req: UserCreateRequest{
				Email:     "existing@example.com",
				Password:  "SecurePass123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "user",
			},
			setupMock: func(mock sqlmock.Sqlmock, req UserCreateRequest) {
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE email").
					WithArgs(req.Email).
					WillReturnRows(countRows)
			},
			expectError: true,
			errorMsg:    "user with this email already exists",
		},
		{
			name: "SQL injection in email prevented",
			req: UserCreateRequest{
				Email:     "test@example.com' OR '1'='1",
				Password:  "SecurePass123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "user",
			},
			setupMock: func(mock sqlmock.Sqlmock, req UserCreateRequest) {
				// Parameterized query prevents injection
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE email").
					WithArgs(req.Email).
					WillReturnRows(countRows)

				idCountRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE id").
					WillReturnRows(idCountRows)

				mock.ExpectExec("INSERT INTO users").
					WillReturnResult(sqlmock.NewResult(1, 1))

				mock.ExpectExec("INSERT INTO user_settings").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false, // Should succeed with parameterized queries
		},
		{
			name: "default role assigned when empty",
			req: UserCreateRequest{
				Email:     "test@example.com",
				Password:  "SecurePass123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "", // Empty role should default to "user"
			},
			setupMock: func(mock sqlmock.Sqlmock, req UserCreateRequest) {
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE email").
					WillReturnRows(countRows)

				idCountRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE id").
					WillReturnRows(idCountRows)

				// Expect "user" role to be used
				mock.ExpectExec("INSERT INTO users").
					WithArgs(sqlmock.AnyArg(), req.Email, sqlmock.AnyArg(), "user",
						req.FirstName, req.LastName).
					WillReturnResult(sqlmock.NewResult(1, 1))

				mock.ExpectExec("INSERT INTO user_settings").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, mock, db := setupUserManagementTest(t)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupMock(mock, tt.req)

			user, err := service.CreateUser(context.Background(), tt.req)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, user)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.req.Email, user.Email)
				assert.Equal(t, tt.req.FirstName, user.FirstName)
				assert.Equal(t, tt.req.LastName, user.LastName)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Test LogAuditEvent

// TestLogAuditEvent pins the corrected audit INSERT.
//
// The old expectation bound five arguments, the fourth being "" for ip_address.
// auth_audit_log.ip_address is inet, and ” is not valid inet input, so every
// audit write failed with ERROR: invalid input syntax for type inet: "". The
// statement also targeted a `details` column that does not exist. Both are now
// fixed: this call site has no client IP, so ip_address is bound as a literal
// NULL (not a parameter -- hence four args, not five), and the free-text detail
// goes into the jsonb `metadata` column the audit-log API already renders.
func TestLogAuditEvent(t *testing.T) {
	service, mock, db := setupUserManagementTest(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	mock.ExpectExec("INSERT INTO auth_audit_log").
		WithArgs("user123", "user_created", "Created new user", "System").
		WillReturnResult(sqlmock.NewResult(1, 1))

	service.LogAuditEvent(context.Background(), "user123", "user_created", "Created new user")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test generateUserID

func TestGenerateUserID(t *testing.T) {
	tests := []struct {
		name           string
		firstName      string
		lastName       string
		setupMock      func(sqlmock.Sqlmock, string)
		expectedPrefix string
	}{
		{
			name:      "simple name generates basic ID",
			firstName: "John",
			lastName:  "Doe",
			setupMock: func(mock sqlmock.Sqlmock, expected string) {
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE id").
					WithArgs("john_doe").
					WillReturnRows(countRows)
			},
			expectedPrefix: "john_doe",
		},
		{
			name:      "duplicate ID generates numbered suffix",
			firstName: "Jane",
			lastName:  "Smith",
			setupMock: func(mock sqlmock.Sqlmock, expected string) {
				// First check - ID exists
				countRows1 := sqlmock.NewRows([]string{"count"}).AddRow(1)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE id").
					WithArgs("jane_smith").
					WillReturnRows(countRows1)
				// Second check - ID with suffix doesn't exist
				countRows2 := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE id").
					WithArgs("jane_smith_2").
					WillReturnRows(countRows2)
			},
			expectedPrefix: "jane_smith_2",
		},
		{
			name:      "name with spaces",
			firstName: "Mary Jane",
			lastName:  "Watson",
			setupMock: func(mock sqlmock.Sqlmock, expected string) {
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM users WHERE id").
					WithArgs("mary_jane_watson").
					WillReturnRows(countRows)
			},
			expectedPrefix: "mary_jane_watson",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, mock, db := setupUserManagementTest(t)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			tt.setupMock(mock, tt.expectedPrefix)

			userID := service.generateUserID(context.Background(), tt.firstName, tt.lastName)

			assert.Equal(t, tt.expectedPrefix, userID)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// Test isValidRole

func TestIsValidRole(t *testing.T) {
	service, mock, db := setupUserManagementTest(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	// Valid roles per user_management_service_validators.go: admin, user, api.
	// "manager" and "viewer" do not exist in the production validator;
	// historical test data referenced them and drifted relative to the code.
	tests := []struct {
		role     string
		expected bool
	}{
		{"admin", true},
		{"user", true},
		{"api", true},
		{"manager", false},
		{"viewer", false},
		{"superuser", false},
		{"root", false},
		{"", false},
		{"ADMIN", false}, // Case sensitive
	}

	for _, tt := range tests {
		t.Run(tt.role, func(t *testing.T) {
			result := service.isValidRole(tt.role)
			assert.Equal(t, tt.expected, result)
		})
	}

	assert.NoError(t, mock.ExpectationsWereMet())
}

// Helper function (test-local version)

func testBoolPtr(b bool) *bool {
	return &b
}

// TestDeleteUser_SystemAccount_Protected pins that the built-in 'system' account
// (which owns site-to-site peers so the network-access ACL grants them the site's
// networks) can never be deleted, regardless of caller privilege. The guard is the
// first statement in DeleteUser, before any DB access, so a nil-db service also
// proves the check short-circuits (any DB call would panic).
func TestDeleteUser_SystemAccount_Protected(t *testing.T) {
	svc := &UserManagementService{}
	err := svc.DeleteUser(context.Background(), "system", "some-admin-id")
	require.Error(t, err)
	require.Contains(t, err.Error(), "system account cannot be deleted")
}
