package repository

import "context"

// DeadLetterQueueRepository owns the admin mutations against the
// dead_letter_queue table.
type DeadLetterQueueRepository interface {
	// CancelEntry marks a dead_letter_queue entry cancelled and stamps the
	// resolved/updated timestamps. entryID is taken as interface{} so the
	// caller's uuid.UUID binds verbatim without coupling the repository to a
	// UUID library.
	CancelEntry(ctx context.Context, entryID interface{}) error
}
