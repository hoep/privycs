package repository

import (
	"context"
	"database/sql"
)

// ConnectEnrollmentSQL is the production *sql.DB-backed
// ConnectEnrollmentRepository.
type ConnectEnrollmentSQL struct {
	db *sql.DB
}

// NewConnectEnrollmentSQL returns a ConnectEnrollmentSQL bound to the given
// *sql.DB.
func NewConnectEnrollmentSQL(db *sql.DB) *ConnectEnrollmentSQL {
	return &ConnectEnrollmentSQL{db: db}
}

// GetInterfaceForEnrollmentRow -- HandleConnectEnroll interface lookup. SQL
// preserved verbatim.
func (r *ConnectEnrollmentSQL) GetInterfaceForEnrollmentRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(address, ''), COALESCE(listen_port, 51820), COALESCE(public_key, '')
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID)
}

// InsertEnrollmentPeerRow -- HandleConnectEnroll peer insert. SQL preserved
// verbatim (RETURNING id; 9 values variadic).
func (r *ConnectEnrollmentSQL) InsertEnrollmentPeerRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, preshared_key_encrypted,
			allowed_ips, persistent_keepalive, peer_type,
			private_key_encrypted, encryption_method,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		RETURNING id
	`, args...)
}

// SetPeerEnrollmentContext -- HandleConnectEnroll context update.
//
// connected_ip and last_seen_ip are inet; server_networks is text. The NULLIF
// guard makes PostgreSQL infer $1 as text, which it cannot COALESCE with an inet
// column -- the statement failed to parse with
// ERROR: COALESCE types text and inet cannot be matched, so no enrolling client
// ever had its IP recorded. The guarded parameter is cast to inet instead of
// casting the columns to text: casting the column would change the comparison
// semantics of every later query against these columns and drop index usage.
// server_networks needs no cast.
func (r *ConnectEnrollmentSQL) SetPeerEnrollmentContext(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET connected_ip = COALESCE(NULLIF($1, '')::inet, connected_ip),
		    last_seen_ip = COALESCE(NULLIF($1, '')::inet, last_seen_ip),
		    server_networks = COALESCE(NULLIF($2, ''), server_networks)
		WHERE id = $3
	`, args...)
	return err
}

// SetPeerRouterMode marks an enrolled peer as a route-only router. It writes the
// advertised downstream subnets to peer_networks (metadata + a hedge against any
// config-sync path that recomputes allowed_ips from wg_interface_ip+peer_networks)
// and sets user_id so buildAccessRuleLines emits the infrastructure-peer ACCEPT.
// NULLIF leaves a column unchanged when the caller passes an empty string.
func (r *ConnectEnrollmentSQL) SetPeerRouterMode(ctx context.Context, peerID int, peerNetworks, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET peer_networks = COALESCE(NULLIF($1, ''), peer_networks),
		    user_id       = COALESCE(NULLIF($2, ''), user_id),
		    updated_at    = NOW()
		WHERE id = $3
	`, peerNetworks, userID, peerID)
	return err
}

// GetAgentIDByPeerRow -- HandleConnectRefresh agent lookup. SQL preserved
// verbatim.
func (r *ConnectEnrollmentSQL) GetAgentIDByPeerRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT i.agent_id FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1
	`, peerID)
}

// GetAgentPublicEndpointRow -- resolveServerEndpoint. SQL preserved verbatim.
func (r *ConnectEnrollmentSQL) GetAgentPublicEndpointRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(public_fqdn, ''), COALESCE(public_ipv4, '')
		FROM agent_configurations WHERE agent_id = $1
	`, agentID)
}

// GetAgentDNSRow -- resolveDNS. SQL preserved verbatim.
func (r *ConnectEnrollmentSQL) GetAgentDNSRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(dns_ipv4_primary, ''), COALESCE(dns_ipv4_secondary, '')
		FROM agent_configurations WHERE agent_id = $1
	`, agentID)
}

// SetPeerOwner assigns an enrolled peer to the user named on its enrollment
// token, so the user's network access grants apply to it.
func (r *ConnectEnrollmentSQL) SetPeerOwner(ctx context.Context, peerID int, userID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE wireguard_peers SET user_id = $1, updated_at = NOW() WHERE id = $2`, userID, peerID)
	return err
}

// UserExists reports whether a user with this id exists.
func (r *ConnectEnrollmentSQL) UserExists(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&exists)
	return exists, err
}
