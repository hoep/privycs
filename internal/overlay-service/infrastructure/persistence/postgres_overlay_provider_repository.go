package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/lib/pq"
)

// PostgresOverlayProviderRepository implements OverlayProviderRepository using PostgreSQL.
//
// SCHEMA REALITY (verified against the live database, 2026-07-14).
// The overlay_providers TABLE DOES NOT EXIST. It was deliberately dropped by
// migrations/historical/072_drop_obsolete_overlay_providers.sql, which states:
//
//	"Removes the obsolete overlay_providers table which was never used.
//	 WireGuard exits are stored as wireguard_peers on interfaces with
//	 interface_role = 'overlay_providers' - NOT in this table."
//
// That migration verified the table held 0 rows before dropping it, so no data was lost
// and none is recoverable from it. Live check: SELECT relkind FROM pg_class WHERE
// relname='overlay_providers' returns nothing -- neither table nor view.
//
// Consequently every method below that referenced overlay_providers failed at PARSE time
// on every call, for months:
//
//	pq: relation "overlay_providers" does not exist
//
// WHY THESE ARE NOT REPOINTED AT ANOTHER TABLE.
// entities.OverlayProvider requires a uuid.UUID primary key and PLAINTEXT WireGuard key
// material (ClientPrivateKey, PeerPublicKey, PeerPresharedKey). No relation in the live
// schema can supply that pair:
//
//   - wireguard_peers is keyed by an INTEGER id and stores private_key_encrypted /
//     preshared_key_encrypted (encrypted, not plaintext), and has no interface_name,
//     client_address, client_dns, mtu, config_source or imported_by.
//   - the v_overlay_providers VIEW exposes an INTEGER provider_id and carries no key
//     material at all.
//
// Deriving a uuid from the integer id (as cmd/gateway/workers/overlay_health_worker.go
// line 113 does, via uuid.NewSHA1) is a ONE-WAY hash: it cannot address a row back, which
// is why the health worker's GetByID could never have matched anything even if the table
// had survived. Fabricating an id or a key here would be inventing data, so these methods
// fail loudly and precisely instead. Reconciling the entity with the real (integer-keyed,
// encrypted) schema is an owner-level design decision that must change
// entities.OverlayProvider and repositories.OverlayProviderRepository -- neither of which
// is in this file.
//
// NOT DEAD CODE, AND STILL ROUTED. These methods are reachable today from
// /api/v1/overlay/providers/import, /activate, /{id}/health-check, DELETE /{id} and
// /api/v1/overlay/select-endpoint, plus the ProviderRotationWorker and OverlayHealthWorker
// started in cmd/gateway/main.go. They now return a precise, actionable error instead of a
// PostgreSQL parse failure. Note the working overlay feature is NOT this stack: the
// peer-centric implementation in internal/gateway/repository + cmd/gateway/
// round_robin_rotation_worker.go is what actually lists, health-checks and rotates exits,
// and HandleListProviders already bypasses this repository entirely.
//
// The link/policy methods at the bottom of this file (LinkToInterface, UnlinkFromInterface,
// UpdateLinkPriority, GetLinkedInterfaces, CountByInterface, SetActive,
// UpdateRoutingStrategy) touch server_routing_links and overlay_routing_policies, which DO
// exist. They were already correct and are preserved unchanged.
type PostgresOverlayProviderRepository struct {
	db *sql.DB
}

// NewPostgresOverlayProviderRepository creates a new PostgreSQL repository instance
func NewPostgresOverlayProviderRepository(db *sql.DB) repositories.OverlayProviderRepository {
	return &PostgresOverlayProviderRepository{
		db: db,
	}
}

// errProvidersTableDropped explains, once, why every overlay_providers-backed method
// below cannot run. Returned instead of issuing a statement PostgreSQL is guaranteed to
// reject, so the failure is loud, cheap (no DB round-trip) and self-describing.
func errProvidersTableDropped(op string) error {
	return fmt.Errorf(
		"overlay provider %s is not supported: the overlay_providers table was dropped as "+
			"obsolete by migration 072 (it was never used); WireGuard exits live in "+
			"wireguard_peers on interfaces with interface_role='overlay_providers' and are "+
			"served by the peer-centric repositories in internal/gateway/repository. "+
			"entities.OverlayProvider (uuid key, plaintext WireGuard keys) cannot be mapped "+
			"onto that integer-keyed, encrypted schema without an owner-level entity change",
		op,
	)
}

// Create creates a new overlay provider (routing interface).
//
// Cannot run: overlay_providers was dropped (see the type comment). Previously issued
// "INSERT INTO overlay_providers (...)" -> pq: relation "overlay_providers" does not exist.
// Called by ImportOverlayProviderUseCase (POST /api/v1/overlay/providers/import), which has
// therefore never been able to import a provider.
func (r *PostgresOverlayProviderRepository) Create(
	_ context.Context,
	provider *entities.OverlayProvider,
) error {
	if err := provider.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	return errProvidersTableDropped("create")
}

// GetByID retrieves an overlay provider by ID.
//
// Cannot run: overlay_providers was dropped. Previously issued
// "SELECT ... FROM overlay_providers WHERE id = $1".
// Called by HealthCheckProviderUseCase, ActivateOverlayProviderUseCase and
// DeleteOverlayProviderUseCase, and indirectly by OverlayHealthWorker every 60s (which
// additionally passed a synthesised uuid that could never have matched a row -- see the
// type comment).
func (r *PostgresOverlayProviderRepository) GetByID(
	_ context.Context,
	_ uuid.UUID,
) (*entities.OverlayProvider, error) {
	return nil, errProvidersTableDropped("get by id")
}

// GetByInterface retrieves all providers assigned to a server interface.
//
// Cannot run: joined overlay_providers against server_routing_links. server_routing_links
// exists, but the provider side of the join does not.
func (r *PostgresOverlayProviderRepository) GetByInterface(
	_ context.Context,
	_ int,
) ([]*entities.OverlayProvider, error) {
	return nil, errProvidersTableDropped("get by interface")
}

// GetHealthy retrieves all healthy and enabled providers for a server interface.
//
// Cannot run: overlay_providers was dropped. Called by OverlaySelector, and so by
// SelectBestEndpointUseCase and ProviderRotationWorker.
func (r *PostgresOverlayProviderRepository) GetHealthy(
	_ context.Context,
	_ int,
) ([]*entities.OverlayProvider, error) {
	return nil, errProvidersTableDropped("get healthy")
}

// GetByCountry retrieves providers filtered by country code for a server interface.
//
// Cannot run: overlay_providers was dropped.
func (r *PostgresOverlayProviderRepository) GetByCountry(
	_ context.Context,
	_ int,
	_ string,
) ([]*entities.OverlayProvider, error) {
	return nil, errProvidersTableDropped("get by country")
}

// GetActive retrieves the currently active provider from routing policy.
//
// Cannot run: joined overlay_providers against overlay_routing_policies. The policy table
// exists (and its current_routing_interface_id column is a real uuid column), but the
// provider side of the join does not.
func (r *PostgresOverlayProviderRepository) GetActive(
	_ context.Context,
	_ int,
) (*entities.OverlayProvider, error) {
	return nil, errProvidersTableDropped("get active")
}

// Update updates an existing overlay provider.
//
// Cannot run: overlay_providers was dropped.
func (r *PostgresOverlayProviderRepository) Update(
	_ context.Context,
	provider *entities.OverlayProvider,
) error {
	if err := provider.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	return errProvidersTableDropped("update")
}

// UpdateHealthMetrics updates only health status and latency.
//
// Cannot run: overlay_providers was dropped. This is why OverlayHealthWorker never
// recorded a health result: the real per-peer health writer is
// cmd/gateway/database_metrics_writer_health.go, which updates wireguard_peers directly
// and is what actually keeps last_health_check fresh today.
func (r *PostgresOverlayProviderRepository) UpdateHealthMetrics(
	_ context.Context,
	_ uuid.UUID,
	_ int,
	_ value_objects.HealthStatus,
) error {
	return errProvidersTableDropped("update health metrics")
}

// Delete deletes an overlay provider (CASCADE deletes links).
//
// Cannot run: overlay_providers was dropped. Called by DeleteOverlayProviderUseCase
// (DELETE /api/v1/overlay/providers/{provider_id}).
func (r *PostgresOverlayProviderRepository) Delete(
	_ context.Context,
	_ uuid.UUID,
) error {
	return errProvidersTableDropped("delete")
}

// ListAll retrieves all routing interfaces from global pool.
//
// Cannot run: overlay_providers was dropped. Called by ListOverlayProvidersUseCase and by
// OverlayRoutingAPIHandler.HandleListRoutingInterfaces. Note the provider LIST that the UI
// actually shows comes from a different, working path:
// OverlayProviderAPIHandler.HandleListProviders calls
// repository.NewWireGuardSQL(...).ListOverlayProvidersRows(), which reads wireguard_peers
// and returns HTTP 200 today.
func (r *PostgresOverlayProviderRepository) ListAll(
	_ context.Context,
) ([]*entities.OverlayProvider, error) {
	return nil, errProvidersTableDropped("list all")
}

// -----------------------------------------------------------------------------
// The methods below operate on server_routing_links and overlay_routing_policies,
// which DO exist in the live schema. All of their statements were verified to PARSE
// against it and are preserved exactly as they were.
// -----------------------------------------------------------------------------

// SetActive updates the routing policy to set current active provider
func (r *PostgresOverlayProviderRepository) SetActive(
	ctx context.Context,
	providerID uuid.UUID,
) error {
	// Get the provider to find which interfaces it's linked to
	linkedInterfaces, err := r.GetLinkedInterfaces(ctx, providerID)
	if err != nil {
		return fmt.Errorf("get linked interfaces failed: %w", err)
	}

	if len(linkedInterfaces) == 0 {
		return fmt.Errorf("provider not linked to any interface")
	}

	// Update routing policy for the first linked interface
	// (In practice, UI should specify which interface)
	interfaceID := linkedInterfaces[0]

	query := `
		INSERT INTO overlay_routing_policies (interface_id, current_routing_interface_id, updated_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (interface_id) DO UPDATE SET
			current_routing_interface_id = EXCLUDED.current_routing_interface_id,
			updated_at = EXCLUDED.updated_at`

	_, err = r.db.ExecContext(ctx, query, interfaceID, providerID, time.Now())
	if err != nil {
		return fmt.Errorf("set active provider failed: %w", err)
	}

	return nil
}

// CountByInterface counts providers linked to a server interface
func (r *PostgresOverlayProviderRepository) CountByInterface(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM server_routing_links WHERE interface_id = $1`,
		interfaceID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count providers failed: %w", err)
	}

	return count, nil
}

// LinkToInterface creates a link in server_routing_links table
func (r *PostgresOverlayProviderRepository) LinkToInterface(
	ctx context.Context,
	interfaceID int,
	providerID uuid.UUID,
	priority int,
	addedBy *string,
) error {
	query := `
		INSERT INTO server_routing_links (
			interface_id, provider_id, priority, enabled, added_by, added_at
		) VALUES ($1, $2, $3, true, $4, $5)`

	_, err := r.db.ExecContext(
		ctx, query,
		interfaceID, providerID, priority, addedBy, time.Now(),
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return fmt.Errorf("link already exists")
			}
		}
		return fmt.Errorf("link to interface failed: %w", err)
	}

	return nil
}

// UnlinkFromInterface removes link from server_routing_links
func (r *PostgresOverlayProviderRepository) UnlinkFromInterface(
	ctx context.Context,
	interfaceID int,
	providerID uuid.UUID,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM server_routing_links WHERE interface_id = $1 AND provider_id = $2`,
		interfaceID, providerID,
	)
	if err != nil {
		return fmt.Errorf("unlink from interface failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("link not found")
	}

	return nil
}

// UpdateLinkPriority updates the priority of an existing link
func (r *PostgresOverlayProviderRepository) UpdateLinkPriority(
	ctx context.Context,
	interfaceID int,
	providerID uuid.UUID,
	priority int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE server_routing_links SET priority = $3 WHERE interface_id = $1 AND provider_id = $2`,
		interfaceID, providerID, priority,
	)
	if err != nil {
		return fmt.Errorf("update link priority failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("link not found")
	}

	return nil
}

// UpdateRoutingStrategy updates routing strategy in overlay_routing_policies
func (r *PostgresOverlayProviderRepository) UpdateRoutingStrategy(
	ctx context.Context,
	interfaceID int,
	strategy string,
	currentProviderID *uuid.UUID,
) error {
	query := `
		INSERT INTO overlay_routing_policies (
			interface_id, routing_strategy, current_routing_interface_id, updated_at
		) VALUES ($1, $2, $3, $4)
		ON CONFLICT (interface_id) DO UPDATE SET
			routing_strategy = EXCLUDED.routing_strategy,
			current_routing_interface_id = EXCLUDED.current_routing_interface_id,
			updated_at = EXCLUDED.updated_at`

	_, err := r.db.ExecContext(
		ctx, query,
		interfaceID, strategy, currentProviderID, time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update routing strategy failed: %w", err)
	}

	return nil
}

// GetLinkedInterfaces retrieves all server interfaces linked to a provider
func (r *PostgresOverlayProviderRepository) GetLinkedInterfaces(
	ctx context.Context,
	providerID uuid.UUID,
) ([]int, error) {
	query := `SELECT interface_id FROM server_routing_links WHERE provider_id = $1 ORDER BY interface_id`

	rows, err := r.db.QueryContext(ctx, query, providerID)
	if err != nil {
		return nil, fmt.Errorf("get linked interfaces failed: %w", err)
	}
	defer rows.Close()

	var interfaces []int
	for rows.Next() {
		var interfaceID int
		if err := rows.Scan(&interfaceID); err != nil {
			return nil, fmt.Errorf("scan interface_id failed: %w", err)
		}
		interfaces = append(interfaces, interfaceID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return interfaces, nil
}
