package monitoring

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketAlertStreamer handles real-time alert broadcasting via WebSocket
type WebSocketAlertStreamer struct {
	clients          map[*websocket.Conn]*AlertClient
	clientsMux       sync.RWMutex
	alertBuffer      chan *HandshakeAlert
	bufferSize       int
	broadcastTimeout time.Duration
	pingInterval     time.Duration
	maxRetries       int
}

// AlertClient represents a WebSocket client subscribed to alerts
type AlertClient struct {
	conn             *websocket.Conn
	subscriptions    map[AlertType]bool
	severityFilter   AlertSeverity
	interfaceFilter  []string
	lastPingSent     time.Time
	lastPongReceived time.Time
	authenticated    bool
	userID           string
	permissions      []string
}

// AlertMessage represents an alert message sent to WebSocket clients
type AlertMessage struct {
	Type      string          `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Alert     *HandshakeAlert `json:"alert"`
	Metadata  *AlertMetadata  `json:"metadata,omitempty"`
}

// AlertMetadata provides additional context for alerts
type AlertMetadata struct {
	TotalAlerts     int                 `json:"total_alerts"`
	ActiveAlerts    int                 `json:"active_alerts"`
	AlertsLast24h   int                 `json:"alerts_last_24h"`
	InterfaceStatus map[string]string   `json:"interface_status"`
	TrendAnalysis   *AlertTrendAnalysis `json:"trend_analysis,omitempty"`
}

// AlertTrendAnalysis provides trend analysis for alerts
type AlertTrendAnalysis struct {
	Trend            string    `json:"trend"` // "increasing", "decreasing", "stable"
	PercentChange    float64   `json:"percent_change"`
	ComparisonPeriod string    `json:"comparison_period"`
	LastAnalyzed     time.Time `json:"last_analyzed"`
}

// AlertSubscription represents client subscription preferences
type AlertSubscription struct {
	Types      []AlertType     `json:"types"`
	Severities []AlertSeverity `json:"severities"`
	Interfaces []string        `json:"interfaces"`
}

// NewWebSocketAlertStreamer creates a new WebSocket alert streamer
func NewWebSocketAlertStreamer(bufferSize int) *WebSocketAlertStreamer {
	return &WebSocketAlertStreamer{
		clients:          make(map[*websocket.Conn]*AlertClient),
		alertBuffer:      make(chan *HandshakeAlert, bufferSize),
		bufferSize:       bufferSize,
		broadcastTimeout: 5 * time.Second,
		pingInterval:     30 * time.Second,
		maxRetries:       3,
	}
}

// HandleAlert implements AlertHandler interface for WebSocket streaming
func (w *WebSocketAlertStreamer) HandleAlert(ctx context.Context, alert *HandshakeAlert) error {
	select {
	case w.alertBuffer <- alert:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Buffer full, log warning and continue
		log.Printf("Alert buffer full, dropping alert: %s", alert.Type)
		return nil
	}
}

// StartStreaming starts the alert broadcasting loop
func (w *WebSocketAlertStreamer) StartStreaming(ctx context.Context) {
	go w.alertBroadcastLoop(ctx)
	go w.pingLoop(ctx)
	go w.cleanupLoop(ctx)
}

// alertBroadcastLoop processes alerts and broadcasts to clients
func (w *WebSocketAlertStreamer) alertBroadcastLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case alert := <-w.alertBuffer:
			w.broadcastAlert(alert)
		}
	}
}

// broadcastAlert broadcasts an alert to all eligible clients
func (w *WebSocketAlertStreamer) broadcastAlert(alert *HandshakeAlert) {
	w.clientsMux.RLock()
	eligibleClients := w.getEligibleClients(alert)
	w.clientsMux.RUnlock()

	if len(eligibleClients) == 0 {
		return
	}

	metadata := w.generateAlertMetadata()
	message := &AlertMessage{
		Type:      "alert",
		Timestamp: time.Now(),
		Alert:     alert,
		Metadata:  metadata,
	}

	for _, client := range eligibleClients {
		go w.sendMessageToClient(client, message)
	}
}

// getEligibleClients returns clients that should receive this alert
func (w *WebSocketAlertStreamer) getEligibleClients(alert *HandshakeAlert) []*AlertClient {
	var eligible []*AlertClient

	for _, client := range w.clients {
		if !client.authenticated {
			continue
		}

		if !w.clientMatchesAlert(client, alert) {
			continue
		}

		eligible = append(eligible, client)
	}

	return eligible
}

// clientMatchesAlert checks if a client should receive this alert
func (w *WebSocketAlertStreamer) clientMatchesAlert(client *AlertClient, alert *HandshakeAlert) bool {
	// Check alert type subscription
	if len(client.subscriptions) > 0 {
		if !client.subscriptions[alert.Type] {
			return false
		}
	}

	// Check severity filter
	if client.severityFilter != "" {
		if !w.severityMatches(client.severityFilter, alert.Severity) {
			return false
		}
	}

	// Check interface filter
	if len(client.interfaceFilter) > 0 {
		if !w.interfaceMatches(client.interfaceFilter, alert.InterfaceID) {
			return false
		}
	}

	return true
}

// severityMatches checks if alert severity matches client filter
func (w *WebSocketAlertStreamer) severityMatches(filter AlertSeverity, alertSeverity AlertSeverity) bool {
	// Implementation of severity hierarchy matching
	switch filter {
	case AlertSeverityCritical:
		return alertSeverity == AlertSeverityCritical
	case AlertSeverityWarning:
		return alertSeverity == AlertSeverityWarning || alertSeverity == AlertSeverityCritical
	case AlertSeverityInfo:
		return true // Info level receives all
	default:
		return true
	}
}

// interfaceMatches checks if alert interface matches client filter
func (w *WebSocketAlertStreamer) interfaceMatches(filter []string, interfaceID string) bool {
	for _, filterInterface := range filter {
		if filterInterface == interfaceID || filterInterface == "*" {
			return true
		}
	}
	return false
}

// sendMessageToClient sends a message to a specific client with retry logic
func (w *WebSocketAlertStreamer) sendMessageToClient(client *AlertClient, message *AlertMessage) {
	for attempt := 0; attempt < w.maxRetries; attempt++ {
		err := client.conn.WriteJSON(message)

		if err == nil {
			return
		}

		log.Printf("Failed to send alert to client (attempt %d): %v", attempt+1, err)

		if attempt < w.maxRetries-1 {
			time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
		}
	}

	// Client is unresponsive, mark for cleanup
	w.markClientForCleanup(client.conn)
}

// generateAlertMetadata generates metadata for alert context
func (w *WebSocketAlertStreamer) generateAlertMetadata() *AlertMetadata {
	// This would integrate with your statistics system
	return &AlertMetadata{
		TotalAlerts:     w.getTotalAlertsCount(),
		ActiveAlerts:    w.getActiveAlertsCount(),
		AlertsLast24h:   w.getAlertsLast24h(),
		InterfaceStatus: w.getInterfaceStatusMap(),
		TrendAnalysis:   w.getAlertTrendAnalysis(),
	}
}

// RegisterClient registers a new WebSocket client for alert streaming
func (w *WebSocketAlertStreamer) RegisterClient(conn *websocket.Conn, userID string, permissions []string) *AlertClient {
	client := &AlertClient{
		conn:             conn,
		subscriptions:    make(map[AlertType]bool),
		lastPingSent:     time.Now(),
		lastPongReceived: time.Now(),
		authenticated:    true, // Assume pre-authenticated
		userID:           userID,
		permissions:      permissions,
	}

	w.clientsMux.Lock()
	w.clients[conn] = client
	w.clientsMux.Unlock()

	// Set up pong handler
	conn.SetPongHandler(func(appData string) error {
		client.lastPongReceived = time.Now()
		return nil
	})

	log.Printf("Registered alert client: %s", userID)
	return client
}

// UnregisterClient removes a WebSocket client
func (w *WebSocketAlertStreamer) UnregisterClient(conn *websocket.Conn) {
	w.clientsMux.Lock()
	if client, exists := w.clients[conn]; exists {
		delete(w.clients, conn)
		log.Printf("Unregistered alert client: %s", client.userID)
	}
	w.clientsMux.Unlock()

	_ = conn.Close()
}

// UpdateClientSubscription updates a client's alert subscriptions
func (w *WebSocketAlertStreamer) UpdateClientSubscription(conn *websocket.Conn, subscription *AlertSubscription) error {
	w.clientsMux.Lock()
	defer w.clientsMux.Unlock()

	client, exists := w.clients[conn]
	if !exists {
		return fmt.Errorf("client not found")
	}

	// Update subscriptions
	client.subscriptions = make(map[AlertType]bool)
	for _, alertType := range subscription.Types {
		client.subscriptions[alertType] = true
	}

	// Update filters
	if len(subscription.Severities) > 0 {
		client.severityFilter = subscription.Severities[0] // Use first severity as filter
	}

	client.interfaceFilter = subscription.Interfaces

	log.Printf("Updated subscriptions for client: %s", client.userID)
	return nil
}

// pingLoop sends periodic ping messages to maintain connections
func (w *WebSocketAlertStreamer) pingLoop(ctx context.Context) {
	ticker := time.NewTicker(w.pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.pingAllClients()
		}
	}
}

// pingAllClients sends ping to all connected clients
func (w *WebSocketAlertStreamer) pingAllClients() {
	w.clientsMux.RLock()
	clients := make([]*AlertClient, 0, len(w.clients))
	for _, client := range w.clients {
		clients = append(clients, client)
	}
	w.clientsMux.RUnlock()

	for _, client := range clients {
		if time.Since(client.lastPongReceived) > 2*w.pingInterval {
			log.Printf("Client unresponsive, closing connection: %s", client.userID)
			w.markClientForCleanup(client.conn)
			continue
		}

		if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
			log.Printf("Failed to ping client %s: %v", client.userID, err)
			w.markClientForCleanup(client.conn)
		} else {
			client.lastPingSent = time.Now()
		}
	}
}

// cleanupLoop periodically cleans up dead connections
func (w *WebSocketAlertStreamer) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.cleanupDeadConnections()
		}
	}
}

// cleanupDeadConnections removes dead connections
func (w *WebSocketAlertStreamer) cleanupDeadConnections() {
	w.clientsMux.Lock()
	defer w.clientsMux.Unlock()

	var toRemove []*websocket.Conn

	for conn, client := range w.clients {
		if time.Since(client.lastPongReceived) > 3*w.pingInterval {
			toRemove = append(toRemove, conn)
		}
	}

	for _, conn := range toRemove {
		if client := w.clients[conn]; client != nil {
			log.Printf("Cleaning up dead connection: %s", client.userID)
		}
		delete(w.clients, conn)
		_ = conn.Close()
	}
}

// markClientForCleanup marks a client connection for cleanup
func (w *WebSocketAlertStreamer) markClientForCleanup(conn *websocket.Conn) {
	// Implementation would mark client for next cleanup cycle
	log.Printf("Marking client for cleanup")
}

// GetClientStats returns statistics about connected clients
func (w *WebSocketAlertStreamer) GetClientStats() map[string]interface{} {
	w.clientsMux.RLock()
	defer w.clientsMux.RUnlock()

	stats := map[string]interface{}{
		"total_clients":         len(w.clients),
		"active_clients":        w.countAuthenticatedClients(), // active = authenticated
		"authenticated_clients": w.countAuthenticatedClients(),
		"total_alerts_sent":     w.getTotalAlertsCount(),
		"buffer_usage":          len(w.alertBuffer),
		"buffer_capacity":       w.bufferSize,
	}

	return stats
}

// Helper methods for metadata generation (would integrate with actual systems)
func (w *WebSocketAlertStreamer) getTotalAlertsCount() int  { return 0 }
func (w *WebSocketAlertStreamer) getActiveAlertsCount() int { return 0 }
func (w *WebSocketAlertStreamer) getAlertsLast24h() int     { return 0 }
func (w *WebSocketAlertStreamer) getInterfaceStatusMap() map[string]string {
	return make(map[string]string)
}
func (w *WebSocketAlertStreamer) getAlertTrendAnalysis() *AlertTrendAnalysis { return nil }

// countAuthenticatedClients counts authenticated clients
func (w *WebSocketAlertStreamer) countAuthenticatedClients() int {
	count := 0
	for _, client := range w.clients {
		if client.authenticated {
			count++
		}
	}
	return count
}
