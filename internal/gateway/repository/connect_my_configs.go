package repository

import (
	"context"
	"database/sql"
)

// ConnectMyConfigsRepository serves the per-user "my configs" listing across
// all three protocols (the self-service config download page).
type ConnectMyConfigsRepository interface {
	// ListWireGuardConfigsByUserRows returns the user's WireGuard peer configs
	// (those with an encrypted private key) joined to their interface.
	// Pattern-D row-handoff.
	ListWireGuardConfigsByUserRows(ctx context.Context, userID string) (*sql.Rows, error)
	// ListOpenVPNConfigsByUserRows returns the user's non-revoked OpenVPN
	// client configs joined to their interface. Pattern-D row-handoff.
	ListOpenVPNConfigsByUserRows(ctx context.Context, userID string) (*sql.Rows, error)
	// ListIPSecConfigsByUserRows returns the user's IPSec connections joined to
	// their interface. Pattern-D row-handoff.
	ListIPSecConfigsByUserRows(ctx context.Context, userID string) (*sql.Rows, error)
}
