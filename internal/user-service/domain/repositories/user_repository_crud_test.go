package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// TestMockUserRepository_BasicCRUD tests basic CRUD operations
func TestMockUserRepository_BasicCRUD(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Create test user
	user := &entities.User{
		ID:       entities.UserID("usr_test123"),
		Email:    "test@example.com",
		Username: "testuser",
		Status:   entities.UserStatusActive,
	}

	// Test Create
	err := repo.Create(ctx, user)
	if err != nil {
		t.Errorf("Unexpected error creating user: %v", err)
	}

	// Test duplicate creation should fail
	err = repo.Create(ctx, user)
	if err == nil {
		t.Error("Expected error for duplicate user creation")
	}

	// Test GetByID
	retrieved, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error getting user by ID: %v", err)
	}
	if retrieved.ID != user.ID {
		t.Errorf("Expected user ID %s, got %s", user.ID, retrieved.ID)
	}

	// Test GetByEmail
	retrieved, err = repo.GetByEmail(ctx, user.Email)
	if err != nil {
		t.Errorf("Unexpected error getting user by email: %v", err)
	}
	if retrieved.Email != user.Email {
		t.Errorf("Expected user email %s, got %s", user.Email, retrieved.Email)
	}

	// Test GetByUsername
	retrieved, err = repo.GetByUsername(ctx, user.Username)
	if err != nil {
		t.Errorf("Unexpected error getting user by username: %v", err)
	}
	if retrieved.Username != user.Username {
		t.Errorf("Expected username %s, got %s", user.Username, retrieved.Username)
	}

	// Test Update
	user.FirstName = "Updated"
	err = repo.Update(ctx, user)
	if err != nil {
		t.Errorf("Unexpected error updating user: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, user.ID)
	if retrieved.FirstName != "Updated" {
		t.Errorf("Expected first name 'Updated', got %s", retrieved.FirstName)
	}

	// Test Delete
	err = repo.Delete(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error deleting user: %v", err)
	}

	// Test getting deleted user should fail
	_, err = repo.GetByID(ctx, user.ID)
	if err == nil {
		t.Error("Expected error getting deleted user")
	}
}

// TestMockUserRepository_BatchOperations tests batch CRUD operations
func TestMockUserRepository_BatchOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	users := []*entities.User{
		{ID: entities.UserID("usr_1"), Email: "user1@example.com", Username: "user1"},
		{ID: entities.UserID("usr_2"), Email: "user2@example.com", Username: "user2"},
		{ID: entities.UserID("usr_3"), Email: "user3@example.com", Username: "user3"},
	}

	// Test CreateBatch
	err := repo.CreateBatch(ctx, users)
	if err != nil {
		t.Errorf("Unexpected error in batch create: %v", err)
	}

	// Test GetByIDs
	ids := []entities.UserID{"usr_1", "usr_2", "usr_3"}
	retrieved, err := repo.GetByIDs(ctx, ids)
	if err != nil {
		t.Errorf("Unexpected error in batch get: %v", err)
	}
	if len(retrieved) != 3 {
		t.Errorf("Expected 3 users, got %d", len(retrieved))
	}

	// Test UpdateBatch
	for _, user := range users {
		user.Status = entities.UserStatusInactive
	}
	err = repo.UpdateBatch(ctx, users)
	if err != nil {
		t.Errorf("Unexpected error in batch update: %v", err)
	}
}

// TestMockUserRepository_Authentication tests authentication operations
func TestMockUserRepository_Authentication(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:           entities.UserID("usr_auth"),
		Email:        "auth@example.com",
		Username:     "authuser",
		PasswordHash: "hashed_password",
		Status:       entities.UserStatusActive,
	}
	repo.Create(ctx, user)

	// Test GetByCredentials with email
	retrieved, err := repo.GetByCredentials(ctx, user.Email, "")
	if err != nil {
		t.Errorf("Unexpected error getting by credentials: %v", err)
	}
	if retrieved.Email != user.Email {
		t.Errorf("Expected email %s, got %s", user.Email, retrieved.Email)
	}

	// Test GetByCredentials with username
	retrieved, err = repo.GetByCredentials(ctx, "", user.Username)
	if err != nil {
		t.Errorf("Unexpected error getting by credentials: %v", err)
	}
	if retrieved.Username != user.Username {
		t.Errorf("Expected username %s, got %s", user.Username, retrieved.Username)
	}

	// Test UpdatePasswordHash
	newHash := "new_hashed_password"
	err = repo.UpdatePasswordHash(ctx, user.ID, newHash)
	if err != nil {
		t.Errorf("Unexpected error updating password hash: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, user.ID)
	if retrieved.PasswordHash != newHash {
		t.Errorf("Expected password hash %s, got %s", newHash, retrieved.PasswordHash)
	}
}

// TestMockUserRepository_SecurityOperations tests security operations
func TestMockUserRepository_SecurityOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:       entities.UserID("usr_security"),
		Email:    "security@example.com",
		Username: "securityuser",
		Status:   entities.UserStatusActive,
	}
	repo.Create(ctx, user)

	// Test failed login operations
	err := repo.IncrementFailedLogins(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error incrementing failed logins: %v", err)
	}

	if repo.failedLoginAttempts[user.ID] != 1 {
		t.Errorf("Expected 1 failed login attempt, got %d", repo.failedLoginAttempts[user.ID])
	}

	err = repo.ResetFailedLogins(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error resetting failed logins: %v", err)
	}

	if repo.failedLoginAttempts[user.ID] != 0 {
		t.Errorf("Expected 0 failed login attempts after reset, got %d", repo.failedLoginAttempts[user.ID])
	}

	// Test lock/unlock operations
	lockTime := time.Now().Add(1 * time.Hour)
	err = repo.LockUser(ctx, user.ID, lockTime)
	if err != nil {
		t.Errorf("Unexpected error locking user: %v", err)
	}

	retrieved, _ := repo.GetByID(ctx, user.ID)
	if retrieved.Status != entities.UserStatusLocked {
		t.Errorf("Expected user status to be locked, got %s", retrieved.Status)
	}

	err = repo.UnlockUser(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error unlocking user: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, user.ID)
	if retrieved.Status != entities.UserStatusActive {
		t.Errorf("Expected user status to be active after unlock, got %s", retrieved.Status)
	}
}

// TestMockUserRepository_MFAOperations tests MFA operations
func TestMockUserRepository_MFAOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:       entities.UserID("usr_mfa"),
		Email:    "mfa@example.com",
		Username: "mfauser",
		Status:   entities.UserStatusActive,
	}
	repo.Create(ctx, user)

	// Test MFA secret operations
	secret := "mfa_secret_123"
	err := repo.UpdateMFASecret(ctx, user.ID, secret)
	if err != nil {
		t.Errorf("Unexpected error updating MFA secret: %v", err)
	}

	retrievedSecret, err := repo.GetMFASecret(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error getting MFA secret: %v", err)
	}
	if retrievedSecret != secret {
		t.Errorf("Expected MFA secret %s, got %s", secret, retrievedSecret)
	}

	// Test enable MFA
	err = repo.EnableMFA(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error enabling MFA: %v", err)
	}

	retrieved, _ := repo.GetByID(ctx, user.ID)
	if !retrieved.MFAEnabled {
		t.Error("Expected MFA to be enabled")
	}

	// Test disable MFA
	err = repo.DisableMFA(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error disabling MFA: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, user.ID)
	if retrieved.MFAEnabled {
		t.Error("Expected MFA to be disabled")
	}
}

// TestMockUserRepository_RoleManagement tests role management operations
func TestMockUserRepository_RoleManagement(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:       entities.UserID("usr_roles"),
		Email:    "roles@example.com",
		Username: "rolesuser",
		Status:   entities.UserStatusActive,
	}
	repo.Create(ctx, user)

	// Test add roles
	roles := []string{"role_admin", "role_user"}
	err := repo.AddUserRoles(ctx, user.ID, roles)
	if err != nil {
		t.Errorf("Unexpected error adding roles: %v", err)
	}

	// Test get roles
	retrievedRoles, err := repo.GetUserRoles(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error getting roles: %v", err)
	}
	if len(retrievedRoles) != 2 {
		t.Errorf("Expected 2 roles, got %d", len(retrievedRoles))
	}

	// Test get users with role
	users, err := repo.GetUsersWithRole(ctx, "role_admin")
	if err != nil {
		t.Errorf("Unexpected error getting users with role: %v", err)
	}
	if len(users) != 1 || users[0].ID != user.ID {
		t.Error("Expected to find user with admin role")
	}
}

// TestMockUserRepository_ErrorHandling tests error handling scenarios
func TestMockUserRepository_ErrorHandling(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Test create failure
	repo.SetCreateShouldFail(true)
	user := &entities.User{ID: entities.UserID("usr_fail"), Email: "fail@example.com"}
	err := repo.Create(ctx, user)
	if err == nil {
		t.Error("Expected create to fail")
	}

	// Test custom error
	customErr := errors.New("custom error")
	repo.SetError(customErr)
	repo.SetCreateShouldFail(false)
	err = repo.Create(ctx, user)
	if err != customErr {
		t.Errorf("Expected custom error, got %v", err)
	}

	// Reset error and test success
	repo.SetError(nil)
	err = repo.Create(ctx, user)
	if err != nil {
		t.Errorf("Unexpected error after reset: %v", err)
	}
}

// TestMockUserRepository_CallTracking tests call count tracking
func TestMockUserRepository_CallTracking(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{ID: entities.UserID("usr_tracking"), Email: "tracking@example.com"}

	// Test call counting
	repo.Create(ctx, user)
	repo.GetByID(ctx, user.ID)
	repo.GetByID(ctx, user.ID)

	if repo.GetCallCount("Create") != 1 {
		t.Errorf("Expected 1 Create call, got %d", repo.GetCallCount("Create"))
	}
	if repo.GetCallCount("GetByID") != 2 {
		t.Errorf("Expected 2 GetByID calls, got %d", repo.GetCallCount("GetByID"))
	}
	if repo.GetCallCount("Update") != 0 {
		t.Errorf("Expected 0 Update calls, got %d", repo.GetCallCount("Update"))
	}
}
