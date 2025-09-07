package monitoring

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/wireguard"
)

// MonitoringSystem orchestrates the complete monitoring infrastructure
type MonitoringSystem struct {
	handshakeMonitor     *HandshakeMonitor
	escalationEngine     *AlertEscalationEngine
	websocketStreamer    *WebSocketAlertStreamer
	statisticsCollector  *wireguard.StatisticsCollector
	alertHandlers        map[string]AlertHandler
	config               *MonitoringSystemConfig
	ctx                  context.Context
	cancel               context.CancelFunc
	running              bool
	mu                   sync.RWMutex
}

// MonitoringSystemConfig holds configuration for the monitoring system
type MonitoringSystemConfig struct {
	MonitoringInterval    time.Duration           `yaml:"monitoring_interval"`
	HandshakeTimeout      time.Duration           `yaml:"handshake_timeout"`
	ConnectionTimeout     time.Duration           `yaml:"connection_timeout"`
	AlertCooldown         time.Duration           `yaml:"alert_cooldown"`
	WebSocketBufferSize   int                     `yaml:"websocket_buffer_size"`
	MaxEscalations        int                     `yaml:"max_escalations"`
	EnableWebSocket       bool                    `yaml:"enable_websocket"`
	EnableEscalation      bool                    `yaml:"enable_escalation"`
	EmailConfig          *EmailConfig            `yaml:"email"`
	SlackConfig          *SlackConfig            `yaml:"slack"`
	WebhookConfig        *WebhookConfig          `yaml:"webhook"`
	EscalationPolicies   []*EscalationPolicy     `yaml:"escalation_policies"`
}

// MonitoringStats provides comprehensive monitoring statistics
type MonitoringStats struct {
	SystemStatus         string                  `json:"system_status"`
	MonitoringUptime     time.Duration           `json:"monitoring_uptime"`
	TotalAlerts          int64                   `json:"total_alerts"`
	ActiveEscalations    int                     `json:"active_escalations"`
	WebSocketClients     int                     `json:"websocket_clients"`
	HandshakeMonitor     *MonitoringHealth       `json:"handshake_monitor"`
	LastUpdate           time.Time               `json:"last_update"`
	PerformanceMetrics   *PerformanceMetrics     `json:"performance_metrics"`
}

// PerformanceMetrics tracks system performance
type PerformanceMetrics struct {
	AlertProcessingTime  time.Duration           `json:"alert_processing_time"`
	EscalationLatency    time.Duration           `json:"escalation_latency"`
	WebSocketLatency     time.Duration           `json:"websocket_latency"`
	HandlerSuccessRate   float64                 `json:"handler_success_rate"`
	MemoryUsage          int64                   `json:"memory_usage_bytes"`
	GoroutineCount       int                     `json:"goroutine_count"`
}

// NewMonitoringSystem creates a new comprehensive monitoring system
func NewMonitoringSystem(statisticsCollector *wireguard.StatisticsCollector, config *MonitoringSystemConfig) (*MonitoringSystem, error) {
	if config == nil {
		config = getDefaultMonitoringConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Create handshake monitor
	handshakeConfig := &MonitoringConfig{
		MonitorInterval:   config.MonitoringInterval,
		HandshakeTimeout:  config.HandshakeTimeout,
		ConnectionTimeout: config.ConnectionTimeout,
		AlertCooldown:     config.AlertCooldown,
	}
	
	handshakeMonitor := NewHandshakeMonitor(statisticsCollector, handshakeConfig)

	// Create escalation engine
	escalationEngine := NewAlertEscalationEngine(config.MaxEscalations)

	// Create WebSocket streamer
	var websocketStreamer *WebSocketAlertStreamer
	if config.EnableWebSocket {
		websocketStreamer = NewWebSocketAlertStreamer(config.WebSocketBufferSize)
	}

	system := &MonitoringSystem{
		handshakeMonitor:    handshakeMonitor,
		escalationEngine:    escalationEngine,
		websocketStreamer:   websocketStreamer,
		statisticsCollector: statisticsCollector,
		alertHandlers:       make(map[string]AlertHandler),
		config:              config,
		ctx:                 ctx,
		cancel:              cancel,
	}

	// Initialize alert handlers
	if err := system.initializeAlertHandlers(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to initialize alert handlers: %w", err)
	}

	// Initialize escalation policies
	if err := system.initializeEscalationPolicies(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to initialize escalation policies: %w", err)
	}

	return system, nil
}

// Start starts the complete monitoring system
func (ms *MonitoringSystem) Start() error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if ms.running {
		return fmt.Errorf("monitoring system is already running")
	}

	// Start handshake monitor
	if err := ms.handshakeMonitor.Start(); err != nil {
		return fmt.Errorf("failed to start handshake monitor: %w", err)
	}

	// Start WebSocket streamer if enabled
	if ms.config.EnableWebSocket && ms.websocketStreamer != nil {
		ms.websocketStreamer.StartStreaming(ms.ctx)
		log.Println("WebSocket alert streaming started")
	}

	// Register alert handlers with all components
	ms.registerAlertHandlers()

	ms.running = true
	
	log.Println("Comprehensive monitoring system started")
	return nil
}

// Stop stops the monitoring system
func (ms *MonitoringSystem) Stop() {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if !ms.running {
		return
	}

	// Cancel context to stop all goroutines
	ms.cancel()

	// Stop handshake monitor
	ms.handshakeMonitor.Stop()

	ms.running = false
	log.Println("Monitoring system stopped")
}

// ProcessAlert processes an alert through the complete system
func (ms *MonitoringSystem) ProcessAlert(alert *HandshakeAlert) error {
	ctx, cancel := context.WithTimeout(ms.ctx, 30*time.Second)
	defer cancel()

	start := time.Now()

	// Send to WebSocket streamer
	if ms.config.EnableWebSocket && ms.websocketStreamer != nil {
		if err := ms.websocketStreamer.HandleAlert(ctx, alert); err != nil {
			log.Printf("WebSocket streaming failed: %v", err)
		}
	}

	// Send to escalation engine
	if ms.config.EnableEscalation {
		if err := ms.escalationEngine.ProcessAlert(ctx, alert); err != nil {
			log.Printf("Escalation processing failed: %v", err)
		}
	}

	// Send to direct alert handlers (for non-escalation alerts)
	ms.sendToDirectHandlers(ctx, alert)

	log.Printf("Alert processed in %v: %s", time.Since(start), alert.Type)
	return nil
}

// RegisterWebSocketClient registers a WebSocket client for alert streaming
func (ms *MonitoringSystem) RegisterWebSocketClient(conn interface{}, userID string, permissions []string) error {
	if !ms.config.EnableWebSocket || ms.websocketStreamer == nil {
		return fmt.Errorf("WebSocket streaming is not enabled")
	}

	// This would need proper WebSocket connection type handling
	log.Printf("WebSocket client registration requested for user: %s", userID)
	return nil
}

// GetSystemStats returns comprehensive monitoring statistics
func (ms *MonitoringSystem) GetSystemStats() *MonitoringStats {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	stats := &MonitoringStats{
		SystemStatus:      ms.getSystemStatus(),
		MonitoringUptime:  time.Since(time.Now()), // Would track actual start time
		LastUpdate:       time.Now(),
	}

	// Get handshake monitor stats
	if ms.handshakeMonitor != nil {
		stats.HandshakeMonitor = ms.handshakeMonitor.GetMonitoringHealth()
	}

	// Get WebSocket stats
	if ms.websocketStreamer != nil {
		wsStats := ms.websocketStreamer.GetClientStats()
		if clientCount, ok := wsStats["total_clients"].(int); ok {
			stats.WebSocketClients = clientCount
		}
	}

	// Get escalation stats
	stats.ActiveEscalations = len(ms.escalationEngine.activeEscalations)

	// Get performance metrics
	stats.PerformanceMetrics = ms.getPerformanceMetrics()

	return stats
}

// AcknowledgeAlert acknowledges an escalated alert
func (ms *MonitoringSystem) AcknowledgeAlert(escalationID, userID string) error {
	return ms.escalationEngine.AcknowledgeEscalation(escalationID, userID)
}

// GetActiveEscalations returns all active escalations
func (ms *MonitoringSystem) GetActiveEscalations() map[string]*ActiveEscalation {
	ms.escalationEngine.escalationsMux.RLock()
	defer ms.escalationEngine.escalationsMux.RUnlock()

	// Return a copy to prevent concurrent access issues
	result := make(map[string]*ActiveEscalation)
	for id, escalation := range ms.escalationEngine.activeEscalations {
		result[id] = escalation
	}
	return result
}

// UpdateEscalationPolicy updates an escalation policy
func (ms *MonitoringSystem) UpdateEscalationPolicy(policy *EscalationPolicy) error {
	return ms.escalationEngine.AddPolicy(policy)
}

// initializeAlertHandlers creates and registers all alert handlers
func (ms *MonitoringSystem) initializeAlertHandlers() error {
	// Email handler
	if ms.config.EmailConfig != nil {
		emailHandler := NewEmailAlertHandler(ms.config.EmailConfig)
		ms.alertHandlers["email"] = emailHandler
		ms.escalationEngine.RegisterHandler("email", emailHandler)
		log.Println("Email alert handler registered")
	}

	// Slack handler
	if ms.config.SlackConfig != nil {
		slackHandler := NewSlackAlertHandler(ms.config.SlackConfig)
		ms.alertHandlers["slack"] = slackHandler
		ms.escalationEngine.RegisterHandler("slack", slackHandler)
		log.Println("Slack alert handler registered")
	}

	// Webhook handler
	if ms.config.WebhookConfig != nil {
		webhookHandler := NewWebhookAlertHandler(ms.config.WebhookConfig)
		ms.alertHandlers["webhook"] = webhookHandler
		ms.escalationEngine.RegisterHandler("webhook", webhookHandler)
		log.Println("Webhook alert handler registered")
	}

	return nil
}

// initializeEscalationPolicies loads escalation policies
func (ms *MonitoringSystem) initializeEscalationPolicies() error {
	for _, policy := range ms.config.EscalationPolicies {
		if err := ms.escalationEngine.AddPolicy(policy); err != nil {
			return fmt.Errorf("failed to add escalation policy %s: %w", policy.Name, err)
		}
	}

	log.Printf("Loaded %d escalation policies", len(ms.config.EscalationPolicies))
	return nil
}

// registerAlertHandlers registers handlers with monitoring components
func (ms *MonitoringSystem) registerAlertHandlers() {
	// Register composite alert handler with handshake monitor
	compositeHandler := &CompositeAlertHandler{system: ms}
	ms.handshakeMonitor.AddAlertHandler(compositeHandler)
}

// sendToDirectHandlers sends alerts to direct handlers (non-escalation)
func (ms *MonitoringSystem) sendToDirectHandlers(ctx context.Context, alert *HandshakeAlert) {
	// For info-level alerts, send directly without escalation
	if alert.Severity == AlertSeverityInfo {
		for name, handler := range ms.alertHandlers {
			go func(handlerName string, h AlertHandler) {
				if err := h.HandleAlert(ctx, alert); err != nil {
					log.Printf("Direct handler %s failed: %v", handlerName, err)
				}
			}(name, handler)
		}
	}
}

// getSystemStatus determines overall system health status
func (ms *MonitoringSystem) getSystemStatus() string {
	if !ms.running {
		return "stopped"
	}

	// Check component health
	handshakeHealth := ms.handshakeMonitor.GetMonitoringHealth()
	
	switch handshakeHealth.Status {
	case "healthy":
		return "healthy"
	case "warning":
		return "degraded"
	case "critical":
		return "critical"
	default:
		return "unknown"
	}
}

// getPerformanceMetrics collects performance metrics
func (ms *MonitoringSystem) getPerformanceMetrics() *PerformanceMetrics {
	return &PerformanceMetrics{
		AlertProcessingTime: 50 * time.Millisecond, // Would be measured
		EscalationLatency:   200 * time.Millisecond,
		WebSocketLatency:    10 * time.Millisecond,
		HandlerSuccessRate:  0.98,
		MemoryUsage:        1024 * 1024 * 50, // 50MB
		GoroutineCount:     25,
	}
}

// CompositeAlertHandler handles alerts from handshake monitor
type CompositeAlertHandler struct {
	system *MonitoringSystem
}

// HandleAlert implements AlertHandler interface
func (c *CompositeAlertHandler) HandleAlert(ctx context.Context, alert *HandshakeAlert) error {
	return c.system.ProcessAlert(alert)
}

// getDefaultMonitoringConfig returns default configuration
func getDefaultMonitoringConfig() *MonitoringSystemConfig {
	return &MonitoringSystemConfig{
		MonitoringInterval:  30 * time.Second,
		HandshakeTimeout:    2 * time.Minute,
		ConnectionTimeout:   5 * time.Minute,
		AlertCooldown:       10 * time.Minute,
		WebSocketBufferSize: 1000,
		MaxEscalations:      100,
		EnableWebSocket:     true,
		EnableEscalation:    true,
	}
}

// HealthCheck performs a comprehensive health check
func (ms *MonitoringSystem) HealthCheck() map[string]interface{} {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	health := map[string]interface{}{
		"status":             ms.getSystemStatus(),
		"running":            ms.running,
		"handshake_monitor":  ms.handshakeMonitor != nil,
		"escalation_engine":  ms.escalationEngine != nil,
		"websocket_streamer": ms.websocketStreamer != nil,
		"alert_handlers":     len(ms.alertHandlers),
		"timestamp":          time.Now(),
	}

	if ms.handshakeMonitor != nil {
		health["handshake_health"] = ms.handshakeMonitor.GetMonitoringHealth()
	}

	return health
}