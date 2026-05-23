package main

// Tests for jwt_manager.go. 16 of 17 funcs were 0%% (InvalidateUserSessions
// was already at 100%%). No DB dependency — pure in-memory + crypto/rand.

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// newJWTManagerForTest constructs a manager with a 32+ char secret and
// registers Stop() in cleanup so the background cleanupRoutine goroutine
// terminates with the test.
func newJWTManagerForTest(t *testing.T) *JWTManager {
	t.Helper()
	jm := NewJWTManager("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", time.Minute)
	t.Cleanup(jm.Stop)
	return jm
}

// ============================================================================
// NewJWTManager + Stop
// ============================================================================

func TestNewJWTManager(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	if jm == nil {
		t.Fatal("constructor returned nil")
	}
	if jm.invalidatedSessions == nil {
		t.Error("invalidatedSessions map not initialised")
	}
	if jm.overlapPeriod != time.Minute {
		t.Errorf("overlapPeriod = %v", jm.overlapPeriod)
	}
}

// ============================================================================
// generateSessionID + generateSecureSecret -- crypto/rand wrappers
// ============================================================================

func TestJWTManager_generateSessionID(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	got, err := jm.generateSessionID()
	if err != nil {
		t.Fatal(err)
	}
	// 32 random bytes -> base64-URL encoded ~= 43 chars.
	if len(got) < 40 {
		t.Errorf("got %d chars, want >=40", len(got))
	}
	// Two calls should produce different IDs.
	got2, _ := jm.generateSessionID()
	if got == got2 {
		t.Error("two calls produced same ID (extremely unlikely)")
	}
}

func TestJWTManager_generateSecureSecret(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	got, err := jm.generateSecureSecret()
	if err != nil {
		t.Fatal(err)
	}
	// 64 random bytes -> base64-URL encoded ~= 86 chars.
	if len(got) < 80 {
		t.Errorf("got %d chars, want >=80", len(got))
	}
}

// ============================================================================
// GenerateToken + ValidateToken roundtrip
// ============================================================================

func TestJWTManager_GenerateAndValidateToken_Happy(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	tok, err := jm.GenerateToken("user-1", "alice@example.com", "admin", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if tok == "" {
		t.Fatal("empty token")
	}
	claims, err := jm.ValidateToken(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != "user-1" || claims.Email != "alice@example.com" || claims.Role != "admin" {
		t.Errorf("claims roundtrip failed: %+v", claims)
	}
	if claims.SessionID == "" {
		t.Error("SessionID should be auto-generated")
	}
}

func TestJWTManager_ValidateToken_GarbageRejected(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	_, err := jm.ValidateToken("not.a.valid.jwt.token")
	if err == nil {
		t.Fatal("invalid token must be rejected")
	}
}

func TestJWTManager_ValidateToken_InvalidatedSession(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	tok, _ := jm.GenerateToken("user-1", "a@x", "user", time.Hour)
	// Extract session ID from the freshly-issued token.
	claims, _ := jm.ValidateToken(tok)
	jm.InvalidateSession(claims.SessionID, "user-1", "logout")
	// Re-validate the same token -> should reject because session is invalidated.
	if _, err := jm.ValidateToken(tok); err == nil {
		t.Fatal("invalidated session must be rejected on subsequent validation")
	}
}

// ============================================================================
// RotateSecret -- overlap period + reject short secrets
// ============================================================================

func TestJWTManager_RotateSecret_RejectsShortSecret(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	if err := jm.RotateSecret("short"); err == nil {
		t.Fatal("short secret must be rejected")
	}
}

func TestJWTManager_RotateSecret_OldTokensValidDuringOverlap(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	// Issue with old secret.
	tok, _ := jm.GenerateToken("user-1", "a@x", "user", time.Hour)
	// Rotate -> previousSecret = old, currentSecret = new.
	if err := jm.RotateSecret(strings.Repeat("b", 32)); err != nil {
		t.Fatal(err)
	}
	// Old token should still validate via previousSecret during overlap window.
	if _, err := jm.ValidateToken(tok); err != nil {
		t.Errorf("old token must validate during overlap: %v", err)
	}
}

func TestJWTManager_RotateSecret_OverlapExpired(t *testing.T) {
	t.Parallel()
	// Use a tiny overlap period so we can validate the after-overlap rejection.
	jm := NewJWTManager(strings.Repeat("a", 32), 1*time.Millisecond)
	t.Cleanup(jm.Stop)
	tok, _ := jm.GenerateToken("user-1", "a@x", "user", time.Hour)
	if err := jm.RotateSecret(strings.Repeat("b", 32)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond) // wait past overlap
	if _, err := jm.ValidateToken(tok); err == nil {
		t.Error("token issued before rotation should be rejected after overlap window")
	}
}

// ============================================================================
// InvalidateAllSessions -- updates rotation time
// ============================================================================

func TestJWTManager_InvalidateAllSessions(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	before := jm.rotationTime
	time.Sleep(2 * time.Millisecond)
	jm.InvalidateAllSessions("test reason")
	if !jm.rotationTime.After(before) {
		t.Error("rotationTime should advance on InvalidateAllSessions")
	}
}

// ============================================================================
// InvalidateSession + isSessionInvalidated roundtrip
// ============================================================================

func TestJWTManager_InvalidateSession(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	jm.mu.RLock()
	if jm.isSessionInvalidated("sess-1") {
		t.Error("fresh session should not be invalidated")
	}
	jm.mu.RUnlock()
	jm.InvalidateSession("sess-1", "user-1", "logout")
	jm.mu.RLock()
	defer jm.mu.RUnlock()
	if !jm.isSessionInvalidated("sess-1") {
		t.Error("invalidated session should report true")
	}
}

// ============================================================================
// cleanupInvalidatedSessions -- removes old entries
// ============================================================================

func TestJWTManager_cleanupInvalidatedSessions(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	// Inject a session invalidated 48 hours ago (older than 24h cutoff).
	jm.mu.Lock()
	jm.invalidatedSessions["old-session"] = time.Now().Add(-48 * time.Hour)
	jm.invalidatedSessions["recent-session"] = time.Now()
	jm.mu.Unlock()
	jm.cleanupInvalidatedSessions()
	jm.mu.RLock()
	defer jm.mu.RUnlock()
	if _, exists := jm.invalidatedSessions["old-session"]; exists {
		t.Error("session older than 24h should be cleaned up")
	}
	if _, exists := jm.invalidatedSessions["recent-session"]; !exists {
		t.Error("recent session should be retained")
	}
}

// ============================================================================
// GetSessionStats
// ============================================================================

func TestJWTManager_GetSessionStats(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	jm.InvalidateSession("s1", "u1", "r")
	jm.InvalidateSession("s2", "u2", "r")
	stats := jm.GetSessionStats()
	if stats["invalidated_sessions_count"] != 2 {
		t.Errorf("count = %v", stats["invalidated_sessions_count"])
	}
	if stats["has_previous_secret"] != false {
		t.Errorf("has_previous_secret = %v want false (no rotation yet)", stats["has_previous_secret"])
	}
	if _, ok := stats["rotation_time"]; !ok {
		t.Error("rotation_time missing")
	}
	if _, ok := stats["overlap_period"]; !ok {
		t.Error("overlap_period missing")
	}
}

// ============================================================================
// ForceSecretRotation -- end-to-end: new secret + invalidate all sessions
// ============================================================================

func TestJWTManager_ForceSecretRotation(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	oldHash := jm.GetCurrentSecretHash()
	if err := jm.ForceSecretRotation(); err != nil {
		t.Fatal(err)
	}
	newHash := jm.GetCurrentSecretHash()
	if oldHash == newHash {
		t.Error("secret hash should change after ForceSecretRotation")
	}
	// previousSecret should now be set (overlap window active).
	jm.mu.RLock()
	defer jm.mu.RUnlock()
	if jm.previousSecret == nil {
		t.Error("previousSecret should be set after ForceSecretRotation")
	}
}

// ============================================================================
// GetCurrentSecretHash -- 2 length branches
// ============================================================================

func TestJWTManager_GetCurrentSecretHash_LongSecret(t *testing.T) {
	t.Parallel()
	jm := newJWTManagerForTest(t)
	hash := jm.GetCurrentSecretHash()
	if !strings.HasSuffix(hash, "...") {
		t.Errorf("long secret hash should end with '...': %q", hash)
	}
	if len(hash) != 11 { // 8 + "..."
		t.Errorf("hash len = %d want 11", len(hash))
	}
}

func TestJWTManager_GetCurrentSecretHash_ShortSecret(t *testing.T) {
	t.Parallel()
	// Tiny secret so the base64 encoding is < 8 chars (no truncation suffix).
	jm := &JWTManager{currentSecret: []byte("ab")}
	hash := jm.GetCurrentSecretHash()
	if strings.HasSuffix(hash, "...") {
		t.Errorf("short secret hash should NOT have '...': %q", hash)
	}
}

// ============================================================================
// ValidateSecretStrength -- 4 branches
// ============================================================================

func TestValidateSecretStrength(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		secret    string
		wantError bool
	}{
		{"too short", "shortsecret", true},
		{"weak pattern your-secret-key", "your-secret-key................", true},
		{"weak pattern secret", "secret", true},
		{"weak pattern password", "password", true},
		{"valid 32+ chars no weak pattern", strings.Repeat("a", 32), false},
		{"valid 64+ chars", strings.Repeat("a", 64), false},
	}
	for _, c := range cases {
		err := ValidateSecretStrength(c.secret)
		if (err != nil) != c.wantError {
			t.Errorf("%s: err = %v want error %v", c.name, err, c.wantError)
		}
	}
}

// ============================================================================
// cleanupRoutine -- covered indirectly via Stop()
// ============================================================================
// The goroutine starts in NewJWTManager and exits on Stop(). Both happen in
// every test via newJWTManagerForTest's Cleanup. Direct coverage of the
// select-ticker-case loop happens organically as the goroutine runs briefly.

// Suppression for unused 'fmt' import (used via test name strings only).
var _ = fmt.Sprintf
