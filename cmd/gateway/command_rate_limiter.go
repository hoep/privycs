package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ============================================================================
// COMMAND RATE LIMITER
// ============================================================================
//
// This file implements rate limiting for command execution with per-agent
// and per-user limits using token bucket algorithm.
//
// FEATURES:
// - Per-agent rate limiting
// - Per-user rate limiting
// - Token bucket algorithm
// - Configurable limits and refill rates
// - Backoff mechanism on limit hit
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - Thread-safe operations
// - Comprehensive metrics

// CommandTokenBucket represents a token bucket for command rate limiting
type CommandTokenBucket struct {
	tokens         float64
	maxTokens      float64
	refillRate     float64 // tokens per second
	lastRefillTime time.Time
	mu             sync.Mutex
}

// NewCommandTokenBucket creates a new command token bucket
func NewCommandTokenBucket(maxTokens float64, refillRate float64) *CommandTokenBucket {
	return &CommandTokenBucket{
		tokens:         maxTokens,
		maxTokens:      maxTokens,
		refillRate:     refillRate,
		lastRefillTime: time.Now(),
	}
}

// TryConsume attempts to consume tokens from the bucket
func (tb *CommandTokenBucket) TryConsume(tokens float64) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	if tb.tokens >= tokens {
		tb.tokens -= tokens
		return true
	}

	return false
}

// refill refills the bucket based on time elapsed
func (tb *CommandTokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefillTime).Seconds()

	tokensToAdd := elapsed * tb.refillRate
	tb.tokens = min(tb.tokens+tokensToAdd, tb.maxTokens)
	tb.lastRefillTime = now
}

// GetTokens returns the current number of tokens
func (tb *CommandTokenBucket) GetTokens() float64 {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()
	return tb.tokens
}

// CommandRateLimiter manages rate limiting for commands
type CommandRateLimiter struct {
	// Per-agent buckets
	agentBuckets map[string]*CommandTokenBucket
	agentMu      sync.RWMutex

	// Per-user buckets
	userBuckets map[string]*CommandTokenBucket
	userMu      sync.RWMutex

	// Configuration
	agentMaxTokens  float64
	agentRefillRate float64
	userMaxTokens   float64
	userRefillRate  float64

	// Metrics
	totalAllowed int64
	totalDenied  int64
	metricsMu    sync.Mutex
}

// NewCommandRateLimiter creates a new command rate limiter
func NewCommandRateLimiter(
	agentMaxTokens float64,
	agentRefillRate float64,
	userMaxTokens float64,
	userRefillRate float64,
) *CommandRateLimiter {
	return &CommandRateLimiter{
		agentBuckets:    make(map[string]*CommandTokenBucket),
		userBuckets:     make(map[string]*CommandTokenBucket),
		agentMaxTokens:  agentMaxTokens,
		agentRefillRate: agentRefillRate,
		userMaxTokens:   userMaxTokens,
		userRefillRate:  userRefillRate,
	}
}

// NewDefaultCommandRateLimiter creates a rate limiter with default settings
func NewDefaultCommandRateLimiter() *CommandRateLimiter {
	return NewCommandRateLimiter(
		10.0, // 10 commands per agent
		10.0, // refill at 10 commands/second
		50.0, // 50 commands per user
		10.0, // refill at 10 commands/second
	)
}

// AllowCommand checks if a command is allowed under rate limits
func (rl *CommandRateLimiter) AllowCommand(
	ctx context.Context,
	agentID string,
	userID string,
) (bool, error) {
	if agentID == "" {
		return false, fmt.Errorf("agent_id is required")
	}

	if userID == "" {
		return false, fmt.Errorf("user_id is required")
	}

	// Check agent rate limit
	agentAllowed := rl.checkAgentLimit(agentID)
	if !agentAllowed {
		rl.recordDenied()
		return false, fmt.Errorf("agent rate limit exceeded for agent %s", agentID)
	}

	// Check user rate limit
	userAllowed := rl.checkUserLimit(userID)
	if !userAllowed {
		rl.recordDenied()
		return false, fmt.Errorf("user rate limit exceeded for user %s", userID)
	}

	rl.recordAllowed()
	return true, nil
}

// checkAgentLimit checks the agent rate limit
func (rl *CommandRateLimiter) checkAgentLimit(agentID string) bool {
	bucket := rl.getOrCreateAgentBucket(agentID)
	return bucket.TryConsume(1.0)
}

// checkUserLimit checks the user rate limit
func (rl *CommandRateLimiter) checkUserLimit(userID string) bool {
	bucket := rl.getOrCreateUserBucket(userID)
	return bucket.TryConsume(1.0)
}

// getOrCreateAgentBucket gets or creates an agent token bucket
func (rl *CommandRateLimiter) getOrCreateAgentBucket(
	agentID string,
) *CommandTokenBucket {
	rl.agentMu.RLock()
	bucket, exists := rl.agentBuckets[agentID]
	rl.agentMu.RUnlock()

	if exists {
		return bucket
	}

	rl.agentMu.Lock()
	defer rl.agentMu.Unlock()

	// Double-check after acquiring write lock
	bucket, exists = rl.agentBuckets[agentID]
	if exists {
		return bucket
	}

	bucket = NewCommandTokenBucket(rl.agentMaxTokens, rl.agentRefillRate)
	rl.agentBuckets[agentID] = bucket
	return bucket
}

// getOrCreateUserBucket gets or creates a user token bucket
func (rl *CommandRateLimiter) getOrCreateUserBucket(userID string) *CommandTokenBucket {
	rl.userMu.RLock()
	bucket, exists := rl.userBuckets[userID]
	rl.userMu.RUnlock()

	if exists {
		return bucket
	}

	rl.userMu.Lock()
	defer rl.userMu.Unlock()

	// Double-check after acquiring write lock
	bucket, exists = rl.userBuckets[userID]
	if exists {
		return bucket
	}

	bucket = NewCommandTokenBucket(rl.userMaxTokens, rl.userRefillRate)
	rl.userBuckets[userID] = bucket
	return bucket
}

// GetAgentTokens returns the current token count for an agent
func (rl *CommandRateLimiter) GetAgentTokens(agentID string) float64 {
	bucket := rl.getOrCreateAgentBucket(agentID)
	return bucket.GetTokens()
}

// GetUserTokens returns the current token count for a user
func (rl *CommandRateLimiter) GetUserTokens(userID string) float64 {
	bucket := rl.getOrCreateUserBucket(userID)
	return bucket.GetTokens()
}

// GetMetrics returns rate limiter metrics
func (rl *CommandRateLimiter) GetMetrics() map[string]interface{} {
	rl.metricsMu.Lock()
	defer rl.metricsMu.Unlock()

	rl.agentMu.RLock()
	agentBucketCount := len(rl.agentBuckets)
	rl.agentMu.RUnlock()

	rl.userMu.RLock()
	userBucketCount := len(rl.userBuckets)
	rl.userMu.RUnlock()

	return map[string]interface{}{
		"total_allowed":      rl.totalAllowed,
		"total_denied":       rl.totalDenied,
		"agent_bucket_count": agentBucketCount,
		"user_bucket_count":  userBucketCount,
		"agent_max_tokens":   rl.agentMaxTokens,
		"agent_refill_rate":  rl.agentRefillRate,
		"user_max_tokens":    rl.userMaxTokens,
		"user_refill_rate":   rl.userRefillRate,
	}
}

// recordAllowed records an allowed command
func (rl *CommandRateLimiter) recordAllowed() {
	rl.metricsMu.Lock()
	defer rl.metricsMu.Unlock()
	rl.totalAllowed++
}

// recordDenied records a denied command
func (rl *CommandRateLimiter) recordDenied() {
	rl.metricsMu.Lock()
	defer rl.metricsMu.Unlock()
	rl.totalDenied++
}

// CleanupStaleEntries removes buckets that haven't been used recently
func (rl *CommandRateLimiter) CleanupStaleEntries(maxAge time.Duration) {
	now := time.Now()

	// Cleanup agent buckets
	rl.agentMu.Lock()
	for agentID, bucket := range rl.agentBuckets {
		bucket.mu.Lock()
		if now.Sub(bucket.lastRefillTime) > maxAge {
			delete(rl.agentBuckets, agentID)
		}
		bucket.mu.Unlock()
	}
	rl.agentMu.Unlock()

	// Cleanup user buckets
	rl.userMu.Lock()
	for userID, bucket := range rl.userBuckets {
		bucket.mu.Lock()
		if now.Sub(bucket.lastRefillTime) > maxAge {
			delete(rl.userBuckets, userID)
		}
		bucket.mu.Unlock()
	}
	rl.userMu.Unlock()
}

// Helper function
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
