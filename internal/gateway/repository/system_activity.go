package repository

import "context"

// SystemActivityRepository appends audit rows to system_activity_events.
type SystemActivityRepository interface {
	// InsertEvent writes one system_activity_events row. The 18 column values
	// are passed variadically because the SystemActivityEvent struct (with its
	// nullString helpers applied) lives in package main.
	InsertEvent(ctx context.Context, args ...interface{}) error
}
