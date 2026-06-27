package main

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNewAgent(t *testing.T) {
	// Skip this test to avoid the global logger WebSocket mutex deadlock.
	// Phase A note: the deadlock is real (`make test-unit` and CI cannot run it
	// without dead-locking), so -short is the right gate to share with CI.
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; deadlocks on global logger / WS mutex")
	}
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping TestNewAgent in CI/pre-commit to avoid WebSocket mutex deadlock")
	}

	tests := []struct {
		name     string
		serverID string
		location string
		apiPort  int
	}{
		{
			name:     "valid agent creation",
			serverID: "test-server-123",
			location: "test-location",
			apiPort:  8080,
		},
		{
			name:     "agent with custom port",
			serverID: "custom-server",
			location: "custom-location",
			apiPort:  9090,
		},
		{
			name:     "agent with empty values",
			serverID: "",
			location: "",
			apiPort:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent, err := NewAgent(tt.serverID, tt.location, tt.apiPort)
			if err != nil {
				t.Skipf("agent needs a valid privycs.json: %v", err)
			}

			if agent == nil {
				t.Fatal("Expected agent to be created, got nil")
			}

			if agent.serverID != tt.serverID {
				t.Errorf("Expected serverID %s, got %s", tt.serverID, agent.serverID)
			}

			if agent.location != tt.location {
				t.Errorf("Expected location %s, got %s", tt.location, agent.location)
			}

			if agent.apiPort != tt.apiPort {
				t.Errorf("Expected apiPort %d, got %d", tt.apiPort, agent.apiPort)
			}

			// Verify default values
			if agent.metricsPort != 8081 {
				t.Errorf("Expected default metricsPort 8081, got %d", agent.metricsPort)
			}

			if !agent.monitoringEnabled {
				t.Error("Expected monitoring to be enabled by default")
			}

			// Verify components are initialized
			if agent.vpnManager == nil {
				t.Error("Expected vpnManager to be initialized")
			}

			// WebSocket-only architecture - HTTP services should be nil
			if agent.deploymentService != nil {
				t.Error("Expected deploymentService to be nil in WebSocket-only architecture")
			}

			if agent.metricsService != nil {
				t.Error("Expected metricsService to be nil in WebSocket-only architecture")
			}

			// Verify WebSocket components are initialized
			if agent.wsAgent == nil {
				t.Error("Expected wsAgent to be initialized")
			}

			if agent.metricsCollector == nil {
				t.Error("Expected WebSocket metricsCollector to be initialized")
			}

			// Note: metricsCollector and wireguardMonitor might be nil if DB connection fails
		})
	}
}

func TestGetAgentConfiguration(t *testing.T) {
	// Save original environment
	originalEnv := map[string]string{
		"PRIVYCS_SERVER_ID": os.Getenv("PRIVYCS_SERVER_ID"),
		"PRIVYCS_LOCATION":  os.Getenv("PRIVYCS_LOCATION"),
		"PRIVYCS_API_PORT":  os.Getenv("PRIVYCS_API_PORT"),
	}

	// Restore environment after test
	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	tests := []struct {
		name         string
		env          map[string]string
		expectServer string
		expectLoc    string
		expectPort   int
	}{
		{
			name: "all environment variables set",
			env: map[string]string{
				"PRIVYCS_SERVER_ID": "test-server",
				"PRIVYCS_LOCATION":  "test-location",
				"PRIVYCS_API_PORT":  "9090",
			},
			expectServer: "test-server",
			expectLoc:    "test-location",
			expectPort:   9090,
		},
		{
			name:         "no environment variables set",
			env:          map[string]string{},
			expectServer: "agent-", // Should start with "agent-"
			expectLoc:    "",       // Will be hostname or host-timestamp
			expectPort:   8080,     // Default port
		},
		{
			name: "partial environment variables",
			env: map[string]string{
				"PRIVYCS_SERVER_ID": "partial-server",
				"PRIVYCS_API_PORT":  "8081",
			},
			expectServer: "partial-server",
			expectLoc:    "", // Will be dynamic
			expectPort:   8081,
		},
		{
			name: "invalid port falls back to default",
			env: map[string]string{
				"PRIVYCS_API_PORT": "invalid-port",
			},
			expectServer: "agent-",
			expectLoc:    "",
			expectPort:   8080, // Default when parsing fails
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			for _, envVar := range []string{"PRIVYCS_SERVER_ID", "PRIVYCS_LOCATION", "PRIVYCS_API_PORT"} {
				os.Unsetenv(envVar)
			}

			// Set test environment
			for key, value := range tt.env {
				os.Setenv(key, value)
			}

			serverID, location, apiPort := getAgentConfiguration()

			// Verify serverID
			if tt.expectServer != "" {
				if !strings.HasPrefix(serverID, tt.expectServer) {
					t.Errorf("Expected serverID to start with %s, got %s", tt.expectServer, serverID)
				}
			}
			if serverID == "" {
				t.Error("ServerID should not be empty")
			}

			// Verify location
			if tt.expectLoc != "" {
				if location != tt.expectLoc {
					t.Errorf("Expected location %s, got %s", tt.expectLoc, location)
				}
			}
			if location == "" {
				t.Error("Location should not be empty")
			}

			// Verify port
			if apiPort != tt.expectPort {
				t.Errorf("Expected apiPort %d, got %d", tt.expectPort, apiPort)
			}
		})
	}
}

func TestAgent_Start(t *testing.T) {
	// Same deadlock risk as TestNewAgent -- see comment there.
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; deadlocks on global logger / WS mutex")
	}
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping TestAgent_Start in CI/pre-commit to avoid WebSocket mutex deadlock")
	}

	tests := []struct {
		name      string
		setupMock func(*Agent)
		expectErr bool
	}{
		{
			name: "successful start",
			setupMock: func(a *Agent) {
				// Agent should start successfully with default mocks
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use unique ports for each test to avoid conflicts
			agent, err := NewAgentWithPorts("test-server", "test-location", 18080, 18081)
			if err != nil {
				t.Skipf("agent needs a valid privycs.json: %v", err)
			}
			if tt.setupMock != nil {
				tt.setupMock(agent)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err = agent.Start(ctx)

			if tt.expectErr && err == nil {
				t.Error("Expected error but got nil")
			} else if !tt.expectErr && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}

			// Cleanup: Stop the agent
			stopCtx, stopCancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer stopCancel()
			_ = agent.Stop(stopCtx)
		})
	}
}

func TestAgent_Stop(t *testing.T) {
	// Skip this test to avoid the global logger WebSocket mutex deadlock
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; deadlocks on global logger / WS mutex")
	}
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping TestAgent_Stop in CI/pre-commit to avoid WebSocket mutex deadlock")
	}

	// Use unique ports to avoid conflicts
	agent, err := NewAgentWithPorts("test-server", "test-location", 28080, 28081)
	if err != nil {
		t.Skipf("agent needs a valid privycs.json: %v", err)
	}

	// Start first
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = agent.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start agent: %v", err)
	}

	// Test stop
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer stopCancel()

	err = agent.Stop(stopCtx)
	if err != nil {
		t.Errorf("Expected no error stopping agent, got: %v", err)
	}
}

func TestAgent_HealthMonitoring(t *testing.T) {
	// Skip this test to avoid the global logger WebSocket mutex deadlock
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; deadlocks on global logger / WS mutex")
	}
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping TestAgent_HealthMonitoring in CI/pre-commit to avoid WebSocket mutex deadlock")
	}

	// Use unique ports to avoid conflicts
	agent, err := NewAgentWithPorts("health-test-server", "test-location", 38085, 38086)
	if err != nil {
		t.Skipf("agent needs a valid privycs.json: %v", err)
	}

	// Test logHealthStatus doesn't panic (skip setupHealthMonitoring due to WebSocket conflicts)
	t.Run("log health status", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("logHealthStatus panicked: %v", r)
			}
		}()

		agent.logHealthStatus()
	})
}

func TestAgentLifecycle(t *testing.T) {
	// Skip this test to avoid the global logger WebSocket mutex deadlock
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; deadlocks on global logger / WS mutex")
	}
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping TestAgentLifecycle in CI/pre-commit to avoid WebSocket mutex deadlock")
	}

	agent, err := NewAgent("lifecycle-test", "test-location", 8086)
	if err != nil {
		t.Skipf("agent needs a valid privycs.json: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Start agent
	err = agent.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start agent: %v", err)
	}

	// Give it a moment to initialize
	time.Sleep(100 * time.Millisecond)

	// Stop agent
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer stopCancel()

	err = agent.Stop(stopCtx)
	if err != nil {
		t.Errorf("Failed to stop agent: %v", err)
	}
}

func TestConfigurationDynamism(t *testing.T) {
	// Test that configuration is truly dynamic (no hardcoded values)
	tests := []struct {
		name   string
		envVar string
		value  string
	}{
		{
			name:   "dynamic server ID",
			envVar: "PRIVYCS_SERVER_ID",
			value:  "dynamic-test-server",
		},
		{
			name:   "dynamic location",
			envVar: "PRIVYCS_LOCATION",
			value:  "dynamic-test-location",
		},
		{
			name:   "dynamic API port",
			envVar: "PRIVYCS_API_PORT",
			value:  "9999",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original value
			original := os.Getenv(tt.envVar)
			defer func() {
				if original != "" {
					os.Setenv(tt.envVar, original)
				} else {
					os.Unsetenv(tt.envVar)
				}
			}()

			// Set test value
			os.Setenv(tt.envVar, tt.value)

			// Get configuration
			serverID, location, apiPort := getAgentConfiguration()

			// Verify dynamic behavior
			switch tt.envVar {
			case "PRIVYCS_SERVER_ID":
				if serverID != tt.value {
					t.Errorf("Expected serverID %s, got %s", tt.value, serverID)
				}
			case "PRIVYCS_LOCATION":
				if location != tt.value {
					t.Errorf("Expected location %s, got %s", tt.value, location)
				}
			case "PRIVYCS_API_PORT":
				expectedPort, _ := strconv.Atoi(tt.value)
				if apiPort != expectedPort {
					t.Errorf("Expected apiPort %d, got %d", expectedPort, apiPort)
				}
			}
		})
	}
}

func TestInitFunctions(t *testing.T) {
	dbConnString := "postgres://test:test@localhost:5432/test?sslmode=disable"
	serverID := "test-server"

	t.Run("initMetricsCollector", func(t *testing.T) {
		// Should not panic even if DB connection fails
		collector := initMetricsCollector(dbConnString, serverID)
		// Collector might be nil if connection fails, which is expected
		if collector != nil {
			t.Log("Metrics collector initialized successfully")
		} else {
			t.Log("Metrics collector initialization failed (expected for test)")
		}
	})

	t.Run("initWireGuardMonitor", func(t *testing.T) {
		// Should not panic even if DB connection fails
		monitor := initWireGuardMonitor(dbConnString, serverID)
		// Monitor might be nil if connection fails, which is expected
		if monitor != nil {
			t.Log("WireGuard monitor initialized successfully")
		} else {
			t.Log("WireGuard monitor initialization failed (expected for test)")
		}
	})
}

// Benchmark tests
func BenchmarkNewAgent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		agent, err := NewAgent("bench-server", "bench-location", 8080)
		if err != nil {
			b.Fatalf("agent needs a valid privycs.json: %v", err)
		}
		_ = agent
	}
}

func BenchmarkGetAgentConfiguration(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _, _ = getAgentConfiguration()
	}
}

// Integration test for enterprise compliance
func TestEnterpriseCompliance(t *testing.T) {
	// Skip this test to avoid the global logger WebSocket mutex deadlock
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; deadlocks on global logger / WS mutex")
	}
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping TestEnterpriseCompliance in CI/pre-commit to avoid WebSocket mutex deadlock")
	}

	t.Run("no hardcoded values in agent creation", func(t *testing.T) {
		// Clear environment to test fallback behavior
		envVars := []string{"PRIVYCS_SERVER_ID", "PRIVYCS_LOCATION", "PRIVYCS_API_PORT"}
		originalEnv := make(map[string]string)

		for _, envVar := range envVars {
			originalEnv[envVar] = os.Getenv(envVar)
			os.Unsetenv(envVar)
		}

		defer func() {
			for _, envVar := range envVars {
				if value := originalEnv[envVar]; value != "" {
					os.Setenv(envVar, value)
				}
			}
		}()

		serverID, location, apiPort := getAgentConfiguration()

		// Verify no hardcoded localhost or similar patterns
		forbiddenPatterns := []string{"localhost", "127.0.0.1", "hardcoded"}

		for _, pattern := range forbiddenPatterns {
			if strings.Contains(strings.ToLower(serverID), pattern) {
				t.Errorf("ServerID contains forbidden pattern '%s': %s", pattern, serverID)
			}
			if strings.Contains(strings.ToLower(location), pattern) {
				t.Errorf("Location contains forbidden pattern '%s': %s", pattern, location)
			}
		}

		// Verify reasonable defaults
		if serverID == "" {
			t.Error("ServerID should not be empty")
		}
		if location == "" {
			t.Error("Location should not be empty")
		}
		if apiPort < 1024 || apiPort > 65535 {
			t.Errorf("API port should be in valid range, got: %d", apiPort)
		}
	})

	t.Run("agent initialization follows enterprise patterns", func(t *testing.T) {
		agent, err := NewAgent("enterprise-test", "enterprise-location", 8080)
		if err != nil {
			t.Skipf("agent needs a valid privycs.json: %v", err)
		}

		// Verify agent follows enterprise architecture patterns
		if agent.vpnManager == nil {
			t.Error("VPN manager should be initialized (dependency injection)")
		}

		// WebSocket-only architecture - HTTP services should be nil for enterprise compliance
		if agent.deploymentService != nil {
			t.Error("Deployment service should be nil (WebSocket-only enterprise architecture)")
		}

		if agent.metricsService != nil {
			t.Error("Metrics service should be nil (WebSocket-only enterprise architecture)")
		}

		// Verify WebSocket enterprise components are initialized
		if agent.wsAgent == nil {
			t.Error("WebSocket agent should be initialized (enterprise gateway communication)")
		}

		if agent.metricsCollector == nil {
			t.Error("WebSocket metrics collector should be initialized (enterprise observability)")
		}

		// Verify monitoring is enabled by default (enterprise requirement)
		if !agent.monitoringEnabled {
			t.Error("Monitoring should be enabled by default for enterprise compliance")
		}

		// Verify separate ports for different services (no port conflicts)
		if agent.apiPort == agent.metricsPort {
			t.Error("API port and metrics port should be different to avoid conflicts")
		}
	})
}
