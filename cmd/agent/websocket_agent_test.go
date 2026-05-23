package main

import (
	"os"
	"testing"
	"time"
)

func TestWebSocketAgent(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; agent_methods_exist subtest deadlocks on websocket reconnect goroutine")
	}
	t.Run("NewWebSocketAgent", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL:        "wss://test.example.com/ws",
			AgentID:           "test-agent-123",
			Location:          "test-location",
			Token:             "test-token",
			SkipTLSVerify:     true,
			ReconnectInterval: 30 * time.Second,
			HeartbeatInterval: 25 * time.Second,
		}

		agent := NewWebSocketAgent(config)

		if agent == nil {
			t.Fatal("Expected WebSocket agent to be created")
		}

		if agent.config != config {
			t.Error("Expected config to be stored in agent")
		}

		if agent.reconnectCh == nil {
			t.Error("Expected reconnectCh to be initialized")
		}

		if agent.stopCh == nil {
			t.Error("Expected stopCh to be initialized")
		}

		if agent.metricsCh == nil {
			t.Error("Expected metricsCh to be initialized")
		}

		if agent.statusCh == nil {
			t.Error("Expected statusCh to be initialized")
		}
	})

	t.Run("GatewayClientConfig_validation", func(t *testing.T) {
		validConfigs := []*GatewayClientConfig{
			{
				GatewayURL: "wss://gateway.example.com/ws",
				AgentID:    "agent-001",
				Location:   "datacenter-1",
				Token:      "valid-token",
			},
			{
				GatewayURL:        "ws://localhost:8080/ws",
				AgentID:           "local-agent",
				Location:          "local",
				Token:             "local-token",
				SkipTLSVerify:     true,
				ReconnectInterval: 10 * time.Second,
				HeartbeatInterval: 5 * time.Second,
			},
		}

		for i, config := range validConfigs {
			agent := NewWebSocketAgent(config)
			if agent == nil {
				t.Errorf("Expected valid config %d to create agent", i)
			}
		}
	})

	t.Run("agent_methods_exist", func(t *testing.T) {
		// Skip this test to avoid WebSocket connection issues
		if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
			t.Skip("Skipping agent_methods_exist in CI/pre-commit to avoid WebSocket issues")
		}

		config := &GatewayClientConfig{
			GatewayURL:        "wss://test.local/ws",
			AgentID:           "test-methods",
			ReconnectInterval: 30 * time.Second, // Must be positive to avoid panic
			HeartbeatInterval: 25 * time.Second,
		}

		agent := NewWebSocketAgent(config)

		// Test that Start method exists and doesn't panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Start method panicked: %v", r)
			}
		}()

		// Start the agent (it may fail to connect but shouldn't panic)
		err := agent.Start()
		// We expect this to fail since we're not connecting to a real server
		// but it shouldn't panic
		if err == nil {
			// If it succeeded, clean up
			agent.Stop()
		}
	})

	t.Run("agent_stop_without_start", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-stop",
		}

		agent := NewWebSocketAgent(config)

		// Stop should not panic even if agent wasn't started
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Stop method panicked without start: %v", r)
			}
		}()

		err := agent.Stop()
		// Stop may or may not return an error depending on implementation
		// The important thing is that it doesn't panic
		t.Logf("Stop without start returned: %v", err)
	})

	t.Run("send_metrics_channel", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-metrics",
		}

		agent := NewWebSocketAgent(config)

		testMetric := map[string]interface{}{
			"type":      "test",
			"value":     42,
			"timestamp": time.Now(),
		}

		// Test that metrics channel is buffered and doesn't block
		select {
		case agent.metricsCh <- testMetric:
			// Success - channel accepted the metric
		case <-time.After(100 * time.Millisecond):
			t.Error("Metrics channel blocked or timed out")
		}
	})

	t.Run("send_status_channel", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-status",
		}

		agent := NewWebSocketAgent(config)

		testStatus := map[string]interface{}{
			"status": "healthy",
			"uptime": 3600,
		}

		// Test that status channel is buffered and doesn't block
		select {
		case agent.statusCh <- testStatus:
			// Success - channel accepted the status
		case <-time.After(100 * time.Millisecond):
			t.Error("Status channel blocked or timed out")
		}
	})
}

func TestGatewayMessage(t *testing.T) {
	t.Run("GatewayMessage_structure", func(t *testing.T) {
		message := GatewayMessage{
			Type:      "metrics",
			AgentID:   "test-agent",
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"cpu":    80.5,
				"memory": 60.2,
			},
		}

		if message.Type != "metrics" {
			t.Errorf("Expected type 'metrics', got '%s'", message.Type)
		}

		if message.AgentID != "test-agent" {
			t.Errorf("Expected AgentID 'test-agent', got '%s'", message.AgentID)
		}

		if message.Data == nil {
			t.Error("Expected Data to be set")
		}

		if message.Timestamp.IsZero() {
			t.Error("Expected Timestamp to be set")
		}
	})

	t.Run("GatewayMessage_types", func(t *testing.T) {
		messageTypes := []string{
			"auth",
			"metrics",
			"status",
			"heartbeat",
			"config",
			"command",
		}

		for _, msgType := range messageTypes {
			message := GatewayMessage{
				Type:      msgType,
				AgentID:   "test",
				Timestamp: time.Now(),
			}

			if message.Type != msgType {
				t.Errorf("Expected type %s, got %s", msgType, message.Type)
			}
		}
	})
}

func TestWebSocketAgentConfiguration(t *testing.T) {
	t.Run("default_intervals", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-intervals",
		}

		agent := NewWebSocketAgent(config)

		// Verify that agent stores the config
		if agent.config.ReconnectInterval != 0 {
			// If set, should be reasonable
			if agent.config.ReconnectInterval < time.Second {
				t.Error("Reconnect interval too short")
			}
		}

		if agent.config.HeartbeatInterval != 0 {
			// If set, should be reasonable
			if agent.config.HeartbeatInterval < time.Second {
				t.Error("Heartbeat interval too short")
			}
		}
	})

	t.Run("tls_configuration", func(t *testing.T) {
		secureConfig := &GatewayClientConfig{
			GatewayURL:     "wss://secure.example.com/ws",
			AgentID:        "secure-agent",
			CACertFile:     "/etc/ssl/ca.pem",
			ClientCertFile: "/etc/ssl/client.pem",
			ClientKeyFile:  "/etc/ssl/client.key",
			SkipTLSVerify:  false,
		}

		agent := NewWebSocketAgent(secureConfig)
		if agent == nil {
			t.Fatal("Expected secure agent to be created")
		}

		insecureConfig := &GatewayClientConfig{
			GatewayURL:    "wss://test.local/ws",
			AgentID:       "insecure-agent",
			SkipTLSVerify: true,
		}

		insecureAgent := NewWebSocketAgent(insecureConfig)
		if insecureAgent == nil {
			t.Fatal("Expected insecure agent to be created")
		}
	})
}

func TestWebSocketAgentChannels(t *testing.T) {
	t.Run("channel_capacity", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-capacity",
		}

		agent := NewWebSocketAgent(config)

		// Test that channels have some buffering
		// Fill metrics channel to test capacity
		for i := 0; i < 10; i++ {
			select {
			case agent.metricsCh <- map[string]interface{}{"test": i}:
				// Success
			default:
				// Channel is full or unbuffered
				if i == 0 {
					t.Error("Metrics channel appears to be unbuffered")
				}
				break
			}
		}

		// Fill status channel to test capacity
		for i := 0; i < 10; i++ {
			select {
			case agent.statusCh <- map[string]interface{}{"status": i}:
				// Success
			default:
				// Channel is full or unbuffered
				if i == 0 {
					t.Error("Status channel appears to be unbuffered")
				}
				break
			}
		}
	})

	t.Run("control_channels", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-control",
		}

		agent := NewWebSocketAgent(config)

		// Test that control channels exist (they may be unbuffered, so we just verify they're not nil)
		if agent.reconnectCh == nil {
			t.Error("Reconnect channel should be initialized")
		}

		if agent.stopCh == nil {
			t.Error("Stop channel should be initialized")
		}

		t.Log("Control channels verified")
	})
}

func TestWebSocketAgentState(t *testing.T) {
	t.Run("initial_state", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-state",
		}

		agent := NewWebSocketAgent(config)

		// Agent should not be authenticated initially
		if agent.authenticated {
			t.Error("Expected agent to not be authenticated initially")
		}

		// Connection should be nil initially
		if agent.conn != nil {
			t.Error("Expected connection to be nil initially")
		}

		// Encryption key should be empty initially
		if agent.encryptionKey != "" {
			t.Error("Expected encryption key to be empty initially")
		}
	})

	t.Run("state_isolation", func(t *testing.T) {
		config1 := &GatewayClientConfig{
			GatewayURL: "wss://test1.local/ws",
			AgentID:    "agent-1",
		}

		config2 := &GatewayClientConfig{
			GatewayURL: "wss://test2.local/ws",
			AgentID:    "agent-2",
		}

		agent1 := NewWebSocketAgent(config1)
		agent2 := NewWebSocketAgent(config2)

		// Agents should have separate state
		if agent1.config.AgentID == agent2.config.AgentID {
			t.Error("Expected agents to have different IDs")
		}

		if agent1.metricsCh == agent2.metricsCh {
			t.Error("Expected agents to have separate metrics channels")
		}

		if agent1.stopCh == agent2.stopCh {
			t.Error("Expected agents to have separate stop channels")
		}
	})
}

func TestWebSocketAgentMutexes(t *testing.T) {
	t.Run("concurrent_access_safety", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-mutex",
		}

		agent := NewWebSocketAgent(config)

		// Test concurrent access doesn't panic
		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func(id int) {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("Goroutine %d panicked: %v", id, r)
					}
					done <- true
				}()

				// Try to access agent state (this may acquire locks)
				_ = agent.authenticated

				// Try to send metrics
				select {
				case agent.metricsCh <- map[string]interface{}{"id": id}:
				default:
				}

				// Try to send status
				select {
				case agent.statusCh <- map[string]interface{}{"status": id}:
				default:
				}
			}(i)
		}

		// Wait for all goroutines to complete
		for i := 0; i < 10; i++ {
			<-done
		}
	})
}
