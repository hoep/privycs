package repository

import (
	"context"
	"database/sql"
)

// UnifiedInterfaceGetRepository backs the unified "get interface by id"
// endpoint, which probes each protocol table in turn. The projections are
// endpoint-specific (the unified DTO column order), so they live together
// here rather than in the per-protocol repos.
type UnifiedInterfaceGetRepository interface {
	// GetWireGuardInterfaceRow returns the 22-col wireguard_interfaces DTO
	// projection for an id (Pattern-D row-handoff).
	GetWireGuardInterfaceRow(ctx context.Context, id int) *sql.Row
	// GetOpenVPNInterfaceRow returns the 11-col openvpn_interfaces DTO
	// projection for an id (Pattern-D row-handoff).
	GetOpenVPNInterfaceRow(ctx context.Context, id int) *sql.Row
	// GetIPSecInterfaceRow returns the 9-col ipsec_interfaces DTO projection
	// for an id (Pattern-D row-handoff).
	GetIPSecInterfaceRow(ctx context.Context, id int) *sql.Row
}
