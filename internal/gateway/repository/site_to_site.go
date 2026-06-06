package repository

import (
	"context"
	"database/sql"
)

// SiteToSiteRepository abstracts SQL access for the site-to-site link
// wizard (cmd/gateway/site_to_site_wizard_api.go). Its primary table is
// site_to_site_links; it also holds the wizard's read helpers against
// agent_configurations (endpoint/hostname lookup) and wireguard_interfaces
// (port + subnet allocation) plus the S2S routing-peer upsert, because
// these are wizard-specific projections not reused by other handlers.
//
// Scope (Phase 2.35): the 12 inline-SQL sites in
// site_to_site_wizard_api.go. All deployment orchestration (key
// generation, agent commands, config build) stays in the handler; only
// the SQL boundary moves here.
type SiteToSiteRepository interface {
	// InsertLink creates the tracking row (status 'deploying') and
	// returns the generated id. LAN-network slices are pre-joined by the
	// caller into comma strings.
	InsertLink(ctx context.Context, name, aAgent, aSubnet, aLAN, bAgent, bSubnet, bLAN string) (string, error)
	// UpdateLinkStatus sets status + error_message + updated_at.
	UpdateLinkStatus(ctx context.Context, status, errMsg, linkID string) error
	// UpdateLinkInterfaceIDs records the deployed interface ids.
	UpdateLinkInterfaceIDs(ctx context.Context, aIfaceID, bIfaceID int, linkID string) error
	// ListLinksRows returns the non-deleted links joined to agent
	// hostnames (Pattern-D row-handoff).
	ListLinksRows(ctx context.Context) (*sql.Rows, error)
	// GetLinkRow returns one link's detail projection (Pattern-D).
	GetLinkRow(ctx context.Context, linkID string) *sql.Row
	// GetLinkForDeleteRow returns the cleanup projection for a
	// non-deleted link (Pattern-D).
	GetLinkForDeleteRow(ctx context.Context, linkID string) *sql.Row
	// MarkLinkDeleted soft-deletes the link (status 'deleted').
	MarkLinkDeleted(ctx context.Context, linkID string) error

	// GetAgentEndpointIP returns COALESCE(public_ipv4, agent_public_ip)
	// for endpoint detection ('' if none / unknown agent).
	GetAgentEndpointIP(ctx context.Context, agentID string) (string, error)
	// GetAgentHostnameAndIP returns (hostname, public_ip) for the
	// available-agents listing.
	GetAgentHostnameAndIP(ctx context.Context, agentID string) (string, string, error)
	// ListUsedPortsRows returns the listen_ports already used by an
	// agent's interfaces (Pattern-D row-handoff for port allocation).
	ListUsedPortsRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListInterfaceAddressesRows returns all non-empty interface
	// addresses (Pattern-D row-handoff for subnet suggestion).
	ListInterfaceAddressesRows(ctx context.Context) (*sql.Rows, error)
	// UpsertS2SPeer inserts (or updates on conflict) the routing peer
	// the wizard adds to a site interface.
	UpsertS2SPeer(ctx context.Context, interfaceID int, pubKey, peerName, endpoint, allowedIPs string, keepalive int) error
}
