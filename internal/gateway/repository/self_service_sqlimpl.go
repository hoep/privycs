package repository

import (
	"context"
	"database/sql"
)

// SelfServiceSQL is the production *sql.DB-backed SelfServiceRepository.
type SelfServiceSQL struct {
	db *sql.DB
}

// NewSelfServiceSQL returns a SelfServiceSQL bound to the given *sql.DB.
func NewSelfServiceSQL(db *sql.DB) *SelfServiceSQL {
	return &SelfServiceSQL{db: db}
}

// UpdateOwnProfile -- HandleSelfUpdateProfile. SQL preserved verbatim
// (COALESCE(NULLIF($n,”)) keep-on-empty semantics).
func (r *SelfServiceSQL) UpdateOwnProfile(ctx context.Context, firstName, lastName, email, userID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET first_name = COALESCE(NULLIF($1, ''), first_name),
		last_name = COALESCE(NULLIF($2, ''), last_name),
		email = COALESCE(NULLIF($3, ''), email),
		updated_at = CURRENT_TIMESTAMP WHERE id = $4`,
		firstName, lastName, email, userID)
	return err
}

// UpdateOwnPassword -- HandleSelfChangePassword. SQL preserved verbatim.
func (r *SelfServiceSQL) UpdateOwnPassword(ctx context.Context, hashedPassword, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET password_hash = $1, password_changed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		hashedPassword, userID)
	return err
}

// ListOwnWireGuardDevicesRows -- HandleSelfDevices WG branch.
func (r *SelfServiceSQL) ListOwnWireGuardDevicesRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT wp.id, wp.peer_name, wp.public_key, wp.allowed_ips, wp.is_connected,
			wp.last_handshake, wi.interface_name, wi.agent_id
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.user_id = $1
		ORDER BY wp.peer_name`, userID)
}

// ListOwnIPSecDevicesRows -- HandleSelfDevices IPSec branch.
func (r *SelfServiceSQL) ListOwnIPSecDevicesRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT ic.id, ic.connection_name, ic.is_connected, ic.virtual_ip,
			ii.interface_name, ii.agent_id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.user_id = $1
		ORDER BY ic.connection_name`, userID)
}

// ListOwnSessionsRows -- HandleSelfSessions.
func (r *SelfServiceSQL) ListOwnSessionsRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, ip_address, user_agent, created_at, last_activity
		FROM user_sessions
		WHERE user_id = $1 AND revoked = false
		ORDER BY last_activity DESC`, userID)
}

// RevokeOwnSession -- HandleSelfRevokeSession. SQL preserved verbatim
// (id-or-token match). Returns rows affected.
func (r *SelfServiceSQL) RevokeOwnSession(ctx context.Context, sessionID, userID string) (int64, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE user_sessions SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE (id::text = $1 OR session_token = $1) AND user_id = $2`, sessionID, userID)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return n, nil
}

// GetOwnPeerConfigRow -- HandleSelfDeviceConfig peer lookup. SQL
// preserved verbatim including the duplicated allowed_ips projection and
// the correlated agent_hostname subquery.
func (r *SelfServiceSQL) GetOwnPeerConfigRow(ctx context.Context, deviceID int, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT wp.peer_name, wp.private_key_encrypted, wp.preshared_key_encrypted,
			wp.allowed_ips, wp.allowed_ips,
			wi.interface_name, wi.agent_id, wi.dns, wi.listen_port, wi.address,
			(SELECT ac.agent_hostname FROM agent_configurations ac WHERE ac.agent_id = wi.agent_id LIMIT 1)
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.id = $1 AND wp.user_id = $2`, deviceID, userID)
}

// GetServerPublicKeyRow -- HandleSelfDeviceConfig server-key lookup.
func (r *SelfServiceSQL) GetServerPublicKeyRow(ctx context.Context, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT public_key FROM wireguard_interfaces WHERE interface_name = $1 AND agent_id = $2`,
		interfaceName, agentID)
}
