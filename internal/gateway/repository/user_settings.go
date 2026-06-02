package repository

import (
	"context"
	"database/sql"
)

// UserSettingsRepository abstracts SQL access for the per-user
// user_settings row (cmd/gateway/user_settings_api_settings.go), plus the
// session_timeout mirror on the users table that JWT issuance reads.
//
// Scope (Phase 2.40): the 8 inline-SQL sites in
// user_settings_api_settings.go. JSON marshalling of the settings blobs,
// default population and int32 range validation stay in the handler; only
// the SQL boundary moves here.
type UserSettingsRepository interface {
	// GetUserSettingsRow returns the full settings projection for a user
	// (Pattern-D row-handoff; sql.ErrNoRows => not yet created).
	GetUserSettingsRow(ctx context.Context, userID string) *sql.Row
	// InsertDefaultUserSettingsRow inserts a bare row and returns the
	// generated id/created_at/updated_at (Pattern-D).
	InsertDefaultUserSettingsRow(ctx context.Context, userID string) *sql.Row
	// EnsureUserSettings creates the row if absent (ON CONFLICT DO
	// NOTHING).
	EnsureUserSettings(ctx context.Context, userID string) error
	// UpdateUserSettings runs the full 21-field UPDATE; the values are
	// passed as a variadic args slice because the UserSettings scan
	// struct lives in package main. $1 is the user_id.
	UpdateUserSettings(ctx context.Context, args ...interface{}) error
	// SetUserSessionTimeout mirrors the timeout onto users.session_timeout
	// (read by JWT issuance). The null-timeout caller passes the 10080
	// sentinel.
	SetUserSessionTimeout(ctx context.Context, userID string, timeout int) error
	// CallUpdateUserSettingsFunc invokes the update_user_settings(jsonb)
	// DB function for the PATCH path and returns its boolean result.
	CallUpdateUserSettingsFunc(ctx context.Context, userID string, updatesJSON []byte) (bool, error)

	// GetTelegramConfigRow returns (telegram_enabled, chat_id,
	// bot_token_encrypted, notifications_json) for a user. Pattern-D
	// row-handoff: the encrypted bot token stays an opaque blob -- the
	// service layer decrypts it, never the repository.
	GetTelegramConfigRow(ctx context.Context, userID string) *sql.Row

	// GetWebhookConfigRow returns (webhook_enabled, url, secret,
	// notifications_json) for a user. Pattern-D row-handoff: the webhook
	// secret stays opaque to the repository.
	GetWebhookConfigRow(ctx context.Context, userID string) *sql.Row

	// GetKillSwitch returns COALESCE(kill_switch, false) for a user.
	GetKillSwitch(ctx context.Context, userID string) (bool, error)
	// SetKillSwitch writes the kill_switch boolean for a user.
	SetKillSwitch(ctx context.Context, userID string, enabled bool) error
}
