package repository

import (
	"context"
	"database/sql"
)

// A device's access has ended when its time ran out or its user was
// deactivated. The built-in 'system' user owns the site-to-site peers and
// never counts as deactivated. Alias p is a WireGuard peer, c an OpenVPN or
// IPSec client.
const (
	peerOwnerDisabled = `EXISTS (SELECT 1 FROM users o WHERE o.id = p.user_id AND o.id <> 'system' AND o.is_active = false)`
	peerAccessEnded   = `(COALESCE(p.expires_at < NOW(), false) OR ` + peerOwnerDisabled + `)`

	clientOwnerDisabled = `EXISTS (SELECT 1 FROM users o WHERE o.id = c.user_id AND o.id <> 'system' AND o.is_active = false)`
	clientAccessEnded   = `(COALESCE(c.expires_at < NOW(), false) OR ` + clientOwnerDisabled + `)`
)

// PeerExpirySQL is the production *sql.DB-backed PeerExpiryRepository.
type PeerExpirySQL struct {
	db *sql.DB
}

// NewPeerExpirySQL returns a PeerExpirySQL bound to the given *sql.DB.
func NewPeerExpirySQL(db *sql.DB) *PeerExpirySQL {
	return &PeerExpirySQL{db: db}
}

// ListExpiredWireGuardPeersRows lists peers whose access has ended and that are
// still on their interface, connected or not. Exits have no peer entry of
// their own there.
func (r *PeerExpirySQL) ListExpiredWireGuardPeersRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id, p.peer_name, p.public_key, p.interface_id, i.interface_name, i.agent_id, `+peerOwnerDisabled+`
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE `+peerAccessEnded+`
		  AND (p.is_connected = true OR p.in_config_file = true)
		  AND COALESCE(i.interface_role, '') <> 'overlay_providers'
	`)
}

// MarkWireGuardPeerExpired records that the site has removed the peer.
func (r *PeerExpirySQL) MarkWireGuardPeerExpired(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET is_connected = false, in_config_file = false, access_suspended = true, updated_at = NOW() WHERE id = $1
	`, peerID)
	return err
}

// ListRestorableWireGuardPeersRows lists the peers the gateway took off their
// interface whose access is valid again.
func (r *PeerExpirySQL) ListRestorableWireGuardPeersRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id FROM wireguard_peers p
		WHERE p.access_suspended AND NOT `+peerAccessEnded+` AND COALESCE(p.pending_deletion, false) = false
		ORDER BY p.id
	`)
}

// MarkWireGuardPeerRestored records that the peer is on its interface again.
func (r *PeerExpirySQL) MarkWireGuardPeerRestored(ctx context.Context, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET in_config_file = true, access_suspended = false, updated_at = NOW() WHERE id = $1
	`, peerID)
	return err
}

// ListExpiredOpenVPNClientsRows lists clients whose access has ended and whose
// site does not refuse them yet, and those that are connected all the same.
func (r *PeerExpirySQL) ListExpiredOpenVPNClientsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT c.id, c.client_name, c.interface_id, i.interface_name, i.agent_id, `+clientOwnerDisabled+`
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE `+clientAccessEnded+`
		  AND (c.is_connected = true OR NOT c.access_suspended)
	`)
}

// MarkOpenVPNClientDisconnected records that the site refuses the client.
func (r *PeerExpirySQL) MarkOpenVPNClientDisconnected(ctx context.Context, clientID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients SET is_connected = false, access_suspended = true, updated_at = NOW() WHERE id = $1
	`, clientID)
	return err
}

// ListRestorableOpenVPNClientsRows lists the refused clients whose access is
// valid again.
func (r *PeerExpirySQL) ListRestorableOpenVPNClientsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT c.id, i.agent_id FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.access_suspended AND NOT `+clientAccessEnded+`
		ORDER BY c.id
	`)
}

// MarkOpenVPNClientRestored records that the site accepts the client again.
func (r *PeerExpirySQL) MarkOpenVPNClientRestored(ctx context.Context, clientID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients SET access_suspended = false, updated_at = NOW() WHERE id = $1
	`, clientID)
	return err
}

// ListExpiredIPSecConnectionsRows lists connected clients whose access has
// ended. The site refuses the others by its revocation list, which follows
// the same rule (ListSiteCertificatesForCRLRows).
func (r *PeerExpirySQL) ListExpiredIPSecConnectionsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT c.id, `+clientOwnerDisabled+`
		FROM ipsec_connections c
		WHERE `+clientAccessEnded+`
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
