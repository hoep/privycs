package repository

import (
	"context"
	"database/sql"
)

// NetworkAccessSyncRepository abstracts SQL access for the per-agent network
// access rule sync (cmd/gateway/network_access_sync.go): the
// firewall_rules_cache write-through, the VPN-client-to-user mapping readers
// (WG/OpenVPN/IPSec), and the user/group/matrix network-access-grant
// resolution.
//
// The grant readers use Pattern-D rows-handoff because the scan targets
// (NetworkAccessSyncEntry with pq array columns) live in package main.
//
// Scope (Phase 2.57): the 6 inline-SQL sites in network_access_sync.go (the
// generic grant-scan site serves 3 static queries, so it maps to 3 named
// methods here).
type NetworkAccessSyncRepository interface {
	// ReplaceAgentFirewallRulesCache replaces all cached firewall rules of an
	// agent. The new rows are pending until the agent confirms them.
	ReplaceAgentFirewallRulesCache(ctx context.Context, agentID string, rows []FirewallRuleCacheRow) error
	// ListVPNClientUserMappingsRows returns the user-assigned VPN client
	// addresses (WG + OpenVPN + IPSec union) for an agent (Pattern-D).
	ListVPNClientUserMappingsRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListUnassignedClientPeersRows returns client-facing WG peers with no
	// user_id (default-deny targets) for an agent (Pattern-D).
	ListUnassignedClientPeersRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListClientSubnetSourcesRows returns the raw address/pool strings of the
	// agent's client-facing interfaces (WG, OpenVPN, IPsec), one per row.
	ListClientSubnetSourcesRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// GetUserEmailRow returns a user's email for logging/display and
	// is_active (Pattern-D).
	GetUserEmailRow(ctx context.Context, userID string) *sql.Row
	// ListDirectNetworkAccessRows returns direct user_network_access grants
	// (Pattern-D).
	ListDirectNetworkAccessRows(ctx context.Context, userID string) (*sql.Rows, error)
	// ListGroupNetworkAccessRows returns group_network_access grants via
	// group membership (Pattern-D).
	ListGroupNetworkAccessRows(ctx context.Context, userID string) (*sql.Rows, error)
	// ListMatrixNetworkAccessRows returns access_control_matrix grants
	// (all 4 user/network-group variants) (Pattern-D).
	ListMatrixNetworkAccessRows(ctx context.Context, userID string) (*sql.Rows, error)
}

// FirewallRuleCacheRow is one per-client rule in firewall_rules_cache.
type FirewallRuleCacheRow struct {
	UserID          string
	Content         string
	SourceIP        string
	DestinationCIDR string
	Action          string
	PeerName        string
	VPNProtocol     string
}
