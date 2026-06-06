package repository

import (
	"context"
	"database/sql"
)

// ShieldProviderLinkRepository covers SQL against
// overlay_shield_provider_links -- the table that tracks
// shield-provider link state used by the overlay-shield feature.
//
// Scope (Phase 2.3): three call sites in cmd/gateway/
// shield_provider_link_api.go (delete + activate + deactivate). The
// `ShieldProviderLinkManager.updateLinkStatus` helper at line 766 of
// that file is already a sufficient seam for the status-only updates
// and is intentionally not migrated through this repository.
//
// Method-set growth policy mirrors the other repositories in this
// package: each method added here lands together with its sqlImpl
// body and the call-site update in the same PR; the three audits
// (audit_routes.sh, audit_ws_messages.sh, smoke_gateway.sh) must
// self-diff clean.
type ShieldProviderLinkRepository interface {
	// DeleteLink removes an overlay_shield_provider_links row by id.
	DeleteLink(ctx context.Context, linkID int) error

	// MarkLinkActive flips link_status to 'active', records the
	// active routing/NAT rule counts emitted by the agent, and
	// stamps activated_at = NOW().
	MarkLinkActive(ctx context.Context, linkID, routingRules, natRules int) error

	// MarkLinkInactive flips link_status to 'inactive', resets the
	// routing/NAT rule counts to zero, and stamps deactivated_at =
	// NOW(). Counts are zeroed -- not preserved -- to mirror the
	// post-tear-down state.
	MarkLinkInactive(ctx context.Context, linkID int) error

	// NextRoutingTableNumber invokes the Postgres
	// get_next_routing_table_number() sequence-like function used to
	// assign isolated routing-table bases to shield-provider links.
	// Both inline call sites (link create handler + integration helper)
	// fall back to 6000 on error -- the caller continues that pattern.
	NextRoutingTableNumber(ctx context.Context) (int, error)

	// GetShieldInterfaceInfoWGRow returns *sql.Row with the 4-column
	// projection (id, interface_name, agent_id, address) for a
	// wireguard_interfaces row constrained to interface_role =
	// 'overlay_clients'. Used by ShieldProviderLinkManager.
	// getShieldInterfaceInfo's WG branch. Pattern-D row-handoff.
	GetShieldInterfaceInfoWGRow(ctx context.Context, interfaceID int) *sql.Row

	// GetShieldInterfaceInfoOVPNRow returns *sql.Row with the
	// 4-column projection (id, interface_name, agent_id,
	// network_address::TEXT) for an openvpn_overlay_clients row
	// constrained to enabled=true. The :: TEXT cast preserves
	// CIDR-printing of an inet column. Pattern-D row-handoff.
	GetShieldInterfaceInfoOVPNRow(ctx context.Context, interfaceID int) *sql.Row

	// GetShieldInterfaceInfoOVPNLegacyRow returns *sql.Row with the
	// 4-column projection (id, interface_name, agent_id,
	// server_network) for an openvpn_interfaces row constrained to
	// interface_role = 'overlay_clients'. Distinct from
	// GetShieldInterfaceInfoOVPNRow because it's the legacy
	// fallback for OpenVPN setups that pre-date the dedicated
	// openvpn_overlay_clients table. Pattern-D row-handoff.
	GetShieldInterfaceInfoOVPNLegacyRow(ctx context.Context, interfaceID int) *sql.Row

	// GetProviderInfoWGRow returns *sql.Row with the 12-column
	// projection used by ShieldProviderLinkManager.getProviderInfo's
	// WG branch. The trailing COALESCE(wp.interface_id, 0) supplies
	// the WG-specific interface_id (0 when the join hits a non-WG
	// or detached peer). Pattern-D row-handoff.
	GetProviderInfoWGRow(ctx context.Context, providerType string, providerID int) *sql.Row

	// GetProviderInfoNonWGRow returns *sql.Row with the 11-column
	// projection used by ShieldProviderLinkManager.getProviderInfo's
	// non-WG branch. Same as the WG branch minus the WG-specific
	// interface_id column (the LEFT JOIN to wireguard_peers makes
	// no sense for OpenVPN providers). Pattern-D row-handoff.
	GetProviderInfoNonWGRow(ctx context.Context, providerType string, providerID int) *sql.Row

	// InsertLinkRow returns *sql.Row from
	// INSERT INTO overlay_shield_provider_links (...) RETURNING id.
	// Inserts the 17 link columns with literal link_status='pending'.
	// Pattern-D so the caller scans the RETURNING id into its local
	// linkID. The variadic-style positional signature mirrors the
	// existing handler's parameter order verbatim.
	InsertLinkRow(ctx context.Context, shieldInterfaceID int, shieldInterfaceType, shieldInterfaceName, shieldAgentID, shieldClientSubnet, providerType, providerAgentID string, providerWGPeerID, providerWGInterfaceID, providerOvpnExitID sql.NullInt64, providerNamespace, providerVethHost, providerVethNs, providerVethHostIP, providerVethNsIP, providerTunnelDevice string, routingTableBase int) *sql.Row

	// GetLinkByIDRow returns *sql.Row with the 17-column projection
	// used by ShieldProviderLinkManager.getLinkByID for operations
	// against an existing link (activate / deactivate paths). The
	// projection includes routing_priority -- distinct from the
	// list-handler projection which omits it. Pattern-D row-handoff.
	GetLinkByIDRow(ctx context.Context, linkID int) *sql.Row

	// UpdateLinkStatusAndError sets link_status + last_error
	// (NULLIF-blanked) + updated_at on an existing link row. Used
	// by ShieldProviderLinkManager.updateLinkStatus to capture
	// post-agent-action state transitions. Distinct from
	// MarkLinkActive / MarkLinkInactive because those also reset
	// the rule-count columns -- this method touches only the
	// status + error pair.
	UpdateLinkStatusAndError(ctx context.Context, status, lastError string, linkID int) error

	// ListOpenVPNClientPushRoutesRows returns *sql.Rows with the
	// single-column push_routes text[] projection for an
	// openvpn_clients interface, filtered to rows that have a
	// non-NULL non-empty array. Used by
	// ShieldProviderLinkManager.getBypassNetworks's openvpn
	// branch. Pattern-D row-handoff so the caller pq-scans into
	// its own []string.
	ListOpenVPNClientPushRoutesRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// ListWireGuardPeerServerNetworksRows returns *sql.Rows with
	// the single-column server_networks text[] projection for a
	// wireguard_peers interface, filtered to rows that have a
	// non-NULL non-empty array. Used by
	// ShieldProviderLinkManager.getBypassNetworks's wireguard
	// branch. Pattern-D row-handoff.
	ListWireGuardPeerServerNetworksRows(ctx context.Context, interfaceID int) (*sql.Rows, error)

	// ListActiveLinksByInterfaceRows returns *sql.Rows with the
	// 3-column (id, shield_agent_id, shield_client_subnet)
	// projection for active shield-provider links on a given
	// (shield_interface_id, shield_interface_type) pair. Used by
	// TriggerShieldBypassNetworkUpdate. Pattern-D row-handoff.
	ListActiveLinksByInterfaceRows(ctx context.Context, interfaceID int, interfaceType string) (*sql.Rows, error)

	// ListShieldProviderLinksRows returns *sql.Rows with the 18-column
	// list-handler projection used by HandleListShieldProviderLinks.
	// SQL is built dynamically: a base 1=1-anchored WHERE is extended
	// with optional AND clauses for each non-empty filter field, then
	// ORDER BY created_at DESC. Parameter binding is positional ($N)
	// so each non-empty field bumps a placeholder index. The filter
	// struct mirrors the URL query params parsed by the handler.
	ListShieldProviderLinksRows(ctx context.Context, filter ShieldLinkListFilter) (*sql.Rows, error)

	// ListAvailableProvidersRows returns *sql.Rows with the 11-column
	// projection used by HandleListAvailableProviders. SQL is built
	// dynamically (1=1-anchored WHERE, optional AND clauses) and
	// ordered by is_active DESC, latency_ms ASC NULLS LAST.
	ListAvailableProvidersRows(ctx context.Context, filter AvailableProvidersFilter) (*sql.Rows, error)
}

// ShieldLinkListFilter carries the optional URL query parameters for
// HandleListShieldProviderLinks. Empty / zero fields are omitted from
// the WHERE clause.
type ShieldLinkListFilter struct {
	ShieldInterfaceID   int    // 0 = omit
	ShieldInterfaceType string // "" = omit
	ProviderType        string // "" = omit
	Status              string // "" = omit
	AgentID             string // "" = omit
}

// AvailableProvidersFilter carries the optional URL query parameters
// for HandleListAvailableProviders. Empty fields are omitted; the
// special "all" value for ProviderType is treated as omit (matches
// the handler's existing semantic).
type AvailableProvidersFilter struct {
	ProviderType string // "" or "all" = omit
	AgentID      string // "" = omit
}
