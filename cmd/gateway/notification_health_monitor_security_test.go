package main

// Coverage tests for the Record* security-event helpers in
// notification_health_monitor.go (Phase F-179).
//
// Bundle:
//   RecordSecurityEvent       -- dispatches a CreateSecurityEvent
//   RecordBruteForceAttempt   -- formats brute-force title + message
//   RecordNewDeviceLogin      -- formats new-device title + message
//   RecordSuspiciousIPAccess  -- formats suspicious-IP title + message
//   RecordPasswordChange      -- formats password-change event
//   RecordMFAChange           -- enabled / disabled toggle wording
//   shouldSuppressFlapping    -- nil-detector early return

import (
	"strings"
	"testing"
	"time"
)

// hmForRecordTest builds a HealthMonitor with a buffered-channel
// dispatcher we can pull events out of after each Record* call.
func hmForRecordTest() (*HealthMonitor, *NotificationDispatcher) {
	d := &NotificationDispatcher{
		eventChan:        make(chan NotificationEvent, 100),
		cooldowns:        make(map[string]time.Time),
		cooldownDuration: 5 * time.Minute,
		shutdown:         make(chan struct{}),
	}
	return &HealthMonitor{dispatcher: d}, d
}

// ============================================================================
// shouldSuppressFlapping
// ============================================================================

// CONTRACT PIN: a nil flapping detector means "never suppress" --
// the cold-boot path before the threshold service is wired up.
// Without the guard, dispatching would panic on a nil dereference
// during the first second of gateway uptime.
func TestShouldSuppressFlapping_NilDetectorReturnsFalse(t *testing.T) {
	t.Parallel()
	h := &HealthMonitor{flappingDetector: nil}
	if h.shouldSuppressFlapping("agent-1", "agent", "agent.disconnect") {
		t.Error("nil detector must return false (don't suppress)")
	}
}

// ============================================================================
// RecordSecurityEvent
// ============================================================================

func TestRecordSecurityEvent_DispatchesEvent(t *testing.T) {
	t.Parallel()
	h, d := hmForRecordTest()
	h.RecordSecurityEvent(EventSecurityBruteForce, "T", "M", "1.2.3.4", "u-1")

	select {
	case ev := <-d.eventChan:
		if ev.Title != "T" || ev.Message != "M" {
			t.Errorf("event payload not preserved: %+v", ev)
		}
		if ev.Source != "1.2.3.4" {
			t.Errorf("source IP not stored: got %q", ev.Source)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("event not dispatched")
	}
}

// ============================================================================
// RecordBruteForceAttempt -- title + message formatting
// ============================================================================

// CONTRACT PIN: brute-force message MUST include the source IP,
// failed-attempt count, and username so the operator can pivot
// to log search.
func TestRecordBruteForceAttempt_MessageIncludesContext(t *testing.T) {
	t.Parallel()
	h, d := hmForRecordTest()
	h.RecordBruteForceAttempt("1.2.3.4", 5, "alice")

	ev := <-d.eventChan
	if !strings.Contains(ev.Title, "Brute Force") {
		t.Errorf("title missing 'Brute Force': %q", ev.Title)
	}
	for _, want := range []string{"1.2.3.4", "5 failed", "alice"} {
		if !strings.Contains(ev.Message, want) {
			t.Errorf("message missing %q: %s", want, ev.Message)
		}
	}
}

// ============================================================================
// RecordNewDeviceLogin
// ============================================================================

func TestRecordNewDeviceLogin_MessageIncludesAllPivots(t *testing.T) {
	t.Parallel()
	h, d := hmForRecordTest()
	h.RecordNewDeviceLogin("u-1", "alice@example.com", "Chrome 120 on macOS",
		"1.2.3.4", "Vienna, AT")

	ev := <-d.eventChan
	for _, want := range []string{
		"alice@example.com", "Chrome 120 on macOS", "1.2.3.4", "Vienna, AT",
	} {
		if !strings.Contains(ev.Message, want) {
			t.Errorf("message missing %q: %s", want, ev.Message)
		}
	}
}

// ============================================================================
// RecordSuspiciousIPAccess
// ============================================================================

func TestRecordSuspiciousIPAccess_MessageIncludesReason(t *testing.T) {
	t.Parallel()
	h, d := hmForRecordTest()
	h.RecordSuspiciousIPAccess("1.2.3.4", "Tor exit node", "u-1")

	ev := <-d.eventChan
	if !strings.Contains(ev.Message, "Tor exit node") {
		t.Errorf("reason missing from message: %s", ev.Message)
	}
	if !strings.Contains(ev.Message, "1.2.3.4") {
		t.Errorf("source IP missing from message: %s", ev.Message)
	}
}

// ============================================================================
// RecordPasswordChange
// ============================================================================

// CONTRACT PIN: password-change notification MUST set NotifyAll=false
// (only affected user gets it). Drift would broadcast a user's
// password-change to all admins, leaking PII.
func TestRecordPasswordChange_NotifyAllFalse(t *testing.T) {
	t.Parallel()
	h, d := hmForRecordTest()
	h.RecordPasswordChange("u-1", "alice@example.com", "1.2.3.4")

	ev := <-d.eventChan
	if ev.NotifyAll {
		t.Error("password-change MUST NOT broadcast (NotifyAll=false)")
	}
	if ev.UserID != "u-1" {
		t.Errorf("UserID: got %q want u-1", ev.UserID)
	}
	if !strings.Contains(ev.Message, "alice@example.com") {
		t.Errorf("email missing from message: %s", ev.Message)
	}
}

// ============================================================================
// RecordMFAChange -- enabled / disabled wording
// ============================================================================

func TestRecordMFAChange_EnabledWording(t *testing.T) {
	t.Parallel()
	h, d := hmForRecordTest()
	h.RecordMFAChange("u-1", "alice@example.com", "1.2.3.4", true)

	ev := <-d.eventChan
	if !strings.Contains(ev.Title, "enabled") {
		t.Errorf("title missing 'enabled': %q", ev.Title)
	}
}

func TestRecordMFAChange_DisabledWording(t *testing.T) {
	t.Parallel()
	h, d := hmForRecordTest()
	h.RecordMFAChange("u-1", "alice@example.com", "1.2.3.4", false)

	ev := <-d.eventChan
	if !strings.Contains(ev.Title, "disabled") {
		t.Errorf("title missing 'disabled': %q", ev.Title)
	}
	if ev.NotifyAll {
		t.Error("MFA-change MUST NOT broadcast (NotifyAll=false)")
	}
	if ev.Metadata["enabled"] != false {
		t.Error("metadata.enabled must reflect the change direction")
	}
}
