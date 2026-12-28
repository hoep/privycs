package repository

import (
	"context"
	"database/sql"
)

// ExitRecoveryRepository backs the exit-recovery worker, which finds offline
// overlay exits and the site they run on.
type ExitRecoveryRepository interface {
	// ListOfflineWireGuardExitsRows returns up to 10 offline/unhealthy
	// WireGuard overlay-provider exits with a namespace. Pattern-D row-handoff.
	ListOfflineWireGuardExitsRows(ctx context.Context) (*sql.Rows, error)
	// ListOfflineOpenVPNExitsRows returns up to 10 offline/unhealthy OpenVPN
	// overlay exits with a namespace. Pattern-D row-handoff.
	ListOfflineOpenVPNExitsRows(ctx context.Context) (*sql.Rows, error)
}
