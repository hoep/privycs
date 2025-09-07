package systemd

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestServiceManagerCreation(t *testing.T) {
	sm := NewServiceManager()
	if sm == nil {
		t.Fatal("ServiceManager should not be nil")
	}

	if sm.serviceTimeout != 30*time.Second {
		t.Errorf("Expected service timeout 30s, got %v", sm.serviceTimeout)
	}

	if sm.services == nil {
		t.Error("Services map should not be nil")
	}
}

func TestServiceManagerOperations(t *testing.T) {
	sm := NewServiceManager()
	ctx := context.Background()

	// Test with a non-existent service to avoid affecting system services
	testService := "non-existent-test-service"

	// Test GetServiceStatus with non-existent service
	_, err := sm.GetServiceStatus(ctx, testService)
	// Should return an error for non-existent service (this is expected behavior)
	if err == nil {
		t.Log("Warning: Expected error for non-existent service but got none")
	}

	// Test IsServiceEnabled with non-existent service
	enabled, err := sm.IsServiceEnabled(ctx, testService)
	// Should return false for non-existent service
	if err == nil && enabled {
		t.Error("Non-existent service should not be enabled")
	}

	// Test IsServiceActive with non-existent service
	active, err := sm.IsServiceActive(ctx, testService)
	// Should return false for non-existent service
	if err == nil && active {
		t.Error("Non-existent service should not be active")
	}
}

func TestServiceManagerWithSystemdService(t *testing.T) {
	// Skip if systemd is not available
	if !isSystemdAvailable() {
		t.Skip("Systemd not available, skipping integration tests")
	}

	sm := NewServiceManager()
	ctx := context.Background()

	// Test with systemd itself (should always be available)
	testService := "systemd"

	// Test GetServiceStatus
	status, err := sm.GetServiceStatus(ctx, testService)
	if err != nil {
		t.Fatalf("Failed to get status for systemd service: %v", err)
	}

	if status.Name != testService {
		t.Errorf("Expected service name %s, got %s", testService, status.Name)
	}

	if status.LoadState == "" {
		t.Error("LoadState should not be empty")
	}

	if status.ActiveState == "" {
		t.Error("ActiveState should not be empty")
	}

	// Test IsServiceEnabled
	_, err = sm.IsServiceEnabled(ctx, testService)
	if err != nil {
		t.Logf("Note: Failed to check if systemd service is enabled: %v", err)
	}

	// Test IsServiceActive
	active, err := sm.IsServiceActive(ctx, testService)
	if err != nil {
		t.Logf("Note: Failed to check if systemd service is active: %v", err)
	} else if !active {
		t.Log("Note: systemd service not active in this environment")
	}
}

func TestWireGuardServiceOperations(t *testing.T) {
	// Skip if systemd is not available
	if !isSystemdAvailable() {
		t.Skip("Systemd not available, skipping WireGuard service tests")
	}

	sm := NewServiceManager()
	ctx := context.Background()

	testInterface := "test-wg0"

	// Test GetWireGuardServiceStatus
	_, err := sm.GetWireGuardServiceStatus(ctx, testInterface)
	// Should return an error since the service doesn't exist (expected behavior)
	if err == nil {
		t.Log("Note: Expected error for non-existent WireGuard service but got none")
	}

	// Test ListWireGuardServices
	services, err := sm.ListWireGuardServices(ctx)
	if err != nil {
		t.Fatalf("Failed to list WireGuard services: %v", err)
	}

	// Should return empty list or existing WireGuard services
	for _, service := range services {
		if !strings.HasPrefix(service.Name, "wg-quick@") {
			t.Errorf("Non-WireGuard service in results: %s", service.Name)
		}
	}
}

func TestServiceManagerCaching(t *testing.T) {
	sm := NewServiceManager()

	// Test cache operations
	testService := "test-service"
	testServiceInfo := &ServiceInfo{
		Name:        testService,
		LoadState:   "loaded",
		ActiveState: "active",
		Properties:  make(map[string]string),
	}

	// Test updateServiceInCache
	sm.updateServiceInCache(testService, testServiceInfo)

	// Test getCachedService
	cached := sm.getCachedService(testService)
	if cached == nil {
		t.Error("Service should be cached")
	}

	if cached.Name != testService {
		t.Errorf("Expected cached service name %s, got %s", testService, cached.Name)
	}

	if cached.LoadState != "loaded" {
		t.Errorf("Expected cached service LoadState 'loaded', got %s", cached.LoadState)
	}
}

func TestServiceManagerStats(t *testing.T) {
	sm := NewServiceManager()

	stats := sm.GetStats()
	if stats == nil {
		t.Fatal("Stats should not be nil")
	}

	// Check expected keys
	if _, exists := stats["cached_services"]; !exists {
		t.Error("Stats should contain cached_services")
	}

	if _, exists := stats["service_timeout"]; !exists {
		t.Error("Stats should contain service_timeout")
	}

	// Initially should have 0 cached services
	if cached, ok := stats["cached_services"].(int); !ok || cached != 0 {
		t.Errorf("Expected 0 cached services, got %v", stats["cached_services"])
	}

	// Add a service to cache and check stats
	sm.updateServiceInCache("test", &ServiceInfo{Name: "test"})

	stats = sm.GetStats()
	if cached, ok := stats["cached_services"].(int); !ok || cached != 1 {
		t.Errorf("Expected 1 cached service after adding, got %v", stats["cached_services"])
	}
}

func TestParseServiceShow(t *testing.T) {
	sm := NewServiceManager()

	// Mock systemctl show output
	output := `Id=test.service
LoadState=loaded
ActiveState=active
SubState=running
Description=Test Service
ExecMainPID=1234
MainPID=1234
Type=forking`

	service, err := sm.parseServiceShow("test.service", output)
	if err != nil {
		t.Fatalf("Failed to parse service show output: %v", err)
	}

	if service.Name != "test.service" {
		t.Errorf("Expected service name 'test.service', got %s", service.Name)
	}

	if service.Unit != "test.service" {
		t.Errorf("Expected unit 'test.service', got %s", service.Unit)
	}

	if service.LoadState != "loaded" {
		t.Errorf("Expected LoadState 'loaded', got %s", service.LoadState)
	}

	if service.ActiveState != "active" {
		t.Errorf("Expected ActiveState 'active', got %s", service.ActiveState)
	}

	if service.SubState != "running" {
		t.Errorf("Expected SubState 'running', got %s", service.SubState)
	}

	if service.Description != "Test Service" {
		t.Errorf("Expected Description 'Test Service', got %s", service.Description)
	}

	if service.ExecMainPID != 1234 {
		t.Errorf("Expected ExecMainPID 1234, got %d", service.ExecMainPID)
	}

	if service.MainPID != 1234 {
		t.Errorf("Expected MainPID 1234, got %d", service.MainPID)
	}

	// Check properties
	if service.Properties["Type"] != "forking" {
		t.Errorf("Expected Properties['Type'] 'forking', got %s", service.Properties["Type"])
	}
}

func TestParseServiceList(t *testing.T) {
	sm := NewServiceManager()

	// Mock systemctl list-units output
	output := `  UNIT                    LOAD   ACTIVE SUB     DESCRIPTION
● wg-quick@wg0.service    loaded failed failed  WireGuard via wg-quick(8) for wg0
  wg-quick@wg1.service    loaded active exited  WireGuard via wg-quick(8) for wg1

LOAD   = Reflects whether the unit definition was properly loaded.
ACTIVE = The high-level unit activation state, i.e. generalization of SUB.
SUB    = The low-level unit activation state, values depend on unit type.

2 loaded units listed.`

	services, err := sm.parseServiceList(output)
	if err != nil {
		t.Fatalf("Failed to parse service list output: %v", err)
	}

	if len(services) != 2 {
		t.Errorf("Expected 2 services, got %d", len(services))
	}

	// Check first service
	if services[0].Name != "wg-quick@wg0.service" {
		t.Errorf("Expected first service name 'wg-quick@wg0.service', got %s", services[0].Name)
	}

	if services[0].LoadState != "loaded" {
		t.Errorf("Expected first service LoadState 'loaded', got %s", services[0].LoadState)
	}

	if services[0].ActiveState != "failed" {
		t.Errorf("Expected first service ActiveState 'failed', got %s", services[0].ActiveState)
	}

	// Check second service
	if services[1].Name != "wg-quick@wg1.service" {
		t.Errorf("Expected second service name 'wg-quick@wg1.service', got %s", services[1].Name)
	}

	if services[1].ActiveState != "active" {
		t.Errorf("Expected second service ActiveState 'active', got %s", services[1].ActiveState)
	}
}

func TestCreateWireGuardServiceOverride(t *testing.T) {
	sm := NewServiceManager()

	// Test with default config (nil)
	err := sm.CreateWireGuardServiceOverride("test-interface", nil)
	if err == nil {
		// If successful, cleanup
		sm.RemoveWireGuardServiceOverride("test-interface")
	}

	// Test with custom config
	config := &WireGuardServiceConfig{
		InterfaceName: "test-interface",
		Description:   "Test WireGuard Interface",
		WantedBy:      "multi-user.target",
		After:         "network.target",
		Restart:       "always",
		RestartSec:    10,
	}

	err = sm.CreateWireGuardServiceOverride("test-interface", config)
	if err == nil {
		// If successful, cleanup
		sm.RemoveWireGuardServiceOverride("test-interface")
	}
}

func TestReloadSystemdDaemon(t *testing.T) {
	// Skip if systemd is not available
	if !isSystemdAvailable() {
		t.Skip("Systemd not available, skipping daemon reload test")
	}

	sm := NewServiceManager()
	ctx := context.Background()

	// Test daemon reload
	op, err := sm.ReloadSystemdDaemon(ctx)
	if err != nil {
		t.Logf("Note: Failed to reload systemd daemon (expected in test environment): %v", err)
		return
	}

	if op == nil {
		t.Error("Service operation should not be nil")
		return
	}

	if !op.Success {
		t.Logf("Note: Daemon reload failed in test environment: %s", op.Error)
		return
	}

	if op.Service != "systemd" {
		t.Errorf("Expected service 'systemd', got %s", op.Service)
	}

	if op.Operation != "daemon-reload" {
		t.Errorf("Expected operation 'daemon-reload', got %s", op.Operation)
	}
}

// Helper function to check if systemd is available
func isSystemdAvailable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "systemctl", "--version")
	err := cmd.Run()
	return err == nil
}

func TestServiceManagerTimeout(t *testing.T) {
	sm := NewServiceManager()

	// Test with short timeout
	sm.serviceTimeout = 1 * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	// This should timeout or return error quickly
	_, err := sm.GetServiceStatus(ctx, "some-service")
	if err == nil {
		t.Log("Note: Expected timeout/error but operation completed")
	}
}

func TestWireGuardServiceConfig(t *testing.T) {
	config := &WireGuardServiceConfig{
		InterfaceName: "wg0",
		Description:   "Test WG Interface",
		WantedBy:      "multi-user.target",
		After:         "network-online.target",
		Restart:       "on-failure",
		RestartSec:    5,
	}

	if config.InterfaceName != "wg0" {
		t.Errorf("Expected InterfaceName 'wg0', got %s", config.InterfaceName)
	}

	if config.RestartSec != 5 {
		t.Errorf("Expected RestartSec 5, got %d", config.RestartSec)
	}
}

func TestServiceOperation(t *testing.T) {
	op := &ServiceOperation{
		Service:   "test.service",
		Operation: "start",
		Success:   true,
		Duration:  100 * time.Millisecond,
		Output:    "Service started successfully",
		Timestamp: time.Now(),
	}

	if op.Service != "test.service" {
		t.Errorf("Expected Service 'test.service', got %s", op.Service)
	}

	if !op.Success {
		t.Error("Operation should be successful")
	}

	if op.Duration != 100*time.Millisecond {
		t.Errorf("Expected Duration 100ms, got %v", op.Duration)
	}
}

// Benchmark service status parsing
func BenchmarkParseServiceShow(b *testing.B) {
	sm := NewServiceManager()
	output := `Id=test.service
LoadState=loaded
ActiveState=active
SubState=running
Description=Test Service
ExecMainPID=1234
MainPID=1234
Type=forking
ExecStart={ path=/usr/bin/test ; argv[]=/usr/bin/test ; ignore_errors=no ; start_time=[Mon 2023-01-01 00:00:00 UTC] ; stop_time=[n/a] ; pid=1234 ; code=(null) ; status=0/0 }
ExecMainStartTimestamp=Mon 2023-01-01 00:00:00 UTC
ActiveEnterTimestamp=Mon 2023-01-01 00:00:00 UTC
ActiveExitTimestamp=n/a
InactiveEnterTimestamp=n/a
InactiveExitTimestamp=Mon 2023-01-01 00:00:00 UTC`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := sm.parseServiceShow("test.service", output)
		if err != nil {
			b.Fatalf("Parse error: %v", err)
		}
	}
}
