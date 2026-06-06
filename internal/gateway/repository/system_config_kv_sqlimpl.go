package repository

import (
	"context"
	"database/sql"
)

// SystemConfigKVSQL is the production *sql.DB-backed SystemConfigKVRepository.
type SystemConfigKVSQL struct {
	db *sql.DB
}

// NewSystemConfigKVSQL returns a SystemConfigKVSQL bound to the given *sql.DB.
func NewSystemConfigKVSQL(db *sql.DB) *SystemConfigKVSQL {
	return &SystemConfigKVSQL{db: db}
}

// GetValueRow -- loadAutoUpdateConfig read. SQL preserved verbatim.
func (r *SystemConfigKVSQL) GetValueRow(ctx context.Context, key string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT value FROM system_config WHERE key = $1`, key)
}

// UpsertValue -- saveAutoUpdateConfig write. SQL preserved verbatim.
func (r *SystemConfigKVSQL) UpsertValue(ctx context.Context, key, value string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO system_config (key, value, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (key) DO UPDATE SET value = $2, updated_at = NOW()
	`, key, value)
	return err
}
