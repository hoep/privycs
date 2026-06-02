package repository

import (
	"context"
	"database/sql"
)

// OverlayWGConfigSQL is the production *sql.DB-backed OverlayWGConfigRepository.
type OverlayWGConfigSQL struct {
	db *sql.DB
}

// NewOverlayWGConfigSQL returns an OverlayWGConfigSQL bound to the given
// *sql.DB.
func NewOverlayWGConfigSQL(db *sql.DB) *OverlayWGConfigSQL {
	return &OverlayWGConfigSQL{db: db}
}

// GetOverlayPeerConfigRow -- GenerateConfig projection. SQL preserved verbatim
// (encrypted private key opaque).
func (r *OverlayWGConfigSQL) GetOverlayPeerConfigRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.interface_id,
			i.interface_name,
			COALESCE(NULLIF(p.private_key_encrypted, ''), i.private_key_encrypted),
			COALESCE(NULLIF(p.wg_interface_ip, ''), p.allowed_ips, i.address),
			i.dns,
			i.mtu,
			p.public_key,
			p.endpoint,
			'0.0.0.0/0,::/0',
			COALESCE(p.persistent_keepalive, 25),
			COALESCE(p.provider_country_code, p.country_code, ''),
			COALESCE(p.network_namespace, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
		  AND i.interface_role = 'overlay_providers'
	`, peerID)
}

// GetPeerValidationFieldsRow -- ValidateConfig. SQL preserved verbatim.
func (r *OverlayWGConfigSQL) GetPeerValidationFieldsRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			i.private_key_encrypted,
			i.address,
			p.public_key,
			p.endpoint
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID)
}

// ListOverlayProviderPeerIDsRows -- GenerateAllConfigs. SQL preserved verbatim.
func (r *OverlayWGConfigSQL) ListOverlayProviderPeerIDsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_role = 'overlay_providers'
		  AND p.network_namespace IS NOT NULL
		  AND p.network_namespace != ''
		ORDER BY p.id
	`)
}
