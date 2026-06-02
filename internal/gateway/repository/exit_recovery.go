package repository

import (
	"context"
	"database/sql"
)

// ExitRecoveryRepository backs the exit-recovery worker, which finds offline
// overlay exits and reloads their config to restart them. The projections are
// worker-specific, so they live together here.
type ExitRecoveryRepository interface {
	// GetOpenVPNExitConfigRow returns (extra_config, server_hostname, port,
	// protocol) for an OpenVPN overlay exit by name -- the restart config load.
	// Pattern-D row-handoff.
	GetOpenVPNExitConfigRow(ctx context.Context, exitName string) *sql.Row
	// ListOfflineWireGuardExitsRows returns up to 10 offline/unhealthy
	// WireGuard overlay-provider exits with a namespace. Pattern-D row-handoff.
	ListOfflineWireGuardExitsRows(ctx context.Context) (*sql.Rows, error)
	// ListOfflineOpenVPNExitsRows returns up to 10 offline/unhealthy OpenVPN
	// overlay exits with a namespace. Pattern-D row-handoff.
	ListOfflineOpenVPNExitsRows(ctx context.Context) (*sql.Rows, error)
}
