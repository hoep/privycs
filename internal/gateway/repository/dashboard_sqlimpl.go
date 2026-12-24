package repository

import (
	"context"
	"database/sql"
	"time"
)

// DashboardSQL is the production *sql.DB-backed DashboardRepository.
type DashboardSQL struct {
	db *sql.DB
}

// NewDashboardSQL returns a DashboardSQL bound to the given *sql.DB.
func NewDashboardSQL(db *sql.DB) *DashboardSQL {
	return &DashboardSQL{db: db}
}

// ListAgentGeoRows -- HandleDashboardGeo agent IP source. SQL preserved
// verbatim.
func (r *DashboardSQL) ListAgentGeoRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT agent_id, COALESCE(public_ipv4, ''), COALESCE(public_fqdn, '') FROM agent_configurations`)
}

// physicalNIC restricts a query to PHYSICAL NICs. The per-interface timeseries stores every
// VPN/overlay interface — wg*, awg*, and the hundreds of overlay veths named
// `v0-<peerid>` / `v0-ovpn-*` — whose bytes are the SAME payload relayed
// internally between exit namespaces, so a bare SUM multi-counts it and
// inflates the chart to many times the real uplink.
//
// Use an EXCLUDE list, not an include list: an include list (^(eth|en|...))
// silently drops any host whose physical NIC has an unexpected name (e.g. a
// RHEL/AlmaLinux box), leaving its dashboard bandwidth chart EMPTY. Excluding
// the known virtual/overlay prefixes keeps every real NIC regardless of its
// name while still removing the double-counted overlay traffic.
const physicalNIC = `interface_name !~ '^(lo|wg|awg|veth|v0-|tun|tap|vxlan|docker|virbr|gre|sit|ip6tnl|ip6gre|dummy|ifb|nlmon|ovn|ips)'`

// QueryBandwidthHistoryRows -- HandleBandwidthHistory. interval and table are
// caller-validated allowlist literals; SQL preserved verbatim.
func (r *DashboardSQL) QueryBandwidthHistoryRows(ctx context.Context, interval, table string, since time.Time) (*sql.Rows, error) {
	// #nosec G202 -- interval and table are hardcoded literals set by a validated switch (invalid range -> HTTP 400); the interface filter is a static literal
	query := `SELECT date_trunc('` + interval + `', time) as bucket,
		COALESCE(SUM(rx_bytes), 0) as rx,
		COALESCE(SUM(tx_bytes), 0) as tx
	FROM ` + table + `
	WHERE time > $1
	  AND ` + physicalNIC + `
	GROUP BY bucket ORDER BY bucket`
	return r.db.QueryContext(ctx, query, since)
}

// ListAgentVersionsRows -- dashboard-updates agent version table. SQL
// preserved verbatim.
func (r *DashboardSQL) ListAgentVersionsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT agent_id, COALESCE(agent_hostname, agent_id) as display_name,
		       COALESCE(agent_version, '') as agent_version
		FROM agent_configurations ORDER BY agent_id
	`)
}

// GetAgentDisplayNameRow -- resolveAgentDisplayName. SQL preserved verbatim.
func (r *DashboardSQL) GetAgentDisplayNameRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT COALESCE(agent_hostname, $1) FROM agent_configurations WHERE agent_id = $1", agentID)
}

// ListInterfacesWithPeersRows -- dashboard buildInterfacesData query.
//
// The migrated SQL referenced three columns that do not exist on
// wireguard_peers -- last_handshake_time, transfer_rx and transfer_tx -- and
// failed with ERROR: column wp.last_handshake_time does not exist on every
// call (PostgreSQL reports only the first). Their real names are
// last_handshake, rx_bytes and tx_bytes. Only the column references change:
// the json_build_object keys stay as they were, so the JSON the frontend
// consumes is unchanged.
func (r *DashboardSQL) ListInterfacesWithPeersRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			wi.id,
			wi.agent_id,
			wi.interface_name,
			wi.interface_type,
			wi.listen_port,
			wi.public_key,
			wi.address,
			wi.dns,
			wi.mtu,
			wi.status,
			wi.created_at,
			wi.updated_at,
			COALESCE(
				json_agg(
					json_build_object(
						'id', wp.id,
						'peer_name', wp.peer_name,
						'public_key', wp.public_key,
						'allowed_ips', wp.allowed_ips,
						'endpoint', wp.endpoint,
						'persistent_keepalive', wp.persistent_keepalive,
						'preshared_key_encrypted', wp.preshared_key_encrypted,
						'is_connected', wp.is_connected,
						'last_handshake_time', wp.last_handshake,
						'transfer_rx', wp.rx_bytes,
						'transfer_tx', wp.tx_bytes
					) ORDER BY wp.id
				) FILTER (WHERE wp.id IS NOT NULL),
				'[]'::json
			) as peers
		FROM wireguard_interfaces wi
		LEFT JOIN wireguard_peers wp ON wi.id = wp.interface_id
		GROUP BY wi.id
		ORDER BY wi.id
	`)
}

// ListActiveAgentConfigsRows -- dashboard agents panel. SQL preserved verbatim.
func (r *DashboardSQL) ListActiveAgentConfigsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT agent_id, COALESCE(agent_hostname, '') as agent_hostname,
		       agent_public_ip, COALESCE(status, 'active') as status,
		       last_seen, public_ipv4, public_ipv6, public_fqdn,
		       COALESCE(location, '') as location
		FROM agent_configurations
		WHERE status IN ('active', 'decommissioned')
		ORDER BY agent_id
	`)
}

// GetLatestAgentHealthRow -- getAgentHealthStatus. SQL preserved verbatim.
func (r *DashboardSQL) GetLatestAgentHealthRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT healthy_services, total_services, health_percentage,
		       deployment_state, unhealthy_services, time
		FROM agent_health_status
		WHERE agent_id = $1
		ORDER BY time DESC
		LIMIT 1
	`, agentID)
}
