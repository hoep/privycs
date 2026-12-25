package repository

import (
	"context"
	"database/sql"
)

// defaultEmailNotifications applies to users who never opened their settings;
// it equals the default of the column, which the settings page shows them.
const defaultEmailNotifications = `'{"frequency": "immediate", "security_alerts": true, "maintenance": true}'`

// readerColumns are the settings that decide how a user reads a notification;
// the defaults are those of the columns.
const readerColumns = `COALESCE(us.language, 'en'), COALESCE(us.timezone, 'Europe/Vienna'),
			   COALESCE(us.date_format, 'auto'), COALESCE(us.time_format, 'auto')`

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
			   COALESCE(us.email_notifications, `+defaultEmailNotifications+`::jsonb) as email_notifications,
			   COALESCE(us.telegram_enabled, false) as telegram_enabled,
			   COALESCE(us.telegram_notifications, '{}'::jsonb) as telegram_notifications,
			   COALESCE(us.webhook_enabled, false) as webhook_enabled,
			   COALESCE(us.webhook_notifications, '{}'::jsonb) as webhook_notifications,
			   `+readerColumns+`
		FROM users u
		LEFT JOIN user_settings us ON u.id = us.user_id
		WHERE u.role IN ('admin', 'superadmin') AND u.is_active
	`)
}

// GetUserNotificationPrefsRow -- getUserPrefs. SQL preserved verbatim.
func (r *NotificationDispatcherSQL) GetUserNotificationPrefsRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT u.id, u.email,
			   COALESCE(us.pushover_enabled, false) as pushover_enabled,
			   COALESCE(us.pushover_notifications, '{}'::jsonb) as pushover_notifications,
			   COALESCE(us.email_notifications, `+defaultEmailNotifications+`::jsonb) as email_notifications,
			   COALESCE(us.telegram_enabled, false) as telegram_enabled,
			   COALESCE(us.telegram_notifications, '{}'::jsonb) as telegram_notifications,
			   COALESCE(us.webhook_enabled, false) as webhook_enabled,
			   COALESCE(us.webhook_notifications, '{}'::jsonb) as webhook_notifications,
			   `+readerColumns+`
		FROM users u
		LEFT JOIN user_settings us ON u.id = us.user_id
		WHERE u.id = $1
	`, userID)
}

// GetReaderRow returns how the user with the ID or e-mail address reads.
func (r *NotificationDispatcherSQL) GetReaderRow(ctx context.Context, userIDOrEmail string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT `+readerColumns+`
		FROM users u
		LEFT JOIN user_settings us ON u.id = us.user_id
		WHERE u.id = $1 OR LOWER(u.email) = LOWER($1)
		LIMIT 1
	`, userIDOrEmail)
}

// QueueEmail -- email enqueue. SQL preserved verbatim (5 values variadic).
func (r *NotificationDispatcherSQL) QueueEmail(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO email_queue (recipient_email, recipient_name, subject, body_html, priority, status, created_at)
		VALUES ($1, $2, $3, $4, $5, 'pending', NOW())
	`, args...)
	return err
}

// InsertSystemAlertHistory -- logNotificationEvent (8 values variadic).
//
// Two columns were added to what this wrote, and both were defects rather than
// omissions:
//
//   - alert_id. Without it the row had no identity, so it could never be
//     acknowledged or resolved -- both operations key on alert_id -- and reading it
//     failed outright, because SystemAlert.AlertID is a string and the scan of a
//     NULL aborts the query. 7376 of 17105 rows in this table were in that state
//     and GetActiveAlerts returned 500 for months.
//
//   - resolved = TRUE. This function records that a notification WAS DISPATCHED,
//     which is a historical fact, not an open condition. The column defaults to
//     false, so every notification ever sent -- including the recovery
//     notifications that report a problem is over -- became a permanently
//     unresolved alert. 7303 of those rows were still marked active.
//
// The row remains visible through GetAlertHistory, which does not filter on
// resolved. Only the active-alert list stops carrying dispatched notifications,
// which is what that list is for.
func (r *NotificationDispatcherSQL) InsertSystemAlertHistory(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO system_alerts_history
		(alert_id, alert_type, severity, category, title, message, metadata, created_at,
		 resolved, resolved_at, resolution_method)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, TRUE, $8, 'notification_dispatched')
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
