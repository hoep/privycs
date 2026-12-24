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

func D2NotiDispNewDispatcher(t *testing.T) (*NotificationDispatcher, *sql.DB) {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	d := NewNotificationDispatcher(func() *sql.DB { return db }, nil, nil, nil, nil, nil)
	return d, db
}

func TestD2NotiDispGetUsersToNotifyUserSpecificFailsOnDBError(t *testing.T) {
	d, _ := D2NotiDispNewDispatcher(t)
	event := NotificationEvent{
		Type:      EventAgentDisconnected,
		UserID:    "user-1",
		NotifyAll: false,
	}
	users, err := d.getUsersToNotify(event)
	if err == nil {
		t.Fatal("expected error from getUsersToNotify with no DB expectations, got nil")
	}
	if users != nil {
		t.Fatalf("expected nil users on error, got %+v", users)
	}
}

func TestD2NotiDispGetUsersToNotifyBroadcastFailsOnDBError(t *testing.T) {
	d, _ := D2NotiDispNewDispatcher(t)
	event := NotificationEvent{
		Type:      EventGatewayHealthWarning,
		NotifyAll: true,
	}
	users, err := d.getUsersToNotify(event)
	if err == nil {
		t.Fatal("expected error from getUsersToNotify (broadcast) with no DB expectations, got nil")
	}
	if users != nil {
		t.Fatalf("expected nil users on error, got %+v", users)
	}
}

func TestD2NotiDispGetUserPrefsFailsOnDBError(t *testing.T) {
	d, db := D2NotiDispNewDispatcher(t)
	prefs, err := d.getUserPrefs(context.Background(), db, "user-1")
	if err == nil {
		t.Fatal("expected error from getUserPrefs with no DB expectations, got nil")
	}
	if prefs != nil {
		t.Fatalf("expected nil prefs on error, got %+v", prefs)
	}
}

func TestD2NotiDispSendTestNotificationToUserFailsOnDBError(t *testing.T) {
	d, _ := D2NotiDispNewDispatcher(t)
	sent, err := d.SendTestNotificationToUser("user-1")
	if err == nil {
		t.Fatal("expected error from SendTestNotificationToUser with no DB expectations, got nil")
	}
	if len(sent) != 0 {
		t.Fatalf("expected 0 sent on error, got %v", sent)
	}
}

func TestD2NotiDispSendTestNotificationToUserNilDB(t *testing.T) {
	d := NewNotificationDispatcher(func() *sql.DB { return nil }, nil, nil, nil, nil, nil)
	sent, err := d.SendTestNotificationToUser("user-1")
	if err == nil {
		t.Fatal("expected error from SendTestNotificationToUser with nil db, got nil")
	}
	if len(sent) != 0 {
		t.Fatalf("expected 0 sent, got %v", sent)
	}
}
