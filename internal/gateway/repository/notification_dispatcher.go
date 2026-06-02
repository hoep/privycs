package repository

import (
	"context"
	"database/sql"
)

// NotificationDispatcherRepository abstracts SQL access for the notification
// dispatcher (cmd/gateway/notification_dispatcher.go): the per-user and
// admin notification-preference reads (users LEFT JOIN user_settings), the
// email_queue enqueue, and the system_alerts_history audit insert.
//
// Scope (Phase 2.80): the 4 inline-SQL sites in notification_dispatcher.go.
type NotificationDispatcherRepository interface {
	// ListAdminNotificationPrefsRows returns the notification prefs of all
	// admin/superadmin users for system-wide notifications (Pattern-D).
	ListAdminNotificationPrefsRows(ctx context.Context) (*sql.Rows, error)
	// GetUserNotificationPrefsRow returns one user's pushover/email
	// notification prefs (Pattern-D).
	GetUserNotificationPrefsRow(ctx context.Context, userID string) *sql.Row
	// QueueEmail enqueues a pending email_queue row (5 values variadic).
	QueueEmail(ctx context.Context, args ...interface{}) error
	// InsertSystemAlertHistory appends a system_alerts_history row (7 values
	// variadic).
	InsertSystemAlertHistory(ctx context.Context, args ...interface{}) error
}
