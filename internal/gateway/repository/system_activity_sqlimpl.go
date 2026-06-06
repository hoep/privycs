package repository

import (
	"context"
	"database/sql"
)

// SystemActivitySQL is the production *sql.DB-backed SystemActivityRepository.
type SystemActivitySQL struct {
	db *sql.DB
}

// NewSystemActivitySQL returns a SystemActivitySQL bound to the given *sql.DB.
func NewSystemActivitySQL(db *sql.DB) *SystemActivitySQL {
	return &SystemActivitySQL{db: db}
}

// InsertEvent -- StoreEvent system-activity insert. SQL preserved verbatim
// (18 values variadic).
func (r *SystemActivitySQL) InsertEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO system_activity_events (
			event_id, event_type, event_category, event_timestamp,
			actor_type, actor_id, actor_username, actor_ip_address,
			target_type, target_id, target_name,
			severity, success, error_message, metadata,
			session_id, request_id, user_agent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`, args...)
	return err
}

// InsertEventIgnoreConflict -- WebSocket handleSystemActivity insert. SQL
// preserved verbatim (12 values variadic, ON CONFLICT DO NOTHING).
func (r *SystemActivitySQL) InsertEventIgnoreConflict(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO system_activity_events (
			event_id, event_type, event_category, event_timestamp,
			actor_type, actor_id, target_type, target_id, target_name,
			severity, success, metadata, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW()
		)
		ON CONFLICT (event_id) DO NOTHING
	`, args...)
	return err
}
