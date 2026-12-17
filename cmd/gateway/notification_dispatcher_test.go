package main

// Tests for notification_dispatcher.go pure / state-only functions.
// Skips sendXxxNotification methods (network-calling) + handleEvent's
// full chain (depends on multi-service mocks).

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newDispatcherForTest creates a NotificationDispatcher backed by sqlmock
// and nil service deps. Use ServiceXxx-touching methods only if their
// nil-check guards are present (most are).
func newDispatcherForTest(t *testing.T) (*NotificationDispatcher, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	d := NewNotificationDispatcher(
		func() *sql.DB { return db },
		nil, nil, nil, nil, nil,
	)
	return d, mock
}

// ============================================================================
// Constructor + lifecycle (Start/Stop)
// ============================================================================

func TestNewNotificationDispatcher(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	if d == nil {
		t.Fatal("constructor returned nil")
	}
	if d.eventChan == nil || d.cooldowns == nil || d.shutdown == nil {
		t.Error("channels/maps not initialised")
	}
	if d.cooldownDuration != 5*time.Minute {
		t.Errorf("cooldownDuration = %v want 5m", d.cooldownDuration)
	}
}

func TestDispatcher_StartStop(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	d.Start()
	d.Stop() // should not block / panic
}

// ============================================================================
// Dispatch -- async event enqueueing
// ============================================================================

func TestDispatcher_Dispatch_AddsTimestampAndID(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	event := NotificationEvent{Type: EventAgentDisconnected}
	d.Dispatch(event)
	// Drain channel and verify the event got Timestamp + ID populated.
	select {
	case got := <-d.eventChan:
		if got.Timestamp.IsZero() {
			t.Error("Timestamp should be auto-populated")
		}
		if got.ID == "" {
			t.Error("ID should be auto-populated")
		}
		if !strings.HasPrefix(got.ID, string(EventAgentDisconnected)+"-") {
			t.Errorf("ID format unexpected: %q", got.ID)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("event not enqueued")
	}
}

func TestDispatcher_Dispatch_PreservesExistingTimestampAndID(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	fixedTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d.Dispatch(NotificationEvent{
		Type: EventAgentConnected, Timestamp: fixedTime, ID: "my-id",
	})
	select {
	case got := <-d.eventChan:
		if !got.Timestamp.Equal(fixedTime) {
			t.Errorf("Timestamp overwritten: %v", got.Timestamp)
		}
		if got.ID != "my-id" {
			t.Errorf("ID overwritten: %q", got.ID)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("event not enqueued")
	}
}

func TestDispatcher_Dispatch_FullChannelDropsEvent(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	// Fill the channel (capacity 100) and try one more -> production logs
	// Warning + drops silently. Verifies non-blocking semantics.
	for i := 0; i < 100; i++ {
		d.Dispatch(NotificationEvent{Type: EventAgentDisconnected})
	}
	// 101st send should NOT block and should NOT panic.
	done := make(chan struct{})
	go func() {
		d.Dispatch(NotificationEvent{Type: EventAgentDisconnected})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Dispatch blocked when channel full (should drop silently)")
	}
}

// ============================================================================
// getCooldownKey -- 3 branches
// ============================================================================

func TestDispatcher_getCooldownKey(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	cases := []struct {
		name      string
		eventType NotificationEventType
		sourceID  string
		want      string
	}{
		{"agent_disconnected -> unified agent_status", EventAgentDisconnected, "agent-1", "agent_status:agent-1"},
		{"agent_connected -> unified agent_status", EventAgentConnected, "agent-1", "agent_status:agent-1"},
		{"vpn_interface_down -> unified vpn_interface_status", EventVPNInterfaceDown, "wg0", "vpn_interface_status:wg0"},
		{"vpn_interface_up -> unified vpn_interface_status", EventVPNInterfaceUp, "wg0", "vpn_interface_status:wg0"},
		{"other event -> type:source default", EventDatabaseConnectionLost, "agent-1", "database_connection_lost:agent-1"},
		{"site cpu alarm and all-clear share a key", EventHighCPUUsageResolved, "agent-1", "site_cpu:agent-1"},
	}
	for _, c := range cases {
		got := d.getCooldownKey(NotificationEvent{Type: c.eventType, SourceID: c.sourceID})
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

// ============================================================================
// isInCooldown + setCooldown
// ============================================================================

func TestDispatcher_CooldownRoundTrip(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	key := "test:key"
	if d.isInCooldown(key) {
		t.Error("fresh key should not be in cooldown")
	}
	d.setCooldown(key, "test")
	if !d.isInCooldown(key) {
		t.Error("key set via setCooldown should be in cooldown")
	}
}

// TestDispatcher_OverlayRoutingHasLongCooldown pins the per-type override: the
// periodic reconcile-loop routing failure gets an hour-long window so it cannot
// flood, while ordinary events keep the short default.
func TestDispatcher_OverlayRoutingHasLongCooldown(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	if got := d.cooldownDurationFor("overlay_routing_not_applied"); got != time.Hour {
		t.Errorf("overlay_routing_not_applied cooldown = %v, want 1h", got)
	}
	if got := d.cooldownDurationFor("some_other_event"); got != d.cooldownDuration {
		t.Errorf("default cooldown = %v, want %v", got, d.cooldownDuration)
	}
}

func TestDispatcher_CooldownExpires(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	d.cooldownDuration = 1 * time.Millisecond
	d.setCooldown("short-lived", "test")
	time.Sleep(5 * time.Millisecond)
	if d.isInCooldown("short-lived") {
		t.Error("cooldown should have expired by now")
	}
}

// ============================================================================
// getSeverityColor + getEmailPriority (pure switch maps)
// ============================================================================

func TestDispatcher_getSeverityColor(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	cases := map[NotificationSeverity]string{
		SeverityInfo:     "#2196F3",
		SeverityWarning:  "#FF9800",
		SeverityCritical: "#F44336",
		"unknown":        "#9E9E9E", // default branch
	}
	for sev, want := range cases {
		got := d.getSeverityColor(sev)
		if got != want {
			t.Errorf("getSeverityColor(%q) = %q want %q", sev, got, want)
		}
	}
}

func TestDispatcher_getEmailPriority(t *testing.T) {
	t.Parallel()
	d, _ := newDispatcherForTest(t)
	cases := map[NotificationSeverity]int{
		SeverityCritical: 1,
		SeverityWarning:  5,
		SeverityInfo:     8, // default branch
		"unknown":        8,
	}
	for sev, want := range cases {
		got := d.getEmailPriority(sev)
		if got != want {
			t.Errorf("getEmailPriority(%q) = %d want %d", sev, got, want)
		}
	}
}

// ============================================================================
// logNotificationEvent -- DB INSERT
// ============================================================================

func TestDispatcher_logNotificationEvent_Happy(t *testing.T) {
	t.Parallel()
	d, mock := newDispatcherForTest(t)
	mock.ExpectExec(`INSERT INTO system_alerts_history`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	d.logNotificationEvent(NotificationEvent{
		Type: EventAgentDisconnected, Severity: SeverityCritical,
		Category: CategoryServerStatus, Title: "T", Message: "M",
		Timestamp: time.Now(),
	})
}

func TestDispatcher_logNotificationEvent_DBErrorTolerated(t *testing.T) {
	t.Parallel()
	d, mock := newDispatcherForTest(t)
	// On error, production LOGS Warning but does NOT propagate (method
	// has no return value -- this is a fire-and-forget log).
	mock.ExpectExec(`INSERT INTO system_alerts_history`).
		WillReturnError(errors.New("boom"))
	d.logNotificationEvent(NotificationEvent{
		Type: EventAgentDisconnected, Severity: SeverityCritical,
	})
}

// ============================================================================
// Create* event factories (pure functions)
// ============================================================================

func TestCreateAgentDisconnectedEvent(t *testing.T) {
	t.Parallel()
	got := CreateAgentDisconnectedEvent("agent-1", "edge-east")
	if got.Type != EventAgentDisconnected || got.Severity != SeverityCritical {
		t.Errorf("type/severity: %+v", got)
	}
	if got.SourceID != "agent-1" || got.Source != "edge-east" {
		t.Errorf("source: %+v", got)
	}
	if !got.NotifyAll {
		t.Error("agent disconnect must notify all admins")
	}
	if got.Metadata["agent_id"] != "agent-1" || got.Metadata["hostname"] != "edge-east" {
		t.Errorf("metadata: %+v", got.Metadata)
	}
}

func TestCreateVPNMetricsStoppedEvent(t *testing.T) {
	t.Parallel()
	now := time.Now()
	got := CreateVPNMetricsStoppedEvent("agent-1", "edge", now)
	if got.Type != EventVPNMetricsStopped || got.Severity != SeverityWarning {
		t.Errorf("type/severity: %+v", got)
	}
	if got.Metadata["last_seen"] != now {
		t.Errorf("last_seen: %+v", got.Metadata)
	}
}

func TestCreateCertificateExpiryEvent_WarningThreshold(t *testing.T) {
	t.Parallel()
	expiry := time.Now().Add(20 * 24 * time.Hour)
	got := CreateCertificateExpiryEvent("example.com", 20, expiry, 7)
	// > 7 days -> warning severity.
	if got.Severity != SeverityWarning {
		t.Errorf("severity should be warning for 20-day expiry, got %q", got.Severity)
	}
	if !strings.Contains(got.Message, "20 days") {
		t.Errorf("message should mention 20 days: %q", got.Message)
	}
}

func TestCreateCertificateExpiryEvent_CriticalThreshold(t *testing.T) {
	t.Parallel()
	expiry := time.Now().Add(5 * 24 * time.Hour)
	got := CreateCertificateExpiryEvent("example.com", 5, expiry, 7)
	// <= 7 days -> critical severity.
	if got.Severity != SeverityCritical {
		t.Errorf("severity should be critical for 5-day expiry, got %q", got.Severity)
	}
}

// The critical stage follows the setting, and an expired certificate gets
// its own event.
func TestCreateCertificateExpiryEvent_FollowsCriticalDaysAndExpiry(t *testing.T) {
	t.Parallel()
	if got := CreateCertificateExpiryEvent("example.com", 10, time.Now().Add(10*24*time.Hour), 14); got.Severity != SeverityCritical {
		t.Errorf("10 days with critical at 14 must be critical, got %q", got.Severity)
	}
	if got := CreateCertificateExpiryEvent("example.com", 5, time.Now().Add(5*24*time.Hour), 3); got.Severity != SeverityWarning {
		t.Errorf("5 days with critical at 3 must be a warning, got %q", got.Severity)
	}
	got := CreateCertificateExpiryEvent("example.com", -2, time.Now().Add(-48*time.Hour), 7)
	if got.Type != EventCertificateExpired || got.Severity != SeverityCritical || !strings.Contains(got.Title, "Expired") {
		t.Errorf("expired certificate: %+v", got)
	}
}

func TestCreateSecurityEvent_UserSpecific(t *testing.T) {
	t.Parallel()
	got := CreateSecurityEvent(EventSecurityBruteForce, "Brute force", "...", "1.2.3.4", "user-1")
	if got.UserID != "user-1" {
		t.Errorf("UserID = %q", got.UserID)
	}
	if got.NotifyAll {
		t.Error("user-specific event must NOT notify all admins")
	}
}

func TestCreateSecurityEvent_NoUserNotifiesAll(t *testing.T) {
	t.Parallel()
	got := CreateSecurityEvent(EventSecurityBruteForce, "Brute force", "...", "1.2.3.4", "")
	if !got.NotifyAll {
		t.Error("non-user-specific security event must notify all admins")
	}
}

func TestCreateHealthAlertEvent_KnownTypes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		alertType NotificationEventType
		titleHas  string
	}{
		{"high cpu", EventHighCPUUsage, "High CPU Usage"},
		{"high memory", EventHighMemoryUsage, "High Memory Usage"},
		{"disk space low", EventDiskSpaceLow, "Low Disk Space"},
	}
	for _, c := range cases {
		got := CreateHealthAlertEvent(c.alertType, "edge-1", 85.0, 70.0)
		if !strings.Contains(got.Title, c.titleHas) {
			t.Errorf("%s: title=%q should contain %q", c.name, got.Title, c.titleHas)
		}
	}
}

func TestCreateHealthAlertEvent_DefaultBranch(t *testing.T) {
	t.Parallel()
	// Unknown alertType -> default "Health Alert:" title.
	got := CreateHealthAlertEvent(NotificationEventType("unknown"), "edge-1", 75.0, 70.0)
	if !strings.Contains(got.Title, "Health Alert:") {
		t.Errorf("default branch title: %q", got.Title)
	}
}

func TestCreateHealthAlertEvent_CriticalAt150PctOverThreshold(t *testing.T) {
	t.Parallel()
	// metricValue > threshold * 1.5 -> critical severity.
	got := CreateHealthAlertEvent(EventHighCPUUsage, "edge", 110.0, 70.0)
	// 110 > 70*1.5 = 105 -> critical
	if got.Severity != SeverityCritical {
		t.Errorf("severity should be critical: got %q", got.Severity)
	}
	// At-threshold-but-not-150%% -> warning.
	got2 := CreateHealthAlertEvent(EventHighCPUUsage, "edge", 80.0, 70.0)
	if got2.Severity != SeverityWarning {
		t.Errorf("severity should be warning: got %q", got2.Severity)
	}
}

// Unused-import suppression (some tests transitively use context via DB calls).
var _ = context.Background
