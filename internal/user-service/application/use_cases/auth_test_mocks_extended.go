package use_cases

import (
	"context"
	"errors"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// DeleteInactiveUsers deletes inactive users (stub implementation)
func (m *MockUserRepository) DeleteInactiveUsers(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("DeleteInactiveUsers")
	if m.getShouldFail {
		return 0, errors.New("delete inactive users failed")
	}
	return 0, nil
}

// ExportUserData exports user data for GDPR compliance (stub implementation)
func (m *MockUserRepository) ExportUserData(ctx context.Context, userID entities.UserID) (*repositories.UserDataExport, error) {
	m.incrementCall("ExportUserData")
	if m.getShouldFail {
		return nil, errors.New("export user data failed")
	}
	// Return mock data export
	return &repositories.UserDataExport{}, nil
}

// GetActiveSessionsCount returns the number of active sessions for a user
func (m *MockUserRepository) GetActiveSessionsCount(ctx context.Context, userID entities.UserID) (int, error) {
	m.incrementCall("GetActiveSessionsCount")
	if m.getShouldFail {
		return 0, errors.New("get active sessions count failed")
	}
	return 2, nil
}

// GetActiveUsers returns all active users with pagination
func (m *MockUserRepository) GetActiveUsers(ctx context.Context, limit int, offset int) ([]*entities.User, error) {
	m.incrementCall("GetActiveUsers")
	if m.getShouldFail {
		return nil, errors.New("get active users failed")
	}
	var activeUsers []*entities.User
	for _, user := range m.users {
		if user.Status == entities.UserStatusActive {
			activeUsers = append(activeUsers, user)
		}
	}
	// Apply pagination
	if offset >= len(activeUsers) {
		return []*entities.User{}, nil
	}
	end := offset + limit
	if end > len(activeUsers) {
		end = len(activeUsers)
	}
	return activeUsers[offset:end], nil
}

// GetDataRetentionCandidates returns users that are candidates for data retention cleanup
func (m *MockUserRepository) GetDataRetentionCandidates(ctx context.Context, policy repositories.DataRetentionPolicy) ([]*entities.User, error) {
	m.incrementCall("GetDataRetentionCandidates")
	if m.getShouldFail {
		return nil, errors.New("get data retention candidates failed")
	}
	var candidates []*entities.User
	for _, user := range m.users {
		if user.Status == entities.UserStatusInactive {
			candidates = append(candidates, user)
		}
	}
	return candidates, nil
}

// GetInactiveUsers returns all inactive users since a certain time
func (m *MockUserRepository) GetInactiveUsers(ctx context.Context, since time.Time) ([]*entities.User, error) {
	m.incrementCall("GetInactiveUsers")
	if m.getShouldFail {
		return nil, errors.New("get inactive users failed")
	}
	var inactiveUsers []*entities.User
	for _, user := range m.users {
		if user.Status == entities.UserStatusInactive && user.UpdatedAt.Before(since) {
			inactiveUsers = append(inactiveUsers, user)
		}
	}
	return inactiveUsers, nil
}

// GetLockedUsers returns all locked users
func (m *MockUserRepository) GetLockedUsers(ctx context.Context) ([]*entities.User, error) {
	m.incrementCall("GetLockedUsers")
	if m.getShouldFail {
		return nil, errors.New("get locked users failed")
	}
	var lockedUsers []*entities.User
	for _, user := range m.users {
		if user.Status == entities.UserStatusLocked {
			lockedUsers = append(lockedUsers, user)
		}
	}
	return lockedUsers, nil
}

// GetLoginStats returns login statistics for a time range
func (m *MockUserRepository) GetLoginStats(ctx context.Context, from time.Time, to time.Time) (*repositories.LoginStats, error) {
	m.incrementCall("GetLoginStats")
	if m.getShouldFail {
		return nil, errors.New("get login stats failed")
	}
	return &repositories.LoginStats{
		TotalLogins:      10,
		SuccessfulLogins: 8,
		FailedLogins:     2,
		UniqueUsers:      1,
		LoginsByDay:      make(map[string]int64),
		LoginsByHour:     make(map[int]int64),
		LoginsByCountry:  make(map[string]int64),
		SecurityEvents:   0,
	}, nil
}

// GetRegistrationStats returns user registration statistics for a time range
func (m *MockUserRepository) GetRegistrationStats(ctx context.Context, from time.Time, to time.Time) (*repositories.RegistrationStats, error) {
	m.incrementCall("GetRegistrationStats")
	if m.getShouldFail {
		return nil, errors.New("get registration stats failed")
	}
	return &repositories.RegistrationStats{
		TotalRegistrations:     5,
		CompletedRegistrations: 4,
		PendingRegistrations:   1,
		RegistrationsByDay:     make(map[string]int64),
		RegistrationsBySource:  make(map[string]int64),
		EmailVerificationRate:  0.8,
	}, nil
}

// GetSecurityEvents returns security events for a user with limit
func (m *MockUserRepository) GetSecurityEvents(ctx context.Context, userID entities.UserID, limit int) ([]*repositories.SecurityEvent, error) {
	m.incrementCall("GetSecurityEvents")
	if m.getShouldFail {
		return nil, errors.New("get security events failed")
	}
	return []*repositories.SecurityEvent{}, nil
}

// GetUnverifiedUsers returns all unverified users
func (m *MockUserRepository) GetUnverifiedUsers(ctx context.Context, olderThan time.Time) ([]*entities.User, error) {
	m.incrementCall("GetUnverifiedUsers")
	if m.getShouldFail {
		return nil, errors.New("get unverified users failed")
	}
	var unverifiedUsers []*entities.User
	for _, user := range m.users {
		if !user.EmailVerified && user.CreatedAt.Before(olderThan) {
			unverifiedUsers = append(unverifiedUsers, user)
		}
	}
	return unverifiedUsers, nil
}

// GetUserRoles returns roles associated with a user
func (m *MockUserRepository) GetUserRoles(ctx context.Context, userID entities.UserID) ([]string, error) {
	m.incrementCall("GetUserRoles")
	if m.getShouldFail {
		return nil, errors.New("get user roles failed")
	}
	return []string{"user", "viewer"}, nil
}

// GetUserStats returns user statistics
func (m *MockUserRepository) GetUserStats(ctx context.Context) (*repositories.UserStats, error) {
	m.incrementCall("GetUserStats")
	if m.getShouldFail {
		return nil, errors.New("get user stats failed")
	}
	return &repositories.UserStats{
		TotalUsers:      int64(len(m.users)),
		ActiveUsers:     int64(len(m.users) / 2),
		InactiveUsers:   int64(len(m.users) / 4),
		LockedUsers:     int64(len(m.users) / 10),
		MFAEnabledUsers: int64(len(m.users) / 3),
		UsersByStatus:   make(map[entities.UserStatus]int64),
		UsersByRole:     make(map[string]int64),
		RecentLogins:    int64(len(m.users) / 2),
		FailedLogins:    5,
		CreatedToday:    2,
	}, nil
}

// GetUsersByStatus returns users filtered by status
func (m *MockUserRepository) GetUsersByStatus(ctx context.Context, status entities.UserStatus) ([]*entities.User, error) {
	m.incrementCall("GetUsersByStatus")
	if m.getShouldFail {
		return nil, errors.New("get users by status failed")
	}
	var filteredUsers []*entities.User
	for _, user := range m.users {
		if user.Status == status {
			filteredUsers = append(filteredUsers, user)
		}
	}
	return filteredUsers, nil
}

// GetUsersWithRole returns users with a specific role
func (m *MockUserRepository) GetUsersWithRole(ctx context.Context, roleID string) ([]*entities.User, error) {
	m.incrementCall("GetUsersWithRole")
	if m.getShouldFail {
		return nil, errors.New("get users with role failed")
	}
	var usersWithRole []*entities.User
	for _, user := range m.users {
		// Mock logic - return some users for admin role, fewer for others
		if roleID == "admin" && len(usersWithRole) < 2 {
			usersWithRole = append(usersWithRole, user)
		} else if roleID != "admin" && len(usersWithRole) < 5 {
			usersWithRole = append(usersWithRole, user)
		}
	}
	return usersWithRole, nil
}

// InvalidateAllSessions invalidates all sessions for a user
func (m *MockUserRepository) InvalidateAllSessions(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("InvalidateAllSessions")
	if m.getShouldFail {
		return errors.New("invalidate all sessions failed")
	}
	return nil
}

// MarkEmailVerified marks a user's email as verified
func (m *MockUserRepository) MarkEmailVerified(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("MarkEmailVerified")
	if m.getShouldFail {
		return errors.New("mark email verified failed")
	}
	if user, exists := m.users[userID]; exists {
		user.EmailVerified = true
	}
	return nil
}

// RemoveUserRoles removes roles from a user
func (m *MockUserRepository) RemoveUserRoles(ctx context.Context, userID entities.UserID, roleIDs []string) error {
	m.incrementCall("RemoveUserRoles")
	if m.getShouldFail {
		return errors.New("remove user roles failed")
	}
	return nil
}

// SendPasswordResetEmail sends password reset email
func (m *MockUserRepository) SendPasswordResetEmail(ctx context.Context, userID entities.UserID, token string) error {
	m.incrementCall("SendPasswordResetEmail")
	if m.getShouldFail {
		return errors.New("send password reset email failed")
	}
	return nil
}

// SetLastActiveTime updates user's last active time
func (m *MockUserRepository) SetLastActiveTime(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("SetLastActiveTime")
	if m.getShouldFail {
		return errors.New("set last active time failed")
	}
	return nil
}

// UpdateFailedLoginCount updates failed login count
func (m *MockUserRepository) UpdateFailedLoginCount(ctx context.Context, userID entities.UserID, count int) error {
	m.incrementCall("UpdateFailedLoginCount")
	if m.getShouldFail {
		return errors.New("update failed login count failed")
	}
	return nil
}

// UpdatePassword updates user password
func (m *MockUserRepository) UpdatePassword(ctx context.Context, userID entities.UserID, hashedPassword string) error {
	m.incrementCall("UpdatePassword")
	if m.getShouldFail {
		return errors.New("update password failed")
	}
	return nil
}

// VerifyPasswordResetToken verifies password reset token
func (m *MockUserRepository) VerifyPasswordResetToken(ctx context.Context, token string) (entities.UserID, error) {
	m.incrementCall("VerifyPasswordResetToken")
	if m.getShouldFail {
		return "", errors.New("verify password reset token failed")
	}
	return entities.UserID("test-user"), nil
}

// RestoreArchivedUsers restores archived users
func (m *MockUserRepository) RestoreArchivedUsers(ctx context.Context, userIDs []string) error {
	m.incrementCall("RestoreArchivedUsers")
	if m.getShouldFail {
		return errors.New("restore archived users failed")
	}
	return nil
}
