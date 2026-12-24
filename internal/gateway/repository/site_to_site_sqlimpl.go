package repository

import (
	"context"
	"database/sql"
	"fmt"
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
func (r *SiteToSiteSQL) InsertLink(ctx context.Context, name, aAgent, aSubnet, aLAN, bAgent, bSubnet, bLAN, serverSide string) (string, error) {
	var linkID string
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO site_to_site_links (link_name, site_a_agent_id, site_a_subnet, site_a_lan_networks, site_b_agent_id, site_b_subnet, site_b_lan_networks, server_side, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'deploying') RETURNING id`,
		name, aAgent, aSubnet, aLAN, bAgent, bSubnet, bLAN, serverSide).Scan(&linkID)
	return linkID, err
}

// UpdateLinkStatus migrated from deployQuickLink's updateStatus closure.
func (r *SiteToSiteSQL) UpdateLinkStatus(ctx context.Context, status, errMsg, linkID string) error {
	// WHERE status <> 'deleted' so an in-flight async (re)deploy goroutine cannot
	// resurrect a link that was deleted mid-deploy (status-update race).
	_, err := r.db.ExecContext(ctx,
		"UPDATE site_to_site_links SET status = $1, error_message = $2, updated_at = NOW() WHERE id = $3 AND status <> 'deleted'",
		status, errMsg, linkID)
	return err
}

// UpdateLinkInterfaceIDs migrated from deployQuickLink.
func (r *SiteToSiteSQL) UpdateLinkInterfaceIDs(ctx context.Context, aIfaceID, bIfaceID int, linkID string) error {
	_, err := r.db.ExecContext(ctx,
		// An external side (router, FRITZ!Box) has no interface: 0 becomes
		// NULL. Both columns reference wireguard_interfaces(id), so 0 failed
		// the UPDATE and neither side's id was stored.
		"UPDATE site_to_site_links SET site_a_interface_id = NULLIF($1, 0), site_b_interface_id = NULLIF($2, 0) WHERE id = $3",
		aIfaceID, bIfaceID, linkID)
	return err
}

// UpdateLinkTransit stores the dedicated transit /30 allocated for the link.
func (r *SiteToSiteSQL) UpdateLinkTransit(ctx context.Context, transitSubnet, linkID string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE site_to_site_links SET transit_subnet = $1, updated_at = NOW() WHERE id = $2",
		transitSubnet, linkID)
	return err
}

// UpdateLinkFields persists edited link values (name, both subnets, both LAN
// network CSV lists). The transit_subnet is intentionally NOT touched here:
// an edit re-uses the existing transit /30 rather than reallocating.
func (r *SiteToSiteSQL) UpdateLinkFields(ctx context.Context, linkID, name, aSubnet, aLAN, bSubnet, bLAN, serverSide string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE site_to_site_links
		    SET link_name = $1, site_a_subnet = $2, site_a_lan_networks = $3,
		        site_b_subnet = $4, site_b_lan_networks = $5, server_side = $6, updated_at = NOW()
		  WHERE id = $7`,
		name, aSubnet, aLAN, bSubnet, bLAN, serverSide, linkID)
	return err
}

// UpdateLinkExternalSide stores the external-endpoint fields for one side ('a' or
// 'b'): its type, WireGuard public key, reachable endpoint, device [Interface]
// Address, and the (already-encrypted by the caller) rendered .conf — stored in the
// private_key_encrypted column, which holds this side's secret material.
func (r *SiteToSiteSQL) UpdateLinkExternalSide(ctx context.Context, linkID, side, endpointType, publicKey, endpoint, deviceAddress, encConfig string) error {
	if side != "a" && side != "b" {
		return fmt.Errorf("invalid side %q", side)
	}
	// #nosec G201 -- `side` is validated to 'a'|'b' above; all values are parameterized
	q := fmt.Sprintf(`UPDATE site_to_site_links
	        SET site_%[1]s_endpoint_type = $1, site_%[1]s_public_key = $2, site_%[1]s_endpoint = $3,
	            site_%[1]s_device_address = $4, site_%[1]s_private_key_encrypted = $5, updated_at = NOW()
	      WHERE id = $6`, side)
	_, err := r.db.ExecContext(ctx, q, endpointType, publicKey, endpoint, deviceAddress, encConfig, linkID)
	return err
}

// GetLinkExternalConfig returns the endpoint_type and the stored (still-encrypted)
// rendered .conf for one side, for the download endpoint.
func (r *SiteToSiteSQL) GetLinkExternalConfig(ctx context.Context, linkID, side string) (endpointType, encConfig string, err error) {
	if side != "a" && side != "b" {
		return "", "", fmt.Errorf("invalid side %q", side)
	}
	var et, cfg sql.NullString
	// #nosec G201 -- `side` is validated to 'a'|'b' above; linkID is parameterized
	q := fmt.Sprintf(`SELECT site_%[1]s_endpoint_type, site_%[1]s_private_key_encrypted FROM site_to_site_links WHERE id = $1`, side)
	if err = r.db.QueryRowContext(ctx, q, linkID).Scan(&et, &cfg); err != nil {
		return "", "", err
	}
	return et.String, cfg.String, nil
}

// CountActiveLinks returns the number of links whose status is not 'deleted'.
// Used for the frontend site_to_site_count broadcast.
func (r *SiteToSiteSQL) CountActiveLinks(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM site_to_site_links WHERE status <> 'deleted'").Scan(&count)
	return count, err
}

// GetLinkEditContextRow returns the agent IDs, interface IDs, interface name
// (link_name) and stored transit_subnet needed to re-deploy a link on edit.
func (r *SiteToSiteSQL) GetLinkEditContextRow(ctx context.Context, linkID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT site_a_agent_id, site_a_interface_id, site_b_agent_id, site_b_interface_id,
		        link_name, COALESCE(transit_subnet, '') as transit_subnet
		 FROM site_to_site_links WHERE id = $1 AND status != 'deleted'`, linkID)
}

// GetPeerHandshakeRow returns the latest is_connected/last_handshake state for
// a peer identified by interface_id + public_key, used by the post-deploy
// handshake finalization check. Returns sql.ErrNoRows if the peer row is
// absent (e.g. metrics not yet reported).
func (r *SiteToSiteSQL) GetPeerHandshakeRow(ctx context.Context, interfaceID int, publicKey string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT COALESCE(is_connected, false), last_handshake
		 FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2`,
		interfaceID, publicKey)
}

// GetInterfacePeerInfoRow returns a WireGuard interface's own public key and
// listen port. Used on edit to re-apply the peer on the OTHER side without
// re-deploying the interface or regenerating keys (which would orphan peers).
func (r *SiteToSiteSQL) GetInterfacePeerInfoRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT COALESCE(private_key_encrypted, ''), COALESCE(public_key, ''), COALESCE(listen_port, 0)
		 FROM wireguard_interfaces WHERE id = $1`, interfaceID)
}

// ListUsedTransitSubnetsRows returns all transit /30s currently in use by
// non-deleted links, for transit-subnet allocation.
func (r *SiteToSiteSQL) ListUsedTransitSubnetsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		"SELECT transit_subnet FROM site_to_site_links WHERE transit_subnet IS NOT NULL AND transit_subnet <> '' AND status <> 'deleted'")
}

// ListLinksRows migrated from handleListLinks. SQL preserved verbatim
// (LEFT JOIN agent_configurations for hostnames, status != 'deleted').
func (r *SiteToSiteSQL) ListLinksRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT l.id, l.link_name, l.site_a_agent_id, l.site_a_subnet, l.site_a_lan_networks,
		        l.site_b_agent_id, l.site_b_subnet, l.site_b_lan_networks,
		        l.status, l.error_message, l.created_at,
		        COALESCE(a1.agent_hostname, l.site_a_agent_id) as site_a_hostname,
		        COALESCE(a2.agent_hostname, l.site_b_agent_id) as site_b_hostname,
		        COALESCE(l.transit_subnet, '') as transit_subnet,
		        COALESCE(l.server_side, 'a') as server_side,
		        l.site_a_interface_id, l.site_b_interface_id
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
		        site_b_agent_id, site_b_subnet, site_b_interface_id, status, error_message, created_at,
		        COALESCE(transit_subnet, '') as transit_subnet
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
		"SELECT COALESCE(NULLIF(public_ipv4, ''), agent_public_ip, '') FROM agent_configurations WHERE agent_id = $1",
		agentID).Scan(&ip)
	return ip, err
}

// GetAgentHostnameAndIP migrated from handleAvailableAgents. SQL
// preserved verbatim.
func (r *SiteToSiteSQL) GetAgentHostnameAndIP(ctx context.Context, agentID string) (string, string, error) {
	var hostname, publicIP string
	err := r.db.QueryRowContext(ctx,
		"SELECT COALESCE(agent_hostname, ''), COALESCE(NULLIF(public_ipv4, ''), agent_public_ip, '') FROM agent_configurations WHERE agent_id = $1",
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
	// Own site-to-site peers with the built-in 'system' user. The network-access
	// ACL generator (network_access_sync.go) resolves a peer's allowed-destination
	// whitelist from its user_id's network grants; a peer with NULL user_id is
	// treated as unassigned -> default-deny, so the s2s tunnel can reach nothing
	// behind this hub (only the auto-added overlay networks). The 'system' user
	// holds the site's network grants, so assigning it here is what makes s2s LAN
	// access work. Set on both INSERT and ON CONFLICT so a re-deploy also heals any
	// pre-existing peer row that was created (before this fix) with a NULL owner.
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO wireguard_peers (interface_id, public_key, peer_name, peer_type, user_id, endpoint, allowed_ips, persistent_keepalive, in_config_file, created_at, updated_at)
		 VALUES ($1, $2, $3, 'routing', 'system', $4, $5, $6, true, NOW(), NOW())
		 ON CONFLICT (interface_id, public_key) DO UPDATE SET
		   user_id = 'system', endpoint = EXCLUDED.endpoint, allowed_ips = EXCLUDED.allowed_ips, in_config_file = true, updated_at = NOW()`,
		interfaceID, pubKey, peerName, endpoint, allowedIPs, keepalive)
	return err
}

// GetInterfaceNameByID returns the live interface_name of a WireGuard interface
// by its primary key. Used on edit/re-deploy so the interface name is taken from
// what is actually deployed rather than re-derived from the (mutable) link name:
// a link rename must NOT drift the interface name, or the re-deploy creates a
// differently-named interface that collides with the old one's routes
// ("RTNETLINK answers: File exists").
func (r *SiteToSiteSQL) GetInterfaceNameByID(ctx context.Context, interfaceID int) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(interface_name, '') FROM wireguard_interfaces WHERE id = $1`,
		interfaceID).Scan(&name)
	return name, err
}

// PruneStaleS2SPeers removes superseded site-to-site routing peers on an
// interface: every 'routing' peer whose public key differs from keepPubKey (the
// one just (re)deployed). A site-to-site link owns a dedicated interface with a
// single remote peer; a re-deploy/edit that regenerates the WireGuard keys
// produces a new public key, leaving the previous row behind. The agent already
// drops such dead peers via config-file reconciliation, so they only pollute the
// DB/UI. Returns the number of pruned rows.
func (r *SiteToSiteSQL) PruneStaleS2SPeers(ctx context.Context, interfaceID int, keepPubKey string) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM wireguard_peers
		 WHERE interface_id = $1 AND peer_type = 'routing' AND public_key <> $2`,
		interfaceID, keepPubKey)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// SetS2SPeerPresharedKey stores the (already encrypted) preshared key of a
// site-to-site routing peer. The interface config is rebuilt from the DB on
// several paths (autostart, reconnect), so a key that exists only in the live
// .conf would be dropped on the next rebuild.
func (r *SiteToSiteSQL) SetS2SPeerPresharedKey(ctx context.Context, interfaceID int, pubKey, pskEncrypted string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE wireguard_peers SET preshared_key_encrypted = $3, encryption_method = 'aes-256-gcm', updated_at = NOW()
		 WHERE interface_id = $1 AND public_key = $2`,
		interfaceID, pubKey, pskEncrypted)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return fmt.Errorf("peer %d/%s: %d rows updated, want 1", interfaceID, pubKey, n)
	}
	return nil
}

// GetS2SPeerPresharedKey returns the encrypted preshared key of a routing peer
// (” when the peer has none).
func (r *SiteToSiteSQL) GetS2SPeerPresharedKey(ctx context.Context, interfaceID int, pubKey string) (string, error) {
	var enc sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT preshared_key_encrypted FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2`,
		interfaceID, pubKey).Scan(&enc)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return enc.String, err
}

// GetInterfaceNameAndPublicKey returns the live interface name and public key
// of a WireGuard interface.
func (r *SiteToSiteSQL) GetInterfaceNameAndPublicKey(ctx context.Context, interfaceID int) (string, string, error) {
	var name, pub string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(interface_name, ''), COALESCE(public_key, '') FROM wireguard_interfaces WHERE id = $1`,
		interfaceID).Scan(&name, &pub)
	return name, pub, err
}

// SetLinkTuning stores a link's MTU and keepalive. Before migration
// 20261222150000 the columns do not exist; then nothing is stored (and the
// edit form falls back to its defaults, as before).
func (r *SiteToSiteSQL) SetLinkTuning(ctx context.Context, linkID string, mtu, keepalive int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE site_to_site_links SET mtu = $1, persistent_keepalive = $2 WHERE id = $3`, mtu, keepalive, linkID)
	if isUndefinedColumn(err) {
		return nil
	}
	return err
}

// ListLinkTuning returns the stored MTU and keepalive per link id (links
// without values are left out). Empty before migration 20261222150000.
func (r *SiteToSiteSQL) ListLinkTuning(ctx context.Context) (map[string][2]int, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id::text, mtu, persistent_keepalive FROM site_to_site_links WHERE mtu IS NOT NULL OR persistent_keepalive IS NOT NULL`)
	if isUndefinedColumn(err) {
		return map[string][2]int{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string][2]int{}
	for rows.Next() {
		var id string
		var mtu, ka sql.NullInt64
		if err := rows.Scan(&id, &mtu, &ka); err != nil {
			return nil, err
		}
		out[id] = [2]int{int(mtu.Int64), int(ka.Int64)}
	}
	return out, rows.Err()
}
