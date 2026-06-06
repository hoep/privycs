package repository

import (
	"context"
	"database/sql"
)

// NotificationDispatcherSQL is the production *sql.DB-backed
// NotificationDispatcherRepository.
type NotificationDispatcherSQL struct {
	db *sql.DB
}

// NewNotificationDispatcherSQL returns a NotificationDispatcherSQL bound to
// the given *sql.DB.
func NewNotificationDispatcherSQL(db *sql.DB) *NotificationDispatcherSQL {
	return &NotificationDispatcherSQL{db: db}
}

// ListAdminNotificationPrefsRows -- getAdminUsers. SQL preserved verbatim.
func (r *NotificationDispatcherSQL) ListAdminNotificationPrefsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT u.id, u.email,
			   COALESCE(us.pushover_enabled, false) as pushover_enabled,
			   COALESCE(us.pushover_notifications, '{}'::jsonb) as pushover_notifications,
			   COALESCE(us.email_notifications, '{}'::jsonb) as email_notifications,
			   COALESCE(us.telegram_enabled, false) as telegram_enabled,
			   COALESCE(us.telegram_notifications, '{}'::jsonb) as telegram_notifications,
			   COALESCE(us.webhook_enabled, false) as webhook_enabled,
			   COALESCE(us.webhook_notifications, '{}'::jsonb) as webhook_notifications
		FROM users u
		LEFT JOIN user_settings us ON u.id = us.user_id
		WHERE u.role IN ('admin', 'superadmin')
	`)
}

// GetUserNotificationPrefsRow -- getUserPrefs. SQL preserved verbatim.
func (r *NotificationDispatcherSQL) GetUserNotificationPrefsRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT u.id, u.email,
			   COALESCE(us.pushover_enabled, false) as pushover_enabled,
			   COALESCE(us.pushover_notifications, '{}'::jsonb) as pushover_notifications,
			   COALESCE(us.email_notifications, '{}'::jsonb) as email_notifications
		FROM users u
		LEFT JOIN user_settings us ON u.id = us.user_id
		WHERE u.id = $1
	`, userID)
}

// QueueEmail -- email enqueue. SQL preserved verbatim (5 values variadic).
func (r *NotificationDispatcherSQL) QueueEmail(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO email_queue (recipient_email, recipient_name, subject, body_html, priority, status, created_at)
		VALUES ($1, $2, $3, $4, $5, 'pending', NOW())
	`, args...)
	return err
}

// InsertSystemAlertHistory -- logNotificationEvent. SQL preserved verbatim
// (7 values variadic).
func (r *NotificationDispatcherSQL) InsertSystemAlertHistory(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO system_alerts_history
		(alert_type, severity, category, title, message, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, args...)
	return err
}

// InsertSystemAlertHistoryFull -- config_file_watcher DB-resilience alert. SQL
// preserved verbatim (9 values variadic, created_at via CURRENT_TIMESTAMP).
func (r *NotificationDispatcherSQL) InsertSystemAlertHistoryFull(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO system_alerts_history (
			alert_id, alert_type, severity, category, title, message,
			server_id, hostname, metadata, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP
		)`, args...)
	return err
}
