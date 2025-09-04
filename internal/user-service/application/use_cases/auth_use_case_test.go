package use_cases

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// MockUserRepository for testing
type MockUserRepository struct {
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
	return m.callCount[method]
}

func (m *MockUserRepository) incrementCall(method string) {
	m.callCount[method]++
}

func (m *MockUserRepository) Create(ctx context.Context, user *entities.User) error {
	m.incrementCall("Create")
	if m.createShouldFail {
		return errors.New("create failed")
	}
	if _, exists := m.usersByEmail[user.Email]; exists {
		return errors.New("user with email already exists")
	}
	if _, exists := m.usersByUsername[user.Username]; exists {
		return errors.New("user with username already exists")
	}
	m.AddUser(user)
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id entities.UserID) (*entities.User, error) {
	m.incrementCall("GetByID")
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
	m.incrementCall("GetByEmail")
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
	m.incrementCall("GetByUsername")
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
	m.incrementCall("Update")
	if m.updateShouldFail {
		return errors.New("update failed")
	}
	m.AddUser(user)
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id entities.UserID) error {
	m.incrementCall("Delete")
	return nil
}

func (m *MockUserRepository) List(ctx context.Context, opts repositories.UserListOptions) (*repositories.UserListResult, error) {
	m.incrementCall("List")
	if m.listShouldFail {
		return nil, errors.New("failed to list users")
	}
	var users []*entities.User
	for _, user := range m.users {
		// Apply filters
		if opts.Status != nil && user.Status != *opts.Status {
			continue
		}
		if len(opts.RoleIDs) > 0 {
			hasRole := false
			for _, roleID := range opts.RoleIDs {
				for _, userRole := range user.RoleIDs {
					if userRole == roleID {
						hasRole = true
						break
					}
				}
			}
			if !hasRole {
				continue
			}
		}
		users = append(users, user)
	}

	// Apply pagination
	total := int64(len(users))
	start := opts.Offset
	if start >= len(users) {
		users = []*entities.User{}
	} else {
		end := start + opts.Limit
		if end > len(users) {
			end = len(users)
		}
		if opts.Limit > 0 {
			users = users[start:end]
		}
	}

	return &repositories.UserListResult{
		Users:   users,
		Total:   total,
		Limit:   opts.Limit,
		Offset:  opts.Offset,
		HasMore: opts.Limit > 0 && len(users) == opts.Limit,
	}, nil
}

// Additional methods to fully implement UserRepository interface

// Batch operations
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
		user.FailedLoginAttempts++
	}
	return nil
}

func (m *MockUserRepository) ResetFailedLogins(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("ResetFailedLogins")
	if m.updateShouldFail {
		return errors.New("reset failed logins failed")
	}
	if user, exists := m.users[userID]; exists {
		user.FailedLoginAttempts = 0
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

// Role management
func (m *MockUserRepository) AddUserRoles(ctx context.Context, userID entities.UserID, roleIDs []string) error {
	m.incrementCall("AddUserRoles")
	if m.updateShouldFail {
		return errors.New("add user roles failed")
	}
	if user, exists := m.users[userID]; exists {
		for _, roleID := range roleIDs {
			// Check if role is not already assigned
			hasRole := false
			for _, existingRole := range user.RoleIDs {
				if existingRole == roleID {
					hasRole = true
					break
				}
			}
			if !hasRole {
				user.RoleIDs = append(user.RoleIDs, roleID)
			}
		}
	}
	return nil
}

func (m *MockUserRepository) RemoveUserRoles(ctx context.Context, userID entities.UserID, roleIDs []string) error {
	m.incrementCall("RemoveUserRoles")
	if m.updateShouldFail {
		return errors.New("remove user roles failed")
	}
	if user, exists := m.users[userID]; exists {
		var newRoles []string
		for _, existingRole := range user.RoleIDs {
			shouldRemove := false
			for _, roleToRemove := range roleIDs {
				if existingRole == roleToRemove {
					shouldRemove = true
					break
				}
			}
			if !shouldRemove {
				newRoles = append(newRoles, existingRole)
			}
		}
		user.RoleIDs = newRoles
	}
	return nil
}

func (m *MockUserRepository) GetUserRoles(ctx context.Context, userID entities.UserID) ([]string, error) {
	m.incrementCall("GetUserRoles")
	if m.getShouldFail {
		return nil, errors.New("get user roles failed")
	}
	if user, exists := m.users[userID]; exists {
		return user.RoleIDs, nil
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) GetUsersWithRole(ctx context.Context, roleID string) ([]*entities.User, error) {
	m.incrementCall("GetUsersWithRole")
	if m.getShouldFail {
		return nil, errors.New("get users with role failed")
	}
	var users []*entities.User
	for _, user := range m.users {
		for _, userRole := range user.RoleIDs {
			if userRole == roleID {
				users = append(users, user)
				break
			}
		}
	}
	return users, nil
}

// Status and filtering operations
func (m *MockUserRepository) GetActiveUsers(ctx context.Context, limit, offset int) ([]*entities.User, error) {
	m.incrementCall("GetActiveUsers")
	if m.getShouldFail {
		return nil, errors.New("get active users failed")
	}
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
	if m.getShouldFail {
		return nil, errors.New("get inactive users failed")
	}
	var users []*entities.User
	for _, user := range m.users {
		if user.Status == entities.UserStatusInactive {
			users = append(users, user)
		}
	}
	return users, nil
}

func (m *MockUserRepository) GetLockedUsers(ctx context.Context) ([]*entities.User, error) {
	m.incrementCall("GetLockedUsers")
	if m.getShouldFail {
		return nil, errors.New("get locked users failed")
	}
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
	if m.getShouldFail {
		return nil, errors.New("get users by status failed")
	}
	var users []*entities.User
	for _, user := range m.users {
		if user.Status == status {
			users = append(users, user)
		}
	}
	return users, nil
}

// Analytics and reporting operations (stub implementations for testing)
func (m *MockUserRepository) GetUserStats(ctx context.Context) (*repositories.UserStats, error) {
	m.incrementCall("GetUserStats")
	if m.getShouldFail {
		return nil, errors.New("get user stats failed")
	}
	return &repositories.UserStats{
		TotalUsers:    int64(len(m.users)),
		ActiveUsers:   int64(len(m.users)),
		InactiveUsers: 0,
		LockedUsers:   0,
	}, nil
}

func (m *MockUserRepository) GetLoginStats(ctx context.Context, from, to time.Time) (*repositories.LoginStats, error) {
	m.incrementCall("GetLoginStats")
	if m.getShouldFail {
		return nil, errors.New("get login stats failed")
	}
	return &repositories.LoginStats{
		TotalLogins:      100,
		SuccessfulLogins: 95,
		FailedLogins:     5,
		UniqueUsers:      int64(len(m.users)),
	}, nil
}

func (m *MockUserRepository) GetRegistrationStats(ctx context.Context, from, to time.Time) (*repositories.RegistrationStats, error) {
	m.incrementCall("GetRegistrationStats")
	if m.getShouldFail {
		return nil, errors.New("get registration stats failed")
	}
	return &repositories.RegistrationStats{
		TotalRegistrations:     int64(len(m.users)),
		CompletedRegistrations: int64(len(m.users)),
		PendingRegistrations:   0,
	}, nil
}

func (m *MockUserRepository) GetSecurityEvents(ctx context.Context, userID entities.UserID, limit int) ([]*repositories.SecurityEvent, error) {
	m.incrementCall("GetSecurityEvents")
	if m.getShouldFail {
		return nil, errors.New("get security events failed")
	}
	return []*repositories.SecurityEvent{}, nil
}

// Cleanup operations
func (m *MockUserRepository) DeleteInactiveUsers(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("DeleteInactiveUsers")
	if m.updateShouldFail {
		return 0, errors.New("delete inactive users failed")
	}
	return 0, nil
}

func (m *MockUserRepository) ArchiveUsers(ctx context.Context, userIDs []string) error {
	m.incrementCall("ArchiveUsers")
	if m.updateShouldFail {
		return errors.New("archive users failed")
	}
	return nil
}

func (m *MockUserRepository) RestoreArchivedUsers(ctx context.Context, userIDs []string) error {
	m.incrementCall("RestoreArchivedUsers")
	if m.updateShouldFail {
		return errors.New("restore archived users failed")
	}
	return nil
}

// GDPR and compliance operations
func (m *MockUserRepository) ExportUserData(ctx context.Context, userID entities.UserID) (*repositories.UserDataExport, error) {
	m.incrementCall("ExportUserData")
	if m.getShouldFail {
		return nil, errors.New("export user data failed")
	}
	if user, exists := m.users[userID]; exists {
		return &repositories.UserDataExport{
			User:         user,
			Sessions:     []interface{}{},
			AuditLogs:    []interface{}{},
			LoginHistory: []interface{}{},
			ExportedAt:   time.Now(),
			RequestedBy:  "system",
		}, nil
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) AnonymizeUser(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("AnonymizeUser")
	if m.updateShouldFail {
		return errors.New("anonymize user failed")
	}
	if user, exists := m.users[userID]; exists {
		user.Email = "anonymized@example.com"
		user.FirstName = "Anonymized"
		user.LastName = "User"
	}
	return nil
}

func (m *MockUserRepository) GetDataRetentionCandidates(ctx context.Context, policy repositories.DataRetentionPolicy) ([]*entities.User, error) {
	m.incrementCall("GetDataRetentionCandidates")
	if m.getShouldFail {
		return nil, errors.New("get data retention candidates failed")
	}
	return []*entities.User{}, nil
}

// Email verification operations
func (m *MockUserRepository) MarkEmailVerified(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("MarkEmailVerified")
	if m.updateShouldFail {
		return errors.New("mark email verified failed")
	}
	if user, exists := m.users[userID]; exists {
		user.EmailVerified = true
	}
	return nil
}

func (m *MockUserRepository) GetUnverifiedUsers(ctx context.Context, olderThan time.Time) ([]*entities.User, error) {
	m.incrementCall("GetUnverifiedUsers")
	if m.getShouldFail {
		return nil, errors.New("get unverified users failed")
	}
	var users []*entities.User
	for _, user := range m.users {
		if !user.EmailVerified {
			users = append(users, user)
		}
	}
	return users, nil
}

// Session management integration
func (m *MockUserRepository) GetActiveSessionsCount(ctx context.Context, userID entities.UserID) (int, error) {
	m.incrementCall("GetActiveSessionsCount")
	if m.getShouldFail {
		return 0, errors.New("get active sessions count failed")
	}
	return 1, nil
}

func (m *MockUserRepository) InvalidateAllSessions(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("InvalidateAllSessions")
	if m.updateShouldFail {
		return errors.New("invalidate all sessions failed")
	}
	return nil
}

// MockSessionRepository for testing
type MockSessionRepository struct {
	sessions          map[entities.SessionID]*entities.Session
	sessionsByRefresh map[string]*entities.Session
	getShouldFail     bool
	callCount         map[string]int
}

func NewMockSessionRepository() *MockSessionRepository {
	return &MockSessionRepository{
		sessions:          make(map[entities.SessionID]*entities.Session),
		sessionsByRefresh: make(map[string]*entities.Session),
		callCount:         make(map[string]int),
	}
}

func (m *MockSessionRepository) AddSession(session *entities.Session) {
	m.sessions[session.ID] = session
	if session.RefreshToken != "" {
		m.sessionsByRefresh[session.RefreshToken] = session
	}
}

func (m *MockSessionRepository) SetGetShouldFail(fail bool) {
	m.getShouldFail = fail
}

func (m *MockSessionRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func (m *MockSessionRepository) incrementCall(method string) {
	m.callCount[method]++
}

func (m *MockSessionRepository) Create(ctx context.Context, session *entities.Session) error {
	m.incrementCall("Create")
	m.AddSession(session)
	return nil
}

func (m *MockSessionRepository) GetByID(ctx context.Context, id entities.SessionID) (*entities.Session, error) {
	m.incrementCall("GetByID")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	session, exists := m.sessions[id]
	if !exists {
		return nil, errors.New("session not found")
	}
	return session, nil
}

func (m *MockSessionRepository) GetByRefreshToken(ctx context.Context, refreshToken string) (*entities.Session, error) {
	m.incrementCall("GetByRefreshToken")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	session, exists := m.sessionsByRefresh[refreshToken]
	if !exists {
		return nil, errors.New("session not found")
	}
	return session, nil
}

func (m *MockSessionRepository) Update(ctx context.Context, session *entities.Session) error {
	m.incrementCall("Update")
	m.AddSession(session)
	return nil
}

func (m *MockSessionRepository) RevokeAllByUser(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("RevokeAllByUser")
	return nil
}

// Additional methods to fully implement SessionRepository interface

// GetByToken implementation
func (m *MockSessionRepository) GetByToken(ctx context.Context, token string) (*entities.Session, error) {
	m.incrementCall("GetByToken")
	if m.getShouldFail {
		return nil, errors.New("get by token failed")
	}
	for _, session := range m.sessions {
		if session.Token == token {
			return session, nil
		}
	}
	return nil, errors.New("session not found")
}

// Delete implementation
func (m *MockSessionRepository) Delete(ctx context.Context, id entities.SessionID) error {
	m.incrementCall("Delete")
	delete(m.sessions, id)
	return nil
}

// User session management
func (m *MockSessionRepository) GetUserSessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error) {
	m.incrementCall("GetUserSessions")
	if m.getShouldFail {
		return nil, errors.New("get user sessions failed")
	}
	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.UserID == userID {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

func (m *MockSessionRepository) GetActiveUserSessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error) {
	m.incrementCall("GetActiveUserSessions")
	if m.getShouldFail {
		return nil, errors.New("get active user sessions failed")
	}
	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.UserID == userID && session.Status == entities.SessionStatusActive {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

func (m *MockSessionRepository) DeleteUserSessions(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("DeleteUserSessions")
	for id, session := range m.sessions {
		if session.UserID == userID {
			delete(m.sessions, id)
		}
	}
	return nil
}

func (m *MockSessionRepository) DeleteUserSessionsExcept(ctx context.Context, userID, keepSessionID string) error {
	m.incrementCall("DeleteUserSessionsExcept")
	for id, session := range m.sessions {
		if string(session.UserID) == userID && string(id) != keepSessionID {
			delete(m.sessions, id)
		}
	}
	return nil
}

func (m *MockSessionRepository) CountUserActiveSessions(ctx context.Context, userID entities.UserID) (int, error) {
	m.incrementCall("CountUserActiveSessions")
	if m.getShouldFail {
		return 0, errors.New("count user active sessions failed")
	}
	count := 0
	for _, session := range m.sessions {
		if session.UserID == userID && session.Status == entities.SessionStatusActive {
			count++
		}
	}
	return count, nil
}

// Session validation and security
func (m *MockSessionRepository) ValidateSession(ctx context.Context, token string) (*entities.Session, error) {
	m.incrementCall("ValidateSession")
	if m.getShouldFail {
		return nil, errors.New("validate session failed")
	}
	return m.GetByToken(ctx, token)
}

func (m *MockSessionRepository) RefreshSession(ctx context.Context, sessionID entities.SessionID, expiresAt time.Time) error {
	m.incrementCall("RefreshSession")
	if session, exists := m.sessions[sessionID]; exists {
		session.ExpiresAt = expiresAt
	}
	return nil
}

func (m *MockSessionRepository) ExtendSession(ctx context.Context, sessionID entities.SessionID, duration time.Duration) error {
	m.incrementCall("ExtendSession")
	if session, exists := m.sessions[sessionID]; exists {
		session.ExpiresAt = session.ExpiresAt.Add(duration)
	}
	return nil
}

func (m *MockSessionRepository) RevokeSession(ctx context.Context, sessionID entities.SessionID) error {
	m.incrementCall("RevokeSession")
	if session, exists := m.sessions[sessionID]; exists {
		session.Status = entities.SessionStatusRevoked
	}
	return nil
}

func (m *MockSessionRepository) RevokeAllUserSessions(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("RevokeAllUserSessions")
	for _, session := range m.sessions {
		if session.UserID == userID {
			session.Status = entities.SessionStatusRevoked
		}
	}
	return nil
}

// Session activity tracking
func (m *MockSessionRepository) UpdateLastActivity(ctx context.Context, sessionID entities.SessionID, timestamp time.Time) error {
	m.incrementCall("UpdateLastActivity")
	if session, exists := m.sessions[sessionID]; exists {
		session.LastActivityAt = timestamp
	}
	return nil
}

func (m *MockSessionRepository) RecordActivity(ctx context.Context, sessionID entities.SessionID, activity *repositories.SessionActivity) error {
	m.incrementCall("RecordActivity")
	return nil
}

func (m *MockSessionRepository) GetSessionActivities(ctx context.Context, sessionID entities.SessionID, limit int) ([]*repositories.SessionActivity, error) {
	m.incrementCall("GetSessionActivities")
	if m.getShouldFail {
		return nil, errors.New("get session activities failed")
	}
	return []*repositories.SessionActivity{}, nil
}

// Query and filtering operations - basic stub implementations
func (m *MockSessionRepository) List(ctx context.Context, opts repositories.SessionListOptions) (*repositories.SessionListResult, error) {
	m.incrementCall("List")
	if m.getShouldFail {
		return nil, errors.New("list sessions failed")
	}
	var sessions []*entities.Session
	for _, session := range m.sessions {
		sessions = append(sessions, session)
	}
	return &repositories.SessionListResult{
		Sessions: sessions,
		Total:    int64(len(sessions)),
		Limit:    opts.Limit,
		Offset:   opts.Offset,
		HasMore:  false,
	}, nil
}

func (m *MockSessionRepository) Search(ctx context.Context, query string, opts repositories.SessionSearchOptions) ([]*entities.Session, error) {
	m.incrementCall("Search")
	if m.getShouldFail {
		return nil, errors.New("search sessions failed")
	}
	var sessions []*entities.Session
	for _, session := range m.sessions {
		sessions = append(sessions, session)
	}
	return sessions, nil
}

func (m *MockSessionRepository) Count(ctx context.Context, opts repositories.SessionCountOptions) (int64, error) {
	m.incrementCall("Count")
	if m.getShouldFail {
		return 0, errors.New("count sessions failed")
	}
	return int64(len(m.sessions)), nil
}

// Session types and filtering - stub implementations
func (m *MockSessionRepository) GetSessionsByType(ctx context.Context, sessionType entities.SessionType) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByType")
	if m.getShouldFail {
		return nil, errors.New("get sessions by type failed")
	}
	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.Type == sessionType {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

func (m *MockSessionRepository) GetSessionsByDevice(ctx context.Context, deviceID string) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByDevice")
	if m.getShouldFail {
		return nil, errors.New("get sessions by device failed")
	}
	return []*entities.Session{}, nil
}

func (m *MockSessionRepository) GetSessionsByIPAddress(ctx context.Context, ipAddress string) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByIPAddress")
	if m.getShouldFail {
		return nil, errors.New("get sessions by ip failed")
	}
	return []*entities.Session{}, nil
}

func (m *MockSessionRepository) GetSessionsByLocation(ctx context.Context, country, city string) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByLocation")
	if m.getShouldFail {
		return nil, errors.New("get sessions by location failed")
	}
	return []*entities.Session{}, nil
}

// Cleanup and maintenance operations
func (m *MockSessionRepository) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	m.incrementCall("DeleteExpiredSessions")
	if m.getShouldFail {
		return 0, errors.New("delete expired sessions failed")
	}
	return 0, nil
}

func (m *MockSessionRepository) DeleteInactiveSessions(ctx context.Context, inactiveAfter time.Duration) (int64, error) {
	m.incrementCall("DeleteInactiveSessions")
	if m.getShouldFail {
		return 0, errors.New("delete inactive sessions failed")
	}
	return 0, nil
}

func (m *MockSessionRepository) ArchiveOldSessions(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("ArchiveOldSessions")
	if m.getShouldFail {
		return 0, errors.New("archive old sessions failed")
	}
	return 0, nil
}

func (m *MockSessionRepository) CleanupSessionActivities(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("CleanupSessionActivities")
	if m.getShouldFail {
		return 0, errors.New("cleanup session activities failed")
	}
	return 0, nil
}

// Security and fraud detection operations - stub implementations
func (m *MockSessionRepository) GetSuspiciousSessions(ctx context.Context, criteria repositories.SuspiciousSessionCriteria) ([]*entities.Session, error) {
	m.incrementCall("GetSuspiciousSessions")
	if m.getShouldFail {
		return nil, errors.New("get suspicious sessions failed")
	}
	return []*entities.Session{}, nil
}

func (m *MockSessionRepository) GetSessionsByRiskScore(ctx context.Context, minRiskScore float64) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByRiskScore")
	if m.getShouldFail {
		return nil, errors.New("get sessions by risk score failed")
	}
	return []*entities.Session{}, nil
}

func (m *MockSessionRepository) RecordSecurityEvent(ctx context.Context, sessionID entities.SessionID, event *repositories.SecurityEvent) error {
	m.incrementCall("RecordSecurityEvent")
	if m.getShouldFail {
		return errors.New("record security event failed")
	}
	return nil
}

func (m *MockSessionRepository) GetSessionSecurityEvents(ctx context.Context, sessionID entities.SessionID) ([]*repositories.SecurityEvent, error) {
	m.incrementCall("GetSessionSecurityEvents")
	if m.getShouldFail {
		return nil, errors.New("get session security events failed")
	}
	return []*repositories.SecurityEvent{}, nil
}

// Analytics and reporting operations - stub implementations
func (m *MockSessionRepository) GetSessionStats(ctx context.Context, from, to time.Time) (*repositories.SessionStats, error) {
	m.incrementCall("GetSessionStats")
	if m.getShouldFail {
		return nil, errors.New("get session stats failed")
	}
	return &repositories.SessionStats{
		TotalSessions:  int64(len(m.sessions)),
		ActiveSessions: int64(len(m.sessions)),
		UniqueUsers:    int64(len(m.sessions)),
	}, nil
}

func (m *MockSessionRepository) GetUserSessionHistory(ctx context.Context, userID entities.UserID, limit int) ([]*repositories.SessionSummary, error) {
	m.incrementCall("GetUserSessionHistory")
	if m.getShouldFail {
		return nil, errors.New("get user session history failed")
	}
	return []*repositories.SessionSummary{}, nil
}

func (m *MockSessionRepository) GetConcurrentSessionStats(ctx context.Context) (*repositories.ConcurrentSessionStats, error) {
	m.incrementCall("GetConcurrentSessionStats")
	if m.getShouldFail {
		return nil, errors.New("get concurrent session stats failed")
	}
	return &repositories.ConcurrentSessionStats{
		CurrentConcurrentSessions: len(m.sessions),
		MaxConcurrentSessions:     len(m.sessions),
		Timestamp:                 time.Now(),
	}, nil
}

func (m *MockSessionRepository) GetSessionMetrics(ctx context.Context, opts repositories.SessionMetricsOptions) (*repositories.SessionMetrics, error) {
	m.incrementCall("GetSessionMetrics")
	if m.getShouldFail {
		return nil, errors.New("get session metrics failed")
	}
	return &repositories.SessionMetrics{
		CreationRate:    1.0,
		ExpirationRate:  0.1,
		AverageLifetime: time.Hour,
	}, nil
}

// Token management operations
func (m *MockSessionRepository) UpdateTokens(ctx context.Context, sessionID, accessToken, refreshToken string) error {
	m.incrementCall("UpdateTokens")
	if session, exists := m.sessions[entities.SessionID(sessionID)]; exists {
		session.Token = accessToken
		session.RefreshToken = refreshToken
	}
	return nil
}

func (m *MockSessionRepository) RevokeTokens(ctx context.Context, sessionID entities.SessionID) error {
	m.incrementCall("RevokeTokens")
	if session, exists := m.sessions[sessionID]; exists {
		session.Token = ""
		session.RefreshToken = ""
	}
	return nil
}

func (m *MockSessionRepository) ValidateRefreshToken(ctx context.Context, refreshToken string) (*entities.Session, error) {
	m.incrementCall("ValidateRefreshToken")
	if m.getShouldFail {
		return nil, errors.New("validate refresh token failed")
	}
	return m.GetByRefreshToken(ctx, refreshToken)
}

// Multi-factor authentication integration
func (m *MockSessionRepository) UpdateMFAVerification(ctx context.Context, sessionID entities.SessionID, verified bool) error {
	m.incrementCall("UpdateMFAVerification")
	if session, exists := m.sessions[sessionID]; exists {
		session.MFAVerified = verified
	}
	return nil
}

func (m *MockSessionRepository) GetPendingMFASessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error) {
	m.incrementCall("GetPendingMFASessions")
	if m.getShouldFail {
		return nil, errors.New("get pending mfa sessions failed")
	}
	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.UserID == userID && !session.MFAVerified {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

// Device and location tracking
func (m *MockSessionRepository) UpdateDeviceInfo(ctx context.Context, sessionID entities.SessionID, deviceInfo *repositories.DeviceInfo) error {
	m.incrementCall("UpdateDeviceInfo")
	return nil
}

func (m *MockSessionRepository) UpdateLocationInfo(ctx context.Context, sessionID entities.SessionID, location *repositories.LocationInfo) error {
	m.incrementCall("UpdateLocationInfo")
	return nil
}

func (m *MockSessionRepository) GetDeviceFingerprint(ctx context.Context, sessionID entities.SessionID) (string, error) {
	m.incrementCall("GetDeviceFingerprint")
	if m.getShouldFail {
		return "", errors.New("get device fingerprint failed")
	}
	return "test_fingerprint", nil
}

// MockAuditLogRepository for testing
type MockAuditLogRepository struct {
	callCount map[string]int
}

func NewMockAuditLogRepository() *MockAuditLogRepository {
	return &MockAuditLogRepository{
		callCount: make(map[string]int),
	}
}

func (m *MockAuditLogRepository) incrementCall(method string) {
	m.callCount[method]++
}

func (m *MockAuditLogRepository) Create(ctx context.Context, auditLog *entities.AuditLog) error {
	m.incrementCall("Create")
	return nil
}

// Additional methods to fully implement AuditLogRepository interface

// User-related audit logs
func (m *MockAuditLogRepository) LogUserCreation(ctx context.Context, userID, createdBy string, userData interface{}) error {
	m.incrementCall("LogUserCreation")
	return nil
}

func (m *MockAuditLogRepository) LogUserUpdate(ctx context.Context, userID, updatedBy string, oldState, newState interface{}) error {
	m.incrementCall("LogUserUpdate")
	return nil
}

func (m *MockAuditLogRepository) LogUserDeletion(ctx context.Context, userID, deletedBy string) error {
	m.incrementCall("LogUserDeletion")
	return nil
}

func (m *MockAuditLogRepository) LogUserAccess(ctx context.Context, userID, accessedBy, action string) error {
	m.incrementCall("LogUserAccess")
	return nil
}

// Authentication audit logs
func (m *MockAuditLogRepository) LogAuthenticationSuccess(ctx context.Context, userID, ipAddress, sessionID string) error {
	m.incrementCall("LogAuthenticationSuccess")
	return nil
}

func (m *MockAuditLogRepository) LogAuthenticationFailure(ctx context.Context, userID, ipAddress, reason string) error {
	m.incrementCall("LogAuthenticationFailure")
	return nil
}

func (m *MockAuditLogRepository) LogLogout(ctx context.Context, userID, sessionID string) error {
	m.incrementCall("LogLogout")
	return nil
}

func (m *MockAuditLogRepository) LogTokenRefresh(ctx context.Context, userID, sessionID string) error {
	m.incrementCall("LogTokenRefresh")
	return nil
}

func (m *MockAuditLogRepository) LogMFAFailure(ctx context.Context, userID, ipAddress string) error {
	m.incrementCall("LogMFAFailure")
	return nil
}

// Security event logs
func (m *MockAuditLogRepository) LogSecurityEvent(ctx context.Context, userID, eventType, details string) error {
	m.incrementCall("LogSecurityEvent")
	return nil
}

func (m *MockAuditLogRepository) LogPasswordChange(ctx context.Context, userID, changedBy string) error {
	m.incrementCall("LogPasswordChange")
	return nil
}

func (m *MockAuditLogRepository) LogPasswordReset(ctx context.Context, userID, resetBy string) error {
	m.incrementCall("LogPasswordReset")
	return nil
}

func (m *MockAuditLogRepository) LogAccountLocked(ctx context.Context, userID, lockedBy, reason string) error {
	m.incrementCall("LogAccountLocked")
	return nil
}

func (m *MockAuditLogRepository) LogAccountUnlocked(ctx context.Context, userID, unlockedBy string) error {
	m.incrementCall("LogAccountUnlocked")
	return nil
}

// Data access logs
func (m *MockAuditLogRepository) LogDataAccess(ctx context.Context, resource, accessedBy, action string, metadata interface{}) error {
	m.incrementCall("LogDataAccess")
	return nil
}

func (m *MockAuditLogRepository) LogDataExport(ctx context.Context, userID, exportedBy string, dataTypes []string) error {
	m.incrementCall("LogDataExport")
	return nil
}

func (m *MockAuditLogRepository) LogDataImport(ctx context.Context, importedBy string, recordCount int, dataType string) error {
	m.incrementCall("LogDataImport")
	return nil
}

// GDPR compliance logs
func (m *MockAuditLogRepository) LogGDPRAction(ctx context.Context, userID, action, requestedBy string) error {
	m.incrementCall("LogGDPRAction")
	return nil
}

func (m *MockAuditLogRepository) LogDataErasure(ctx context.Context, userID, erasedBy string) error {
	m.incrementCall("LogDataErasure")
	return nil
}

func (m *MockAuditLogRepository) LogConsentUpdate(ctx context.Context, userID, consentType string, granted bool) error {
	m.incrementCall("LogConsentUpdate")
	return nil
}

// Query operations
func (m *MockAuditLogRepository) GetUserAuditLogs(ctx context.Context, userID string, limit int) ([]repositories.AuditLog, error) {
	m.incrementCall("GetUserAuditLogs")
	return []repositories.AuditLog{}, nil
}

func (m *MockAuditLogRepository) GetAuditLogsByTimeRange(ctx context.Context, from, to time.Time) ([]repositories.AuditLog, error) {
	m.incrementCall("GetAuditLogsByTimeRange")
	return []repositories.AuditLog{}, nil
}

func (m *MockAuditLogRepository) GetAuditLogsByAction(ctx context.Context, action string, limit int) ([]repositories.AuditLog, error) {
	m.incrementCall("GetAuditLogsByAction")
	return []repositories.AuditLog{}, nil
}

func (m *MockAuditLogRepository) SearchAuditLogs(ctx context.Context, query string, filters repositories.AuditLogFilters) ([]repositories.AuditLog, error) {
	m.incrementCall("SearchAuditLogs")
	return []repositories.AuditLog{}, nil
}

// Analytics and reporting
func (m *MockAuditLogRepository) GetAuditStats(ctx context.Context, from, to time.Time) (*repositories.AuditStats, error) {
	m.incrementCall("GetAuditStats")
	return &repositories.AuditStats{
		TotalLogs:    100,
		UniqueUsers:  10,
		UniqueActors: 5,
	}, nil
}

func (m *MockAuditLogRepository) GetSecurityEvents(ctx context.Context, from, to time.Time) ([]repositories.SecurityEventSummary, error) {
	m.incrementCall("GetSecurityEvents")
	return []repositories.SecurityEventSummary{}, nil
}

func (m *MockAuditLogRepository) GetComplianceReport(ctx context.Context, reportType string, from, to time.Time) (*repositories.ComplianceReport, error) {
	m.incrementCall("GetComplianceReport")
	return &repositories.ComplianceReport{
		ReportType:      reportType,
		TotalActions:    100,
		ComplianceScore: 95.0,
		GeneratedAt:     time.Now(),
	}, nil
}

// Maintenance
func (m *MockAuditLogRepository) ArchiveOldLogs(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("ArchiveOldLogs")
	return 0, nil
}

func (m *MockAuditLogRepository) AnonymizeUserLogs(ctx context.Context, userID string) error {
	m.incrementCall("AnonymizeUserLogs")
	return nil
}

func (m *MockAuditLogRepository) ExportAuditLogs(ctx context.Context, filters repositories.AuditLogFilters) ([]byte, error) {
	m.incrementCall("ExportAuditLogs")
	return []byte{}, nil
}

// MockTransactionManager for testing
type MockTransactionManager struct {
	shouldFail bool
}

func NewMockTransactionManager() *MockTransactionManager {
	return &MockTransactionManager{}
}

func (m *MockTransactionManager) SetShouldFail(fail bool) {
	m.shouldFail = fail
}

func (m *MockTransactionManager) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	if m.shouldFail {
		return errors.New("transaction failed")
	}
	return fn(ctx)
}

// MockEventPublisher for testing
type MockEventPublisher struct {
	publishedEvents []string
	shouldFail      bool
}

func (m *MockEventPublisher) Publish(topic string, payload map[string]interface{}) error {
	if m.shouldFail {
		return errors.New("publish failed")
	}
	m.publishedEvents = append(m.publishedEvents, topic)
	return nil
}

func (m *MockEventPublisher) PublishAsync(topic string, payload map[string]interface{}) error {
	if m.shouldFail {
		return errors.New("publish async failed")
	}
	m.publishedEvents = append(m.publishedEvents, topic)
	return nil
}

func (m *MockEventPublisher) GetPublishedEvents() []string {
	return m.publishedEvents
}

func (m *MockEventPublisher) Reset() {
	m.publishedEvents = []string{}
}

// MockValidator for testing
type MockValidator struct {
	shouldFail bool
}

func (m *MockValidator) Validate(s interface{}) error {
	if m.shouldFail {
		return errors.New("validation failed")
	}
	return nil
}

func (m *MockValidator) ValidateField(field interface{}, tag string) error {
	if m.shouldFail {
		return errors.New("field validation failed")
	}
	return nil
}

// MockMFAService for testing
type MockMFAService struct {
	shouldFailGenerate bool
	shouldFailVerify   bool
	generatedSecret    string
}

func (m *MockMFAService) GenerateSecret(mfaType entities.MFAType, identifier string) (string, error) {
	if m.shouldFailGenerate {
		return "", errors.New("failed to generate secret")
	}
	m.generatedSecret = "test_secret"
	return m.generatedSecret, nil
}

func (m *MockMFAService) GenerateChallenge(mfaType entities.MFAType, secret string) (string, error) {
	if m.shouldFailGenerate {
		return "", errors.New("failed to generate challenge")
	}
	return "test_challenge", nil
}

func (m *MockMFAService) VerifyCode(mfaType entities.MFAType, secret, code string) bool {
	if m.shouldFailVerify {
		return false
	}
	return code == "123456"
}

func (m *MockMFAService) VerifyBackupCode(backupCodes []string, code string) bool {
	if m.shouldFailVerify {
		return false
	}
	for _, backupCode := range backupCodes {
		if backupCode == code {
			return true
		}
	}
	return false
}

func (m *MockMFAService) GenerateQRCode(secret, identifier string) (string, error) {
	return "qr_code_data", nil
}

func (m *MockMFAService) GenerateBackupCodes(count int) []string {
	codes := make([]string, count)
	for i := range codes {
		codes[i] = "backup_code_" + string(rune(i+48))
	}
	return codes
}

// MockGeoLocationService for testing
type MockGeoLocationService struct {
	shouldFail bool
}

func (m *MockGeoLocationService) GetLocation(ip net.IP) (*entities.SessionLocation, error) {
	if m.shouldFail {
		return nil, errors.New("geolocation failed")
	}
	return &entities.SessionLocation{
		Country:   "US",
		Region:    "CA",
		City:      "San Francisco",
		Latitude:  37.7749,
		Longitude: -122.4194,
	}, nil
}

func (m *MockGeoLocationService) IsRiskyLocation(location *entities.SessionLocation) bool {
	return false
}

func (m *MockGeoLocationService) GetISPInfo(ip net.IP) (string, string, error) {
	return "Test ISP", "AS12345", nil
}

// MockCacheRepository for testing
type MockCacheRepository struct {
	cache      map[string]interface{}
	shouldFail bool
}

func NewMockCacheRepository() *MockCacheRepository {
	return &MockCacheRepository{
		cache: make(map[string]interface{}),
	}
}

func (m *MockCacheRepository) Get(ctx context.Context, key string) (interface{}, error) {
	if m.shouldFail {
		return nil, errors.New("cache get failed")
	}
	value, exists := m.cache[key]
	if !exists {
		return nil, errors.New("key not found")
	}
	return value, nil
}

func (m *MockCacheRepository) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if m.shouldFail {
		return errors.New("cache set failed")
	}
	m.cache[key] = value
	return nil
}

func (m *MockCacheRepository) Delete(ctx context.Context, key string) error {
	if m.shouldFail {
		return errors.New("cache delete failed")
	}
	delete(m.cache, key)
	return nil
}

func (m *MockCacheRepository) Increment(ctx context.Context, key string) (int64, error) {
	if m.shouldFail {
		return 0, errors.New("cache increment failed")
	}
	if value, exists := m.cache[key]; exists {
		if count, ok := value.(int64); ok {
			m.cache[key] = count + 1
			return count + 1, nil
		} else {
			m.cache[key] = int64(1)
			return 1, nil
		}
	} else {
		m.cache[key] = int64(1)
		return 1, nil
	}
}

// Additional methods to fully implement CacheRepository interface

// Exists checks if a key exists in the cache
func (m *MockCacheRepository) Exists(ctx context.Context, key string) bool {
	_, exists := m.cache[key]
	return exists
}

// SetNX sets a key only if it doesn't exist
func (m *MockCacheRepository) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	if m.shouldFail {
		return false, errors.New("cache setnx failed")
	}
	if _, exists := m.cache[key]; exists {
		return false, nil // Key already exists
	}
	m.cache[key] = value
	return true, nil
}

// Expire sets expiration time for a key (simplified for mock)
func (m *MockCacheRepository) Expire(ctx context.Context, key string, expiration time.Duration) error {
	if m.shouldFail {
		return errors.New("cache expire failed")
	}
	// In a real implementation, this would set the expiration time
	// For testing purposes, we just check if the key exists
	if !m.Exists(ctx, key) {
		return errors.New("key not found")
	}
	return nil
}

// Legacy methods for backward compatibility
func (m *MockCacheRepository) SetExpiry(ctx context.Context, key string, ttl time.Duration) error {
	return m.Expire(ctx, key, ttl)
}

func (m *MockCacheRepository) Clear(ctx context.Context) error {
	m.cache = make(map[string]interface{})
	return nil
}

// Test helper functions
func createTestUser() *entities.User {
	creation := entities.UserCreation{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "testpassword123",
		FirstName: "Test",
		LastName:  "User",
		RoleIDs:   []string{"user"},
	}
	user, _ := entities.NewUser(creation)
	return user
}

func createTestRequestContext() RequestContext {
	return RequestContext{
		ActorID:   entities.UserID("actor123"),
		SessionID: entities.SessionID("session123"),
		IPAddress: net.IPv4(127, 0, 0, 1),
		UserAgent: "TestAgent/1.0",
		TraceID:   "trace123",
		RequestID: "request123",
	}
}

func setupAuthUseCase() (*AuthUseCase, *MockUserRepository, *MockSessionRepository, *MockAuditLogRepository, *MockCacheRepository, *MockTransactionManager, *MockEventPublisher, *MockValidator, *MockMFAService, *MockGeoLocationService) {
	userRepo := NewMockUserRepository()
	sessionRepo := NewMockSessionRepository()
	auditRepo := NewMockAuditLogRepository()
	cacheRepo := NewMockCacheRepository()
	txMgr := NewMockTransactionManager()
	eventPub := &MockEventPublisher{}
	validator := &MockValidator{}
	mfaService := &MockMFAService{}
	geoService := &MockGeoLocationService{}

	authUseCase := NewAuthUseCase(
		userRepo,
		sessionRepo,
		auditRepo,
		cacheRepo,
		txMgr,
		eventPub,
		validator,
		mfaService,
		geoService,
	)

	return authUseCase, userRepo, sessionRepo, auditRepo, cacheRepo, txMgr, eventPub, validator, mfaService, geoService
}

// Test Login method - simplified version for essential coverage
func TestAuthUseCase_Login(t *testing.T) {
	tests := []struct {
		name           string
		request        *LoginRequest
		setupMocks     func(*MockUserRepository)
		expectedError  string
		expectMFA      bool
		expectedEvents int
	}{
		{
			name: "successful_login_without_mfa",
			request: &LoginRequest{
				Email:          "test@example.com",
				Password:       "testpassword123",
				SessionType:    entities.SessionTypeWeb,
				RequestContext: createTestRequestContext(),
			},
			setupMocks: func(userRepo *MockUserRepository) {
				user := createTestUser()
				user.MFAEnabled = false
				userRepo.AddUser(user)
			},
			expectedError:  "",
			expectMFA:      false,
			expectedEvents: 1,
		},
		{
			name: "login_validation_failure",
			request: &LoginRequest{
				Email:          "",
				Password:       "",
				SessionType:    entities.SessionTypeWeb,
				RequestContext: createTestRequestContext(),
			},
			setupMocks:     func(userRepo *MockUserRepository) {},
			expectedError:  "validation failed",
			expectedEvents: 0,
		},
		{
			name: "login_user_not_found",
			request: &LoginRequest{
				Email:          "nonexistent@example.com",
				Password:       "password123",
				SessionType:    entities.SessionTypeWeb,
				RequestContext: createTestRequestContext(),
			},
			setupMocks:     func(userRepo *MockUserRepository) {},
			expectedError:  "invalid credentials",
			expectedEvents: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authUseCase, userRepo, _, _, _, _, eventPub, validator, _, _ := setupAuthUseCase()

			// Setup validation failure if needed
			if tt.expectedError == "validation failed" {
				validator.shouldFail = true
			}

			// Setup mocks
			if tt.setupMocks != nil {
				tt.setupMocks(userRepo)
			}

			// Execute login
			result, err := authUseCase.Login(context.Background(), tt.request)

			// Verify results
			if tt.expectedError != "" {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", tt.expectedError)
				} else if !contains(err.Error(), tt.expectedError) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				if result == nil {
					t.Error("Expected result, got nil")
					return
				}

				// Verify MFA requirement
				if result.MFARequired != tt.expectMFA {
					t.Errorf("Expected MFARequired=%v, got %v", tt.expectMFA, result.MFARequired)
				}
			}

			// Verify events published
			if len(eventPub.GetPublishedEvents()) != tt.expectedEvents {
				t.Errorf("Expected %d events, got %d", tt.expectedEvents, len(eventPub.GetPublishedEvents()))
			}

			// Reset for next test
			eventPub.Reset()
		})
	}
}

// Test RefreshToken method
func TestAuthUseCase_RefreshToken(t *testing.T) {
	authUseCase, userRepo, sessionRepo, _, _, _, eventPub, _, _, _ := setupAuthUseCase()

	// Setup test data
	user := createTestUser()
	userRepo.AddUser(user)

	session, _ := entities.NewSession(user.ID, entities.SessionTypeWeb, net.IPv4(127, 0, 0, 1))
	session.RefreshToken = "valid_refresh_token"
	sessionRepo.AddSession(session)

	req := &RefreshTokenRequest{
		RefreshToken:   "valid_refresh_token",
		RequestContext: createTestRequestContext(),
	}

	result, err := authUseCase.RefreshToken(context.Background(), req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected result, got nil")
	}
	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test Logout method
func TestAuthUseCase_Logout(t *testing.T) {
	authUseCase, _, sessionRepo, _, _, _, eventPub, _, _, _ := setupAuthUseCase()

	// Setup test data
	session, _ := entities.NewSession(entities.UserID("user123"), entities.SessionTypeWeb, net.IPv4(127, 0, 0, 1))
	session.ID = entities.SessionID("session123")
	sessionRepo.AddSession(session)

	req := &LogoutRequest{
		SessionID:      entities.SessionID("session123"),
		AllSessions:    false,
		RequestContext: createTestRequestContext(),
	}

	err := authUseCase.Logout(context.Background(), req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test EnableMFA method
func TestAuthUseCase_EnableMFA(t *testing.T) {
	authUseCase, userRepo, _, _, _, _, eventPub, _, _, _ := setupAuthUseCase()

	// Setup test data
	user := createTestUser()
	user.ID = entities.UserID("user123")
	userRepo.AddUser(user)

	req := &EnableMFARequest{
		UserID:           entities.UserID("user123"),
		MFAType:          entities.MFATypeTOTP,
		VerificationCode: "123456",
		RequestContext:   createTestRequestContext(),
	}

	result, err := authUseCase.EnableMFA(context.Background(), req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected result, got nil")
	}
	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test VerifyMFA method
func TestAuthUseCase_VerifyMFA(t *testing.T) {
	authUseCase, userRepo, sessionRepo, _, _, _, eventPub, _, _, _ := setupAuthUseCase()

	// Setup test data
	user := createTestUser()
	user.ID = entities.UserID("user123")
	user.MFAEnabled = true
	user.MFAType = entities.MFATypeTOTP
	user.MFASecret = "test_secret"
	userRepo.AddUser(user)

	session, _ := entities.NewSession(user.ID, entities.SessionTypeWeb, net.IPv4(127, 0, 0, 1))
	session.ID = entities.SessionID("session123")
	sessionRepo.AddSession(session)

	req := &VerifyMFARequest{
		SessionID:      entities.SessionID("session123"),
		Code:           "123456",
		BackupCode:     false,
		RequestContext: createTestRequestContext(),
	}

	result, err := authUseCase.VerifyMFA(context.Background(), req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected result, got nil")
	}
	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test helper methods
func TestAuthUseCase_HelperMethods(t *testing.T) {
	authUseCase, _, _, _, _, _, _, _, _, _ := setupAuthUseCase()

	t.Run("to_user_response", func(t *testing.T) {
		user := createTestUser()
		response := authUseCase.toUserResponse(user)

		if response.ID != user.ID {
			t.Errorf("Expected ID %s, got %s", user.ID, response.ID)
		}
		if response.Email != user.Email {
			t.Errorf("Expected email %s, got %s", user.Email, response.Email)
		}
	})

	t.Run("to_session_response", func(t *testing.T) {
		session, _ := entities.NewSession(entities.UserID("user123"), entities.SessionTypeWeb, net.IPv4(127, 0, 0, 1))
		response := authUseCase.toSessionResponse(session)

		if response.ID != session.ID {
			t.Errorf("Expected session ID %s, got %s", session.ID, response.ID)
		}
		if response.Type != session.Type {
			t.Errorf("Expected session type %s, got %s", session.Type, response.Type)
		}
	})
}

// Utility function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				findSubstring(s, substr))))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
