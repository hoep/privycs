package repository

import (
	"context"
	"database/sql"
)

// OverlayEndpointHistoryRepository backs the overlay exit health-change audit
// path: it resolves an exit peer's details (by name, across WireGuard and
// OpenVPN overlay tables) and appends an overlay_endpoint_history row.
type OverlayEndpointHistoryRepository interface {
	// GetWireGuardExitDetailsRow returns (peer id, endpoint, country, agent_id)
	// for a WireGuard overlay exit by peer name. Pattern-D row-handoff.
	GetWireGuardExitDetailsRow(ctx context.Context, peerName string) *sql.Row
	// GetOpenVPNExitDetailsRow returns (exit id, endpoint, country, agent_id)
	// for an OpenVPN overlay exit by exit name. Pattern-D row-handoff.
	GetOpenVPNExitDetailsRow(ctx context.Context, exitName string) *sql.Row
	// InsertHealthChangeEvent appends one overlay_endpoint_history row (10 values
	// variadic; created_at defaults to NOW()).
	InsertHealthChangeEvent(ctx context.Context, args ...interface{}) error
}
