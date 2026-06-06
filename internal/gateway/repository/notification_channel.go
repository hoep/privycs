package repository

import (
	"context"
	"database/sql"
)

// NotificationChannelRepository abstracts SQL access for the per-user
// notification channel config API (cmd/gateway/notification_channel_api.go):
// the Telegram and webhook columns on user_settings.
//
// The bot token / webhook secret are encrypted (Telegram) or written through
// opaquely (webhook) by the handler -- the repository only stores the already-
// sealed value, never plaintext.
//
// Scope (Phase 2.68): the 5 inline-SQL sites in notification_channel_api.go
// (the Telegram save has with-token and no-token UPSERT variants).
type NotificationChannelRepository interface {
	// GetTelegramConfigRow returns (telegram_enabled, telegram_chat_id,
	// telegram_notifications) for a user (Pattern-D).
	GetTelegramConfigRow(ctx context.Context, userID string) *sql.Row
	// UpsertTelegramConfigWithToken upserts the Telegram config including the
	// encrypted bot token (5 values variadic).
	UpsertTelegramConfigWithToken(ctx context.Context, args ...interface{}) error
	// UpsertTelegramConfigNoToken upserts the Telegram config without
	// touching the stored token (4 values variadic).
	UpsertTelegramConfigNoToken(ctx context.Context, args ...interface{}) error
	// GetWebhookConfigRow returns (webhook_enabled, webhook_url,
	// webhook_secret, webhook_notifications) for a user (Pattern-D).
	GetWebhookConfigRow(ctx context.Context, userID string) *sql.Row
	// UpsertWebhookConfig upserts the webhook config; the secret is preserved
	// when the incoming value is empty (5 values variadic).
	UpsertWebhookConfig(ctx context.Context, args ...interface{}) error
}
