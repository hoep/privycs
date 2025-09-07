package monitoring

import (
	"context"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/wireguard"
)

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

func TestAlertEscalationEngine(t *testing.T) {
	// Create escalation engine
	engine := NewAlertEscalationEngine(10)

	// Create test policy
	policy := &EscalationPolicy{
		ID:   "test-policy",
		Name: "Test Policy",
		Conditions: &EscalationConditions{
			MinSeverity: AlertSeverityWarning,
			AlertTypes:  []AlertType{AlertTypePeerDisconnected},
		},
		Levels: []*EscalationLevel{
			{
				Level:    0,
				Name:     "Level 1",
				Delay:    0,
				Handlers: []string{"test-handler"},
			},
		},
		Enabled: true,
	}

	// Add policy
	if err := engine.AddPolicy(policy); err != nil {
		t.Fatalf("Failed to add escalation policy: %v", err)
	}

	// Register test handler
	handlerCalled := make(chan bool, 1)
	testHandler := &TestAlertHandler{
		called: handlerCalled,
	}
	engine.RegisterHandler("test-handler", testHandler)

	// Create test alert
	alert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityWarning,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Test escalation alert",
		Timestamp:   time.Now(),
	}

	// Process alert
	ctx := context.Background()
	if err := engine.ProcessAlert(ctx, alert); err != nil {
		t.Errorf("Failed to process alert: %v", err)
	}

	// Wait for handler to be called
	select {
	case <-handlerCalled:
		t.Log("Escalation handler called successfully")
	case <-time.After(2 * time.Second):
		t.Error("Escalation handler was not called")
	}
}

func TestWebSocketAlertStreamer(t *testing.T) {
	// Create WebSocket alert streamer
	streamer := NewWebSocketAlertStreamer(100)

	// Start streaming
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	streamer.StartStreaming(ctx)

	// Test alert handling
	alert := &HandshakeAlert{
		Type:        AlertTypeHandshakeTimeout,
		Severity:    AlertSeverityInfo,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "WebSocket test alert",
		Timestamp:   time.Now(),
	}

	// Handle alert
	if err := streamer.HandleAlert(ctx, alert); err != nil {
		t.Errorf("Failed to handle alert: %v", err)
	}

	// Get client stats
	stats := streamer.GetClientStats()
	if stats == nil {
		t.Error("Client stats should not be nil")
	}

	if totalClients, ok := stats["total_clients"].(int); !ok || totalClients < 0 {
		t.Error("Total clients should be a non-negative integer")
	}
}

func TestAlertHandlers(t *testing.T) {
	// Test email handler creation (without actual sending)
	emailConfig := &EmailConfig{
		SMTPHost:    "localhost",
		SMTPPort:    587,
		Username:    "test",
		Password:    "test",
		FromAddress: "test@example.com",
		ToAddresses: []string{"recipient@example.com"},
		Subject:     "Test Alert",
	}

	emailHandler := NewEmailAlertHandler(emailConfig)
	if emailHandler == nil {
		t.Error("Email handler should not be nil")
	}

	// Test Slack handler creation
	slackConfig := &SlackConfig{
		WebhookURL: "https://hooks.slack.com/test",
		Channel:    "#alerts",
		Username:   "AlertBot",
	}

	slackHandler := NewSlackAlertHandler(slackConfig)
	if slackHandler == nil {
		t.Error("Slack handler should not be nil")
	}

	// Test webhook handler creation
	webhookConfig := &WebhookConfig{
		URL:    "https://example.com/webhook",
		Method: "POST",
	}

	webhookHandler := NewWebhookAlertHandler(webhookConfig)
	if webhookHandler == nil {
		t.Error("Webhook handler should not be nil")
	}

	// Test alert formatting
	testAlert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityCritical,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Handler test alert",
		Timestamp:   time.Now(),
	}

	// Test email formatting
	body := emailHandler.formatEmailBody(testAlert)
	if len(body) == 0 {
		t.Error("Email body should not be empty")
	}

	// Test Slack payload building
	payload := slackHandler.buildSlackPayload(testAlert)
	if payload == nil {
		t.Error("Slack payload should not be nil")
	}

	if attachments, ok := payload["attachments"].([]map[string]interface{}); !ok || len(attachments) == 0 {
		t.Error("Slack payload should have attachments")
	}
}

func TestMonitoringConfiguration(t *testing.T) {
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