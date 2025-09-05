package use_cases

import (
	"context"
	"errors"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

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

// ArchiveOldSessions archives old sessions (stub implementation)
func (m *MockSessionRepository) ArchiveOldSessions(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("ArchiveOldSessions")
	if m.getShouldFail {
		return 0, errors.New("archive old sessions failed")
	}
	return 0, nil
}

// CleanupSessionActivities cleans up old session activities (stub implementation)
func (m *MockSessionRepository) CleanupSessionActivities(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("CleanupSessionActivities")
	if m.getShouldFail {
		return 0, errors.New("cleanup session activities failed")
	}
	return 0, nil
}

// Count returns session count based on options (stub implementation)
func (m *MockSessionRepository) Count(ctx context.Context, opts repositories.SessionCountOptions) (int64, error) {
	m.incrementCall("Count")
	if m.getShouldFail {
		return 0, errors.New("count sessions failed")
	}
	return int64(len(m.sessions)), nil
}

// DeleteExpiredSessions deletes expired sessions (stub implementation)
func (m *MockSessionRepository) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	m.incrementCall("DeleteExpiredSessions")
	if m.getShouldFail {
		return 0, errors.New("delete expired sessions failed")
	}
	return 0, nil
}

// DeleteInactiveSessions deletes inactive sessions (stub implementation)
func (m *MockSessionRepository) DeleteInactiveSessions(ctx context.Context, inactiveAfter time.Duration) (int64, error) {
	m.incrementCall("DeleteInactiveSessions")
	if m.getShouldFail {
		return 0, errors.New("delete inactive sessions failed")
	}
	return 0, nil
}

// GetConcurrentSessionStats returns concurrent session statistics (stub implementation)
func (m *MockSessionRepository) GetConcurrentSessionStats(ctx context.Context) (*repositories.ConcurrentSessionStats, error) {
	m.incrementCall("GetConcurrentSessionStats")
	if m.getShouldFail {
		return nil, errors.New("get concurrent session stats failed")
	}
	return &repositories.ConcurrentSessionStats{
		CurrentConcurrentSessions:  len(m.sessions),
		MaxConcurrentSessions:      10,
		AverageConcurrentSessions:  5.0,
		ConcurrentSessionsByType:   make(map[entities.SessionType]int),
		ConcurrentSessionsByDevice: make(map[string]int),
		PeakHours:                  []int{9, 14, 19},
		Timestamp:                  time.Now(),
	}, nil
}

// Query and Filtering Methods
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
		Sessions:   sessions,
		Total:      int64(len(sessions)),
		Limit:      len(sessions),
		Offset:     0,
		HasMore:    false,
		NextCursor: "",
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
	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.DeviceID == deviceID {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

// Location and IP Address Methods
func (m *MockSessionRepository) GetSessionsByIPAddress(ctx context.Context, ipAddress string) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByIPAddress")
	if m.getShouldFail {
		return nil, errors.New("get sessions by IP address failed")
	}
	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.IPAddress.String() == ipAddress {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

func (m *MockSessionRepository) GetSessionsByLocation(ctx context.Context, country, city string) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByLocation")
	if m.getShouldFail {
		return nil, errors.New("get sessions by location failed")
	}
	return []*entities.Session{}, nil
}

// Security and Fraud Detection Methods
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

// Analytics and Reporting Methods
func (m *MockSessionRepository) GetSessionStats(ctx context.Context, from, to time.Time) (*repositories.SessionStats, error) {
	m.incrementCall("GetSessionStats")
	if m.getShouldFail {
		return nil, errors.New("get session stats failed")
	}
	return &repositories.SessionStats{}, nil
}

func (m *MockSessionRepository) GetUserSessionHistory(ctx context.Context, userID entities.UserID, limit int) ([]*repositories.SessionSummary, error) {
	m.incrementCall("GetUserSessionHistory")
	if m.getShouldFail {
		return nil, errors.New("get user session history failed")
	}
	return []*repositories.SessionSummary{}, nil
}

func (m *MockSessionRepository) GetSessionMetrics(ctx context.Context, opts repositories.SessionMetricsOptions) (*repositories.SessionMetrics, error) {
	m.incrementCall("GetSessionMetrics")
	if m.getShouldFail {
		return nil, errors.New("get session metrics failed")
	}
	return &repositories.SessionMetrics{}, nil
}

// Token Management Methods
func (m *MockSessionRepository) UpdateTokens(ctx context.Context, sessionID, accessToken, refreshToken string) error {
	m.incrementCall("UpdateTokens")
	if m.getShouldFail {
		return errors.New("update tokens failed")
	}
	if session, exists := m.sessions[entities.SessionID(sessionID)]; exists {
		session.Token = accessToken
		session.RefreshToken = refreshToken
	}
	return nil
}

func (m *MockSessionRepository) RevokeTokens(ctx context.Context, sessionID entities.SessionID) error {
	m.incrementCall("RevokeTokens")
	if m.getShouldFail {
		return errors.New("revoke tokens failed")
	}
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

// Multi-Factor Authentication Methods
func (m *MockSessionRepository) UpdateMFAVerification(ctx context.Context, sessionID entities.SessionID, verified bool) error {
	m.incrementCall("UpdateMFAVerification")
	if m.getShouldFail {
		return errors.New("update MFA verification failed")
	}
	if session, exists := m.sessions[sessionID]; exists {
		session.MFAVerified = verified
	}
	return nil
}

func (m *MockSessionRepository) GetPendingMFASessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error) {
	m.incrementCall("GetPendingMFASessions")
	if m.getShouldFail {
		return nil, errors.New("get pending MFA sessions failed")
	}
	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.UserID == userID && !session.MFAVerified {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

// Device and Location Tracking Methods
func (m *MockSessionRepository) UpdateDeviceInfo(ctx context.Context, sessionID entities.SessionID, deviceInfo *repositories.DeviceInfo) error {
	m.incrementCall("UpdateDeviceInfo")
	if m.getShouldFail {
		return errors.New("update device info failed")
	}
	return nil
}

func (m *MockSessionRepository) UpdateLocationInfo(ctx context.Context, sessionID entities.SessionID, location *repositories.LocationInfo) error {
	m.incrementCall("UpdateLocationInfo")
	if m.getShouldFail {
		return errors.New("update location info failed")
	}
	return nil
}

func (m *MockSessionRepository) GetDeviceFingerprint(ctx context.Context, sessionID entities.SessionID) (string, error) {
	m.incrementCall("GetDeviceFingerprint")
	if m.getShouldFail {
		return "", errors.New("get device fingerprint failed")
	}
	return "mock-fingerprint", nil
}
