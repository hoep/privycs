package monitoring

import (
	"context"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/wireguard"
)

// Integration and System-Level Tests

func TestMonitoringSystemIntegration(t *testing.T) {
	// Skip if system tools not available
	if !isSystemEnvironmentReady() {
		t.Skipf("System environment not ready for monitoring tests")
		return
	}

	// Create test statistics collector
	statsCollector := wireguard.NewStatisticsCollector(1 * time.Second)

	// Create test configuration
	config := &MonitoringSystemConfig{
		MonitoringInterval:  1 * time.Second,
		HandshakeTimeout:    30 * time.Second,
		ConnectionTimeout:   1 * time.Minute,
		AlertCooldown:       5 * time.Second,
		WebSocketBufferSize: 100,
		MaxEscalations:      10,
		EnableWebSocket:     true,
		EnableEscalation:    true,
	}

	// Create monitoring system
	system, err := NewMonitoringSystem(statsCollector, config)
	if err != nil {
		t.Fatalf("Failed to create monitoring system: %v", err)
	}

	// Test system startup
	if err := system.Start(); err != nil {
		t.Fatalf("Failed to start monitoring system: %v", err)
	}

	// Verify system is running
	stats := system.GetSystemStats()
	if stats.SystemStatus != "healthy" && stats.SystemStatus != "unknown" {
		t.Errorf("Expected system status healthy or unknown, got: %s", stats.SystemStatus)
	}

	// Test alert processing
	testAlert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityCritical,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Test peer disconnected",
		Timestamp:   time.Now(),
		Metadata: map[string]string{
			"test": "true",
		},
	}

	// Process test alert
	if err := system.ProcessAlert(testAlert); err != nil {
		t.Errorf("Failed to process test alert: %v", err)
	}

	// Wait for processing
	time.Sleep(100 * time.Millisecond)

	// Test health check
	health := system.HealthCheck()
	if running, ok := health["running"].(bool); !ok || !running {
		t.Errorf("System should be running")
	}

	// Test system stop
	system.Stop()

	// Verify system stopped
	health = system.HealthCheck()
	if running, ok := health["running"].(bool); ok && running {
		t.Errorf("System should be stopped")
	}
}

func TestHandshakeMonitorAlertGeneration(t *testing.T) {
	if !isSystemEnvironmentReady() {
		t.Skipf("System environment not ready for handshake monitor tests")
		return
	}

	// Create test statistics collector
	statsCollector := wireguard.NewStatisticsCollector(1 * time.Second)

	// Create handshake monitor
	config := &MonitoringConfig{
		MonitorInterval:   1 * time.Second,
		HandshakeTimeout:  1 * time.Second,
		ConnectionTimeout: 2 * time.Second,
	}

	monitor := NewHandshakeMonitor(statsCollector, config)

	// Create test alert handler to capture alerts
	alertReceived := make(chan *HandshakeAlert, 1)
	testHandler := &TestAlertHandler{
		alerts: alertReceived,
	}

	monitor.AddAlertHandler(testHandler)

	// Start monitor
	if err := monitor.Start(); err != nil {
		t.Fatalf("Failed to start handshake monitor: %v", err)
	}

	// Wait for potential alerts
	select {
	case alert := <-alertReceived:
		t.Logf("Received alert: %s - %s", alert.Type, alert.Message)
	case <-time.After(3 * time.Second):
		t.Log("No alerts received (expected for clean test environment)")
	}

	// Test monitor health
	health := monitor.GetMonitoringHealth()
	if health == nil {
		t.Error("Monitor health should not be nil")
	}

	// Stop monitor
	monitor.Stop()
}

func TestPerformanceMetrics(t *testing.T) {
	if !isSystemEnvironmentReady() {
		t.Skipf("System environment not ready for performance tests")
		return
	}

	statsCollector := wireguard.NewStatisticsCollector(1 * time.Second)
	config := getDefaultMonitoringConfig()
	config.MonitoringInterval = 100 * time.Millisecond // Fast for testing

	system, err := NewMonitoringSystem(statsCollector, config)
	if err != nil {
		t.Fatalf("Failed to create monitoring system: %v", err)
	}

	if err := system.Start(); err != nil {
		t.Fatalf("Failed to start monitoring system: %v", err)
	}

	// Wait for some monitoring cycles
	time.Sleep(500 * time.Millisecond)

	// Get performance metrics
	stats := system.GetSystemStats()
	if stats.PerformanceMetrics == nil {
		t.Error("Performance metrics should not be nil")
	}

	metrics := stats.PerformanceMetrics
	if metrics.AlertProcessingTime < 0 {
		t.Error("Alert processing time should not be negative")
	}

	if metrics.HandlerSuccessRate < 0 || metrics.HandlerSuccessRate > 1 {
		t.Error("Handler success rate should be between 0 and 1")
	}

	system.Stop()
}

func TestMonitoringSystemManagement(t *testing.T) {
	if !isSystemEnvironmentReady() {
		t.Skipf("System environment not ready for system management tests")
		return
	}

	statsCollector := wireguard.NewStatisticsCollector(1 * time.Second)
	config := getDefaultMonitoringConfig()

	system, err := NewMonitoringSystem(statsCollector, config)
	if err != nil {
		t.Fatalf("Failed to create monitoring system: %v", err)
	}

	if err := system.Start(); err != nil {
		t.Fatalf("Failed to start monitoring system: %v", err)
	}
	defer system.Stop()

	// Test WebSocket client registration with nil (testing error handling)
	err = system.RegisterWebSocketClient(nil, "admin", nil)
	if err == nil {
		t.Log("WebSocket client registration with nil handled gracefully")
	} else {
		t.Logf("WebSocket client registration failed as expected: %v", err)
	}

	// Test alert acknowledgment
	escalationID := "test-escalation-ack-001"
	err = system.AcknowledgeAlert(escalationID, "admin")
	if err == nil {
		t.Log("Alert acknowledged successfully (no active escalation expected)")
	} else {
		t.Logf("Alert acknowledgment failed (expected): %v", err)
	}

	// Test getting active escalations
	escalations := system.GetActiveEscalations()
	if escalations == nil {
		t.Error("Active escalations should not be nil")
	}
	t.Logf("Found %d active escalations", len(escalations))

	// Test escalation policy update
	policy := &EscalationPolicy{
		ID:   "test-policy-update",
		Name: "Updated Test Policy",
		Conditions: &EscalationConditions{
			MinSeverity: AlertSeverityWarning,
			AlertTypes:  []AlertType{AlertTypePeerDisconnected},
		},
		Levels: []*EscalationLevel{
			{
				Level:    0,
				Name:     "First Level",
				Delay:    0,
				Handlers: []string{"email"},
			},
		},
		Enabled: true,
	}

	err = system.UpdateEscalationPolicy(policy)
	if err != nil {
		t.Errorf("Failed to update escalation policy: %v", err)
	}

	// Test direct alert processing (using existing ProcessAlert method)
	alert := &HandshakeAlert{
		Type:        AlertTypeHandshakeTimeout,
		Severity:    AlertSeverityWarning,
		InterfaceID: "wg0",
		PeerID:      "system-test-peer",
		Message:     "System alert handling test",
		Timestamp:   time.Now(),
	}

	err = system.ProcessAlert(alert)
	if err != nil {
		t.Errorf("Failed to process alert: %v", err)
	}

	// Test system stats with populated data
	stats := system.GetSystemStats()
	if stats == nil {
		t.Error("System stats should not be nil")
	}

	if stats.PerformanceMetrics == nil {
		t.Error("Performance metrics should not be nil")
	}

	t.Logf("System status: %s", stats.SystemStatus)
	t.Logf("Alert processing time: %v", stats.PerformanceMetrics.AlertProcessingTime)
	t.Logf("Handler success rate: %.2f", stats.PerformanceMetrics.HandlerSuccessRate)
}

func TestMonitoringSystemEdgeCases(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	statsCollector := wireguard.NewStatisticsCollector(1 * time.Second)
	config := getDefaultMonitoringConfig()

	system, err := NewMonitoringSystem(statsCollector, config)
	if err != nil {
		t.Fatalf("Failed to create monitoring system: %v", err)
	}

	// Test system operations without starting
	stats := system.GetSystemStats()
	if stats.SystemStatus != "stopped" {
		t.Errorf("Expected system status 'stopped', got %s", stats.SystemStatus)
	}

	// Test alert processing on stopped system
	alert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityCritical,
		InterfaceID: "wg0",
		PeerID:      "edge-case-peer",
		Message:     "Edge case test",
		Timestamp:   time.Now(),
	}

	// Should handle gracefully even when stopped
	err = system.ProcessAlert(alert)
	if err != nil {
		t.Logf("Processing alert on stopped system failed (may be expected): %v", err)
	}

	// Test initialization functions
	system.initializeAlertHandlers()
	system.initializeEscalationPolicies()
	system.registerAlertHandlers()

	// Test error handling in sendToDirectHandlers
	ctx := context.Background()
	system.sendToDirectHandlers(ctx, alert)

	// Test system status and performance metrics
	systemStatus := system.getSystemStatus()
	perfMetrics := system.getPerformanceMetrics()

	t.Logf("System status: %s", systemStatus)
	t.Logf("Performance metrics: %+v", perfMetrics)

	// Test health check
	health := system.HealthCheck()
	if health == nil {
		t.Error("Health check should not be nil")
	}

	if running, ok := health["running"].(bool); ok && running {
		t.Error("System should not be running")
	}
}

func TestMonitoringSystemHealthCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	statsCollector := wireguard.NewStatisticsCollector(1 * time.Second)
	config := getDefaultMonitoringConfig()

	system, err := NewMonitoringSystem(statsCollector, config)
	if err != nil {
		t.Fatalf("Failed to create monitoring system: %v", err)
	}

	// Test health check functionality
	health := system.HealthCheck()
	if health == nil {
		t.Error("Health check should not return nil")
		return
	}

	// Verify expected health check fields
	if _, ok := health["status"]; !ok {
		t.Error("Health check should include status field")
	}

	if _, ok := health["uptime"]; !ok {
		t.Error("Health check should include uptime field")
	}

	t.Logf("Health check passed with status: %v", health)
}

func TestMonitoringConfiguration(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Test default configuration
	config := getDefaultMonitoringConfig()
	if config == nil {
		t.Error("Default config should not be nil")
	}

	if config.MonitoringInterval <= 0 {
		t.Error("Monitoring interval should be positive")
	}

	if config.WebSocketBufferSize <= 0 {
		t.Error("WebSocket buffer size should be positive")
	}

	if config.MaxEscalations <= 0 {
		t.Error("Max escalations should be positive")
	}

	// Test configuration validation
	if !config.EnableWebSocket && !config.EnableEscalation {
		t.Error("At least one monitoring feature should be enabled")
	}
}

func TestMonitoringUtilityFunctions(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Test getDefaultMonitoringConfig function
	config := getDefaultMonitoringConfig()
	if config == nil {
		t.Error("Default config should not be nil")
		return
	}

	// Verify reasonable defaults
	if config.MonitoringInterval <= 0 {
		t.Error("Default monitoring interval should be positive")
	}

	if config.HandshakeTimeout <= 0 {
		t.Error("Default handshake timeout should be positive")
	}

	if config.WebSocketBufferSize <= 0 {
		t.Error("Default WebSocket buffer size should be positive")
	}

	t.Logf("Default config: interval=%v, timeout=%v, buffer=%d",
		config.MonitoringInterval, config.HandshakeTimeout, config.WebSocketBufferSize)
}

// Benchmark tests
func BenchmarkAlertProcessing(b *testing.B) {
	if !isSystemEnvironmentReady() {
		b.Skipf("System environment not ready for benchmark tests")
		return
	}

	statsCollector := wireguard.NewStatisticsCollector(1 * time.Second)
	config := getDefaultMonitoringConfig()

	system, err := NewMonitoringSystem(statsCollector, config)
	if err != nil {
		b.Fatalf("Failed to create monitoring system: %v", err)
	}

	if err := system.Start(); err != nil {
		b.Fatalf("Failed to start monitoring system: %v", err)
	}
	defer system.Stop()

	alert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityWarning,
		InterfaceID: "wg0",
		PeerID:      "benchmark-peer",
		Message:     "Benchmark alert",
		Timestamp:   time.Now(),
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := system.ProcessAlert(alert); err != nil {
			b.Errorf("Failed to process alert: %v", err)
		}
	}
}

func BenchmarkWebSocketStreaming(b *testing.B) {
	streamer := NewWebSocketAlertStreamer(1000)
	ctx := context.Background()

	alert := &HandshakeAlert{
		Type:        AlertTypeHandshakeTimeout,
		Severity:    AlertSeverityInfo,
		InterfaceID: "wg0",
		PeerID:      "benchmark-peer",
		Message:     "WebSocket benchmark alert",
		Timestamp:   time.Now(),
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := streamer.HandleAlert(ctx, alert); err != nil {
			b.Errorf("Failed to handle alert: %v", err)
		}
	}
}

// TestAlertHandler is a test implementation of AlertHandler
type TestAlertHandler struct {
	alerts chan *HandshakeAlert
	called chan bool
}

func (t *TestAlertHandler) HandleAlert(ctx context.Context, alert *HandshakeAlert) error {
	if t.alerts != nil {
		select {
		case t.alerts <- alert:
		default:
		}
	}

	if t.called != nil {
		select {
		case t.called <- true:
		default:
		}
	}

	return nil
}

// isSystemEnvironmentReady checks if system environment is ready for tests
func isSystemEnvironmentReady() bool {
	// Check if we should skip system tests
	if skipSystemTests := context.TODO().Value("SKIP_SYSTEM_TESTS"); skipSystemTests != nil {
		return false
	}

	// In test environment, we'll assume system is ready unless explicitly skipped
	return true
}
