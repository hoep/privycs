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

// PostgresRoutingPolicyRepository implements RoutingPolicyRepository using PostgreSQL.
//
// SCHEMA REALITY (verified against the live database, 2026-07-14).
// overlay_routing_policies really has exactly these columns:
//
//	interface_id (integer, PRIMARY KEY), selection_strategy, preferred_countries,
//	enable_rotation, rotation_interval_minutes, last_rotation, created_at, updated_at,
//	current_provider_id, current_routing_interface_id, routing_strategy
//
// Every statement in this file previously selected an "id" column and four other
// columns that DO NOT EXIST (exclude_countries, fallback_provider_id, fallback_enabled,
// max_acceptable_latency_ms, latency_check_interval_minutes), so every statement failed
// at PARSE time on every call:
//
//	pq: column "id" does not exist
//
// Proven live before this fix:
//
//	GET  /api/v1/overlay/routing-policy?interface_id=1 -> HTTP 404
//	     {"error":"get policy failed: get routing policy by interface failed:
//	      pq: column \"id\" does not exist"}
//	POST /api/v1/overlay/select-endpoint                -> HTTP 400, same pq error
//
// The table is keyed by interface_id (overlay_routing_policies_pkey UNIQUE
// (interface_id)) -- there is no surrogate id -- so reads and writes are keyed on
// interface_id, which is what "one routing policy per interface" already meant.
//
// NOT PERSISTED, because the columns do not exist in the schema: RoutingPolicy.ID,
// ExcludeCountries, FallbackProviderID, FallbackEnabled, MaxAcceptableLatencyMs and
// LatencyCheckIntervalMinutes. They are left at their zero values on read. No value is
// invented for them here: fabricating a default would silently persist a number the
// operator never chose. Closing that gap requires either adding the columns (a schema
// migration) or relaxing entities.RoutingPolicy -- both outside this file, and both an
// owner decision. See the note on Update below for the one caller this still blocks.
type PostgresRoutingPolicyRepository struct {
	db *sql.DB
}

// NewPostgresRoutingPolicyRepository creates a new PostgreSQL repository instance
func NewPostgresRoutingPolicyRepository(db *sql.DB) repositories.RoutingPolicyRepository {
	return &PostgresRoutingPolicyRepository{
		db: db,
	}
}

// policyColumns is the real, verified column list shared by every read path.
const policyColumns = `interface_id, selection_strategy, preferred_countries,
		enable_rotation, rotation_interval_minutes, last_rotation,
		created_at, updated_at`

// rowScanner is satisfied by both *sql.Row and *sql.Rows.
type rowScanner interface {
	Scan(dest ...interface{}) error
}

// scanPolicy maps one overlay_routing_policies row onto a RoutingPolicy.
//
// enable_rotation, rotation_interval_minutes, created_at and updated_at are all
// NULLable in the live schema while the entity fields are not pointers, so they are
// scanned through Null* intermediates. A NULL therefore becomes the Go zero value
// instead of a "converting NULL to int is unsupported" scan error.
func scanPolicy(s rowScanner) (*entities.RoutingPolicy, error) {
	policy := &entities.RoutingPolicy{}

	var selectionStrategy string
	var enableRotation sql.NullBool
	var rotationInterval sql.NullInt64
	var lastRotation sql.NullTime
	var createdAt, updatedAt sql.NullTime

	err := s.Scan(
		&policy.InterfaceID,
		&selectionStrategy,
		pq.Array(&policy.PreferredCountries),
		&enableRotation,
		&rotationInterval,
		&lastRotation,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}

	policy.SelectionStrategy = value_objects.SelectionStrategy(selectionStrategy)
	policy.EnableRotation = enableRotation.Bool
	policy.RotationIntervalMinutes = int(rotationInterval.Int64)

	if lastRotation.Valid {
		t := lastRotation.Time
		policy.LastRotation = &t
	}
	if createdAt.Valid {
		policy.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		policy.UpdatedAt = updatedAt.Time
	}

	return policy, nil
}

// Create creates a new routing policy (one per interface).
//
// created_at/updated_at are omitted deliberately: the callers (SetRoutingPolicyUseCase)
// never populate them, so passing the entity's zero time.Time wrote 0001-01-01 into both
// columns. Both columns carry DEFAULT now(), so letting the schema's own default apply is
// both correct and free of any hardcoded timestamp.
func (r *PostgresRoutingPolicyRepository) Create(
	ctx context.Context,
	policy *entities.RoutingPolicy,
) error {
	if err := policy.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO overlay_routing_policies (
			interface_id, selection_strategy, preferred_countries,
			enable_rotation, rotation_interval_minutes, last_rotation
		) VALUES (
			$1, $2, $3, $4, $5, $6
		)`

	_, err := r.db.ExecContext(
		ctx, query,
		policy.InterfaceID,
		policy.SelectionStrategy.String(),
		pq.Array(policy.PreferredCountries),
		policy.EnableRotation,
		policy.RotationIntervalMinutes,
		policy.LastRotation,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			// interface_id is the PRIMARY KEY, so a unique violation here really does
			// mean "this interface already has a policy".
			if pqErr.Code == "23505" {
				return fmt.Errorf("routing policy for interface already exists")
			}
			if pqErr.Code == "23503" {
				return fmt.Errorf("interface not found")
			}
		}
		return fmt.Errorf("create routing policy failed: %w", err)
	}

	return nil
}

// GetByInterface retrieves the routing policy for an interface.
func (r *PostgresRoutingPolicyRepository) GetByInterface(
	ctx context.Context,
	interfaceID int,
) (*entities.RoutingPolicy, error) {
	query := `SELECT ` + policyColumns + `
		FROM overlay_routing_policies
		WHERE interface_id = $1`

	policy, err := scanPolicy(r.db.QueryRowContext(ctx, query, interfaceID))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get routing policy by interface failed: %w", err)
	}

	return policy, nil
}

// GetByID retrieves a routing policy by ID.
//
// UNIMPLEMENTABLE AGAINST THE REAL SCHEMA, and reported as such rather than silently
// returning nothing. overlay_routing_policies has no surrogate id column at all -- its
// PRIMARY KEY is interface_id -- so a uuid cannot address a row. The previous
// implementation issued "SELECT id, ... WHERE id = $1", which PostgreSQL rejected at
// parse time on every call.
//
// This method is currently DEAD: nothing in the codebase calls RoutingPolicyRepository
// .GetByID (verified across use_cases, services, workers and cmd/gateway). It is kept to
// satisfy the RoutingPolicyRepository interface and is left failing loudly, so that a
// future caller gets a precise explanation instead of a corrupted read. Callers that
// need a policy must use GetByInterface.
func (r *PostgresRoutingPolicyRepository) GetByID(
	_ context.Context,
	id uuid.UUID,
) (*entities.RoutingPolicy, error) {
	return nil, fmt.Errorf(
		"get routing policy by id (%s) is not supported: overlay_routing_policies has no "+
			"id column and is keyed by interface_id -- use GetByInterface",
		id,
	)
}

// Update updates an existing routing policy.
//
// Keyed on interface_id, not id: there is no id column, and interface_id is the PRIMARY
// KEY, so this addresses exactly the row the caller loaded via GetByInterface.
//
// KNOWN REMAINING GAP (not fixable in this file): entities.RoutingPolicy.Validate()
// requires MaxAcceptableLatencyMs > 0 and LatencyCheckIntervalMinutes >= 1, but neither
// field has a column, so GetByInterface necessarily returns them as 0. A caller that
// loads a policy and updates it without re-supplying those two fields therefore fails
// validation here. SetRoutingPolicyUseCase.updatePolicy is safe -- it overwrites both
// fields from the request before calling Update. SelectBestEndpointUseCase (line ~248)
// is NOT: it updates the policy it loaded, so it still fails, now with the clear message
// "validation failed: max_acceptable_latency_ms must be > 0" instead of a pq parse error.
// Fixing that needs the columns added or the entity relaxed -- an owner decision.
func (r *PostgresRoutingPolicyRepository) Update(
	ctx context.Context,
	policy *entities.RoutingPolicy,
) error {
	if err := policy.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE overlay_routing_policies SET
			selection_strategy = $2,
			preferred_countries = $3,
			enable_rotation = $4,
			rotation_interval_minutes = $5,
			last_rotation = $6,
			updated_at = $7
		WHERE interface_id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		policy.InterfaceID,
		policy.SelectionStrategy.String(),
		pq.Array(policy.PreferredCountries),
		policy.EnableRotation,
		policy.RotationIntervalMinutes,
		policy.LastRotation,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update routing policy failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("routing policy not found")
	}

	return nil
}

// Delete deletes a routing policy.
//
// UNIMPLEMENTABLE AGAINST THE REAL SCHEMA, for the same reason as GetByID: there is no id
// column to match a uuid against. The previous implementation issued
// "DELETE FROM overlay_routing_policies WHERE id = $1", which PostgreSQL rejected at parse
// time on every call.
//
// This method is currently DEAD: nothing calls RoutingPolicyRepository.Delete. It is kept
// to satisfy the interface and fails loudly rather than silently deleting the wrong row --
// or, worse, every row. A future deletion path must key on interface_id.
func (r *PostgresRoutingPolicyRepository) Delete(
	_ context.Context,
	id uuid.UUID,
) error {
	return fmt.Errorf(
		"delete routing policy by id (%s) is not supported: overlay_routing_policies has no "+
			"id column and is keyed by interface_id",
		id,
	)
}

// GetRotationDue retrieves all policies that are due for rotation.
func (r *PostgresRoutingPolicyRepository) GetRotationDue(
	ctx context.Context,
) ([]*entities.RoutingPolicy, error) {
	query := `SELECT ` + policyColumns + `
		FROM overlay_routing_policies
		WHERE enable_rotation = true
		  AND (
		    last_rotation IS NULL
		    OR last_rotation + (rotation_interval_minutes || ' minutes')::INTERVAL <= NOW()
		  )`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query rotation due policies failed: %w", err)
	}
	defer rows.Close()

	policies := []*entities.RoutingPolicy{}
	for rows.Next() {
		policy, err := scanPolicy(rows)
		if err != nil {
			return nil, fmt.Errorf("scan routing policy failed: %w", err)
		}
		policies = append(policies, policy)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return policies, nil
}
