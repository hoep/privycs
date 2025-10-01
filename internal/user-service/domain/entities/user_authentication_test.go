package entities

import (
	"strings"
	"testing"
	"time"
)

// Test User Status Methods
func TestUser_StatusMethods(t *testing.T) {
	user := &User{
		ID:       UserID("usr_12345"),
		Email:    "test@example.com",
		Username: "testuser",
		Status:   UserStatusActive,
	}

	// Test IsActive
	if !user.IsActive() {
		t.Error("Expected user to be active")
	}

	user.Status = UserStatusInactive
	if user.IsActive() {
		t.Error("Expected user not to be active")
	}

	// Test CanAuthenticate when active
	user.Status = UserStatusActive
	if !user.CanAuthenticate() {
		t.Error("Expected active user to be able to authenticate")
	}

	// Test CanAuthenticate when locked
	user.Status = UserStatusLocked
	if user.CanAuthenticate() {
		t.Error("Expected locked user not to be able to authenticate")
	}

	// Test CanAuthenticate when suspended
	user.Status = UserStatusSuspended
	if user.CanAuthenticate() {
		t.Error("Expected suspended user not to be able to authenticate")
	}
}

// Test User Lock Functionality
func TestUser_LockFunctionality(t *testing.T) {
	user := &User{
		ID:             UserID("usr_12345"),
		Email:          "test@example.com",
		Username:       "testuser",
		Status:         UserStatusActive,
		FailedAttempts: 0,
	}

	// Test IsLocked when not locked
	if user.IsLocked() {
		t.Error("Expected user not to be locked initially")
	}

	// Test IsLocked with LockedUntil time
	futureTime := time.Now().Add(1 * time.Hour)
	user.LockedUntil = &futureTime
	if !user.IsLocked() {
		t.Error("Expected user to be locked when LockedUntil is in future")
	}

	// Reset for timed lock test
	user.Status = UserStatusActive
	user.LockedUntil = nil
	anotherFutureTime := time.Now().Add(1 * time.Hour)
	user.LockedUntil = &anotherFutureTime

	if !user.IsLocked() {
		t.Error("Expected user to be locked until future time")
	}

	// Test expired lock
	pastTime := time.Now().Add(-1 * time.Hour)
	user.LockedUntil = &pastTime
	if user.IsLocked() {
		t.Error("Expected user not to be locked after lock expiry")
	}
}

// Test Failed Login Attempts
func TestUser_IncrementFailedLogin(t *testing.T) {
	user := &User{
		ID:             UserID("usr_12345"),
		Status:         UserStatusActive,
		FailedAttempts: 0,
	}

	// Test incrementing failed login attempts
	initialTime := user.UpdatedAt
	time.Sleep(1 * time.Millisecond) // Ensure time difference

	user.IncrementFailedLogin()

	if user.FailedAttempts != 1 {
		t.Errorf("Expected failed login attempts to be 1, got %d", user.FailedAttempts)
	}
	if !user.UpdatedAt.After(initialTime) {
		t.Error("Expected UpdatedAt to be updated")
	}

	// Test account lockout after 5 failed attempts
	for i := 1; i < 5; i++ {
		user.IncrementFailedLogin()
	}

	if !user.IsLocked() {
		t.Errorf("Expected user to be locked after 5 failed attempts, but IsLocked() returned false")
	}
	if user.LockedUntil == nil {
		t.Error("Expected LockedUntil to be set")
	}
	if user.LockedUntil.Before(time.Now().Add(4 * time.Minute)) {
		t.Error("Expected lock to last at least 4 minutes")
	}
}

// Test UpdateLastLogin
func TestUser_UpdateLastLogin(t *testing.T) {
	user := &User{
		ID:             UserID("usr_12345"),
		FailedAttempts: 3,
		Status:         UserStatusLocked,
	}
	lockTime := time.Now().Add(1 * time.Hour)
	user.LockedUntil = &lockTime

	user.UpdateLastLogin()

	if user.LastLoginAt == nil {
		t.Error("Expected LastLoginAt to be set")
	}
	if user.FailedAttempts != 0 {
		t.Errorf("Expected failed login attempts to be reset, got %d", user.FailedAttempts)
	}
	if user.LockedUntil != nil {
		t.Error("Expected LockedUntil to be cleared")
	}
}

// Test UnlockAccount
func TestUser_UnlockAccount(t *testing.T) {
	user := &User{
		ID:             UserID("usr_12345"),
		Status:         UserStatusLocked,
		FailedAttempts: 5,
	}
	lockTime := time.Now().Add(1 * time.Hour)
	user.LockedUntil = &lockTime

	user.UnlockAccount()

	if user.Status != UserStatusActive {
		t.Errorf("Expected status to be active, got %s", user.Status)
	}
	if user.FailedAttempts != 0 {
		t.Errorf("Expected failed login attempts to be reset, got %d", user.FailedAttempts)
	}
	if user.LockedUntil != nil {
		t.Error("Expected LockedUntil to be cleared")
	}
}

// Test MFA Functionality
func TestUser_MFAFunctionality(t *testing.T) {
	user := &User{
		ID:         UserID("usr_12345"),
		MFAEnabled: false,
		MFASecret:  "",
		MFAType:    "",
	}

	// Test IsMFAEnabled when disabled
	if user.IsMFAEnabled() {
		t.Error("Expected MFA to be disabled initially")
	}

	// Test EnableMFA
	err := user.EnableMFA(MFATypeTOTP, "secret123")
	if err != nil {
		t.Errorf("Unexpected error enabling MFA: %v", err)
	}

	if !user.MFAEnabled {
		t.Error("Expected MFA to be enabled")
	}
	if user.MFAType != MFATypeTOTP {
		t.Errorf("Expected MFA type to be %s, got %s", MFATypeTOTP, user.MFAType)
	}
	if user.MFASecret != "secret123" {
		t.Errorf("Expected MFA secret to be set")
	}
	if !user.IsMFAEnabled() {
		t.Error("Expected IsMFAEnabled to return true")
	}

	// Test EnableMFA with empty type
	err = user.EnableMFA("", "secret123")
	if err == nil || !strings.Contains(err.Error(), "MFA type cannot be empty") {
		t.Error("Expected error for empty MFA type")
	}

	// Test EnableMFA with empty secret
	err = user.EnableMFA(MFATypeTOTP, "")
	if err == nil || !strings.Contains(err.Error(), "MFA secret cannot be empty") {
		t.Error("Expected error for empty MFA secret")
	}

	// Test DisableMFA
	user.DisableMFA()
	if user.MFAEnabled {
		t.Error("Expected MFA to be disabled")
	}
	if user.MFASecret != "" {
		t.Error("Expected MFA secret to be cleared")
	}
	if user.MFAType != MFATypeNone {
		t.Error("Expected MFA type to be set to none")
	}
}

// Test Role Management
func TestUser_RoleManagement(t *testing.T) {
	user := &User{
		ID:    UserID("usr_12345"),
		Roles: []string{"role_user", "role_admin"},
	}

	// Test HasRole
	if !user.HasRole("role_user") {
		t.Error("Expected user to have role_user")
	}
	if !user.HasRole("role_admin") {
		t.Error("Expected user to have role_admin")
	}
	if user.HasRole("role_guest") {
		t.Error("Expected user not to have role_guest")
	}
}

// Test User SoftDelete Method
func TestUser_SoftDelete(t *testing.T) {
	user := &User{
		ID:       UserID("usr_12345"),
		Email:    "test@example.com",
		Username: "testuser",
		Status:   UserStatusActive,
	}

	oldUpdateTime := user.UpdatedAt
	time.Sleep(1 * time.Millisecond) // Ensure time difference

	user.SoftDelete()

	if user.Status != UserStatusDeleted {
		t.Errorf("Expected status to be %s after soft delete, got %s", UserStatusDeleted, user.Status)
	}
	if !user.UpdatedAt.After(oldUpdateTime) {
		t.Error("Expected UpdatedAt to be updated after soft delete")
	}

	// Verify other fields remain unchanged
	if user.Email != "test@example.com" {
		t.Error("Expected email to remain unchanged")
	}
	if user.Username != "testuser" {
		t.Error("Expected username to remain unchanged")
	}
	if user.ID != UserID("usr_12345") {
		t.Error("Expected ID to remain unchanged")
	}
}
