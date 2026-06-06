package repository

import (
	"context"
	"database/sql"
)

// PeerBypassNetworksSQL is the production *sql.DB-backed
// PeerBypassNetworksRepository.
type PeerBypassNetworksSQL struct {
	db *sql.DB
}

// NewPeerBypassNetworksSQL returns a PeerBypassNetworksSQL bound to the given
// *sql.DB.
func NewPeerBypassNetworksSQL(db *sql.DB) *PeerBypassNetworksSQL {
	return &PeerBypassNetworksSQL{db: db}
}

// ListEnabledNetworksRows -- GetPeerBypassNetworksCSV. SQL preserved verbatim.
func (r *PeerBypassNetworksSQL) ListEnabledNetworksRows(ctx context.Context, peerID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network::text
		FROM peer_bypass_networks
		WHERE peer_id = $1 AND enabled = true
		ORDER BY priority DESC, network ASC
	`, peerID)
}
