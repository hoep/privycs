package repositories

import (
	"context"
	"errors"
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
		user.FailedAttempts = 0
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
