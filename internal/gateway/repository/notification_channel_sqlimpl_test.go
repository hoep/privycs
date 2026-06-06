package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestNotificationChannelSQL_GetTelegramConfigRow verifies the Telegram
// config reader.
func TestNotificationChannelSQL_GetTelegramConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`telegram_enabled.*FROM user_settings WHERE user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"telegram_enabled", "telegram_chat_id", "telegram_notifications"}).
			AddRow(true, "123", []byte(`{}`)))

	var enabled bool
	var chatID string
	var notif []byte
	if err := NewNotificationChannelSQL(db).GetTelegramConfigRow(context.Background(), "u1").Scan(&enabled, &chatID, &notif); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled {
		t.Errorf("expected enabled")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationChannelSQL_UpsertTelegramConfigWithToken verifies the
// token-variant upsert stores the (opaque) encrypted token.
func TestNotificationChannelSQL_UpsertTelegramConfigWithToken(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO user_settings .*telegram_bot_token_encrypted`).
		WithArgs("u1", true, "123", "ENC_TOKEN", []byte(`{}`)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewNotificationChannelSQL(db).UpsertTelegramConfigWithToken(context.Background(),
		"u1", true, "123", "ENC_TOKEN", []byte(`{}`))
	if err != nil {
		t.Fatalf("UpsertTelegramConfigWithToken: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationChannelSQL_UpsertWebhookConfig verifies the webhook upsert
// preserves the secret on empty input (COALESCE/NULLIF).
func TestNotificationChannelSQL_UpsertWebhookConfig(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`webhook_secret = COALESCE\(NULLIF\(\$4, ''\), user_settings.webhook_secret\)`).
		WithArgs("u1", true, "https://hook", "", []byte(`{}`)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewNotificationChannelSQL(db).UpsertWebhookConfig(context.Background(),
		"u1", true, "https://hook", "", []byte(`{}`))
	if err != nil {
		t.Fatalf("UpsertWebhookConfig: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
