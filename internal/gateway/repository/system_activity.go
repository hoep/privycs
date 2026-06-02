package repository

import "context"

// SystemActivityRepository appends audit rows to system_activity_events.
type SystemActivityRepository interface {
	// InsertEvent writes one system_activity_events row. The 18 column values
	// are passed variadically because the SystemActivityEvent struct (with its
	// nullString helpers applied) lives in package main.
	InsertEvent(ctx context.Context, args ...interface{}) error
	// InsertEventIgnoreConflict writes one system_activity_events row using the
	// 12-column projection emitted by the WebSocket system-activity handler,
	// skipping rows whose event_id already exists (ON CONFLICT DO NOTHING). The
	// values are passed variadically because the inbound message struct lives in
	// package main.
	InsertEventIgnoreConflict(ctx context.Context, args ...interface{}) error
}
