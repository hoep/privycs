package repository

import (
	"context"
	"database/sql"
)

// CommandTrackerSQL is the production *sql.DB-backed CommandTrackerRepository.
type CommandTrackerSQL struct {
	db *sql.DB
}

// NewCommandTrackerSQL returns a CommandTrackerSQL bound to the given *sql.DB.
func NewCommandTrackerSQL(db *sql.DB) *CommandTrackerSQL {
	return &CommandTrackerSQL{db: db}
}

// InsertCommand -- CommandTracker insert. SQL preserved verbatim (17 values
// variadic).
func (r *CommandTrackerSQL) InsertCommand(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO commands (
			id, command_type, command_payload, agent_id, interface_id, peer_id,
			state, COALESCE(initiated_by_user_id, ''), initiated_by_username,
			created_at, acknowledgment_timeout_ms, execution_timeout_ms,
			retry_count, max_retries, parent_command_id, metadata, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
		)
	`, args...)
	return err
}

// UpdateCommand -- updateCommandInDB. SQL preserved verbatim (11 values
// variadic, id last).
func (r *CommandTrackerSQL) UpdateCommand(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE commands SET
			state = $1,
			acknowledged_at = $2,
			executing_at = $3,
			completed_at = $4,
			success = $5,
			error_message = $6,
			result_data = $7,
			pre_state = $8,
			post_state = $9,
			updated_at = $10
		WHERE id = $11
	`, args...)
	return err
}

// ListActiveCommandsRows -- LoadCommandsFromDB. SQL preserved verbatim.
func (r *CommandTrackerSQL) ListActiveCommandsRows(ctx context.Context, limit int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			id, command_type, command_payload, agent_id, interface_id, peer_id,
			state, COALESCE(initiated_by_user_id, ''), initiated_by_username,
			created_at, acknowledged_at, executing_at, completed_at,
			acknowledgment_timeout_ms, execution_timeout_ms,
			success, error_message, result_data, pre_state, post_state,
			retry_count, max_retries, parent_command_id, metadata,
			deleted_at, updated_at
		FROM commands
		WHERE deleted_at IS NULL
		  AND state IN ('pending', 'acknowledged', 'executing')
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
}
