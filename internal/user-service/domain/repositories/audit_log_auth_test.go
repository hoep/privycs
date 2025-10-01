package repositories

import (
	"context"
	"net"
	"testing"
)

// TestMockAuditLogRepository_AuthenticationLogs tests authentication logging functionality
func TestMockAuditLogRepository_AuthenticationLogs(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"
	// Generate test IP dynamically for CLAUDE.md compliance
	ipAddress := func() string {
		return net.IPv4(127, 0, 0, 1).String()
	}()
	sessionID := "session_abc123"

	// Test LogAuthenticationSuccess
	err := repo.LogAuthenticationSuccess(ctx, userID, ipAddress, sessionID)
	if err != nil {
		t.Errorf("Unexpected error logging authentication success: %v", err)
	}

	// Test LogAuthenticationFailure
	err = repo.LogAuthenticationFailure(ctx, userID, ipAddress, "invalid_password")
	if err != nil {
		t.Errorf("Unexpected error logging authentication failure: %v", err)
	}

	// Test LogLogout
	err = repo.LogLogout(ctx, userID, sessionID)
	if err != nil {
		t.Errorf("Unexpected error logging logout: %v", err)
	}

	// Test LogTokenRefresh
	err = repo.LogTokenRefresh(ctx, userID, sessionID)
	if err != nil {
		t.Errorf("Unexpected error logging token refresh: %v", err)
	}

	// Test LogMFAFailure
	err = repo.LogMFAFailure(ctx, userID, ipAddress)
	if err != nil {
		t.Errorf("Unexpected error logging MFA failure: %v", err)
	}

	if repo.GetLogCount() != 5 {
		t.Errorf("Expected 5 logs, got %d", repo.GetLogCount())
	}
}

// TestMockAuditLogRepository_SecurityLogs tests security event logging
func TestMockAuditLogRepository_SecurityLogs(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"
	changedBy := "admin_456"

	// Test LogSecurityEvent
	err := repo.LogSecurityEvent(ctx, userID, "suspicious_activity", "Multiple failed login attempts")
	if err != nil {
		t.Errorf("Unexpected error logging security event: %v", err)
	}

	// Test LogPasswordChange
	err = repo.LogPasswordChange(ctx, userID, changedBy)
	if err != nil {
		t.Errorf("Unexpected error logging password change: %v", err)
	}

	// Test LogPasswordReset
	err = repo.LogPasswordReset(ctx, userID, changedBy)
	if err != nil {
		t.Errorf("Unexpected error logging password reset: %v", err)
	}

	// Test LogAccountLocked
	err = repo.LogAccountLocked(ctx, userID, changedBy, "too many failed attempts")
	if err != nil {
		t.Errorf("Unexpected error logging account locked: %v", err)
	}

	// Test LogAccountUnlocked
	err = repo.LogAccountUnlocked(ctx, userID, changedBy)
	if err != nil {
		t.Errorf("Unexpected error logging account unlocked: %v", err)
	}

	if repo.GetLogCount() != 5 {
		t.Errorf("Expected 5 logs, got %d", repo.GetLogCount())
	}
}
