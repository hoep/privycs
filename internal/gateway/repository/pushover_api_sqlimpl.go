package repository

import (
	"context"
	"database/sql"
)

// PushoverApiSQL is the production *sql.DB-backed PushoverApiRepository.
type PushoverApiSQL struct {
	db *sql.DB
}

// NewPushoverApiSQL returns a PushoverApiSQL bound to the given *sql.DB.
func NewPushoverApiSQL(db *sql.DB) *PushoverApiSQL {
	return &PushoverApiSQL{db: db}
}

// ListUserNotificationLogsRows -- notification history. SQL preserved verbatim.
func (r *PushoverApiSQL) ListUserNotificationLogsRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, notification_type, channel, title, message, priority, status, error_message, sent_at, created_at
		FROM notification_logs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`, userID)
}

// EnsureUserSettings -- save-email-settings existence guard. SQL preserved
// verbatim.
func (r *PushoverApiSQL) EnsureUserSettings(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, userID)
	return err
}

// SetUserEmailNotificationSettings -- save-email-settings update. SQL
// preserved verbatim.
func (r *PushoverApiSQL) SetUserEmailNotificationSettings(ctx context.Context, userID string, emailSettingsJSON interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_settings
		SET email_notifications = $2, updated_at = NOW()
		WHERE user_id = $1
	`, userID, emailSettingsJSON)
	return err
}
