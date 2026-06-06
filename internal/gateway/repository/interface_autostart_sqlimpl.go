package repository

import (
	"context"
	"database/sql"
)

// InterfaceAutostartSQL is the production *sql.DB-backed
// InterfaceAutostartRepository.
type InterfaceAutostartSQL struct {
	db *sql.DB
}

// NewInterfaceAutostartSQL returns an InterfaceAutostartSQL bound to the
// given *sql.DB.
func NewInterfaceAutostartSQL(db *sql.DB) *InterfaceAutostartSQL {
	return &InterfaceAutostartSQL{db: db}
}

// GetInterfaceAutostartDetailsRow -- HandleSetInterfaceAutostart lookup. SQL
// preserved verbatim.
func (r *InterfaceAutostartSQL) GetInterfaceAutostartDetailsRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(interface_role, 'server'),
		       COALESCE(obfuscation_enabled, false)
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID)
}

// SetPeersOverlayAutostart -- HandleSetInterfaceAutostart peer update. SQL
// preserved verbatim.
func (r *InterfaceAutostartSQL) SetPeersOverlayAutostart(ctx context.Context, autostart bool, interfaceID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET overlay_autostart = $1
		WHERE interface_id = $2 AND network_namespace IS NOT NULL
	`, autostart, interfaceID)
	return err
}

// SetInterfaceAutostart -- HandleSetInterfaceAutostart interface update. SQL
// preserved verbatim.
func (r *InterfaceAutostartSQL) SetInterfaceAutostart(ctx context.Context, autostart, systemdEnabled bool, interfaceID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET autostart = $1, systemd_enabled = $2, updated_at = NOW()
		WHERE id = $3
	`, autostart, systemdEnabled, interfaceID)
	return err
}

// ListAutostartInterfacesRows -- HandleGetAutostartInterfaces interfaces. SQL
// preserved verbatim.
func (r *InterfaceAutostartSQL) ListAutostartInterfacesRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, interface_name, interface_role, autostart, systemd_enabled
		FROM wireguard_interfaces
		WHERE agent_id = $1 AND autostart = true
		ORDER BY interface_name
	`, agentID)
}

// ListAutostartOverlayPeersRows -- HandleGetAutostartInterfaces peers. SQL
// preserved verbatim.
func (r *InterfaceAutostartSQL) ListAutostartOverlayPeersRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id, p.peer_name, i.interface_name, p.overlay_autostart
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1 AND p.overlay_autostart = true AND p.network_namespace IS NOT NULL
		ORDER BY p.peer_name
	`, agentID)
}

// ListAutostartOverlayPeerConfigsRows -- GetAutostartOverlayPeersForAgent.
// SQL preserved verbatim. Encrypted key columns pass through opaquely.
func (r *InterfaceAutostartSQL) ListAutostartOverlayPeerConfigsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			p.id, p.peer_name, p.interface_id, i.interface_name,
			p.public_key, p.endpoint, p.allowed_ips, p.persistent_keepalive,
			p.network_namespace, p.overlay_veth_subnet::text,
			p.private_key_encrypted, p.preshared_key_encrypted,
			COALESCE(p.wg_interface_ip, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND p.overlay_autostart = true
		  AND i.interface_role = 'overlay_providers'
		ORDER BY p.peer_name
	`, agentID)
}
