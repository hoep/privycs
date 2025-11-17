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

// PostgresRoutingPolicyRepository implements RoutingPolicyRepository using PostgreSQL
type PostgresRoutingPolicyRepository struct {
	db *sql.DB
}

// NewPostgresRoutingPolicyRepository creates a new PostgreSQL repository instance
func NewPostgresRoutingPolicyRepository(db *sql.DB) repositories.RoutingPolicyRepository {
	return &PostgresRoutingPolicyRepository{
		db: db,
	}
}

// Create creates a new routing policy
func (r *PostgresRoutingPolicyRepository) Create(
	ctx context.Context,
	policy *entities.RoutingPolicy,
) error {
	if err := policy.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO overlay_routing_policies (
			id, interface_id, selection_strategy,
			preferred_countries, exclude_countries,
			enable_rotation, rotation_interval_minutes, last_rotation,
			fallback_provider_id, fallback_enabled,
			max_acceptable_latency_ms, latency_check_interval_minutes,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		)`

	_, err := r.db.ExecContext(
		ctx, query,
		policy.ID, policy.InterfaceID, policy.SelectionStrategy.String(),
		pq.Array(policy.PreferredCountries), pq.Array(policy.ExcludeCountries),
		policy.EnableRotation, policy.RotationIntervalMinutes, policy.LastRotation,
		policy.FallbackProviderID, policy.FallbackEnabled,
		policy.MaxAcceptableLatencyMs, policy.LatencyCheckIntervalMinutes,
		policy.CreatedAt, policy.UpdatedAt,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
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

// GetByInterface retrieves the routing policy for an interface
func (r *PostgresRoutingPolicyRepository) GetByInterface(
	ctx context.Context,
	interfaceID int,
) (*entities.RoutingPolicy, error) {
	query := `
		SELECT id, interface_id, selection_strategy,
			preferred_countries, exclude_countries,
			enable_rotation, rotation_interval_minutes, last_rotation,
			fallback_provider_id, fallback_enabled,
			max_acceptable_latency_ms, latency_check_interval_minutes,
			created_at, updated_at
		FROM overlay_routing_policies
		WHERE interface_id = $1`

	policy := &entities.RoutingPolicy{}
	var selectionStrategy string

	err := r.db.QueryRowContext(ctx, query, interfaceID).Scan(
		&policy.ID, &policy.InterfaceID, &selectionStrategy,
		pq.Array(&policy.PreferredCountries), pq.Array(&policy.ExcludeCountries),
		&policy.EnableRotation, &policy.RotationIntervalMinutes, &policy.LastRotation,
		&policy.FallbackProviderID, &policy.FallbackEnabled,
		&policy.MaxAcceptableLatencyMs, &policy.LatencyCheckIntervalMinutes,
		&policy.CreatedAt, &policy.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get routing policy by interface failed: %w", err)
	}

	policy.SelectionStrategy = value_objects.SelectionStrategy(selectionStrategy)
	return policy, nil
}

// GetByID retrieves a routing policy by ID
func (r *PostgresRoutingPolicyRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*entities.RoutingPolicy, error) {
	query := `
		SELECT id, interface_id, selection_strategy,
			preferred_countries, exclude_countries,
			enable_rotation, rotation_interval_minutes, last_rotation,
			fallback_provider_id, fallback_enabled,
			max_acceptable_latency_ms, latency_check_interval_minutes,
			created_at, updated_at
		FROM overlay_routing_policies
		WHERE id = $1`

	policy := &entities.RoutingPolicy{}
	var selectionStrategy string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&policy.ID, &policy.InterfaceID, &selectionStrategy,
		pq.Array(&policy.PreferredCountries), pq.Array(&policy.ExcludeCountries),
		&policy.EnableRotation, &policy.RotationIntervalMinutes, &policy.LastRotation,
		&policy.FallbackProviderID, &policy.FallbackEnabled,
		&policy.MaxAcceptableLatencyMs, &policy.LatencyCheckIntervalMinutes,
		&policy.CreatedAt, &policy.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("routing policy not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get routing policy by id failed: %w", err)
	}

	policy.SelectionStrategy = value_objects.SelectionStrategy(selectionStrategy)
	return policy, nil
}

// Update updates an existing routing policy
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
			exclude_countries = $4,
			enable_rotation = $5,
			rotation_interval_minutes = $6,
			last_rotation = $7,
			fallback_provider_id = $8,
			fallback_enabled = $9,
			max_acceptable_latency_ms = $10,
			latency_check_interval_minutes = $11,
			updated_at = $12
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		policy.ID,
		policy.SelectionStrategy.String(),
		pq.Array(policy.PreferredCountries), pq.Array(policy.ExcludeCountries),
		policy.EnableRotation, policy.RotationIntervalMinutes, policy.LastRotation,
		policy.FallbackProviderID, policy.FallbackEnabled,
		policy.MaxAcceptableLatencyMs, policy.LatencyCheckIntervalMinutes,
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

// Delete deletes a routing policy
func (r *PostgresRoutingPolicyRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM overlay_routing_policies WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("delete routing policy failed: %w", err)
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

// GetRotationDue retrieves all policies that are due for rotation
func (r *PostgresRoutingPolicyRepository) GetRotationDue(
	ctx context.Context,
) ([]*entities.RoutingPolicy, error) {
	query := `
		SELECT id, interface_id, selection_strategy,
			preferred_countries, exclude_countries,
			enable_rotation, rotation_interval_minutes, last_rotation,
			fallback_provider_id, fallback_enabled,
			max_acceptable_latency_ms, latency_check_interval_minutes,
			created_at, updated_at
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
		policy := &entities.RoutingPolicy{}
		var selectionStrategy string

		err := rows.Scan(
			&policy.ID, &policy.InterfaceID, &selectionStrategy,
			pq.Array(&policy.PreferredCountries), pq.Array(&policy.ExcludeCountries),
			&policy.EnableRotation, &policy.RotationIntervalMinutes, &policy.LastRotation,
			&policy.FallbackProviderID, &policy.FallbackEnabled,
			&policy.MaxAcceptableLatencyMs, &policy.LatencyCheckIntervalMinutes,
			&policy.CreatedAt, &policy.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan routing policy failed: %w", err)
		}

		policy.SelectionStrategy = value_objects.SelectionStrategy(selectionStrategy)
		policies = append(policies, policy)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return policies, nil
}
