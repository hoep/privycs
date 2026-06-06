package repository

import (
	"context"
	"database/sql"
)

// PeerExpirySQL is the production *sql.DB-backed PeerExpiryRepository.
type PeerExpirySQL struct {
	db *sql.DB
}

// NewPeerExpirySQL returns a PeerExpirySQL bound to the given *sql.DB.
func NewPeerExpirySQL(db *sql.DB) *PeerExpirySQL {
	return &PeerExpirySQL{db: db}
}

// ListExpiredWireGuardPeersRows -- expireWireGuardPeers. SQL preserved verbatim.
func (r *PeerExpirySQL) ListExpiredWireGuardPeersRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id, p.peer_name, p.public_key, p.interface_id, i.interface_name, i.agent_id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.expires_at IS NOT NULL
		  AND p.expires_at < NOW()
		  AND p.is_connected = true
	`)
}

// MarkWireGuardPeerDisconnected -- expireWireGuardPeers update. SQL preserved
// verbatim.
func (r *PeerExpirySQL) MarkWireGuardPeerDisconnected(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET is_connected = false, updated_at = NOW() WHERE id = $1
	`, peerID)
	return err
}

// ListExpiredOpenVPNClientsRows -- expireOpenVPNClients. SQL preserved verbatim.
func (r *PeerExpirySQL) ListExpiredOpenVPNClientsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT c.id, c.client_name, c.interface_id, i.interface_name, i.agent_id
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.expires_at IS NOT NULL
		  AND c.expires_at < NOW()
		  AND c.is_connected = true
	`)
}

// MarkOpenVPNClientDisconnected -- expireOpenVPNClients update. SQL preserved
// verbatim.
func (r *PeerExpirySQL) MarkOpenVPNClientDisconnected(ctx context.Context, clientID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients SET is_connected = false, updated_at = NOW() WHERE id = $1
	`, clientID)
	return err
}

// ListExpiredIPSecConnectionsRows -- expireIPSecConnections. SQL preserved
// verbatim.
func (r *PeerExpirySQL) ListExpiredIPSecConnectionsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT c.id, c.connection_name, c.interface_id, i.interface_name, i.agent_id
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE c.expires_at IS NOT NULL
		  AND c.expires_at < NOW()
		  AND c.is_connected = true
	`)
}

// MarkIPSecConnectionDisconnected -- expireIPSecConnections update. SQL
// preserved verbatim.
func (r *PeerExpirySQL) MarkIPSecConnectionDisconnected(ctx context.Context, connID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections SET is_connected = false, updated_at = NOW() WHERE id = $1
	`, connID)
	return err
}
