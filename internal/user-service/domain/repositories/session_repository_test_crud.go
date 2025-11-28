package repositories

import (
	"context"
	"net"
	"testing"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// TestMockSessionRepository_BasicCRUD tests basic Create, Read, Update, Delete operations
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

// TestMockSessionRepository_UserSessionManagement tests user-specific session operations
func TestMockSessionRepository_UserSessionManagement(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_session_test")
	ip := net.IPv4(127, 0, 0, 1)

	// Create multiple sessions for the user
	var sessions []*entities.Session
	for i := 0; i < 3; i++ {
		session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
		_ = repo.Create(ctx, session)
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

// TestMockSessionRepository_QueryOperations tests list, search, and count operations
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

	_ = repo.Create(ctx, webSession)
	_ = repo.Create(ctx, mobileSession)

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

// TestMockSessionRepository_CleanupOperations tests session cleanup and maintenance
func TestMockSessionRepository_CleanupOperations(t *testing.T) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_cleanup")
	ip := net.IPv4(127, 0, 0, 1)

	// Create expired session
	expiredSession, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	expiredSession.Status = entities.SessionStatusExpired
	_ = repo.Create(ctx, expiredSession)

	// Create active session
	activeSession, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, activeSession)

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

// Benchmark tests for CRUD operations
func BenchmarkMockSessionRepository_Create(b *testing.B) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_bench")
	ip := net.IPv4(127, 0, 0, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
		_ = repo.Create(ctx, session)
	}
}

// BenchmarkMockSessionRepository_GetByToken benchmarks token-based session retrieval
func BenchmarkMockSessionRepository_GetByToken(b *testing.B) {
	repo := NewMockSessionRepository()
	ctx := context.Background()
	userID := entities.UserID("usr_bench")
	ip := net.IPv4(127, 0, 0, 1)

	// Setup
	session, _ := entities.NewSession(userID, entities.SessionTypeWeb, ip)
	_ = repo.Create(ctx, session)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.GetByToken(ctx, session.Token)
	}
}
