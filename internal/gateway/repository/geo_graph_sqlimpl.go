package repository

import (
	"context"
	"database/sql"
)

// GeoGraphSQL is the production *sql.DB-backed GeoGraphRepository.
type GeoGraphSQL struct {
	db *sql.DB
}

// NewGeoGraphSQL returns a GeoGraphSQL bound to the given *sql.DB.
func NewGeoGraphSQL(db *sql.DB) *GeoGraphSQL {
	return &GeoGraphSQL{db: db}
}

// ListAgentPublicIPsRows -- shared agent-IP lookup for all geo graphs. SQL
// preserved verbatim.
func (r *GeoGraphSQL) ListAgentPublicIPsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT agent_id, public_ipv4, public_fqdn FROM agent_configurations`)
}

// ListPeersGeoGraphRows -- buildPeersGeoGraph main query. SQL preserved verbatim.
func (r *GeoGraphSQL) ListPeersGeoGraphRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			i.id as interface_id,
			i.interface_name,
			i.interface_type,
			i.interface_role,
			i.agent_id,
			p.id as peer_id,
			p.peer_name,
			p.peer_type,
			p.public_key,
			p.endpoint,
			p.last_handshake,
			COALESCE(
				NULLIF(SPLIT_PART(p.endpoint, ':', 1), ''),
				NULLIF(p.endpoint, '')
			) as connected_ip,
			COALESCE(p.latency_ms, 0) as latency_ms,
			p.health_status
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON p.interface_id = i.id
		ORDER BY i.agent_id, i.id, p.id
	`)
}

// ListOpenVPNGeoGraphRows -- buildOpenVPNClientsGeoGraph main query. SQL
// preserved verbatim.
func (r *GeoGraphSQL) ListOpenVPNGeoGraphRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			i.id as interface_id,
			i.interface_name,
			i.interface_role,
			i.agent_id,
			i.status,
			i.listen_address,
			i.listen_port,
			c.id as client_id,
			c.client_name,
			c.certificate_cn,
			c.is_connected,
			c.real_address,
			c.virtual_address,
			c.connected_since
		FROM openvpn_interfaces i
		LEFT JOIN openvpn_clients c ON c.interface_id = i.id
		WHERE i.status = 'active'
		ORDER BY i.agent_id, i.id, c.id
	`)
}

// ListIPSecGeoGraphRows -- buildIPSecConnectionsGeoGraph main query. SQL
// preserved verbatim.
func (r *GeoGraphSQL) ListIPSecGeoGraphRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			i.id as interface_id,
			i.interface_name,
			i.interface_type,
			i.interface_role,
			i.agent_id,
			i.status,
			i.listen_port,
			c.id as connection_id,
			c.connection_name,
			c.remote_address,
			c.remote_id,
			c.is_connected,
			c.connected_since
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_connections c ON c.interface_id = i.id
		WHERE i.status = 'active'
		ORDER BY i.agent_id, i.id, c.id
	`)
}
