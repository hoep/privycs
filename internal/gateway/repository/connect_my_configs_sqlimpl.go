package repository

import (
	"context"
	"database/sql"
)

// ConnectMyConfigsSQL is the production *sql.DB-backed
// ConnectMyConfigsRepository.
type ConnectMyConfigsSQL struct {
	db *sql.DB
}

// NewConnectMyConfigsSQL returns a ConnectMyConfigsSQL bound to the given
// *sql.DB.
func NewConnectMyConfigsSQL(db *sql.DB) *ConnectMyConfigsSQL {
	return &ConnectMyConfigsSQL{db: db}
}

// ListWireGuardConfigsByUserRows -- HandleGetMyConfigs WireGuard branch. SQL
// preserved verbatim.
func (r *ConnectMyConfigsSQL) ListWireGuardConfigsByUserRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT wp.id, COALESCE(wp.peer_name, ''), wi.interface_name, wi.agent_id,
		       COALESCE(split_part(split_part(wp.allowed_ips, ',', 1), '/', 1), ''),
		       COALESCE(wp.last_handshake::text, ''),
		       COALESCE(wi.obfuscation_enabled, false)
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.user_id = $1
		  AND wp.private_key_encrypted IS NOT NULL
		  AND wp.private_key_encrypted != ''
		ORDER BY wi.agent_id, wi.interface_name, wp.peer_name
	`, userID)
}

// ListOpenVPNConfigsByUserRows -- HandleGetMyConfigs OpenVPN branch. SQL
// preserved verbatim.
func (r *ConnectMyConfigsSQL) ListOpenVPNConfigsByUserRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT oc.id, COALESCE(oc.client_name, ''), oi.interface_name, oi.agent_id,
		       COALESCE(oc.static_ip::text, oc.assigned_ip::text, '')
		FROM openvpn_clients oc
		JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
		WHERE oc.user_id = $1
		  AND oc.certificate_revoked = false
		ORDER BY oi.agent_id, oi.interface_name, oc.client_name
	`, userID)
}

// ListIPSecConfigsByUserRows -- HandleGetMyConfigs IPSec branch. SQL preserved
// verbatim.
func (r *ConnectMyConfigsSQL) ListIPSecConfigsByUserRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT ic.id, COALESCE(ic.connection_name, ''), ii.interface_name, ii.agent_id,
		       COALESCE(ic.virtual_ip, '')
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ic.user_id = $1
		ORDER BY ii.agent_id, ii.interface_name, ic.connection_name
	`, userID)
}
