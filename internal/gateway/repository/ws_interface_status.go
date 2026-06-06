package repository

import (
	"context"
	"database/sql"
)

// WSInterfaceStatusRepository abstracts SQL access for the agent interface
// status-change handlers (cmd/gateway/websocket_interface_handlers.go): the
// current-status read (de-dup gate), the status write-through, and the
// state-change audit insert.
//
// Scope (Phase 2.94): the 3 inline-SQL sites in websocket_interface_handlers.go.
type WSInterfaceStatusRepository interface {
	// GetInterfaceStatusByNameRow returns the current status of an interface
	// by name + agent (Pattern-D).
	GetInterfaceStatusByNameRow(ctx context.Context, interfaceName, agentID string) *sql.Row
	// UpdateInterfaceStatusByName writes a new status; returns sql.Result so
	// the caller can detect a no-match.
	UpdateInterfaceStatusByName(ctx context.Context, newStatus, interfaceName, agentID string) (sql.Result, error)
	// InsertInterfaceStateChangeEvent appends an interface_control_events
	// state-change row (7 values variadic).
	InsertInterfaceStateChangeEvent(ctx context.Context, args ...interface{}) error
}
