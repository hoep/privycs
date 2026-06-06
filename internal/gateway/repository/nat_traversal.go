package repository

import "context"

// NATTraversalRepository covers SQL against the NAT-traversal tables
// (tcp_tunnels and friends) used by the TCP-tunnel admin handlers and
// the agent-side NAT-traversal push pipeline.
//
// Scope (Phase 2.3): one method covering two byte-identical inline
// SELECT sites in cmd/gateway/nat_traversal_api.go. The richer SQL in
// cmd/gateway/nat_traversal_db.go (10+ sites mixing CRUD and queries)
// is its own larger migration target -- carving the API-layer
// agent-lookup out first keeps that file isolated and gives us a seam
// for the next batch.
type NATTraversalRepository interface {
	// GetTunnelAgentID returns tcp_tunnels.agent_id for the given
	// tunnel id. Used by the admin push/delete handlers to determine
	// which agent should receive the post-mutation tcp-tunnel config
	// push. Both inline sites in cmd/gateway/nat_traversal_api.go
	// silently ignore the error ("_ = ... .Scan(&agentID)") and check
	// `if agentID != ""` -- the method preserves that contract by
	// returning the agentID even when err is non-nil (it will be
	// the empty zero-value), so callers can drop the err themselves.
	//
	// Note: cmd/gateway/nat_traversal_db.go holds the rest of the
	// NAT-traversal data layer behind (g *Gateway) methods. Those
	// already form a typed seam at the handler boundary -- no inline
	// SQL in handlers -- so they are intentionally NOT mirrored here.
	// Phase 3 (service-layer extraction) is the right place to flatten
	// them if needed.
	GetTunnelAgentID(ctx context.Context, tunnelID int) (string, error)

	// GetInterfaceNameAndPort returns (interface_name, listen_port) for an
	// interface scoped to an agent -- the lookup HandleCreateTCPTunnel does
	// before allocating a TCP port. listen_port falls back to 51820 via
	// COALESCE. A no-rows result surfaces as the error so the caller can
	// respond 404.
	GetInterfaceNameAndPort(ctx context.Context, interfaceID int, agentID string) (string, int, error)
}
