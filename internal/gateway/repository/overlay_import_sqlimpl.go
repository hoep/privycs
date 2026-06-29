package repository

import (
	"context"
	"database/sql"
)

// OverlayImportSQL is the production *sql.DB-backed OverlayImportRepository.
type OverlayImportSQL struct {
	db *sql.DB
}

// NewOverlayImportSQL returns an OverlayImportSQL bound to the given *sql.DB.
func NewOverlayImportSQL(db *sql.DB) *OverlayImportSQL {
	return &OverlayImportSQL{db: db}
}

// FindOverlayInterfaceByKeyRow -- findOrCreateInterface lookup. SQL preserved
// verbatim.
func (r *OverlayImportSQL) FindOverlayInterfaceByKeyRow(ctx context.Context, privateKey string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM wireguard_interfaces
		WHERE private_key_encrypted = $1
		  AND interface_type = 'overlay'
		LIMIT 1
	`, privateKey)
}

// InsertImportedOverlayInterfaceRow -- findOrCreateInterface insert. agent_id is
// now passed by the caller ($1, the resolved system agent) instead of a literal
// dev-agent id; remaining args follow ($2 name ... $7 private_key).
func (r *OverlayImportSQL) InsertImportedOverlayInterfaceRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, interface_role,
			listen_port, public_key, address, dns, mtu,
			private_key_encrypted, status,
			obfuscation_enabled, obfuscation_config
		) VALUES (
			$1, $2, 'overlay', 'client',
			$3, '', $4, $5, $6, $7, 'inactive',
			FALSE, NULL
		) RETURNING id
	`, args...)
}

// FindPeerByEndpointRow -- findOrCreatePeer lookup. SQL preserved verbatim.
func (r *OverlayImportSQL) FindPeerByEndpointRow(ctx context.Context, interfaceID int, endpoint string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, network_namespace FROM wireguard_peers
		WHERE interface_id = $1 AND endpoint = $2
		LIMIT 1
	`, interfaceID, endpoint)
}

// SetPeerNamespaceActive -- findOrCreatePeer namespace assignment (both
// sites). SQL preserved verbatim.
func (r *OverlayImportSQL) SetPeerNamespaceActive(ctx context.Context, namespace string, peerID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET network_namespace = $1, is_active = true
		WHERE id = $2
	`, namespace, peerID)
	return err
}

// InsertImportedOverlayPeerRow -- findOrCreatePeer insert. SQL preserved
// verbatim (RETURNING id; encrypted preshared key opaque).
func (r *OverlayImportSQL) InsertImportedOverlayPeerRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, endpoint,
			wg_interface_ip, allowed_ips, persistent_keepalive, is_active,
			peer_type, in_config_file, country_code, preshared_key_encrypted
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, true, 'overlay', true, $8, $9
		) RETURNING id
	`, args...)
}
