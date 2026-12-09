package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
)

// ============================================================================
// BULK OPERATIONS
// ============================================================================

// BulkAssignRouteToAgents assigns a route template to multiple agents
func (r *RoutingRepository) BulkAssignRouteToAgents(ctx context.Context, templateID uuid.UUID, agentIDs []string, createdBy *uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		// ErrTxDone = already committed: the deferred rollback is a no-op then
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	query := `
		INSERT INTO route_assignments (
			id, route_template_id, target_type, agent_id,
			enabled, created_at, updated_at, created_by, metadata
		) VALUES ($1, $2, 'agent', $3, TRUE, NOW(), NOW(), $4, '{}'::jsonb)
		ON CONFLICT DO NOTHING;
	`

	successCount := 0
	for _, agentID := range agentIDs {
		assignmentID := uuid.New()
		_, err := tx.ExecContext(ctx, query, assignmentID, templateID, agentID, createdBy)
		if err != nil {
			return fmt.Errorf("failed to assign route to agent %s: %w", agentID, err)
		}
		successCount++
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info("[RoutingRepository] Bulk assigned route template %s to %d agents", templateID, successCount)
	return nil
}

// BulkRemoveRouteFromAgents removes a route template from multiple agents
func (r *RoutingRepository) BulkRemoveRouteFromAgents(ctx context.Context, templateID uuid.UUID, agentIDs []string) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		// ErrTxDone = already committed: the deferred rollback is a no-op then
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	query := `
		DELETE FROM route_assignments
		WHERE route_template_id = $1
		AND target_type = 'agent'
		AND agent_id = $2;
	`

	successCount := 0
	for _, agentID := range agentIDs {
		result, err := tx.ExecContext(ctx, query, templateID, agentID)
		if err != nil {
			return fmt.Errorf("failed to remove route from agent %s: %w", agentID, err)
		}
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			successCount++
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info("[RoutingRepository] Bulk removed route template %s from %d agents", templateID, successCount)
	return nil
}

// ============================================================================
// STATISTICS AND REPORTING
// ============================================================================

// GetRoutingStatistics retrieves routing statistics for dashboard
func (r *RoutingRepository) GetRoutingStatistics(ctx context.Context) (map[string]interface{}, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	stats := make(map[string]interface{})

	// Count active networks
	var networkCount int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM networks WHERE is_active = TRUE").Scan(&networkCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count networks: %w", err)
	}
	stats["networks_count"] = networkCount

	// Count active route templates
	var templateCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM route_templates WHERE is_active = TRUE").Scan(&templateCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count route templates: %w", err)
	}
	stats["templates_count"] = templateCount

	// Count active agent groups
	var groupCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM agent_groups WHERE is_active = TRUE").Scan(&groupCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count agent groups: %w", err)
	}
	stats["groups_count"] = groupCount

	// Count enabled assignments
	var assignmentCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM route_assignments WHERE enabled = TRUE").Scan(&assignmentCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count route assignments: %w", err)
	}
	stats["assignments_count"] = assignmentCount

	// Count total expanded routes
	var expandedRouteCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM agent_routes_expanded").Scan(&expandedRouteCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count expanded routes: %w", err)
	}
	stats["expanded_routes_count"] = expandedRouteCount

	// Count unique agents with routes
	var agentWithRoutesCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(DISTINCT agent_id) FROM agent_routes_expanded").Scan(&agentWithRoutesCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count agents with routes: %w", err)
	}
	stats["agents_with_routes_count"] = agentWithRoutesCount

	logger.Info("[RoutingRepository] Retrieved routing statistics")
	return stats, nil
}
