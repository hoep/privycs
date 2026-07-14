package repository

import (
	"context"
	"database/sql"
)

// RouteDiscoverySQL is the production *sql.DB-backed RouteDiscoveryRepository.
type RouteDiscoverySQL struct {
	db *sql.DB
}

// NewRouteDiscoverySQL returns a RouteDiscoverySQL bound to the given *sql.DB.
func NewRouteDiscoverySQL(db *sql.DB) *RouteDiscoverySQL {
	return &RouteDiscoverySQL{db: db}
}

// ListAgentRouteCIDRsRows -- removeStaleAgentRoutes query. SQL preserved
// verbatim.
func (r *RouteDiscoverySQL) ListAgentRouteCIDRsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT destination_cidr FROM routing_agent_routes WHERE agent_id = $1`, agentID)
}

// DeleteAgentRoute -- removeStaleAgentRoutes delete. SQL preserved verbatim.
func (r *RouteDiscoverySQL) DeleteAgentRoute(ctx context.Context, agentID, cidr string) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM routing_agent_routes WHERE agent_id = $1 AND destination_cidr = $2`, agentID, cidr)
	return err
}

// UpsertAgentRoute -- storeAgentRoute. SQL preserved verbatim (7 values
// variadic; last_seen/discovered_at use NOW()).
func (r *RouteDiscoverySQL) UpsertAgentRoute(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_agent_routes (
			agent_id,
			destination_cidr,
			gateway,
			interface_name,
			metric,
			routing_table_id,
			is_manageable,
			last_seen,
			discovered_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		ON CONFLICT (agent_id, destination_cidr, routing_table_id)
		DO UPDATE SET
			gateway = EXCLUDED.gateway,
			interface_name = EXCLUDED.interface_name,
			metric = EXCLUDED.metric,
			last_seen = NOW()
	`, args...)
	return err
}

// InsertRoutingSyncLog -- storeRouteDiscoveryEvent. SQL preserved verbatim
// (6 values variadic).
func (r *RouteDiscoverySQL) InsertRoutingSyncLog(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_sync_log (
			agent_id,
			sync_timestamp,
			success,
			routes_applied,
			routes_removed,
			error_message
		) VALUES ($1, $2, $3, $4, $5, $6)
	`, args...)
	return err
}

// --- routing-sync broadcast/health (websocket_routing_sync.go) ---

// ListAgentsInGroupRows -- broadcastRoutingResync group query. SQL preserved
// verbatim.
func (r *RouteDiscoverySQL) ListAgentsInGroupRows(ctx context.Context, groupID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT agent_id FROM agent_group_members
		WHERE agent_group_id = $1
	`, groupID)
}

// ListActiveAgentsInGroupRows migrated from
// cmd/gateway/routing_wireguard_sync.go's agent-group target resolution.
//
// The migrated SQL filtered on is_active and ordered by joined_at. Neither
// column exists on agent_group_members (its columns are id, agent_group_id,
// agent_id, added_at, added_by, metadata), so the query failed with
// ERROR: column "is_active" does not exist on every call and every
// group-scoped route assignment resolved to an empty agent list. Membership
// is the only state this table models -- the row's existence IS the
// membership -- so the predicate is dropped and the ordering moves to the
// real timestamp column, added_at.
func (r *RouteDiscoverySQL) ListActiveAgentsInGroupRows(ctx context.Context, groupID interface{}) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT agent_id
		FROM agent_group_members
		WHERE agent_group_id = $1
		ORDER BY added_at ASC
	`, groupID)
}

// ListStaleRoutingSyncAgentsRows -- performRoutingSyncHealthCheck. SQL
// preserved verbatim.
func (r *RouteDiscoverySQL) ListStaleRoutingSyncAgentsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT agent_id
		FROM (
			SELECT agent_id,
				   MAX(sync_timestamp) as last_sync
			FROM routing_sync_log
			GROUP BY agent_id
			HAVING MAX(sync_timestamp) < NOW() - INTERVAL '30 minutes'
		) stale_agents
	`)
}
