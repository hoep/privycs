package circuit_breaker

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// State represents the circuit breaker state
type State int32

const (
	// StateClosed allows all requests to pass through
	StateClosed State = iota
	// StateHalfOpen allows a limited number of requests to test the service
	StateHalfOpen
	// StateOpen blocks all requests and returns an error immediately
	StateOpen
)

// String returns the string representation of the state
func (s State) String() string {
	switch s {
	case StateClosed:
		return "CLOSED"
	case StateHalfOpen:
		return "HALF_OPEN"
	case StateOpen:
		return "OPEN"
	default:
		return "UNKNOWN"
	}
}

// Counts represents the statistics of the circuit breaker
type Counts struct {
	Requests             uint64
	TotalSuccesses       uint64
	TotalFailures        uint64
	ConsecutiveSuccesses uint64
	ConsecutiveFailures  uint64
}

// Clear resets all counters to zero
func (c *Counts) Clear() {
	atomic.StoreUint64(&c.Requests, 0)
	atomic.StoreUint64(&c.TotalSuccesses, 0)
	atomic.StoreUint64(&c.TotalFailures, 0)
	atomic.StoreUint64(&c.ConsecutiveSuccesses, 0)
	atomic.StoreUint64(&c.ConsecutiveFailures, 0)
}

// Request increments the request counter
func (c *Counts) Request() {
	atomic.AddUint64(&c.Requests, 1)
}

// Success increments success counters and resets consecutive failures
func (c *Counts) Success() {
	atomic.AddUint64(&c.TotalSuccesses, 1)
	atomic.AddUint64(&c.ConsecutiveSuccesses, 1)
	atomic.StoreUint64(&c.ConsecutiveFailures, 0)
}

// Failure increments failure counters and resets consecutive successes
func (c *Counts) Failure() {
	atomic.AddUint64(&c.TotalFailures, 1)
	atomic.AddUint64(&c.ConsecutiveFailures, 1)
	atomic.StoreUint64(&c.ConsecutiveSuccesses, 0)
}

// Copy returns a copy of the current counts
func (c *Counts) Copy() Counts {
	return Counts{
		Requests:             atomic.LoadUint64(&c.Requests),
		TotalSuccesses:       atomic.LoadUint64(&c.TotalSuccesses),
		TotalFailures:        atomic.LoadUint64(&c.TotalFailures),
		ConsecutiveSuccesses: atomic.LoadUint64(&c.ConsecutiveSuccesses),
		ConsecutiveFailures:  atomic.LoadUint64(&c.ConsecutiveFailures),
	}
}

// Config represents the configuration for a circuit breaker
type Config struct {
	Name          string                                                    // Circuit breaker name for logging
	MaxRequests   uint32                                                    // Maximum requests allowed in half-open state
	Interval      time.Duration                                             // Time window for collecting statistics
	Timeout       time.Duration                                             // Time to wait before transitioning from open to half-open
	ReadyToTrip   func(counts Counts) bool                                  // Function to determine if circuit should open
	OnStateChange func(name string, from State, to State)                   // Callback for state changes
	IsSuccessful  func(err error) bool                                      // Function to determine if a call was successful
	FallbackFunc  func(ctx context.Context, err error) (interface{}, error) // Fallback function when circuit is open
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Name:        "default",
		MaxRequests: 1,
		Interval:    60 * time.Second,
		Timeout:     60 * time.Second,
		ReadyToTrip: func(counts Counts) bool {
			return counts.Requests >= 5 && counts.ConsecutiveFailures >= 5
		},
		OnStateChange: func(name string, from State, to State) {
			// Default: do nothing
		},
		IsSuccessful: func(err error) bool {
			return err == nil
		},
	}
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	config        *Config
	state         State
	counts        Counts
	expiry        time.Time
	generation    uint64
	mu            sync.RWMutex
	onRequest     []func(State)
	onSuccess     []func(State, time.Duration)
	onFailure     []func(State, error, time.Duration)
	onStateChange []func(string, State, State)
}

// NewCircuitBreaker creates a new circuit breaker with the given configuration
func NewCircuitBreaker(config *Config) *CircuitBreaker {
	if config == nil {
		config = DefaultConfig()
	}

	// Set defaults if not provided
	if config.MaxRequests == 0 {
		config.MaxRequests = 1
	}
	if config.Interval == 0 {
		config.Interval = 60 * time.Second
	}
	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second
	}
	if config.ReadyToTrip == nil {
		config.ReadyToTrip = func(counts Counts) bool {
			return counts.ConsecutiveFailures >= 5
		}
	}
	if config.IsSuccessful == nil {
		config.IsSuccessful = func(err error) bool {
			return err == nil
		}
	}

	cb := &CircuitBreaker{
		config:     config,
		state:      StateClosed,
		expiry:     time.Now().Add(config.Interval),
		generation: 0,
	}

	return cb
}

// Execute executes the given function with circuit breaker protection
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() (interface{}, error)) (interface{}, error) {
	start := time.Now()

	// Check if request is allowed
	generation, err := cb.beforeRequest()
	if err != nil {
		// Circuit is open, try fallback
		if cb.config.FallbackFunc != nil {
			return cb.config.FallbackFunc(ctx, err)
		}
		return nil, err
	}

	// Execute the function
	result, err := cb.executeWithTimeout(ctx, fn)
	duration := time.Since(start)

	// Update circuit breaker state based on result
	cb.afterRequest(generation, cb.config.IsSuccessful(err), duration, err)

	return result, err
}

// executeWithTimeout executes the function with a timeout context
func (cb *CircuitBreaker) executeWithTimeout(ctx context.Context, fn func() (interface{}, error)) (interface{}, error) {
	if cb.config.Timeout > 0 {
		timeoutCtx, cancel := context.WithTimeout(ctx, cb.config.Timeout)
		defer cancel()

		resultChan := make(chan struct {
			result interface{}
			err    error
		}, 1)

		go func() {
			result, err := fn()
			select {
			case resultChan <- struct {
				result interface{}
				err    error
			}{result, err}:
			case <-timeoutCtx.Done():
			}
		}()

		select {
		case res := <-resultChan:
			return res.result, res.err
		case <-timeoutCtx.Done():
			return nil, fmt.Errorf("circuit breaker timeout: %w", timeoutCtx.Err())
		}
	}

	return fn()
}

// beforeRequest is called before executing a request
func (cb *CircuitBreaker) beforeRequest() (uint64, error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	state, generation := cb.currentState(now)

	// Call request callbacks
	for _, callback := range cb.onRequest {
		callback(state)
	}

	if state == StateOpen {
		return generation, fmt.Errorf("circuit breaker '%s' is open", cb.config.Name)
	} else if state == StateHalfOpen && cb.counts.Requests >= uint64(cb.config.MaxRequests) {
		return generation, fmt.Errorf("circuit breaker '%s' is half-open with too many requests", cb.config.Name)
	}

	cb.counts.Request()
	return generation, nil
}

// afterRequest is called after executing a request
func (cb *CircuitBreaker) afterRequest(before uint64, success bool, duration time.Duration, err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	state, generation := cb.currentState(now)

	// Ignore if generation has changed (stats reset)
	if generation != before {
		return
	}

	if success {
		cb.onSuccessLocked(state, duration)
	} else {
		cb.onFailureLocked(state, err, duration)
	}
}

// onSuccessLocked handles successful requests (must be called with lock held)
func (cb *CircuitBreaker) onSuccessLocked(state State, duration time.Duration) {
	cb.counts.Success()

	// Call success callbacks
	for _, callback := range cb.onSuccess {
		callback(state, duration)
	}

	if state == StateHalfOpen && cb.counts.ConsecutiveSuccesses >= uint64(cb.config.MaxRequests) {
		cb.setState(StateClosed, time.Now().Add(cb.config.Interval))
	}
}

// onFailureLocked handles failed requests (must be called with lock held)
func (cb *CircuitBreaker) onFailureLocked(state State, err error, duration time.Duration) {
	cb.counts.Failure()

	// Call failure callbacks
	for _, callback := range cb.onFailure {
		callback(state, err, duration)
	}

	switch state {
	case StateClosed:
		if cb.config.ReadyToTrip(cb.counts.Copy()) {
			cb.setState(StateOpen, time.Now().Add(cb.config.Timeout))
		}
	case StateHalfOpen:
		cb.setState(StateOpen, time.Now().Add(cb.config.Timeout))
	}
}

// currentState returns the current state and generation (must be called with lock held)
func (cb *CircuitBreaker) currentState(now time.Time) (State, uint64) {
	switch cb.state {
	case StateClosed:
		if cb.expiry.Before(now) {
			cb.toNewGeneration(now)
		}
	case StateOpen:
		if cb.expiry.Before(now) {
			cb.setState(StateHalfOpen, now.Add(cb.config.Interval))
		}
	}
	return cb.state, cb.generation
}

// setState changes the state and calls callbacks
func (cb *CircuitBreaker) setState(state State, expiry time.Time) {
	if cb.state == state {
		return
	}

	prev := cb.state
	cb.state = state
	cb.expiry = expiry
	cb.toNewGeneration(expiry)

	// Call state change callback
	if cb.config.OnStateChange != nil {
		cb.config.OnStateChange(cb.config.Name, prev, state)
	}

	// Call registered callbacks
	for _, callback := range cb.onStateChange {
		callback(cb.config.Name, prev, state)
	}
}

// toNewGeneration resets counters and increments generation
func (cb *CircuitBreaker) toNewGeneration(expiry time.Time) {
	cb.counts.Clear()
	cb.expiry = expiry
	cb.generation++
}

// State returns the current state
func (cb *CircuitBreaker) State() State {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	state, _ := cb.currentState(time.Now())
	return state
}

// Counts returns a copy of the current counts
func (cb *CircuitBreaker) Counts() Counts {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	return cb.counts.Copy()
}

// Name returns the circuit breaker name
func (cb *CircuitBreaker) Name() string {
	return cb.config.Name
}

// OnRequest adds a callback that is called before each request
func (cb *CircuitBreaker) OnRequest(callback func(State)) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.onRequest = append(cb.onRequest, callback)
}

// OnSuccess adds a callback that is called after each successful request
func (cb *CircuitBreaker) OnSuccess(callback func(State, time.Duration)) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.onSuccess = append(cb.onSuccess, callback)
}

// OnFailure adds a callback that is called after each failed request
func (cb *CircuitBreaker) OnFailure(callback func(State, error, time.Duration)) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.onFailure = append(cb.onFailure, callback)
}

// OnStateChange adds a callback that is called when the state changes
func (cb *CircuitBreaker) OnStateChange(callback func(string, State, State)) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.onStateChange = append(cb.onStateChange, callback)
}

// Reset manually resets the circuit breaker to closed state
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.setState(StateClosed, time.Now().Add(cb.config.Interval))
}

// Trip manually opens the circuit breaker
func (cb *CircuitBreaker) Trip() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.setState(StateOpen, time.Now().Add(cb.config.Timeout))
}

// CircuitBreakerManager manages multiple circuit breakers
type CircuitBreakerManager struct {
	breakers map[string]*CircuitBreaker
	mu       sync.RWMutex
}

// NewCircuitBreakerManager creates a new circuit breaker manager
func NewCircuitBreakerManager() *CircuitBreakerManager {
	return &CircuitBreakerManager{
		breakers: make(map[string]*CircuitBreaker),
	}
}

// GetOrCreate gets an existing circuit breaker or creates a new one
func (cbm *CircuitBreakerManager) GetOrCreate(name string, config *Config) *CircuitBreaker {
	cbm.mu.RLock()
	if cb, exists := cbm.breakers[name]; exists {
		cbm.mu.RUnlock()
		return cb
	}
	cbm.mu.RUnlock()

	cbm.mu.Lock()
	defer cbm.mu.Unlock()

	// Double-check after acquiring write lock
	if cb, exists := cbm.breakers[name]; exists {
		return cb
	}

	// Ensure name is set in config
	if config == nil {
		config = DefaultConfig()
	}
	config.Name = name

	cb := NewCircuitBreaker(config)
	cbm.breakers[name] = cb
	return cb
}

// Get retrieves a circuit breaker by name
func (cbm *CircuitBreakerManager) Get(name string) (*CircuitBreaker, bool) {
	cbm.mu.RLock()
	defer cbm.mu.RUnlock()

	cb, exists := cbm.breakers[name]
	return cb, exists
}

// List returns all circuit breakers
func (cbm *CircuitBreakerManager) List() map[string]*CircuitBreaker {
	cbm.mu.RLock()
	defer cbm.mu.RUnlock()

	result := make(map[string]*CircuitBreaker, len(cbm.breakers))
	for name, cb := range cbm.breakers {
		result[name] = cb
	}
	return result
}

// Remove removes a circuit breaker
func (cbm *CircuitBreakerManager) Remove(name string) bool {
	cbm.mu.Lock()
	defer cbm.mu.Unlock()

	if _, exists := cbm.breakers[name]; exists {
		delete(cbm.breakers, name)
		return true
	}
	return false
}

// GetStats returns statistics for all circuit breakers
func (cbm *CircuitBreakerManager) GetStats() map[string]CircuitBreakerStats {
	cbm.mu.RLock()
	defer cbm.mu.RUnlock()

	stats := make(map[string]CircuitBreakerStats, len(cbm.breakers))
	for name, cb := range cbm.breakers {
		stats[name] = CircuitBreakerStats{
			Name:   name,
			State:  cb.State(),
			Counts: cb.Counts(),
		}
	}
	return stats
}

// CircuitBreakerStats represents circuit breaker statistics
type CircuitBreakerStats struct {
	Name   string `json:"name"`
	State  State  `json:"state"`
	Counts Counts `json:"counts"`
}

// String returns a string representation of the stats
func (cbs CircuitBreakerStats) String() string {
	return fmt.Sprintf("CircuitBreaker{name=%s, state=%s, requests=%d, successes=%d, failures=%d, consecutive_failures=%d}",
		cbs.Name, cbs.State, cbs.Counts.Requests, cbs.Counts.TotalSuccesses, cbs.Counts.TotalFailures, cbs.Counts.ConsecutiveFailures)
}

// Global circuit breaker manager instance
var globalManager = NewCircuitBreakerManager()

// GetGlobalManager returns the global circuit breaker manager
func GetGlobalManager() *CircuitBreakerManager {
	return globalManager
}

// Execute executes a function using a circuit breaker from the global manager
func Execute(ctx context.Context, name string, fn func() (interface{}, error), config ...*Config) (interface{}, error) {
	var cfg *Config
	if len(config) > 0 {
		cfg = config[0]
	}

	cb := globalManager.GetOrCreate(name, cfg)
	return cb.Execute(ctx, fn)
}

// GetCircuitBreaker gets a circuit breaker from the global manager
func GetCircuitBreaker(name string, config ...*Config) *CircuitBreaker {
	var cfg *Config
	if len(config) > 0 {
		cfg = config[0]
	}

	return globalManager.GetOrCreate(name, cfg)
}

// GetAllStats returns statistics for all circuit breakers in the global manager
func GetAllStats() map[string]CircuitBreakerStats {
	return globalManager.GetStats()
}
