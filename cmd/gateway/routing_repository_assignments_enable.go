package main

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
)

func (r *RoutingRepository) EnableRouteAssignment(ctx context.Context, id uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		UPDATE route_assignments SET
			enabled = TRUE,
			updated_at = NOW()
		WHERE id = $1;
	`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to enable route assignment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("route assignment %w", errRoutingNotFound)
	}

	logger.Info("[RoutingRepository] Enabled route assignment: %s", id)
	return nil
}

// DisableRouteAssignment disables a route assignment
func (r *RoutingRepository) DisableRouteAssignment(ctx context.Context, id uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		UPDATE route_assignments SET
			enabled = FALSE,
			updated_at = NOW()
		WHERE id = $1;
	`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to disable route assignment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("route assignment %w", errRoutingNotFound)
	}

	logger.Info("[RoutingRepository] Disabled route assignment: %s", id)
	return nil
}

// DeleteRouteAssignment permanently deletes a route assignment
func (r *RoutingRepository) DeleteRouteAssignment(ctx context.Context, id uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		DELETE FROM route_assignments
		WHERE id = $1;
	`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete route assignment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("route assignment %w", errRoutingNotFound)
	}

	logger.Info("[RoutingRepository] Deleted route assignment: %s", id)
	return nil
}
