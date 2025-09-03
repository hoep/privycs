package entities

import (
	"math"
	"testing"
	"time"
)

// Helper functions for tests
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr || len(s) > len(substr) && containsStringRec(s[1:], substr)
}

func containsStringRec(s, substr string) bool {
	if len(s) < len(substr) {
		return false
	}
	if s[:len(substr)] == substr {
		return true
	}
	return containsStringRec(s[1:], substr)
}

func TestNewRateLimit_ValidInput_CreatesRateLimit(t *testing.T) {
	// Arrange
	key := RateLimitKey("user:123")
	limit := int64(100)
	window := time.Minute
	strategy := StrategyTokenBucket

	// Act
	rateLimit, err := NewRateLimit(key, limit, window, strategy)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rateLimit.Key != key {
		t.Errorf("Expected key %s, got %s", key, rateLimit.Key)
	}

	if rateLimit.Limit != limit {
		t.Errorf("Expected limit %d, got %d", limit, rateLimit.Limit)
	}

	if rateLimit.Window != window {
		t.Errorf("Expected window %v, got %v", window, rateLimit.Window)
	}

	if rateLimit.Strategy != strategy {
		t.Errorf("Expected strategy %v, got %v", strategy, rateLimit.Strategy)
	}

	if rateLimit.Current != 0 {
		t.Errorf("Expected current to be 0, got %d", rateLimit.Current)
	}

	if rateLimit.BurstSize != limit {
		t.Errorf("Expected burst size to equal limit %d, got %d", limit, rateLimit.BurstSize)
	}

	if rateLimit.ID == "" {
		t.Error("Expected ID to be generated")
	}
}

func TestNewRateLimit_EmptyKey_ReturnsError(t *testing.T) {
	// Arrange
	key := RateLimitKey("")
	limit := int64(100)
	window := time.Minute
	strategy := StrategyTokenBucket

	// Act
	_, err := NewRateLimit(key, limit, window, strategy)

	// Assert
	if err == nil {
		t.Fatal("Expected error for empty key")
	}

	expectedError := "rate limit key cannot be empty"
	if err.Error() != expectedError {
		t.Errorf("Expected error %s, got %s", expectedError, err.Error())
	}
}

func TestNewRateLimit_ZeroLimit_ReturnsError(t *testing.T) {
	// Arrange
	key := RateLimitKey("user:123")
	limit := int64(0)
	window := time.Minute
	strategy := StrategyTokenBucket

	// Act
	_, err := NewRateLimit(key, limit, window, strategy)

	// Assert
	if err == nil {
		t.Fatal("Expected error for zero limit")
	}

	expectedError := "rate limit must be positive"
	if err.Error() != expectedError {
		t.Errorf("Expected error %s, got %s", expectedError, err.Error())
	}
}

func TestNewRateLimit_NegativeLimit_ReturnsError(t *testing.T) {
	// Arrange
	key := RateLimitKey("user:123")
	limit := int64(-10)
	window := time.Minute
	strategy := StrategyTokenBucket

	// Act
	_, err := NewRateLimit(key, limit, window, strategy)

	// Assert
	if err == nil {
		t.Fatal("Expected error for negative limit")
	}

	expectedError := "rate limit must be positive"
	if err.Error() != expectedError {
		t.Errorf("Expected error %s, got %s", expectedError, err.Error())
	}
}

func TestNewRateLimit_ZeroWindow_ReturnsError(t *testing.T) {
	// Arrange
	key := RateLimitKey("user:123")
	limit := int64(100)
	window := time.Duration(0)
	strategy := StrategyTokenBucket

	// Act
	_, err := NewRateLimit(key, limit, window, strategy)

	// Assert
	if err == nil {
		t.Fatal("Expected error for zero window")
	}

	expectedError := "window duration must be positive"
	if err.Error() != expectedError {
		t.Errorf("Expected error %s, got %s", expectedError, err.Error())
	}
}

func TestNewRateLimit_InvalidStrategy_ReturnsError(t *testing.T) {
	// Arrange
	key := RateLimitKey("user:123")
	limit := int64(100)
	window := time.Minute
	strategy := RateLimitStrategy("invalid_strategy")

	// Act
	_, err := NewRateLimit(key, limit, window, strategy)

	// Assert
	if err == nil {
		t.Fatal("Expected error for invalid strategy")
	}

	expectedMsg := "invalid rate limit strategy"
	if !containsString(err.Error(), expectedMsg) {
		t.Errorf("Expected error to contain %s, got %s", expectedMsg, err.Error())
	}
}

func TestNewRateLimit_TokenBucketStrategy_InitializesTokens(t *testing.T) {
	// Arrange
	key := RateLimitKey("user:123")
	limit := int64(100)
	window := time.Minute
	strategy := StrategyTokenBucket

	// Act
	rateLimit, err := NewRateLimit(key, limit, window, strategy)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rateLimit.Tokens != float64(limit) {
		t.Errorf("Expected tokens to be initialized to %f, got %f", float64(limit), rateLimit.Tokens)
	}

	if rateLimit.RefillRate == 0 {
		t.Error("Expected refill rate to be calculated")
	}
}

func TestRateLimit_Validate_ValidRateLimit_ReturnsNoError(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 100, time.Minute, StrategyTokenBucket)

	// Act
	err := rateLimit.Validate()

	// Assert
	if err != nil {
		t.Errorf("Expected no error for valid rate limit, got %v", err)
	}
}

func TestRateLimit_Validate_BurstSizeLessThanLimit_ReturnsError(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 100, time.Minute, StrategyTokenBucket)
	rateLimit.BurstSize = 50 // Less than limit

	// Act
	err := rateLimit.Validate()

	// Assert
	if err == nil {
		t.Fatal("Expected error for burst size less than limit")
	}

	expectedError := "burst size cannot be less than limit"
	if err.Error() != expectedError {
		t.Errorf("Expected error %s, got %s", expectedError, err.Error())
	}
}

func TestRateLimit_Allow_FixedWindow_AllowsWithinLimit(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 5, time.Minute, StrategyFixedWindow)

	// Act
	allowed, err := rateLimit.Allow(3)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected request to be allowed")
	}

	if rateLimit.Current != 3 {
		t.Errorf("Expected current count to be 3, got %d", rateLimit.Current)
	}
}

func TestRateLimit_Allow_FixedWindow_DeniesExceedingLimit(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 5, time.Minute, StrategyFixedWindow)
	rateLimit.Current = 4 // Already at 4

	// Act
	allowed, err := rateLimit.Allow(2) // This would exceed limit of 5

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if allowed {
		t.Error("Expected request to be denied")
	}

	if rateLimit.Current != 4 {
		t.Errorf("Expected current count to remain 4, got %d", rateLimit.Current)
	}
}

func TestRateLimit_Allow_FixedWindow_ResetsAfterWindow(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 5, time.Millisecond, StrategyFixedWindow)
	rateLimit.Current = 5 // At limit

	// Wait for window to expire
	time.Sleep(2 * time.Millisecond)

	// Act
	allowed, err := rateLimit.Allow(1)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected request to be allowed after window reset")
	}

	if rateLimit.Current != 1 {
		t.Errorf("Expected current count to be reset to 1, got %d", rateLimit.Current)
	}
}

func TestRateLimit_Allow_TokenBucket_AllowsWithSufficientTokens(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Minute, StrategyTokenBucket)

	// Act
	allowed, err := rateLimit.Allow(5)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected request to be allowed")
	}

	expectedTokens := 10.0 - 5.0
	if rateLimit.Tokens != expectedTokens {
		t.Errorf("Expected tokens to be %f, got %f", expectedTokens, rateLimit.Tokens)
	}
}

func TestRateLimit_Allow_TokenBucket_DeniesInsufficientTokens(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Minute, StrategyTokenBucket)
	rateLimit.Tokens = 3 // Only 3 tokens available

	// Act
	allowed, err := rateLimit.Allow(5) // Need 5 tokens

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if allowed {
		t.Error("Expected request to be denied")
	}

	expectedTokens := 3.0
	if math.Abs(rateLimit.Tokens-expectedTokens) > 0.001 {
		t.Errorf("Expected tokens to remain approximately %.3f, got %.6f", expectedTokens, rateLimit.Tokens)
	}
}

func TestRateLimit_Allow_TokenBucket_RefillsTokens(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Second, StrategyTokenBucket)
	rateLimit.Tokens = 5                                           // Start with half tokens
	rateLimit.LastRefill = time.Now().Add(-100 * time.Millisecond) // 100ms ago

	// Act
	allowed, err := rateLimit.Allow(1)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected request to be allowed")
	}

	// Should have refilled some tokens
	if rateLimit.Tokens <= 4 { // Should be more than 5-1=4 due to refill
		t.Errorf("Expected tokens to be refilled, got %f", rateLimit.Tokens)
	}
}

func TestRateLimit_Allow_BlockedRateLimit_DeniesRequests(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Minute, StrategyFixedWindow)
	rateLimit.Block(time.Minute) // Block for 1 minute

	// Act
	allowed, err := rateLimit.Allow(1)

	// Assert
	if err == nil {
		t.Fatal("Expected error for blocked rate limit")
	}

	if allowed {
		t.Error("Expected request to be denied")
	}
}

func TestRateLimit_Allow_ExpiredBlock_AllowsRequests(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Minute, StrategyFixedWindow)
	rateLimit.Block(time.Millisecond) // Block for very short time

	// Wait for block to expire
	time.Sleep(2 * time.Millisecond)

	// Act
	allowed, err := rateLimit.Allow(1)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error after block expiry, got %v", err)
	}

	if !allowed {
		t.Error("Expected request to be allowed after block expiry")
	}

	if rateLimit.Blocked {
		t.Error("Expected blocked status to be cleared")
	}
}

func TestRateLimit_Allow_SlidingWindow_CalculatesWeightedAverage(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Millisecond, StrategySlidingWindow)
	rateLimit.Current = 5
	rateLimit.WindowStart = time.Now().Add(-500 * time.Microsecond) // Half window ago

	// Act
	allowed, err := rateLimit.Allow(3)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected request to be allowed in sliding window")
	}

	// Current should be less than 5+3=8 due to sliding window decay
	if rateLimit.Current >= 8 {
		t.Errorf("Expected current to be less than 8 due to sliding window, got %d", rateLimit.Current)
	}
}

func TestRateLimit_Allow_LeakyBucket_LeaksTokens(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Second, StrategyLeakyBucket)
	rateLimit.Tokens = 8                                           // Start with 8 tokens in bucket
	rateLimit.LastRefill = time.Now().Add(-100 * time.Millisecond) // 100ms ago

	// Act
	allowed, err := rateLimit.Allow(2)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected request to be allowed")
	}

	// Should have leaked some tokens and then added 2
	expectedMaxTokens := 8 + 2 // If no leaking occurred
	if rateLimit.Tokens > float64(expectedMaxTokens) {
		t.Errorf("Expected tokens to be at most %f, got %f", float64(expectedMaxTokens), rateLimit.Tokens)
	}
}

func TestRateLimit_Allow_LeakyBucket_PreventsOverflow(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Second, StrategyLeakyBucket)
	rateLimit.Tokens = 9     // Already 9 tokens
	rateLimit.BurstSize = 10 // Max 10 tokens

	// Act
	allowed, err := rateLimit.Allow(2) // This would overflow

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if allowed {
		t.Error("Expected request to be denied due to bucket overflow")
	}

	expectedTokens := 9.0
	if math.Abs(rateLimit.Tokens-expectedTokens) > 0.001 {
		t.Errorf("Expected tokens to remain approximately %.3f, got %.6f", expectedTokens, rateLimit.Tokens)
	}
}

func TestRateLimit_Reset_ResetsAllCounters(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Minute, StrategyFixedWindow)
	rateLimit.Current = 5
	rateLimit.Tokens = 3
	rateLimit.Block(time.Minute)

	// Act
	rateLimit.Reset()

	// Assert
	if rateLimit.Current != 0 {
		t.Errorf("Expected current to be reset to 0, got %d", rateLimit.Current)
	}

	if rateLimit.Tokens != float64(rateLimit.Limit) {
		t.Errorf("Expected tokens to be reset to %f, got %f", float64(rateLimit.Limit), rateLimit.Tokens)
	}

	if rateLimit.Blocked {
		t.Error("Expected blocked status to be cleared")
	}
}

func TestRateLimit_Block_SetsBlockedStatus(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Minute, StrategyFixedWindow)
	blockDuration := time.Hour

	// Act
	rateLimit.Block(blockDuration)

	// Assert
	if !rateLimit.Blocked {
		t.Error("Expected rate limit to be blocked")
	}

	expectedBlockedUntil := time.Now().Add(blockDuration)
	timeDiff := rateLimit.BlockedUntil.Sub(expectedBlockedUntil)
	if timeDiff > time.Second || timeDiff < -time.Second {
		t.Errorf("Expected blocked until to be around %v, got %v", expectedBlockedUntil, rateLimit.BlockedUntil)
	}
}

func TestRateLimit_GetStatus_ReturnsCorrectStatus(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Minute, StrategyFixedWindow)
	rateLimit.Current = 7

	// Act
	status := rateLimit.GetStatus()

	// Assert
	if status.Key != rateLimit.Key {
		t.Errorf("Expected key %s, got %s", rateLimit.Key, status.Key)
	}

	if status.Limit != rateLimit.Limit {
		t.Errorf("Expected limit %d, got %d", rateLimit.Limit, status.Limit)
	}

	expectedRemaining := int64(3) // 10 - 7
	if status.Remaining != expectedRemaining {
		t.Errorf("Expected remaining %d, got %d", expectedRemaining, status.Remaining)
	}

	if status.Blocked != rateLimit.Blocked {
		t.Errorf("Expected blocked %v, got %v", rateLimit.Blocked, status.Blocked)
	}
}

func TestRateLimit_GetStatus_TokenBucketStrategy_UsesTokensForRemaining(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 10, time.Minute, StrategyTokenBucket)
	rateLimit.Tokens = 6.5

	// Act
	status := rateLimit.GetStatus()

	// Assert
	expectedRemaining := int64(6) // Floor of 6.5
	if status.Remaining != expectedRemaining {
		t.Errorf("Expected remaining %d, got %d", expectedRemaining, status.Remaining)
	}
}

func TestRateLimitStore_NewRateLimitStore_InitializesCorrectly(t *testing.T) {
	// Act
	store := NewRateLimitStore()

	// Assert
	if store.limits == nil {
		t.Error("Expected limits map to be initialized")
	}
}

func TestRateLimitStore_Get_CreatesNewRateLimit(t *testing.T) {
	// Arrange
	store := NewRateLimitStore()
	key := RateLimitKey("user:123")
	defaultLimit := int64(100)
	defaultWindow := time.Minute

	// Act
	rateLimit, err := store.Get(key, defaultLimit, defaultWindow)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rateLimit.Key != key {
		t.Errorf("Expected key %s, got %s", key, rateLimit.Key)
	}

	if rateLimit.Limit != defaultLimit {
		t.Errorf("Expected limit %d, got %d", defaultLimit, rateLimit.Limit)
	}

	if rateLimit.Window != defaultWindow {
		t.Errorf("Expected window %v, got %v", defaultWindow, rateLimit.Window)
	}
}

func TestRateLimitStore_Get_ExistingRateLimit_ReturnsExisting(t *testing.T) {
	// Arrange
	store := NewRateLimitStore()
	key := RateLimitKey("user:123")

	// Create first rate limit
	rateLimit1, _ := store.Get(key, 100, time.Minute)
	rateLimit1.Current = 50 // Modify it

	// Act
	rateLimit2, err := store.Get(key, 200, time.Hour) // Different defaults

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rateLimit2 != rateLimit1 {
		t.Error("Expected to get the same rate limit instance")
	}

	if rateLimit2.Current != 50 {
		t.Errorf("Expected current to be preserved as 50, got %d", rateLimit2.Current)
	}

	// Should still have original config, not new defaults
	if rateLimit2.Limit != 100 {
		t.Errorf("Expected original limit 100, got %d", rateLimit2.Limit)
	}
}

func TestRateLimitStore_Remove_RemovesRateLimit(t *testing.T) {
	// Arrange
	store := NewRateLimitStore()
	key := RateLimitKey("user:123")
	store.Get(key, 100, time.Minute) // Create rate limit

	// Act
	store.Remove(key)

	// Get again should create new one
	rateLimit, _ := store.Get(key, 200, time.Hour)

	// Assert
	if rateLimit.Limit != 200 {
		t.Errorf("Expected new rate limit with limit 200, got %d", rateLimit.Limit)
	}

	if rateLimit.Window != time.Hour {
		t.Errorf("Expected new rate limit with window 1h, got %v", rateLimit.Window)
	}
}

func TestRateLimitStore_CleanupExpired_RemovesOldRateLimits(t *testing.T) {
	// Arrange
	store := NewRateLimitStore()

	// Create old rate limit
	oldKey := RateLimitKey("old:123")
	oldRateLimit, _ := store.Get(oldKey, 100, time.Minute)
	oldRateLimit.UpdatedAt = time.Now().Add(-2 * time.Hour) // 2 hours ago

	// Create recent rate limit
	recentKey := RateLimitKey("recent:456")
	recentRateLimit, _ := store.Get(recentKey, 100, time.Minute)
	recentRateLimit.UpdatedAt = time.Now().Add(-10 * time.Minute) // 10 minutes ago

	maxAge := time.Hour // Remove anything older than 1 hour

	// Act
	removed := store.CleanupExpired(maxAge)

	// Assert
	if removed != 1 {
		t.Errorf("Expected 1 rate limit to be removed, got %d", removed)
	}

	// Old rate limit should create new instance
	newOldRateLimit, _ := store.Get(oldKey, 100, time.Minute)
	if newOldRateLimit.Current != 0 {
		t.Errorf("Expected new rate limit to have current 0, got %d", newOldRateLimit.Current)
	}

	// Recent rate limit should still exist
	stillRecentRateLimit, _ := store.Get(recentKey, 100, time.Minute)
	if stillRecentRateLimit != recentRateLimit {
		t.Error("Expected recent rate limit to still exist")
	}
}

func TestRateLimit_Allow_ConcurrentAccess_IsSafe(t *testing.T) {
	// Arrange
	rateLimit, _ := NewRateLimit(RateLimitKey("user:123"), 1000, time.Second, StrategyFixedWindow)

	// Act - Run concurrent requests
	numGoroutines := 100
	results := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			allowed, _ := rateLimit.Allow(1)
			results <- allowed
		}()
	}

	// Collect results
	var allowedCount int
	for i := 0; i < numGoroutines; i++ {
		if <-results {
			allowedCount++
		}
	}

	// Assert
	if allowedCount > 1000 {
		t.Errorf("Expected at most 1000 requests to be allowed, got %d", allowedCount)
	}

	if rateLimit.Current > 1000 {
		t.Errorf("Expected current count to not exceed limit 1000, got %d", rateLimit.Current)
	}
}

func TestGenerateRateLimitID_GeneratesUniqueIDs(t *testing.T) {
	// Arrange
	key1 := RateLimitKey("user:123")
	key2 := RateLimitKey("user:456")

	// Act
	id1 := generateRateLimitID(key1)
	id2 := generateRateLimitID(key2)
	id3 := generateRateLimitID(key1) // Same key again

	// Assert
	if id1 == id2 {
		t.Error("Expected different IDs for different keys")
	}

	if id1 == id3 {
		t.Error("Expected different IDs even for same key (due to timestamp)")
	}

	// IDs should contain the key
	if !containsString(id1, string(key1)) {
		t.Errorf("Expected ID %s to contain key %s", id1, key1)
	}

	if !containsString(id2, string(key2)) {
		t.Errorf("Expected ID %s to contain key %s", id2, key2)
	}
}

func TestIsValidStrategy_ValidStrategies_ReturnsTrue(t *testing.T) {
	validStrategies := []RateLimitStrategy{
		StrategyFixedWindow,
		StrategySlidingWindow,
		StrategyTokenBucket,
		StrategyLeakyBucket,
	}

	for _, strategy := range validStrategies {
		if !isValidStrategy(strategy) {
			t.Errorf("Expected strategy %s to be valid", strategy)
		}
	}
}

func TestIsValidStrategy_InvalidStrategy_ReturnsFalse(t *testing.T) {
	// Arrange
	invalidStrategy := RateLimitStrategy("invalid_strategy")

	// Act
	isValid := isValidStrategy(invalidStrategy)

	// Assert
	if isValid {
		t.Errorf("Expected strategy %s to be invalid", invalidStrategy)
	}
}
