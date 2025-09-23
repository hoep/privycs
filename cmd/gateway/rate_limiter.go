package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter implements a token bucket rate limiter for security operations
type RateLimiter struct {
	mu           sync.RWMutex
	buckets      map[string]*TokenBucket
	globalLimit  int
	windowSize   time.Duration
	cleanupTicker *time.Ticker
	stopChan     chan bool
}

// TokenBucket represents a token bucket for rate limiting
type TokenBucket struct {
	capacity     int
	tokens       int
	refillRate   int           // tokens per second
	lastRefill   time.Time
	mutex        sync.Mutex
}

// RateLimitResult represents the result of a rate limit check
type RateLimitResult struct {
	Allowed       bool          `json:"allowed"`
	RemainingTokens int         `json:"remaining_tokens"`
	ResetTime     time.Time     `json:"reset_time"`
	RetryAfter    time.Duration `json:"retry_after"`
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(globalLimit int, windowSize time.Duration) *RateLimiter {
	rl := &RateLimiter{
		buckets:     make(map[string]*TokenBucket),
		globalLimit: globalLimit,
		windowSize:  windowSize,
		stopChan:    make(chan bool),
	}

	// Start cleanup routine
	rl.cleanupTicker = time.NewTicker(5 * time.Minute)
	go rl.cleanupRoutine()

	log.Printf("INFO: Rate limiter initialized with global limit: %d, window: %v", globalLimit, windowSize)
	return rl
}

// CheckLimit checks if a request should be rate limited
func (rl *RateLimiter) CheckLimit(identifier string, operation string, tokensRequired int) *RateLimitResult {
	key := fmt.Sprintf("%s:%s", identifier, operation)
	
	rl.mu.Lock()
	bucket, exists := rl.buckets[key]
	if !exists {
		bucket = rl.createBucket(operation)
		rl.buckets[key] = bucket
	}
	rl.mu.Unlock()

	return bucket.consumeTokens(tokensRequired)
}

// createBucket creates a new token bucket based on operation type
func (rl *RateLimiter) createBucket(operation string) *TokenBucket {
	var capacity, refillRate int

	switch operation {
	case "database_password_rotation":
		capacity = 3    // Allow 3 attempts
		refillRate = 1  // Refill 1 token per hour (implemented as 1/3600 per second)
	case "jwt_secret_rotation":
		capacity = 2    // Allow 2 attempts
		refillRate = 1  // Refill 1 token per hour
	case "security_login":
		capacity = 5    // Allow 5 login attempts
		refillRate = 2  // Refill 2 tokens per hour
	default:
		capacity = 10   // Default capacity
		refillRate = 5  // Default refill rate
	}

	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity, // Start with full bucket
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// consumeTokens attempts to consume tokens from the bucket
func (tb *TokenBucket) consumeTokens(tokensRequired int) *RateLimitResult {
	tb.mutex.Lock()
	defer tb.mutex.Unlock()

	// Refill bucket based on time elapsed
	tb.refill()

	result := &RateLimitResult{
		RemainingTokens: tb.tokens,
		ResetTime:       tb.calculateResetTime(),
	}

	if tb.tokens >= tokensRequired {
		tb.tokens -= tokensRequired
		result.Allowed = true
		result.RemainingTokens = tb.tokens
		log.Printf("DEBUG: Rate limit check passed. Tokens remaining: %d", tb.tokens)
	} else {
		result.Allowed = false
		result.RetryAfter = tb.calculateRetryAfter(tokensRequired)
		log.Printf("DEBUG: Rate limit exceeded. Tokens available: %d, required: %d", tb.tokens, tokensRequired)
	}

	return result
}

// refill adds tokens to the bucket based on elapsed time
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	
	// Calculate tokens to add (refillRate per hour, so divide by 3600)
	tokensToAdd := int(elapsed.Seconds()) * tb.refillRate / 3600
	
	if tokensToAdd > 0 {
		tb.tokens += tokensToAdd
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastRefill = now
		log.Printf("DEBUG: Token bucket refilled. Added: %d, current: %d, capacity: %d", 
			tokensToAdd, tb.tokens, tb.capacity)
	}
}

// calculateResetTime calculates when the bucket will be full again
func (tb *TokenBucket) calculateResetTime() time.Time {
	if tb.tokens >= tb.capacity {
		return time.Now()
	}
	
	tokensNeeded := tb.capacity - tb.tokens
	secondsToFull := tokensNeeded * 3600 / tb.refillRate
	return time.Now().Add(time.Duration(secondsToFull) * time.Second)
}

// calculateRetryAfter calculates how long to wait before retrying
func (tb *TokenBucket) calculateRetryAfter(tokensRequired int) time.Duration {
	if tb.tokens >= tokensRequired {
		return 0
	}
	
	tokensNeeded := tokensRequired - tb.tokens
	secondsToWait := tokensNeeded * 3600 / tb.refillRate
	return time.Duration(secondsToWait) * time.Second
}

// cleanupRoutine removes old, unused buckets
func (rl *RateLimiter) cleanupRoutine() {
	for {
		select {
		case <-rl.cleanupTicker.C:
			rl.cleanup()
		case <-rl.stopChan:
			log.Printf("INFO: Rate limiter cleanup routine stopped")
			return
		}
	}
}

// cleanup removes buckets that haven't been used recently
func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	cutoff := time.Now().Add(-24 * time.Hour)
	removed := 0

	for key, bucket := range rl.buckets {
		bucket.mutex.Lock()
		if bucket.lastRefill.Before(cutoff) {
			delete(rl.buckets, key)
			removed++
		}
		bucket.mutex.Unlock()
	}

	if removed > 0 {
		log.Printf("DEBUG: Rate limiter cleanup removed %d old buckets", removed)
	}
}

// GetBucketInfo returns information about a specific bucket
func (rl *RateLimiter) GetBucketInfo(identifier, operation string) map[string]interface{} {
	key := fmt.Sprintf("%s:%s", identifier, operation)
	
	rl.mu.RLock()
	bucket, exists := rl.buckets[key]
	rl.mu.RUnlock()

	if !exists {
		return map[string]interface{}{
			"exists": false,
		}
	}

	bucket.mutex.Lock()
	defer bucket.mutex.Unlock()

	return map[string]interface{}{
		"exists":        true,
		"capacity":      bucket.capacity,
		"tokens":        bucket.tokens,
		"refill_rate":   bucket.refillRate,
		"last_refill":   bucket.lastRefill,
		"reset_time":    bucket.calculateResetTime(),
	}
}

// GetGlobalStats returns global rate limiter statistics
func (rl *RateLimiter) GetGlobalStats() map[string]interface{} {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	return map[string]interface{}{
		"total_buckets":  len(rl.buckets),
		"global_limit":   rl.globalLimit,
		"window_size":    rl.windowSize,
	}
}

// ResetBucket resets a specific bucket (admin function)
func (rl *RateLimiter) ResetBucket(identifier, operation string) {
	key := fmt.Sprintf("%s:%s", identifier, operation)
	
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if bucket, exists := rl.buckets[key]; exists {
		bucket.mutex.Lock()
		bucket.tokens = bucket.capacity
		bucket.lastRefill = time.Now()
		bucket.mutex.Unlock()
		log.Printf("INFO: Rate limit bucket reset for %s", key)
	}
}

// Stop stops the rate limiter
func (rl *RateLimiter) Stop() {
	if rl.cleanupTicker != nil {
		rl.cleanupTicker.Stop()
	}
	close(rl.stopChan)
}

// SecurityRateLimitMiddleware creates middleware for security rate limiting
func (rl *RateLimiter) SecurityRateLimitMiddleware(operation string, tokensRequired int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract client identifier (IP address)
			clientIP := getClientIPFromRequest(r)
			
			// Check rate limit
			result := rl.CheckLimit(clientIP, operation, tokensRequired)
			
			if !result.Allowed {
				// Set rate limit headers
				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", tokensRequired))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetTime.Unix()))
				w.Header().Set("Retry-After", fmt.Sprintf("%.0f", result.RetryAfter.Seconds()))
				
				log.Printf("SECURITY: Rate limit exceeded for %s operation from IP %s", operation, clientIP)
				http.Error(w, "Rate limit exceeded. Too many requests.", http.StatusTooManyRequests)
				return
			}

			// Set rate limit headers for successful requests
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.RemainingTokens))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetTime.Unix()))

			next.ServeHTTP(w, r)
		})
	}
}

// getClientIPFromRequest extracts client IP from request
func getClientIPFromRequest(r *http.Request) string {
	// Check X-Forwarded-For header
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return strings.Split(forwarded, ",")[0]
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}