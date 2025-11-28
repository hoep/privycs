package repositories

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// TestMockSessionRepository_SessionValidation tests session validation and lifecycle operations
func TestMockSessionRepository_SessionValidation(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_validation")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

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

// TestMockSessionRepository_TokenManagement tests token creation, update, and revocation
func TestMockSessionRepository_TokenManagement(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_tokens")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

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

// TestMockSessionRepository_MFAIntegration tests multi-factor authentication features
func TestMockSessionRepository_MFAIntegration(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_mfa")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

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
	_ = repo.Create(ctx, session2)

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

// TestMockSessionRepository_SecurityFeatures tests security and fraud detection features
func TestMockSessionRepository_SecurityFeatures(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_security")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	session.SecurityMetadata.RiskScore = 0.8 // High risk score
	_ = repo.Create(ctx, session)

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

// TestMockSessionRepository_ActivityTracking tests session activity tracking
func TestMockSessionRepository_ActivityTracking(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_activity")
	ip := net.IPv4(127, 0, 0, 1)

	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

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
