package repository

import (
	"context"
	"database/sql"
)

// WebAccessHealthSQL is the production *sql.DB-backed
// WebAccessHealthRepository.
type WebAccessHealthSQL struct {
	db *sql.DB
}

// NewWebAccessHealthSQL returns a WebAccessHealthSQL bound to the given
// *sql.DB.
func NewWebAccessHealthSQL(db *sql.DB) *WebAccessHealthSQL {
	return &WebAccessHealthSQL{db: db}
}

// InsertHealthHistory -- recordHealthHistory. SQL preserved verbatim.
func (r *WebAccessHealthSQL) InsertHealthHistory(ctx context.Context, resourceID int, status string, responseMs int, errMsg string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO web_access_health_history (resource_id, status, response_ms, error_message)
		VALUES ($1, $2, $3, $4)
	`, resourceID, status, responseMs, errMsg)
	return err
}

// ListHealthHistoryRows -- web-access health-history list. SQL preserved
// verbatim.
func (r *WebAccessHealthSQL) ListHealthHistoryRows(ctx context.Context, resourceID, limit int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT status, response_ms, COALESCE(error_message, ''), checked_at
		FROM web_access_health_history
		WHERE resource_id = $1
		ORDER BY checked_at DESC
		LIMIT $2
	`, resourceID, limit)
}
