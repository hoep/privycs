package main

// Coverage tests for sendXxxNotification early-return branches
// (Phase F-187).
//
// Each send* func has a nil-service guard at the top that logs
// and returns. Pin these branches so the nil-service path can
// never silently dereference.

import (
	"testing"
)

// CONTRACT PIN: nil pushoverService MUST silently return without
// dereferencing. This is the bootstrap path; without the guard a
// nil deref would crash the entire dispatcher goroutine.
func TestSendPushoverNotification_NilServiceNoOp(t *testing.T) {
	t.Parallel()
	d := &NotificationDispatcher{pushoverService: nil}
	// Must not panic.
	d.sendPushoverNotification("user-1", NotificationEvent{
		Title:    "T",
		Message:  "M",
		Severity: SeverityCritical,
	})
}

// CONTRACT PIN: nil emailService MUST silently return.
func TestSendEmailNotification_NilServiceNoOp(t *testing.T) {
	t.Parallel()
	d := &NotificationDispatcher{emailService: nil}
	d.sendEmailNotification(UserNotificationPrefs{}, NotificationEvent{})
}

// CONTRACT PIN: nil telegramService MUST silently return.
func TestSendTelegramNotification_NilServiceNoOp(t *testing.T) {
	t.Parallel()
	d := &NotificationDispatcher{telegramService: nil}
	d.sendTelegramNotification("user-1", NotificationEvent{})
}

// CONTRACT PIN: nil webhookService MUST silently return.
func TestSendWebhookNotification_NilServiceNoOp(t *testing.T) {
	t.Parallel()
	d := &NotificationDispatcher{webhookService: nil}
	d.sendWebhookNotification("user-1", NotificationEvent{})
}
