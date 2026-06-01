package repository

import (
	"context"
	"database/sql"
)

// NotificationChannelSQL is the production *sql.DB-backed
// NotificationChannelRepository.
type NotificationChannelSQL struct {
	db *sql.DB
}

// NewNotificationChannelSQL returns a NotificationChannelSQL bound to the
// given *sql.DB.
func NewNotificationChannelSQL(db *sql.DB) *NotificationChannelSQL {
	return &NotificationChannelSQL{db: db}
}

// GetTelegramConfigRow -- HandleGetTelegramConfig. SQL preserved verbatim.
func (r *NotificationChannelSQL) GetTelegramConfigRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(telegram_enabled, false), telegram_chat_id, telegram_notifications
		FROM user_settings WHERE user_id = $1`, userID)
}

// UpsertTelegramConfigWithToken -- HandleSaveTelegramConfig token branch. SQL
// preserved verbatim.
func (r *NotificationChannelSQL) UpsertTelegramConfigWithToken(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, telegram_enabled, telegram_chat_id, telegram_bot_token_encrypted, telegram_notifications)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			telegram_enabled = $2, telegram_chat_id = $3, telegram_bot_token_encrypted = $4, telegram_notifications = $5`, args...)
	return err
}

// UpsertTelegramConfigNoToken -- HandleSaveTelegramConfig no-token branch. SQL
// preserved verbatim.
func (r *NotificationChannelSQL) UpsertTelegramConfigNoToken(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, telegram_enabled, telegram_chat_id, telegram_notifications)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET
			telegram_enabled = $2, telegram_chat_id = $3, telegram_notifications = $4`, args...)
	return err
}

// GetWebhookConfigRow -- HandleGetWebhookConfig. SQL preserved verbatim.
func (r *NotificationChannelSQL) GetWebhookConfigRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(webhook_enabled, false), webhook_url, webhook_secret, webhook_notifications
		FROM user_settings WHERE user_id = $1`, userID)
}

// UpsertWebhookConfig -- HandleSaveWebhookConfig. SQL preserved verbatim.
func (r *NotificationChannelSQL) UpsertWebhookConfig(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, webhook_enabled, webhook_url, webhook_secret, webhook_notifications)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			webhook_enabled = $2, webhook_url = $3, webhook_secret = COALESCE(NULLIF($4, ''), user_settings.webhook_secret), webhook_notifications = $5`, args...)
	return err
}
