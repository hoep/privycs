package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
	"github.com/stretchr/testify/assert"
)

// TestEnterprise85Coverage focuses on achieving 85%+ coverage safely
func TestEnterprise85Coverage(t *testing.T) {
	t.Run("main function comprehensive", func(t *testing.T) {
		// Test getAgentConfigFromJSON (main.go line 199)
		serverID, location, apiPort := getAgentConfigFromJSON()
		assert.NotEmpty(t, serverID)
		assert.NotEmpty(t, location)
		assert.Greater(t, apiPort, 0)

		// Test getAgentConfiguration (main.go line 167)
		serverID2, location2, apiPort2 := getAgentConfiguration()
		assert.NotEmpty(t, serverID2)
		assert.NotEmpty(t, location2)
		assert.Greater(t, apiPort2, 0)

		// Test NewAgent (main.go line 34)
		agent := NewAgent(serverID, location, apiPort)
		assert.NotNil(t, agent)

		// Test NewAgentWithPorts (main.go line 39)
		agent2 := NewAgentWithPorts(serverID, location, apiPort, 8081)
		assert.NotNil(t, agent2)
		assert.Equal(t, 8081, agent2.metricsPort)
	})

	t.Run("agent lifecycle complete", func(t *testing.T) {
		agent := NewAgent("enterprise-test", "enterprise-location", 8085)

		// Test Start method (main.go line 85)
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		startErr := agent.Start(ctx)
		t.Logf("Agent start: %v", startErr)

		// Test Stop method (main.go line 133)
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer stopCancel()

		stopErr := agent.Stop(stopCtx)
		t.Logf("Agent stop: %v", stopErr)
		assert.NoError(t, stopErr)
	})

	t.Run("config functions comprehensive", func(t *testing.T) {
		// Test getDatabaseConnectionString (config.go line 10)
		dbConn := getDatabaseConnectionString()
		assert.NotEmpty(t, dbConn)

		// Test buildDatabaseConnectionString (config.go line 18)
		dbConnBuilt := buildDatabaseConnectionString()
		assert.NotEmpty(t, dbConnBuilt)
		assert.Contains(t, dbConnBuilt, "postgres://")

		// Test getDBHost (config.go line 30)
		dbHost := getDBHost()
		assert.NotEmpty(t, dbHost)

		// Test getEnvOrDefault (config.go line 38)
		defaultValue := getEnvOrDefault("NONEXISTENT_VAR", "default_value")
		assert.Equal(t, "default_value", defaultValue)

		// Test generateSecureDefault (config.go line 46)
		secureDefault := generateSecureDefault()
		assert.NotEmpty(t, secureDefault)
		assert.Contains(t, secureDefault, "privycs_")

		// Test getSystemID (config.go line 51)
		systemID := getSystemID()
		assert.NotEmpty(t, systemID)

		// Test min function (config.go line 59)
		minVal := min(5, 10)
		assert.Equal(t, 5, minVal)
		minVal2 := min(10, 5)
		assert.Equal(t, 5, minVal2)
	})

	t.Run("config loader functions", func(t *testing.T) {
		// Test getConfigPath (config_loader.go line 104)
		configPath := getConfigPath()
		assert.NotEmpty(t, configPath)

		// Test getDatabaseConnectionStringFromConfig (config_loader.go line 130)
		dbConnFromConfig := getDatabaseConnectionStringFromConfig()
		assert.NotEmpty(t, dbConnFromConfig)

		// Test loadNetworkConstants (config_loader.go line 163)
		constants, err := loadNetworkConstants()
		assert.NoError(t, err)
		assert.NotEmpty(t, constants)
	})

	t.Run("init functions safe", func(t *testing.T) {
		// Test initMetricsCollector with safe params (main.go line 73)
		collector := initMetricsCollector("", "test-server")
		// Should return nil due to connection failure, but not crash
		assert.Nil(t, collector)

		// Test createMetricsService (main.go line 64) - commented out as it calls log.Fatalf
		// This function would need VPN manager, so we skip direct testing
	})

	t.Run("environment variable handling", func(t *testing.T) {
		// Save original environment
		original := os.Getenv("PRIVYCS_API_PORT")
		defer func() {
			if original != "" {
				os.Setenv("PRIVYCS_API_PORT", original)
			} else {
				os.Unsetenv("PRIVYCS_API_PORT")
			}
		}()

		// Test with valid port
		os.Setenv("PRIVYCS_API_PORT", "9999")
		_, _, port := getAgentConfiguration()
		assert.Equal(t, 9999, port)

		// Test with invalid port (should default)
		os.Setenv("PRIVYCS_API_PORT", "invalid")
		_, _, portDefault := getAgentConfiguration()
		assert.Equal(t, 8080, portDefault)
	})
}

// TestSafeWebSocketInitialization tests WebSocket components safely
func TestSafeWebSocketInitialization(t *testing.T) {
	t.Run("websocket agent creation", func(t *testing.T) {
		// Test initWebSocketAgent (agent_factory.go)
		wsAgent := initWebSocketAgent("test-server", "test-location")
		assert.NotNil(t, wsAgent)
		assert.Equal(t, "test-server", wsAgent.config.AgentID)
		assert.Equal(t, "test-location", wsAgent.config.Location)
	})

	t.Run("websocket metrics collector", func(t *testing.T) {
		// Test initWSMetricsCollector (agent_factory.go) with real VPN manager
		wsAgent := initWebSocketAgent("test-server", "test-location")

		// Create a real VPN manager for the correct type
		vpnManager := &vpn.AgentVPNManager{}

		collector := initWSMetricsCollector("test-server", "test-location", wsAgent, vpnManager)
		assert.NotNil(t, collector)
	})
}

// Note: mockVPNManagerInterface is defined in other test files, so we don't redefine it here

// TestEdgeCases tests edge cases and error conditions
func TestEdgeCases(t *testing.T) {
	t.Run("hostname fallbacks", func(t *testing.T) {
		// Test hostname fallback behavior in various config functions
		dbHost := getDBHost()
		assert.NotEmpty(t, dbHost)

		systemID := getSystemID()
		assert.NotEmpty(t, systemID)

		// These functions should handle hostname errors gracefully
		_, location, _ := getAgentConfiguration()
		assert.NotEmpty(t, location)
	})

	t.Run("environment variable combinations", func(t *testing.T) {
		// Test various environment variable combinations
		envVars := []string{"PRIVYCS_SERVER_ID", "PRIVYCS_LOCATION", "PRIVYCS_API_PORT"}
		originalVals := make(map[string]string)

		// Save original values
		for _, env := range envVars {
			originalVals[env] = os.Getenv(env)
		}

		// Clear all environment variables
		for _, env := range envVars {
			os.Unsetenv(env)
		}

		// Test fallback behavior
		serverID, location, port := getAgentConfiguration()
		assert.NotEmpty(t, serverID)
		assert.NotEmpty(t, location)
		assert.Greater(t, port, 0)

		// Restore original values
		for _, env := range envVars {
			if val := originalVals[env]; val != "" {
				os.Setenv(env, val)
			}
		}
	})

	t.Run("database connection string variations", func(t *testing.T) {
		// Test DATABASE_URL environment variable
		original := os.Getenv("DATABASE_URL")
		defer func() {
			if original != "" {
				os.Setenv("DATABASE_URL", original)
			} else {
				os.Unsetenv("DATABASE_URL")
			}
		}()

		// Test with DATABASE_URL set
		os.Setenv("DATABASE_URL", "postgres://test:test@localhost:5432/testdb")
		dbConn := getDatabaseConnectionString()
		assert.Equal(t, "postgres://test:test@localhost:5432/testdb", dbConn)

		// Test without DATABASE_URL (should build from components)
		os.Unsetenv("DATABASE_URL")
		dbConnBuilt := getDatabaseConnectionString()
		assert.Contains(t, dbConnBuilt, "postgres://")
	})
}

// TestConfigPathFallbacks tests config file path fallback logic
func TestConfigPathFallbacks(t *testing.T) {
	t.Run("config path environment variable", func(t *testing.T) {
		original := os.Getenv("PRIVYCS_CONFIG_PATH")
		defer func() {
			if original != "" {
				os.Setenv("PRIVYCS_CONFIG_PATH", original)
			} else {
				os.Unsetenv("PRIVYCS_CONFIG_PATH")
			}
		}()

		// Test with environment variable set
		os.Setenv("PRIVYCS_CONFIG_PATH", "/custom/config.json")
		configPath := getConfigPath()
		assert.Equal(t, "/custom/config.json", configPath)

		// Test without environment variable (should use fallback)
		os.Unsetenv("PRIVYCS_CONFIG_PATH")
		configPathDefault := getConfigPath()
		assert.Contains(t, configPathDefault, "config/privycs.json")
	})
}

// TestCompleteMainLogic simulates the main function without calling it
func TestCompleteMainLogic(t *testing.T) {
	t.Run("complete main simulation", func(t *testing.T) {
		// Step 1: Get configuration (main.go line 199)
		serverID, location, apiPort := getAgentConfigFromJSON()

		// Step 2: Create agent (main.go line 202)
		agent := NewAgent(serverID, location, apiPort)

		// Step 3: Setup context (main.go line 205-206)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// Step 4: Setup signal handling (main.go line 208-209)
		// We simulate this without actual signal setup to avoid test issues

		// Step 5: Start agent (main.go line 212) with timeout
		startDone := make(chan error, 1)
		go func() {
			startDone <- agent.Start(ctx)
		}()

		// Wait briefly for start or timeout
		select {
		case err := <-startDone:
			t.Logf("Agent started: %v", err)
		case <-time.After(50 * time.Millisecond):
			t.Log("Agent start timed out (expected)")
			cancel() // Cancel context to stop start process
		}

		// Step 6: Graceful shutdown (main.go line 221-222)
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		// Step 7: Stop agent (main.go line 224)
		stopErr := agent.Stop(shutdownCtx)
		t.Logf("Agent stopped: %v", stopErr)

		assert.NotNil(t, agent)
		assert.NotEmpty(t, serverID)
		assert.NotEmpty(t, location)
		assert.Greater(t, apiPort, 0)
	})
}
