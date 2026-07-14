package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// ShieldProviderLinkSQL is the production *sql.DB-backed
// ShieldProviderLinkRepository.
type ShieldProviderLinkSQL struct {
	db *sql.DB
}

// NewShieldProviderLinkSQL returns a ShieldProviderLinkSQL bound to the
// given *sql.DB.
func NewShieldProviderLinkSQL(db *sql.DB) *ShieldProviderLinkSQL {
	return &ShieldProviderLinkSQL{db: db}
}

// DeleteLink migrated from cmd/gateway/shield_provider_link_api.go's
// link-delete handler. SQL preserved verbatim.
func (r *ShieldProviderLinkSQL) DeleteLink(ctx context.Context, linkID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM overlay_shield_provider_links WHERE id = $1`,
		linkID,
	)
	return err
}

// MarkLinkActive migrated from the activation-success branch in
// cmd/gateway/shield_provider_link_api.go. SQL preserved verbatim
// including the literal 'active' state, dual NOW() timestamps on
// activated_at and updated_at, and parameter order ($1 routing, $2 nat,
// $3 link id).
func (r *ShieldProviderLinkSQL) MarkLinkActive(ctx context.Context, linkID, routingRules, natRules int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE overlay_shield_provider_links SET
			link_status = 'active', routing_rules_count = $1, nat_rules_count = $2,
			activated_at = NOW(), updated_at = NOW()
			WHERE id = $3`,
		routingRules, natRules, linkID,
	)
	return err
}

// MarkLinkInactive migrated from
// cmd/gateway/shield_provider_link_api.go's deactivateShieldProviderLinkSync.
// SQL preserved verbatim including the literal 0/0 rule-count reset and
// the deactivated_at = NOW() timestamp.
func (r *ShieldProviderLinkSQL) MarkLinkInactive(ctx context.Context, linkID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE overlay_shield_provider_links SET
			link_status = 'inactive', routing_rules_count = 0, nat_rules_count = 0,
			deactivated_at = NOW(), updated_at = NOW()
			WHERE id = $1`,
		linkID,
	)
	return err
}

// NextRoutingTableNumber migrated from two sites:
//   - cmd/gateway/shield_provider_link_api.go (link create handler)
//   - cmd/gateway/shield_provider_link_integration.go
//
// SQL preserved verbatim. The Postgres function
// get_next_routing_table_number() reserves and returns the next routing-
// table base id for shield-provider links.
func (r *ShieldProviderLinkSQL) NextRoutingTableNumber(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT get_next_routing_table_number()`,
	).Scan(&n)
	return n, err
}

// GetShieldInterfaceInfoWGRow migrated from
// cmd/gateway/shield_provider_link_api.go's getShieldInterfaceInfo
// WG branch. SQL preserved verbatim including the
// interface_role='overlay_clients' filter.
func (r *ShieldProviderLinkSQL) GetShieldInterfaceInfoWGRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, interface_name, agent_id, address
		 FROM wireguard_interfaces
		 WHERE id = $1 AND interface_role = 'overlay_clients'`,
		interfaceID)
}

// GetShieldInterfaceInfoOVPNRow migrated from
// cmd/gateway/shield_provider_link_api.go's getShieldInterfaceInfo
// new-table OVPN branch. SQL preserved verbatim including the
// network_address::TEXT cast that preserves CIDR-printing of the
// inet column.
func (r *ShieldProviderLinkSQL) GetShieldInterfaceInfoOVPNRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, interface_name, agent_id, network_address::TEXT
		 FROM openvpn_overlay_clients
		 WHERE id = $1 AND enabled = true`,
		interfaceID)
}

// GetShieldInterfaceInfoOVPNLegacyRow migrated from
// cmd/gateway/shield_provider_link_api.go's getShieldInterfaceInfo
// legacy OVPN fallback. SQL preserved verbatim.
func (r *ShieldProviderLinkSQL) GetShieldInterfaceInfoOVPNLegacyRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, interface_name, agent_id, server_network
		 FROM openvpn_interfaces
		 WHERE id = $1 AND interface_role = 'overlay_clients'`,
		interfaceID)
}

// GetProviderInfoWGRow migrated from
// cmd/gateway/shield_provider_link_api.go's getProviderInfo WG
// branch. SQL preserved verbatim including the LEFT JOIN to
// wireguard_peers that supplies the WG-specific interface_id.
func (r *ShieldProviderLinkSQL) GetProviderInfoWGRow(ctx context.Context, providerType string, providerID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT p.provider_type, p.provider_id, p.provider_name, p.namespace,
		        p.veth_host, p.veth_ns, p.veth_host_ip, p.veth_ns_ip,
		        p.tunnel_device, p.agent_id, p.is_active,
		        COALESCE(wp.interface_id, 0)
		 FROM v_overlay_providers p
		 LEFT JOIN wireguard_peers wp ON wp.id = p.provider_id
		 WHERE p.provider_type = $1 AND p.provider_id = $2`,
		providerType, providerID)
}

// GetProviderInfoNonWGRow migrated from
// cmd/gateway/shield_provider_link_api.go's getProviderInfo non-WG
// branch. SQL preserved verbatim. Distinct from
// GetProviderInfoWGRow because the LEFT JOIN to wireguard_peers
// makes no sense for OpenVPN providers -- the projection drops
// the interface_id column entirely.
func (r *ShieldProviderLinkSQL) GetProviderInfoNonWGRow(ctx context.Context, providerType string, providerID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT provider_type, provider_id, provider_name, namespace,
		        veth_host, veth_ns, veth_host_ip, veth_ns_ip,
		        tunnel_device, agent_id, is_active
		 FROM v_overlay_providers
		 WHERE provider_type = $1 AND provider_id = $2`,
		providerType, providerID)
}

// InsertLinkRow migrated from
// cmd/gateway/shield_provider_link_api.go's createLink INSERT.
// SQL preserved verbatim including the literal link_status='pending'
// and the 17 positional bindings.
func (r *ShieldProviderLinkSQL) InsertLinkRow(ctx context.Context, shieldInterfaceID int, shieldInterfaceType, shieldInterfaceName, shieldAgentID, shieldClientSubnet, providerType, providerAgentID string, providerWGPeerID, providerWGInterfaceID, providerOvpnExitID sql.NullInt64, providerNamespace, providerVethHost, providerVethNs, providerVethHostIP, providerVethNsIP, providerTunnelDevice string, routingTableBase int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`INSERT INTO overlay_shield_provider_links (
			shield_interface_id, shield_interface_type, shield_interface_name,
			shield_agent_id, shield_client_subnet,
			provider_type, provider_agent_id,
			provider_wg_peer_id, provider_wg_interface_id, provider_ovpn_exit_id,
			provider_namespace, provider_veth_host, provider_veth_ns,
			provider_veth_host_ip, provider_veth_ns_ip, provider_tunnel_device,
			routing_table_base, link_status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, 'pending')
		RETURNING id`,
		shieldInterfaceID, shieldInterfaceType, shieldInterfaceName,
		shieldAgentID, shieldClientSubnet,
		providerType, providerAgentID,
		providerWGPeerID, providerWGInterfaceID, providerOvpnExitID,
		providerNamespace, providerVethHost, providerVethNs,
		providerVethHostIP, providerVethNsIP, providerTunnelDevice,
		routingTableBase)
}

// GetLinkByIDRow migrated from
// cmd/gateway/shield_provider_link_api.go's getLinkByID. SQL
// preserved verbatim. Includes routing_priority -- distinct from
// the list-handler projection which omits that column.
func (r *ShieldProviderLinkSQL) GetLinkByIDRow(ctx context.Context, linkID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, shield_interface_id, shield_interface_type, shield_interface_name,
		        shield_agent_id, shield_client_subnet,
		        provider_type, provider_agent_id, provider_namespace,
		        provider_veth_host, provider_veth_ns, provider_veth_host_ip, provider_veth_ns_ip,
		        provider_tunnel_device, routing_table_base, routing_priority, link_status
		 FROM overlay_shield_provider_links WHERE id = $1`,
		linkID)
}

// UpdateLinkStatusAndError migrated from
// cmd/gateway/shield_provider_link_api.go's updateLinkStatus.
// SQL preserved verbatim including NULLIF($2,”) so a blank
// lastError clears the column rather than storing the empty
// string.
func (r *ShieldProviderLinkSQL) UpdateLinkStatusAndError(ctx context.Context, status, lastError string, linkID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE overlay_shield_provider_links SET
			link_status = $1, last_error = NULLIF($2, ''), updated_at = NOW()
			WHERE id = $3`,
		status, lastError, linkID)
	return err
}

// ListOpenVPNClientPushRoutesRows migrated from
// cmd/gateway/shield_provider_link_api.go's getBypassNetworks
// openvpn branch. SQL preserved verbatim including the
// array_length(push_routes, 1) > 0 guard that skips rows whose
// array column is non-NULL but empty.
func (r *ShieldProviderLinkSQL) ListOpenVPNClientPushRoutesRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT push_routes FROM openvpn_clients
		 WHERE interface_id = $1 AND push_routes IS NOT NULL AND array_length(push_routes, 1) > 0`,
		interfaceID)
}

// ListWireGuardPeerServerNetworksRows migrated from
// cmd/gateway/shield_provider_link_api.go's getBypassNetworks
// wireguard branch.
//
// The array_length guard was copied from the openvpn twin above, but the two
// columns are not the same type: openvpn_clients.push_routes is text[],
// whereas wireguard_peers.server_networks is a comma-separated TEXT column.
// array_length(text, integer) does not exist, so the query failed with that
// error on every call and the shield provider-link manager never saw a single
// WireGuard bypass network. The guard becomes the text equivalent of "not
// empty" -- rows whose server_networks is the empty string do exist and must
// still be skipped. The column stays text: the caller's pqStringArray scanner
// already splits the comma-separated value.
func (r *ShieldProviderLinkSQL) ListWireGuardPeerServerNetworksRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT server_networks FROM wireguard_peers
		 WHERE interface_id = $1 AND server_networks IS NOT NULL AND btrim(server_networks) <> ''`,
		interfaceID)
}

// ListActiveLinksByInterfaceRows migrated from
// cmd/gateway/shield_provider_link_api.go's
// TriggerShieldBypassNetworkUpdate active-link enumeration. SQL
// preserved verbatim.
func (r *ShieldProviderLinkSQL) ListActiveLinksByInterfaceRows(ctx context.Context, interfaceID int, interfaceType string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, shield_agent_id, shield_client_subnet
		FROM overlay_shield_provider_links
		WHERE shield_interface_id = $1
		  AND shield_interface_type = $2
		  AND link_status = 'active'
	`, interfaceID, interfaceType)
}

// ListShieldProviderLinksRows migrated from
// cmd/gateway/shield_provider_link_api.go's
// HandleListShieldProviderLinks dynamic-SQL builder. The 18-column
// base projection, 1=1 anchor, optional AND clauses, $N placeholder
// indexing and ORDER BY created_at DESC are preserved verbatim --
// only the construction lives here now, the URL-param parsing
// stays in the handler.
func (r *ShieldProviderLinkSQL) ListShieldProviderLinksRows(ctx context.Context, filter ShieldLinkListFilter) (*sql.Rows, error) {
	query := `SELECT id, shield_interface_id, shield_interface_type, shield_interface_name,
	                 shield_client_subnet, shield_agent_id, provider_type, provider_agent_id,
	                 provider_wg_peer_id, provider_ovpn_exit_id, provider_namespace,
	                 provider_tunnel_device, link_status, routing_rules_count, nat_rules_count,
	                 last_error, created_at, activated_at
	          FROM overlay_shield_provider_links WHERE 1=1`
	args := []interface{}{}
	argNum := 1
	if filter.ShieldInterfaceID != 0 {
		query += fmt.Sprintf(" AND shield_interface_id = $%d", argNum)
		args = append(args, filter.ShieldInterfaceID)
		argNum++
	}
	if filter.ShieldInterfaceType != "" {
		query += fmt.Sprintf(" AND shield_interface_type = $%d", argNum)
		args = append(args, filter.ShieldInterfaceType)
		argNum++
	}
	if filter.ProviderType != "" {
		query += fmt.Sprintf(" AND provider_type = $%d", argNum)
		args = append(args, filter.ProviderType)
		argNum++
	}
	if filter.Status != "" {
		query += fmt.Sprintf(" AND link_status = $%d", argNum)
		args = append(args, filter.Status)
		argNum++
	}
	if filter.AgentID != "" {
		// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
		query += fmt.Sprintf(" AND shield_agent_id = $%d", argNum)
		args = append(args, filter.AgentID)
	}
	query += " ORDER BY created_at DESC"
	return r.db.QueryContext(ctx, query, args...)
}

// ListAvailableProvidersRows migrated from
// cmd/gateway/shield_provider_link_api.go's
// HandleListAvailableProviders dynamic-SQL builder. The 11-column
// base projection, 1=1 anchor, optional AND clauses, $N placeholder
// indexing and ORDER BY is_active DESC, latency_ms ASC NULLS LAST
// are preserved verbatim. The "all" sentinel for ProviderType is
// treated as omit -- matches the handler's existing semantic.
func (r *ShieldProviderLinkSQL) ListAvailableProvidersRows(ctx context.Context, filter AvailableProvidersFilter) (*sql.Rows, error) {
	query := `SELECT provider_type, provider_id, provider_name, namespace,
	                 tunnel_device, agent_id, country_code, city, latency_ms,
	                 health_status, is_active
	          FROM v_overlay_providers WHERE 1=1`
	args := []interface{}{}
	argNum := 1
	if filter.ProviderType != "" && filter.ProviderType != "all" {
		query += fmt.Sprintf(" AND provider_type = $%d", argNum)
		args = append(args, filter.ProviderType)
		argNum++
	}
	if filter.AgentID != "" {
		// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
		query += fmt.Sprintf(" AND agent_id = $%d", argNum)
		args = append(args, filter.AgentID)
	}
	query += " ORDER BY is_active DESC, latency_ms ASC NULLS LAST"
	return r.db.QueryContext(ctx, query, args...)
}
