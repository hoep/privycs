package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestUserSettingsSQL_GetTelegramConfigRow verifies the telegram config read
// binds the user id and hands back the encrypted token opaquely.
func TestUserSettingsSQL_GetTelegramConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(telegram_enabled, false\), telegram_chat_id, telegram_bot_token_encrypted, telegram_notifications\s+FROM user_settings WHERE user_id = \$1`).
		WithArgs("u-1").
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "chat_id", "token", "notif"}).
			AddRow(true, "123", "ENC", []byte(`{}`)))

	var enabled bool
	var chatID, tokenEnc sql.NullString
	var notif []byte
	err = NewUserSettingsSQL(db).GetTelegramConfigRow(context.Background(), "u-1").
		Scan(&enabled, &chatID, &tokenEnc, &notif)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || tokenEnc.String != "ENC" {
		t.Errorf("got enabled=%v token=%q", enabled, tokenEnc.String)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserSettingsSQL_GetWebhookConfigRow verifies the webhook config read
// binds the user id and hands back the secret opaquely.
func TestUserSettingsSQL_GetWebhookConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(webhook_enabled, false\), webhook_url, webhook_secret, webhook_notifications\s+FROM user_settings WHERE user_id = \$1`).
		WithArgs("u-2").
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "url", "secret", "notif"}).
			AddRow(true, "https://h", "S3CRET", []byte(`{}`)))

	var enabled bool
	var url, secret sql.NullString
	var notif []byte
	err = NewUserSettingsSQL(db).GetWebhookConfigRow(context.Background(), "u-2").
		Scan(&enabled, &url, &secret, &notif)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if url.String != "https://h" || secret.String != "S3CRET" {
		t.Errorf("got url=%q secret=%q", url.String, secret.String)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
