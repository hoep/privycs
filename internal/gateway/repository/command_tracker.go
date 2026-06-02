package repository

import (
	"context"
	"database/sql"
)

// CommandTrackerRepository persists the agent-command lifecycle rows in the
// commands table (insert on create, update on state change, load active on
// startup) backing the gateway CommandTracker.
type CommandTrackerRepository interface {
	// InsertCommand writes a new commands row (17 values variadic).
	InsertCommand(ctx context.Context, args ...interface{}) error
	// UpdateCommand patches the lifecycle columns of a commands row by id
	// (11 values variadic, id last).
	UpdateCommand(ctx context.Context, args ...interface{}) error
	// ListActiveCommandsRows returns the not-deleted pending/acknowledged/
	// executing commands ordered newest-first, limited (Pattern-D row-handoff;
	// the rich scan struct lives in package main).
	ListActiveCommandsRows(ctx context.Context, limit int) (*sql.Rows, error)
}
