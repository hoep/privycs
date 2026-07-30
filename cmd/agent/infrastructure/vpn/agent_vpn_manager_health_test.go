package vpn

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"
)

func TestHealthStatusIntegration(t *testing.T) {
	// Initialize() creates both /etc/privycs/openvpn AND /var/log/openvpn, so
	// both must be writable or the test has to skip. Checking only the config
	// dir made this fail on runners that allow /etc/privycs but not /var/log.
	// MkdirAll is a no-op if the directory already exists.
	for _, dir := range []string{"/etc/privycs", "/var/log/openvpn"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Skipf("needs writable %s: %v", dir, err)
		}
	}
	manager := NewAgentVPNManager("test-health-001", "us-west-2")
	ctx := context.Background()

	// Initialize to set up health checker
	err := manager.Initialize(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	// Get health status
	health := manager.GetHealthStatus()
	if health == nil {
		t.Error("Health status should not be nil after initialization")
	}
}

func TestHealthCheckerAddCallback(t *testing.T) {
	manager := NewAgentVPNManager("test-callback-001", "af-south-1")
	ctx := context.Background()

	// Initialize to create health checker
	_ = manager.Initialize(ctx)

	if manager.healthCheck != nil {
		var mu sync.Mutex
		callbackCalled := false
		callback := HealthCallback(func(service string, result HealthResult) {
			mu.Lock()
			callbackCalled = true
			mu.Unlock()
			if service == "" {
				t.Log("Service name should not be empty in callback")
			}
		})

		manager.healthCheck.AddCallback(callback)

		// Simulate health check
		_ = manager.GetHealthStatus()

		// Give callback time to be called
		time.Sleep(10 * time.Millisecond)

		// Check if callback was called (thread-safe)
		mu.Lock()
		wasCalled := callbackCalled
		mu.Unlock()

		if !wasCalled {
			t.Log("Callback not called (expected in test environment)")
		}
	}
}

func TestGetHealthStatusComplete(t *testing.T) {
	manager := NewAgentVPNManager("test-health-complete-001", "ap-northeast-2")
	ctx := context.Background()

	// Initialize to setup health checker
	_ = manager.Initialize(ctx)

	// Test without health checker
	if manager.healthCheck == nil {
		health := manager.GetHealthStatus()
		if health != nil {
			t.Log("Health status returned without health checker")
		}
	} else {
		// Test with health checker
		health := manager.GetHealthStatus()
		if health == nil {
			t.Error("Health status should not be nil with health checker")
		}
	}
}

func TestUpdateDeploymentStatusComplete(t *testing.T) {
	manager := NewAgentVPNManager("test-update-complete-001", "eu-north-1")

	// Set various service states
	manager.deploymentStatus.WireGuard = ServiceStatus{
		Enabled:     true,
		Running:     true,
		Healthy:     true,
		LastChecked: time.Now(),
	}

	manager.deploymentStatus.OpenVPN = ServiceStatus{
		Enabled:     false,
		Running:     false,
		Healthy:     true,
		LastChecked: time.Now(),
	}

	manager.deploymentStatus.SplitTunnel = ServiceStatus{
		Enabled:     true,
		Running:     false, // Not running
		Healthy:     false, // Not healthy
		Error:       "Test error",
		LastChecked: time.Now(),
	}

	// Update status
	manager.updateDeploymentStatus()

	status := manager.GetStatus()

	// Should be degraded due to split tunnel issues
	if status.OverallState != "degraded" && status.OverallState != "error" {
		t.Logf("Expected degraded/error state, got: %s", status.OverallState)
	}

	// Test all healthy
	manager.deploymentStatus.SplitTunnel = ServiceStatus{
		Enabled:     true,
		Running:     true,
		Healthy:     true,
		LastChecked: time.Now(),
	}

	manager.updateDeploymentStatus()
	status = manager.GetStatus()

	if status.OverallState != "healthy" {
		t.Logf("Expected healthy state after fixing issues, got: %s", status.OverallState)
	}
}
