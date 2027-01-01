package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// NotificationEventType defines the type of notification event
type NotificationEventType string

const (
	// Infrastructure events
	EventAgentDisconnected      NotificationEventType = "agent_disconnected"
	EventAgentConnected         NotificationEventType = "agent_connected"
	EventGatewayHealthWarning   NotificationEventType = "gateway_health_warning"
	EventGatewayHealthCritical  NotificationEventType = "gateway_health_critical"
	EventAgentAWGCapabilityLost NotificationEventType = "agent_awg_capability_lost"

	// VPN events
	EventVPNMetricsStopped  NotificationEventType = "vpn_metrics_stopped"
	EventVPNInterfaceDown   NotificationEventType = "vpn_interface_down"
	EventVPNInterfaceUp     NotificationEventType = "vpn_interface_up"
	EventVPNHighLatency     NotificationEventType = "vpn_high_latency"
	EventVPNHandshakeFailed NotificationEventType = "vpn_handshake_failed"
	EventPeerDisconnected   NotificationEventType = "peer_disconnected"
	EventPeerConnected      NotificationEventType = "peer_connected"

	// Security events
	EventSecurityBruteForce      NotificationEventType = "security_brute_force"
	EventSecurityNewDevice       NotificationEventType = "security_new_device"
	EventSecurityPasswordChanged NotificationEventType = "security_password_changed"
	EventSecurityMFAChanged      NotificationEventType = "security_mfa_changed"
	EventSecuritySuspiciousIP    NotificationEventType = "security_suspicious_ip"
	// EventSecurityUserRegistered fires when someone self-registers, through
	// the public registration form or through OAuth. Both paths create the
	// account INACTIVE and refuse the login until an admin activates it, so
	// this is not a breach -- but without it the only way to learn that a
	// stranger created an account is to happen to look at /users.
	EventSecurityUserRegistered NotificationEventType = "security_user_registered"

	// Certificate events
	EventCertificateExpiringSoon NotificationEventType = "certificate_expiring_soon"
	EventCertificateExpired      NotificationEventType = "certificate_expired"

	// System events
	EventDatabaseConnectionLost NotificationEventType = "database_connection_lost"
	EventHighCPUUsage           NotificationEventType = "high_cpu_usage"
	EventHighMemoryUsage        NotificationEventType = "high_memory_usage"
	EventDiskSpaceLow           NotificationEventType = "disk_space_low"

	// All-clears of the site health alerts, and packet loss on a site's
	// connection to the gateway (notification_health_sites.go).
	EventHighCPUUsageResolved    NotificationEventType = "high_cpu_usage_resolved"
	EventHighMemoryUsageResolved NotificationEventType = "high_memory_usage_resolved"
	EventDiskSpaceResolved       NotificationEventType = "disk_space_resolved"
	EventVPNHighLatencyResolved  NotificationEventType = "vpn_high_latency_resolved"
	EventVPNPacketLoss           NotificationEventType = "vpn_packet_loss"
	EventVPNPacketLossResolved   NotificationEventType = "vpn_packet_loss_resolved"
	EventVPNMetricsResumed       NotificationEventType = "vpn_metrics_resumed"
)

// NotificationSeverity is an alias for AlertSeverity for compatibility
// Using the existing AlertSeverity type from alerts_repository.go
type NotificationSeverity = AlertSeverity

// NotificationCategory groups event types
type NotificationCategory string

const (
	CategorySecurityAlerts    NotificationCategory = "security_alerts"
	CategoryServerStatus      NotificationCategory = "server_status"
	CategoryVPNChanges        NotificationCategory = "vpn_changes"
	CategoryPeerStatus        NotificationCategory = "peer_status"
	CategoryMaintenance       NotificationCategory = "maintenance"
	CategoryHealthAlerts      NotificationCategory = "health_alerts"
	CategoryCertificateExpiry NotificationCategory = "certificate_expiry"
)

// NotificationEvent represents an event that should trigger notifications
type NotificationEvent struct {
	ID        string                 `json:"id"`
	Type      NotificationEventType  `json:"type"`
	Severity  NotificationSeverity   `json:"severity"`
	Category  NotificationCategory   `json:"category"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Source    string                 `json:"source"`    // e.g., agent hostname, interface name
	SourceID  string                 `json:"source_id"` // e.g., agent ID, interface ID
	Metadata  map[string]interface{} `json:"metadata"`
	Timestamp time.Time              `json:"timestamp"`
	UserID    string                 `json:"user_id,omitempty"` // If event is user-specific
	NotifyAll bool                   `json:"notify_all"`        // If true, notify all admins
	// Escalated is set when the dispatch policy raised the severity because
	// the alert recurred. An escalated Critical still honours a category the
	// user switched off; only an event that is Critical by itself bypasses it.
	Escalated bool `json:"escalated,omitempty"`

	// details replaces the event fields in the details table of an e-mail.
	details []notificationDetailRow

	// reader is the user the event is written for, set just before sending.
	reader *notificationReader
}

// accountNotice reports whether the event concerns one user's own account.
// Everything else is a system alert, sent to the admins.
func (e NotificationEvent) accountNotice() bool {
	return e.UserID != "" && !e.NotifyAll
}

// NotificationDispatcher handles routing events to notification channels
type NotificationDispatcher struct {
	getDB           func() *sql.DB
	pushoverService *PushoverService
	emailService    *EmailService
	telegramService *TelegramService
	webhookService  *WebhookService
	agentKeyManager *AgentKeyManager

	// Event channel for async processing
	eventChan chan NotificationEvent

	// Cooldown tracking to prevent notification spam
	cooldowns        map[string]time.Time
	cooldownTypes    map[string]string // event type that set each cooldown
	cooldownRanks    map[string]int    // severity rank of the notification that set it
	cooldownMutex    sync.RWMutex
	cooldownDuration time.Duration

	// Which channels received a "down" alert, so its recovery follows it
	alarms alarmDeliveries

	// System-wide thresholds: cooldowns, minimum severity, escalation
	policy dispatchPolicy

	// Shutdown
	shutdown chan struct{}
	wg       sync.WaitGroup
}

// NewNotificationDispatcher creates a new notification dispatcher
func NewNotificationDispatcher(
	getDB func() *sql.DB,
	pushoverService *PushoverService,
	emailService *EmailService,
	telegramService *TelegramService,
	webhookService *WebhookService,
	agentKeyManager *AgentKeyManager,
) *NotificationDispatcher {
	return &NotificationDispatcher{
		getDB:            getDB,
		pushoverService:  pushoverService,
		emailService:     emailService,
		telegramService:  telegramService,
		webhookService:   webhookService,
		agentKeyManager:  agentKeyManager,
		eventChan:        make(chan NotificationEvent, 100),
		cooldowns:        make(map[string]time.Time),
		cooldownDuration: 5 * time.Minute,
		shutdown:         make(chan struct{}),
	}
}

// Start begins processing notification events
func (d *NotificationDispatcher) Start() {
	d.wg.Add(2)
	go d.processEvents()
	go d.runEmailDigests()
	logger.Info("[INFO] Notification dispatcher started")
}

// Stop gracefully shuts down the dispatcher
func (d *NotificationDispatcher) Stop() {
	close(d.shutdown)
	d.wg.Wait()
	logger.Info("[INFO] Notification dispatcher stopped")
}

// Dispatch sends an event to be processed
func (d *NotificationDispatcher) Dispatch(event NotificationEvent) {
	if d == nil {
		return
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	if event.ID == "" {
		event.ID = fmt.Sprintf("%s-%d", event.Type, time.Now().UnixNano())
	}

	select {
	case d.eventChan <- event:
		logger.Debug("Dispatched notification event: %s (%s)", event.Type, event.Severity)
	default:
		logger.Warning("Notification event channel full, dropping event: %s", event.Type)
	}
}

// processEvents handles events from the channel
func (d *NotificationDispatcher) processEvents() {
	defer d.wg.Done()

	for {
		select {
		case <-d.shutdown:
			return
		case event := <-d.eventChan:
			d.handleEvent(event)
		}
	}
}

// handleEvent processes a single notification event
func (d *NotificationDispatcher) handleEvent(event NotificationEvent) {
	// Check cooldown to prevent spam
	// For agent connect/disconnect pairs, use a unified cooldown key so that
	// a disconnect followed by a quick reconnect (or vice versa) shares the
	// same cooldown window, preventing rapid notification pairs.
	cooldownKey := d.getCooldownKey(event)
	settings := d.policy.current()
	// Counted before the cooldown, so recurring throttled alerts escalate.
	event = d.policy.escalate(settings, event, cooldownKey, time.Now())
	if d.isInCooldownFor(cooldownKey, string(event.Type)) && !d.isWorseThanSent(cooldownKey, event) {
		logger.Debug("Event %s in cooldown, skipping notification", cooldownKey)
		return
	}
	if !d.policy.allows(settings, event, cooldownKey) {
		logger.Debug("Event %s below the minimum severity, not sent", cooldownKey)
		return
	}

	// Log the event
	d.logNotificationEvent(event)

	// Get users to notify
	users, err := d.getUsersToNotify(event)
	if err != nil {
		logger.Error("Failed to get users for notification: %v", err)
		return
	}

	// Send notifications to each user based on their preferences
	for _, user := range users {
		d.notifyUser(user, event)
	}
	// The recovery went to everyone the alarm reached; the pair is closed.
	if isPairedRecoveryEvent(event.Type) {
		d.alarms.clear(cooldownKey)
	}

	// Set cooldown
	d.setCooldownFor(cooldownKey, string(event.Type), d.policy.cooldownFor(settings, string(event.Type), d.cooldownDurationFor(string(event.Type))))
	d.noteSentSeverity(cooldownKey, event)
}

// UserNotificationPrefs holds a user's notification preferences
type UserNotificationPrefs struct {
	UserID          string
	Email           string
	PushoverEnabled bool
	EmailEnabled    bool
	EmailFrequency  string // "immediate", or how often the digest is sent
	TelegramEnabled bool
	WebhookEnabled  bool
	Categories      map[string]bool // Which categories they want notifications for
	Reader          notificationReader
}

// getUsersToNotify determines which users should receive the notification
func (d *NotificationDispatcher) getUsersToNotify(event NotificationEvent) ([]UserNotificationPrefs, error) {
	db := d.getDB()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var users []UserNotificationPrefs

	// If event is user-specific, only notify that user
	if event.accountNotice() {
		user, err := d.getUserPrefs(ctx, db, event.UserID)
		if err != nil {
			return nil, err
		}
		if user != nil {
			users = append(users, *user)
		}
		return users, nil
	}

	// Get all admin users for system-wide notifications
	rows, err := repository.NewNotificationDispatcherSQL(db).ListAdminNotificationPrefsRows(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		user, err := scanUserNotificationPrefs(rows)
		if err != nil {
			logger.Error("Failed to read the notification settings of an admin: %v", err)
			continue
		}
		users = append(users, *user)
	}
	return users, rows.Err()
}

// scanUserNotificationPrefs reads one row of the notification settings.
func scanUserNotificationPrefs(row interface{ Scan(...interface{}) error }) (*UserNotificationPrefs, error) {
	var user UserNotificationPrefs
	var pushover, email, telegram, webhook []byte
	if err := row.Scan(&user.UserID, &user.Email, &user.PushoverEnabled, &pushover, &email,
		&user.TelegramEnabled, &telegram, &user.WebhookEnabled, &webhook,
		&user.Reader.language, &user.Reader.timezone, &user.Reader.dateFormat, &user.Reader.timeFormat); err != nil {
		return nil, err
	}
	user.Categories = make(map[string]bool)
	for channel, raw := range map[string][]byte{"pushover": pushover, "email": email, "telegram": telegram, "webhook": webhook} {
		var prefs map[string]interface{}
		if err := json.Unmarshal(raw, &prefs); err != nil {
			continue
		}
		for k, v := range prefs {
			if enabled, ok := v.(bool); ok {
				user.Categories[channel+"_"+k] = enabled
			}
		}
		if channel == "email" {
			user.EmailFrequency, _ = prefs["frequency"].(string)
			user.EmailEnabled = user.EmailFrequency != "" && user.EmailFrequency != "never"
		}
	}
	return &user, nil
}

// getUserPrefs gets notification preferences for a specific user
func (d *NotificationDispatcher) getUserPrefs(ctx context.Context, db *sql.DB, userID string) (*UserNotificationPrefs, error) {
	user, err := scanUserNotificationPrefs(repository.NewNotificationDispatcherSQL(db).GetUserNotificationPrefsRow(ctx, userID))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

// channelTestResult is the outcome of a test notification on one channel.
type channelTestResult struct {
	Channel string `json:"channel"`
	Error   string `json:"error,omitempty"`
}

// SendTestNotificationToUser delivers a sample notification to a single user's
// enabled channels through the real render pipeline. It does NOT broadcast to
// other users -- used by the manual "test notification" endpoint. Returns what
// happened on every channel.
func (d *NotificationDispatcher) SendTestNotificationToUser(userID string) ([]channelTestResult, error) {
	db := d.getDB()
	if db == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	prefs, err := d.getUserPrefs(context.Background(), db, userID)
	if err != nil {
		return nil, err
	}
	if prefs == nil {
		return nil, fmt.Errorf("no notification preferences found for user")
	}
	event := NotificationEvent{
		ID:        fmt.Sprintf("test_%d", time.Now().UnixNano()),
		Type:      NotificationEventType("test"),
		Severity:  NotificationSeverity("info"),
		Category:  NotificationCategory("test"),
		Title:     "Test notification",
		Message:   "This is a test notification. If you can read this, your notification channel is configured correctly.",
		Source:    "Privycs",
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{"trigger": "manual test"},
		reader:    &prefs.Reader,
	}
	var results []channelTestResult
	try := func(enabled bool, channel, label string, send func() error) {
		if !enabled {
			return
		}
		result := channelTestResult{Channel: label}
		if err := d.deliver(channel, userID, event, send); err != nil {
			result.Error = deliveryErrorText(err)
		}
		results = append(results, result)
	}
	try(prefs.PushoverEnabled, channelPushover, "Pushover", func() error { return d.deliverPushover(userID, event) })
	try(prefs.EmailEnabled && prefs.Email != "", channelEmail, "E-mail", func() error { return d.deliverEmail(*prefs, event) })
	try(prefs.TelegramEnabled, channelTelegram, "Telegram", func() error { return d.deliverTelegram(userID, event) })
	try(prefs.WebhookEnabled, channelWebhook, "Webhook", func() error { return d.deliverWebhook(userID, event) })
	if len(results) == 0 {
		return nil, fmt.Errorf("user has no enabled notification channels")
	}
	return results, nil
}

// notifyUser sends notifications to a specific user based on their preferences
func (d *NotificationDispatcher) notifyUser(user UserNotificationPrefs, event NotificationEvent) {
	event.reader = &user.Reader
	// Each channel: category enabled, Critical (always sent), or the
	// recovery of an alarm that channel received (wantsChannel).
	if user.PushoverEnabled && d.wantsChannel(user, event, "pushover") {
		d.sendPushoverNotification(user.UserID, event)
		d.noteDelivery(user, event, "pushover")
	}

	if user.EmailEnabled && user.Email != "" && d.wantsChannel(user, event, "email") && !d.inDigest(user, event) {
		d.sendEmailNotification(user, event)
		d.noteDelivery(user, event, "email")
	}

	if user.TelegramEnabled && d.wantsChannel(user, event, "telegram") {
		d.sendTelegramNotification(user.UserID, event)
		d.noteDelivery(user, event, "telegram")
	}

	if user.WebhookEnabled && d.wantsChannel(user, event, "webhook") {
		d.sendWebhookNotification(user.UserID, event)
		d.noteDelivery(user, event, "webhook")
	}
}

// sendPushoverNotification sends a notification via Pushover
func (d *NotificationDispatcher) sendPushoverNotification(userID string, event NotificationEvent) {
	_ = d.deliver(channelPushover, userID, event, func() error { return d.deliverPushover(userID, event) })
}

func (d *NotificationDispatcher) deliverPushover(userID string, event NotificationEvent) error {
	if d.pushoverService == nil {
		return errors.New("the Pushover service is not available")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	event = event.translated()
	priority, sound := pushoverPriorityAndSound(event.Severity)
	dashboardURL := getDashboardBaseURL()

	msg := &PushoverMessage{
		Title:    fmt.Sprintf("[%s] %s", event.reader.severity(event.Severity), event.Title),
		Message:  renderPushoverMessageHTML(event, dashboardURL),
		Priority: priority,
		Sound:    sound,
		HTML:     1,
	}
	if dashboardURL != "" {
		msg.URL = dashboardURL
		msg.URLTitle = event.reader.t("Open dashboard")
	}

	return d.pushoverService.SendNotification(ctx, userID, msg)
}

// sendEmailNotification sends a notification via Email
func (d *NotificationDispatcher) sendEmailNotification(user UserNotificationPrefs, event NotificationEvent) {
	_ = d.deliver(channelEmail, user.UserID, event, func() error { return d.deliverEmail(user, event) })
}

func (d *NotificationDispatcher) deliverEmail(user UserNotificationPrefs, event NotificationEvent) error {
	if d.emailService == nil {
		return errors.New("the e-mail service is not available")
	}

	// Build branded email content using the design-system renderer.
	event = event.translated()
	subject := fmt.Sprintf("[%s] %s", event.reader.severity(event.Severity), event.Title)
	dashboardURL := getDashboardBaseURL()
	htmlBody := renderNotificationEmailHTML(event, dashboardURL)
	textBody := renderNotificationEmailText(event, dashboardURL)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Deliver immediately as multipart/alternative (HTML + plain-text fallback)
	// via the SMTP send path, which the queue table is not separately drained by.
	email := &EmailQueueItem{
		ToEmail:     user.Email,
		Subject:     subject,
		HTMLContent: htmlBody,
		TextContent: textBody,
		Priority:    d.getEmailPriority(event.Severity),
		SendAfter:   time.Now(),
		Status:      "sending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return NewEmailBusinessLogic(d.emailService).SendEmailImmediately(ctx, email)
}

// getSeverityColor returns a color for the severity level
func (d *NotificationDispatcher) getSeverityColor(severity NotificationSeverity) string {
	switch severity {
	case SeverityInfo:
		return "#2196F3" // Blue
	case SeverityWarning:
		return "#FF9800" // Orange
	case SeverityCritical:
		return "#F44336" // Red
	default:
		return "#9E9E9E" // Grey
	}
}

// getEmailPriority maps severity to email priority (1-10)
func (d *NotificationDispatcher) getEmailPriority(severity NotificationSeverity) int {
	switch severity {
	case SeverityCritical:
		return 1 // Highest
	case SeverityWarning:
		return 5 // Medium
	default:
		return 8 // Low
	}
}

// logNotificationEvent logs the event to the database
func (d *NotificationDispatcher) logNotificationEvent(event NotificationEvent) {
	db := d.getDB()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if event.accountNotice() {
		// Kept out of the digests, which go to other people.
		marked := map[string]interface{}{"account_notice": true}
		for k, v := range event.Metadata {
			marked[k] = v
		}
		event.Metadata = marked
	}
	metadata, _ := json.Marshal(event.Metadata)

	// Every row in system_alerts_history needs an identity: acknowledge and resolve
	// both key on alert_id, and a NULL there broke the read path entirely. The
	// format follows the existing convention in that table, <source>_<nanotime>.
	alertID := fmt.Sprintf("notification_%s_%d", event.Type, event.Timestamp.UnixNano())

	err := repository.NewNotificationDispatcherSQL(db).InsertSystemAlertHistory(ctx,
		alertID, event.Type, event.Severity, event.Category, event.Title, event.Message,
		metadata, event.Timestamp)

	if err != nil {
		logger.Warning("Failed to log notification event: %v", err)
	}
}

// getCooldownKey returns the cooldown key for an event.
// Paired events (agent connected/disconnected, VPN interface up/down) share
// a unified key so that rapid state oscillations are suppressed together.
func (d *NotificationDispatcher) getCooldownKey(event NotificationEvent) string {
	switch event.Type {
	case EventAgentDisconnected, EventAgentConnected:
		return fmt.Sprintf("agent_status:%s", event.SourceID)
	case EventPeerDisconnected, EventPeerConnected:
		// Same rationale as agent_status: a flapping peer oscillates
		// disconnect<->connect, so both halves must share ONE cooldown slot
		// (keyed on the peer public key) or the pair defeats the throttle.
		return fmt.Sprintf("peer_status:%s", event.SourceID)
	case EventVPNInterfaceDown, EventVPNInterfaceUp:
		return fmt.Sprintf("vpn_interface_status:%s", event.SourceID)
	case EventVPNMetricsStopped, EventVPNMetricsResumed:
		return "vpn_metrics:" + event.SourceID
	case EventHighCPUUsage, EventHighCPUUsageResolved:
		return "site_cpu:" + event.SourceID
	case EventHighMemoryUsage, EventHighMemoryUsageResolved:
		return "site_memory:" + event.SourceID
	case EventDiskSpaceLow, EventDiskSpaceResolved:
		return "site_disk:" + event.SourceID
	case EventVPNHighLatency, EventVPNHighLatencyResolved:
		return "site_latency:" + event.SourceID
	case EventVPNPacketLoss, EventVPNPacketLossResolved:
		return "site_packet_loss:" + event.SourceID
	case "overlay_routing_not_applied":
		// A persistently-failing routing command (e.g. a down interface's subnet that
		// cannot be mirrored) recurs every reconcile cycle across MANY peers. The
		// SourceID is per-peer, so keying on it gave every peer its own cooldown slot
		// and the 5-minute throttle never engaged -- one Critical email per peer per
		// cycle flooded admin inboxes (93 in ~10 min observed). Collapse to one key per
		// agent so the cooldown actually throttles; the email still names the agent and
		// the metadata carries the per-peer detail.
		if agentID, ok := event.Metadata["agent_id"].(string); ok && agentID != "" {
			return "overlay_routing_not_applied:" + agentID
		}
		return fmt.Sprintf("%s:%s", event.Type, event.SourceID)
	default:
		return fmt.Sprintf("%s:%s", event.Type, event.SourceID)
	}
}

// isInCooldown checks if an event type is in cooldown period
func (d *NotificationDispatcher) isInCooldown(key string) bool {
	d.cooldownMutex.RLock()
	defer d.cooldownMutex.RUnlock()

	if until, exists := d.cooldowns[key]; exists {
		return time.Now().Before(until)
	}
	return false
}

// isInCooldownFor reports whether an event is throttled. Paired events share
// one key (agent down/up, peer, VPN interface), and the cooldown only holds back
// a REPEAT of the state that set it: a change of state against the last
// delivered notification always goes out. Holding back the change made a site
// that recovered within five minutes of its "disconnected" alert stay down for
// every recipient, and an outage shortly after a recovery go unreported. Rapid
// oscillation is suppressed upstream by the flapping detector.
func (d *NotificationDispatcher) isInCooldownFor(key, eventType string) bool {
	d.cooldownMutex.RLock()
	defer d.cooldownMutex.RUnlock()

	until, exists := d.cooldowns[key]
	if !exists || !time.Now().Before(until) {
		return false
	}
	if last, ok := d.cooldownTypes[key]; ok && last != eventType {
		return false
	}
	return true
}

// isWorseThanSent reports whether the event is more severe than the one that
// set the cooldown: a disk going from 85% to 95% within the cooldown of the
// warning was never reported as critical. A severity raised by the repetition
// itself does not count, or the cooldown would end after a few repeats.
func (d *NotificationDispatcher) isWorseThanSent(key string, event NotificationEvent) bool {
	d.cooldownMutex.RLock()
	defer d.cooldownMutex.RUnlock()
	sent, known := d.cooldownRanks[key]
	return known && !event.Escalated && severityRank(event.Severity) > sent
}

// noteSentSeverity remembers the severity that was sent for key.
func (d *NotificationDispatcher) noteSentSeverity(key string, event NotificationEvent) {
	d.cooldownMutex.Lock()
	defer d.cooldownMutex.Unlock()
	if d.cooldownRanks == nil {
		d.cooldownRanks = make(map[string]int)
	}
	d.cooldownRanks[key] = severityRank(event.Severity)
}

// setCooldown sets a cooldown for an event key, using a per-type duration.
func (d *NotificationDispatcher) setCooldown(key, eventType string) {
	d.setCooldownFor(key, eventType, d.cooldownDurationFor(eventType))
}

// setCooldownFor throttles key for duration.
func (d *NotificationDispatcher) setCooldownFor(key, eventType string, duration time.Duration) {
	d.cooldownMutex.Lock()
	defer d.cooldownMutex.Unlock()
	d.cooldowns[key] = time.Now().Add(duration)
	if d.cooldownTypes == nil {
		d.cooldownTypes = make(map[string]string)
	}
	d.cooldownTypes[key] = eventType
}

// cooldownDurationFor returns the throttle window for an event type. Most events use
// the default 5-minute window. overlay_routing_not_applied is emitted by a PERIODIC
// reconcile loop, so a standing environmental failure on an agent (a down interface,
// a missing /etc/iptables dir, an ip6tables quirk) recurs every cycle; at 5 minutes,
// several failing agents still produce roughly a mail a minute. A one-hour window
// turns that into at most one alert per agent per hour -- the condition stays
// visible, but it no longer floods. A genuinely new, operator-initiated routing
// failure still alerts on its first occurrence.
func (d *NotificationDispatcher) cooldownDurationFor(eventType string) time.Duration {
	switch eventType {
	case "overlay_routing_not_applied":
		return time.Hour
	default:
		return d.cooldownDuration
	}
}

// Helper functions to create common notification events

// CreateAgentDisconnectedEvent creates an agent disconnection event
func CreateAgentDisconnectedEvent(agentID, hostname string) NotificationEvent {
	return NotificationEvent{
		Type:     EventAgentDisconnected,
		Severity: SeverityCritical,
		Category: CategoryServerStatus,
		Title:    fmt.Sprintf("Agent Disconnected: %s", hostname),
		Message:  fmt.Sprintf("The agent '%s' has disconnected from the gateway and is no longer reporting metrics.", hostname),
		Source:   hostname,
		SourceID: agentID,
		Metadata: map[string]interface{}{
			"agent_id": agentID,
			"hostname": hostname,
		},
		NotifyAll: true,
	}
}

// CreatePeerDisconnectedEvent builds the notification for a WireGuard/AmneziaWG
// peer going offline. Severity is Warning (a single peer, not a whole agent);
// SourceID is the peer public key so the flapping detector tracks per-peer state.
func CreatePeerDisconnectedEvent(agentID, interfaceName, peerName, peerPublicKey string) NotificationEvent {
	label := peerName
	if label == "" {
		label = shortKey(peerPublicKey)
	}
	return NotificationEvent{
		Type:     EventPeerDisconnected,
		Severity: SeverityWarning,
		Category: CategoryPeerStatus,
		Title:    fmt.Sprintf("Peer Disconnected: %s", label),
		Message:  fmt.Sprintf("Peer '%s' on %s (agent %s) has gone offline.", label, interfaceName, agentID),
		Source:   interfaceName,
		SourceID: peerPublicKey,
		Metadata: map[string]interface{}{
			"agent_id":        agentID,
			"interface_name":  interfaceName,
			"peer_name":       peerName,
			"peer_public_key": peerPublicKey,
		},
		NotifyAll: true,
	}
}

// CreatePeerConnectedEvent builds the recovery notification for a peer coming
// back online. Recovery uses SeveritySuccess (not Info) per the notification
// severity convention.
func CreatePeerConnectedEvent(agentID, interfaceName, peerName, peerPublicKey string) NotificationEvent {
	label := peerName
	if label == "" {
		label = shortKey(peerPublicKey)
	}
	return NotificationEvent{
		Type:     EventPeerConnected,
		Severity: SeveritySuccess,
		Category: CategoryPeerStatus,
		Title:    fmt.Sprintf("Peer Connected: %s", label),
		Message:  fmt.Sprintf("Peer '%s' on %s (agent %s) is online.", label, interfaceName, agentID),
		Source:   interfaceName,
		SourceID: peerPublicKey,
		Metadata: map[string]interface{}{
			"agent_id":        agentID,
			"interface_name":  interfaceName,
			"peer_name":       peerName,
			"peer_public_key": peerPublicKey,
		},
		NotifyAll: true,
	}
}

// CreateAWGCapabilityLostEvent creates an event for an agent that still owns
// AmneziaWG (obfuscation-enabled) interfaces but has just reported that it can
// no longer run AmneziaWG (awg_capable transitioned true -> false, e.g. the
// kernel module was unloaded or the awg/awg-quick tools left PATH). Those
// interfaces will fail to (re)deploy until AmneziaWG is restored on the host.
// SourceID is the agent ID so the cooldown key is per-agent (auth fires on
// every reconnect; the DB true->false transition is the anti-spam guard).
func CreateAWGCapabilityLostEvent(agentID string, ifaceCount int) NotificationEvent {
	return NotificationEvent{
		Type:     EventAgentAWGCapabilityLost,
		Severity: SeverityWarning,
		Category: CategoryHealthAlerts,
		Title:    fmt.Sprintf("AmneziaWG Capability Lost: %s", agentID),
		Message:  fmt.Sprintf("Agent '%s' can no longer run AmneziaWG (kernel module or awg tools missing) but still owns %d obfuscation-enabled interface(s). These interfaces will fail to deploy until AmneziaWG is restored on the host.", agentID, ifaceCount),
		Source:   agentID,
		SourceID: agentID,
		Metadata: map[string]interface{}{
			"agent_id":            agentID,
			"awg_interface_count": ifaceCount,
		},
		NotifyAll: true,
	}
}

// CreateVPNMetricsStoppedEvent creates a VPN metrics stopped event
func CreateVPNMetricsStoppedEvent(agentID, hostname string, lastSeen time.Time) NotificationEvent {
	return NotificationEvent{
		Type:     EventVPNMetricsStopped,
		Severity: SeverityWarning,
		Category: CategoryHealthAlerts,
		Title:    fmt.Sprintf("No Metrics: %s", hostname),
		Message:  fmt.Sprintf("The site '%s' is connected but has sent no metrics since %s. Its values in the dashboard are out of date.", hostname, lastSeen.Format(time.RFC1123)),
		Source:   hostname,
		SourceID: agentID,
		Metadata: map[string]interface{}{
			"agent_id":  agentID,
			"hostname":  hostname,
			"last_seen": lastSeen,
		},
		NotifyAll: true,
	}
}

// CreateVPNMetricsResumedEvent is the all-clear of CreateVPNMetricsStoppedEvent.
func CreateVPNMetricsResumedEvent(agentID, hostname string) NotificationEvent {
	return NotificationEvent{
		Type:      EventVPNMetricsResumed,
		Severity:  SeveritySuccess,
		Category:  CategoryHealthAlerts,
		Title:     fmt.Sprintf("Metrics Resumed: %s", hostname),
		Message:   fmt.Sprintf("The site '%s' sends metrics again.", hostname),
		Source:    hostname,
		SourceID:  agentID,
		Metadata:  map[string]interface{}{"agent_id": agentID, "hostname": hostname},
		NotifyAll: true,
	}
}

// CreateCertificateExpiryEvent creates a certificate expiry warning event
func CreateCertificateExpiryEvent(domain string, daysUntilExpiry int, expiryDate time.Time, criticalDays int) NotificationEvent {
	ev := NotificationEvent{
		Type:     EventCertificateExpiringSoon,
		Severity: SeverityWarning,
		Category: CategoryCertificateExpiry,
		Title:    fmt.Sprintf("SSL Certificate Expiring: %s", domain),
		Message:  fmt.Sprintf("The SSL certificate for '%s' will expire in %d days (on %s). Please renew it before it expires.", domain, daysUntilExpiry, expiryDate.Format("2006-01-02")),
		Source:   domain,
		SourceID: domain,
		Metadata: map[string]interface{}{
			"domain":            domain,
			"days_until_expiry": daysUntilExpiry,
			"expiry_date":       expiryDate,
		},
		NotifyAll: true,
	}
	switch certificateExpiryStage(daysUntilExpiry, time.Now().After(expiryDate), criticalDays) {
	case "expired":
		ev.Type = EventCertificateExpired
		ev.Severity = SeverityCritical
		ev.Title = fmt.Sprintf("SSL Certificate Expired: %s", domain)
		ev.Message = fmt.Sprintf("The SSL certificate for '%s' expired on %s. Please renew it.", domain, expiryDate.Format("2006-01-02"))
	case "critical":
		ev.Severity = SeverityCritical
	}
	return ev
}

// CreateSecurityEvent creates a security-related notification event
func CreateSecurityEvent(eventType NotificationEventType, title, message, sourceIP, userID string) NotificationEvent {
	return NotificationEvent{
		Type:     eventType,
		Severity: SeverityCritical,
		Category: CategorySecurityAlerts,
		Title:    title,
		Message:  message,
		Source:   sourceIP,
		SourceID: sourceIP,
		UserID:   userID,
		Metadata: map[string]interface{}{
			"source_ip": sourceIP,
			"user_id":   userID,
		},
		NotifyAll: userID == "", // Notify all admins if not user-specific
	}
}

// CreateHealthAlertEvent creates a health-related notification event
func CreateHealthAlertEvent(alertType NotificationEventType, source string, metricValue, threshold float64) NotificationEvent {
	severity := SeverityWarning
	if metricValue > threshold*1.5 {
		severity = SeverityCritical
	}

	var title, message string
	switch alertType {
	case EventHighCPUUsage:
		title = fmt.Sprintf("High CPU Usage: %s", source)
		message = fmt.Sprintf("CPU usage on '%s' is at %.1f%% (threshold: %.1f%%).", source, metricValue, threshold)
	case EventHighMemoryUsage:
		title = fmt.Sprintf("High Memory Usage: %s", source)
		message = fmt.Sprintf("Memory usage on '%s' is at %.1f%% (threshold: %.1f%%).", source, metricValue, threshold)
	case EventDiskSpaceLow:
		title = fmt.Sprintf("Low Disk Space: %s", source)
		message = fmt.Sprintf("Disk usage on '%s' is at %.1f%% (threshold: %.1f%%).", source, metricValue, threshold)
	default:
		title = fmt.Sprintf("Health Alert: %s", source)
		message = fmt.Sprintf("Health metric on '%s' is at %.1f%% (threshold: %.1f%%).", source, metricValue, threshold)
	}

	return NotificationEvent{
		Type:     alertType,
		Severity: severity,
		Category: CategoryHealthAlerts,
		Title:    title,
		Message:  message,
		Source:   source,
		SourceID: source,
		Metadata: map[string]interface{}{
			"metric_value": metricValue,
			"threshold":    threshold,
		},
		NotifyAll: true,
	}
}

// sendTelegramNotification sends a notification via Telegram
func (d *NotificationDispatcher) sendTelegramNotification(userID string, event NotificationEvent) {
	go func() {
		_ = d.deliver(channelTelegram, userID, event, func() error { return d.deliverTelegram(userID, event) })
	}()
}

func (d *NotificationDispatcher) deliverTelegram(userID string, event NotificationEvent) error {
	if d.telegramService == nil {
		return errors.New("the Telegram service is not available")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return d.telegramService.SendNotification(ctx, userID, event)
}

// sendWebhookNotification sends a notification via Webhook
func (d *NotificationDispatcher) sendWebhookNotification(userID string, event NotificationEvent) {
	go func() {
		_ = d.deliver(channelWebhook, userID, event, func() error { return d.deliverWebhook(userID, event) })
	}()
}

// deliverWebhook sends the English texts: programs read them.
func (d *NotificationDispatcher) deliverWebhook(userID string, event NotificationEvent) error {
	if d.webhookService == nil {
		return errors.New("the webhook service is not available")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return d.webhookService.SendNotification(ctx, userID, string(event.Type), event.Title, event.Message,
		string(event.Severity), string(event.Category), event.Metadata)
}
