package repository

import (
	"context"
	"database/sql"
)

// OverlayNamespaceAPISQL is the production *sql.DB-backed
// OverlayNamespaceAPIRepository.
type OverlayNamespaceAPISQL struct {
	db *sql.DB
}

// NewOverlayNamespaceAPISQL returns an OverlayNamespaceAPISQL bound to the
// given *sql.DB.
func NewOverlayNamespaceAPISQL(db *sql.DB) *OverlayNamespaceAPISQL {
	return &OverlayNamespaceAPISQL{db: db}
}

// GetPeerNamespaceRow -- HandleActivatePeer lookup. SQL preserved verbatim.
func (r *OverlayNamespaceAPISQL) GetPeerNamespaceRow(ctx context.Context, peerID, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT network_namespace
		FROM wireguard_peers
		WHERE id = $1 AND interface_id = $2
	`, peerID, interfaceID)
}

// GetPeerInterfaceIDRow -- HandleDeactivatePeer lookup. SQL preserved verbatim.
func (r *OverlayNamespaceAPISQL) GetPeerInterfaceIDRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT interface_id
		FROM wireguard_peers
		WHERE id = $1
	`, peerID)
}

// ListOverlayNamespacesRows -- HandleListNamespaces. SQL preserved verbatim.
func (r *OverlayNamespaceAPISQL) ListOverlayNamespacesRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.network_namespace,
			p.country_code,
			p.endpoint,
			p.interface_id,
			p.is_active
		FROM wireguard_peers p
		WHERE p.peer_type = 'overlay'
		  AND p.network_namespace IS NOT NULL
		  AND p.network_namespace != ''
		ORDER BY p.id
	`)
}

// GetNamespaceStatusRow -- HandleGetNamespaceStatus. SQL preserved verbatim.
func (r *OverlayNamespaceAPISQL) GetNamespaceStatusRow(ctx context.Context, namespace string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, p.interface_id, p.peer_name, COALESCE(p.health_status, 'offline')
		FROM wireguard_peers p
		WHERE p.network_namespace = $1
	`, namespace)
}

// UpdatePeerNamespaceSync -- HandleSyncNamespaces write-back. SQL preserved
// verbatim.
func (r *OverlayNamespaceAPISQL) UpdatePeerNamespaceSync(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET overlay_autostart = $1,
		    overlay_config_hash = $2,
		    overlay_namespace_status = $3,
		    overlay_last_sync = NOW()
		WHERE id = $4
	`, args...)
	return err
}

// ListAgentOverlayPeerNamesRows -- HandleSyncNamespaces valid-names query. SQL
// preserved verbatim.
func (r *OverlayNamespaceAPISQL) ListAgentOverlayPeerNamesRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.peer_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.peer_name IS NOT NULL
		  AND p.peer_name != ''
	`, agentID)
}

// ListAgentAutostartPeerConfigsRows -- HandleGetAutostartPeers. SQL preserved
// verbatim (private_key column is opaque, handed to the agent).
func (r *OverlayNamespaceAPISQL) ListAgentAutostartPeerConfigsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.interface_id,
			p.endpoint,
			p.public_key,
			p.persistent_keepalive,
			COALESCE(p.private_key_encrypted, i.private_key_encrypted) as private_key,
			COALESCE(NULLIF(p.wg_interface_ip, ''), p.allowed_ips) as address,
			i.dns,
			i.mtu,
			p.overlay_config_hash
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.overlay_autostart = true
		  AND p.peer_name IS NOT NULL
		  AND p.peer_name != ''
	`, agentID)
}
