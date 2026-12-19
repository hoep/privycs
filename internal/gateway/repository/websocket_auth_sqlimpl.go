package repository

import (
	"context"
	"database/sql"
)

// WebsocketAuthSQL is the production *sql.DB-backed WebsocketAuthRepository.
type WebsocketAuthSQL struct {
	db *sql.DB
}

// NewWebsocketAuthSQL returns a WebsocketAuthSQL bound to the given *sql.DB.
func NewWebsocketAuthSQL(db *sql.DB) *WebsocketAuthSQL {
	return &WebsocketAuthSQL{db: db}
}

// UpsertAgentCapabilities -- handleAgentAuth capability upsert. SQL preserved
// verbatim (4 values variadic).
func (r *WebsocketAuthSQL) UpsertAgentCapabilities(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_configurations (agent_id, awg_capable, is_container, local_subnets)
		VALUES ($1, $2, $3, $4::jsonb)
		ON CONFLICT (agent_id) DO UPDATE SET
			awg_capable = EXCLUDED.awg_capable,
			is_container = EXCLUDED.is_container,
			local_subnets = EXCLUDED.local_subnets
	`, args...)
	return err
}

// UpsertAgentDNSCapabilities persists the DNS-stack capability flags the agent
// reports on registration/heartbeat (dns_routing_capable + coredns_installed)
// onto agent_configurations. Kept separate from UpsertAgentCapabilities so the
// awg_capable/is_container/local_subnets upsert (and its test) stays byte-
// identical; this runs immediately after it in handleAgentAuth. The INSERT arm
// only fires the first time an agent is seen (the prior upsert usually creates
// the row), so it carries safe defaults for the other NOT NULL columns.
func (r *WebsocketAuthSQL) UpsertAgentDNSCapabilities(ctx context.Context, agentID string, dnsRoutingCapable, coreDNSInstalled bool) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_configurations (agent_id, dns_routing_capable, coredns_installed)
		VALUES ($1, $2, $3)
		ON CONFLICT (agent_id) DO UPDATE SET
			dns_routing_capable = EXCLUDED.dns_routing_capable,
			coredns_installed = EXCLUDED.coredns_installed
	`, agentID, dnsRoutingCapable, coreDNSInstalled)
	return err
}

// SetAgentCoreDNSVersion stores the CoreDNS version the agent reported ("" =
// not installed). Only called when the agent sent the field, so an older
// agent that does not report it leaves the stored value alone.
func (r *WebsocketAuthSQL) SetAgentCoreDNSVersion(ctx context.Context, agentID, version string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE agent_configurations SET coredns_version = $2 WHERE agent_id = $1`,
		agentID, version)
	return err
}

// GetAgentSystemConfigRow -- sendSystemConfig. SQL preserved verbatim.
func (r *WebsocketAuthSQL) GetAgentSystemConfigRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(metrics_collection_interval, '5s'),
			COALESCE(vpn_monitor_interval, '5s'),
			COALESCE(crowdsec_report_interval, '5m'),
			COALESCE(firewall_drift_check_interval, '30s'),
			COALESCE(vpn_traffic_metrics_interval, '30s'),
			COALESCE(overlay_health_check_interval, '1m'),
			COALESCE(overlay_veth_base_subnet::text, '10.200.0.0/16'),
			COALESCE(overlay_veth_prefix_length, 30),
			COALESCE(dns_enforcement_mode, 'off'),
			COALESCE(dns_ipv4_primary, ''),
			COALESCE(dns_ipv6_primary, '')
		FROM agent_configurations
		WHERE agent_id = $1
	`, agentID)
}

// GetAgentDNSServersRow -- getDNSNetworksForAgent. SQL preserved verbatim.
func (r *WebsocketAuthSQL) GetAgentDNSServersRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT dns_ipv4_primary, dns_ipv4_secondary
		FROM agent_configurations
		WHERE agent_id = $1
	`, agentID)
}

// ListAgentOverlayProviderPeersRows -- sendOverlayPeersToAgent. SQL preserved
// verbatim (encrypted key columns opaque).
func (r *WebsocketAuthSQL) ListAgentOverlayProviderPeersRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id, p.peer_name, p.interface_id, COALESCE(p.overlay_autostart, true),
		       p.public_key, p.endpoint, p.allowed_ips, p.persistent_keepalive,
		       p.preshared_key_encrypted, p.private_key_encrypted,
		       p.overlay_veth_subnet::text, COALESCE(p.wg_interface_ip, '')
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		ORDER BY p.peer_name
	`, agentID)
}

// ListAgentOpenVPNOverlayExitsRows -- sendOpenVPNOverlayExitsToAgent. SQL
// preserved verbatim.
func (r *WebsocketAuthSQL) ListAgentOpenVPNOverlayExitsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT e.id, e.exit_name, e.provider_id, e.autostart, e.config_hash,
		       p.use_dco, e.veth_subnet
		FROM openvpn_overlay_exits e
		INNER JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		  AND (e.autostart = true OR e.is_active = true)
		ORDER BY e.exit_name
	`, agentID)
}
