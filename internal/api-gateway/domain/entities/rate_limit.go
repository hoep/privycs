package entities

import (
	"crypto/rand"
	"fmt"
	"math"
	"sync"
	"time"
)

// RateLimitKey represents a unique identifier for rate limiting
type RateLimitKey string

// RateLimitStrategy defines different rate limiting strategies
type RateLimitStrategy string

const (
	// StrategyFixedWindow uses fixed time windows
	StrategyFixedWindow RateLimitStrategy = "fixed_window"
	// StrategySlidingWindow uses sliding time windows
	StrategySlidingWindow RateLimitStrategy = "sliding_window"
	// StrategyTokenBucket uses token bucket algorithm
	StrategyTokenBucket RateLimitStrategy = "token_bucket"
	// StrategyLeakyBucket uses leaky bucket algorithm
	StrategyLeakyBucket RateLimitStrategy = "leaky_bucket"
)

// RateLimit represents rate limiting configuration with ULTRATHINK security
type RateLimit struct {
	ID           string            `json:"id"`
	Key          RateLimitKey      `json:"key"`
	Limit        int64             `json:"limit"`         // Maximum requests allowed
	Window       time.Duration     `json:"window"`        // Time window for the limit
	Current      int64             `json:"current"`       // Current count in window
	Strategy     RateLimitStrategy `json:"strategy"`      // Rate limiting algorithm
	BurstSize    int64             `json:"burst_size"`    // Maximum burst allowed
	RefillRate   int64             `json:"refill_rate"`   // Tokens per second (for bucket strategies)
	LastRefill   time.Time         `json:"last_refill"`   // Last refill timestamp
	Tokens       float64           `json:"tokens"`        // Current tokens (for bucket strategies)
	WindowStart  time.Time         `json:"window_start"`  // Start of current window
	Blocked      bool              `json:"blocked"`       // Whether key is temporarily blocked
	BlockedUntil time.Time         `json:"blocked_until"` // Block expiry time
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`

	mu sync.RWMutex `json:"-"` // Thread-safe operations
}

// NewRateLimit creates a new rate limit with ULTRATHINK validation
func NewRateLimit(key RateLimitKey, limit int64, window time.Duration, strategy RateLimitStrategy) (*RateLimit, error) {
	// ULTRATHINK: Input validation
	if key == "" {
		return nil, fmt.Errorf("rate limit key cannot be empty")
	}
	if limit <= 0 {
		return nil, fmt.Errorf("rate limit must be positive")
	}
	if window <= 0 {
		return nil, fmt.Errorf("window duration must be positive")
	}
	if !isValidStrategy(strategy) {
		return nil, fmt.Errorf("invalid rate limit strategy: %s", strategy)
	}

	now := time.Now()
	rl := &RateLimit{
		ID:          generateRateLimitID(key),
		Key:         key,
		Limit:       limit,
		Window:      window,
		Current:     0,
		Strategy:    strategy,
		BurstSize:   limit, // Default burst size equals limit
		WindowStart: now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Initialize bucket strategies
	if strategy == StrategyTokenBucket || strategy == StrategyLeakyBucket {
		rl.Tokens = float64(limit)
		rl.RefillRate = limit / int64(window.Seconds())
		if rl.RefillRate == 0 {
			rl.RefillRate = 1
		}
		rl.LastRefill = now
	}

	return rl, nil
}

// Validate performs ULTRATHINK validation on the rate limit
func (rl *RateLimit) Validate() error {
	if rl.Key == "" {
		return fmt.Errorf("rate limit key cannot be empty")
	}
	if rl.Limit <= 0 {
		return fmt.Errorf("rate limit must be positive")
	}
	if rl.Window <= 0 {
		return fmt.Errorf("window duration must be positive")
	}
	if !isValidStrategy(rl.Strategy) {
		return fmt.Errorf("invalid rate limit strategy: %s", rl.Strategy)
	}
	if rl.BurstSize < rl.Limit {
		return fmt.Errorf("burst size cannot be less than limit")
	}

	return nil
}

// Allow checks if a request is allowed under the rate limit
func (rl *RateLimit) Allow(count int64) (bool, error) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Check if blocked
	if rl.Blocked && now.Before(rl.BlockedUntil) {
		return false, fmt.Errorf("rate limit key %s is blocked until %v", rl.Key, rl.BlockedUntil)
	} else if rl.Blocked {
		// Unblock if time has passed
		rl.Blocked = false
		rl.BlockedUntil = time.Time{}
	}

	switch rl.Strategy {
	case StrategyFixedWindow:
		return rl.allowFixedWindow(now, count)
	case StrategySlidingWindow:
		return rl.allowSlidingWindow(now, count)
	case StrategyTokenBucket:
		return rl.allowTokenBucket(now, count)
	case StrategyLeakyBucket:
		return rl.allowLeakyBucket(now, count)
	default:
		return false, fmt.Errorf("unknown rate limit strategy: %s", rl.Strategy)
	}
}

// allowFixedWindow implements fixed window rate limiting
func (rl *RateLimit) allowFixedWindow(now time.Time, count int64) (bool, error) {
	// Check if we're in a new window
	if now.Sub(rl.WindowStart) >= rl.Window {
		rl.WindowStart = now
		rl.Current = 0
	}

	// Check if adding count would exceed limit
	if rl.Current+count > rl.Limit {
		return false, nil
	}

	rl.Current += count
	rl.UpdatedAt = now
	return true, nil
}

// allowSlidingWindow implements sliding window rate limiting
func (rl *RateLimit) allowSlidingWindow(now time.Time, count int64) (bool, error) {
	// Calculate weighted average based on time passed
	elapsed := now.Sub(rl.WindowStart)
	if elapsed >= rl.Window {
		// Full window has passed, reset
		rl.WindowStart = now
		rl.Current = count
		rl.UpdatedAt = now
		return count <= rl.Limit, nil
	}

	// Calculate effective count with sliding window
	windowRatio := float64(elapsed) / float64(rl.Window)
	effectiveCount := int64(float64(rl.Current)*(1-windowRatio)) + count

	if effectiveCount > rl.Limit {
		return false, nil
	}

	rl.Current = effectiveCount
	rl.UpdatedAt = now
	return true, nil
}

// allowTokenBucket implements token bucket rate limiting
func (rl *RateLimit) allowTokenBucket(now time.Time, count int64) (bool, error) {
	// Refill tokens based on time elapsed
	elapsed := now.Sub(rl.LastRefill)
	tokensToAdd := float64(rl.RefillRate) * elapsed.Seconds()

	rl.Tokens = min(rl.Tokens+tokensToAdd, float64(rl.BurstSize))
	rl.LastRefill = now

	// Check if we have enough tokens
	if rl.Tokens < float64(count) {
		return false, nil
	}

	rl.Tokens -= float64(count)
	rl.UpdatedAt = now
	return true, nil
}

// allowLeakyBucket implements leaky bucket rate limiting
func (rl *RateLimit) allowLeakyBucket(now time.Time, count int64) (bool, error) {
	// Leak tokens based on time elapsed
	elapsed := now.Sub(rl.LastRefill)
	tokensToLeak := float64(rl.RefillRate) * elapsed.Seconds()

	rl.Tokens = math.Max(0, rl.Tokens-tokensToLeak)
	rl.LastRefill = now

	// Check if adding tokens would overflow
	if rl.Tokens+float64(count) > float64(rl.BurstSize) {
		return false, nil
	}

	rl.Tokens += float64(count)
	rl.UpdatedAt = now
	return true, nil
}

// Reset resets the rate limit counters
func (rl *RateLimit) Reset() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rl.Current = 0
	rl.WindowStart = now
	rl.Tokens = float64(rl.Limit)
	rl.LastRefill = now
	rl.Blocked = false
	rl.BlockedUntil = time.Time{}
	rl.UpdatedAt = now
}

// Block temporarily blocks this rate limit key
func (rl *RateLimit) Block(duration time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rl.Blocked = true
	rl.BlockedUntil = now.Add(duration)
	rl.UpdatedAt = now
}

// GetStatus returns the current status of the rate limit
func (rl *RateLimit) GetStatus() RateLimitStatus {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	remaining := rl.Limit - rl.Current
	if rl.Strategy == StrategyTokenBucket || rl.Strategy == StrategyLeakyBucket {
		remaining = int64(rl.Tokens)
	}

	return RateLimitStatus{
		Key:          rl.Key,
		Limit:        rl.Limit,
		Remaining:    max(0, remaining),
		ResetAt:      rl.WindowStart.Add(rl.Window),
		Blocked:      rl.Blocked,
		BlockedUntil: rl.BlockedUntil,
	}
}

// RateLimitStatus represents the current status of a rate limit
type RateLimitStatus struct {
	Key          RateLimitKey `json:"key"`
	Limit        int64        `json:"limit"`
	Remaining    int64        `json:"remaining"`
	ResetAt      time.Time    `json:"reset_at"`
	Blocked      bool         `json:"blocked"`
	BlockedUntil time.Time    `json:"blocked_until,omitempty"`
}

// RateLimitStore manages multiple rate limits
type RateLimitStore struct {
	limits map[RateLimitKey]*RateLimit
	mu     sync.RWMutex
}

// NewRateLimitStore creates a new rate limit store
func NewRateLimitStore() *RateLimitStore {
	return &RateLimitStore{
		limits: make(map[RateLimitKey]*RateLimit),
	}
}

// Get retrieves or creates a rate limit for the given key
func (s *RateLimitStore) Get(key RateLimitKey, defaultLimit int64, defaultWindow time.Duration) (*RateLimit, error) {
	s.mu.RLock()
	if limit, exists := s.limits[key]; exists {
		s.mu.RUnlock()
		return limit, nil
	}
	s.mu.RUnlock()

	// Create new rate limit
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock
	if limit, exists := s.limits[key]; exists {
		return limit, nil
	}

	limit, err := NewRateLimit(key, defaultLimit, defaultWindow, StrategyFixedWindow)
	if err != nil {
		return nil, err
	}

	s.limits[key] = limit
	return limit, nil
}

// Remove removes a rate limit from the store
func (s *RateLimitStore) Remove(key RateLimitKey) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.limits, key)
}

// CleanupExpired removes expired rate limits
func (s *RateLimitStore) CleanupExpired(maxAge time.Duration) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	removed := 0

	for key, limit := range s.limits {
		if now.Sub(limit.UpdatedAt) > maxAge {
			delete(s.limits, key)
			removed++
		}
	}

	return removed
}

// Helper functions

func isValidStrategy(strategy RateLimitStrategy) bool {
	switch strategy {
	case StrategyFixedWindow, StrategySlidingWindow, StrategyTokenBucket, StrategyLeakyBucket:
		return true
	default:
		return false
	}
}

func generateRateLimitID(key RateLimitKey) string {
	// Generate fully random ID for uniqueness
	idBytes := make([]byte, 16)
	rand.Read(idBytes)
	return fmt.Sprintf("%s_%x_%d", key, idBytes, time.Now().UnixNano())
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
