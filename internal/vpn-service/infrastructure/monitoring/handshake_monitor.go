package monitoring

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/infrastructure/wireguard"
)

// HandshakeAlert represents different types of handshake alerts
type HandshakeAlert struct {
	Type        AlertType         `json:"type"`
	Severity    AlertSeverity     `json:"severity"`
	InterfaceID string            `json:"interface_id"`
	PeerID      string            `json:"peer_id"`
	Message     string            `json:"message"`
	Timestamp   time.Time         `json:"timestamp"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// AlertType represents the type of handshake alert
type AlertType string

const (
	AlertTypeHandshakeTimeout AlertType = "handshake_timeout"
	AlertTypeHandshakeFailed  AlertType = "handshake_failed"
	AlertTypePeerDisconnected AlertType = "peer_disconnected"
	AlertTypePeerReconnected  AlertType = "peer_reconnected"
	AlertTypeConnectionStale  AlertType = "connection_stale"
)

// AlertSeverity represents the severity level of alerts
type AlertSeverity string

const (
	AlertSeverityInfo     AlertSeverity = "info"
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityCritical AlertSeverity = "critical"
)

// HandshakeMonitor monitors WireGuard handshake status and generates alerts
type HandshakeMonitor struct {
	statisticsCollector *wireguard.StatisticsCollector
	alertHandlers       []AlertHandler
	monitorInterval     time.Duration
	handshakeTimeout    time.Duration
	connectionTimeout   time.Duration
	peerStates          map[string]*PeerState
	mu                  sync.RWMutex
	ctx                 context.Context
	cancel              context.CancelFunc
	running             bool
}

// PeerState tracks the connection state of individual peers
type PeerState struct {
	InterfaceID      string
	PeerID           string
	LastHandshake    time.Time
	LastSeen         time.Time
	ConnectionStatus string
	AlertsSent       map[AlertType]time.Time
	HandshakeCount   int64
	LastConnected    time.Time
	TotalDowntime    time.Duration
}

// AlertHandler defines interface for handling alerts
type AlertHandler interface {
	HandleAlert(ctx context.Context, alert *HandshakeAlert) error
}

// MonitoringConfig holds configuration for handshake monitoring
type MonitoringConfig struct {
	MonitorInterval   time.Duration
	HandshakeTimeout  time.Duration
	ConnectionTimeout time.Duration
	AlertCooldown     time.Duration
}

// NewHandshakeMonitor creates a new handshake monitor
func NewHandshakeMonitor(
	statisticsCollector *wireguard.StatisticsCollector,
	config *MonitoringConfig,
) *HandshakeMonitor {
	if config == nil {
		config = &MonitoringConfig{
			MonitorInterval:   30 * time.Second,
			HandshakeTimeout:  2 * time.Minute,
			ConnectionTimeout: 5 * time.Minute,
			AlertCooldown:     10 * time.Minute,
		}
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &HandshakeMonitor{
		statisticsCollector: statisticsCollector,
		alertHandlers:       make([]AlertHandler, 0),
		monitorInterval:     config.MonitorInterval,
		handshakeTimeout:    config.HandshakeTimeout,
		connectionTimeout:   config.ConnectionTimeout,
		peerStates:          make(map[string]*PeerState),
		ctx:                 ctx,
		cancel:              cancel,
	}
}

// AddAlertHandler adds an alert handler
func (hm *HandshakeMonitor) AddAlertHandler(handler AlertHandler) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.alertHandlers = append(hm.alertHandlers, handler)
}

// Start begins monitoring handshakes
func (hm *HandshakeMonitor) Start() error {
	hm.mu.Lock()
	if hm.running {
		hm.mu.Unlock()
		return fmt.Errorf("handshake monitor is already running")
	}
	hm.running = true
	hm.mu.Unlock()

	go hm.monitorLoop()
	log.Printf("Handshake monitor started with interval %v", hm.monitorInterval)
	return nil
}

// Stop stops the handshake monitor
func (hm *HandshakeMonitor) Stop() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	if !hm.running {
		return
	}

	hm.cancel()
	hm.running = false
	log.Println("Handshake monitor stopped")
}

// monitorLoop is the main monitoring loop
func (hm *HandshakeMonitor) monitorLoop() {
	ticker := time.NewTicker(hm.monitorInterval)
	defer ticker.Stop()

	for {
		select {
		case <-hm.ctx.Done():
			return
		case <-ticker.C:
			if err := hm.checkHandshakes(); err != nil {
				log.Printf("Error checking handshakes: %v", err)
			}
		}
	}
}

// checkHandshakes checks all interfaces and peers for handshake issues
func (hm *HandshakeMonitor) checkHandshakes() error {
	allStats, err := hm.statisticsCollector.CollectAllStatistics()
	if err != nil {
		return fmt.Errorf("failed to collect statistics: %w", err)
	}

	hm.mu.Lock()
	defer hm.mu.Unlock()

	now := time.Now()

	// Track which peers we've seen this round
	seenPeers := make(map[string]bool)

	for interfaceName, stats := range allStats {
		for _, peer := range stats.Peers {
			peerKey := hm.generatePeerKey(interfaceName, peer.PublicKey)
			seenPeers[peerKey] = true

			// Get or create peer state
			state := hm.getOrCreatePeerState(interfaceName, peer.PublicKey)

			// Update peer state
			hm.updatePeerState(state, &peer, now)

			// Check for alerts
			hm.checkPeerAlerts(state, now)
		}
	}

	// Check for disappeared peers
	hm.checkDisappearedPeers(seenPeers, now)

	return nil
}

// getOrCreatePeerState gets existing peer state or creates new one
func (hm *HandshakeMonitor) getOrCreatePeerState(interfaceID, peerID string) *PeerState {
	key := hm.generatePeerKey(interfaceID, peerID)

	if state, exists := hm.peerStates[key]; exists {
		return state
	}

	state := &PeerState{
		InterfaceID: interfaceID,
		PeerID:      peerID,
		AlertsSent:  make(map[AlertType]time.Time),
		LastSeen:    time.Now(),
	}

	hm.peerStates[key] = state
	return state
}

// updatePeerState updates peer state with new statistics
func (hm *HandshakeMonitor) updatePeerState(state *PeerState, peer *wireguard.PeerStatistics, now time.Time) {
	state.LastSeen = now
	state.ConnectionStatus = peer.ConnectionStatus

	// Update handshake information
	if !peer.LatestHandshake.IsZero() {
		if peer.LatestHandshake.After(state.LastHandshake) {
			// New handshake detected
			state.LastHandshake = peer.LatestHandshake
			state.HandshakeCount++

			// If peer was disconnected and now connected, track reconnection
			if state.ConnectionStatus == "connected" && state.LastConnected.Before(peer.LatestHandshake) {
				state.LastConnected = peer.LatestHandshake
			}
		}
	}
}

// checkPeerAlerts checks for alert conditions
func (hm *HandshakeMonitor) checkPeerAlerts(state *PeerState, now time.Time) {
	// Check handshake timeout
	if !state.LastHandshake.IsZero() {
		timeSinceHandshake := now.Sub(state.LastHandshake)

		if timeSinceHandshake > hm.connectionTimeout {
			hm.triggerAlert(state, AlertTypePeerDisconnected, AlertSeverityCritical,
				fmt.Sprintf("Peer has been disconnected for %v", timeSinceHandshake), now)
		} else if timeSinceHandshake > hm.handshakeTimeout {
			if state.ConnectionStatus == "stale" {
				hm.triggerAlert(state, AlertTypeConnectionStale, AlertSeverityWarning,
					fmt.Sprintf("Connection is stale, last handshake %v ago", timeSinceHandshake), now)
			} else {
				hm.triggerAlert(state, AlertTypeHandshakeTimeout, AlertSeverityWarning,
					fmt.Sprintf("No handshake for %v", timeSinceHandshake), now)
			}
		}
	}

	// Check for peer reconnection
	if state.ConnectionStatus == "connected" {
		if lastAlert, exists := state.AlertsSent[AlertTypePeerDisconnected]; exists {
			// If we previously sent a disconnect alert and peer is now connected
			if state.LastHandshake.After(lastAlert) {
				hm.triggerAlert(state, AlertTypePeerReconnected, AlertSeverityInfo,
					fmt.Sprintf("Peer reconnected after %v downtime", now.Sub(lastAlert)), now)

				// Clear disconnect alert
				delete(state.AlertsSent, AlertTypePeerDisconnected)
			}
		}
	}
}

// checkDisappearedPeers checks for peers that have disappeared from statistics
func (hm *HandshakeMonitor) checkDisappearedPeers(seenPeers map[string]bool, now time.Time) {
	for peerKey, state := range hm.peerStates {
		if !seenPeers[peerKey] {
			timeSinceLastSeen := now.Sub(state.LastSeen)
			if timeSinceLastSeen > hm.connectionTimeout {
				hm.triggerAlert(state, AlertTypePeerDisconnected, AlertSeverityCritical,
					fmt.Sprintf("Peer disappeared from statistics %v ago", timeSinceLastSeen), now)
			}
		}
	}
}

// triggerAlert creates and sends an alert if conditions are met
func (hm *HandshakeMonitor) triggerAlert(state *PeerState, alertType AlertType, severity AlertSeverity, message string, now time.Time) {
	// Check if we should send this alert (cooldown logic)
	if lastSent, exists := state.AlertsSent[alertType]; exists {
		cooldownPeriod := 10 * time.Minute // Default cooldown
		if now.Sub(lastSent) < cooldownPeriod {
			return // Still in cooldown period
		}
	}

	alert := &HandshakeAlert{
		Type:        alertType,
		Severity:    severity,
		InterfaceID: state.InterfaceID,
		PeerID:      state.PeerID,
		Message:     message,
		Timestamp:   now,
		Metadata: map[string]string{
			"last_handshake":    state.LastHandshake.Format(time.RFC3339),
			"connection_status": state.ConnectionStatus,
			"handshake_count":   fmt.Sprintf("%d", state.HandshakeCount),
		},
	}

	// Send alert to all handlers
	for _, handler := range hm.alertHandlers {
		if err := handler.HandleAlert(hm.ctx, alert); err != nil {
			log.Printf("Error handling alert: %v", err)
		}
	}

	// Record that we sent this alert
	state.AlertsSent[alertType] = now

	log.Printf("Alert triggered: %s - %s - %s", alert.Type, alert.Severity, alert.Message)
}

// generatePeerKey generates a unique key for peer identification
func (hm *HandshakeMonitor) generatePeerKey(interfaceID, peerID string) string {
	return fmt.Sprintf("%s:%s", interfaceID, peerID)
}

// GetPeerStates returns current peer states (for monitoring/debugging)
func (hm *HandshakeMonitor) GetPeerStates() map[string]*PeerState {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	states := make(map[string]*PeerState)
	for key, state := range hm.peerStates {
		states[key] = state
	}
	return states
}

// MonitoringHealth represents health information about the monitor
type MonitoringHealth struct {
	Status      entities.HealthStatus  `json:"status"`
	Score       int                    `json:"score"`
	LastChecked time.Time              `json:"last_checked"`
	Details     map[string]interface{} `json:"details"`
}

// GetMonitoringHealth returns health information about the monitor
func (hm *HandshakeMonitor) GetMonitoringHealth() *MonitoringHealth {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	totalPeers := len(hm.peerStates)
	connectedPeers := 0
	stalePeers := 0
	disconnectedPeers := 0

	for _, state := range hm.peerStates {
		switch state.ConnectionStatus {
		case "connected", "recently_connected":
			connectedPeers++
		case "stale":
			stalePeers++
		case "disconnected", "never_connected":
			disconnectedPeers++
		}
	}

	// Calculate health score
	score := 100
	if totalPeers > 0 {
		healthyRatio := float64(connectedPeers) / float64(totalPeers)
		score = int(healthyRatio * 100)

		// Penalize for stale connections
		if stalePeers > 0 {
			score -= (stalePeers * 10)
		}

		// Heavy penalty for disconnected peers
		if disconnectedPeers > 0 {
			score -= (disconnectedPeers * 20)
		}
	}

	if score < 0 {
		score = 0
	}

	var status entities.HealthStatus
	switch {
	case score >= 80:
		status = entities.HealthStatusHealthy
	case score >= 60:
		status = entities.HealthStatusWarning
	default:
		status = entities.HealthStatusCritical
	}

	return &MonitoringHealth{
		Status:      status,
		Score:       score,
		LastChecked: time.Now(),
		Details: map[string]interface{}{
			"total_peers":        totalPeers,
			"connected_peers":    connectedPeers,
			"stale_peers":        stalePeers,
			"disconnected_peers": disconnectedPeers,
			"monitor_running":    hm.running,
		},
	}
}
