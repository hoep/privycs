package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Tests in this file cover notification_dispatcher.go DB-backed functions
// using Strategy 1 (DB-error path): a sqlmock-backed *sql.DB with no
// expectations registered means the first query fails, exercising the
// error-handling code paths.

func D1NotiDispNewDispatcher(t *testing.T) *NotificationDispatcher {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	getDB := func() *sql.DB { return db }
	return NewNotificationDispatcher(getDB, nil, nil, nil, nil, nil)
}

func TestD1NotiDispGetUsersToNotifyUserSpecific(t *testing.T) {
	d := D1NotiDispNewDispatcher(t)

	event := NotificationEvent{UserID: "user-1"}
	if _, err := d.getUsersToNotify(event); err == nil {
		t.Fatal("expected error from getUsersToNotify (user-specific) with no DB expectations, got nil")
	}
}

func TestD1NotiDispGetUsersToNotifyBroadcast(t *testing.T) {
	d := D1NotiDispNewDispatcher(t)

	event := NotificationEvent{NotifyAll: true}
	if _, err := d.getUsersToNotify(event); err == nil {
		t.Fatal("expected error from getUsersToNotify (broadcast) with no DB expectations, got nil")
	}
}

func TestD1NotiDispGetUserPrefs(t *testing.T) {
	d := D1NotiDispNewDispatcher(t)
	db := d.getDB()

	if _, err := d.getUserPrefs(context.Background(), db, "user-1"); err == nil {
		t.Fatal("expected error from getUserPrefs with no DB expectations, got nil")
	}
}

func TestD1NotiDispSendTestNotificationToUser(t *testing.T) {
	d := D1NotiDispNewDispatcher(t)

	// getUserPrefs fails against the errored mock before any channel dispatch.
	sent, err := d.SendTestNotificationToUser("user-1")
	if err == nil {
		t.Fatal("expected error from SendTestNotificationToUser with no DB expectations, got nil")
	}
	if len(sent) != 0 {
		t.Fatalf("expected 0 channels notified on error, got %v", sent)
	}
}

func TestD1NotiDispSendTestNotificationToUserNilDB(t *testing.T) {
	getDB := func() *sql.DB { return nil }
	d := NewNotificationDispatcher(getDB, nil, nil, nil, nil, nil)

	if _, err := d.SendTestNotificationToUser("user-1"); err == nil {
		t.Fatal("expected error from SendTestNotificationToUser with nil DB, got nil")
	}
}
