package main

// Tests for rate_limiter.go. All 15 funcs were 0%%. Pure in-memory token
// bucket logic plus HTTP middleware -- no DB required.

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// newRateLimiterForTest constructs a limiter and registers Stop() so the
// background cleanupRoutine goroutine terminates with the test.
func newRateLimiterForTest(t *testing.T) *RateLimiter {
	t.Helper()
	rl := NewRateLimiter(100, time.Minute)
	t.Cleanup(rl.Stop)
	return rl
}

// ============================================================================
// Constructor + lifecycle
// ============================================================================

func TestNewRateLimiter(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	if rl == nil {
		t.Fatal("constructor returned nil")
	}
	if rl.buckets == nil {
		t.Error("buckets not initialised")
	}
	if rl.globalLimit != 100 {
		t.Errorf("globalLimit = %d", rl.globalLimit)
	}
}

// ============================================================================
// CheckLimit + createBucket -- 4 operation branches
// ============================================================================

func TestRateLimiter_CheckLimit_FreshBucketAllowed(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	// Fresh bucket for "security_login" has capacity=5; consuming 1 should pass.
	result := rl.CheckLimit("1.2.3.4", "security_login", 1)
	if !result.Allowed {
		t.Error("first request should be allowed")
	}
	if result.RemainingTokens != 4 {
		t.Errorf("remaining = %d want 4", result.RemainingTokens)
	}
}

func TestRateLimiter_CheckLimit_ExhaustionRejects(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	// security_login has capacity=5. Consume all 5, then 6th must reject.
	for i := 0; i < 5; i++ {
		if r := rl.CheckLimit("1.2.3.4", "security_login", 1); !r.Allowed {
			t.Errorf("request %d should be allowed", i)
		}
	}
	r := rl.CheckLimit("1.2.3.4", "security_login", 1)
	if r.Allowed {
		t.Error("6th request must be rejected (capacity exhausted)")
	}
	if r.RetryAfter <= 0 {
		t.Errorf("RetryAfter should be > 0 when rejected, got %v", r.RetryAfter)
	}
}

func TestRateLimiter_CheckLimit_PerOperationBranches(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	// All 4 operation switch branches return different capacities:
	cases := []struct {
		op       string
		capacity int
	}{
		{"database_password_rotation", 3},
		{"jwt_secret_rotation", 2},
		{"security_login", 5},
		{"unknown_op", 10}, // default
	}
	for _, c := range cases {
		result := rl.CheckLimit("1.2.3.4", c.op, 1)
		// First consumption leaves capacity-1 tokens.
		want := c.capacity - 1
		if result.RemainingTokens != want {
			t.Errorf("op %q: remaining = %d want %d (capacity %d)",
				c.op, result.RemainingTokens, want, c.capacity)
		}
	}
}

func TestRateLimiter_CheckLimit_PerIdentifierIsolation(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	// Different identifiers get independent buckets.
	for i := 0; i < 5; i++ {
		rl.CheckLimit("1.2.3.4", "security_login", 1)
	}
	// Different IP still has its full bucket.
	r := rl.CheckLimit("5.6.7.8", "security_login", 1)
	if !r.Allowed {
		t.Error("different identifier should have its own bucket")
	}
}

// ============================================================================
// TokenBucket.refill / calculateResetTime / calculateRetryAfter
// ============================================================================

func TestTokenBucket_refill_DoesNotExceedCapacity(t *testing.T) {
	t.Parallel()
	tb := &TokenBucket{
		capacity:   10,
		tokens:     10,    // already at capacity
		refillRate: 10000, // very high to ensure we'd overflow without clamp
		lastRefill: time.Now().Add(-2 * time.Hour),
	}
	tb.refill()
	if tb.tokens != 10 {
		t.Errorf("tokens = %d want 10 (must clamp to capacity)", tb.tokens)
	}
}

func TestTokenBucket_refill_NoChangeForShortElapsed(t *testing.T) {
	t.Parallel()
	tb := &TokenBucket{
		capacity:   10,
		tokens:     5,
		refillRate: 1, // 1 token/hour -> need 3600s for 1 token
		lastRefill: time.Now(),
	}
	tb.refill()
	// No elapsed time -> tokensToAdd = 0 -> no change.
	if tb.tokens != 5 {
		t.Errorf("tokens = %d want 5 (no refill for ~0 elapsed)", tb.tokens)
	}
}

func TestTokenBucket_calculateResetTime_AlreadyFullReturnsNow(t *testing.T) {
	t.Parallel()
	tb := &TokenBucket{capacity: 10, tokens: 10, refillRate: 1}
	t0 := time.Now()
	got := tb.calculateResetTime()
	if got.Before(t0) || got.After(t0.Add(time.Second)) {
		t.Errorf("full bucket reset time should be ~now: %v", got)
	}
}

func TestTokenBucket_calculateResetTime_PartialBucket(t *testing.T) {
	t.Parallel()
	tb := &TokenBucket{capacity: 10, tokens: 4, refillRate: 6}
	// Need 6 tokens, rate is 6/hour -> reset in 1 hour.
	got := tb.calculateResetTime()
	expectedDelay := time.Hour
	delay := time.Until(got)
	if delay < expectedDelay-time.Minute || delay > expectedDelay+time.Minute {
		t.Errorf("reset time should be ~1h from now, got delay %v", delay)
	}
}

func TestTokenBucket_calculateRetryAfter_HaveEnoughTokens(t *testing.T) {
	t.Parallel()
	tb := &TokenBucket{capacity: 10, tokens: 5, refillRate: 1}
	if got := tb.calculateRetryAfter(3); got != 0 {
		t.Errorf("have enough tokens -> retry should be 0, got %v", got)
	}
}

func TestTokenBucket_calculateRetryAfter_NotEnoughTokens(t *testing.T) {
	t.Parallel()
	tb := &TokenBucket{capacity: 10, tokens: 1, refillRate: 6}
	// Need 7 tokens, have 1 -> need 6 more -> 6*3600/6 = 3600s = 1h.
	got := tb.calculateRetryAfter(7)
	if got < 50*time.Minute || got > 70*time.Minute {
		t.Errorf("retry-after should be ~1h, got %v", got)
	}
}

// ============================================================================
// cleanup -- removes stale buckets
// ============================================================================

func TestRateLimiter_cleanup_RemovesOldBuckets(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	// Add 2 buckets: one stale (last refill 48h ago), one fresh.
	rl.mu.Lock()
	rl.buckets["1.1.1.1:op"] = &TokenBucket{
		capacity: 10, tokens: 10, lastRefill: time.Now().Add(-48 * time.Hour),
	}
	rl.buckets["2.2.2.2:op"] = &TokenBucket{
		capacity: 10, tokens: 10, lastRefill: time.Now(),
	}
	rl.mu.Unlock()
	rl.cleanup()
	rl.mu.RLock()
	defer rl.mu.RUnlock()
	if _, exists := rl.buckets["1.1.1.1:op"]; exists {
		t.Error("48h-old bucket should be cleaned up")
	}
	if _, exists := rl.buckets["2.2.2.2:op"]; !exists {
		t.Error("fresh bucket should be retained")
	}
}

// ============================================================================
// GetBucketInfo + GetGlobalStats
// ============================================================================

func TestRateLimiter_GetBucketInfo_NotExists(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	info := rl.GetBucketInfo("nope", "op")
	if info["exists"] != false {
		t.Errorf("non-existent bucket info: %+v", info)
	}
}

func TestRateLimiter_GetBucketInfo_Exists(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	rl.CheckLimit("1.2.3.4", "security_login", 1) // create bucket
	info := rl.GetBucketInfo("1.2.3.4", "security_login")
	if info["exists"] != true {
		t.Errorf("expected exists=true: %+v", info)
	}
	if info["capacity"] != 5 {
		t.Errorf("capacity = %v want 5", info["capacity"])
	}
	if info["tokens"] != 4 { // 5 - 1
		t.Errorf("tokens = %v want 4", info["tokens"])
	}
}

func TestRateLimiter_GetGlobalStats(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	rl.CheckLimit("1.1.1.1", "op", 1)
	rl.CheckLimit("2.2.2.2", "op", 1)
	stats := rl.GetGlobalStats()
	if stats["total_buckets"] != 2 {
		t.Errorf("total_buckets = %v", stats["total_buckets"])
	}
	if stats["global_limit"] != 100 {
		t.Errorf("global_limit = %v", stats["global_limit"])
	}
}

// ============================================================================
// ResetBucket
// ============================================================================

func TestRateLimiter_ResetBucket(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	// Exhaust the bucket.
	for i := 0; i < 5; i++ {
		rl.CheckLimit("1.2.3.4", "security_login", 1)
	}
	// Reset.
	rl.ResetBucket("1.2.3.4", "security_login")
	// Now should accept again.
	r := rl.CheckLimit("1.2.3.4", "security_login", 1)
	if !r.Allowed {
		t.Error("ResetBucket should restore capacity")
	}
}

func TestRateLimiter_ResetBucket_NonexistentNoOp(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	// No panic when resetting a bucket that doesn't exist.
	rl.ResetBucket("nonexistent", "op")
}

// ============================================================================
// SecurityRateLimitMiddleware
// ============================================================================

func TestRateLimiter_SecurityRateLimitMiddleware_AllowedPassesThrough(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	middleware := rl.SecurityRateLimitMiddleware("security_login", 1)
	handler := middleware(next)

	req := httptest.NewRequest("GET", "/login", nil)
	req.RemoteAddr = "1.2.3.4:12345"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if !called {
		t.Error("middleware should call next when allowed")
	}
	if w.Code != http.StatusOK {
		t.Errorf("status = %d want 200", w.Code)
	}
	if w.Header().Get("X-RateLimit-Remaining") == "" {
		t.Error("X-RateLimit-Remaining header should be set on success")
	}
}

func TestRateLimiter_SecurityRateLimitMiddleware_RejectedReturns429(t *testing.T) {
	t.Parallel()
	rl := newRateLimiterForTest(t)
	// Exhaust the bucket first.
	for i := 0; i < 5; i++ {
		rl.CheckLimit("1.2.3.4", "security_login", 1)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("middleware should NOT call next when rate-limited")
	})
	middleware := rl.SecurityRateLimitMiddleware("security_login", 1)
	handler := middleware(next)

	req := httptest.NewRequest("GET", "/login", nil)
	req.RemoteAddr = "1.2.3.4:12345"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusTooManyRequests {
		t.Errorf("status = %d want 429", w.Code)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Error("Retry-After header should be set on rejection")
	}
}

// ============================================================================
// getClientIPFromRequest -- 3 branches
// ============================================================================

func TestGetClientIPFromRequest_XForwardedFor(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Forwarded-For", "1.2.3.4, 10.0.0.1")
	got := getClientIPFromRequest(req)
	if got != "1.2.3.4" {
		t.Errorf("X-Forwarded-For first IP: got %q want 1.2.3.4", got)
	}
}

func TestGetClientIPFromRequest_XRealIP(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Real-IP", "1.2.3.4")
	got := getClientIPFromRequest(req)
	if got != "1.2.3.4" {
		t.Errorf("X-Real-IP: got %q", got)
	}
}

func TestGetClientIPFromRequest_RemoteAddrFallback(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "1.2.3.4:12345"
	got := getClientIPFromRequest(req)
	if got != "1.2.3.4" {
		t.Errorf("RemoteAddr SplitHostPort: got %q want 1.2.3.4", got)
	}
}

func TestGetClientIPFromRequest_RemoteAddrBadFormat(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "no-port-here"
	got := getClientIPFromRequest(req)
	// SplitHostPort fails -> returns the raw RemoteAddr.
	if got != "no-port-here" {
		t.Errorf("bad format fallback: got %q", got)
	}
}
