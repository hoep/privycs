package repository

import (
	"context"
	"database/sql"
)

// PushoverApiRepository abstracts SQL access for the pushover/email
// notification API (cmd/gateway/pushover_api_handlers.go): the per-user
// notification-log history read and the user_settings email-notification
// ensure/update.
//
// Scope (Phase 2.96): the 3 inline-SQL sites in pushover_api_handlers.go.
type PushoverApiRepository interface {
	// ListUserNotificationLogsRows returns a user's 50 most recent
	// notification_logs rows (Pattern-D).
	ListUserNotificationLogsRows(ctx context.Context, userID string) (*sql.Rows, error)
	// EnsureUserSettings inserts a user_settings row if absent (ON CONFLICT
	// DO NOTHING).
	EnsureUserSettings(ctx context.Context, userID string) error
	// SetUserEmailNotificationSettings writes the email_notifications JSON
	// for a user.
	SetUserEmailNotificationSettings(ctx context.Context, userID string, emailSettingsJSON interface{}) error
}
