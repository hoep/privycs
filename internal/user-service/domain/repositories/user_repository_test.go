package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// MockUserRepository implements UserRepository interface for testing
type MockUserRepository struct {
	users               map[entities.UserID]*entities.User
	usersByEmail        map[string]*entities.User
	usersByUsername     map[string]*entities.User
	userRoles           map[entities.UserID][]string
	lastError           error
	createShouldFail    bool
	updateShouldFail    bool
	deleteShouldFail    bool
	getShouldFail       bool
	batchShouldFail     bool
	authShouldFail      bool
	securityShouldFail  bool
	analyticsError      bool
	complianceError     bool
	failedLoginAttempts map[entities.UserID]int
	lockedUsers         map[entities.UserID]time.Time
	lastLogins          map[entities.UserID]time.Time
	mfaSecrets          map[entities.UserID]string
	callCount           map[string]int
}

// NewMockUserRepository creates a new mock user repository
func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:               make(map[entities.UserID]*entities.User),
		usersByEmail:        make(map[string]*entities.User),
		usersByUsername:     make(map[string]*entities.User),
		userRoles:           make(map[entities.UserID][]string),
		failedLoginAttempts: make(map[entities.UserID]int),
		lockedUsers:         make(map[entities.UserID]time.Time),
		lastLogins:          make(map[entities.UserID]time.Time),
		mfaSecrets:          make(map[entities.UserID]string),
		callCount:           make(map[string]int),
	}
}

// Helper methods for testing
func (m *MockUserRepository) SetError(err error) {
	m.lastError = err
}

func (m *MockUserRepository) SetCreateShouldFail(fail bool) {
	m.createShouldFail = fail
}

func (m *MockUserRepository) SetUpdateShouldFail(fail bool) {
	m.updateShouldFail = fail
}

func (m *MockUserRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func (m *MockUserRepository) incrementCall(method string) {
	m.callCount[method]++
}

// Basic CRUD operations
func (m *MockUserRepository) Create(ctx context.Context, user *entities.User) error {
	m.incrementCall("Create")
	if m.createShouldFail {
		return errors.New("create failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	// Check for duplicate email/username
	if _, exists := m.usersByEmail[user.Email]; exists {
		return errors.New("user with email already exists")
	}
	if _, exists := m.usersByUsername[user.Username]; exists {
		return errors.New("user with username already exists")
	}

	m.users[user.ID] = user
	m.usersByEmail[user.Email] = user
	m.usersByUsername[user.Username] = user
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id entities.UserID) (*entities.User, error) {
	m.incrementCall("GetByID")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	if m.lastError != nil {
		return nil, m.lastError
	}

	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	m.incrementCall("GetByEmail")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	if m.lastError != nil {
		return nil, m.lastError
	}

	user, exists := m.usersByEmail[email]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*entities.User, error) {
	m.incrementCall("GetByUsername")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	if m.lastError != nil {
		return nil, m.lastError
	}

	user, exists := m.usersByUsername[username]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) Update(ctx context.Context, user *entities.User) error {
	m.incrementCall("Update")
	if m.updateShouldFail {
		return errors.New("update failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	if _, exists := m.users[user.ID]; !exists {
		return errors.New("user not found")
	}

	m.users[user.ID] = user
	m.usersByEmail[user.Email] = user
	m.usersByUsername[user.Username] = user
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id entities.UserID) error {
	m.incrementCall("Delete")
	if m.deleteShouldFail {
		return errors.New("delete failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	user, exists := m.users[id]
	if !exists {
		return errors.New("user not found")
	}

	delete(m.users, id)
	delete(m.usersByEmail, user.Email)
	delete(m.usersByUsername, user.Username)
	delete(m.userRoles, id)
	return nil
}

// Batch operations
func (m *MockUserRepository) CreateBatch(ctx context.Context, users []*entities.User) error {
	m.incrementCall("CreateBatch")
	if m.batchShouldFail {
		return errors.New("batch create failed")
	}
	for _, user := range users {
		if err := m.Create(ctx, user); err != nil {
			return err
		}
	}
	return nil
}

func (m *MockUserRepository) GetByIDs(ctx context.Context, ids []entities.UserID) ([]*entities.User, error) {
	m.incrementCall("GetByIDs")
	if m.batchShouldFail {
		return nil, errors.New("batch get failed")
	}

	var users []*entities.User
	for _, id := range ids {
		if user, exists := m.users[id]; exists {
			users = append(users, user)
		}
	}
	return users, nil
}

func (m *MockUserRepository) UpdateBatch(ctx context.Context, users []*entities.User) error {
	m.incrementCall("UpdateBatch")
	if m.batchShouldFail {
		return errors.New("batch update failed")
	}
	for _, user := range users {
		if err := m.Update(ctx, user); err != nil {
			return err
		}
	}
	return nil
}

// Authentication and security methods
func (m *MockUserRepository) GetByCredentials(ctx context.Context, email, username string) (*entities.User, error) {
	m.incrementCall("GetByCredentials")
	if m.authShouldFail {
		return nil, errors.New("auth failed")
	}

	if email != "" {
		return m.GetByEmail(ctx, email)
	}
	if username != "" {
		return m.GetByUsername(ctx, username)
	}
	return nil, errors.New("no credentials provided")
}

func (m *MockUserRepository) UpdatePasswordHash(ctx context.Context, userID entities.UserID, passwordHash string) error {
	m.incrementCall("UpdatePasswordHash")
	if m.securityShouldFail {
		return errors.New("password update failed")
	}

	user, exists := m.users[userID]
	if !exists {
		return errors.New("user not found")
	}

	user.PasswordHash = passwordHash
	user.PasswordChangedAt = time.Now()
	return nil
}

func (m *MockUserRepository) UpdateLastLogin(ctx context.Context, userID entities.UserID, loginTime time.Time) error {
	m.incrementCall("UpdateLastLogin")
	if m.securityShouldFail {
		return errors.New("login update failed")
	}

	m.lastLogins[userID] = loginTime
	if user, exists := m.users[userID]; exists {
		user.LastLoginAt = &loginTime
	}
	return nil
}

func (m *MockUserRepository) IncrementFailedLogins(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("IncrementFailedLogins")
	if m.securityShouldFail {
		return errors.New("failed login increment failed")
	}

	m.failedLoginAttempts[userID]++
	return nil
}

func (m *MockUserRepository) ResetFailedLogins(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("ResetFailedLogins")
	if m.securityShouldFail {
		return errors.New("failed login reset failed")
	}

	delete(m.failedLoginAttempts, userID)
	return nil
}

func (m *MockUserRepository) LockUser(ctx context.Context, userID entities.UserID, lockUntil time.Time) error {
	m.incrementCall("LockUser")
	if m.securityShouldFail {
		return errors.New("lock user failed")
	}

	m.lockedUsers[userID] = lockUntil
	if user, exists := m.users[userID]; exists {
		user.Status = entities.UserStatusLocked
		user.LockedUntil = &lockUntil
	}
	return nil
}

func (m *MockUserRepository) UnlockUser(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("UnlockUser")
	if m.securityShouldFail {
		return errors.New("unlock user failed")
	}

	delete(m.lockedUsers, userID)
	if user, exists := m.users[userID]; exists {
		user.Status = entities.UserStatusActive
		user.LockedUntil = nil
		user.FailedLoginAttempts = 0
	}
	return nil
}

// MFA operations
func (m *MockUserRepository) UpdateMFASecret(ctx context.Context, userID entities.UserID, secret string) error {
	m.incrementCall("UpdateMFASecret")
	if m.securityShouldFail {
		return errors.New("MFA secret update failed")
	}

	m.mfaSecrets[userID] = secret
	if user, exists := m.users[userID]; exists {
		user.MFASecret = secret
	}
	return nil
}

func (m *MockUserRepository) EnableMFA(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("EnableMFA")
	if m.securityShouldFail {
		return errors.New("MFA enable failed")
	}

	if user, exists := m.users[userID]; exists {
		user.MFAEnabled = true
	}
	return nil
}

func (m *MockUserRepository) DisableMFA(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("DisableMFA")
	if m.securityShouldFail {
		return errors.New("MFA disable failed")
	}

	if user, exists := m.users[userID]; exists {
		user.MFAEnabled = false
		user.MFASecret = ""
		user.MFAType = ""
	}
	delete(m.mfaSecrets, userID)
	return nil
}

func (m *MockUserRepository) GetMFASecret(ctx context.Context, userID entities.UserID) (string, error) {
	m.incrementCall("GetMFASecret")
	if m.securityShouldFail {
		return "", errors.New("MFA secret get failed")
	}

	secret, exists := m.mfaSecrets[userID]
	if !exists {
		return "", errors.New("MFA secret not found")
	}
	return secret, nil
}

// Role management (simplified implementations for testing)
func (m *MockUserRepository) AddUserRoles(ctx context.Context, userID entities.UserID, roleIDs []string) error {
	m.incrementCall("AddUserRoles")
	existing := m.userRoles[userID]
	m.userRoles[userID] = append(existing, roleIDs...)
	return nil
}

func (m *MockUserRepository) RemoveUserRoles(ctx context.Context, userID entities.UserID, roleIDs []string) error {
	m.incrementCall("RemoveUserRoles")
	return nil
}

func (m *MockUserRepository) GetUserRoles(ctx context.Context, userID entities.UserID) ([]string, error) {
	m.incrementCall("GetUserRoles")
	return m.userRoles[userID], nil
}

func (m *MockUserRepository) GetUsersWithRole(ctx context.Context, roleID string) ([]*entities.User, error) {
	m.incrementCall("GetUsersWithRole")
	var users []*entities.User
	for userID, roles := range m.userRoles {
		for _, role := range roles {
			if role == roleID {
				if user, exists := m.users[userID]; exists {
					users = append(users, user)
				}
				break
			}
		}
	}
	return users, nil
}

// Stub implementations for other methods (simplified for testing)
func (m *MockUserRepository) List(ctx context.Context, opts UserListOptions) (*UserListResult, error) {
	m.incrementCall("List")
	var users []*entities.User
	for _, user := range m.users {
		users = append(users, user)
	}
	return &UserListResult{Users: users, Total: int64(len(users))}, nil
}

func (m *MockUserRepository) Search(ctx context.Context, query string, opts SearchOptions) ([]*entities.User, error) {
	m.incrementCall("Search")
	return nil, nil
}

func (m *MockUserRepository) Count(ctx context.Context, opts UserCountOptions) (int64, error) {
	m.incrementCall("Count")
	return int64(len(m.users)), nil
}

func (m *MockUserRepository) GetActiveUsers(ctx context.Context, limit, offset int) ([]*entities.User, error) {
	m.incrementCall("GetActiveUsers")
	var users []*entities.User
	for _, user := range m.users {
		if user.Status == entities.UserStatusActive {
			users = append(users, user)
		}
	}
	return users, nil
}

func (m *MockUserRepository) GetInactiveUsers(ctx context.Context, since time.Time) ([]*entities.User, error) {
	m.incrementCall("GetInactiveUsers")
	return nil, nil
}

func (m *MockUserRepository) GetLockedUsers(ctx context.Context) ([]*entities.User, error) {
	m.incrementCall("GetLockedUsers")
	var users []*entities.User
	for _, user := range m.users {
		if user.Status == entities.UserStatusLocked {
			users = append(users, user)
		}
	}
	return users, nil
}

func (m *MockUserRepository) GetUsersByStatus(ctx context.Context, status entities.UserStatus) ([]*entities.User, error) {
	m.incrementCall("GetUsersByStatus")
	var users []*entities.User
	for _, user := range m.users {
		if user.Status == status {
			users = append(users, user)
		}
	}
	return users, nil
}

// Analytics and reporting (stub implementations)
func (m *MockUserRepository) GetUserStats(ctx context.Context) (*UserStats, error) {
	m.incrementCall("GetUserStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &UserStats{TotalUsers: int64(len(m.users))}, nil
}

func (m *MockUserRepository) GetLoginStats(ctx context.Context, from, to time.Time) (*LoginStats, error) {
	m.incrementCall("GetLoginStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &LoginStats{}, nil
}

func (m *MockUserRepository) GetRegistrationStats(ctx context.Context, from, to time.Time) (*RegistrationStats, error) {
	m.incrementCall("GetRegistrationStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &RegistrationStats{}, nil
}

func (m *MockUserRepository) GetSecurityEvents(ctx context.Context, userID entities.UserID, limit int) ([]*SecurityEvent, error) {
	m.incrementCall("GetSecurityEvents")
	if m.securityShouldFail {
		return nil, errors.New("security events error")
	}
	return []*SecurityEvent{}, nil
}

// Cleanup operations (stub implementations)
func (m *MockUserRepository) DeleteInactiveUsers(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("DeleteInactiveUsers")
	return 0, nil
}

func (m *MockUserRepository) ArchiveUsers(ctx context.Context, userIDs []string) error {
	m.incrementCall("ArchiveUsers")
	return nil
}

func (m *MockUserRepository) RestoreArchivedUsers(ctx context.Context, userIDs []string) error {
	m.incrementCall("RestoreArchivedUsers")
	return nil
}

// GDPR and compliance (stub implementations)
func (m *MockUserRepository) ExportUserData(ctx context.Context, userID entities.UserID) (*UserDataExport, error) {
	m.incrementCall("ExportUserData")
	if m.complianceError {
		return nil, errors.New("export error")
	}
	return &UserDataExport{}, nil
}

func (m *MockUserRepository) AnonymizeUser(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("AnonymizeUser")
	if m.complianceError {
		return errors.New("anonymize error")
	}
	return nil
}

func (m *MockUserRepository) GetDataRetentionCandidates(ctx context.Context, policy DataRetentionPolicy) ([]*entities.User, error) {
	m.incrementCall("GetDataRetentionCandidates")
	return nil, nil
}

// Email verification (stub implementations)
func (m *MockUserRepository) MarkEmailVerified(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("MarkEmailVerified")
	if user, exists := m.users[userID]; exists {
		user.EmailVerified = true
	}
	return nil
}

func (m *MockUserRepository) GetUnverifiedUsers(ctx context.Context, olderThan time.Time) ([]*entities.User, error) {
	m.incrementCall("GetUnverifiedUsers")
	return nil, nil
}

// Session management integration (stub implementations)
func (m *MockUserRepository) GetActiveSessionsCount(ctx context.Context, userID entities.UserID) (int, error) {
	m.incrementCall("GetActiveSessionsCount")
	return 0, nil
}

func (m *MockUserRepository) InvalidateAllSessions(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("InvalidateAllSessions")
	return nil
}

// Test Functions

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

func TestMockUserRepository_QueryOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Create test users with different statuses
	users := []*entities.User{
		{ID: entities.UserID("usr_active1"), Email: "active1@example.com", Username: "active1", Status: entities.UserStatusActive},
		{ID: entities.UserID("usr_active2"), Email: "active2@example.com", Username: "active2", Status: entities.UserStatusActive},
		{ID: entities.UserID("usr_locked"), Email: "locked@example.com", Username: "locked", Status: entities.UserStatusLocked},
		{ID: entities.UserID("usr_inactive"), Email: "inactive@example.com", Username: "inactive", Status: entities.UserStatusInactive},
	}

	for _, user := range users {
		repo.Create(ctx, user)
	}

	// Test GetActiveUsers
	activeUsers, err := repo.GetActiveUsers(ctx, 10, 0)
	if err != nil {
		t.Errorf("Unexpected error getting active users: %v", err)
	}
	if len(activeUsers) != 2 {
		t.Errorf("Expected 2 active users, got %d", len(activeUsers))
	}

	// Test GetLockedUsers
	lockedUsers, err := repo.GetLockedUsers(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting locked users: %v", err)
	}
	if len(lockedUsers) != 1 {
		t.Errorf("Expected 1 locked user, got %d", len(lockedUsers))
	}

	// Test GetUsersByStatus
	inactiveUsers, err := repo.GetUsersByStatus(ctx, entities.UserStatusInactive)
	if err != nil {
		t.Errorf("Unexpected error getting inactive users: %v", err)
	}
	if len(inactiveUsers) != 1 {
		t.Errorf("Expected 1 inactive user, got %d", len(inactiveUsers))
	}

	// Test List
	result, err := repo.List(ctx, UserListOptions{})
	if err != nil {
		t.Errorf("Unexpected error listing users: %v", err)
	}
	if result.Total != 4 {
		t.Errorf("Expected 4 total users, got %d", result.Total)
	}

	// Test Count
	count, err := repo.Count(ctx, UserCountOptions{})
	if err != nil {
		t.Errorf("Unexpected error counting users: %v", err)
	}
	if count != 4 {
		t.Errorf("Expected count of 4, got %d", count)
	}
}

func TestMockUserRepository_AnalyticsOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Create test user
	user := &entities.User{ID: entities.UserID("usr_analytics"), Email: "analytics@example.com"}
	repo.Create(ctx, user)

	// Test GetUserStats
	stats, err := repo.GetUserStats(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting user stats: %v", err)
	}
	if stats.TotalUsers != 1 {
		t.Errorf("Expected 1 total user, got %d", stats.TotalUsers)
	}

	// Test analytics error
	repo.analyticsError = true
	_, err = repo.GetUserStats(ctx)
	if err == nil {
		t.Error("Expected analytics error")
	}

	// Test other analytics methods
	repo.analyticsError = false
	_, err = repo.GetLoginStats(ctx, time.Now(), time.Now())
	if err != nil {
		t.Errorf("Unexpected error getting login stats: %v", err)
	}

	_, err = repo.GetRegistrationStats(ctx, time.Now(), time.Now())
	if err != nil {
		t.Errorf("Unexpected error getting registration stats: %v", err)
	}
}

func TestMockUserRepository_ComplianceOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{ID: entities.UserID("usr_compliance"), Email: "compliance@example.com"}
	repo.Create(ctx, user)

	// Test ExportUserData
	export, err := repo.ExportUserData(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error exporting user data: %v", err)
	}
	if export == nil {
		t.Error("Expected export data to be returned")
	}

	// Test AnonymizeUser
	err = repo.AnonymizeUser(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error anonymizing user: %v", err)
	}

	// Test compliance errors
	repo.complianceError = true
	_, err = repo.ExportUserData(ctx, user.ID)
	if err == nil {
		t.Error("Expected export error")
	}

	err = repo.AnonymizeUser(ctx, user.ID)
	if err == nil {
		t.Error("Expected anonymize error")
	}
}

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

// Benchmark tests
func BenchmarkMockUserRepository_Create(b *testing.B) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		user := &entities.User{
			ID:    entities.UserID("usr_" + string(rune(i))),
			Email: "user" + string(rune(i)) + "@example.com",
		}
		repo.Create(ctx, user)
	}
}

func BenchmarkMockUserRepository_GetByID(b *testing.B) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Setup
	user := &entities.User{ID: entities.UserID("usr_bench"), Email: "bench@example.com"}
	repo.Create(ctx, user)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.GetByID(ctx, user.ID)
	}
}
