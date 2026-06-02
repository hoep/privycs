package repository

import (
	"context"
	"database/sql"
)

// SystemConfigKVRepository is a generic key/value accessor over the
// system_config table (used here by the auto-update config load/save).
type SystemConfigKVRepository interface {
	// GetValueRow returns the value column for a key. Pattern-D row-handoff:
	// the caller scans a sql.NullString and treats sql.ErrNoRows / NULL as
	// "no value set".
	GetValueRow(ctx context.Context, key string) *sql.Row

	// UpsertValue inserts-or-updates a key's value, stamping updated_at.
	UpsertValue(ctx context.Context, key, value string) error
}
