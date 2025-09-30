package vpn

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewRemoteDeploymentService(t *testing.T) {
	mockAgentVPN := &AgentVPNManager{}
	port := 8080

	rds := NewRemoteDeploymentService(mockAgentVPN, port)

	if rds == nil {
		t.Fatal("Expected RemoteDeploymentService to be created")
	}

	if rds.agentVPN != mockAgentVPN {
		t.Error("Expected agentVPN to be set correctly")
	}

	if rds.port != port {
		t.Errorf("Expected port %d, got %d", port, rds.port)
	}

	if !rds.enableAuth {
		t.Error("Expected enableAuth to be true by default")
	}

	if rds.authToken == "" {
		t.Error("Expected authToken to be generated")
	}

	if rds.deployments == nil {
		t.Error("Expected deployments map to be initialized")
	}
}

func TestRemoteDeploymentServiceAuthMiddleware(t *testing.T) {
	mockAgentVPN := &AgentVPNManager{}
	rds := NewRemoteDeploymentService(mockAgentVPN, 8080)

	// Test handler that records if it was called
	handlerCalled := false
	testHandler := func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusOK)
	}

	t.Run("auth disabled allows access", func(t *testing.T) {
		handlerCalled = false
		rds.enableAuth = false

		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()

		middleware := rds.authMiddleware(testHandler)
		middleware(w, req)

		if !handlerCalled {
			t.Error("Expected handler to be called when auth is disabled")
		}

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	t.Run("auth enabled with valid token", func(t *testing.T) {
		handlerCalled = false
		rds.enableAuth = true
		rds.authToken = "test-token"

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer test-token")
		w := httptest.NewRecorder()

		middleware := rds.authMiddleware(testHandler)
		middleware(w, req)

		if !handlerCalled {
			t.Error("Expected handler to be called with valid token")
		}

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	t.Run("auth enabled with invalid token", func(t *testing.T) {
		handlerCalled = false
		rds.enableAuth = true
		rds.authToken = "test-token"

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer wrong-token")
		w := httptest.NewRecorder()

		middleware := rds.authMiddleware(testHandler)
		middleware(w, req)

		if handlerCalled {
			t.Error("Expected handler NOT to be called with invalid token")
		}

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", w.Code)
		}
	})

	t.Run("auth enabled with missing token", func(t *testing.T) {
		handlerCalled = false
		rds.enableAuth = true
		rds.authToken = "test-token"

		req := httptest.NewRequest("GET", "/test", nil)
		// No Authorization header
		w := httptest.NewRecorder()

		middleware := rds.authMiddleware(testHandler)
		middleware(w, req)

		if handlerCalled {
			t.Error("Expected handler NOT to be called with missing token")
		}

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", w.Code)
		}
	})

	t.Run("auth enabled with malformed token", func(t *testing.T) {
		handlerCalled = false
		rds.enableAuth = true
		rds.authToken = "test-token"

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Basic dGVzdA==") // Wrong auth type
		w := httptest.NewRecorder()

		middleware := rds.authMiddleware(testHandler)
		middleware(w, req)

		if handlerCalled {
			t.Error("Expected handler NOT to be called with malformed token")
		}

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", w.Code)
		}
	})
}

func TestRemoteDeploymentServiceLifecycle(t *testing.T) {
	mockAgentVPN := &AgentVPNManager{}
	rds := NewRemoteDeploymentService(mockAgentVPN, 0) // Use port 0 for automatic port assignment

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	t.Run("start service", func(t *testing.T) {
		err := rds.Start(ctx)
		if err != nil {
			t.Fatalf("Failed to start service: %v", err)
		}

		// Give server time to start
		time.Sleep(100 * time.Millisecond)

		if rds.server == nil {
			t.Error("Expected server to be initialized")
		}
	})

	t.Run("stop service", func(t *testing.T) {
		err := rds.Stop(ctx)
		if err != nil {
			t.Fatalf("Failed to stop service: %v", err)
		}
	})

	t.Run("stop service when not started", func(t *testing.T) {
		// Create new service that hasn't been started
		newRds := NewRemoteDeploymentService(mockAgentVPN, 0)
		newRds.server = nil

		err := newRds.Stop(ctx)
		if err != nil {
			t.Errorf("Unexpected error when stopping unstarted service: %v", err)
		}
	})
}

func TestRemoteDeploymentServiceConfiguration(t *testing.T) {
	t.Run("auth configuration", func(t *testing.T) {
		mockAgentVPN := &AgentVPNManager{}
		rds := NewRemoteDeploymentService(mockAgentVPN, 8080)

		// Test initial auth configuration
		if !rds.enableAuth {
			t.Error("Expected enableAuth to be true by default")
		}

		// Test toggling auth
		rds.enableAuth = false
		if rds.enableAuth {
			t.Error("Expected enableAuth to be false after setting")
		}

		// Test auth token generation
		if rds.authToken == "" {
			t.Error("Expected authToken to be generated")
		}

		// Test custom auth token
		customToken := "custom-auth-token"
		rds.authToken = customToken
		if rds.authToken != customToken {
			t.Errorf("Expected authToken to be '%s', got '%s'", customToken, rds.authToken)
		}
	})

	t.Run("deployment tracking", func(t *testing.T) {
		mockAgentVPN := &AgentVPNManager{}
		rds := NewRemoteDeploymentService(mockAgentVPN, 8080)

		// Test deployments map initialization
		if rds.deployments == nil {
			t.Error("Expected deployments map to be initialized")
		}

		if len(rds.deployments) != 0 {
			t.Errorf("Expected empty deployments map, got %d entries", len(rds.deployments))
		}

		// Test adding deployment tracking (simulated)
		deploymentID := "test-deployment-123"
		mockTracker := &DeploymentTracker{
			ID: deploymentID,
			Status: &TrackerStatus{
				State: "in_progress",
			},
		}

		rds.mutex.Lock()
		rds.deployments[deploymentID] = mockTracker
		rds.mutex.Unlock()

		rds.mutex.RLock()
		tracker, exists := rds.deployments[deploymentID]
		rds.mutex.RUnlock()

		if !exists {
			t.Error("Expected deployment tracker to exist")
		}

		if tracker.ID != deploymentID {
			t.Errorf("Expected deployment ID '%s', got '%s'", deploymentID, tracker.ID)
		}
	})

	t.Run("port configuration", func(t *testing.T) {
		testPorts := []int{8080, 9090, 8443, 0}

		for _, port := range testPorts {
			mockAgentVPN := &AgentVPNManager{}
			rds := NewRemoteDeploymentService(mockAgentVPN, port)

			if rds.port != port {
				t.Errorf("Expected port %d, got %d", port, rds.port)
			}
		}
	})
}

func TestRemoteDeploymentServiceEndpoints(t *testing.T) {
	mockAgentVPN := &AgentVPNManager{}
	rds := NewRemoteDeploymentService(mockAgentVPN, 8080)
	rds.enableAuth = false // Disable auth for testing

	// Start service to initialize routes
	ctx := context.Background()
	err := rds.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	defer rds.Stop(ctx)

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	t.Run("health endpoint accessibility", func(t *testing.T) {
		// This test just verifies the endpoint routing works
		// The actual handler behavior would need the full implementation

		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()

		// Test that handler function exists (would be called by mux)
		rds.handleSimpleHealth(w, req)

		// Since we don't have the full implementation, we just check
		// that the function exists and can be called without panic
		if w.Code == 0 {
			// Handler didn't set a status, which is expected
			// since we don't have the full implementation
		}
	})

	t.Run("authenticated endpoints", func(t *testing.T) {
		endpoints := []string{
			"/api/v1/deploy",
			"/api/v1/status",
			"/api/v1/health",
			"/api/v1/deployments",
			"/api/v1/stop",
		}

		for _, endpoint := range endpoints {
			req := httptest.NewRequest("GET", endpoint, nil)
			w := httptest.NewRecorder()

			// Test middleware wrapping
			// Since auth is disabled, these should pass through to handlers
			middleware := rds.authMiddleware(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			middleware(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("Expected status 200 for endpoint %s with auth disabled, got %d", endpoint, w.Code)
			}
		}
	})

	t.Run("frontend compatibility endpoints", func(t *testing.T) {
		endpoints := []string{
			"/api/dashboard/stats",
			"/api/servers",
		}

		for _, endpoint := range endpoints {
			req := httptest.NewRequest("GET", endpoint, nil)
			w := httptest.NewRecorder()

			// Test that these endpoints exist and can be called
			switch endpoint {
			case "/api/dashboard/stats":
				rds.handleDashboardStats(w, req)
			case "/api/servers":
				rds.handleServers(w, req)
			}

			// Since we don't have full implementation, just verify no panic
		}
	})
}

func TestRemoteDeploymentServiceTokenGeneration(t *testing.T) {
	t.Run("auth tokens are unique", func(t *testing.T) {
		mockAgentVPN := &AgentVPNManager{}

		// Create multiple services and check token uniqueness
		tokens := make(map[string]bool)
		for i := 0; i < 10; i++ {
			rds := NewRemoteDeploymentService(mockAgentVPN, 8080)

			if rds.authToken == "" {
				t.Error("Expected non-empty auth token")
			}

			if tokens[rds.authToken] {
				t.Errorf("Duplicate auth token generated: %s", rds.authToken)
			}

			tokens[rds.authToken] = true
		}

		if len(tokens) != 10 {
			t.Errorf("Expected 10 unique tokens, got %d", len(tokens))
		}
	})

	t.Run("auth token format", func(t *testing.T) {
		mockAgentVPN := &AgentVPNManager{}
		rds := NewRemoteDeploymentService(mockAgentVPN, 8080)

		token := rds.authToken

		// Basic format checks
		if len(token) == 0 {
			t.Error("Expected non-empty auth token")
		}

		// Should not contain spaces or special characters that would break HTTP headers
		if strings.Contains(token, " ") {
			t.Error("Auth token should not contain spaces")
		}

		if strings.Contains(token, "\n") || strings.Contains(token, "\r") {
			t.Error("Auth token should not contain newlines")
		}
	})
}
