package repository

import (
	"context"
	"database/sql"
	"time"
)

// OverlayCleanupRepository abstracts SQL access for the overlay orphan-rule
// cleanup worker (cmd/gateway/overlay_cleanup_worker.go): the authoritative
// per-agent client-address set used to prune orphan bypass rules, and the
// live/known table-name set used to spare in-use overlay namespaces.
//
// All readers use Pattern-D rows-handoff -- the scan loops and the
// derived-table-name logic stay in package main with the worker.
//
// Scope (Phase 2.56): the 6 inline-SQL sites in overlay_cleanup_worker.go.
type OverlayCleanupRepository interface {
	// ListAgentWGPeerBypassIPsRows returns (wg_interface_ip, allowed_ips)
	// for every WireGuard peer on an agent.
	ListAgentWGPeerBypassIPsRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAgentOpenVPNClientBypassIPsRows returns the six address-bearing
	// columns (host()-rendered inet + static_ip) for every OpenVPN client on
	// an agent.
	ListAgentOpenVPNClientBypassIPsRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAgentIPSecConnVIPsRows returns (virtual_ip, virtual_ip_ipv6) for
	// every IPSec connection on an agent.
	ListAgentIPSecConnVIPsRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// ListAgentLiveWGPeerIDsRows returns the ids of WireGuard peers on an
	// agent that are connected or within the grace cutoff.
	ListAgentLiveWGPeerIDsRows(ctx context.Context, agentID string, graceCutoff time.Time) (*sql.Rows, error)
	// ListAgentLiveOpenVPNClientIDsRows returns the ids of OpenVPN clients on
	// an agent that are connected or within the grace cutoff.
	ListAgentLiveOpenVPNClientIDsRows(ctx context.Context, agentID string, graceCutoff time.Time) (*sql.Rows, error)
	// ListAgentIPSecConnIDsRows returns the ids of all IPSec connections on
	// an agent (no grace filter -- IPSec teardown handles its own cleanup).
	ListAgentIPSecConnIDsRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
