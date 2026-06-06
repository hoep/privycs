package repository

import (
	"context"
	"database/sql"
)

// WGClientConfigSQL is the production *sql.DB-backed WGClientConfigRepository.
type WGClientConfigSQL struct {
	db *sql.DB
}

// NewWGClientConfigSQL returns a WGClientConfigSQL bound to the given *sql.DB.
func NewWGClientConfigSQL(db *sql.DB) *WGClientConfigSQL {
	return &WGClientConfigSQL{db: db}
}

// GetWGClientConfigDataRow -- handleGetPeerClientConfig projection. SQL
// preserved verbatim (encrypted key columns opaque).
func (r *WGClientConfigSQL) GetWGClientConfigDataRow(ctx context.Context, peerID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.peer_type,
			p.private_key_encrypted,
			p.public_key,
			p.allowed_ips,
			p.wg_interface_ip,
			p.peer_networks,
			p.server_networks,
			p.preshared_key_encrypted,
			p.persistent_keepalive,
			p.obfuscation_overrides,
			i.id as interface_id,
			i.interface_name,
			i.address as interface_address,
			i.public_key as server_public_key,
			i.listen_port,
			i.dns,
			i.agent_id,
			i.interface_role,
			COALESCE(i.obfuscation_enabled, false),
			i.obfuscation_config,
			ac.public_fqdn,
			ac.public_ipv4,
			ac.public_ipv6,
			ac.endpoint_preference,
			ac.dns_ipv4_primary,
			ac.dns_ipv4_secondary,
			ac.dns_ipv6_primary,
			ac.dns_ipv6_secondary
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN agent_configurations ac ON i.agent_id = ac.agent_id
		WHERE p.id = $1
	`, peerID)
}

// ListPeerBypassNetworksRows -- overlay-client bypass query. SQL preserved
// verbatim.
func (r *WGClientConfigSQL) ListPeerBypassNetworksRows(ctx context.Context, peerID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network::text
		FROM peer_bypass_networks
		WHERE peer_id = $1 AND enabled = true
		ORDER BY priority DESC, network ASC
	`, peerID)
}

// ListPeerExcludedNetworksRows -- excluded-networks query. SQL preserved
// verbatim.
func (r *WGClientConfigSQL) ListPeerExcludedNetworksRows(ctx context.Context, peerID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network::text
		FROM peer_bypass_networks
		WHERE peer_id = $1 AND network_type = 'excluded' AND enabled = true
		ORDER BY network ASC
	`, peerID)
}
