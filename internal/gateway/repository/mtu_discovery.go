package repository

import (
	"context"
	"database/sql"
)

// MTUDiscoveryRepository backs the MTU-discovery API, which lists every
// interface+member of an agent across all three protocols so the UI can probe
// path MTU per tunnel. The projections are endpoint-specific (the MTU-discovery
// DTO column order), so they live together here -- mirroring
// UnifiedInterfaceGetRepository / GeoGraphRepository.
type MTUDiscoveryRepository interface {
	// ListWireGuardInterfacesWithPeersRows returns the agent's WireGuard
	// interfaces left-joined to their peers. Pattern-D row-handoff.
	ListWireGuardInterfacesWithPeersRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListOpenVPNInterfacesWithClientsRows returns the agent's OpenVPN
	// interfaces left-joined to their clients. Pattern-D row-handoff.
	ListOpenVPNInterfacesWithClientsRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListIPSecInterfacesWithConnectionsRows returns the agent's IPSec
	// interfaces left-joined to their connections. Pattern-D row-handoff.
	ListIPSecInterfacesWithConnectionsRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
