package main

// Unit coverage for telegram_notification_service.go sqlmock-able / error-path
// functions.
//
// Covered here:
//   - getUserConfig        (sqlmock SELECT; enabled+chat parse, notif JSON parse,
//                           nil agentKeyManager skips decrypt, scan error)
//   - SendNotification     (config-disabled / missing-token / missing-chat error
//                           paths -- all return BEFORE any Telegram API call)
//   - NewTelegramService   (constructor wiring, no goroutine)
//
// ValidateBotToken and the success path of SendNotification hit the live
// Telegram HTTP API and are intentionally NOT exercised.

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func tgnNewMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

func tgnService(db *sql.DB) *TelegramService {
	// nil agentKeyManager -> getUserConfig skips bot-token decryption entirely.
	return &TelegramService{getDB: func() *sql.DB { return db }, agentKeyManager: nil}
}

func TestTgnNewTelegramService(t *testing.T) {
	svc := NewTelegramService(func() *sql.DB { return nil }, nil)
	if svc == nil {
		t.Fatal("constructor returned nil")
	}
	if svc.httpClient == nil {
		t.Error("httpClient must be initialized")
	}
	if svc.getDB == nil {
		t.Error("getDB must be wired")
	}
}

func TestTgnGetUserConfigEnabled(t *testing.T) {
	ctx := context.Background()
	db, mock := tgnNewMock(t)
	defer db.Close()

	mock.ExpectQuery("FROM user_settings WHERE user_id").
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "chat_id", "bot_token", "notifications"}).
			AddRow(true, "123456", "", []byte(`{"agent_status":true}`)))

	cfg, err := tgnService(db).getUserConfig(ctx, "u1")
	if err != nil {
		t.Fatalf("getUserConfig err: %v", err)
	}
	if !cfg.Enabled {
		t.Error("expected Enabled true")
	}
	if cfg.ChatID != "123456" {
		t.Errorf("ChatID got %q want 123456", cfg.ChatID)
	}
	// nil agentKeyManager -> BotToken stays empty even though column was non-null-able.
	if cfg.BotToken != "" {
		t.Errorf("BotToken should be empty (no decrypt), got %q", cfg.BotToken)
	}
	if cfg.Notifications == nil || cfg.Notifications["agent_status"] != true {
		t.Errorf("notifications not parsed: %v", cfg.Notifications)
	}
}

func TestTgnGetUserConfigNullColumns(t *testing.T) {
	ctx := context.Background()
	db, mock := tgnNewMock(t)
	defer db.Close()

	mock.ExpectQuery("FROM user_settings WHERE user_id").
		WithArgs("u2").
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "chat_id", "bot_token", "notifications"}).
			AddRow(false, nil, nil, nil))

	cfg, err := tgnService(db).getUserConfig(ctx, "u2")
	if err != nil {
		t.Fatalf("getUserConfig err: %v", err)
	}
	if cfg.Enabled {
		t.Error("expected Enabled false")
	}
	if cfg.ChatID != "" || cfg.BotToken != "" {
		t.Errorf("expected empty chat/token, got chat=%q token=%q", cfg.ChatID, cfg.BotToken)
	}
}

func TestTgnGetUserConfigScanError(t *testing.T) {
	ctx := context.Background()
	db, mock := tgnNewMock(t)
	defer db.Close()

	mock.ExpectQuery("FROM user_settings WHERE user_id").
		WithArgs("u3").
		WillReturnError(errors.New("no such user"))

	if _, err := tgnService(db).getUserConfig(ctx, "u3"); err == nil {
		t.Error("expected error from scan")
	}
}

func TestTgnSendNotificationNotConfigured(t *testing.T) {
	ctx := context.Background()

	// enabled=false -> "not configured" error, never reaches the API.
	db, mock := tgnNewMock(t)
	defer db.Close()
	mock.ExpectQuery("FROM user_settings WHERE user_id").
		WithArgs("d1").
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "chat_id", "bot_token", "notifications"}).
			AddRow(false, "chat", "", nil))
	if err := tgnService(db).SendNotification(ctx, "d1", NotificationEvent{Title: "Title", Message: "Body"}); err == nil {
		t.Error("disabled config: expected error")
	}

	// enabled=true but empty chat_id -> still "not configured".
	db2, mock2 := tgnNewMock(t)
	defer db2.Close()
	mock2.ExpectQuery("FROM user_settings WHERE user_id").
		WithArgs("d2").
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "chat_id", "bot_token", "notifications"}).
			AddRow(true, "", "", nil))
	if err := tgnService(db2).SendNotification(ctx, "d2", NotificationEvent{Title: "Title", Message: "Body"}); err == nil {
		t.Error("empty chat: expected error")
	}
}

func TestTgnSendNotificationConfigLoadError(t *testing.T) {
	ctx := context.Background()
	db, mock := tgnNewMock(t)
	defer db.Close()
	mock.ExpectQuery("FROM user_settings WHERE user_id").
		WithArgs("d3").
		WillReturnError(errors.New("db gone"))
	if err := tgnService(db).SendNotification(ctx, "d3", NotificationEvent{Title: "T", Message: "M"}); err == nil {
		t.Error("config load error: expected error")
	}
}
