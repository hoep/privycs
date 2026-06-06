package repository

import (
	"context"
	"database/sql"
)

// IPSecIPChangeRepository abstracts SQL access for the IPSec client IP-change
// reroute handler (cmd/gateway/websocket_ipsec_ip_change_handler.go): the
// three connection-match strategies, the routing-policy gate, and the
// remote_address write before a geo-triggered reroute.
//
// Scope (Phase 2.78): the 5 inline-SQL sites in
// websocket_ipsec_ip_change_handler.go.
type IPSecIPChangeRepository interface {
	// FindIPSecConnectionByRemoteIDRow matches by interface_name + agent +
	// remote_id (strategy 1) (Pattern-D).
	FindIPSecConnectionByRemoteIDRow(ctx context.Context, interfaceName, agentID, remoteID string) *sql.Row
	// FindIPSecConnectionByNameRow matches by interface_name + agent +
	// case-insensitive connection_name (strategy 2) (Pattern-D).
	FindIPSecConnectionByNameRow(ctx context.Context, interfaceName, agentID, remoteUser string) *sql.Row
	// FindIPSecConnectionByInterfaceRow matches any connection on the
	// interface (strategy 3 fallback) (Pattern-D).
	FindIPSecConnectionByInterfaceRow(ctx context.Context, interfaceName, agentID string) *sql.Row
	// GetIPSecConnectionRoutingPolicyRow returns the active IPSec routing
	// policy for a connection (Pattern-D).
	GetIPSecConnectionRoutingPolicyRow(ctx context.Context, connectionID int) *sql.Row
	// UpdateIPSecConnectionRemoteAddress writes the new remote_address before
	// rerouting.
	UpdateIPSecConnectionRemoteAddress(ctx context.Context, newIP string, connectionID int) error
}
