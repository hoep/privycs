package main

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HealthMonitorConfig holds configuration for health monitoring
type HealthMonitorConfig struct {
	// VPN metrics monitoring
	VPNMetricsCheckInterval  time.Duration // How often to check for stale metrics
	VPNMetricsStaleThreshold time.Duration // How long before metrics are considered stale
	// VPNMetricsFailureCount is how many checks in a row must find a site's
	// metrics stale before it is reported (one check every
	// VPNMetricsCheckInterval).
	VPNMetricsFailureCount int

	// Site connection quality (latency and packet loss each site measures to
	// the gateway); reported when it stays above the threshold.
	VPNHighLatencyMs     float64
	VPNPacketLossPercent float64

	// Agent monitoring
	AgentCheckInterval  time.Duration // How often to check agent connectivity
	AgentStaleThreshold time.Duration // How long before agent is considered disconnected

	// Certificate monitoring
	CertCheckInterval time.Duration // How often to check certificate expiry
	CertWarningDays   int           // Days before expiry to start warning
	CertCriticalDays  int           // Days before expiry from which the alert is critical

	// Resource monitoring (per site); warning and critical levels in percent.
	ResourceCheckInterval   time.Duration // How often to check CPU/memory/disk and connection quality
	CPUWarningThreshold     float64
	CPUCriticalThreshold    float64
	MemoryWarningThreshold  float64
	MemoryCriticalThreshold float64
	DiskWarningThreshold    float64
	DiskCriticalThreshold   float64

	// MinSeverity: system alerts below it are not sent ("info", "warning",
	// "critical"). Applied by the dispatcher.
	MinSeverity string
}

// DefaultHealthMonitorConfig returns sensible default configuration
func DefaultHealthMonitorConfig() HealthMonitorConfig {
	return HealthMonitorConfig{
		VPNMetricsCheckInterval:  30 * time.Second,
		VPNMetricsStaleThreshold: 180 * time.Second, // 3 minutes
		VPNMetricsFailureCount:   1,
		VPNHighLatencyMs:         200,
		VPNPacketLossPercent:     10,

		AgentCheckInterval:  30 * time.Second,
		AgentStaleThreshold: 180 * time.Second, // 3 minutes - tolerates multiple missed heartbeats

		CertCheckInterval: 1 * time.Hour,
		CertWarningDays:   30,
		CertCriticalDays:  7,

		ResourceCheckInterval:   60 * time.Second,
		CPUWarningThreshold:     90.0,
		CPUCriticalThreshold:    95.0,
		MemoryWarningThreshold:  90.0,
		MemoryCriticalThreshold: 95.0,
		DiskWarningThreshold:    85.0,
		DiskCriticalThreshold:   95.0,

		MinSeverity: "info",
	}
}

// HealthMonitor monitors system health and triggers notifications
type HealthMonitor struct {
	getDB      func() *sql.DB
	dispatcher *NotificationDispatcher
	config     HealthMonitorConfig

	// Threshold service for user-configurable thresholds
	thresholdService *NotificationThresholdService
	flappingDetector *FlappingDetector

	// Track last seen times for agents and metrics
	agentLastSeen   map[string]time.Time // agentID -> last seen time
	metricsLastSeen map[string]time.Time // agentID -> last metrics time
	agentHostnames  map[string]string    // agentID -> hostname
	alertedAgents   map[string]bool      // agentID -> already alerted
	alertedMetrics  map[string]bool      // agentID -> already alerted for metrics
	alertedCerts    map[string]bool      // domain -> already alerted
	staleChecks     map[string]int       // agentID -> stale metrics checks in a row

	// Site CPU/memory/disk and connection quality (notification_health_sites.go).
	siteSource func() []siteHealthSample
	siteHealth siteHealthTracker

	mutex sync.RWMutex

	shutdown chan struct{}
	wg       sync.WaitGroup
}

// NewHealthMonitor creates a new health monitor
func NewHealthMonitor(
	getDB func() *sql.DB,
	dispatcher *NotificationDispatcher,
	config HealthMonitorConfig,
) *HealthMonitor {
	return &HealthMonitor{
		getDB:           getDB,
		dispatcher:      dispatcher,
		config:          config,
		agentLastSeen:   make(map[string]time.Time),
		metricsLastSeen: make(map[string]time.Time),
		agentHostnames:  make(map[string]string),
		alertedAgents:   make(map[string]bool),
		alertedMetrics:  make(map[string]bool),
		alertedCerts:    make(map[string]bool),
		staleChecks:     make(map[string]int),
		shutdown:        make(chan struct{}),
	}
}

// Start begins health monitoring
func (h *HealthMonitor) Start() {
	h.wg.Add(4)
	go h.monitorAgentConnectivity()
	go h.monitorVPNMetrics()
	go h.monitorCertificates()
	go h.monitorSiteHealth()
	logger.Info("[INFO] Health monitor started")
}

// Stop gracefully shuts down health monitoring
func (h *HealthMonitor) Stop() {
	close(h.shutdown)
	h.wg.Wait()
	logger.Info("[INFO] Health monitor stopped")
}

// SetThresholdService sets the threshold service for user-configurable thresholds
func (h *HealthMonitor) SetThresholdService(thresholdService *NotificationThresholdService, flappingDetector *FlappingDetector) {
	h.thresholdService = thresholdService
	h.flappingDetector = flappingDetector
	logger.Info("[INFO] Health monitor configured with threshold service")
}

// getEffectiveConfig returns the configuration in effect: the system-wide
// notification thresholds, or the defaults while they cannot be read.
func (h *HealthMonitor) getEffectiveConfig(ctx context.Context) HealthMonitorConfig {
	if h.thresholdService == nil {
		return h.config
	}
	thresholds, err := h.thresholdService.SystemThresholds(ctx)
	if err != nil {
		return h.config
	}
	return thresholds.ToHealthMonitorConfig()
}

// UpdateAgentLastSeen updates the last seen time for an agent
func (h *HealthMonitor) UpdateAgentLastSeen(agentID, hostname string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	wasAlerted := h.alertedAgents[agentID]
	h.agentLastSeen[agentID] = time.Now()
	h.agentHostnames[agentID] = hostname

	// If agent was previously alerted as disconnected, send reconnection notice
	if wasAlerted {
		h.alertedAgents[agentID] = false
		// Use hostname for display, fallback to agentID if empty
		displayName := hostname
		if displayName == "" {
			displayName = agentID
		}
		logger.Info("Agent reconnected: %s", displayName)

		// Check flapping detector before dispatching reconnect notification
		if h.shouldSuppressFlapping(agentID, "agent", string(EventAgentConnected)) {
			logger.Info("Agent reconnect notification suppressed (flapping): %s", displayName)
			return
		}

		go h.dispatcher.Dispatch(NotificationEvent{
			Type:     EventAgentConnected,
			Severity: SeveritySuccess,
			Category: CategoryServerStatus,
			Title:    "Agent Reconnected: " + displayName,
			Message:  "The agent '" + displayName + "' has reconnected to the gateway.",
			Source:   displayName,
			SourceID: agentID,
			Metadata: map[string]interface{}{
				"agent_id": agentID,
				"hostname": displayName,
			},
			NotifyAll: true,
		})
	}
}

// UpdateMetricsLastSeen updates the last metrics received time for an agent
func (h *HealthMonitor) UpdateMetricsLastSeen(agentID, hostname string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	wasAlerted := h.alertedMetrics[agentID]
	h.metricsLastSeen[agentID] = time.Now()
	h.agentHostnames[agentID] = hostname

	// If agent was previously alerted for stale metrics, clear alert
	if wasAlerted {
		h.alertedMetrics[agentID] = false
		logger.Info("VPN metrics resumed for agent %s (%s)", agentID, hostname)
	}
}

// monitorAgentConnectivity checks for disconnected agents
func (h *HealthMonitor) monitorAgentConnectivity() {
	defer h.wg.Done()

	ticker := time.NewTicker(h.config.AgentCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-h.shutdown:
			return
		case <-ticker.C:
			h.checkAgentConnectivity()
		}
	}
}

// checkAgentConnectivity checks all known agents for connectivity
func (h *HealthMonitor) checkAgentConnectivity() {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	now := time.Now()
	ctx := context.Background()

	// Get effective config with user thresholds
	config := h.getEffectiveConfig(ctx)

	for agentID, lastSeen := range h.agentLastSeen {
		hostname := h.agentHostnames[agentID]
		if hostname == "" {
			hostname = agentID
		}

		// Check if agent is stale using configurable threshold
		if now.Sub(lastSeen) > config.AgentStaleThreshold {
			// Only alert if not already alerted
			if !h.alertedAgents[agentID] {
				h.alertedAgents[agentID] = true
				// Use hostname for display, fallback to agentID if empty
				displayName := hostname
				if displayName == "" {
					displayName = agentID
				}
				logger.Warning("Agent disconnected: %s, last seen: %s (threshold: %v)",
					displayName, lastSeen.Format(time.RFC3339), config.AgentStaleThreshold)

				// Check flapping detector before dispatching disconnect notification
				if h.shouldSuppressFlapping(agentID, "agent", string(EventAgentDisconnected)) {
					logger.Info("Agent disconnect notification suppressed (flapping): %s", displayName)
					continue
				}

				go h.dispatcher.Dispatch(CreateAgentDisconnectedEvent(agentID, displayName))
			}
		}
	}
}

// monitorVPNMetrics checks for stale VPN metrics
func (h *HealthMonitor) monitorVPNMetrics() {
	defer h.wg.Done()

	ticker := time.NewTicker(h.config.VPNMetricsCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-h.shutdown:
			return
		case <-ticker.C:
			h.checkVPNMetrics()
		}
	}
}

// checkVPNMetrics checks all agents for stale VPN metrics
func (h *HealthMonitor) checkVPNMetrics() {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	now := time.Now()
	ctx := context.Background()

	// Get effective config with user thresholds
	config := h.getEffectiveConfig(ctx)

	for agentID, lastSeen := range h.metricsLastSeen {
		hostname := h.agentHostnames[agentID]
		if hostname == "" {
			hostname = agentID
		}

		// Only check metrics if agent itself is connected
		if agentLastSeen, exists := h.agentLastSeen[agentID]; exists {
			if now.Sub(agentLastSeen) <= config.AgentStaleThreshold {
				// Agent is connected, check metrics using configurable threshold
				if now.Sub(lastSeen) <= config.VPNMetricsStaleThreshold {
					h.staleChecks[agentID] = 0
				} else {
					// Reported once it was stale for the configured number
					// of checks in a row.
					h.staleChecks[agentID]++
					if h.staleChecks[agentID] >= max(config.VPNMetricsFailureCount, 1) && !h.alertedMetrics[agentID] {
						h.alertedMetrics[agentID] = true
						logger.Warning("VPN metrics stale for agent: %s, last metrics: %s (threshold: %v)",
							hostname, lastSeen.Format(time.RFC3339), config.VPNMetricsStaleThreshold)

						go h.dispatcher.Dispatch(CreateVPNMetricsStoppedEvent(agentID, hostname, lastSeen))
					}
				}
			}
		}
	}
}

// monitorCertificates checks for expiring SSL certificates
func (h *HealthMonitor) monitorCertificates() {
	defer h.wg.Done()

	// Initial check
	h.checkCertificates()

	// The interval is a setting: read it again before every wait.
	for {
		interval := h.getEffectiveConfig(context.Background()).CertCheckInterval
		if interval <= 0 {
			interval = h.config.CertCheckInterval
		}
		timer := time.NewTimer(interval)
		select {
		case <-h.shutdown:
			timer.Stop()
			return
		case <-timer.C:
			h.checkCertificates()
		}
	}
}

// checkCertificates checks all SSL certificates for expiry
func (h *HealthMonitor) checkCertificates() {
	db := h.getDB()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Refresh what is actually installed before judging it. Until 2026-09-25 this
	// check read ssl_configurations.updated_at as the expiry date, because nothing
	// recorded a real one -- so it compared the moment a config row was last edited
	// against the warning window. recordCertificateInventory reads the certificates
	// from disk into ssl_certificates, and ListActiveCertsRows now returns that.
	recordCertificateInventory(db)

	rows, err := repository.NewSSLHealthSQL(db).ListActiveCertsRows(ctx)
	if err != nil {
		logger.Error("Failed to query SSL certificates: %v", err)
		return
	}
	defer rows.Close()

	cfg := h.getEffectiveConfig(ctx)
	now := time.Now()
	warningThreshold := now.AddDate(0, 0, cfg.CertWarningDays)

	for rows.Next() {
		var domain string
		var expiryDate time.Time

		if err := rows.Scan(&domain, &expiryDate); err != nil {
			logger.Warning("Failed to scan certificate row: %v", err)
			continue
		}

		// Check if certificate is expiring within warning threshold
		if expiryDate.Before(warningThreshold) {
			daysUntilExpiry := int(expiryDate.Sub(now).Hours() / 24)

			// One alert per stage (expiring, critical, expired): crossing
			// into the next stage alerts again.
			stage := certificateExpiryStage(daysUntilExpiry, expiryDate.Before(now), cfg.CertCriticalDays)
			h.mutex.Lock()
			alertKey := domain + "-" + expiryDate.Format("2006-01-02") + "-" + stage
			alreadyAlerted := h.alertedCerts[alertKey]
			h.mutex.Unlock()

			if !alreadyAlerted {
				h.mutex.Lock()
				h.alertedCerts[alertKey] = true
				h.mutex.Unlock()

				logger.Warning("SSL certificate expiring: %s in %d days", domain, daysUntilExpiry)
				go h.dispatcher.Dispatch(CreateCertificateExpiryEvent(domain, daysUntilExpiry, expiryDate, cfg.CertCriticalDays))
			}
		}
	}
}

// certificateExpiryStage names the alert stage of a certificate: "expired",
// "critical" (within criticalDays) or "warning".
func certificateExpiryStage(daysUntilExpiry int, expired bool, criticalDays int) string {
	switch {
	case expired:
		return "expired"
	case daysUntilExpiry <= criticalDays:
		return "critical"
	default:
		return "warning"
	}
}

// shouldSuppressFlapping checks the flapping detector and returns true if the notification should be suppressed.
// This method must be called WITHOUT holding h.mutex (it acquires its own lock internally via DB calls).
func (h *HealthMonitor) shouldSuppressFlapping(sourceID, sourceType, eventType string) bool {
	if h.flappingDetector == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get admin user ID for threshold lookup
	db := h.getDB()
	adminUserID, err := repository.NewUserSQL(db).GetOldestAdminID(ctx)
	if err != nil {
		// No admin user found or DB error - don't suppress
		return false
	}

	suppressed, reason, err := h.flappingDetector.RecordStateChange(ctx, adminUserID, sourceID, sourceType, eventType)
	if err != nil {
		logger.Warning("Flapping detector error for %s/%s: %v", sourceType, sourceID, err)
		return false
	}

	if suppressed {
		logger.Info("Notification suppressed by flapping detector: source=%s type=%s reason=%s", sourceID, eventType, reason)
	}

	return suppressed
}

// RecordSecurityEvent records and dispatches a security event
func (h *HealthMonitor) RecordSecurityEvent(eventType NotificationEventType, title, message, sourceIP, userID string) {
	event := CreateSecurityEvent(eventType, title, message, sourceIP, userID)
	h.dispatcher.Dispatch(event)
}

// RecordBruteForceAttempt records a brute force login attempt
func (h *HealthMonitor) RecordBruteForceAttempt(sourceIP string, failedAttempts int, username string) {
	title := "Brute Force Attack Detected"
	message := fmt.Sprintf("Multiple failed login attempts detected from IP %s. %d failed attempts for user '%s'. The IP has been temporarily blocked.", sourceIP, failedAttempts, username)

	h.RecordSecurityEvent(EventSecurityBruteForce, title, message, sourceIP, "")
}

// RecordNewDeviceLogin records a login from a new device
func (h *HealthMonitor) RecordNewDeviceLogin(userID, email, deviceInfo, sourceIP, location string) {
	title := "New Device Login"
	message := fmt.Sprintf("A new device login was detected for account '%s'. Device: %s, IP: %s, Location: %s. If this wasn't you, please secure your account immediately.", email, deviceInfo, sourceIP, location)

	h.RecordSecurityEvent(EventSecurityNewDevice, title, message, sourceIP, userID)
}

// RecordSuspiciousIPAccess records access from a suspicious IP
func (h *HealthMonitor) RecordSuspiciousIPAccess(sourceIP, reason, userID string) {
	title := "Suspicious IP Access"
	message := fmt.Sprintf("Access attempt from suspicious IP address %s. Reason: %s", sourceIP, reason)

	h.RecordSecurityEvent(EventSecuritySuspiciousIP, title, message, sourceIP, userID)
}

// RecordPasswordChange records a password change
func (h *HealthMonitor) RecordPasswordChange(userID, email, sourceIP string) {
	title := "Password Changed"
	message := fmt.Sprintf("The password for account '%s' was changed from IP %s. If this wasn't you, please contact support immediately.", email, sourceIP)

	event := NotificationEvent{
		Type:     EventSecurityPasswordChanged,
		Severity: SeverityInfo,
		Category: CategorySecurityAlerts,
		Title:    title,
		Message:  message,
		Source:   sourceIP,
		SourceID: userID,
		UserID:   userID,
		Metadata: map[string]interface{}{
			"email":     email,
			"source_ip": sourceIP,
		},
		NotifyAll: false, // Only notify the affected user
	}

	h.dispatcher.Dispatch(event)
}

// RecordMFAChange records an MFA configuration change
func (h *HealthMonitor) RecordMFAChange(userID, email, sourceIP string, enabled bool) {
	action := "enabled"
	if !enabled {
		action = "disabled"
	}

	title := "Two-Factor Authentication " + action
	message := fmt.Sprintf("Two-factor authentication was %s for account '%s' from IP %s.", action, email, sourceIP)

	event := NotificationEvent{
		Type:     EventSecurityMFAChanged,
		Severity: SeverityInfo,
		Category: CategorySecurityAlerts,
		Title:    title,
		Message:  message,
		Source:   sourceIP,
		SourceID: userID,
		UserID:   userID,
		Metadata: map[string]interface{}{
			"email":     email,
			"source_ip": sourceIP,
			"enabled":   enabled,
		},
		NotifyAll: false,
	}

	h.dispatcher.Dispatch(event)
}
