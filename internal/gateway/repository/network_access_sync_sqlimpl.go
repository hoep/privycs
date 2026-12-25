package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/lib/pq"
)

// NetworkAccessSyncSQL is the production *sql.DB-backed
// NetworkAccessSyncRepository.
type NetworkAccessSyncSQL struct {
	db *sql.DB
}

// NewNetworkAccessSyncSQL returns a NetworkAccessSyncSQL bound to the given
// *sql.DB.
func NewNetworkAccessSyncSQL(db *sql.DB) *NetworkAccessSyncSQL {
	return &NetworkAccessSyncSQL{db: db}
}

// ReplaceAgentFirewallRulesCache -- cacheAccessRulesForAgent. One statement and one
// transaction: an agent has thousands of rows, and a reader must not see half of
// them. Rows of a user who was deleted meanwhile are left out.
func (r *NetworkAccessSyncSQL) ReplaceAgentFirewallRulesCache(ctx context.Context, agentID string, rows []FirewallRuleCacheRow) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM firewall_rules_cache WHERE agent_id = $1`, agentID); err != nil {
		return err
	}
	var userIDs, contents, sources, destinations, actions, peers, protocols []string
	for _, row := range rows {
		userIDs = append(userIDs, row.UserID)
		contents = append(contents, row.Content)
		sources = append(sources, row.SourceIP)
		destinations = append(destinations, row.DestinationCIDR)
		actions = append(actions, row.Action)
		peers = append(peers, row.PeerName)
		protocols = append(protocols, row.VPNProtocol)
	}
	if len(rows) > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO firewall_rules_cache (
				user_id, agent_id, rule_chain, rule_type, rule_content,
				source_ip, destination_cidr, protocol, destination_port, action,
				is_applied, applied_at, generated_at, peer_name, vpn_protocol
			)
			SELECT r.user_id, $1, 'FORWARD', 'iptables', r.content,
			       r.source::inet, r.destination::cidr, 'all', 0, r.action,
			       FALSE, NULL, NOW(), r.peer, r.vpn_protocol
			FROM unnest($2::text[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::text[])
			     AS r(user_id, content, source, destination, action, peer, vpn_protocol)
			JOIN users u ON u.id = r.user_id`,
			agentID, pq.Array(userIDs), pq.Array(contents), pq.Array(sources), pq.Array(destinations),
			pq.Array(actions), pq.Array(peers), pq.Array(protocols)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// MarkAgentFirewallRulesApplied reconciles the cached rows for an agent against
// what the agent actually reported after applying them. The rows are written as
// pending (is_applied=false, applied_at=NULL) at dispatch; this promotes them to
// applied only when the agent's network_access_ack confirms success. On failure
// it forces them back to pending so the Firewall Rules UI never shows an ACL as
// enforced that does not exist in the agent's kernel.
func (r *NetworkAccessSyncSQL) MarkAgentFirewallRulesApplied(ctx context.Context, agentID string, applied bool) error {
	if applied {
		_, err := r.db.ExecContext(ctx,
			`UPDATE firewall_rules_cache SET is_applied = TRUE, applied_at = NOW() WHERE agent_id = $1`,
			agentID)
		return err
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE firewall_rules_cache SET is_applied = FALSE, applied_at = NULL WHERE agent_id = $1`,
		agentID)
	return err
}

// ListVPNClientUserMappingsRows -- getVPNClientUserMappings. SQL preserved
// verbatim.
func (r *NetworkAccessSyncSQL) ListVPNClientUserMappingsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH wg_peers AS (
			SELECT wp.user_id,
			       split_part(split_part(wp.allowed_ips, ',', 1), '/', 1) AS vpn_ip,
			       wp.allowed_ips,
			       'wireguard' AS protocol,
			       COALESCE(wp.peer_name, '') AS peer_name
			FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wi.agent_id = $1
			  AND wp.user_id IS NOT NULL AND wp.user_id != ''
			  AND wp.allowed_ips IS NOT NULL AND wp.allowed_ips != ''
			  AND wp.allowed_ips LIKE '%/32%'
		)
		SELECT user_id, vpn_ip,
		       COALESCE((
		           SELECT split_part(trim(elem), '/', 1)
		           FROM unnest(string_to_array(allowed_ips, ',')) AS elem
		           WHERE trim(elem) LIKE '%:%'
		           LIMIT 1
		       ), '') AS vpn_ipv6,
		       protocol, peer_name
		FROM wg_peers

		UNION ALL

		SELECT oc.user_id,
		       split_part(COALESCE(oc.static_ip::text, oc.assigned_ip::text, ''), '/', 1) AS vpn_ip,
		       COALESCE(host(oc.assigned_ip_ipv6), '') AS vpn_ipv6,
		       'openvpn' AS protocol,
		       COALESCE(oc.client_name, '') AS peer_name
		FROM openvpn_clients oc
		JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
		WHERE oi.agent_id = $1
		  AND oc.user_id IS NOT NULL AND oc.user_id != ''
		  AND COALESCE(oc.static_ip::text, oc.assigned_ip::text, '') != ''

		UNION ALL

		SELECT ic.user_id, ic.virtual_ip,
		       split_part(COALESCE(ic.virtual_ip_ipv6, ''), '/', 1) AS vpn_ipv6,
		       'ipsec' AS protocol,
		       COALESCE(ic.connection_name, '') AS peer_name
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.agent_id = $1
		  AND ic.user_id IS NOT NULL AND ic.user_id != ''
		  AND ic.virtual_ip IS NOT NULL AND ic.virtual_ip != ''
	`, agentID)
}

// ListUnassignedClientPeersRows -- getUnassignedClientPeers. SQL preserved
// verbatim.
func (r *NetworkAccessSyncSQL) ListUnassignedClientPeersRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH unassigned AS (
			SELECT '' AS user_id,
			       split_part(split_part(wp.allowed_ips, ',', 1), '/', 1) AS vpn_ip,
			       wp.allowed_ips,
			       'wireguard' AS protocol,
			       COALESCE(wp.peer_name, '') AS peer_name
			FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wi.agent_id = $1
			  AND (wp.user_id IS NULL OR wp.user_id = '')
			  AND wp.allowed_ips IS NOT NULL AND wp.allowed_ips != ''
			  AND wp.allowed_ips LIKE '%/32%'
			  AND wi.interface_role != 'overlay_providers'
			  AND wi.interface_name NOT LIKE 'wgRouter%'
			  AND wi.interface_name NOT LIKE 'wgVPNProviders%'
		)
		SELECT user_id, vpn_ip,
		       COALESCE((
		           SELECT split_part(trim(elem), '/', 1)
		           FROM unnest(string_to_array(allowed_ips, ',')) AS elem
		           WHERE trim(elem) LIKE '%:%'
		           LIMIT 1
		       ), '') AS vpn_ipv6,
		       protocol, peer_name
		FROM unassigned
	`, agentID)
}

// ListClientSubnetSourcesRows returns the address and pool strings of every
// client-facing interface on the agent (roles server and overlay_clients):
// WireGuard addresses, OpenVPN server networks and IPsec virtual IP pools.
// Values can hold several comma-separated CIDRs; the caller parses them.
// Routing and provider interfaces are left out: their peers are sites and
// upstreams, not clients.
func (r *NetworkAccessSyncSQL) ListClientSubnetSourcesRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT COALESCE(address, '') FROM wireguard_interfaces
		WHERE agent_id = $1 AND interface_role IN ('server', 'overlay_clients')
		UNION ALL
		SELECT COALESCE(server_network, '') FROM openvpn_interfaces
		WHERE agent_id = $1 AND interface_role IN ('server', 'overlay_clients')
		UNION ALL
		SELECT COALESCE(server_network_ipv6, '') FROM openvpn_interfaces
		WHERE agent_id = $1 AND interface_role IN ('server', 'overlay_clients')
		UNION ALL
		SELECT COALESCE(virtual_ip_pool::text, '') FROM ipsec_interfaces
		WHERE agent_id = $1 AND interface_role IN ('server', 'overlay_clients')
		UNION ALL
		SELECT COALESCE(virtual_ip_pool_ipv6::text, '') FROM ipsec_interfaces
		WHERE agent_id = $1 AND interface_role IN ('server', 'overlay_clients')
	`, agentID)
}

// GetUserEmailRow -- resolveUserNetworkAccess user lookup: the email for
// logging/display and whether the account is active. A deactivated user
// gets no network access.
func (r *NetworkAccessSyncSQL) GetUserEmailRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT COALESCE(email, ''), is_active FROM users WHERE id = $1`, userID)
}

// ListDirectNetworkAccessRows -- resolveUserNetworkAccess directQuery. SQL
// preserved verbatim.
func (r *NetworkAccessSyncSQL) ListDirectNetworkAccessRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT n.network_cidr, n.network_name, una.access_type,
		       una.allowed_protocols, una.allowed_ports, una.denied_ports
		FROM user_network_access una
		JOIN networks n ON una.network_id = n.id
		WHERE una.user_id = $1 AND una.is_active = true
		  AND (una.starts_at IS NULL OR una.starts_at <= NOW())
		  AND (una.expires_at IS NULL OR una.expires_at > NOW())
		  AND n.is_active = true
	`, userID)
}

// ListGroupNetworkAccessRows -- resolveUserNetworkAccess groupQuery. SQL
// preserved verbatim.
func (r *NetworkAccessSyncSQL) ListGroupNetworkAccessRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT n.network_cidr, n.network_name, gna.access_type,
		       gna.allowed_protocols, gna.allowed_ports, gna.denied_ports
		FROM group_network_access gna
		JOIN user_group_members ugm ON gna.user_group_id = ugm.user_group_id
		JOIN networks n ON gna.network_id = n.id
		WHERE ugm.user_id = $1 AND ugm.is_active = true
		  AND ugm.user_group_id IN (SELECT id FROM user_groups WHERE is_active)
		  AND gna.is_active = true
		  AND (gna.starts_at IS NULL OR gna.starts_at <= NOW())
		  AND (gna.expires_at IS NULL OR gna.expires_at > NOW())
		  AND n.is_active = true
	`, userID)
}

// ListMatrixNetworkAccessRows -- resolveUserNetworkAccess matrixQuery. SQL
// preserved verbatim.
func (r *NetworkAccessSyncSQL) ListMatrixNetworkAccessRows(ctx context.Context, userID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT n.network_cidr, n.network_name, acm.access_type,
		       acm.allowed_protocols, acm.allowed_ports, acm.denied_ports
		FROM access_control_matrix acm
		LEFT JOIN user_group_members ugm
		     ON acm.user_group_id IS NOT NULL
		    AND acm.user_group_id = ugm.user_group_id
		    AND ugm.is_active = true
		    AND ugm.user_group_id IN (SELECT id FROM user_groups WHERE is_active)
		LEFT JOIN network_group_members ngm
		     ON acm.network_group_id IS NOT NULL
		    AND acm.network_group_id::text = ngm.network_group_id::text
		JOIN networks n
		     ON n.id = COALESCE(ngm.network_id, acm.network_id)
		     OR acm.applies_to_all_networks = true
		WHERE acm.is_active = true
		  AND (acm.starts_at IS NULL OR acm.starts_at <= NOW())
		  AND (acm.expires_at IS NULL OR acm.expires_at > NOW())
		  AND n.is_active = true
		  AND (
		       acm.user_id = $1
		    OR ugm.user_id = $1
		    OR acm.applies_to_all_users = true
		  )
		  AND (
		       acm.network_id IS NOT NULL
		    OR acm.network_group_id IS NOT NULL
		    OR acm.applies_to_all_networks = true
		  )
	`, userID)
}

// GrantScheduleChanged reports whether any active grant started or expired in
// (since, until]. The grant queries only look at starts_at/expires_at while
// rules are built, so the agents must be re-synced at those moments.
func (r *NetworkAccessSyncSQL) GrantScheduleChanged(ctx context.Context, since, until time.Time) (bool, error) {
	var changed bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM access_control_matrix
			WHERE is_active AND ((starts_at > $1 AND starts_at <= $2) OR (expires_at > $1 AND expires_at <= $2))
			UNION ALL
			SELECT 1 FROM user_network_access
			WHERE is_active AND ((starts_at > $1 AND starts_at <= $2) OR (expires_at > $1 AND expires_at <= $2))
			UNION ALL
			SELECT 1 FROM group_network_access
			WHERE is_active AND ((starts_at > $1 AND starts_at <= $2) OR (expires_at > $1 AND expires_at <= $2))
		)`, since, until).Scan(&changed)
	return changed, err
}
