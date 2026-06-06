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
	// variadic). Shared by route_discovery_handler.go and
	// websocket_routing_sync.go (byte-identical SQL).
	InsertRoutingSyncLog(ctx context.Context, args ...interface{}) error

	// --- routing-sync broadcast/health (websocket_routing_sync.go) ---

	// ListAgentsInGroupRows returns the agent_ids in an agent group, for the
	// group routing-resync broadcast (Pattern-D).
	ListAgentsInGroupRows(ctx context.Context, groupID string) (*sql.Rows, error)

	// ListActiveAgentsInGroupRows returns the active agent_ids in an agent
	// group ordered by join time -- the WireGuard routing-sync target
	// resolution. Distinct from ListAgentsInGroupRows: it filters is_active and
	// orders by joined_at. groupID is interface{} so the caller's uuid.UUID
	// binds verbatim without coupling the repository to a UUID library.
	// Pattern-D row-handoff.
	ListActiveAgentsInGroupRows(ctx context.Context, groupID interface{}) (*sql.Rows, error)
	// ListStaleRoutingSyncAgentsRows returns agent_ids whose most recent
	// routing_sync_log is older than 30 minutes (Pattern-D).
	ListStaleRoutingSyncAgentsRows(ctx context.Context) (*sql.Rows, error)
}
