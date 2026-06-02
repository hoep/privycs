package repository

import (
	"context"
	"database/sql"
)

// RouteDiscoveryRepository abstracts SQL access for agent route discovery
// (cmd/gateway/route_discovery_handler.go): the routing_agent_routes
// list/delete/upsert reconciliation and the routing_sync_log audit insert.
// (The agent-discovered networks insert lives on NetworksSQL.)
//
// Scope (Phase 2.75): 4 of the 5 inline-SQL sites in route_discovery_handler.go.
type RouteDiscoveryRepository interface {
	// ListAgentRouteCIDRsRows returns the destination_cidr of every stored
	// route for an agent, for stale-route reconciliation (Pattern-D).
	ListAgentRouteCIDRsRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// DeleteAgentRoute removes one stale route by (agent_id, destination_cidr).
	DeleteAgentRoute(ctx context.Context, agentID, cidr string) error
	// UpsertAgentRoute inserts-or-updates a discovered route keyed by
	// (agent_id, destination_cidr, routing_table_id) (7 values variadic).
	UpsertAgentRoute(ctx context.Context, args ...interface{}) error
	// InsertRoutingSyncLog appends a routing_sync_log audit row (6 values
	// variadic).
	InsertRoutingSyncLog(ctx context.Context, args ...interface{}) error
}
