package repositories

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// TestMockSessionRepository_ErrorHandling tests error conditions and failure scenarios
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
	_ = repo.Create(ctx, session)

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

// TestMockSessionRepository_CallTracking tests method call counting functionality
func TestMockSessionRepository_CallTracking(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_tracking")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)

	// Test call counting
	_ = repo.Create(ctx, session)
	_, _ = repo.GetByID(ctx, session.ID)
	_, _ = repo.GetByID(ctx, session.ID)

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

// TestMockSessionRepository_GetErrors tests error scenarios for Get operations
func TestMockSessionRepository_GetErrors(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_get_errors")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

	// Test GetByID with failure flag
	repo.getShouldFail = true
	_, err := repo.GetByID(ctx, session.ID)
	if err == nil {
		t.Error("Expected GetByID to fail")
	}

	// Test GetByToken with failure flag
	_, err = repo.GetByToken(ctx, session.Token)
	if err == nil {
		t.Error("Expected GetByToken to fail")
	}

	// Test GetUserSessions with failure flag
	_, err = repo.GetUserSessions(ctx, userID)
	if err == nil {
		t.Error("Expected GetUserSessions to fail")
	}

	// Test GetActiveUserSessions with failure flag
	_, err = repo.GetActiveUserSessions(ctx, userID)
	if err == nil {
		t.Error("Expected GetActiveUserSessions to fail")
	}

	// Test CountUserActiveSessions with failure flag
	_, err = repo.CountUserActiveSessions(ctx, userID)
	if err == nil {
		t.Error("Expected CountUserActiveSessions to fail")
	}

	// Test GetByRefreshToken with failure flag
	_, err = repo.GetByRefreshToken(ctx, session.RefreshToken)
	if err == nil {
		t.Error("Expected GetByRefreshToken to fail")
	}

	// Test GetPendingMFASessions with failure flag
	_, err = repo.GetPendingMFASessions(ctx, userID)
	if err == nil {
		t.Error("Expected GetPendingMFASessions to fail")
	}

	// Test GetSessionActivities with failure flag
	_, err = repo.GetSessionActivities(ctx, session.ID, 10)
	if err == nil {
		t.Error("Expected GetSessionActivities to fail")
	}
}

// TestMockSessionRepository_UpdateErrors tests error scenarios for Update operations
func TestMockSessionRepository_UpdateErrors(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_update_errors")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

	// Test Update with failure flag
	repo.SetUpdateShouldFail(true)
	err := repo.Update(ctx, session)
	if err == nil {
		t.Error("Expected Update to fail")
	}

	// Test RefreshSession with failure flag
	err = repo.RefreshSession(ctx, session.ID, time.Now().Add(1*time.Hour))
	if err == nil {
		t.Error("Expected RefreshSession to fail")
	}

	// Test ExtendSession with failure flag
	err = repo.ExtendSession(ctx, session.ID, 1*time.Hour)
	if err == nil {
		t.Error("Expected ExtendSession to fail")
	}

	// Test RevokeSession with failure flag
	err = repo.RevokeSession(ctx, session.ID)
	if err == nil {
		t.Error("Expected RevokeSession to fail")
	}

	// Test RevokeAllUserSessions with failure flag
	err = repo.RevokeAllUserSessions(ctx, userID)
	if err == nil {
		t.Error("Expected RevokeAllUserSessions to fail")
	}

	// Test UpdateLastActivity with failure flag
	err = repo.UpdateLastActivity(ctx, session.ID, time.Now())
	if err == nil {
		t.Error("Expected UpdateLastActivity to fail")
	}

	// Test RecordActivity with failure flag
	activity := &SessionActivity{
		ID:           "activity_1",
		SessionID:    string(session.ID),
		ActivityType: "test",
		Timestamp:    time.Now(),
	}
	err = repo.RecordActivity(ctx, session.ID, activity)
	if err == nil {
		t.Error("Expected RecordActivity to fail")
	}

	// Test UpdateTokens with failure flag
	err = repo.UpdateTokens(ctx, session.ID, "new_token", "new_refresh")
	if err == nil {
		t.Error("Expected UpdateTokens to fail")
	}

	// Test RevokeTokens with failure flag
	err = repo.RevokeTokens(ctx, session.ID)
	if err == nil {
		t.Error("Expected RevokeTokens to fail")
	}

	// Test UpdateMFAVerification with failure flag
	err = repo.UpdateMFAVerification(ctx, session.ID, true)
	if err == nil {
		t.Error("Expected UpdateMFAVerification to fail")
	}
}

// TestMockSessionRepository_DeleteErrors tests error scenarios for Delete operations
func TestMockSessionRepository_DeleteErrors(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_delete_errors")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

	// Test Delete with failure flag
	repo.deleteShouldFail = true
	err := repo.Delete(ctx, session.ID)
	if err == nil {
		t.Error("Expected Delete to fail")
	}

	// Test DeleteUserSessions with failure flag
	err = repo.DeleteUserSessions(ctx, userID)
	if err == nil {
		t.Error("Expected DeleteUserSessions to fail")
	}

	// Test DeleteUserSessionsExcept with failure flag
	err = repo.DeleteUserSessionsExcept(ctx, userID, string(session.ID))
	if err == nil {
		t.Error("Expected DeleteUserSessionsExcept to fail")
	}

	// Test DeleteExpiredSessions with failure flag
	_, err = repo.DeleteExpiredSessions(ctx)
	if err == nil {
		t.Error("Expected DeleteExpiredSessions to fail")
	}

	// Test DeleteInactiveSessions with failure flag
	_, err = repo.DeleteInactiveSessions(ctx, 24*time.Hour)
	if err == nil {
		t.Error("Expected DeleteInactiveSessions to fail")
	}
}

// TestMockSessionRepository_QueryErrors tests error scenarios for Query operations
func TestMockSessionRepository_QueryErrors(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_query_errors")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

	// Test List with query error
	repo.queryError = true
	_, err := repo.List(ctx, SessionListOptions{})
	if err == nil {
		t.Error("Expected List to fail")
	}

	// Test Search with query error
	_, err = repo.Search(ctx, "test", SessionSearchOptions{})
	if err == nil {
		t.Error("Expected Search to fail")
	}

	// Test Count with query error
	_, err = repo.Count(ctx, SessionCountOptions{})
	if err == nil {
		t.Error("Expected Count to fail")
	}

	// Test GetSessionsByType with query error
	_, err = repo.GetSessionsByType(ctx, entities.SessionTypeWeb)
	if err == nil {
		t.Error("Expected GetSessionsByType to fail")
	}

	// Test GetSessionsByDevice with query error
	_, err = repo.GetSessionsByDevice(ctx, "device_1")
	if err == nil {
		t.Error("Expected GetSessionsByDevice to fail")
	}

	// Test GetSessionsByIPAddress with query error
	_, err = repo.GetSessionsByIPAddress(ctx, ip.String())
	if err == nil {
		t.Error("Expected GetSessionsByIPAddress to fail")
	}

	// Test GetSessionsByLocation with query error
	_, err = repo.GetSessionsByLocation(ctx, "US", "New York")
	if err == nil {
		t.Error("Expected GetSessionsByLocation to fail")
	}
}

// TestMockSessionRepository_SecurityErrors tests error scenarios for Security operations
func TestMockSessionRepository_SecurityErrors(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_security_errors")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

	// Test ValidateSession with security error
	repo.SetSecurityError(true)
	_, err := repo.ValidateSession(ctx, session.Token)
	if err == nil {
		t.Error("Expected ValidateSession to fail")
	}

	// Test ValidateRefreshToken with security error
	_, err = repo.ValidateRefreshToken(ctx, session.RefreshToken)
	if err == nil {
		t.Error("Expected ValidateRefreshToken to fail")
	}

	// Test GetSuspiciousSessions with security error
	_, err = repo.GetSuspiciousSessions(ctx, SuspiciousSessionCriteria{MinRiskScore: 0.5})
	if err == nil {
		t.Error("Expected GetSuspiciousSessions to fail")
	}

	// Test GetSessionsByRiskScore with security error
	_, err = repo.GetSessionsByRiskScore(ctx, 0.5)
	if err == nil {
		t.Error("Expected GetSessionsByRiskScore to fail")
	}

	// Test RecordSecurityEvent with security error
	event := &SecurityEvent{
		ID:        "event_1",
		EventType: "test_event",
		CreatedAt: time.Now(),
	}
	err = repo.RecordSecurityEvent(ctx, session.ID, event)
	if err == nil {
		t.Error("Expected RecordSecurityEvent to fail")
	}

	// Test GetSessionSecurityEvents with security error
	_, err = repo.GetSessionSecurityEvents(ctx, session.ID)
	if err == nil {
		t.Error("Expected GetSessionSecurityEvents to fail")
	}
}

// TestMockSessionRepository_AnalyticsErrors tests error scenarios for Analytics operations
func TestMockSessionRepository_AnalyticsErrors(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_analytics_errors")

	// Test GetSessionStats with analytics error
	repo.analyticsError = true
	_, err := repo.GetSessionStats(ctx, time.Now(), time.Now())
	if err == nil {
		t.Error("Expected GetSessionStats to fail")
	}

	// Test GetUserSessionHistory with analytics error
	_, err = repo.GetUserSessionHistory(ctx, userID, 10)
	if err == nil {
		t.Error("Expected GetUserSessionHistory to fail")
	}

	// Test GetConcurrentSessionStats with analytics error
	_, err = repo.GetConcurrentSessionStats(ctx)
	if err == nil {
		t.Error("Expected GetConcurrentSessionStats to fail")
	}

	// Test GetSessionMetrics with analytics error
	_, err = repo.GetSessionMetrics(ctx, SessionMetricsOptions{})
	if err == nil {
		t.Error("Expected GetSessionMetrics to fail")
	}
}

// TestMockSessionRepository_NotFoundErrors tests error scenarios for non-existent entities
func TestMockSessionRepository_NotFoundErrors(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()

	nonExistentID := entities.SessionID("ses_nonexistent")

	// Test GetByID with non-existent ID
	_, err := repo.GetByID(ctx, nonExistentID)
	if err == nil {
		t.Error("Expected error for non-existent session ID")
	}

	// Test GetByToken with non-existent token
	_, err = repo.GetByToken(ctx, "non_existent_token")
	if err == nil {
		t.Error("Expected error for non-existent token")
	}

	// Test Update with non-existent session
	ip := net.IPv4(127, 0, 0, 1)
	session, _ := entities.NewSession("usr_test", entities.SessionTypeWeb, ip)
	err = repo.Update(ctx, session)
	if err == nil {
		t.Error("Expected error updating non-existent session")
	}

	// Test Delete with non-existent ID
	err = repo.Delete(ctx, nonExistentID)
	if err == nil {
		t.Error("Expected error deleting non-existent session")
	}

	// Test RefreshSession with non-existent ID
	err = repo.RefreshSession(ctx, nonExistentID, time.Now().Add(1*time.Hour))
	if err == nil {
		t.Error("Expected error refreshing non-existent session")
	}

	// Test ExtendSession with non-existent ID
	err = repo.ExtendSession(ctx, nonExistentID, 1*time.Hour)
	if err == nil {
		t.Error("Expected error extending non-existent session")
	}

	// Test RevokeSession with non-existent ID
	err = repo.RevokeSession(ctx, nonExistentID)
	if err == nil {
		t.Error("Expected error revoking non-existent session")
	}

	// Test UpdateLastActivity with non-existent ID
	err = repo.UpdateLastActivity(ctx, nonExistentID, time.Now())
	if err == nil {
		t.Error("Expected error updating last activity for non-existent session")
	}

	// Test UpdateTokens with non-existent ID
	err = repo.UpdateTokens(ctx, nonExistentID, "token", "refresh")
	if err == nil {
		t.Error("Expected error updating tokens for non-existent session")
	}

	// Test RevokeTokens with non-existent ID
	err = repo.RevokeTokens(ctx, nonExistentID)
	if err == nil {
		t.Error("Expected error revoking tokens for non-existent session")
	}

	// Test UpdateMFAVerification with non-existent ID
	err = repo.UpdateMFAVerification(ctx, nonExistentID, true)
	if err == nil {
		t.Error("Expected error updating MFA for non-existent session")
	}

	// Test GetByRefreshToken with non-existent token
	_, err = repo.GetByRefreshToken(ctx, "non_existent_refresh_token")
	if err == nil {
		t.Error("Expected error for non-existent refresh token")
	}

	// Test ValidateRefreshToken with non-existent token
	_, err = repo.ValidateRefreshToken(ctx, "non_existent_refresh_token")
	if err == nil {
		t.Error("Expected error validating non-existent refresh token")
	}
}
