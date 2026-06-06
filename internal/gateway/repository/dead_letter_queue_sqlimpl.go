package repository

import (
	"context"
	"database/sql"
)

// DeadLetterQueueSQL is the production *sql.DB-backed
// DeadLetterQueueRepository.
type DeadLetterQueueSQL struct {
	db *sql.DB
}

// NewDeadLetterQueueSQL returns a DeadLetterQueueSQL bound to the given
// *sql.DB.
func NewDeadLetterQueueSQL(db *sql.DB) *DeadLetterQueueSQL {
	return &DeadLetterQueueSQL{db: db}
}

// CancelEntry -- HandleCancelDLQEntry status mutation. SQL preserved verbatim.
func (r *DeadLetterQueueSQL) CancelEntry(ctx context.Context, entryID interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE dead_letter_queue
		SET status = 'cancelled',
		    resolved_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1`, entryID)
	return err
}
