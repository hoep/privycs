package use_cases

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// MockArchiveCriteria for testing purposes
type MockArchiveCriteria struct {
	OlderThan   time.Time
	Status      entities.UserStatus
	InactiveFor time.Duration
}

// MockUserRepository for testing
type MockUserRepository struct {
	mu               sync.RWMutex
	users            map[entities.UserID]*entities.User
	usersByEmail     map[string]*entities.User
	usersByUsername  map[string]*entities.User
	getShouldFail    bool
	createShouldFail bool
	updateShouldFail bool
	listShouldFail   bool
	callCount        map[string]int
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:           make(map[entities.UserID]*entities.User),
		usersByEmail:    make(map[string]*entities.User),
		usersByUsername: make(map[string]*entities.User),
		callCount:       make(map[string]int),
	}
}

func (m *MockUserRepository) AddUser(user *entities.User) {
	if user == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addUserUnsafe(user)
}

// addUserUnsafe adds a user without acquiring the lock - caller must hold the lock
func (m *MockUserRepository) addUserUnsafe(user *entities.User) {
	m.users[user.ID] = user
	m.usersByEmail[user.Email] = user
	m.usersByUsername[user.Username] = user
}

func (m *MockUserRepository) SetGetShouldFail(fail bool) {
	m.getShouldFail = fail
}

func (m *MockUserRepository) SetCreateShouldFail(fail bool) {
	m.createShouldFail = fail
}

func (m *MockUserRepository) SetUpdateShouldFail(fail bool) {
	m.updateShouldFail = fail
}

func (m *MockUserRepository) SetListShouldFail(fail bool) {
	m.listShouldFail = fail
}

func (m *MockUserRepository) GetCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.callCount[method]
}

func (m *MockUserRepository) incrementCallUnsafe(method string) {
	m.callCount[method]++
}

func (m *MockUserRepository) incrementCall(method string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.callCount[method]++
}

func (m *MockUserRepository) Create(ctx context.Context, user *entities.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallUnsafe("Create")
	if m.createShouldFail {
		return errors.New("create failed")
	}
	if _, exists := m.usersByEmail[user.Email]; exists {
		return errors.New("user with email already exists")
	}
	if _, exists := m.usersByUsername[user.Username]; exists {
		return errors.New("user with username already exists")
	}
	m.addUserUnsafe(user)
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id entities.UserID) (*entities.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallUnsafe("GetByID")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallUnsafe("GetByEmail")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	user, exists := m.usersByEmail[email]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*entities.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallUnsafe("GetByUsername")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	user, exists := m.usersByUsername[username]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) Update(ctx context.Context, user *entities.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallUnsafe("Update")
	if m.updateShouldFail {
		return errors.New("update failed")
	}
	m.addUserUnsafe(user)
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id entities.UserID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallUnsafe("Delete")
	return nil
}

func (m *MockUserRepository) List(ctx context.Context, opts repositories.UserListOptions) (*repositories.UserListResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallUnsafe("List")
	if m.listShouldFail {
		return nil, errors.New("failed to list users")
	}

	filteredUsers := m.applyFiltersUnsafe(opts)
	paginatedUsers, total := m.applyPagination(filteredUsers, opts)

	return &repositories.UserListResult{
		Users:   paginatedUsers,
		Total:   total,
		Limit:   opts.Limit,
		Offset:  opts.Offset,
		HasMore: opts.Limit > 0 && len(paginatedUsers) == opts.Limit,
	}, nil
}

// applyFiltersUnsafe applies filters - caller must hold the lock
func (m *MockUserRepository) applyFiltersUnsafe(opts repositories.UserListOptions) []*entities.User {
	var users []*entities.User
	for _, user := range m.users {
		if m.userMatchesStatusFilter(user, opts.Status) && m.userMatchesRoleFilter(user, opts.RoleIDs) {
			users = append(users, user)
		}
	}
	return users
}

func (m *MockUserRepository) userMatchesStatusFilter(user *entities.User, status *entities.UserStatus) bool {
	return status == nil || user.Status == *status
}

func (m *MockUserRepository) userMatchesRoleFilter(user *entities.User, roleIDs []string) bool {
	if len(roleIDs) == 0 {
		return true
	}
	for _, roleID := range roleIDs {
		for _, userRole := range user.Roles {
			if userRole == roleID {
				return true
			}
		}
	}
	return false
}

func (m *MockUserRepository) applyPagination(users []*entities.User, opts repositories.UserListOptions) ([]*entities.User, int64) {
	total := int64(len(users))
	start := opts.Offset
	if start >= len(users) {
		return []*entities.User{}, total
	}

	end := start + opts.Limit
	if end > len(users) {
		end = len(users)
	}
	if opts.Limit > 0 {
		users = users[start:end]
	}
	return users, total
}

// Additional methods to implement full UserRepository interface
func (m *MockUserRepository) CreateBatch(ctx context.Context, users []*entities.User) error {
	m.incrementCall("CreateBatch")
	if m.createShouldFail {
		return errors.New("create batch failed")
	}
	for _, user := range users {
		m.AddUser(user)
	}
	return nil
}

func (m *MockUserRepository) GetByIDs(ctx context.Context, ids []entities.UserID) ([]*entities.User, error) {
	m.incrementCall("GetByIDs")
	if m.getShouldFail {
		return nil, errors.New("get batch failed")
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
	if m.updateShouldFail {
		return errors.New("update batch failed")
	}
	for _, user := range users {
		m.AddUser(user)
	}
	return nil
}

// Search and count operations
func (m *MockUserRepository) Search(ctx context.Context, query string, opts repositories.SearchOptions) ([]*entities.User, error) {
	m.incrementCall("Search")
	if m.getShouldFail {
		return nil, errors.New("search failed")
	}
	var users []*entities.User
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *MockUserRepository) Count(ctx context.Context, opts repositories.UserCountOptions) (int64, error) {
	m.incrementCall("Count")
	if m.getShouldFail {
		return 0, errors.New("count failed")
	}
	return int64(len(m.users)), nil
}

// Authentication and security operations
func (m *MockUserRepository) GetByCredentials(ctx context.Context, email, username string) (*entities.User, error) {
	m.incrementCall("GetByCredentials")
	if m.getShouldFail {
		return nil, errors.New("get credentials failed")
	}
	if user, exists := m.usersByEmail[email]; exists {
		return user, nil
	}
	if user, exists := m.usersByUsername[username]; exists {
		return user, nil
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) UpdatePasswordHash(ctx context.Context, userID entities.UserID, passwordHash string) error {
	m.incrementCall("UpdatePasswordHash")
	if m.updateShouldFail {
		return errors.New("update password hash failed")
	}
	if user, exists := m.users[userID]; exists {
		user.PasswordHash = passwordHash
	}
	return nil
}

func (m *MockUserRepository) UpdateLastLogin(ctx context.Context, userID entities.UserID, loginTime time.Time) error {
	m.incrementCall("UpdateLastLogin")
	if m.updateShouldFail {
		return errors.New("update last login failed")
	}
	if user, exists := m.users[userID]; exists {
		user.LastLoginAt = &loginTime
	}
	return nil
}

func (m *MockUserRepository) IncrementFailedLogins(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("IncrementFailedLogins")
	if m.updateShouldFail {
		return errors.New("increment failed logins failed")
	}
	if user, exists := m.users[userID]; exists {
		user.FailedAttempts++
	}
	return nil
}

func (m *MockUserRepository) ResetFailedLogins(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("ResetFailedLogins")
	if m.updateShouldFail {
		return errors.New("reset failed logins failed")
	}
	if user, exists := m.users[userID]; exists {
		user.FailedAttempts = 0
	}
	return nil
}

func (m *MockUserRepository) LockUser(ctx context.Context, userID entities.UserID, lockUntil time.Time) error {
	m.incrementCall("LockUser")
	if m.updateShouldFail {
		return errors.New("lock user failed")
	}
	if user, exists := m.users[userID]; exists {
		user.LockedUntil = &lockUntil
		user.Status = entities.UserStatusLocked
	}
	return nil
}

func (m *MockUserRepository) UnlockUser(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("UnlockUser")
	if m.updateShouldFail {
		return errors.New("unlock user failed")
	}
	if user, exists := m.users[userID]; exists {
		user.LockedUntil = nil
		user.Status = entities.UserStatusActive
	}
	return nil
}

// MFA operations
func (m *MockUserRepository) UpdateMFASecret(ctx context.Context, userID entities.UserID, secret string) error {
	m.incrementCall("UpdateMFASecret")
	if m.updateShouldFail {
		return errors.New("update mfa secret failed")
	}
	if user, exists := m.users[userID]; exists {
		user.MFASecret = secret
	}
	return nil
}

func (m *MockUserRepository) EnableMFA(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("EnableMFA")
	if m.updateShouldFail {
		return errors.New("enable mfa failed")
	}
	if user, exists := m.users[userID]; exists {
		user.MFAEnabled = true
	}
	return nil
}

func (m *MockUserRepository) DisableMFA(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("DisableMFA")
	if m.updateShouldFail {
		return errors.New("disable mfa failed")
	}
	if user, exists := m.users[userID]; exists {
		user.MFAEnabled = false
	}
	return nil
}

func (m *MockUserRepository) GetMFASecret(ctx context.Context, userID entities.UserID) (string, error) {
	m.incrementCall("GetMFASecret")
	if m.getShouldFail {
		return "", errors.New("get mfa secret failed")
	}
	if user, exists := m.users[userID]; exists {
		return user.MFASecret, nil
	}
	return "", errors.New("user not found")
}

// AddUserRoles adds roles to a user (stub implementation)
func (m *MockUserRepository) AddUserRoles(ctx context.Context, userID entities.UserID, roleIDs []string) error {
	m.incrementCall("AddUserRoles")
	if m.getShouldFail {
		return errors.New("add user roles failed")
	}
	return nil
}

// AnonymizeUser anonymizes user data (stub implementation)
func (m *MockUserRepository) AnonymizeUser(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("AnonymizeUser")
	if m.getShouldFail {
		return errors.New("anonymize user failed")
	}
	return nil
}

// ArchiveUsers archives users based on criteria (stub implementation)
func (m *MockUserRepository) ArchiveUsers(ctx context.Context, userIDs []string) error {
	m.incrementCall("ArchiveUsers")
	if m.getShouldFail {
		return errors.New("archive users failed")
	}
	return nil
}

// DeleteInactiveUsers deletes inactive users (stub implementation)
