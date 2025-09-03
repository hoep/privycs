package circuit_breaker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// HTTPClientConfig represents configuration for HTTP client with circuit breaker
type HTTPClientConfig struct {
	CircuitBreakerConfig *Config       // Circuit breaker configuration
	HTTPClient           *http.Client  // Underlying HTTP client
	BaseURL              string        // Base URL for the service
	DefaultHeaders       http.Header   // Default headers to add to requests
	Timeout              time.Duration // Request timeout
}

// HTTPClient wraps http.Client with circuit breaker functionality
type HTTPClient struct {
	config         *HTTPClientConfig
	circuitBreaker *CircuitBreaker
	client         *http.Client
}

// NewHTTPClient creates a new HTTP client with circuit breaker protection
func NewHTTPClient(name string, config *HTTPClientConfig) *HTTPClient {
	if config == nil {
		config = &HTTPClientConfig{}
	}

	// Set defaults
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}

	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	// Create circuit breaker configuration
	cbConfig := config.CircuitBreakerConfig
	if cbConfig == nil {
		cbConfig = DefaultConfig()
	}
	cbConfig.Name = name
	cbConfig.Timeout = config.Timeout

	// Create HTTP-specific success function
	cbConfig.IsSuccessful = func(err error) bool {
		if err != nil {
			return false
		}
		// Additional HTTP-specific success criteria could be added here
		return true
	}

	// Create fallback function for HTTP requests
	cbConfig.FallbackFunc = func(ctx context.Context, err error) (interface{}, error) {
		// Return a degraded response or cached data
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Status:     "503 Service Unavailable - Circuit Breaker Open",
			Body:       io.NopCloser(bytes.NewBufferString("Service temporarily unavailable")),
			Header:     make(http.Header),
		}, fmt.Errorf("circuit breaker fallback: %w", err)
	}

	cb := NewCircuitBreaker(cbConfig)

	return &HTTPClient{
		config:         config,
		circuitBreaker: cb,
		client:         config.HTTPClient,
	}
}

// Do executes an HTTP request with circuit breaker protection
func (hc *HTTPClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	// Add default headers
	for key, values := range hc.config.DefaultHeaders {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Add base URL if not already set
	if hc.config.BaseURL != "" && req.URL.Host == "" {
		req.URL.Scheme = "https"
		if req.URL.Scheme == "" {
			req.URL.Scheme = "http"
		}
		req.URL.Host = hc.config.BaseURL
	}

	// Execute with circuit breaker
	result, err := hc.circuitBreaker.Execute(ctx, func() (interface{}, error) {
		// Clone request to avoid modifying original
		reqClone := req.Clone(ctx)

		return hc.client.Do(reqClone)
	})

	if err != nil {
		return nil, err
	}

	if resp, ok := result.(*http.Response); ok {
		// Check HTTP status codes for failure
		if resp.StatusCode >= 500 {
			// Server errors should trigger circuit breaker
			return resp, fmt.Errorf("server error: %d %s", resp.StatusCode, resp.Status)
		}
		return resp, nil
	}

	return nil, fmt.Errorf("unexpected response type from circuit breaker")
}

// Get executes a GET request
func (hc *HTTPClient) Get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create GET request: %w", err)
	}
	return hc.Do(ctx, req)
}

// Post executes a POST request
func (hc *HTTPClient) Post(ctx context.Context, url string, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create POST request: %w", err)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return hc.Do(ctx, req)
}

// Put executes a PUT request
func (hc *HTTPClient) Put(ctx context.Context, url string, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create PUT request: %w", err)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return hc.Do(ctx, req)
}

// Delete executes a DELETE request
func (hc *HTTPClient) Delete(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create DELETE request: %w", err)
	}
	return hc.Do(ctx, req)
}

// Patch executes a PATCH request
func (hc *HTTPClient) Patch(ctx context.Context, url string, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create PATCH request: %w", err)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return hc.Do(ctx, req)
}

// GetCircuitBreaker returns the underlying circuit breaker
func (hc *HTTPClient) GetCircuitBreaker() *CircuitBreaker {
	return hc.circuitBreaker
}

// State returns the current circuit breaker state
func (hc *HTTPClient) State() State {
	return hc.circuitBreaker.State()
}

// Counts returns the current circuit breaker counts
func (hc *HTTPClient) Counts() Counts {
	return hc.circuitBreaker.Counts()
}

// Reset manually resets the circuit breaker
func (hc *HTTPClient) Reset() {
	hc.circuitBreaker.Reset()
}

// Trip manually opens the circuit breaker
func (hc *HTTPClient) Trip() {
	hc.circuitBreaker.Trip()
}

// HTTPClientManager manages multiple HTTP clients with circuit breakers
type HTTPClientManager struct {
	clients map[string]*HTTPClient
	mu      sync.RWMutex
}

// NewHTTPClientManager creates a new HTTP client manager
func NewHTTPClientManager() *HTTPClientManager {
	return &HTTPClientManager{
		clients: make(map[string]*HTTPClient),
	}
}

// GetOrCreateClient gets an existing HTTP client or creates a new one
func (hcm *HTTPClientManager) GetOrCreateClient(name string, config *HTTPClientConfig) *HTTPClient {
	hcm.mu.RLock()
	if client, exists := hcm.clients[name]; exists {
		hcm.mu.RUnlock()
		return client
	}
	hcm.mu.RUnlock()

	hcm.mu.Lock()
	defer hcm.mu.Unlock()

	// Double-check after acquiring write lock
	if client, exists := hcm.clients[name]; exists {
		return client
	}

	client := NewHTTPClient(name, config)
	hcm.clients[name] = client
	return client
}

// GetClient retrieves an HTTP client by name
func (hcm *HTTPClientManager) GetClient(name string) (*HTTPClient, bool) {
	hcm.mu.RLock()
	defer hcm.mu.RUnlock()

	client, exists := hcm.clients[name]
	return client, exists
}

// RemoveClient removes an HTTP client
func (hcm *HTTPClientManager) RemoveClient(name string) bool {
	hcm.mu.Lock()
	defer hcm.mu.Unlock()

	if _, exists := hcm.clients[name]; exists {
		delete(hcm.clients, name)
		return true
	}
	return false
}

// GetAllStats returns statistics for all HTTP clients
func (hcm *HTTPClientManager) GetAllStats() map[string]CircuitBreakerStats {
	hcm.mu.RLock()
	defer hcm.mu.RUnlock()

	stats := make(map[string]CircuitBreakerStats, len(hcm.clients))
	for name, client := range hcm.clients {
		stats[name] = CircuitBreakerStats{
			Name:   name,
			State:  client.State(),
			Counts: client.Counts(),
		}
	}
	return stats
}

// ServiceClientConfig represents configuration for service-specific HTTP clients
type ServiceClientConfig struct {
	Name             string
	BaseURL          string
	Timeout          time.Duration
	MaxRetries       int
	RetryDelay       time.Duration
	MaxRequests      uint32
	FailureThreshold uint64
	RecoveryTimeout  time.Duration
}

// CreateServiceClient creates an HTTP client configured for a specific service
func CreateServiceClient(config ServiceClientConfig) *HTTPClient {
	// Create circuit breaker configuration
	cbConfig := &Config{
		Name:        config.Name,
		MaxRequests: config.MaxRequests,
		Interval:    60 * time.Second,
		Timeout:     config.RecoveryTimeout,
		ReadyToTrip: func(counts Counts) bool {
			return counts.ConsecutiveFailures >= config.FailureThreshold
		},
		OnStateChange: func(name string, from State, to State) {
			// Log state changes
			fmt.Printf("Circuit breaker '%s' changed state: %s -> %s\n", name, from, to)
		},
		IsSuccessful: func(err error) bool {
			return err == nil
		},
	}

	// Set defaults
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.MaxRequests == 0 {
		config.MaxRequests = 3
	}
	if config.FailureThreshold == 0 {
		config.FailureThreshold = 5
	}
	if config.RecoveryTimeout == 0 {
		config.RecoveryTimeout = 60 * time.Second
	}

	// Create HTTP client configuration
	httpConfig := &HTTPClientConfig{
		CircuitBreakerConfig: cbConfig,
		HTTPClient: &http.Client{
			Timeout: config.Timeout,
		},
		BaseURL: config.BaseURL,
		DefaultHeaders: http.Header{
			"User-Agent": []string{"Privycs-API-Gateway/2.0"},
			"Accept":     []string{"application/json"},
		},
		Timeout: config.Timeout,
	}

	return NewHTTPClient(config.Name, httpConfig)
}

// Predefined service clients for common use cases
var (
	// UserServiceClient for user service communication
	UserServiceClient = CreateServiceClient(ServiceClientConfig{
		Name:             "user-service",
		Timeout:          10 * time.Second,
		MaxRequests:      3,
		FailureThreshold: 5,
		RecoveryTimeout:  30 * time.Second,
	})

	// VPNServiceClient for VPN service communication
	VPNServiceClient = CreateServiceClient(ServiceClientConfig{
		Name:             "vpn-service",
		Timeout:          15 * time.Second,
		MaxRequests:      3,
		FailureThreshold: 5,
		RecoveryTimeout:  60 * time.Second,
	})

	// SecurityServiceClient for security service communication
	SecurityServiceClient = CreateServiceClient(ServiceClientConfig{
		Name:             "security-service",
		Timeout:          5 * time.Second,
		MaxRequests:      5,
		FailureThreshold: 3,
		RecoveryTimeout:  30 * time.Second,
	})

	// MonitoringServiceClient for monitoring service communication
	MonitoringServiceClient = CreateServiceClient(ServiceClientConfig{
		Name:             "monitoring-service",
		Timeout:          20 * time.Second,
		MaxRequests:      2,
		FailureThreshold: 5,
		RecoveryTimeout:  120 * time.Second,
	})

	// AnalyticsServiceClient for analytics service communication
	AnalyticsServiceClient = CreateServiceClient(ServiceClientConfig{
		Name:             "analytics-service",
		Timeout:          30 * time.Second,
		MaxRequests:      2,
		FailureThreshold: 5,
		RecoveryTimeout:  120 * time.Second,
	})

	// NotificationServiceClient for notification service communication
	NotificationServiceClient = CreateServiceClient(ServiceClientConfig{
		Name:             "notification-service",
		Timeout:          10 * time.Second,
		MaxRequests:      3,
		FailureThreshold: 5,
		RecoveryTimeout:  60 * time.Second,
	})

	// WorkerServiceClient for worker service communication
	WorkerServiceClient = CreateServiceClient(ServiceClientConfig{
		Name:             "worker-service",
		Timeout:          60 * time.Second,
		MaxRequests:      2,
		FailureThreshold: 3,
		RecoveryTimeout:  180 * time.Second,
	})
)

// GetServiceClient returns a predefined service client by name
func GetServiceClient(serviceName string) (*HTTPClient, bool) {
	switch serviceName {
	case "user-service":
		return UserServiceClient, true
	case "vpn-service":
		return VPNServiceClient, true
	case "security-service":
		return SecurityServiceClient, true
	case "monitoring-service":
		return MonitoringServiceClient, true
	case "analytics-service":
		return AnalyticsServiceClient, true
	case "notification-service":
		return NotificationServiceClient, true
	case "worker-service":
		return WorkerServiceClient, true
	default:
		return nil, false
	}
}

// GetAllServiceClients returns all predefined service clients
func GetAllServiceClients() map[string]*HTTPClient {
	return map[string]*HTTPClient{
		"user-service":         UserServiceClient,
		"vpn-service":          VPNServiceClient,
		"security-service":     SecurityServiceClient,
		"monitoring-service":   MonitoringServiceClient,
		"analytics-service":    AnalyticsServiceClient,
		"notification-service": NotificationServiceClient,
		"worker-service":       WorkerServiceClient,
	}
}

// GetAllServiceStats returns circuit breaker statistics for all service clients
func GetAllServiceStats() map[string]CircuitBreakerStats {
	clients := GetAllServiceClients()
	stats := make(map[string]CircuitBreakerStats, len(clients))

	for name, client := range clients {
		stats[name] = CircuitBreakerStats{
			Name:   name,
			State:  client.State(),
			Counts: client.Counts(),
		}
	}

	return stats
}
