package repository

import (
	"context"
	"database/sql"
)

// WGClientConfigRepository abstracts SQL access for WireGuard client config
// generation (cmd/gateway/wireguard_client_config.go): the full peer+
// interface+agent config projection and the per-peer bypass / excluded
// network reads.
//
// Encrypted private/preshared key columns are scanned then decrypted by the
// handler; the repository hands them back as opaque blobs.
//
// Scope (Phase 2.92): the 3 inline-SQL sites in wireguard_client_config.go.
type WGClientConfigRepository interface {
	// GetWGClientConfigDataRow returns the full peer + interface + agent
	// projection used to render a client .conf (Pattern-D).
	GetWGClientConfigDataRow(ctx context.Context, peerID string) *sql.Row
	// ListPeerBypassNetworksRows returns enabled bypass networks for an
	// overlay client, ordered by priority (Pattern-D).
	ListPeerBypassNetworksRows(ctx context.Context, peerID string) (*sql.Rows, error)
	// ListPeerExcludedNetworksRows returns enabled network_type='excluded'
	// networks for a peer (Pattern-D).
	ListPeerExcludedNetworksRows(ctx context.Context, peerID string) (*sql.Rows, error)
}
