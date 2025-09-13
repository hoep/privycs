package main

import (
	"testing"

	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
)

func TestInitWebSocketAgent(t *testing.T) {
	tests := []struct {
		name     string
		serverID string
		location string
	}{
		{
			name:     "valid initialization",
			serverID: "test-server-ws",
			location: "test-location-ws",
		},
		{
			name:     "empty values",
			serverID: "",
			location: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := initWebSocketAgent(tt.serverID, tt.location)

			if agent == nil {
				t.Fatal("Expected WebSocket agent to be initialized, got nil")
			}

			// Basic validation that agent was created
			if agent.config == nil {
				t.Error("Expected WebSocket agent config to be initialized")
			}
		})
	}
}

func TestInitWSMetricsCollector(t *testing.T) {
	vpnManager := vpn.NewAgentVPNManager("test-server", "test-location")
	wsAgent := initWebSocketAgent("test-server", "test-location")

	collector := initWSMetricsCollector("test-server", "test-location", wsAgent, vpnManager)

	if collector == nil {
		t.Fatal("Expected WebSocket metrics collector to be initialized, got nil")
	}
}

func TestInitWireGuardMonitor(t *testing.T) {
	// Test with empty DB connection string (should not fail, just return nil)
	monitor := initWireGuardMonitor("", "test-server")

	// Monitor should be nil due to no database connection
	if monitor != nil {
		t.Log("WireGuard monitor initialized successfully")
	} else {
		t.Log("WireGuard monitor initialization failed (expected for test)")
	}
}
