package repositories

import (
	"context"
	"errors"
	"net"
	"testing"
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

// Query and filtering - simplified implementations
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

// Analytics and reporting - stub implementations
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

// Device and location tracking - stub implementations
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

// Test Functions

func TestMockSessionRepository_BasicCRUD(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()

	// Create test session
	userID := entities.UserID("usr_test")
	ip := net.IPv4(127, 0, 0, 1)
	session, err := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	if err != nil {
		t.Fatalf("Failed to create session: %v", err)
	}

	// Test Create
	err = repo.Create(ctx, session)
	if err != nil {
		t.Errorf("Unexpected error creating session: %v", err)
	}

	// Test GetByID
	retrieved, err := repo.GetByID(ctx, session.ID)
	if err != nil {
		t.Errorf("Unexpected error getting session by ID: %v", err)
	}
	if retrieved.ID != session.ID {
		t.Errorf("Expected session ID %s, got %s", session.ID, retrieved.ID)
	}

	// Test GetByToken
	retrieved, err = repo.GetByToken(ctx, session.Token)
	if err != nil {
		t.Errorf("Unexpected error getting session by token: %v", err)
	}
	if retrieved.Token != session.Token {
		t.Errorf("Expected token %s, got %s", session.Token, retrieved.Token)
	}

	// Test Update
	session.UserAgent = "Updated User Agent"
	err = repo.Update(ctx, session)
	if err != nil {
		t.Errorf("Unexpected error updating session: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, session.ID)
	if retrieved.UserAgent != "Updated User Agent" {
		t.Errorf("Expected updated user agent, got %s", retrieved.UserAgent)
	}

	// Test Delete
	err = repo.Delete(ctx, session.ID)
	if err != nil {
		t.Errorf("Unexpected error deleting session: %v", err)
	}

	// Test getting deleted session should fail
	_, err = repo.GetByID(ctx, session.ID)
	if err == nil {
		t.Error("Expected error getting deleted session")
	}
}

func TestMockSessionRepository_UserSessionManagement(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_session_test")
	ip := net.IPv4(127, 0, 0, 1)

	// Create multiple sessions for the user
	var sessions []*entities.Session
	for i := 0; i < 3; i++ {
		session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
		repo.Create(ctx, session)
		sessions = append(sessions, session)
	}

	// Test GetUserSessions
	userSessions, err := repo.GetUserSessions(ctx, userID)
	if err != nil {
		t.Errorf("Unexpected error getting user sessions: %v", err)
	}
	if len(userSessions) != 3 {
		t.Errorf("Expected 3 sessions, got %d", len(userSessions))
	}

	// Test GetActiveUserSessions
	activeSessions, err := repo.GetActiveUserSessions(ctx, userID)
	if err != nil {
		t.Errorf("Unexpected error getting active user sessions: %v", err)
	}
	if len(activeSessions) != 3 {
		t.Errorf("Expected 3 active sessions, got %d", len(activeSessions))
	}

	// Test CountUserActiveSessions
	count, err := repo.CountUserActiveSessions(ctx, userID)
	if err != nil {
		t.Errorf("Unexpected error counting active sessions: %v", err)
	}
	if count != 3 {
		t.Errorf("Expected count 3, got %d", count)
	}

	// Test DeleteUserSessionsExcept
	keepSessionID := string(sessions[0].ID)
	err = repo.DeleteUserSessionsExcept(ctx, userID, keepSessionID)
	if err != nil {
		t.Errorf("Unexpected error deleting sessions except one: %v", err)
	}

	remainingSessions, _ := repo.GetUserSessions(ctx, userID)
	if len(remainingSessions) != 1 {
		t.Errorf("Expected 1 remaining session, got %d", len(remainingSessions))
	}
	if string(remainingSessions[0].ID) != keepSessionID {
		t.Error("Wrong session kept")
	}

	// Test DeleteUserSessions
	err = repo.DeleteUserSessions(ctx, userID)
	if err != nil {
		t.Errorf("Unexpected error deleting all user sessions: %v", err)
	}

	userSessions, _ = repo.GetUserSessions(ctx, userID)
	if len(userSessions) != 0 {
		t.Errorf("Expected 0 sessions after deletion, got %d", len(userSessions))
	}
}

func TestMockSessionRepository_SessionValidation(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_validation")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	repo.Create(ctx, session)

	// Test ValidateSession with valid session
	validated, err := repo.ValidateSession(ctx, session.Token)
	if err != nil {
		t.Errorf("Unexpected error validating session: %v", err)
	}
	if validated.ID != session.ID {
		t.Error("Validation returned wrong session")
	}

	// Test ValidateSession with invalid token
	_, err = repo.ValidateSession(ctx, "invalid_token")
	if err == nil {
		t.Error("Expected error validating invalid token")
	}

	// Test session refresh
	newExpiry := time.Now().Add(2 * time.Hour)
	err = repo.RefreshSession(ctx, session.ID, newExpiry)
	if err != nil {
		t.Errorf("Unexpected error refreshing session: %v", err)
	}

	// Test session extension
	err = repo.ExtendSession(ctx, session.ID, 1*time.Hour)
	if err != nil {
		t.Errorf("Unexpected error extending session: %v", err)
	}

	// Test session revocation
	err = repo.RevokeSession(ctx, session.ID)
	if err != nil {
		t.Errorf("Unexpected error revoking session: %v", err)
	}

	retrieved, _ := repo.GetByID(ctx, session.ID)
	if retrieved.Status != entities.SessionStatusRevoked {
		t.Errorf("Expected session status to be revoked, got %s", retrieved.Status)
	}
}

func TestMockSessionRepository_ActivityTracking(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_activity")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	repo.Create(ctx, session)

	// Test UpdateLastActivity
	activityTime := time.Now()
	err := repo.UpdateLastActivity(ctx, session.ID, activityTime)
	if err != nil {
		t.Errorf("Unexpected error updating last activity: %v", err)
	}

	retrieved, _ := repo.GetByID(ctx, session.ID)
	if !retrieved.LastActivityAt.Equal(activityTime) {
		t.Error("Last activity time not updated correctly")
	}

	// Test RecordActivity
	activity := &SessionActivity{
		ID:           "activity_1",
		SessionID:    string(session.ID),
		ActivityType: "page_view",
		Description:  "User viewed dashboard",
		Timestamp:    time.Now(),
	}

	err = repo.RecordActivity(ctx, session.ID, activity)
	if err != nil {
		t.Errorf("Unexpected error recording activity: %v", err)
	}

	// Test GetSessionActivities
	activities, err := repo.GetSessionActivities(ctx, session.ID, 10)
	if err != nil {
		t.Errorf("Unexpected error getting activities: %v", err)
	}
	if len(activities) != 1 {
		t.Errorf("Expected 1 activity, got %d", len(activities))
	}
	if activities[0].ID != "activity_1" {
		t.Error("Wrong activity returned")
	}
}

func TestMockSessionRepository_TokenManagement(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_tokens")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	repo.Create(ctx, session)

	// Test GetByRefreshToken
	retrieved, err := repo.GetByRefreshToken(ctx, session.RefreshToken)
	if err != nil {
		t.Errorf("Unexpected error getting by refresh token: %v", err)
	}
	if retrieved.ID != session.ID {
		t.Error("Wrong session returned for refresh token")
	}

	// Test UpdateTokens
	newAccessToken := "new_access_token"
	newRefreshToken := "new_refresh_token"
	err = repo.UpdateTokens(ctx, session.ID, newAccessToken, newRefreshToken)
	if err != nil {
		t.Errorf("Unexpected error updating tokens: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, session.ID)
	if retrieved.Token != newAccessToken {
		t.Errorf("Expected new access token %s, got %s", newAccessToken, retrieved.Token)
	}
	if retrieved.RefreshToken != newRefreshToken {
		t.Errorf("Expected new refresh token %s, got %s", newRefreshToken, retrieved.RefreshToken)
	}

	// Test ValidateRefreshToken
	validated, err := repo.ValidateRefreshToken(ctx, newRefreshToken)
	if err != nil {
		t.Errorf("Unexpected error validating refresh token: %v", err)
	}
	if validated.ID != session.ID {
		t.Error("Refresh token validation returned wrong session")
	}

	// Test RevokeTokens
	err = repo.RevokeTokens(ctx, session.ID)
	if err != nil {
		t.Errorf("Unexpected error revoking tokens: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, session.ID)
	if retrieved.Token != "" || retrieved.RefreshToken != "" {
		t.Error("Tokens not cleared after revocation")
	}
	if retrieved.Status != entities.SessionStatusRevoked {
		t.Error("Session not marked as revoked")
	}
}

func TestMockSessionRepository_MFAIntegration(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_mfa")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	repo.Create(ctx, session)

	// Test UpdateMFAVerification
	err := repo.UpdateMFAVerification(ctx, session.ID, true)
	if err != nil {
		t.Errorf("Unexpected error updating MFA verification: %v", err)
	}

	retrieved, _ := repo.GetByID(ctx, session.ID)
	if !retrieved.MFAVerified {
		t.Error("MFA not marked as verified")
	}
	if retrieved.MFAVerifiedAt == nil {
		t.Error("MFA verified timestamp not set")
	}

	// Create another session without MFA for testing pending sessions
	session2, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	repo.Create(ctx, session2)

	// Test GetPendingMFASessions
	pendingSessions, err := repo.GetPendingMFASessions(ctx, userID)
	if err != nil {
		t.Errorf("Unexpected error getting pending MFA sessions: %v", err)
	}
	if len(pendingSessions) != 1 {
		t.Errorf("Expected 1 pending MFA session, got %d", len(pendingSessions))
	}
	if pendingSessions[0].ID != session2.ID {
		t.Error("Wrong session returned as pending MFA")
	}
}

func TestMockSessionRepository_SecurityFeatures(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_security")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	session.SecurityMetadata.RiskScore = 0.8 // High risk score
	repo.Create(ctx, session)

	// Test GetSuspiciousSessions
	criteria := SuspiciousSessionCriteria{
		MinRiskScore: 0.7,
	}
	suspicious, err := repo.GetSuspiciousSessions(ctx, criteria)
	if err != nil {
		t.Errorf("Unexpected error getting suspicious sessions: %v", err)
	}
	if len(suspicious) != 1 {
		t.Errorf("Expected 1 suspicious session, got %d", len(suspicious))
	}
	if suspicious[0].ID != session.ID {
		t.Error("Wrong session returned as suspicious")
	}

	// Test GetSessionsByRiskScore
	riskySessions, err := repo.GetSessionsByRiskScore(ctx, 0.7)
	if err != nil {
		t.Errorf("Unexpected error getting sessions by risk score: %v", err)
	}
	if len(riskySessions) != 1 {
		t.Errorf("Expected 1 risky session, got %d", len(riskySessions))
	}

	// Test RecordSecurityEvent
	event := &SecurityEvent{
		ID:          "event_1",
		UserID:      string(userID),
		EventType:   "failed_login",
		Description: "Failed login attempt",
		CreatedAt:   time.Now(),
	}

	err = repo.RecordSecurityEvent(ctx, session.ID, event)
	if err != nil {
		t.Errorf("Unexpected error recording security event: %v", err)
	}

	// Test GetSessionSecurityEvents
	events, err := repo.GetSessionSecurityEvents(ctx, session.ID)
	if err != nil {
		t.Errorf("Unexpected error getting security events: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("Expected 1 security event, got %d", len(events))
	}
	if events[0].ID != "event_1" {
		t.Error("Wrong security event returned")
	}
}

func TestMockSessionRepository_QueryOperations(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_query")
	ip := net.IPv4(127, 0, 0, 1)

	// Create sessions with different types
	webSession, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	mobileSession, _ := entities.NewSession(userID, entities.SessionTypeMobile, ip)
	webSession.DeviceID = "device_1"
	mobileSession.DeviceID = "device_2"

	repo.Create(ctx, webSession)
	repo.Create(ctx, mobileSession)

	// Test List
	result, err := repo.List(ctx, SessionListOptions{})
	if err != nil {
		t.Errorf("Unexpected error listing sessions: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Expected 2 total sessions, got %d", result.Total)
	}

	// Test Count
	count, err := repo.Count(ctx, SessionCountOptions{})
	if err != nil {
		t.Errorf("Unexpected error counting sessions: %v", err)
	}
	if count != 2 {
		t.Errorf("Expected count of 2, got %d", count)
	}

	// Test GetSessionsByType
	webSessions, err := repo.GetSessionsByType(ctx, entities.SessionTypeWeb)
	if err != nil {
		t.Errorf("Unexpected error getting sessions by type: %v", err)
	}
	if len(webSessions) != 1 {
		t.Errorf("Expected 1 web session, got %d", len(webSessions))
	}

	// Test GetSessionsByDevice
	deviceSessions, err := repo.GetSessionsByDevice(ctx, "device_1")
	if err != nil {
		t.Errorf("Unexpected error getting sessions by device: %v", err)
	}
	if len(deviceSessions) != 1 {
		t.Errorf("Expected 1 session for device, got %d", len(deviceSessions))
	}

	// Test GetSessionsByIPAddress
	ipSessions, err := repo.GetSessionsByIPAddress(ctx, ip.String())
	if err != nil {
		t.Errorf("Unexpected error getting sessions by IP: %v", err)
	}
	if len(ipSessions) != 2 {
		t.Errorf("Expected 2 sessions for IP, got %d", len(ipSessions))
	}
}

func TestMockSessionRepository_CleanupOperations(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_cleanup")
	ip := net.IPv4(127, 0, 0, 1)

	// Create expired session
	expiredSession, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	expiredSession.Status = entities.SessionStatusExpired
	repo.Create(ctx, expiredSession)

	// Create active session
	activeSession, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	repo.Create(ctx, activeSession)

	// Test DeleteExpiredSessions
	deleted, err := repo.DeleteExpiredSessions(ctx)
	if err != nil {
		t.Errorf("Unexpected error deleting expired sessions: %v", err)
	}
	if deleted != 1 {
		t.Errorf("Expected 1 deleted session, got %d", deleted)
	}

	// Verify active session still exists
	_, err = repo.GetByID(ctx, activeSession.ID)
	if err != nil {
		t.Error("Active session should not be deleted")
	}

	// Verify expired session is gone
	_, err = repo.GetByID(ctx, expiredSession.ID)
	if err == nil {
		t.Error("Expired session should be deleted")
	}
}

func TestMockSessionRepository_ErrorHandling(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()

	// Test create failure
	repo.SetCreateShouldFail(true)
	userID := entities.UserID("usr_error")
	ip := net.IPv4(127, 0, 0, 1)
	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)

	err := repo.Create(ctx, session)
	if err == nil {
		t.Error("Expected create to fail")
	}

	// Test custom error
	customErr := errors.New("custom error")
	repo.SetError(customErr)
	repo.SetCreateShouldFail(false)
	err = repo.Create(ctx, session)
	if err != customErr {
		t.Errorf("Expected custom error, got %v", err)
	}

	// Test security error
	repo.SetError(nil)
	repo.Create(ctx, session)

	repo.SetSecurityError(true)
	_, err = repo.ValidateSession(ctx, session.Token)
	if err == nil {
		t.Error("Expected security error")
	}

	// Test analytics error
	repo.analyticsError = true
	_, err = repo.GetSessionStats(ctx, time.Now(), time.Now())
	if err == nil {
		t.Error("Expected analytics error")
	}
}

func TestMockSessionRepository_CallTracking(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_tracking")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)

	// Test call counting
	repo.Create(ctx, session)
	repo.GetByID(ctx, session.ID)
	repo.GetByID(ctx, session.ID)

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
func BenchmarkMockSessionRepository_Create(b *testing.B) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_bench")
	ip := net.IPv4(127, 0, 0, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
		repo.Create(ctx, session)
	}
}

func BenchmarkMockSessionRepository_GetByToken(b *testing.B) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_bench")
	ip := net.IPv4(127, 0, 0, 1)

	// Setup
	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	repo.Create(ctx, session)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.GetByToken(ctx, session.Token)
	}
}
