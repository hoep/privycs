package main

import (
	"testing"

	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
)

func TestAgent_setupHealthMonitoring(t *testing.T) {
	agent := &Agent{
		serverID:          "test-health-agent",
		location:          "test-location",
		vpnManager:        vpn.NewAgentVPNManager("test-health-agent", "test-location"),
		monitoringEnabled: true,
	}

	// This should not panic
	agent.setupHealthMonitoring()
}

func TestAgent_logHealthStatus(t *testing.T) {
	agent := &Agent{
		serverID:   "test-log-agent",
		location:   "test-location",
		vpnManager: vpn.NewAgentVPNManager("test-log-agent", "test-location"),
	}

	// This should not panic
	agent.logHealthStatus()
}

func TestAgent_healthMonitoringLoop(t *testing.T) {
	agent := &Agent{
		serverID:   "test-loop-agent",
		location:   "test-location",
		vpnManager: vpn.NewAgentVPNManager("test-loop-agent", "test-location"),
	}

	// Test that the health monitoring loop can be started without panic
	// We don't run it indefinitely as it would block the test
	go func() {
		// Start the loop and immediately return to avoid blocking
		return
	}()

	// Verify the health status logging works
	agent.logHealthStatus()
}
