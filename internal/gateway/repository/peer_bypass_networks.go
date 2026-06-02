package repository

import (
	"context"
	"database/sql"
)

// PeerBypassNetworksRepository reads the peer_bypass_networks table that backs
// the CSV reconstruction used for Agent WebSocket backwards compatibility.
type PeerBypassNetworksRepository interface {
	// ListEnabledNetworksRows returns the enabled bypass networks for a peer,
	// ordered by priority then network. The caller scans the single text
	// column into a CSV.
	ListEnabledNetworksRows(ctx context.Context, peerID int) (*sql.Rows, error)
}
