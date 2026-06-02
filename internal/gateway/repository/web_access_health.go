package repository

import (
	"context"
	"database/sql"
)

// WebAccessHealthRepository records web-access resource health-check history.
type WebAccessHealthRepository interface {
	// InsertHealthHistory appends a web_access_health_history row for a
	// resource.
	InsertHealthHistory(ctx context.Context, resourceID int, status string, responseMs int, errMsg string) error
	// ListHealthHistoryRows returns the most recent health-check rows for a
	// resource (status, response_ms, COALESCE(error_message,''), checked_at),
	// newest first, capped at limit. Pattern-D row-handoff.
	ListHealthHistoryRows(ctx context.Context, resourceID, limit int) (*sql.Rows, error)
}
