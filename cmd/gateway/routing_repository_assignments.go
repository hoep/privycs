package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// ROUTE ASSIGNMENT OPERATIONS (LAYER 4)
// ============================================================================

// CreateRouteAssignment creates a new route assignment
func (r *RoutingRepository) CreateRouteAssignment(ctx context.Context, assignment *RouteAssignment) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	assignment.ID = uuid.New()
	assignment.CreatedAt = time.Now()
	assignment.UpdatedAt = time.Now()
	assignment.Enabled = true

	if assignment.Metadata == nil {
		assignment.Metadata = make(map[string]any)
	}

	metadataJSON, err := json.Marshal(assignment.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO route_assignments (
			id, route_template_id, target_type, agent_id, agent_group_id,
			override_gateway, override_metric, override_interface, override_routing_table_id,
			enabled, created_at, updated_at, created_by, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at;
	`

	err = db.QueryRowContext(
		ctx, query,
		assignment.ID, assignment.RouteTemplateID, assignment.TargetType,
		assignment.AgentID, assignment.AgentGroupID,
		assignment.OverrideGateway, assignment.OverrideMetric,
		assignment.OverrideInterface, assignment.OverrideRoutingTableID,
		assignment.Enabled, assignment.CreatedAt, assignment.UpdatedAt,
		assignment.CreatedBy, metadataJSON,
	).Scan(&assignment.ID, &assignment.CreatedAt, &assignment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create route assignment: %w", err)
	}

	log.Printf("[RoutingRepository] Created route assignment: %s (template: %s, target: %s)",
		assignment.ID, assignment.RouteTemplateID, assignment.TargetType)
	return nil
}

// GetRouteAssignmentByID retrieves a route assignment by ID
func (r *RoutingRepository) GetRouteAssignmentByID(ctx context.Context, id uuid.UUID) (*RouteAssignment, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, route_template_id, target_type, agent_id, agent_group_id,
			override_gateway, override_metric, override_interface, override_routing_table_id,
			enabled, created_at, updated_at, created_by, updated_by, metadata
		FROM route_assignments
		WHERE id = $1;
	`

	assignment := &RouteAssignment{}
	var metadataJSON []byte

	err := db.QueryRowContext(ctx, query, id).Scan(
		&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
		&assignment.AgentID, &assignment.AgentGroupID,
		&assignment.OverrideGateway, &assignment.OverrideMetric,
		&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
		&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
		&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("route assignment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get route assignment: %w", err)
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return assignment, nil
}

// ListRouteAssignments retrieves all route assignments with optional filtering
func (r *RoutingRepository) ListRouteAssignments(ctx context.Context, enabledOnly bool, targetType string) ([]RouteAssignment, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, route_template_id, target_type, agent_id, agent_group_id,
			override_gateway, override_metric, override_interface, override_routing_table_id,
			enabled, created_at, updated_at, created_by, updated_by, metadata
		FROM route_assignments
		WHERE ($1 = FALSE OR enabled = TRUE)
		AND ($2 = '' OR target_type = $2::assignment_target_type)
		ORDER BY created_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, enabledOnly, targetType)
	if err != nil {
		return nil, fmt.Errorf("failed to list route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	assignments := []RouteAssignment{}
	for rows.Next() {
		assignment := RouteAssignment{}
		var metadataJSON []byte

		err := rows.Scan(
			&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
			&assignment.AgentID, &assignment.AgentGroupID,
			&assignment.OverrideGateway, &assignment.OverrideMetric,
			&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
			&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
			&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
				log.Printf("[RoutingRepository] WARNING: Failed to unmarshal metadata for assignment %s: %v", assignment.ID, err)
			}
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// ListRouteAssignmentsForAgent retrieves all route assignments for a specific agent
func (r *RoutingRepository) ListRouteAssignmentsForAgent(ctx context.Context, agentID string, enabledOnly bool) ([]RouteAssignment, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, route_template_id, target_type, agent_id, agent_group_id,
			override_gateway, override_metric, override_interface, override_routing_table_id,
			enabled, created_at, updated_at, created_by, updated_by, metadata
		FROM route_assignments
		WHERE target_type = 'agent'
		AND agent_id = $1
		AND ($2 = FALSE OR enabled = TRUE)
		ORDER BY created_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, agentID, enabledOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list agent route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	assignments := []RouteAssignment{}
	for rows.Next() {
		assignment := RouteAssignment{}
		var metadataJSON []byte

		err := rows.Scan(
			&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
			&assignment.AgentID, &assignment.AgentGroupID,
			&assignment.OverrideGateway, &assignment.OverrideMetric,
			&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
			&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
			&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
				log.Printf("[RoutingRepository] WARNING: Failed to unmarshal metadata for assignment %s: %v", assignment.ID, err)
			}
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// ListRouteAssignmentsForGroup retrieves all route assignments for a specific group
func (r *RoutingRepository) ListRouteAssignmentsForGroup(ctx context.Context, groupID uuid.UUID, enabledOnly bool) ([]RouteAssignment, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, route_template_id, target_type, agent_id, agent_group_id,
			override_gateway, override_metric, override_interface, override_routing_table_id,
			enabled, created_at, updated_at, created_by, updated_by, metadata
		FROM route_assignments
		WHERE target_type = 'agent_group'
		AND agent_group_id = $1
		AND ($2 = FALSE OR enabled = TRUE)
		ORDER BY created_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, groupID, enabledOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list group route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	assignments := []RouteAssignment{}
	for rows.Next() {
		assignment := RouteAssignment{}
		var metadataJSON []byte

		err := rows.Scan(
			&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
			&assignment.AgentID, &assignment.AgentGroupID,
			&assignment.OverrideGateway, &assignment.OverrideMetric,
			&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
			&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
			&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
				log.Printf("[RoutingRepository] WARNING: Failed to unmarshal metadata for assignment %s: %v", assignment.ID, err)
			}
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// ListRouteAssignmentsForTemplate retrieves all assignments for a specific route template
func (r *RoutingRepository) ListRouteAssignmentsForTemplate(ctx context.Context, templateID uuid.UUID, enabledOnly bool) ([]RouteAssignment, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, route_template_id, target_type, agent_id, agent_group_id,
			override_gateway, override_metric, override_interface, override_routing_table_id,
			enabled, created_at, updated_at, created_by, updated_by, metadata
		FROM route_assignments
		WHERE route_template_id = $1
		AND ($2 = FALSE OR enabled = TRUE)
		ORDER BY created_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, templateID, enabledOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list template route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	assignments := []RouteAssignment{}
	for rows.Next() {
		assignment := RouteAssignment{}
		var metadataJSON []byte

		err := rows.Scan(
			&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
			&assignment.AgentID, &assignment.AgentGroupID,
			&assignment.OverrideGateway, &assignment.OverrideMetric,
			&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
			&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
			&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
				log.Printf("[RoutingRepository] WARNING: Failed to unmarshal metadata for assignment %s: %v", assignment.ID, err)
			}
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// UpdateRouteAssignment updates an existing route assignment
func (r *RoutingRepository) UpdateRouteAssignment(ctx context.Context, assignment *RouteAssignment) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	assignment.UpdatedAt = time.Now()

	metadataJSON, err := json.Marshal(assignment.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		UPDATE route_assignments SET
			route_template_id = $2,
			target_type = $3,
			agent_id = $4,
			agent_group_id = $5,
			override_gateway = $6,
			override_metric = $7,
			override_interface = $8,
			override_routing_table_id = $9,
			enabled = $10,
			updated_at = $11,
			updated_by = $12,
			metadata = $13
		WHERE id = $1
		RETURNING updated_at;
	`

	err = db.QueryRowContext(
		ctx, query,
		assignment.ID, assignment.RouteTemplateID, assignment.TargetType,
		assignment.AgentID, assignment.AgentGroupID,
		assignment.OverrideGateway, assignment.OverrideMetric,
		assignment.OverrideInterface, assignment.OverrideRoutingTableID,
		assignment.Enabled, assignment.UpdatedAt, assignment.UpdatedBy, metadataJSON,
	).Scan(&assignment.UpdatedAt)

	if err == sql.ErrNoRows {
		return fmt.Errorf("route assignment not found")
	}
	if err != nil {
		return fmt.Errorf("failed to update route assignment: %w", err)
	}

	log.Printf("[RoutingRepository] Updated route assignment: %s", assignment.ID)
	return nil
}

// EnableRouteAssignment enables a route assignment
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
		return fmt.Errorf("route assignment not found")
	}

	log.Printf("[RoutingRepository] Enabled route assignment: %s", id)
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
		return fmt.Errorf("route assignment not found")
	}

	log.Printf("[RoutingRepository] Disabled route assignment: %s", id)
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
		return fmt.Errorf("route assignment not found")
	}

	log.Printf("[RoutingRepository] Deleted route assignment: %s", id)
	return nil
}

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
		if err := tx.Rollback(); err != nil {
			log.Printf("Warning: Failed to rollback transaction: %v", err)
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

	log.Printf("[RoutingRepository] Bulk assigned route template %s to %d agents", templateID, successCount)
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
		if err := tx.Rollback(); err != nil {
			log.Printf("Warning: Failed to rollback transaction: %v", err)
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

	log.Printf("[RoutingRepository] Bulk removed route template %s from %d agents", templateID, successCount)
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

	log.Printf("[RoutingRepository] Retrieved routing statistics")
	return stats, nil
}
