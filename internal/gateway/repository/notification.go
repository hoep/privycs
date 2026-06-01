package repository

import (
	"context"
	"database/sql"
	"time"
)

// NotificationRepository abstracts SQL access against the notification
// subsystem tables: notification_thresholds (DB values OVERRIDE code
// defaults -- see MEMORY.md notification section), notification_flap_tracker,
// notification_history, notification_subscribers, notification_cooldowns,
// pushover_subscribers.
//
// The flapping detector and per-event cooldown logic both read DB
// thresholds at runtime; the threshold read returns a single row that
// the caller scans into the package-main NotificationThresholds struct.
//
// Phase 2.31 filled this interface with the notification_thresholds +
// notification_flap_tracker SQL from
// cmd/gateway/notification_threshold_service.go.
type NotificationRepository interface {
	// GetThresholdsRow returns *sql.Row with the 31-col
	// notification_thresholds projection for a user. Pattern-D
	// row-handoff -- the NotificationThresholds scan struct lives in
	// package main and has 30+ fields.
	GetThresholdsRow(ctx context.Context, userID string) *sql.Row

	// InsertThresholdsRow returns *sql.Row from
	// INSERT INTO notification_thresholds (...29 cols...) RETURNING
	// id, created_at, updated_at. The 29 values are passed verbatim as
	// a variadic args slice because the source NotificationThresholds
	// struct cannot cross the package boundary; the column list +
	// placeholder ordering live in the SQL here.
	InsertThresholdsRow(ctx context.Context, args ...interface{}) *sql.Row

	// UpdateThresholds runs the 29-column notification_thresholds
	// UPDATE keyed on user_id ($1). Same variadic-args rationale as
	// InsertThresholdsRow.
	UpdateThresholds(ctx context.Context, args ...interface{}) error

	// GetFlapTrackerRow returns *sql.Row with the 8-col
	// notification_flap_tracker projection for a (user_id, source_id,
	// source_type). Pattern-D row-handoff.
	GetFlapTrackerRow(ctx context.Context, userID, sourceID, sourceType string) *sql.Row

	// InsertFlapTracker creates a notification_flap_tracker row with
	// state_changes=1 and first/last_change_at both set to now.
	InsertFlapTracker(ctx context.Context, userID, sourceID, sourceType, eventType string, now time.Time) error

	// ResetFlapTracker resets a flap-tracker row to a fresh window
	// (state_changes=1, is_flapping=false, suppression cleared) when
	// the previous window expired.
	ResetFlapTracker(ctx context.Context, userID, sourceID string, now time.Time) error

	// UpdateFlapTracker writes the incremented state_changes +
	// is_flapping + flap_suppressed_until on a flap-tracker row.
	// suppressUntil is interface{} (nil when not flapping).
	UpdateFlapTracker(ctx context.Context, userID, sourceID string, newCount int, now time.Time, isFlapping bool, suppressUntil interface{}) error

	// DeleteFlapTracker removes a notification_flap_tracker row.
	DeleteFlapTracker(ctx context.Context, userID, sourceID, sourceType string) error
}
