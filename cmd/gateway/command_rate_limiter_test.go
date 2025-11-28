package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewCommandTokenBucket tests token bucket creation
func TestNewCommandTokenBucket(t *testing.T) {
	bucket := NewCommandTokenBucket(10.0, 5.0)
	assert.NotNil(t, bucket)
	assert.Equal(t, 10.0, bucket.maxTokens)
	assert.Equal(t, 5.0, bucket.refillRate)
	assert.Equal(t, 10.0, bucket.tokens)
}

// TestTokenBucketTryConsume tests token consumption
func TestCommandTokenBucketTryConsume(t *testing.T) {
	bucket := NewCommandTokenBucket(10.0, 5.0)

	// Should succeed with enough tokens
	assert.True(t, bucket.TryConsume(5.0))
	assert.InDelta(t, 5.0, bucket.GetTokens(), 0.1)

	// Should succeed with exact tokens
	assert.True(t, bucket.TryConsume(5.0))
	assert.InDelta(t, 0.0, bucket.GetTokens(), 0.1)

	// Should fail without enough tokens
	assert.False(t, bucket.TryConsume(1.0))
	assert.InDelta(t, 0.0, bucket.GetTokens(), 0.1)
}

// TestTokenBucketRefill tests token refill mechanism
func TestCommandTokenBucketRefill(t *testing.T) {
	bucket := NewCommandTokenBucket(10.0, 10.0) // 10 tokens/second

	// Consume all tokens
	assert.True(t, bucket.TryConsume(10.0))
	assert.InDelta(t, 0.0, bucket.GetTokens(), 0.1)

	// Wait for refill (100ms = 1 token at 10 tokens/sec)
	time.Sleep(100 * time.Millisecond)

	// Should have refilled approximately 1 token
	tokens := bucket.GetTokens()
	assert.Greater(t, tokens, 0.5)
	assert.Less(t, tokens, 1.5)
}

// TestTokenBucketMaxTokens tests maximum token cap
func TestCommandTokenBucketMaxTokens(t *testing.T) {
	bucket := NewCommandTokenBucket(5.0, 100.0) // Fast refill

	// Consume some tokens
	assert.True(t, bucket.TryConsume(3.0))

	// Wait for refill
	time.Sleep(100 * time.Millisecond)

	// Should not exceed max tokens
	tokens := bucket.GetTokens()
	assert.LessOrEqual(t, tokens, 5.0)
}

// TestNewCommandRateLimiter tests rate limiter creation
func TestNewCommandRateLimiter(t *testing.T) {
	rl := NewCommandRateLimiter(10.0, 10.0, 50.0, 10.0)
	assert.NotNil(t, rl)
	assert.Equal(t, 10.0, rl.agentMaxTokens)
	assert.Equal(t, 50.0, rl.userMaxTokens)
}

// TestNewDefaultCommandRateLimiter tests default rate limiter
func TestNewDefaultCommandRateLimiter(t *testing.T) {
	rl := NewDefaultCommandRateLimiter()
	assert.NotNil(t, rl)
	assert.Equal(t, 10.0, rl.agentMaxTokens)
	assert.Equal(t, 10.0, rl.agentRefillRate)
	assert.Equal(t, 50.0, rl.userMaxTokens)
	assert.Equal(t, 10.0, rl.userRefillRate)
}

// TestAllowCommandSuccess tests successful command allowance
func TestAllowCommandSuccess(t *testing.T) {
	rl := NewDefaultCommandRateLimiter()
	ctx := context.Background()

	allowed, err := rl.AllowCommand(ctx, "agent-1", "user-1")
	assert.NoError(t, err)
	assert.True(t, allowed)

	metrics := rl.GetMetrics()
	assert.Equal(t, int64(1), metrics["total_allowed"])
	assert.Equal(t, int64(0), metrics["total_denied"])
}

// TestAllowCommandAgentRateLimit tests agent rate limiting
func TestAllowCommandAgentRateLimit(t *testing.T) {
	rl := NewCommandRateLimiter(2.0, 0.1, 50.0, 10.0) // 2 commands per agent
	ctx := context.Background()

	// First two commands should succeed
	allowed, err := rl.AllowCommand(ctx, "agent-1", "user-1")
	assert.NoError(t, err)
	assert.True(t, allowed)

	allowed, err = rl.AllowCommand(ctx, "agent-1", "user-2")
	assert.NoError(t, err)
	assert.True(t, allowed)

	// Third command should fail (agent limit)
	allowed, err = rl.AllowCommand(ctx, "agent-1", "user-3")
	assert.Error(t, err)
	assert.False(t, allowed)
	assert.Contains(t, err.Error(), "agent rate limit exceeded")

	metrics := rl.GetMetrics()
	assert.Equal(t, int64(2), metrics["total_allowed"])
	assert.Equal(t, int64(1), metrics["total_denied"])
}

// TestAllowCommandUserRateLimit tests user rate limiting
func TestAllowCommandUserRateLimit(t *testing.T) {
	rl := NewCommandRateLimiter(50.0, 10.0, 2.0, 0.1) // 2 commands per user
	ctx := context.Background()

	// First two commands should succeed
	allowed, err := rl.AllowCommand(ctx, "agent-1", "user-1")
	assert.NoError(t, err)
	assert.True(t, allowed)

	allowed, err = rl.AllowCommand(ctx, "agent-2", "user-1")
	assert.NoError(t, err)
	assert.True(t, allowed)

	// Third command should fail (user limit)
	allowed, err = rl.AllowCommand(ctx, "agent-3", "user-1")
	assert.Error(t, err)
	assert.False(t, allowed)
	assert.Contains(t, err.Error(), "user rate limit exceeded")
}

// TestAllowCommandValidation tests input validation
func TestAllowCommandValidation(t *testing.T) {
	rl := NewDefaultCommandRateLimiter()
	ctx := context.Background()

	// Missing agent_id
	allowed, err := rl.AllowCommand(ctx, "", "user-1")
	assert.Error(t, err)
	assert.False(t, allowed)
	assert.Contains(t, err.Error(), "agent_id is required")

	// Missing user_id
	allowed, err = rl.AllowCommand(ctx, "agent-1", "")
	assert.Error(t, err)
	assert.False(t, allowed)
	assert.Contains(t, err.Error(), "user_id is required")
}

// TestGetAgentTokens tests retrieving agent tokens
func TestGetAgentTokens(t *testing.T) {
	rl := NewDefaultCommandRateLimiter()
	ctx := context.Background()

	// Initial tokens should be at max
	tokens := rl.GetAgentTokens("agent-1")
	assert.InDelta(t, 10.0, tokens, 0.1)

	// After consuming one command
	_, err := rl.AllowCommand(ctx, "agent-1", "user-1")
	require.NoError(t, err)

	tokens = rl.GetAgentTokens("agent-1")
	assert.InDelta(t, 9.0, tokens, 0.1)
}

// TestGetUserTokens tests retrieving user tokens
func TestGetUserTokens(t *testing.T) {
	rl := NewDefaultCommandRateLimiter()
	ctx := context.Background()

	// Initial tokens should be at max
	tokens := rl.GetUserTokens("user-1")
	assert.InDelta(t, 50.0, tokens, 0.1)

	// After consuming one command
	_, err := rl.AllowCommand(ctx, "agent-1", "user-1")
	require.NoError(t, err)

	tokens = rl.GetUserTokens("user-1")
	assert.InDelta(t, 49.0, tokens, 0.1)
}

// TestRateLimiterGetMetrics tests rate limiter metrics retrieval
func TestRateLimiterGetMetrics(t *testing.T) {
	rl := NewDefaultCommandRateLimiter()
	ctx := context.Background()

	// Allow some commands
	rl.AllowCommand(ctx, "agent-1", "user-1")
	rl.AllowCommand(ctx, "agent-2", "user-2")

	metrics := rl.GetMetrics()
	assert.Equal(t, int64(2), metrics["total_allowed"])
	assert.Equal(t, int64(0), metrics["total_denied"])
	assert.Equal(t, 2, metrics["agent_bucket_count"])
	assert.Equal(t, 2, metrics["user_bucket_count"])
	assert.Equal(t, 10.0, metrics["agent_max_tokens"])
	assert.Equal(t, 10.0, metrics["agent_refill_rate"])
	assert.Equal(t, 50.0, metrics["user_max_tokens"])
	assert.Equal(t, 10.0, metrics["user_refill_rate"])
}

// TestCleanupStaleEntries tests cleanup of stale buckets
func TestCleanupStaleEntries(t *testing.T) {
	rl := NewDefaultCommandRateLimiter()
	ctx := context.Background()

	// Create some buckets
	rl.AllowCommand(ctx, "agent-1", "user-1")
	rl.AllowCommand(ctx, "agent-2", "user-2")

	metrics := rl.GetMetrics()
	assert.Equal(t, 2, metrics["agent_bucket_count"])
	assert.Equal(t, 2, metrics["user_bucket_count"])

	// Cleanup entries older than 0 seconds (should clean all)
	rl.CleanupStaleEntries(0)

	metrics = rl.GetMetrics()
	assert.Equal(t, 0, metrics["agent_bucket_count"])
	assert.Equal(t, 0, metrics["user_bucket_count"])
}

// TestRateLimiterConcurrency tests concurrent command execution
func TestRateLimiterConcurrency(t *testing.T) {
	rl := NewCommandRateLimiter(100.0, 10.0, 100.0, 10.0) // High limits
	ctx := context.Background()

	// Run concurrent commands
	done := make(chan bool)
	errors := make(chan error, 50)

	for i := 0; i < 50; i++ {
		go func(index int) {
			agentID := "agent-1"
			userID := "user-1"
			_, err := rl.AllowCommand(ctx, agentID, userID)
			if err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 50; i++ {
		<-done
	}
	close(errors)

	// Check for errors
	errorCount := 0
	for range errors {
		errorCount++
	}

	// With high limits, most should succeed
	assert.LessOrEqual(t, errorCount, 10)

	metrics := rl.GetMetrics()
	assert.Greater(t, metrics["total_allowed"].(int64), int64(40))
}

// TestRateLimiterRefill tests token refill over time
func TestRateLimiterRefill(t *testing.T) {
	rl := NewCommandRateLimiter(5.0, 10.0, 10.0, 10.0) // 10 tokens/sec
	ctx := context.Background()

	// Consume all agent tokens
	for i := 0; i < 5; i++ {
		allowed, err := rl.AllowCommand(ctx, "agent-1", fmt.Sprintf("user-%d", i))
		require.NoError(t, err)
		require.True(t, allowed)
	}

	// Next command should fail
	allowed, err := rl.AllowCommand(ctx, "agent-1", "user-6")
	assert.Error(t, err)
	assert.False(t, allowed)

	// Wait for refill (200ms = ~2 tokens at 10 tokens/sec)
	time.Sleep(200 * time.Millisecond)

	// Should now allow 1-2 more commands
	allowed, err = rl.AllowCommand(ctx, "agent-1", "user-7")
	assert.NoError(t, err)
	assert.True(t, allowed)
}
