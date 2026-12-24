package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Tests in this file cover pushover_notification_service.go DB-backed
// functions using Strategy 1 (DB-error path): a sqlmock-backed *sql.DB with
// no expectations registered means the first query fails, exercising the
// error-handling code paths without needing to match exact SQL strings or
// perform real network calls to the Pushover API.

func D1PushNotiServNewService(t *testing.T) (*PushoverService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	getDB := func() *sql.DB { return db }
	svc := NewPushoverService(getDB, &AgentKeyManager{})
	return svc, mock
}

func TestD1PushNotiServValidateCredentialsNoStoredKeys(t *testing.T) {
	svc, _ := D1PushNotiServNewService(t)

	// Empty userKey -> getDecryptedUserKey queries DB, which fails
	// (no expectations registered) -> returns error before any HTTP call.
	resp, err := svc.ValidateCredentials(context.Background(), "user-1", "", "")
	if err == nil {
		t.Fatal("expected error from ValidateCredentials with no stored/provided keys, got nil")
	}
	if resp != nil {
		t.Fatalf("expected nil response on error, got %+v", resp)
	}
}

func TestD1PushNotiServSendNotificationConfigError(t *testing.T) {
	svc, _ := D1PushNotiServNewService(t)

	msg := &PushoverMessage{Title: "t", Message: "m"}
	err := svc.SendNotification(context.Background(), "user-1", msg)
	if err == nil {
		t.Fatal("expected error from SendNotification with no DB expectations, got nil")
	}
}

func TestD1PushNotiServGetDecryptedAPIToken(t *testing.T) {
	svc, _ := D1PushNotiServNewService(t)

	if _, err := svc.getDecryptedAPIToken(context.Background(), "user-1"); err == nil {
		t.Fatal("expected error from getDecryptedAPIToken with no DB expectations, got nil")
	}
}

// TestD1PushNotiServSendPushoverMessageLogsAndFails exercises
// sendPushoverMessage's DB logging call (which fails silently against the
// errored mock) and its outbound HTTP request, which is redirected to an
// invalid/unroutable URL override so it fails fast without touching the
// real Pushover API. This still covers the DB-interaction lines
// (InsertNotificationLogRow, updateNotificationLog) without any real
// network dependency succeeding.
func TestD1PushNotiServSendPushoverMessageLogsAndFails(t *testing.T) {
	svc, _ := D1PushNotiServNewService(t)
	svc.apiURL = "http://127.0.0.1:0/invalid-endpoint-for-test"

	msg := &PushoverMessage{
		UserKey:  "u",
		APIToken: "t",
		Title:    "Test",
		Message:  "Body",
	}

	if err := svc.sendPushoverMessage(context.Background(), "user-1", "", msg); err == nil {
		t.Fatal("expected error from sendPushoverMessage against an invalid endpoint, got nil")
	}
}
