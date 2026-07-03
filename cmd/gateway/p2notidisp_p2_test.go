package main

// Coverage tests for notification_dispatcher.go (batch P2).
//
// handleEvent is exercised on the "no cooldown, DB lookup fails" branch
// (getUsersToNotify errors out against a sqlmock DB with no expectations,
// so handleEvent logs and returns before touching any notification
// channel). notifyUser / sendPushoverNotification / sendEmailNotification
// are exercised with all downstream services left nil, which each function
// explicitly guards against (logs a warning, returns) -- no network I/O.

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func p2notidispEvent(severity NotificationSeverity) NotificationEvent {
	return NotificationEvent{
		ID:        "evt-1",
		Type:      EventAgentDisconnected,
		Severity:  severity,
		Category:  CategoryServerStatus,
		Title:     "Agent Disconnected",
		Message:   "agent host-1 disconnected",
		Source:    "host-1",
		SourceID:  "agent-1",
		Timestamp: time.Now(),
	}
}

func TestP2NotiDispHandleEvent_UsersLookupErrorReturnsEarly(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	d := NewNotificationDispatcher(func() *sql.DB { return db }, nil, nil, nil, nil, nil)

	// No expectations registered -> getUsersToNotify's query fails, so
	// handleEvent must log the error and return without panicking or
	// attempting to notify anyone.
	d.handleEvent(p2notidispEvent(SeverityWarning))
}

func TestP2NotiDispNotifyUser_AllChannelsDisabledIsNoOp(t *testing.T) {
	d := NewNotificationDispatcher(func() *sql.DB { return nil }, nil, nil, nil, nil, nil)

	user := UserNotificationPrefs{
		UserID:     "user-1",
		Email:      "user@example.com",
		Categories: map[string]bool{},
	}

	// All *Enabled flags false -> every branch in notifyUser is skipped.
	d.notifyUser(user, p2notidispEvent(SeverityInfo))
}

func TestP2NotiDispNotifyUser_CriticalSeverityWithNilServicesIsSafe(t *testing.T) {
	d := NewNotificationDispatcher(func() *sql.DB { return nil }, nil, nil, nil, nil, nil)

	user := UserNotificationPrefs{
		UserID:          "user-1",
		Email:           "user@example.com",
		PushoverEnabled: true,
		EmailEnabled:    true,
		TelegramEnabled: true,
		WebhookEnabled:  true,
		Categories:      map[string]bool{},
	}

	// Every service is nil; since severity is critical, notifyUser attempts
	// every channel, but each send* function must early-return on its own
	// nil-service guard rather than panicking.
	d.notifyUser(user, p2notidispEvent(SeverityCritical))
}

func TestP2NotiDispSendPushoverNotification_NilServiceIsNoOp(t *testing.T) {
	d := NewNotificationDispatcher(func() *sql.DB { return nil }, nil, nil, nil, nil, nil)
	d.sendPushoverNotification("user-1", p2notidispEvent(SeverityCritical))
}

func TestP2NotiDispSendEmailNotification_NilServiceIsNoOp(t *testing.T) {
	d := NewNotificationDispatcher(func() *sql.DB { return nil }, nil, nil, nil, nil, nil)
	user := UserNotificationPrefs{UserID: "user-1", Email: "user@example.com"}
	d.sendEmailNotification(user, p2notidispEvent(SeverityCritical))
}
