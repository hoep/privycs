package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

// PostgresEndpointHistoryRepository implements EndpointHistoryRepository using PostgreSQL.
//
// SCHEMA REALITY (verified against the live database, 2026-07-14).
// overlay_endpoint_history EXISTS and is very much alive -- 552,755 rows, currently at id
// ~1,054,505 -- but its shape is PEER-CENTRIC and has nothing in common with the
// provider-centric entity this repository tries to persist. The real columns are:
//
//	id (bigint), event_type (varchar NOT NULL), peer_id, peer_name, old_status, new_status,
//	exit_peer_id, exit_peer_name, exit_endpoint, exit_country, routing_policy,
//	latency_ms (real), trigger_reason, agent_id, created_at
//
// Every statement in this file named columns that DO NOT EXIST (interface_id, provider_id,
// trigger_type, provider_name, country_code, endpoint, activated_at, deactivated_at,
// metadata), so every one failed at PARSE time on every call:
//
//	pq: column "interface_id" does not exist
//
// Proven live before this fix:
//
//	GET /api/v1/overlay/endpoint-history?interface_id=1 -> HTTP 500
//	    {"error":"get history failed: query history failed:
//	     pq: column \"interface_id\" does not exist"}
//
// THIS REPOSITORY IS SUPERSEDED, NOT MERELY BROKEN.
// The route table (cmd/gateway/overlay_provider_api_routes.go) labels the endpoint above
// "Legacy endpoint (old table structure)" and registers a replacement next to it:
// GET /api/v1/overlay/endpoint-history/unified -> HandleGetOverlayEndpointHistory, which
// queries overlay_endpoint_history directly with its REAL columns and returns HTTP 200
// today. The live history the operator sees in the UI comes from that path, and from the
// writers in internal/gateway/repository/overlay_endpoint_history.go,
// cmd/gateway/peer_status_manager.go and cmd/gateway/database_metrics_writer_health.go.
//
// WHY THE STATEMENTS ARE NOT REMAPPED ONTO THE REAL COLUMNS.
// entities.EndpointHistory.ID is a uuid.UUID and ProviderID is a *uuid.UUID, but the real
// id is a bigint and the real exit_peer_id is an integer. Neither can be scanned into a
// uuid, and synthesising one would be fabricating an identity that addresses nothing.
// Worse, the write path would be inserting entity-shaped rows -- with NULL peer_id and
// NULL exit_peer_id -- into a LIVE table that the working unified endpoint reads and that
// v_overlay_endpoint_history joins on peer_id. That would corrupt the history operators
// actually look at, to feed a legacy endpoint nothing depends on. A statement that runs
// but writes the wrong thing is worse than one that fails loudly, so these methods fail
// loudly and explain themselves.
//
// The functions are RETAINED, not deleted: they satisfy the EndpointHistoryRepository
// interface and are still reachable from OverlayHistoryAPIHandler, the Activate / Delete /
// HealthCheck / SelectBestEndpoint use cases, OverlayHealthWorker and
// ProviderRotationWorker. Reconciling the entity with the real peer-centric schema (or
// retiring this stack in favour of the unified path) is an owner-level decision that must
// change entities.EndpointHistory and repositories.EndpointHistoryRepository -- neither of
// which is in this file.
type PostgresEndpointHistoryRepository struct {
	db *sql.DB
}

// NewPostgresEndpointHistoryRepository creates a new PostgreSQL repository instance
func NewPostgresEndpointHistoryRepository(db *sql.DB) repositories.EndpointHistoryRepository {
	return &PostgresEndpointHistoryRepository{
		db: db,
	}
}

// errHistorySchemaMismatch explains, once, why every method below cannot run. Returned
// instead of issuing a statement PostgreSQL is guaranteed to reject, so the failure is
// loud, cheap (no DB round-trip) and self-describing.
func errHistorySchemaMismatch(op string) error {
	return fmt.Errorf(
		"overlay endpoint history %s is not supported: overlay_endpoint_history is "+
			"peer-centric (peer_id, exit_peer_id, exit_peer_name, exit_endpoint, exit_country, "+
			"trigger_reason) and has no interface_id, provider_id, trigger_type or metadata "+
			"column, while entities.EndpointHistory is provider-centric with uuid keys that "+
			"cannot address its bigint id. The live history is served by "+
			"GET /api/v1/overlay/endpoint-history/unified and written by "+
			"internal/gateway/repository/overlay_endpoint_history.go; reconciling this "+
			"legacy repository requires an owner-level entity change",
		op,
	)
}

// Create creates a new endpoint history entry.
//
// Cannot run: the INSERT named interface_id, provider_id, trigger_type, provider_name,
// country_code, endpoint, activated_at, deactivated_at and metadata -- none of which exist.
// Deliberately does NOT fall back to a partial insert: overlay_endpoint_history is a live,
// operator-visible table and a row with NULL peer_id/exit_peer_id would pollute it.
func (r *PostgresEndpointHistoryRepository) Create(
	_ context.Context,
	history *entities.EndpointHistory,
) error {
	if err := history.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	return errHistorySchemaMismatch("create")
}

// GetByInterface retrieves history entries for an interface with pagination.
//
// Cannot run: there is no interface_id column (the table records peer_id; an interface is
// only reachable through wireguard_peers.interface_id). Called by
// OverlayHistoryAPIHandler.HandleGetEndpointHistory, the legacy endpoint superseded by
// GET /api/v1/overlay/endpoint-history/unified.
func (r *PostgresEndpointHistoryRepository) GetByInterface(
	_ context.Context,
	_ int,
	_, _ int,
) ([]*entities.EndpointHistory, error) {
	return nil, errHistorySchemaMismatch("get by interface")
}

// GetByProvider retrieves history entries for a specific provider.
//
// Cannot run: there is no provider_id column, and the nearest real column (exit_peer_id)
// is an integer that a uuid cannot address.
func (r *PostgresEndpointHistoryRepository) GetByProvider(
	_ context.Context,
	_ uuid.UUID,
	_, _ int,
) ([]*entities.EndpointHistory, error) {
	return nil, errHistorySchemaMismatch("get by provider")
}

// GetRecent retrieves recent history entries across all interfaces.
//
// Cannot run: the projection named columns that do not exist. The working equivalent is
// HandleGetOverlayEndpointHistory (GET /api/v1/overlay/endpoint-history/unified).
func (r *PostgresEndpointHistoryRepository) GetRecent(
	_ context.Context,
	_, _ int,
) ([]*entities.EndpointHistory, error) {
	return nil, errHistorySchemaMismatch("get recent")
}

// CountByInterface counts history entries for an interface.
//
// Cannot run: no interface_id column. NOTE this is the one statement in the file that
// PostgreSQL would have accepted only by accident -- it filters on interface_id, which
// does not exist, so it too failed at parse time.
func (r *PostgresEndpointHistoryRepository) CountByInterface(
	_ context.Context,
	_ int,
) (int, error) {
	return 0, errHistorySchemaMismatch("count by interface")
}

// CountByProvider counts history entries for a provider.
//
// Cannot run: no provider_id column.
func (r *PostgresEndpointHistoryRepository) CountByProvider(
	_ context.Context,
	_ uuid.UUID,
) (int, error) {
	return 0, errHistorySchemaMismatch("count by provider")
}

// GetCurrentActiveProvider retrieves the most recent activated provider.
//
// Cannot run: filters on interface_id and event_type = 'activated'. interface_id does not
// exist, and the real event_type vocabulary is health_change / client_assignment /
// client_reroute -- 'activated' is never written by any live producer.
func (r *PostgresEndpointHistoryRepository) GetCurrentActiveProvider(
	_ context.Context,
	_ int,
) (*entities.EndpointHistory, error) {
	return nil, errHistorySchemaMismatch("get current active provider")
}
