package repository

import (
	"context"
	"database/sql"
)

// RollbackManagerSQL is the production *sql.DB-backed
// RollbackManagerRepository.
type RollbackManagerSQL struct {
	db *sql.DB
}

// NewRollbackManagerSQL returns a RollbackManagerSQL bound to the given
// *sql.DB.
func NewRollbackManagerSQL(db *sql.DB) *RollbackManagerSQL {
	return &RollbackManagerSQL{db: db}
}

// InsertConfigSnapshot -- saveSnapshotToDB. SQL preserved verbatim (13 values
// variadic).
func (r *RollbackManagerSQL) InsertConfigSnapshot(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO config_snapshots (
			id, command_id, agent_id, snapshot_type, resource_id, resource_name,
			config_before, config_after, rollback_status,
			created_at, created_by_user_id, created_by_username, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		)
	`, args...)
	return err
}

// UpdateConfigSnapshot -- updateSnapshotInDB. SQL preserved verbatim (6 values
// variadic).
func (r *RollbackManagerSQL) UpdateConfigSnapshot(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE config_snapshots SET
			rollback_status = $1,
			applied_at = $2,
			rolled_back_at = $3,
			rollback_reason = $4,
			rollback_error = $5
		WHERE id = $6
	`, args...)
	return err
}

// GetConfigSnapshotRow -- loadSnapshotFromDB. SQL preserved verbatim.
func (r *RollbackManagerSQL) GetConfigSnapshotRow(ctx context.Context, snapshotID interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			id, command_id, agent_id, snapshot_type, resource_id, resource_name,
			config_before, config_after, rollback_status,
			created_at, applied_at, rolled_back_at,
			rollback_reason, rollback_error,
			metadata, created_by_user_id, created_by_username, deleted_at
		FROM config_snapshots
		WHERE id = $1 AND deleted_at IS NULL
	`, snapshotID)
}
