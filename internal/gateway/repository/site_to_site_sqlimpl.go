package repository

import (
	"context"
	"database/sql"
)

// SiteToSiteSQL is the production *sql.DB-backed SiteToSiteRepository.
type SiteToSiteSQL struct {
	db *sql.DB
}

// NewSiteToSiteSQL returns a SiteToSiteSQL bound to the given *sql.DB.
func NewSiteToSiteSQL(db *sql.DB) *SiteToSiteSQL {
	return &SiteToSiteSQL{db: db}
}

// InsertLink migrated from handleCreateQuickLink. SQL preserved verbatim
// (status literal 'deploying', RETURNING id).
func (r *SiteToSiteSQL) InsertLink(ctx context.Context, name, aAgent, aSubnet, aLAN, bAgent, bSubnet, bLAN string) (string, error) {
	var linkID string
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO site_to_site_links (link_name, site_a_agent_id, site_a_subnet, site_a_lan_networks, site_b_agent_id, site_b_subnet, site_b_lan_networks, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'deploying') RETURNING id`,
		name, aAgent, aSubnet, aLAN, bAgent, bSubnet, bLAN).Scan(&linkID)
	return linkID, err
}

// UpdateLinkStatus migrated from deployQuickLink's updateStatus closure.
func (r *SiteToSiteSQL) UpdateLinkStatus(ctx context.Context, status, errMsg, linkID string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE site_to_site_links SET status = $1, error_message = $2, updated_at = NOW() WHERE id = $3",
		status, errMsg, linkID)
	return err
}

// UpdateLinkInterfaceIDs migrated from deployQuickLink.
func (r *SiteToSiteSQL) UpdateLinkInterfaceIDs(ctx context.Context, aIfaceID, bIfaceID int, linkID string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE site_to_site_links SET site_a_interface_id = $1, site_b_interface_id = $2 WHERE id = $3",
		aIfaceID, bIfaceID, linkID)
	return err
}

// ListLinksRows migrated from handleListLinks. SQL preserved verbatim
// (LEFT JOIN agent_configurations for hostnames, status != 'deleted').
func (r *SiteToSiteSQL) ListLinksRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT l.id, l.link_name, l.site_a_agent_id, l.site_a_subnet, l.site_a_lan_networks,
		        l.site_b_agent_id, l.site_b_subnet, l.site_b_lan_networks,
		        l.status, l.error_message, l.created_at,
		        COALESCE(a1.agent_hostname, l.site_a_agent_id) as site_a_hostname,
		        COALESCE(a2.agent_hostname, l.site_b_agent_id) as site_b_hostname
		 FROM site_to_site_links l
		 LEFT JOIN agent_configurations a1 ON a1.agent_id = l.site_a_agent_id
		 LEFT JOIN agent_configurations a2 ON a2.agent_id = l.site_b_agent_id
		 WHERE l.status != 'deleted'
		 ORDER BY l.created_at DESC`)
}

// GetLinkRow migrated from handleGetLink. SQL preserved verbatim.
func (r *SiteToSiteSQL) GetLinkRow(ctx context.Context, linkID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT link_name, site_a_agent_id, site_a_subnet, site_a_interface_id,
		        site_b_agent_id, site_b_subnet, site_b_interface_id, status, error_message, created_at
		 FROM site_to_site_links WHERE id = $1`, linkID)
}

// GetLinkForDeleteRow migrated from handleDeleteLink. SQL preserved
// verbatim (status != 'deleted' guard).
func (r *SiteToSiteSQL) GetLinkForDeleteRow(ctx context.Context, linkID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT site_a_agent_id, site_b_agent_id, site_a_interface_id, site_b_interface_id, link_name
		 FROM site_to_site_links WHERE id = $1 AND status != 'deleted'`, linkID)
}

// MarkLinkDeleted migrated from handleDeleteLink.
func (r *SiteToSiteSQL) MarkLinkDeleted(ctx context.Context, linkID string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE site_to_site_links SET status = 'deleted', updated_at = NOW() WHERE id = $1", linkID)
	return err
}

// GetAgentEndpointIP migrated from detectEndpoint. SQL preserved verbatim.
func (r *SiteToSiteSQL) GetAgentEndpointIP(ctx context.Context, agentID string) (string, error) {
	var ip string
	err := r.db.QueryRowContext(ctx,
		"SELECT COALESCE(public_ipv4, agent_public_ip, '') FROM agent_configurations WHERE agent_id = $1",
		agentID).Scan(&ip)
	return ip, err
}

// GetAgentHostnameAndIP migrated from handleAvailableAgents. SQL
// preserved verbatim.
func (r *SiteToSiteSQL) GetAgentHostnameAndIP(ctx context.Context, agentID string) (string, string, error) {
	var hostname, publicIP string
	err := r.db.QueryRowContext(ctx,
		"SELECT COALESCE(agent_hostname, ''), COALESCE(public_ipv4, agent_public_ip, '') FROM agent_configurations WHERE agent_id = $1",
		agentID).Scan(&hostname, &publicIP)
	return hostname, publicIP, err
}

// ListUsedPortsRows migrated from findAvailablePort. SQL preserved verbatim.
func (r *SiteToSiteSQL) ListUsedPortsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		"SELECT listen_port FROM wireguard_interfaces WHERE agent_id = $1 AND listen_port > 0", agentID)
}

// ListInterfaceAddressesRows migrated from handleSuggestSubnet. SQL
// preserved verbatim.
func (r *SiteToSiteSQL) ListInterfaceAddressesRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		"SELECT address FROM wireguard_interfaces WHERE address IS NOT NULL AND address != ''")
}

// UpsertS2SPeer migrated from addPeerOnAgent. SQL preserved verbatim
// (peer_type literal 'routing', in_config_file true, ON CONFLICT
// (interface_id, public_key) refresh of endpoint/allowed_ips).
func (r *SiteToSiteSQL) UpsertS2SPeer(ctx context.Context, interfaceID int, pubKey, peerName, endpoint, allowedIPs string, keepalive int) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO wireguard_peers (interface_id, public_key, peer_name, peer_type, endpoint, allowed_ips, persistent_keepalive, in_config_file, created_at, updated_at)
		 VALUES ($1, $2, $3, 'routing', $4, $5, $6, true, NOW(), NOW())
		 ON CONFLICT (interface_id, public_key) DO UPDATE SET
		   endpoint = EXCLUDED.endpoint, allowed_ips = EXCLUDED.allowed_ips, in_config_file = true, updated_at = NOW()`,
		interfaceID, pubKey, peerName, endpoint, allowedIPs, keepalive)
	return err
}
