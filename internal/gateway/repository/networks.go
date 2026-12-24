package repository

import (
	"context"
	"database/sql"
)

// NetworksRepository covers SQL against the `networks` table -- a
// cross-cutting registry of CIDRs (VPN subnets, agent-discovered
// LANs, manually-added entries) used by the routing / access-control
// engines.
//
// Scope (Phase 2.4): three methods covering four inline SQL sites
// across cmd/gateway/ipsec_interfaces_api.go (ensureVPNNetwork) and
// cmd/gateway/route_discovery_handler.go.
//
// The richer routing_repository.go and access_control_repository.go
// files already form `*_repository.go`-style seams in package main and
// touch the same table with different shapes; consolidating them is
// service-layer (Phase 3) work, not pure-move material.
type NetworksRepository interface {
	// FindIDByCIDR returns the id of the existing networks row that
	// matches the given network_cidr. The LIMIT 1 is preserved so
	// duplicates (which the schema doesn't enforce against) resolve
	// to a single id. Returns sql.ErrNoRows when the CIDR is not yet
	// registered -- callers branch on that to decide insert vs update.
	FindIDByCIDR(ctx context.Context, networkCIDR string) (string, error)

	// VPNNetworkState tells whether the subnet of a VPN interface is in the
	// catalog, or was there under this name and has been deleted.
	VPNNetworkState(ctx context.Context, networkCIDR, networkName string) (listed, deleted bool, err error)

	// MoveVPNNetwork gives the entry of a VPN interface its new subnet and
	// reports whether there was one.
	MoveVPNNetwork(ctx context.Context, networkName, agentID, networkCIDR string) (bool, error)

	// InsertVPNNetwork creates a networks row with a hard-coded
	// network_type = 'vpn_subnet' and discovered_by_agent = $4. Used
	// by ensureVPNNetwork to register a freshly-created VPN subnet.
	// Note: this differs from the discovery-handler INSERT (which
	// returns the new id via RETURNING and parameterizes network_type)
	// -- the two will live as distinct methods until Phase 3 service
	// extraction unifies the call sites.
	InsertVPNNetwork(ctx context.Context, networkName, networkCIDR, description, discoveredByAgent string) error

	// ListCIDRsAndNamesRows returns *sql.Rows for every networks row,
	// projecting (network_cidr, network_name). Used by the overlay
	// peer-bypass enumerator to build a CIDR->name map for UI
	// labelling -- no filter is applied since the consumer materializes
	// the full table into a map. Pattern-D row-handoff: caller owns
	// Close() and per-row Scan.
	ListCIDRsAndNamesRows(ctx context.Context) (*sql.Rows, error)

	// InsertDiscoveredNetworkRow inserts an agent-discovered network and
	// returns its id (Pattern-D RETURNING; 6 values variadic). Distinct from
	// InsertVPNNetwork: includes network_type + is_active and returns the id
	// (route_discovery_handler.go storeDiscoveredNetwork).
	InsertDiscoveredNetworkRow(ctx context.Context, args ...interface{}) *sql.Row
}
