package repository

import (
	"context"
	"database/sql"
	"time"
)

// OverlayCleanupSQL is the production *sql.DB-backed OverlayCleanupRepository.
type OverlayCleanupSQL struct {
	db *sql.DB
}

// NewOverlayCleanupSQL returns an OverlayCleanupSQL bound to the given *sql.DB.
func NewOverlayCleanupSQL(db *sql.DB) *OverlayCleanupSQL {
	return &OverlayCleanupSQL{db: db}
}

// ListAgentWGPeerBypassIPsRows -- pruneOrphanBypassRules wg query. SQL
// preserved verbatim.
func (r *OverlayCleanupSQL) ListAgentWGPeerBypassIPsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT COALESCE(p.wg_interface_ip, ''), COALESCE(p.allowed_ips, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
	`, agentID)
}

// ListAgentOpenVPNClientBypassIPsRows -- pruneOrphanBypassRules ovpn query.
// SQL preserved verbatim (host()-rendered inet columns + static_ip).
func (r *OverlayCleanupSQL) ListAgentOpenVPNClientBypassIPsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT COALESCE(host(c.assigned_ip), ''), COALESCE(host(c.assigned_ip_ipv6), ''),
		       COALESCE(host(c.assigned_ipv6), ''), COALESCE(host(c.virtual_address), ''),
		       COALESCE(host(c.virtual_address_ipv6), ''), COALESCE(c.static_ip, '')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1
	`, agentID)
}

// ListAgentIPSecConnVIPsRows -- pruneOrphanBypassRules ipsec query. SQL
// preserved verbatim.
func (r *OverlayCleanupSQL) ListAgentIPSecConnVIPsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT COALESCE(c.virtual_ip, ''), COALESCE(c.virtual_ip_ipv6, '')
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1
	`, agentID)
}

// ListAgentLiveWGPeerIDsRows -- loadExpectedState wg query. SQL preserved
// verbatim.
func (r *OverlayCleanupSQL) ListAgentLiveWGPeerIDsRows(ctx context.Context, agentID string, graceCutoff time.Time) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND (p.is_connected = true
		       OR (p.last_handshake IS NOT NULL AND p.last_handshake > $2))
	`, agentID, graceCutoff)
}

// ListAgentLiveOpenVPNClientIDsRows -- loadExpectedState ovpn query. SQL
// preserved verbatim.
func (r *OverlayCleanupSQL) ListAgentLiveOpenVPNClientIDsRows(ctx context.Context, agentID string, graceCutoff time.Time) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT c.id
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1
		  AND (c.is_connected = true
		       OR (c.last_connection IS NOT NULL AND c.last_connection > $2))
	`, agentID, graceCutoff)
}

// ListAgentIPSecConnIDsRows -- loadExpectedState ipsec query. SQL preserved
// verbatim.
func (r *OverlayCleanupSQL) ListAgentIPSecConnIDsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT ic.id
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.agent_id = $1
	`, agentID)
}
