package repository

import (
	"context"
	"database/sql"
)

// OverlaySubnetAllocatorSQL is the production *sql.DB-backed
// OverlaySubnetAllocatorRepository.
type OverlaySubnetAllocatorSQL struct {
	db *sql.DB
}

// NewOverlaySubnetAllocatorSQL returns an OverlaySubnetAllocatorSQL bound to
// the given *sql.DB.
func NewOverlaySubnetAllocatorSQL(db *sql.DB) *OverlaySubnetAllocatorSQL {
	return &OverlaySubnetAllocatorSQL{db: db}
}

// GetOverlayConfigForAgentRow -- getOverlayConfigForAgent. SQL preserved
// verbatim.
func (r *OverlaySubnetAllocatorSQL) GetOverlayConfigForAgentRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(overlay_veth_base_subnet::text, '10.200.0.0/16'),
			COALESCE(overlay_veth_prefix_length, 28)
		FROM agent_configurations
		WHERE agent_id = $1
	`, agentID)
}

// GetPeerOverlaySubnetRow -- AllocateSubnetForAgent existing-subnet check.
// SQL preserved verbatim.
func (r *OverlaySubnetAllocatorSQL) GetPeerOverlaySubnetRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT overlay_veth_subnet::text
		FROM wireguard_peers
		WHERE id = $1 AND overlay_veth_subnet IS NOT NULL
	`, peerID)
}

// SetPeerOverlaySubnet -- AllocateSubnetForAgent store. SQL preserved verbatim.
func (r *OverlaySubnetAllocatorSQL) SetPeerOverlaySubnet(ctx context.Context, subnet string, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET overlay_veth_subnet = $1::cidr
		WHERE id = $2
	`, subnet, peerID)
	return err
}

// CountPeersWithOverlaySubnetRow -- findFreeSubnetWithConfig collision check.
// SQL preserved verbatim.
func (r *OverlaySubnetAllocatorSQL) CountPeersWithOverlaySubnetRow(ctx context.Context, subnet string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_peers
		WHERE overlay_veth_subnet = $1::cidr
	`, subnet)
}

// CountPeersOverlappingSubnetRow counts exits whose veth subnet overlaps the
// candidate (contains it, lies in it or equals it). Exact equality was not
// enough once a site's subnet size changed: a new /29 contained existing /30s.
func (r *OverlaySubnetAllocatorSQL) CountPeersOverlappingSubnetRow(ctx context.Context, subnet string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_peers
		WHERE overlay_veth_subnet && $1::cidr
	`, subnet)
}
