package repository

import (
	"context"
	"database/sql"
)

// MTUFixRepository abstracts SQL access for the MTU-fix API
// (cmd/gateway/mtu_fix_api.go): the per-protocol interface enumerations and
// the wireguard_interfaces MTU update.
//
// Scope (Phase 2.83): the 4 inline-SQL sites in mtu_fix_api.go.
type MTUFixRepository interface {
	// ListAgentWGInterfacesForMTURows returns (interface_name,
	// interface_role, mtu) for an agent's WireGuard interfaces (Pattern-D).
	ListAgentWGInterfacesForMTURows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAgentOpenVPNInterfacesForMTURows returns (interface_name,
	// interface_role) for an agent's OpenVPN interfaces (Pattern-D).
	ListAgentOpenVPNInterfacesForMTURows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAgentIPSecInterfacesForMTURows returns (interface_name,
	// interface_role) for an agent's IPSec interfaces (Pattern-D).
	ListAgentIPSecInterfacesForMTURows(ctx context.Context, agentID string) (*sql.Rows, error)
	// UpdateInterfaceMTU writes a new MTU on a wireguard interface, scoped by
	// agent + interface_name; returns sql.Result for RowsAffected.
	UpdateInterfaceMTU(ctx context.Context, newMTU int, agentID, interfaceName string) (sql.Result, error)

	// InterfaceExists reports whether the site has a WireGuard interface of that name.
	InterfaceExists(ctx context.Context, agentID, interfaceName string) (bool, error)
}
