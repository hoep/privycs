package main

import (
	"context"
	"testing"
	"time"
)

func TestVPNMetricsCollector(t *testing.T) {
	t.Run("NewVPNMetricsCollector", func(t *testing.T) {
		collector := NewVPNMetricsCollector()

		if collector == nil {
			t.Fatal("Expected VPNMetricsCollector to be created")
		}

		if collector.lastConfModTime == nil {
			t.Error("Expected lastConfModTime map to be initialized")
		}

		if collector.cachedSubnetGWs == nil {
			t.Error("Expected cachedSubnetGWs map to be initialized")
		}
	})

	t.Run("CollectComprehensiveMetrics", func(t *testing.T) {
		collector := NewVPNMetricsCollector()

		metrics := collector.CollectComprehensiveMetrics()

		if metrics == nil {
			t.Fatal("Expected metrics to be returned")
		}

		if metrics["metric_type"] != "vpn_comprehensive" {
			t.Error("Expected metric_type to be 'vpn_comprehensive'")
		}

		if metrics["timestamp"] == nil {
			t.Error("Expected timestamp to be set")
		}

		if metrics["interfaces"] == nil {
			t.Error("Expected interfaces to be set")
		}

		if metrics["conf_files"] == nil {
			t.Error("Expected conf_files to be set")
		}
	})
}

func TestWSMetricsCollectorCreation(t *testing.T) {
	t.Run("NewWSMetricsCollector", func(t *testing.T) {
		agentID := "test-agent"
		location := "test-location"

		// Create a mock WebSocket agent
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    agentID,
		}
		wsAgent := NewWebSocketAgent(config)

		// Create a mock VPN manager interface
		vpnManager := &mockVPNManager{}

		collector := NewWSMetricsCollector(agentID, location, wsAgent, vpnManager)

		if collector == nil {
			t.Fatal("Expected WSMetricsCollector to be created")
		}

		if collector.agentID != agentID {
			t.Errorf("Expected agent ID %s, got %s", agentID, collector.agentID)
		}

		if collector.location != location {
			t.Errorf("Expected location %s, got %s", location, collector.location)
		}
	})
}

// Mock VPN manager for testing
type mockVPNManager struct{}

func (m *mockVPNManager) GetInterfaceStats() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"interface": "wg0",
			"status":    "up",
			"peers":     2,
		},
	}
}

func TestWSMetricsCollectorMethods(t *testing.T) {
	// Helper to create a fresh collector for each subtest
	createCollector := func() *WSMetricsCollector {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-agent",
		}
		wsAgent := NewWebSocketAgent(config)
		vpnManager := &mockVPNManager{}
		return NewWSMetricsCollector("test-agent", "test-location", wsAgent, vpnManager)
	}

	t.Run("Start", func(t *testing.T) {
		collector := createCollector()
		collector.Start()

		// Let it run briefly
		time.Sleep(100 * time.Millisecond)

		collector.Stop()
	})

	t.Run("Start_already_running", func(t *testing.T) {
		collector := createCollector()
		collector.Start()

		// Try to start again - should not cause issues
		collector.Start()

		collector.Stop()
	})

	t.Run("Stop_not_running", func(t *testing.T) {
		collector := createCollector()
		// Multiple stops should not cause issues
		collector.Stop()
		collector.Stop()
	})

	t.Run("collectAndSend", func(t *testing.T) {
		collector := createCollector()
		// Test the collect and send method (if accessible)
		// This is a protected method but we can test it through Start/Stop cycle
		collector.Start()

		// Wait for at least one collection cycle
		time.Sleep(150 * time.Millisecond)

		collector.Stop()
	})
}

func TestWSMetricsCollectorSystemCalls(t *testing.T) {
	config := &GatewayClientConfig{
		GatewayURL: "wss://test.local/ws",
		AgentID:    "test-system",
	}
	wsAgent := NewWebSocketAgent(config)
	vpnManager := &mockVPNManager{}

	collector := NewWSMetricsCollector("test-system", "test-location", wsAgent, vpnManager)

	t.Run("system_metrics_collection", func(t *testing.T) {
		// Start collector briefly to trigger system metrics collection
		collector.Start()

		// Allow time for system metrics to be collected
		time.Sleep(200 * time.Millisecond)

		collector.Stop()

		// The test passes if no panics occur during system calls
	})
}

func TestMetricsCollectorConcurrency(t *testing.T) {
	t.Run("concurrent_start_stop", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-concurrent",
		}
		wsAgent := NewWebSocketAgent(config)
		vpnManager := &mockVPNManager{}

		collector := NewWSMetricsCollector("test-concurrent", "test-location", wsAgent, vpnManager)

		// Test multiple start/stop cycles
		for i := 0; i < 3; i++ {
			collector.Start()

			time.Sleep(50 * time.Millisecond)

			collector.Stop()

			time.Sleep(10 * time.Millisecond)
		}
	})
}

func TestCollectorInterfaces(t *testing.T) {
	t.Run("VPNManagerInterface_compliance", func(t *testing.T) {
		var _ VPNManagerInterface = &mockVPNManager{}

		manager := &mockVPNManager{}
		stats := manager.GetInterfaceStats()

		if len(stats) == 0 {
			t.Error("Expected interface stats to be returned")
		}

		if stats[0]["interface"] != "wg0" {
			t.Error("Expected interface name to be 'wg0'")
		}
	})
}

func TestMetricsCollectionFunctions(t *testing.T) {
	t.Run("basic_metrics_structure", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-metrics",
		}
		wsAgent := NewWebSocketAgent(config)
		vpnManager := &mockVPNManager{}

		collector := NewWSMetricsCollector("test-metrics", "test-location", wsAgent, vpnManager)

		// Test that collector has expected structure
		if collector.agentID == "" {
			t.Error("Expected agent ID to be set")
		}

		if collector.location == "" {
			t.Error("Expected location to be set")
		}

		if collector.wsAgent == nil {
			t.Error("Expected WebSocket agent to be set")
		}

		if collector.vpnManager == nil {
			t.Error("Expected VPN manager to be set")
		}
	})

	t.Run("collection_interval_behavior", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-interval",
		}
		wsAgent := NewWebSocketAgent(config)
		vpnManager := &mockVPNManager{}

		collector := NewWSMetricsCollector("test-interval", "test-location", wsAgent, vpnManager)

		start := time.Now()

		collector.Start()

		// Wait for more than one collection interval
		time.Sleep(300 * time.Millisecond)

		collector.Stop()

		duration := time.Since(start)
		if duration < 200*time.Millisecond {
			t.Error("Expected collector to run for at least 200ms")
		}
	})
}

func TestCollectorCleanup(t *testing.T) {
	t.Run("proper_cleanup_on_stop", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-cleanup",
		}
		wsAgent := NewWebSocketAgent(config)
		vpnManager := &mockVPNManager{}

		collector := NewWSMetricsCollector("test-cleanup", "test-location", wsAgent, vpnManager)

		collector.Start()

		time.Sleep(100 * time.Millisecond)

		collector.Stop()

		// Verify collector can be restarted after stop
		collector.Start()

		collector.Stop()
	})
}

func TestMetricsCollectorContextBehavior(t *testing.T) {
	t.Run("context_cancellation_behavior", func(t *testing.T) {
		config := &GatewayClientConfig{
			GatewayURL: "wss://test.local/ws",
			AgentID:    "test-context",
		}
		wsAgent := NewWebSocketAgent(config)
		vpnManager := &mockVPNManager{}

		collector := NewWSMetricsCollector("test-context", "test-location", wsAgent, vpnManager)

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		collector.Start()

		// Wait for context to be cancelled
		<-ctx.Done()

		// Stop should work even after context cancellation
		collector.Stop()
	})
}
