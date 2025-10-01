package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// MockSessionRepository implements SessionRepository interface for testing
type MockSessionRepository struct {
	sessions         map[entities.SessionID]*entities.Session
	sessionsByToken  map[string]*entities.Session
	sessionsByUser   map[entities.UserID][]*entities.Session
	sessionsByDevice map[string][]*entities.Session
	sessionsByIP     map[string][]*entities.Session
	activities       map[entities.SessionID][]*SessionActivity
	securityEvents   map[entities.SessionID][]*SecurityEvent
	lastError        error
	createShouldFail bool
	updateShouldFail bool
	deleteShouldFail bool
	getShouldFail    bool
	queryError       bool
	securityError    bool
	analyticsError   bool
	callCount        map[string]int
}

// NewMockSessionRepository creates a new mock session repository
func NewMockSessionRepository() *MockSessionRepository {
	return &MockSessionRepository{
		sessions:         make(map[entities.SessionID]*entities.Session),
		sessionsByToken:  make(map[string]*entities.Session),
		sessionsByUser:   make(map[entities.UserID][]*entities.Session),
		sessionsByDevice: make(map[string][]*entities.Session),
		sessionsByIP:     make(map[string][]*entities.Session),
		activities:       make(map[entities.SessionID][]*SessionActivity),
		securityEvents:   make(map[entities.SessionID][]*SecurityEvent),
		callCount:        make(map[string]int),
	}
}

// Helper methods for testing
func (m *MockSessionRepository) SetError(err error) {
	m.lastError = err
}

func (m *MockSessionRepository) SetCreateShouldFail(fail bool) {
	m.createShouldFail = fail
}

func (m *MockSessionRepository) SetUpdateShouldFail(fail bool) {
	m.updateShouldFail = fail
}

func (m *MockSessionRepository) SetSecurityError(fail bool) {
	m.securityError = fail
}

func (m *MockSessionRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func (m *MockSessionRepository) incrementCall(method string) {
	m.callCount[method]++
}

// Basic CRUD operations
func (m *MockSessionRepository) Create(ctx context.Context, session *entities.Session) error {
	m.incrementCall("Create")
	if m.createShouldFail {
		return errors.New("create failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	m.sessions[session.ID] = session
	m.sessionsByToken[session.Token] = session
	m.sessionsByUser[session.UserID] = append(m.sessionsByUser[session.UserID], session)
	if session.DeviceID != "" {
		m.sessionsByDevice[session.DeviceID] = append(m.sessionsByDevice[session.DeviceID], session)
	}
	if session.IPAddress != nil {
		ipStr := session.IPAddress.String()
		m.sessionsByIP[ipStr] = append(m.sessionsByIP[ipStr], session)
	}
	return nil
}

func (m *MockSessionRepository) GetByID(ctx context.Context, id entities.SessionID) (*entities.Session, error) {
	m.incrementCall("GetByID")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	if m.lastError != nil {
		return nil, m.lastError
	}

	session, exists := m.sessions[id]
	if !exists {
		return nil, errors.New("session not found")
	}
	return session, nil
}

func (m *MockSessionRepository) GetByToken(ctx context.Context, token string) (*entities.Session, error) {
	m.incrementCall("GetByToken")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	if m.lastError != nil {
		return nil, m.lastError
	}

	session, exists := m.sessionsByToken[token]
	if !exists {
		return nil, errors.New("session not found")
	}
	return session, nil
}

func (m *MockSessionRepository) Update(ctx context.Context, session *entities.Session) error {
	m.incrementCall("Update")
	if m.updateShouldFail {
		return errors.New("update failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	if _, exists := m.sessions[session.ID]; !exists {
		return errors.New("session not found")
	}

	m.sessions[session.ID] = session
	m.sessionsByToken[session.Token] = session
	return nil
}

func (m *MockSessionRepository) Delete(ctx context.Context, id entities.SessionID) error {
	m.incrementCall("Delete")
	if m.deleteShouldFail {
		return errors.New("delete failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	session, exists := m.sessions[id]
	if !exists {
		return errors.New("session not found")
	}

	delete(m.sessions, id)
	delete(m.sessionsByToken, session.Token)

	// Remove from user sessions
	userSessions := m.sessionsByUser[session.UserID]
	for i, s := range userSessions {
		if s.ID == id {
			m.sessionsByUser[session.UserID] = append(userSessions[:i], userSessions[i+1:]...)
			break
		}
	}

	return nil
}

// User session management
func (m *MockSessionRepository) GetUserSessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error) {
	m.incrementCall("GetUserSessions")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	return m.sessionsByUser[userID], nil
}

func (m *MockSessionRepository) GetActiveUserSessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error) {
	m.incrementCall("GetActiveUserSessions")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}

	var activeSessions []*entities.Session
	for _, session := range m.sessionsByUser[userID] {
		if session.Status == entities.SessionStatusActive && session.IsValid() {
			activeSessions = append(activeSessions, session)
		}
	}
	return activeSessions, nil
}

func (m *MockSessionRepository) DeleteUserSessions(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("DeleteUserSessions")
	if m.deleteShouldFail {
		return errors.New("delete failed")
	}

	sessions := m.sessionsByUser[userID]
	for _, session := range sessions {
		delete(m.sessions, session.ID)
		delete(m.sessionsByToken, session.Token)
	}
	delete(m.sessionsByUser, userID)
	return nil
}

func (m *MockSessionRepository) DeleteUserSessionsExcept(ctx context.Context, userID entities.UserID, keepSessionID string) error {
	m.incrementCall("DeleteUserSessionsExcept")
	if m.deleteShouldFail {
		return errors.New("delete failed")
	}

	sessions := m.sessionsByUser[userID]
	var keepSessions []*entities.Session

	for _, session := range sessions {
		if string(session.ID) == keepSessionID {
			keepSessions = append(keepSessions, session)
		} else {
			delete(m.sessions, session.ID)
			delete(m.sessionsByToken, session.Token)
		}
	}

	m.sessionsByUser[userID] = keepSessions
	return nil
}

func (m *MockSessionRepository) CountUserActiveSessions(ctx context.Context, userID entities.UserID) (int, error) {
	m.incrementCall("CountUserActiveSessions")
	if m.getShouldFail {
		return 0, errors.New("count failed")
	}

	count := 0
	for _, session := range m.sessionsByUser[userID] {
		if session.Status == entities.SessionStatusActive && session.IsValid() {
			count++
		}
	}
	return count, nil
}

// Session validation and security
func (m *MockSessionRepository) ValidateSession(ctx context.Context, token string) (*entities.Session, error) {
	m.incrementCall("ValidateSession")
	if m.securityError {
		return nil, errors.New("validation failed")
	}

	session, exists := m.sessionsByToken[token]
	if !exists {
		return nil, errors.New("session not found")
	}

	if !session.IsValid() {
		return nil, errors.New("session expired")
	}

	return session, nil
}

func (m *MockSessionRepository) RefreshSession(ctx context.Context, sessionID entities.SessionID, expiresAt time.Time) error {
	m.incrementCall("RefreshSession")
	if m.updateShouldFail {
		return errors.New("refresh failed")
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return errors.New("session not found")
	}

	session.ExpiresAt = expiresAt
	session.RefreshCount++
	return nil
}

func (m *MockSessionRepository) ExtendSession(ctx context.Context, sessionID entities.SessionID, duration time.Duration) error {
	m.incrementCall("ExtendSession")
	if m.updateShouldFail {
		return errors.New("extend failed")
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return errors.New("session not found")
	}

	session.ExpiresAt = session.ExpiresAt.Add(duration)
	return nil
}

func (m *MockSessionRepository) RevokeSession(ctx context.Context, sessionID entities.SessionID) error {
	m.incrementCall("RevokeSession")
	if m.updateShouldFail {
		return errors.New("revoke failed")
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return errors.New("session not found")
	}

	session.Status = entities.SessionStatusRevoked
	return nil
}

func (m *MockSessionRepository) RevokeAllUserSessions(ctx context.Context, userID entities.UserID) error {
	m.incrementCall("RevokeAllUserSessions")
	if m.updateShouldFail {
		return errors.New("revoke all failed")
	}

	for _, session := range m.sessionsByUser[userID] {
		session.Status = entities.SessionStatusRevoked
	}
	return nil
}

func (m *MockSessionRepository) RevokeAllByUser(ctx context.Context, userID entities.UserID) error {
	return m.RevokeAllUserSessions(ctx, userID)
}

// Session activity tracking
func (m *MockSessionRepository) UpdateLastActivity(ctx context.Context, sessionID entities.SessionID, timestamp time.Time) error {
	m.incrementCall("UpdateLastActivity")
	if m.updateShouldFail {
		return errors.New("activity update failed")
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return errors.New("session not found")
	}

	session.LastActivityAt = timestamp
	return nil
}

func (m *MockSessionRepository) RecordActivity(ctx context.Context, sessionID entities.SessionID, activity *SessionActivity) error {
	m.incrementCall("RecordActivity")
	if m.updateShouldFail {
		return errors.New("record activity failed")
	}

	m.activities[sessionID] = append(m.activities[sessionID], activity)
	return nil
}

func (m *MockSessionRepository) GetSessionActivities(ctx context.Context, sessionID entities.SessionID, limit int) ([]*SessionActivity, error) {
	m.incrementCall("GetSessionActivities")
	if m.getShouldFail {
		return nil, errors.New("get activities failed")
	}

	activities := m.activities[sessionID]
	if limit > 0 && len(activities) > limit {
		activities = activities[:limit]
	}
	return activities, nil
}

// Query and filtering
func (m *MockSessionRepository) List(ctx context.Context, opts SessionListOptions) (*SessionListResult, error) {
	m.incrementCall("List")
	if m.queryError {
		return nil, errors.New("list failed")
	}

	var sessions []*entities.Session
	for _, session := range m.sessions {
		sessions = append(sessions, session)
	}

	return &SessionListResult{
		Sessions: sessions,
		Total:    int64(len(sessions)),
		Limit:    opts.Limit,
		Offset:   opts.Offset,
		HasMore:  false,
	}, nil
}

func (m *MockSessionRepository) Search(ctx context.Context, query string, opts SessionSearchOptions) ([]*entities.Session, error) {
	m.incrementCall("Search")
	if m.queryError {
		return nil, errors.New("search failed")
	}
	return nil, nil
}

func (m *MockSessionRepository) Count(ctx context.Context, opts SessionCountOptions) (int64, error) {
	m.incrementCall("Count")
	if m.queryError {
		return 0, errors.New("count failed")
	}
	return int64(len(m.sessions)), nil
}

// Session types and devices
func (m *MockSessionRepository) GetSessionsByType(ctx context.Context, sessionType entities.SessionType) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByType")
	if m.queryError {
		return nil, errors.New("get by type failed")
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
	if m.queryError {
		return nil, errors.New("get by device failed")
	}
	return m.sessionsByDevice[deviceID], nil
}

func (m *MockSessionRepository) GetSessionsByIPAddress(ctx context.Context, ipAddress string) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByIPAddress")
	if m.queryError {
		return nil, errors.New("get by IP failed")
	}
	return m.sessionsByIP[ipAddress], nil
}

func (m *MockSessionRepository) GetSessionsByLocation(ctx context.Context, country, city string) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByLocation")
	if m.queryError {
		return nil, errors.New("get by location failed")
	}

	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.Location != nil &&
			(country == "" || session.Location.Country == country) &&
			(city == "" || session.Location.City == city) {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

// Cleanup and maintenance
func (m *MockSessionRepository) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	m.incrementCall("DeleteExpiredSessions")
	if m.deleteShouldFail {
		return 0, errors.New("cleanup failed")
	}

	var deleted int64
	for id, session := range m.sessions {
		if session.Status == entities.SessionStatusExpired || !session.IsValid() {
			delete(m.sessions, id)
			delete(m.sessionsByToken, session.Token)
			deleted++
		}
	}
	return deleted, nil
}

func (m *MockSessionRepository) DeleteInactiveSessions(ctx context.Context, inactiveAfter time.Duration) (int64, error) {
	m.incrementCall("DeleteInactiveSessions")
	if m.deleteShouldFail {
		return 0, errors.New("cleanup failed")
	}

	cutoff := time.Now().Add(-inactiveAfter)
	var deleted int64

	for id, session := range m.sessions {
		if session.LastActivityAt.Before(cutoff) {
			delete(m.sessions, id)
			delete(m.sessionsByToken, session.Token)
			deleted++
		}
	}
	return deleted, nil
}

func (m *MockSessionRepository) ArchiveOldSessions(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("ArchiveOldSessions")
	return 0, nil
}

func (m *MockSessionRepository) CleanupSessionActivities(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("CleanupSessionActivities")
	return 0, nil
}

// Security and fraud detection
func (m *MockSessionRepository) GetSuspiciousSessions(ctx context.Context, criteria SuspiciousSessionCriteria) ([]*entities.Session, error) {
	m.incrementCall("GetSuspiciousSessions")
	if m.securityError {
		return nil, errors.New("security query failed")
	}

	var suspicious []*entities.Session
	for _, session := range m.sessions {
		if session.SecurityMetadata.RiskScore >= float32(criteria.MinRiskScore) {
			suspicious = append(suspicious, session)
		}
	}
	return suspicious, nil
}

func (m *MockSessionRepository) GetSessionsByRiskScore(ctx context.Context, minRiskScore float64) ([]*entities.Session, error) {
	m.incrementCall("GetSessionsByRiskScore")
	if m.securityError {
		return nil, errors.New("risk query failed")
	}

	var sessions []*entities.Session
	for _, session := range m.sessions {
		if session.SecurityMetadata.RiskScore >= float32(minRiskScore) {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

func (m *MockSessionRepository) RecordSecurityEvent(ctx context.Context, sessionID entities.SessionID, event *SecurityEvent) error {
	m.incrementCall("RecordSecurityEvent")
	if m.securityError {
		return errors.New("security event record failed")
	}

	m.securityEvents[sessionID] = append(m.securityEvents[sessionID], event)
	return nil
}

func (m *MockSessionRepository) GetSessionSecurityEvents(ctx context.Context, sessionID entities.SessionID) ([]*SecurityEvent, error) {
	m.incrementCall("GetSessionSecurityEvents")
	if m.securityError {
		return nil, errors.New("security events get failed")
	}
	return m.securityEvents[sessionID], nil
}

// Analytics and reporting
func (m *MockSessionRepository) GetSessionStats(ctx context.Context, from, to time.Time) (*SessionStats, error) {
	m.incrementCall("GetSessionStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &SessionStats{TotalSessions: int64(len(m.sessions))}, nil
}

func (m *MockSessionRepository) GetUserSessionHistory(ctx context.Context, userID entities.UserID, limit int) ([]*SessionSummary, error) {
	m.incrementCall("GetUserSessionHistory")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return []*SessionSummary{}, nil
}

func (m *MockSessionRepository) GetConcurrentSessionStats(ctx context.Context) (*ConcurrentSessionStats, error) {
	m.incrementCall("GetConcurrentSessionStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &ConcurrentSessionStats{}, nil
}

func (m *MockSessionRepository) GetSessionMetrics(ctx context.Context, opts SessionMetricsOptions) (*SessionMetrics, error) {
	m.incrementCall("GetSessionMetrics")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &SessionMetrics{}, nil
}

// Token management
func (m *MockSessionRepository) GetByRefreshToken(ctx context.Context, refreshToken string) (*entities.Session, error) {
	m.incrementCall("GetByRefreshToken")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}

	for _, session := range m.sessions {
		if session.RefreshToken == refreshToken {
			return session, nil
		}
	}
	return nil, errors.New("session not found")
}

func (m *MockSessionRepository) UpdateTokens(ctx context.Context, sessionID entities.SessionID, accessToken, refreshToken string) error {
	m.incrementCall("UpdateTokens")
	if m.updateShouldFail {
		return errors.New("token update failed")
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return errors.New("session not found")
	}

	// Update token mappings
	delete(m.sessionsByToken, session.Token)
	session.Token = accessToken
	session.RefreshToken = refreshToken
	m.sessionsByToken[accessToken] = session

	return nil
}

func (m *MockSessionRepository) RevokeTokens(ctx context.Context, sessionID entities.SessionID) error {
	m.incrementCall("RevokeTokens")
	if m.updateShouldFail {
		return errors.New("token revoke failed")
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return errors.New("session not found")
	}

	delete(m.sessionsByToken, session.Token)
	session.Token = ""
	session.RefreshToken = ""
	session.Status = entities.SessionStatusRevoked

	return nil
}

func (m *MockSessionRepository) ValidateRefreshToken(ctx context.Context, refreshToken string) (*entities.Session, error) {
	m.incrementCall("ValidateRefreshToken")
	if m.securityError {
		return nil, errors.New("validation failed")
	}

	for _, session := range m.sessions {
		if session.RefreshToken == refreshToken && session.IsValid() {
			return session, nil
		}
	}
	return nil, errors.New("invalid refresh token")
}

// MFA integration
func (m *MockSessionRepository) UpdateMFAVerification(ctx context.Context, sessionID entities.SessionID, verified bool) error {
	m.incrementCall("UpdateMFAVerification")
	if m.updateShouldFail {
		return errors.New("MFA update failed")
	}

	session, exists := m.sessions[sessionID]
	if !exists {
		return errors.New("session not found")
	}

	session.MFAVerified = verified
	if verified {
		now := time.Now()
		session.MFAVerifiedAt = &now
	}

	return nil
}

func (m *MockSessionRepository) GetPendingMFASessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error) {
	m.incrementCall("GetPendingMFASessions")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}

	var pending []*entities.Session
	for _, session := range m.sessionsByUser[userID] {
		if session.Status == entities.SessionStatusActive && !session.MFAVerified {
			pending = append(pending, session)
		}
	}
	return pending, nil
}

// Device and location tracking
func (m *MockSessionRepository) UpdateDeviceInfo(ctx context.Context, sessionID entities.SessionID, deviceInfo *DeviceInfo) error {
	m.incrementCall("UpdateDeviceInfo")
	return nil
}

func (m *MockSessionRepository) UpdateLocationInfo(ctx context.Context, sessionID entities.SessionID, location *LocationInfo) error {
	m.incrementCall("UpdateLocationInfo")
	return nil
}

func (m *MockSessionRepository) GetDeviceFingerprint(ctx context.Context, sessionID entities.SessionID) (string, error) {
	m.incrementCall("GetDeviceFingerprint")
	return "fingerprint123", nil
}
