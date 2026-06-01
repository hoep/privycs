package repository

import (
	"context"
	"database/sql"
)

// OverlaySubnetAllocatorRepository abstracts SQL access for the overlay veth
// subnet allocator (cmd/gateway/overlay_subnet_allocator.go): the per-agent
// overlay config, the per-peer allocated subnet read/write, and the
// in-use-subnet collision check.
//
// Scope (Phase 2.61): the 4 inline-SQL sites in overlay_subnet_allocator.go.
type OverlaySubnetAllocatorRepository interface {
	// GetOverlayConfigForAgentRow returns (overlay_veth_base_subnet,
	// overlay_veth_prefix_length) for an agent, with COALESCE defaults
	// (Pattern-D; ErrNoRows => caller uses hard defaults).
	GetOverlayConfigForAgentRow(ctx context.Context, agentID string) *sql.Row
	// GetPeerOverlaySubnetRow returns a peer's allocated overlay_veth_subnet
	// if one exists (Pattern-D).
	GetPeerOverlaySubnetRow(ctx context.Context, peerID int) *sql.Row
	// SetPeerOverlaySubnet persists an allocated subnet on a peer.
	SetPeerOverlaySubnet(ctx context.Context, subnet string, peerID int) error
	// CountPeersWithOverlaySubnetRow returns the number of peers already
	// using a candidate subnet, for collision detection (Pattern-D).
	CountPeersWithOverlaySubnetRow(ctx context.Context, subnet string) *sql.Row
}
